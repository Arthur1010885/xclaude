package skills

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseFrontmatter(t *testing.T) {
	s := parse(`---
name: minha-skill
description: Faz algo útil
---

# Corpo
passo 1
`)
	if s.Name != "minha-skill" {
		t.Fatalf("nome = %q", s.Name)
	}
	if s.Description != "Faz algo útil" {
		t.Fatalf("descrição = %q", s.Description)
	}
	if !strings.Contains(s.Body, "passo 1") {
		t.Fatalf("corpo = %q", s.Body)
	}
}

func TestParseSemFrontmatter(t *testing.T) {
	s := parse("# Título\nPrimeira linha de descrição\n")
	if s.Description != "Primeira linha de descrição" {
		t.Fatalf("descrição derivada = %q", s.Description)
	}
}

func TestLoadEDelete(t *testing.T) {
	dir := t.TempDir()
	if _, err := Create(dir, "Teste Skill", "descrição curta", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := Create(dir, "outra", "segunda", "corpo"); err != nil {
		t.Fatal(err)
	}
	reg := Load(dir, "")
	if len(reg.Skills) != 2 {
		t.Fatalf("esperado 2 skills, veio %d", len(reg.Skills))
	}
	s, ok := reg.Get("teste-skill")
	if !ok {
		t.Fatalf("skill normalizada não encontrada: %v", reg.Names())
	}
	if s.Description != "descrição curta" {
		t.Fatalf("descrição = %q", s.Description)
	}
	if !strings.Contains(reg.Catalog(), "outra") {
		t.Fatalf("catálogo sem a segunda skill:\n%s", reg.Catalog())
	}
	if _, err := Create(dir, "outra", "", ""); err == nil {
		t.Fatal("criar skill duplicada deveria falhar")
	}
}

func TestSeedBuiltin(t *testing.T) {
	dir := t.TempDir()
	n, err := Seed(dir)
	if err != nil {
		t.Fatal(err)
	}
	if n < 5 {
		t.Fatalf("esperado ao menos 5 skills embutidas, veio %d", n)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != n {
		t.Fatalf("esperado %d pastas, veio %d", n, len(entries))
	}
	// segunda execução não duplica
	n2, _ := Seed(dir)
	if n2 != 0 {
		t.Fatalf("seed repetido não deveria criar nada, criou %d", n2)
	}
	if _, err := os.Stat(filepath.Join(dir, "code-review", "SKILL.md")); err != nil {
		t.Fatalf("skill embutida não gravada: %v", err)
	}
}

func TestSuggest(t *testing.T) {
	dir := t.TempDir()
	_, _ = Create(dir, "deploy", "publica a aplicação em produção", "")
	reg := Load(dir, "")
	got := reg.Suggest("preciso fazer deploy da aplicação")
	if len(got) == 0 || got[0] != "deploy" {
		t.Fatalf("sugestão inesperada: %v", got)
	}
}
