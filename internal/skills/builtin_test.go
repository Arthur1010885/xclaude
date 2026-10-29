package skills

import (
	"strings"
	"testing"
)

// TestBuiltinSkills garante que todas as skills embutidas têm nome, descrição
// e corpo, e que o catálogo (o que vai no prompt) continua enxuto.
func TestBuiltinSkills(t *testing.T) {
	dir := t.TempDir()
	n, err := Seed(dir)
	if err != nil {
		t.Fatalf("Seed: %v", err)
	}
	if n < 20 {
		t.Fatalf("esperava pelo menos 20 skills embutidas, vieram %d", n)
	}

	reg := Load(dir, "")
	if len(reg.Skills) != n {
		t.Fatalf("carregou %d de %d skills", len(reg.Skills), n)
	}
	for _, s := range reg.Skills {
		if s.Name == "" {
			t.Errorf("skill sem nome em %s", s.Path)
		}
		if len(strings.TrimSpace(s.Description)) < 20 {
			t.Errorf("%s: descrição curta demais (é o gatilho da skill)", s.Name)
		}
		if len([]rune(s.Body)) < 200 {
			t.Errorf("%s: corpo curto demais (%d caracteres)", s.Name, len([]rune(s.Body)))
		}
	}

	catalogo := reg.Catalog()
	for _, s := range reg.Skills {
		if !strings.Contains(catalogo, "- "+s.Name+":") {
			t.Errorf("%s não aparece no catálogo do prompt", s.Name)
		}
	}
	// o catálogo entra em todo request: não pode explodir o contexto
	if len(catalogo) > 6000 {
		t.Fatalf("catálogo de skills grande demais para o prompt: %d caracteres", len(catalogo))
	}
}
