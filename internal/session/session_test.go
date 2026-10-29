package session

import (
	"testing"

	"github.com/Arthur1010885/xclaude/internal/ollama"
)

func TestSaveLoadList(t *testing.T) {
	dir := t.TempDir()
	s := New("qwen2.5-coder:3b", "/tmp/projeto")
	s.Messages = []ollama.Message{
		{Role: "user", Content: "crie um servidor http em Go com rotas de saúde e métricas"},
		{Role: "assistant", Content: "ok"},
	}
	if err := s.Save(dir); err != nil {
		t.Fatal(err)
	}
	if s.Title == "" || len(s.Title) > 60 {
		t.Fatalf("título derivado inválido: %q", s.Title)
	}

	got, err := Load(dir, s.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Messages) != 2 || got.Model != "qwen2.5-coder:3b" {
		t.Fatalf("sessão relida errada: %+v", got)
	}

	// carregar por prefixo do id
	if _, err := Load(dir, s.ID[:8]); err != nil {
		t.Fatalf("load por prefixo falhou: %v", err)
	}

	list, err := List(dir)
	if err != nil || len(list) != 1 {
		t.Fatalf("list = %v (%v)", list, err)
	}
	if len(list[0].Messages) != 0 {
		t.Fatal("List deveria omitir as mensagens")
	}

	latest, err := Latest(dir)
	if err != nil || latest.ID != s.ID {
		t.Fatalf("Latest errou: %v", err)
	}
}

func TestLoadInexistente(t *testing.T) {
	if _, err := Load(t.TempDir(), "nao-existe"); err == nil {
		t.Fatal("esperado erro para sessão inexistente")
	}
}
