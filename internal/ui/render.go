package ui

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/Arthur1010885/xclaude/internal/tokens"
)

// BannerInfo alimenta o cartão de abertura.
type BannerInfo struct {
	Version string
	Model   string
	Host    string
	Cwd     string
	Skills  int
	Mode    string
	Ready   bool
}

// Banner monta o cartão de boas-vindas com o mascote à esquerda.
func Banner(info BannerInfo) string {
	var b strings.Builder
	art := RenderMascot("idle")
	leftW := MascotWidth() + 4

	model := info.Model
	if model == "" {
		model = "nenhum (rode /model)"
	}
	ready := OK(G("● online", "* online"))
	if !info.Ready {
		ready = Err(G("● offline", "* offline"))
	}

	right := []string{
		Gradient("X C L A U D E", HexAccent, HexAccent2),
		Muted("seu Claude Code, rodando 100% local") + Faint("  ·  v"+info.Version),
		"",
		Faint("modelo   ") + Paint(HexText, model) + "   " + ready,
		Faint("host     ") + Paint(HexText, info.Host),
		Faint("pasta    ") + Paint(HexText, shortenPath(info.Cwd, 46)),
		Faint("skills   ") + Paint(HexText, fmt.Sprintf("%d carregadas", info.Skills)) + "   " + Faint("modo ") + modeTag(info.Mode),
		"",
		Faint("digite ") + Accent2("/help") + Faint(" para os comandos · ") + Accent2("Ctrl+D") + Faint(" para sair"),
	}

	rows := len(art)
	if len(right) > rows {
		rows = len(right)
	}
	for i := 0; i < rows; i++ {
		var l, r string
		if i < len(art) {
			l = art[i]
		}
		if i < len(right) {
			r = right[i]
		}
		b.WriteString("  ")
		b.WriteString(PadRight(l, leftW))
		b.WriteString(r)
		b.WriteString("\n")
	}
	b.WriteString("\n")
	b.WriteString("  " + Faint(strings.Repeat("─", min(TermWidth()-4, 78))) + "\n")
	return b.String()
}

// modeTag destaca o modo full, que não pede permissão para nada.
func modeTag(mode string) string {
	if mode == "full" || mode == "yolo" {
		return Style(HexRed, true, G("◆ full", "* full"))
	}
	return Paint(HexText, mode)
}

func shortenPath(p string, max int) string {
	home, err := os.UserHomeDir()
	if err == nil && home != "" && strings.HasPrefix(p, home) {
		p = "~" + strings.TrimPrefix(p, home)
	}
	if utf8.RuneCountInString(p) <= max {
		return p
	}
	r := []rune(p)
	return "…" + string(r[len(r)-max+1:])
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// --- Spinner ---------------------------------------------------------------

var spinFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

var spinASCII = []string{"|", "/", "-", "\\"}

// Spinner mostra atividade enquanto o modelo pensa.
type Spinner struct {
	mu    sync.Mutex
	label string
	stop  chan struct{}
	done  chan struct{}
	start time.Time
	on    bool
}

// StartSpinner liga o indicador de atividade.
func StartSpinner(label string) *Spinner {
	s := &Spinner{label: label, stop: make(chan struct{}), done: make(chan struct{}), start: time.Now()}
	if !T.Enabled {
		s.on = false
		close(s.done)
		return s
	}
	s.on = true
	go func() {
		defer close(s.done)
		i := 0
		tick := time.NewTicker(80 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-s.stop:
				fmt.Fprint(os.Stdout, "\r\x1b[2K")
				return
			case <-tick.C:
				s.mu.Lock()
				lbl := s.label
				s.mu.Unlock()
				el := time.Since(s.start).Seconds()
				frames := spinFrames
				if Compat {
					frames = spinASCII
				}
				fmt.Fprintf(os.Stdout, "\r\x1b[2K  %s %s %s",
					Accent(frames[i%len(frames)]),
					Muted(lbl),
					Faint(fmt.Sprintf("%.1fs", el)))
				i++
			}
		}
	}()
	return s
}

// SetLabel troca o texto do spinner.
func (s *Spinner) SetLabel(l string) {
	s.mu.Lock()
	s.label = l
	s.mu.Unlock()
}

// Stop encerra o spinner e limpa a linha.
func (s *Spinner) Stop() {
	if !s.on {
		return
	}
	select {
	case <-s.stop:
	default:
		close(s.stop)
	}
	<-s.done
}

// --- Streaming -------------------------------------------------------------

