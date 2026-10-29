// Package ui desenha o terminal: mascote, banner, streaming e barras de status.
package ui

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
)

// Theme guarda a paleta ativa e o nível de cor suportado.
type Theme struct {
	Enabled   bool
	TrueColor bool
	Aurora    [2]string
}

// T é o tema global.
var T = &Theme{Enabled: true, TrueColor: true, Aurora: [2]string{"#8B5CF6", "#22D3EE"}}

// Compat liga glifos ASCII para terminais sem cobertura Unicode completa
// (console antigo do Windows com fontes como Consolas).
var Compat bool

// G devolve o glifo Unicode, ou a alternativa ASCII em modo compatibilidade.
func G(unicode, ascii string) string {
	if Compat {
		return ascii
	}
	return unicode
}

func initCompat() {
	// XCLAUDE_ASCII=1 força glifos ASCII (útil em terminais exóticos).
	if os.Getenv("XCLAUDE_ASCII") != "" {
		Compat = true
		return
	}
	if runtime.GOOS != "windows" {
		Compat = false
		return
	}
	// Windows Terminal, VS Code e afins têm cobertura Unicode completa.
	if os.Getenv("WT_SESSION") != "" || os.Getenv("TERM_PROGRAM") != "" ||
		strings.Contains(strings.ToLower(os.Getenv("TERM")), "xterm") {
		Compat = false
		return
	}
	Compat = true
}

// InitTheme configura o tema conforme o terminal.
func InitTheme(noColor bool) {
	initCompat()
	if os.Getenv("NO_COLOR") != "" || noColor {
		T.Enabled = false
		return
	}
	if fi, err := os.Stdout.Stat(); err == nil {
		if fi.Mode()&os.ModeCharDevice == 0 {
			T.Enabled = false
		}
	}
	ct := strings.ToLower(os.Getenv("COLORTERM"))
	term := strings.ToLower(os.Getenv("TERM"))
	T.TrueColor = strings.Contains(ct, "truecolor") || strings.Contains(ct, "24bit") ||
		strings.Contains(term, "kitty") || strings.Contains(term, "direct") ||
		os.Getenv("WT_SESSION") != "" || os.Getenv("TERM_PROGRAM") == "vscode"
}

func (t *Theme) fg(hex string) string {
	if !t.Enabled {
		return ""
	}
	r, g, b := hexRGB(hex)
	if t.TrueColor {
		return fmt.Sprintf("\x1b[38;2;%d;%d;%dm", r, g, b)
	}
	return fmt.Sprintf("\x1b[38;5;%dm", rgbTo256(r, g, b))
}

func (t *Theme) bg(hex string) string {
	if !t.Enabled {
		return ""
	}
	r, g, b := hexRGB(hex)
	if t.TrueColor {
		return fmt.Sprintf("\x1b[48;2;%d;%d;%dm", r, g, b)
	}
	return fmt.Sprintf("\x1b[48;5;%dm", rgbTo256(r, g, b))
}

const reset = "\x1b[0m"

// Paleta.
const (
	HexAccent  = "#8B5CF6" // violeta
	HexAccent2 = "#22D3EE" // ciano
	HexPink    = "#F472B6"
	HexGreen   = "#34D399"
	HexYellow  = "#FBBF24"
	HexRed     = "#F87171"
	HexOrange  = "#FB923C"
	HexText    = "#E5E7EB"
	HexMuted   = "#9CA3AF"
	HexDim     = "#6B7280"
	HexFaint   = "#4B5563"
	HexCodeBg  = "#1E1B2E"
)

// Paint colore um texto com uma cor hex.
func Paint(hex, s string) string {
	if !T.Enabled || s == "" {
		return s
	}
	return T.fg(hex) + s + reset
}

// Bold aplica negrito.
func Bold(s string) string {
	if !T.Enabled {
		return s
	}
	return "\x1b[1m" + s + reset
}

// Dim aplica intensidade reduzida.
func Dim(s string) string {
	if !T.Enabled {
		return s
	}
	return "\x1b[2m" + s + reset
}

