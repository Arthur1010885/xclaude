package ui

import (
	"fmt"
	"os"
	"strings"
)

// DiffLine é uma linha de diff unificado simplificado.
type DiffLine struct {
	Kind byte // ' ', '-', '+'
	Text string
}

// Diff calcula a diferença entre dois textos por linhas (LCS com poda).
func Diff(a, b string) []DiffLine {
	al := splitLines(a)
	bl := splitLines(b)

	// Poda de prefixo e sufixo comuns para reduzir o custo do LCS.
	start := 0
	for start < len(al) && start < len(bl) && al[start] == bl[start] {
		start++
	}
	endA, endB := len(al), len(bl)
	for endA > start && endB > start && al[endA-1] == bl[endB-1] {
		endA--
		endB--
	}
	out := make([]DiffLine, 0, len(al)+len(bl))
	for i := 0; i < start; i++ {
		out = append(out, DiffLine{' ', al[i]})
	}
	midA := al[start:endA]
	midB := bl[start:endB]
	if len(midA)*len(midB) > 4_000_000 {
		// Fallback para arquivos gigantes: mostra remoção e adição completas.
		for _, l := range midA {
			out = append(out, DiffLine{'-', l})
		}
		for _, l := range midB {
			out = append(out, DiffLine{'+', l})
		}
	} else {
		out = append(out, lcsDiff(midA, midB)...)
	}
	for i := endA; i < len(al); i++ {
		out = append(out, DiffLine{' ', al[i]})
	}
	return out
}

func splitLines(s string) []string {
	s = strings.TrimSuffix(s, "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

func lcsDiff(a, b []string) []DiffLine {
	n, m := len(a), len(b)
	dp := make([][]int32, n+1)
	for i := range dp {
		dp[i] = make([]int32, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
				dp[i][j] = dp[i+1][j+1] + 1
			} else if dp[i+1][j] >= dp[i][j+1] {
				dp[i][j] = dp[i+1][j]
			} else {
				dp[i][j] = dp[i][j+1]
			}
		}
	}
	var out []DiffLine
	i, j := 0, 0
	for i < n && j < m {
		switch {
		case a[i] == b[j]:
			out = append(out, DiffLine{' ', a[i]})
			i++
			j++
		case dp[i+1][j] >= dp[i][j+1]:
			out = append(out, DiffLine{'-', a[i]})
			i++
		default:
			out = append(out, DiffLine{'+', b[j]})
			j++
		}
	}
	for ; i < n; i++ {
		out = append(out, DiffLine{'-', a[i]})
	}
	for ; j < m; j++ {
		out = append(out, DiffLine{'+', b[j]})
	}
	return out
}

// PrintDiff mostra um diff colorido com contexto limitado.
func PrintDiff(a, b string, context int, maxLines int) {
	lines := Diff(a, b)
	var added, removed int
	for _, l := range lines {
		switch l.Kind {
		case '+':
			added++
		case '-':
			removed++
		}
	}
	fmt.Fprintf(os.Stdout, "  %s %s\n", OK(fmt.Sprintf("+%d", added)), Err(fmt.Sprintf("−%d", removed))+" "+Faint("linhas"))

	// Filtra contexto: mantém alterações e N linhas ao redor.
	keep := make([]bool, len(lines))
	nums := make([]int, len(lines))
	oldNo, newNo := 1, 1
	for i, l := range lines {
		switch l.Kind {
		case '-':
			nums[i] = oldNo
			oldNo++
		case '+':
			nums[i] = newNo
			newNo++
		default:
			nums[i] = oldNo
			oldNo++
			newNo++
		}
	}
	for i, l := range lines {
		if l.Kind != ' ' {
			for j := i - context; j <= i+context; j++ {
				if j >= 0 && j < len(lines) {
					keep[j] = true
				}
			}
		}
	}
	printed, skipped := 0, 0
	for i, l := range lines {
		if !keep[i] {
			skipped++
			continue
		}
		if skipped > 0 {
			fmt.Fprintf(os.Stdout, "  %s\n", Faint(fmt.Sprintf("  ⋮ %d linhas", skipped)))
			skipped = 0
		}
		if printed >= maxLines {
			fmt.Fprintf(os.Stdout, "  %s\n", Faint("  ⋮ diff truncado"))
			break
		}
		gutter := fmt.Sprintf("%4d ", nums[i])
		switch l.Kind {
		case '+':
			fmt.Fprintf(os.Stdout, "  %s %s\n", Faint(gutter), Paint(HexGreen, "+ "+l.Text))
		case '-':
			fmt.Fprintf(os.Stdout, "  %s %s\n", Faint(gutter), Paint(HexRed, "- "+l.Text))
		default:
			fmt.Fprintf(os.Stdout, "  %s %s\n", Faint(gutter), Faint("  "+l.Text))
		}
		printed++
	}
}
