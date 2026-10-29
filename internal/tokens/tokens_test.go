package tokens

import (
	"strings"
	"testing"

	"github.com/Arthur1010885/xclaude/internal/ollama"
)

func TestEstimateBasico(t *testing.T) {
	if got := Estimate(""); got != 0 {
		t.Fatalf("texto vazio deveria ser 0, veio %d", got)
	}
	cases := []struct {
		text string
		min  int
		max  int
	}{
		{"olá", 1, 3},
		{"func main() { fmt.Println(\"oi\") }", 5, 25},
		{strings.Repeat("a", 360), 90, 110},
	}
	for _, c := range cases {
		got := Estimate(c.text)
		if got < c.min || got > c.max {
			t.Errorf("Estimate(%q) = %d, esperado entre %d e %d", c.text, got, c.min, c.max)
		}
	}
}

func TestEstimateCresceComTexto(t *testing.T) {
	pequeno := Estimate("linha curta")
	grande := Estimate(strings.Repeat("linha curta\n", 50))
	if grande <= pequeno {
		t.Fatalf("estimativa não cresceu: %d vs %d", pequeno, grande)
	}
}

func TestMessagesTokens(t *testing.T) {
	msgs := []ollama.Message{
		{Role: "user", Content: "leia o arquivo"},
		{Role: "tool", Content: "conteúdo do arquivo", ToolName: "read_file"},
	}
	total := MessagesTokens(msgs)
	if total < 6 {
		t.Fatalf("esperado ao menos o overhead das mensagens, veio %d", total)
	}
}

func TestBarEPercent(t *testing.T) {
	bar := Bar(50, 100, 10)
	if strings.Count(bar, "█") != 5 {
		t.Fatalf("barra esperada com 5 blocos: %q", bar)
	}
	if got := Percent(150, 100); got != 100 {
		t.Fatalf("percentual deveria ser limitado a 100, veio %d", got)
	}
	if got := Percent(0, 0); got != 0 {
		t.Fatalf("divisão por zero deveria dar 0, veio %d", got)
	}
}

func TestTruncateMiddle(t *testing.T) {
	s := strings.Repeat("x", 1000)
	out := TruncateMiddle(s, 100)
	if len(out) >= len(s) {
		t.Fatalf("texto não foi encurtado: %d", len(out))
	}
	if !strings.Contains(out, "omitidos") {
		t.Fatalf("esperado aviso de omissão: %q", out)
	}
	if got := TruncateMiddle("curto", 100); got != "curto" {
		t.Fatalf("texto curto não deveria mudar: %q", got)
	}
}

func TestFormat(t *testing.T) {
	cases := map[int]string{0: "0", 999: "999", 1000: "1.0k", 16400: "16.4k", 2500000: "2.5M"}
	for in, want := range cases {
		if got := Format(in); got != want {
			t.Errorf("Format(%d) = %q, esperado %q", in, got, want)
		}
	}
}
