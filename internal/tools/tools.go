// Package tools implementa as ferramentas que o agente pode executar:
// leitura/escrita de arquivos, busca, shell, skills e lista de tarefas.
package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/Arthur1010885/xclaude/internal/config"
	"github.com/Arthur1010885/xclaude/internal/ollama"
	"github.com/Arthur1010885/xclaude/internal/skills"
)

// Prompter é a interface de confirmação usada pelas ferramentas destrutivas.
type Prompter interface {
	Confirm(question string) bool
	ConfirmChoice(question string) int
}

// Todo é um item da lista de tarefas do agente.
type Todo struct {
	Content string `json:"content"`
	Status  string `json:"status"`
}

// Env é o contexto compartilhado de execução.
type Env struct {
	Cwd     string
	Cfg     *config.Config
	Skills  *skills.Registry
	Prompt  Prompter
	Backups string
	Todos   []Todo
}

// Tool descreve uma ferramenta executável.
type Tool struct {
	Name        string
	Description string
	Schema      map[string]any
	ReadOnly    bool
	// Run executa a ferramenta com os argumentos já decodificados.
	Run func(ctx context.Context, args map[string]any, env *Env) (string, error)
	// Preview devolve um texto para confirmação (diff, comando, etc).
	Preview func(args map[string]any, env *Env) string
}

// Registry mantém as ferramentas disponíveis.
type Registry struct {
	tools map[string]*Tool
	order []string
}

// NewRegistry monta o conjunto completo de ferramentas.
func NewRegistry() *Registry {
	r := &Registry{tools: map[string]*Tool{}}
	for _, t := range []*Tool{
		toolReadFile(), toolWriteFile(), toolEditFile(), toolListDir(),
		toolGlob(), toolGrep(), toolBash(), toolUseSkill(),
		toolTodoWrite(), toolWebFetch(),
	} {
		r.tools[t.Name] = t
		r.order = append(r.order, t.Name)
	}
	return r
}

// Get devolve uma ferramenta pelo nome.
func (r *Registry) Get(name string) (*Tool, bool) {
	t, ok := r.tools[name]
	return t, ok
}

// Names lista os nomes das ferramentas.
func (r *Registry) Names() []string {
	out := append([]string{}, r.order...)
	sort.Strings(out)
	return out
}

// Specs converte as ferramentas para o formato da API do Ollama.
func (r *Registry) Specs() []ollama.Tool {
	out := make([]ollama.Tool, 0, len(r.order))
	for _, name := range r.order {
		t := r.tools[name]
		out = append(out, ollama.Tool{
			Type: "function",
			Function: ollama.FunctionDef{
				Name:        t.Name,
				Description: t.Description,
				Parameters:  t.Schema,
			},
		})
	}
	return out
}

// --- helpers de argumentos -------------------------------------------------

func str(args map[string]any, key string) string {
	if v, ok := args[key]; ok {
		switch t := v.(type) {
		case string:
			return t
		case json.Number:
			return t.String()
		case float64:
			return fmt.Sprintf("%v", t)
		}
	}
	return ""
}

func num(args map[string]any, key string, def int) int {
	if v, ok := args[key]; ok {
		switch t := v.(type) {
		case float64:
			return int(t)
		case json.Number:
			if n, err := t.Int64(); err == nil {
				return int(n)
			}
		case int:
			return t
		case string:
			var n int
			if _, err := fmt.Sscanf(t, "%d", &n); err == nil {
				return n
			}
		}
	}
	return def
}

func boolean(args map[string]any, key string, def bool) bool {
	if v, ok := args[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return def
}

// resolvePath transforma caminhos relativos em absolutos a partir do cwd.
func resolvePath(env *Env, p string) string {
	p = strings.TrimSpace(p)
	p = strings.TrimPrefix(p, "file://")
	if p == "" || p == "." {
		return env.Cwd
	}
	if strings.HasPrefix(p, "~") {
		if home, err := os.UserHomeDir(); err == nil {
			p = filepath.Join(home, strings.TrimPrefix(p, "~"))
		}
	}
	if filepath.IsAbs(p) {
		return filepath.Clean(p)
	}
	return filepath.Join(env.Cwd, p)
}

func relPath(env *Env, p string) string {
	if r, err := filepath.Rel(env.Cwd, p); err == nil && !strings.HasPrefix(r, "..") {
		return r
	}
	return p
}

func humanSize(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}

// --- backups / undo --------------------------------------------------------

type backupEntry struct {
	Path    string    `json:"path"`
	Backup  string    `json:"backup"`
	When    time.Time `json:"when"`
	Tool    string    `json:"tool"`
	Existed bool      `json:"existed"`
}

func manifestPath(env *Env) string { return filepath.Join(env.Backups, "manifest.jsonl") }

// SaveBackup copia o arquivo atual antes de ser modificado e registra no manifesto.
func SaveBackup(env *Env, path, tool string) error {
	if env.Backups == "" {
		return nil
	}
	if err := os.MkdirAll(env.Backups, 0o755); err != nil {
		return err
	}
	entry := backupEntry{Path: path, When: time.Now(), Tool: tool}
	if data, err := os.ReadFile(path); err == nil {
		name := fmt.Sprintf("%s-%s.bak", time.Now().Format("20060102-150405.000000000"), filepath.Base(path))
		dest := filepath.Join(env.Backups, name)
		if err := os.WriteFile(dest, data, 0o644); err != nil {
			return err
		}
		entry.Backup = dest
		entry.Existed = true
	}
	f, err := os.OpenFile(manifestPath(env), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	line, _ := json.Marshal(entry)
	_, err = f.Write(append(line, '\n'))
	return err
}

// UndoLast restaura o último arquivo alterado e devolve o caminho.
func UndoLast(env *Env) (string, error) {
	data, err := os.ReadFile(manifestPath(env))
	if err != nil {
		return "", fmt.Errorf("nada para desfazer")
	}
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.TrimSpace(lines[i]) == "" {
			continue
		}
		var e backupEntry
		if err := json.Unmarshal([]byte(lines[i]), &e); err != nil {
			continue
		}
		if e.Existed && e.Backup != "" {
			content, err := os.ReadFile(e.Backup)
			if err != nil {
				return "", err
			}
			if err := os.WriteFile(e.Path, content, 0o644); err != nil {
				return "", err
			}
		} else {
			_ = os.Remove(e.Path)
		}
		remaining := strings.Join(lines[:i], "\n")
		if remaining != "" {
			remaining += "\n"
		}
		_ = os.WriteFile(manifestPath(env), []byte(remaining), 0o644)
		return e.Path, nil
	}
	return "", fmt.Errorf("nada para desfazer")
}
