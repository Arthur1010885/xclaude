package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Arthur1010885/xclaude/internal/config"
)

func newEnv(t *testing.T) *Env {
	t.Helper()
	dir := t.TempDir()
	return &Env{Cwd: dir, Cfg: config.Default(), Backups: filepath.Join(dir, ".backups")}
}

func TestWriteReadEdit(t *testing.T) {
	env := newEnv(t)
	reg := NewRegistry()
	ctx := context.Background()

	write, _ := reg.Get("write_file")
	out, err := write.Run(ctx, map[string]any{"path": "sub/arquivo.txt", "content": "linha um\nlinha dois\n"}, env)
	if err != nil {
		t.Fatalf("write_file: %v", err)
	}
	if !strings.Contains(out, "criado") {
		t.Fatalf("resultado inesperado: %s", out)
	}

	read, _ := reg.Get("read_file")
	out, err = read.Run(ctx, map[string]any{"path": "sub/arquivo.txt"}, env)
	if err != nil {
		t.Fatalf("read_file: %v", err)
	}
	if !strings.Contains(out, "linha dois") || !strings.Contains(out, "1│") {
		t.Fatalf("leitura sem numeração esperada:\n%s", out)
	}

	edit, _ := reg.Get("edit_file")
	out, err = edit.Run(ctx, map[string]any{
		"path":       "sub/arquivo.txt",
		"old_string": "linha dois",
		"new_string": "linha 2",
	}, env)
	if err != nil {
		t.Fatalf("edit_file: %v", err)
	}
	if !strings.Contains(out, "editado") {
		t.Fatalf("resultado inesperado: %s", out)
	}
	data, _ := os.ReadFile(filepath.Join(env.Cwd, "sub", "arquivo.txt"))
	if !strings.Contains(string(data), "linha 2") {
		t.Fatalf("edição não aplicada: %s", data)
	}

	// trecho inexistente deve gerar erro claro
	if _, err := edit.Run(ctx, map[string]any{"path": "sub/arquivo.txt", "old_string": "nada", "new_string": "x"}, env); err == nil {
		t.Fatal("esperado erro para trecho inexistente")
	}
	// múltiplas ocorrências exigem replace_all
	if _, err := write.Run(ctx, map[string]any{"path": "dup.txt", "content": "a\na\n"}, env); err != nil {
		t.Fatal(err)
	}
	if _, err := edit.Run(ctx, map[string]any{"path": "dup.txt", "old_string": "a", "new_string": "b"}, env); err == nil {
		t.Fatal("esperado erro para múltiplas ocorrências")
	}
	if _, err := edit.Run(ctx, map[string]any{"path": "dup.txt", "old_string": "a", "new_string": "b", "replace_all": true}, env); err != nil {
		t.Fatalf("replace_all deveria funcionar: %v", err)
	}
}

func TestUndo(t *testing.T) {
	env := newEnv(t)
	reg := NewRegistry()
	ctx := context.Background()
	write, _ := reg.Get("write_file")
	if _, err := write.Run(ctx, map[string]any{"path": "a.txt", "content": "original\n"}, env); err != nil {
		t.Fatal(err)
	}
	if _, err := write.Run(ctx, map[string]any{"path": "a.txt", "content": "alterado\n"}, env); err != nil {
		t.Fatal(err)
	}
	if _, err := UndoLast(env); err != nil {
		t.Fatalf("undo: %v", err)
	}
	data, _ := os.ReadFile(filepath.Join(env.Cwd, "a.txt"))
	if strings.TrimSpace(string(data)) != "original" {
		t.Fatalf("undo não restaurou o conteúdo: %q", data)
	}
}

func TestGlobEGrep(t *testing.T) {
	env := newEnv(t)
	reg := NewRegistry()
	ctx := context.Background()
	write, _ := reg.Get("write_file")
	_, _ = write.Run(ctx, map[string]any{"path": "src/main.go", "content": "package main\n// xclaude aqui\n"}, env)
	_, _ = write.Run(ctx, map[string]any{"path": "src/util.go", "content": "package main\n"}, env)
	_, _ = write.Run(ctx, map[string]any{"path": "README.md", "content": "# xclaude\n"}, env)

	glob, _ := reg.Get("glob")
	out, err := glob.Run(ctx, map[string]any{"pattern": "**/*.go"}, env)
	if err != nil {
		t.Fatalf("glob: %v", err)
	}
	if !strings.Contains(out, "src/main.go") || strings.Contains(out, "README.md") {
		t.Fatalf("glob devolveu resultado errado:\n%s", out)
	}

	grep, _ := reg.Get("grep")
	out, err = grep.Run(ctx, map[string]any{"pattern": "xclaude"}, env)
	if err != nil {
		t.Fatalf("grep: %v", err)
	}
	if !strings.Contains(out, "src/main.go:2") || !strings.Contains(out, "README.md:1") {
		t.Fatalf("grep não encontrou as linhas esperadas:\n%s", out)
	}
}

func TestGlobToRegexp(t *testing.T) {
	cases := []struct {
		pattern, path string
		want          bool
	}{
		{"*.go", "main.go", true},
		{"*.go", "src/main.go", false},
		{"**/*.go", "src/pkg/main.go", true},
		{"**/*.go", "main.go", true},
		{"src/*.ts", "src/app.ts", true},
		{"src/*.ts", "src/nested/app.ts", false},
	}
	for _, c := range cases {
		re, err := globToRegexp(c.pattern)
		if err != nil {
			t.Fatalf("regex inválida para %s: %v", c.pattern, err)
		}
		if got := re.MatchString(c.path); got != c.want {
			t.Errorf("%s contra %s = %v, esperado %v", c.pattern, c.path, got, c.want)
		}
	}
}

func TestIsRiskyCommand(t *testing.T) {
	if !IsRiskyCommand("rm -rf /tmp/x") {
		t.Error("rm -rf deveria ser marcado como risco")
	}
	if !IsRiskyCommand("git push origin main --force") {
		t.Error("git push deveria ser marcado como risco")
	}
	if IsRiskyCommand("go test ./...") {
		t.Error("go test não deveria ser risco")
	}
}

func TestTodoWrite(t *testing.T) {
	env := newEnv(t)
	reg := NewRegistry()
	todo, _ := reg.Get("todo_write")
	args := map[string]any{"todos": []any{
		map[string]any{"content": "primeiro", "status": "done"},
		map[string]any{"content": "segundo", "status": "pending"},
	}}
	out, err := todo.Run(context.Background(), args, env)
	if err != nil {
		t.Fatal(err)
	}
	if len(env.Todos) != 2 || !strings.Contains(out, "2 tarefa") {
		t.Fatalf("lista não atualizada: %v / %s", env.Todos, out)
	}
}

func TestArgumentosJSON(t *testing.T) {
	// argumentos vindos como string JSON (comum em modelos locais)
	raw := json.RawMessage(`"{\"path\":\"a.txt\"}"`)
	var args map[string]any
	if err := json.Unmarshal(raw, &args); err == nil {
		t.Fatal("controle: string JSON não deveria decodificar direto em map")
	}
}