// Stream renderiza a resposta do modelo em tempo real, com estilo de markdown.
type Stream struct {
	W       io.Writer
	buf     strings.Builder
	inCode  bool
	lang    string
	started bool
	lines   int
	raw     strings.Builder
}

// NewStream cria um renderizador de streaming.
func NewStream(w io.Writer) *Stream { return &Stream{W: w} }

// Text devolve o texto cru acumulado.
func (s *Stream) Text() string { return s.raw.String() }

// WriteString consome um pedaço da resposta.
func (s *Stream) WriteString(p string) {
	s.raw.WriteString(p)
	for _, r := range p {
		if r == '\n' {
			line := s.buf.String()
			s.buf.Reset()
			s.writeLine(line)
			continue
		}
		s.buf.WriteRune(r)
	}
}

func (s *Stream) writeLine(line string) {
	if !s.started {
		s.started = true
	}
	trimmed := strings.TrimSpace(line)
	if strings.HasPrefix(trimmed, "```") {
		if s.inCode {
			s.inCode = false
			s.lang = ""
			fmt.Fprintln(s.W, "  "+Faint("╰"+strings.Repeat("─", 3)))
		} else {
			s.inCode = true
			s.lang = strings.TrimSpace(strings.TrimPrefix(trimmed, "```"))
			head := "╭─"
			if s.lang != "" {
				head += " " + s.lang + " "
			}
			fmt.Fprintln(s.W, "  "+Faint(head))
		}
		s.lines++
		return
	}
	if s.inCode {
		fmt.Fprintln(s.W, "  "+Faint("│ ")+Paint("#C4B5FD", line))
		s.lines++
		return
	}
	if trimmed == "" {
		fmt.Fprintln(s.W)
		s.lines++
		return
	}
	fmt.Fprintln(s.W, formatMarkdownLine(line))
	s.lines++
}

// Flush imprime o resto que ficou no buffer.
func (s *Stream) Flush() {
	if s.buf.Len() > 0 {
		line := s.buf.String()
		s.buf.Reset()
		if s.inCode {
			fmt.Fprint(s.W, "  "+Faint("│ ")+Paint("#C4B5FD", line))
		} else {
			fmt.Fprint(s.W, formatMarkdownLine(line))
		}
	}
	if s.inCode {
		fmt.Fprintln(s.W, "\n  "+Faint("╰"+strings.Repeat("─", 3)))
	}
}

// formatMarkdownLine estiliza uma linha de markdown.
func formatMarkdownLine(line string) string {
	indent := ""
	body := line
	for strings.HasPrefix(body, "  ") {
		indent += "  "
		body = body[2:]
	}
	trimmed := strings.TrimSpace(body)

	// Cabeçalhos
	if strings.HasPrefix(trimmed, "#") {
		level := 0
		for level < len(trimmed) && trimmed[level] == '#' {
			level++
		}
		txt := strings.TrimSpace(trimmed[level:])
		switch level {
		case 1:
			return indent + "\n  " + Style(HexAccent2, true, "▌ "+inline(txt))
		default:
			return indent + "  " + Style(HexAccent, true, inline(txt))
		}
	}
	// Separador
	if trimmed == "---" || trimmed == "***" || trimmed == "___" {
		return indent + Faint(strings.Repeat("─", 40))
	}
	// Citação
	if strings.HasPrefix(trimmed, "> ") {
		return indent + "  " + Faint("│ ") + Italic(Muted(inline(strings.TrimPrefix(trimmed, "> "))))
	}
	// Listas
	if strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") || strings.HasPrefix(trimmed, "+ ") {
		return indent + "  " + Accent("•") + " " + inline(strings.TrimSpace(trimmed[2:]))
	}
	// Listas numeradas
	if i := strings.Index(trimmed, ". "); i > 0 && i <= 3 && allDigits(trimmed[:i]) {
		return indent + "  " + Accent(trimmed[:i]+".") + " " + inline(strings.TrimSpace(trimmed[i+2:]))
	}
	// Checkbox
	if strings.HasPrefix(trimmed, "[ ] ") {
		return indent + "  " + Faint("☐ ") + inline(trimmed[4:])
	}
	if strings.HasPrefix(trimmed, "[x] ") || strings.HasPrefix(trimmed, "[X] ") {
		return indent + "  " + OK("☑ ") + inline(trimmed[4:])
	}
	return indent + "  " + inline(body)
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// inline aplica negrito, itálico, código e links dentro de uma linha.
func inline(s string) string {
	if !T.Enabled {
		return s
	}
	var out strings.Builder
	i := 0
	runes := []rune(s)
	for i < len(runes) {
		switch {
		case runes[i] == '`':
			j := i + 1
			for j < len(runes) && runes[j] != '`' {
				j++
			}
			if j < len(runes) {
				out.WriteString(T.fg(HexAccent2) + "\x1b[48;2;30;27;46m " + string(runes[i+1:j]) + " " + reset)
				i = j + 1
				continue
			}
			out.WriteRune(runes[i])
			i++
		case runes[i] == '*' && i+1 < len(runes) && runes[i+1] == '*':
			j := indexRunes(runes, i+2, "**")
			if j > 0 {
				out.WriteString("\x1b[1m" + T.fg(HexText) + string(runes[i+2:j]) + reset)
				i = j + 2
				continue
			}
			out.WriteRune(runes[i])
			i++
		case runes[i] == '[':
			// [texto](url)
			close := indexRune(runes, i, ']')
			if close > 0 && close+1 < len(runes) && runes[close+1] == '(' {
				end := indexRune(runes, close, ')')
				if end > 0 {
					txt := string(runes[i+1 : close])
					url := string(runes[close+2 : end])
					out.WriteString(Underline(T.fg(HexAccent2)+txt) + Faint(" ("+url+")"))
					i = end + 1
					continue
				}
			}
			out.WriteRune(runes[i])
			i++
		default:
			out.WriteRune(runes[i])
			i++
		}
	}
	return out.String()
}

