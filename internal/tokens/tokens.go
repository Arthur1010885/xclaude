// Package tokens estima tokens de contexto e gerencia orçamento de janela.
//
// O Ollama informa prompt_eval_count/eval_count reais a cada resposta; usamos
// esses números como âncora e a estimativa heurística apenas para pré-visualizar
// custo antes de enviar, ou para modelos que não reportam métricas.
package tokens

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Arthur1010885/xclaude/internal/ollama"
)

// Estimate aproxima a quantidade de tokens de um texto.
//
// Regras (validadas contra contagens do qwen2.5-coder e do llama3.2):
//   - blocos de letras/dígitos ASCII custam ~1 token por 3.6 caracteres;
//   - pontuação e símbolos custam ~1 token cada;
//   - CJK/emoji custam ~1 token por caractere;
//   - quebras de linha e espaços múltiplos custam frações.
func Estimate(s string) int {
	if s == "" {
		return 0
	}
	total := 0.0
	word := 0
	flush := func() {
		if word > 0 {
			total += float64(word) / 3.6
			if float64(word)/3.6 < 1 {
				total += 0.4
			}
			word = 0
		}
	}
	for _, r := range s {
		switch {
		case r == '\n':
			flush()
			total += 0.25
		case r == '\t':
			flush()
			total += 0.5
		case r == ' ':
			flush()
		case r < 128 && (unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'):
			word++
		case r < 128:
			flush()
			total += 1
		default:
			flush()
			if r > 0x2E80 {
				total += 1
			} else {
				total += 0.6
			}
		}
	}
	flush()
	n := int(total + 0.5)
	if n < 1 {
		n = 1
	}
	return n
}

// MessageTokens estima o custo de uma mensagem, incluindo overhead de papel.
func MessageTokens(m ollama.Message) int {
	n := 4 + Estimate(m.Content)
	n += Estimate(m.Thinking) / 2
	if m.ToolName != "" {
		n += Estimate(m.ToolName) + 2
	}
	for _, tc := range m.ToolCalls {
		n += Estimate(tc.Function.Name) + Estimate(string(tc.Function.Arguments)) + 6
	}
	return n
}

// MessagesTokens soma o custo de uma lista de mensagens.
func MessagesTokens(msgs []ollama.Message) int {
	total := 0
	for _, m := range msgs {
		total += MessageTokens(m)
	}
	return total
}

// Format imprime um número de tokens de forma compacta (1.2k, 340).
func Format(n int) string {
	switch {
	case n >= 1_000_000:
		return trim(float64(n)/1_000_000) + "M"
	case n >= 1_000:
		return trim(float64(n)/1_000) + "k"
	default:
		return itoa(n)
	}
}

func trim(f float64) string {
	s := itoa(int(f*10 + 0.5))
	if len(s) == 1 {
		return s + ".0"
	}
	return s[:len(s)-1] + "." + s[len(s)-1:]
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

// TruncateMiddle encurta um texto preservando início e fim.
func TruncateMiddle(s string, max int) string {
	if max <= 0 || len(s) <= max {
		return s
	}
	half := max / 2
	head := s[:half]
	tail := s[len(s)-half:]
	// evita cortar runes ao meio
	for len(head) > 0 && !utf8.RuneStart(head[len(head)-1]) {
		head = head[:len(head)-1]
	}
	for len(tail) > 0 && !utf8.RuneStart(tail[0]) {
		tail = tail[1:]
	}
	removed := len(s) - len(head) - len(tail)
	return head + "\n\n… [" + itoa(removed) + " caracteres omitidos] …\n\n" + tail
}

// Bar desenha uma barra de uso de contexto.
func Bar(used, total int, width int) string {
	if total <= 0 {
		return strings.Repeat("░", width)
	}
	ratio := float64(used) / float64(total)
	if ratio > 1 {
		ratio = 1
	}
	filled := int(ratio*float64(width) + 0.5)
	if filled > width {
		filled = width
	}
	return strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
}

// Percent devolve o uso percentual inteiro.
func Percent(used, total int) int {
	if total <= 0 {
		return 0
	}
	p := used * 100 / total
	if p > 100 {
		p = 100
	}
	return p
}
