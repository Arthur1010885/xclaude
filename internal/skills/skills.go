// Package skills carrega habilidades em markdown (formato SKILL.md).
//
// Uma skill é um diretório com SKILL.md, ou um arquivo .md solto, contendo um
// frontmatter simples:
//
//	---
//	name: code-review
//	description: Revisa mudanças e aponta bugs reais
//	---
//	# instruções...
//
// O modelo recebe apenas nome + descrição no prompt e carrega o corpo completo
// sob demanda com a ferramenta use_skill (ou o usuário força com /skill).
package skills

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

//go:embed builtin/*.md
var builtinFS embed.FS

// Skill é uma habilidade carregada.
type Skill struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Body        string `json:"-"`
	Path        string `json:"path"`
	Builtin     bool   `json:"builtin"`
	Source      string `json:"source"` // "global" | "projeto"
}

// Registry mantém as skills disponíveis.
type Registry struct {
	Skills []Skill
}

// ProjectDir devolve a pasta de skills de um projeto.
func ProjectDir(projectRoot string) string {
	if projectRoot == "" {
		return ""
	}
	return filepath.Join(projectRoot, ".xclaude", "skills")
}

// Load carrega skills globais (~/.xclaude/skills) e do projeto (<raiz>/.xclaude/skills).
// O segundo parâmetro é a raiz do projeto, não a pasta de skills.
func Load(globalDir, projectRoot string) *Registry {
	r := &Registry{}
	seen := map[string]bool{}
	add := func(list []Skill) {
		for _, s := range list {
			if s.Name == "" || seen[s.Name] {
				continue
			}
			seen[s.Name] = true
			r.Skills = append(r.Skills, s)
		}
	}
	add(loadDir(ProjectDir(projectRoot), "projeto"))
	add(loadDir(globalDir, "global"))
	sort.SliceStable(r.Skills, func(i, j int) bool { return r.Skills[i].Name < r.Skills[j].Name })
	return r
}

func loadDir(dir, source string) []Skill {
	if dir == "" {
		return nil
	}
	var out []Skill
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	for _, e := range entries {
		full := filepath.Join(dir, e.Name())
		if e.IsDir() {
			p := filepath.Join(full, "SKILL.md")
			if s, err := parseFile(p); err == nil {
				s.Source = source
				if s.Name == "" {
					s.Name = e.Name()
				}
				out = append(out, *s)
			}
			continue
		}
		if strings.HasSuffix(strings.ToLower(e.Name()), ".md") {
			if s, err := parseFile(full); err == nil {
				s.Source = source
				if s.Name == "" {
					s.Name = strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
				}
				out = append(out, *s)
			}
		}
	}
	return out
}

func parseFile(path string) (*Skill, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	s := parse(string(data))
	s.Path = path
	return s, nil
}

func parse(content string) *Skill {
	s := &Skill{}
	body := content
	if strings.HasPrefix(content, "---") {
		rest := content[3:]
		if idx := strings.Index(rest, "\n---"); idx >= 0 {
			front := rest[:idx]
			body = rest[idx+4:]
			for _, line := range strings.Split(front, "\n") {
				line = strings.TrimSpace(line)
				if line == "" || strings.HasPrefix(line, "#") {
					continue
				}
				k, v, ok := strings.Cut(line, ":")
				if !ok {
					continue
				}
				k = strings.TrimSpace(strings.ToLower(k))
				v = strings.TrimSpace(v)
				v = strings.Trim(v, `"'`)
				switch k {
				case "name":
					s.Name = v
				case "description":
					s.Description = v
				}
			}
		}
	}
	s.Body = strings.TrimSpace(body)
	if s.Description == "" {
		for _, line := range strings.Split(s.Body, "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			s.Description = line
			break
		}
	}
	return s
}

// Get busca uma skill pelo nome (case-insensitive).
func (r *Registry) Get(name string) (*Skill, bool) {
	name = strings.ToLower(strings.TrimSpace(name))
	for i := range r.Skills {
		if strings.ToLower(r.Skills[i].Name) == name {
			return &r.Skills[i], true
		}
	}
	for i := range r.Skills {
		if strings.Contains(strings.ToLower(r.Skills[i].Name), name) {
			return &r.Skills[i], true
		}
	}
	return nil, false
}

// Names devolve os nomes das skills carregadas.
func (r *Registry) Names() []string {
	out := make([]string, 0, len(r.Skills))
	for _, s := range r.Skills {
		out = append(out, s.Name)
	}
	return out
}

// Catalog monta a lista compacta usada no prompt do sistema.
func (r *Registry) Catalog() string {
	if len(r.Skills) == 0 {
		return "(nenhuma skill instalada)"
	}
	var b strings.Builder
	for _, s := range r.Skills {
		desc := s.Description
		if len([]rune(desc)) > 110 {
			desc = string([]rune(desc)[:110]) + "…"
		}
		fmt.Fprintf(&b, "- %s: %s\n", s.Name, desc)
	}
	return strings.TrimRight(b.String(), "\n")
}

// Suggest procura skills relevantes para um texto (nome ou palavras-chave).
func (r *Registry) Suggest(text string) []string {
	low := strings.ToLower(text)
	var out []string
	for _, s := range r.Skills {
		if strings.Contains(low, strings.ToLower(s.Name)) {
			out = append(out, s.Name)
			continue
		}
		for _, w := range strings.Fields(strings.ToLower(s.Description)) {
			w = strings.Trim(w, ".,;:()")
			if len(w) > 4 && strings.Contains(low, w) {
				out = append(out, s.Name)
				break
			}
		}
	}
	if len(out) > 4 {
		out = out[:4]
	}
	return out
}

// Seed copia as skills embutidas para o diretório do usuário.
func Seed(dir string) (int, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return 0, err
	}
	n := 0
	err := fs.WalkDir(builtinFS, "builtin", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".md") {
			return err
		}
		name := strings.TrimSuffix(filepath.Base(path), ".md")
		dest := filepath.Join(dir, name, "SKILL.md")
		if _, err := os.Stat(dest); err == nil {
			return nil // não sobrescreve customizações
		}
		data, err := builtinFS.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dest, data, 0o644); err != nil {
			return err
		}
		n++
		return nil
	})
	return n, err
}

// BuiltinNames lista as skills embutidas.
func BuiltinNames() []string {
	entries, err := builtinFS.ReadDir("builtin")
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		out = append(out, strings.TrimSuffix(e.Name(), ".md"))
	}
	sort.Strings(out)
	return out
}

// Create grava uma nova skill no diretório informado.
func Create(dir, name, description, body string) (string, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	name = strings.ReplaceAll(name, " ", "-")
	if name == "" {
		return "", fmt.Errorf("nome da skill é obrigatório")
	}
	dest := filepath.Join(dir, name, "SKILL.md")
	if _, err := os.Stat(dest); err == nil {
		return "", fmt.Errorf("skill %q já existe em %s", name, dest)
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return "", err
	}
	if description == "" {
		description = "Descreva quando usar esta skill."
	}
	if body == "" {
		body = "# " + name + "\n\nDescreva aqui o passo a passo que o agente deve seguir.\n"
	}
	content := fmt.Sprintf("---\nname: %s\ndescription: %s\n---\n\n%s\n", name, description, strings.TrimSpace(body))
	return dest, os.WriteFile(dest, []byte(content), 0o644)
}
