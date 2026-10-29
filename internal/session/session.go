// Package session persiste conversas em ~/.xclaude/sessions.
package session

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/Arthur1010885/xclaude/internal/ollama"
)

// Session é uma conversa salva em disco.
type Session struct {
	ID        string           `json:"id"`
	Title     string           `json:"title"`
	Model     string           `json:"model"`
	Cwd       string           `json:"cwd"`
	Created   time.Time        `json:"created"`
	Updated   time.Time        `json:"updated"`
	TokensIn  int              `json:"tokens_in"`
	TokensOut int              `json:"tokens_out"`
	Messages  []ollama.Message `json:"messages"`
}

// New cria uma sessão vazia com id baseado no instante atual.
func New(model, cwd string) *Session {
	now := time.Now()
	return &Session{
		ID:      now.Format("20060102-150405"),
		Model:   model,
		Cwd:     cwd,
		Created: now,
		Updated: now,
	}
}

// Path devolve o arquivo da sessão.
func Path(dir, id string) string { return filepath.Join(dir, id+".json") }

// Save grava a sessão, atualizando o título a partir da primeira mensagem.
func (s *Session) Save(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	s.Updated = time.Now()
	if s.Title == "" {
		s.Title = deriveTitle(s.Messages)
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := Path(dir, s.ID) + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, Path(dir, s.ID))
}

// Load lê uma sessão pelo id (aceita prefixo).
func Load(dir, id string) (*Session, error) {
	if _, err := os.Stat(Path(dir, id)); err != nil {
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), id) && strings.HasSuffix(e.Name(), ".json") {
				id = strings.TrimSuffix(e.Name(), ".json")
				break
			}
		}
	}
	data, err := os.ReadFile(Path(dir, id))
	if err != nil {
		return nil, fmt.Errorf("sessão %q não encontrada", id)
	}
	var s Session
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

// Latest devolve a sessão modificada mais recentemente.
func Latest(dir string) (*Session, error) {
	list, err := List(dir)
	if err != nil || len(list) == 0 {
		return nil, fmt.Errorf("nenhuma sessão salva")
	}
	return Load(dir, list[0].ID)
}

// List devolve as sessões ordenadas da mais recente para a mais antiga.
func List(dir string) ([]Session, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []Session
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		var s Session
		if err := json.Unmarshal(data, &s); err != nil {
			continue
		}
		s.Messages = nil
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Updated.After(out[j].Updated) })
	return out, nil
}

func deriveTitle(msgs []ollama.Message) string {
	for _, m := range msgs {
		if m.Role != "user" {
			continue
		}
		t := strings.TrimSpace(strings.ReplaceAll(m.Content, "\n", " "))
		r := []rune(t)
		if len(r) > 58 {
			return string(r[:58]) + "…"
		}
		if t != "" {
			return t
		}
	}
	return "conversa sem título"
}
