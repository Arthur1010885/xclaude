package ui

import "strings"

// Xico é o mascote do xClaude: uma faísca laranja (no espírito do Claude) com
// antena, olhos e sorriso. A arte usa células de bloco para ficar nítida em
// qualquer fonte monoespaçada; os glifos especiais são pintados à parte:
//
//	● ▬  olhos        ‿ ◡  boca        ✦ ✧ ✶  faíscas
const mascotMouth = "#8C4A34"

var mascotOpen = []string{
	`         ▄▄▄▄▄`,
	`       ▄▄█████▄▄`,
	`      ▄█████████▄`,
	`  ▄▄▄▄██●█████●██▄▄▄▄`,
	`▄▄███████████████████▄▄`,
	`▀▀████████‿‿‿████████▀▀`,
	`  ▀▀▀▀███████████▀▀▀▀`,
	`      ▀█████████▀`,
	`       ▀▀█████▀▀`,
	`         ▀▀▀▀▀`,
}

var mascotBlink = []string{
	`         ▄▄▄▄▄`,
	`       ▄▄█████▄▄`,
	`      ▄█████████▄`,
	`  ▄▄▄▄██▬█████▬██▄▄▄▄`,
	`▄▄███████████████████▄▄`,
	`▀▀████████‿‿‿████████▀▀`,
	`  ▀▀▀▀███████████▀▀▀▀`,
	`      ▀█████████▀`,
	`       ▀▀█████▀▀`,
	`         ▀▀▀▀▀`,
}

var mascotHappy = []string{
	`         ▄▄▄▄▄    ✦`,
	`       ▄▄█████▄▄`,
	`  ✦   ▄█████████▄`,
	`  ▄▄▄▄██●█████●██▄▄▄▄`,
	`▄▄███████████████████▄▄`,
	`▀▀████████◡◡◡████████▀▀`,
	`  ▀▀▀▀███████████▀▀▀▀`,
	`      ▀█████████▀`,
	`       ▀▀█████▀▀  ✦`,
	`         ▀▀▀▀▀`,
}

// Mascot devolve a arte do mascote na expressão pedida.
//
//	"idle" | "blink" | "happy"
func Mascot(expr string) []string {
	var art []string
	switch expr {
	case "blink":
		art = mascotBlink
	case "happy":
		art = mascotHappy
	default:
		art = mascotOpen
	}
	if !Compat {
		return art
	}
	out := make([]string, len(art))
	for i, line := range art {
		out[i] = asciiArt(line)
	}
	return out
}

// asciiArt troca os glifos decorativos por equivalentes ASCII.
func asciiArt(line string) string {
	repl := strings.NewReplacer(
		"✦", "+", "✧", "+", "✶", "*",
		"‿", "_", "◡", "_",
		"●", "O", "▬", "-",
		"│", "|",
	)
	return repl.Replace(line)
}

// MascotWidth é a largura visual da arte.
func MascotWidth() int { return 24 }

// MascotHeight é a altura da arte.
func MascotHeight() int { return len(mascotOpen) }

// renderMascotLine pinta uma linha da arte com gradiente vertical.
func renderMascotLine(line string, row, total int) string {
	if !T.Enabled {
		return line
	}
	t := 0.0
	if total > 1 {
		t = float64(row) / float64(total-1)
	}
	base := lerpHex(HexClaude, HexClaudeLight, t)
	var b strings.Builder
	var run []rune
	flush := func() {
		if len(run) == 0 {
			return
		}
		seg := string(run)
		switch classOf(run[0]) {
		case 1: // olhos
			b.WriteString("\x1b[1m" + T.fg(HexCream) + seg + reset)
		case 2: // boca
			b.WriteString(T.fg(mascotMouth) + seg + reset)
		case 3: // faíscas
			b.WriteString("\x1b[1m" + T.fg(HexYellow) + seg + reset)
		case 4: // antena
			b.WriteString(T.fg(HexAccent2) + seg + reset)
		default:
			b.WriteString(T.fg(base) + seg + reset)
		}
		run = run[:0]
	}
	for _, r := range line {
		if len(run) > 0 && classOf(r) != classOf(run[0]) {
			flush()
		}
		run = append(run, r)
	}
	flush()
	return b.String()
}

func classOf(r rune) int {
	switch r {
	case '●', '▬', 'O':
		return 1
	case '‿', '◡', '_':
		return 2
	case '✦', '✧', '✶', '+', '*':
		return 3
	case '│', '|':
		return 4
	default:
		return 0
	}
}

// RenderMascot devolve as linhas coloridas do mascote.
func RenderMascot(expr string) []string {
	art := Mascot(expr)
	out := make([]string, len(art))
	for i, line := range art {
		out[i] = renderMascotLine(line, i, len(art))
	}
	return out
}