// Italic aplica itálico.
func Italic(s string) string {
	if !T.Enabled {
		return s
	}
	return "\x1b[3m" + s + reset
}

// Underline aplica sublinhado.
func Underline(s string) string {
	if !T.Enabled {
		return s
	}
	return "\x1b[4m" + s + reset
}

// Style combina cor e negrito.
func Style(hex string, bold bool, s string) string {
	if !T.Enabled {
		return s
	}
	pre := T.fg(hex)
	if bold {
		pre = "\x1b[1m" + pre
	}
	return pre + s + reset
}

// CodeBg desenha um fundo de bloco de código.
func CodeBg(s string) string {
	if !T.Enabled {
		return s
	}
	return T.bg(HexCodeBg) + T.fg(HexText) + s + reset
}

// Accent, Accent2, Muted, DimText, OK, Warn, Err são atalhos de cor.
func Accent(s string) string  { return Paint(HexAccent, s) }
func Accent2(s string) string { return Paint(HexAccent2, s) }
func Muted(s string) string   { return Paint(HexMuted, s) }
func Faint(s string) string   { return Paint(HexFaint, s) }
func OK(s string) string      { return Paint(HexGreen, s) }
func Warn(s string) string    { return Paint(HexYellow, s) }
func Err(s string) string     { return Paint(HexRed, s) }
func Pink(s string) string    { return Paint(HexPink, s) }

// Gradient colore cada caractere interpolando duas cores.
func Gradient(s, from, to string) string {
	if !T.Enabled {
		return s
	}
	runes := []rune(s)
	if len(runes) == 0 {
		return s
	}
	var b strings.Builder
	for i, r := range runes {
		t := 0.0
		if len(runes) > 1 {
			t = float64(i) / float64(len(runes)-1)
		}
		b.WriteString(T.fg(lerpHex(from, to, t)))
		b.WriteRune(r)
	}
	b.WriteString(reset)
	return b.String()
}

func hexRGB(hex string) (int, int, int) {
	h := strings.TrimPrefix(hex, "#")
	if len(h) == 3 {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	}
	if len(h) != 6 {
		return 255, 255, 255
	}
	v, err := strconv.ParseUint(h, 16, 32)
	if err != nil {
		return 255, 255, 255
	}
	return int(v >> 16 & 0xFF), int(v >> 8 & 0xFF), int(v & 0xFF)
}

func toHex(r, g, b int) string {
	return fmt.Sprintf("#%02x%02x%02x", clamp(r), clamp(g), clamp(b))
}

func clamp(v int) int {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return v
}

func lerpHex(a, b string, t float64) string {
	r1, g1, b1 := hexRGB(a)
	r2, g2, b2 := hexRGB(b)
	mix := func(x, y int) int { return int(float64(x) + (float64(y)-float64(x))*t + 0.5) }
	return toHex(mix(r1, r2), mix(g1, g2), mix(b1, b2))
}

func rgbTo256(r, g, b int) int {
	if r == g && g == b {
		if r < 8 {
			return 16
		}
		if r > 248 {
			return 231
		}
		return 232 + (r-8)/10
	}
	ri, gi, bi := int(float64(r)/255*5+0.5), int(float64(g)/255*5+0.5), int(float64(b)/255*5+0.5)
	return 16 + 36*ri + 6*gi + bi
}

// VisibleLen devolve o tamanho visual ignorando escapes ANSI.
func VisibleLen(s string) int {
	n := 0
	inEsc := false
	for _, r := range s {
		if inEsc {
			if r == 'm' {
				inEsc = false
			}
			continue
		}
		if r == '\x1b' {
			inEsc = true
			continue
		}
		n++
	}
	return n
}

// PadRight completa com espaços até a largura visual desejada.
func PadRight(s string, width int) string {
	n := VisibleLen(s)
	if n >= width {
		return s
	}
	return s + strings.Repeat(" ", width-n)
}

// TermWidth devolve a largura do terminal, com fallback seguro.
func TermWidth() int {
	if w := os.Getenv("COLUMNS"); w != "" {
		if n, err := strconv.Atoi(w); err == nil && n > 20 {
			return n
		}
	}
	return 96
}
