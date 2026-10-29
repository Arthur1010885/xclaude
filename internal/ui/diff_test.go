package ui

import (
	"strings"
	"testing"
)

func TestDiffSimples(t *testing.T) {
	a := "um\ndois\ntres\n"
	b := "um\nDOIS\ntres\n"
	d := Diff(a, b)
	var adds, rems, ctx int
	for _, l := range d {
		switch l.Kind {
		case '+':
			adds++
		case '-':
			rems++
		default:
			ctx++
		}
	}
	if adds != 1 || rems != 1 {
		t.Fatalf("esperado 1 adição e 1 remoção, veio +%d -%d", adds, rems)
	}
	if ctx != 2 {
		t.Fatalf("esperado 2 linhas de contexto, veio %d", ctx)
	}
}

func TestDiffVazio(t *testing.T) {
	if d := Diff("", ""); len(d) != 0 {
		t.Fatalf("diff de vazios deveria ser vazio, veio %v", d)
	}
	d := Diff("", "novo\n")
	if len(d) != 1 || d[0].Kind != '+' {
		t.Fatalf("esperado uma adição: %v", d)
	}
}

func TestInline(t *testing.T) {
	out := inline("texto com `código` e **negrito**")
	if !strings.Contains(out, "código") || !strings.Contains(out, "negrito") {
		t.Fatalf("formatação removeu conteúdo: %q", out)
	}
}

func TestVisibleLen(t *testing.T) {
	if got := VisibleLen("\x1b[31mvermelho\x1b[0m"); got != 8 {
		t.Fatalf("VisibleLen = %d, esperado 8", got)
	}
	if got := VisibleLen(PadRight("abc", 6)); got != 6 {
		t.Fatalf("PadRight deveria completar 6, veio %d", got)
	}
}
