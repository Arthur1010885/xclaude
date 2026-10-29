package skills

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadNaoConfundeArquivosDaRaiz(t *testing.T) {
	global := t.TempDir()
	projeto := t.TempDir()

	// arquivos soltos na raiz do projeto não são skills
	if err := os.WriteFile(filepath.Join(projeto, "README.md"), []byte("# leia-me\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Create(ProjectDir(projeto), "deploy", "publica em produção", "corpo"); err != nil {
		t.Fatal(err)
	}

	reg := Load(global, projeto)
	if len(reg.Skills) != 1 {
		t.Fatalf("esperado 1 skill, veio %d: %v", len(reg.Skills), reg.Names())
	}
	if reg.Skills[0].Name != "deploy" || reg.Skills[0].Source != "projeto" {
		t.Fatalf("skill errada: %+v", reg.Skills[0])
	}
}

func TestProjectDir(t *testing.T) {
	if got := ProjectDir("/tmp/app"); got != filepath.Join("/tmp/app", ".xclaude", "skills") {
		t.Fatalf("ProjectDir = %q", got)
	}
	if got := ProjectDir(""); got != "" {
		t.Fatalf("ProjectDir vazio = %q", got)
	}
}