func indexRune(r []rune, from int, target rune) int {
	for i := from; i < len(r); i++ {
		if r[i] == target {
			return i
		}
	}
	return -1
}

func indexRunes(r []rune, from int, target string) int {
	t := []rune(target)
	for i := from; i+len(t) <= len(r); i++ {
		match := true
		for k := range t {
			if r[i+k] != t[k] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}

// --- Linhas de ferramenta --------------------------------------------------

// ToolStart anuncia a chamada de uma ferramenta.
func ToolStart(name, summary string) {
	label := Style(HexAccent2, true, name)
	if summary != "" {
		label += " " + Faint("·") + " " + Paint(HexText, summary)
	}
	fmt.Fprintf(os.Stdout, "  %s %s\n", Accent(G("⏺", "●")), label)
}

// ToolResult mostra o resultado resumido de uma ferramenta.
func ToolResult(text string, ok bool, elapsed time.Duration) {
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	max := 6
	if len(lines) > max {
		lines = append(lines[:max], Faint(fmt.Sprintf("… +%d linhas", len(lines)-max)))
	}
	icon := OK("└ ")
	if !ok {
		icon = Err("└ ")
	}
	for i, l := range lines {
		if i == 0 {
			fmt.Fprintf(os.Stdout, "    %s%s\n", icon, Muted(l))
			continue
		}
		fmt.Fprintf(os.Stdout, "      %s\n", Muted(l))
	}
	if elapsed > 300*time.Millisecond {
		fmt.Fprintf(os.Stdout, "      %s\n", Faint(fmt.Sprintf("%.1fs", elapsed.Seconds())))
	}
}

// Note imprime uma observação do sistema.
func Note(msg string) {
	fmt.Fprintf(os.Stdout, "  %s %s\n", Faint("•"), Muted(msg))
}

// Step imprime um título de etapa.
func Step(msg string) {
	fmt.Fprintf(os.Stdout, "\n  %s %s\n", Accent(G("▸", ">")), Style(HexText, true, msg))
}

// --- Status ----------------------------------------------------------------

// Stats resume uma rodada para a barra de status.
type Stats struct {
	Elapsed  time.Duration
	InTokens int
	OutTok   int
	CtxUsed  int
	CtxMax   int
	Model    string
}

// StatusBar desenha a linha de métricas ao fim da resposta.
func StatusBar(s Stats) {
	secs := s.Elapsed.Seconds()
	rate := 0.0
	if secs > 0 {
		rate = float64(s.OutTok) / secs
	}
	pct := tokens.Percent(s.CtxUsed, s.CtxMax)
	barColor := HexGreen
	switch {
	case pct >= 85:
		barColor = HexRed
	case pct >= 65:
		barColor = HexYellow
	}
	bar := Paint(barColor, tokens.Bar(s.CtxUsed, s.CtxMax, 10))

	fmt.Fprintf(os.Stdout, "\n  %s %s   %s %s   %s %s   %s %s   %s %s %s\n",
		Faint(G("⏱", "tempo")), Paint(HexText, fmt.Sprintf("%.1fs", secs)),
		Faint(G("⇣", "in")), Paint(HexText, tokens.Format(s.InTokens)+" tok"),
		Faint(G("⇡", "out")), Paint(HexText, tokens.Format(s.OutTok)+" tok"),
		Faint(G("⚡", "vel")), Paint(HexText, fmt.Sprintf("%.0f tok/s", rate)),
		Faint("ctx"), bar,
		Faint(fmt.Sprintf("%d%% · %s/%s", pct, tokens.Format(s.CtxUsed), tokens.Format(s.CtxMax))),
	)
}

// --- Entrada ---------------------------------------------------------------

// Prompt é a linha de comando interativa.
type Prompt struct {
	In  *bufio.Reader
	Out io.Writer
}

// NewPrompt cria o leitor de entrada padrão.
func NewPrompt() *Prompt {
	return &Prompt{In: bufio.NewReaderSize(os.Stdin, 1<<20), Out: os.Stdout}
}

// Ask lê uma linha com o marcador do xClaude. Linhas terminadas em "\" continuam.
func (p *Prompt) Ask(hint string) (string, error) {
	var all []string
	for {
		if len(all) == 0 {
			if hint != "" {
				fmt.Fprint(p.Out, "  "+Faint(hint)+"\n")
			}
			fmt.Fprint(p.Out, Accent(G("❯ ", "> "))+" ")
		} else {
			fmt.Fprint(p.Out, Faint("… ")+" ")
		}
		line, err := p.In.ReadString('\n')
		if err != nil && line == "" {
			return "", err
		}
		line = strings.TrimRight(line, "\r\n")
		if strings.HasSuffix(line, "\\") {
			all = append(all, strings.TrimSuffix(line, "\\"))
			continue
		}
		all = append(all, line)
		break
	}
	return strings.TrimSpace(strings.Join(all, "\n")), nil
}

// Confirm pede uma confirmação simples (s/N).
func (p *Prompt) Confirm(question string) bool {
	fmt.Fprintf(p.Out, "  %s %s %s ", Warn("?"), Paint(HexText, question), Faint("[s/N]"))
	line, err := p.In.ReadString('\n')
	if err != nil {
		return false
	}
	line = strings.ToLower(strings.TrimSpace(line))
	return line == "s" || line == "sim" || line == "y" || line == "yes"
}

// ConfirmChoice oferece sim / não / sempre.
//
//	0 = sim, 1 = não, 2 = sempre (adiciona à allowlist)
func (p *Prompt) ConfirmChoice(question string) int {
	fmt.Fprintf(p.Out, "  %s %s %s ", Warn("?"), Paint(HexText, question), Faint("[s/N/a=sempre]"))
	line, err := p.In.ReadString('\n')
	if err != nil {
		return 1
	}
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "s", "sim", "y", "yes":
		return 0
	case "a", "sempre", "always":
		return 2
	default:
		return 1
	}
}

// Select mostra um menu numerado e devolve o índice escolhido.
func (p *Prompt) Select(title string, options []string) int {
	fmt.Fprintf(p.Out, "\n  %s %s\n", Accent(G("▸", ">")), Style(HexText, true, title))
	for i, o := range options {
		fmt.Fprintf(p.Out, "    %s %s\n", Accent(fmt.Sprintf("%d)", i+1)), Paint(HexText, o))
	}
	fmt.Fprintf(p.Out, "  %s ", Faint("escolha:"))
	line, err := p.In.ReadString('\n')
	if err != nil {
		return 0
	}
	line = strings.TrimSpace(line)
	n := 0
	for _, r := range line {
		if r < '0' || r > '9' {
			return 0
		}
		n = n*10 + int(r-'0')
	}
	if n < 1 || n > len(options) {
		return 0
	}
	return n - 1
}

// Table imprime uma tabela simples alinhada.
func Table(headers []string, rows [][]string) {
	if len(rows) == 0 {
		return
	}
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = VisibleLen(h)
	}
	for _, r := range rows {
		for i, c := range r {
			if i < len(widths) && VisibleLen(c) > widths[i] {
				widths[i] = VisibleLen(c)
			}
		}
	}
	var head strings.Builder
	for i, h := range headers {
		head.WriteString(PadRight(Faint(h), widths[i]))
		if i < len(headers)-1 {
			head.WriteString("  ")
		}
	}
	fmt.Fprintln(os.Stdout, "  "+head.String())
	for _, r := range rows {
		var line strings.Builder
		for i, c := range r {
			line.WriteString(PadRight(c, widths[i]))
			if i < len(r)-1 {
				line.WriteString("  ")
			}
		}
		fmt.Fprintln(os.Stdout, "  "+line.String())
	}
}
