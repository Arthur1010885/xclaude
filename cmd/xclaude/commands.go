package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/Arthur1010885/xclaude/internal/agent"
	"github.com/Arthur1010885/xclaude/internal/config"
	"github.com/Arthur1010885/xclaude/internal/models"
	"github.com/Arthur1010885/xclaude/internal/ollama"
	"github.com/Arthur1010885/xclaude/internal/session"
	"github.com/Arthur1010885/xclaude/internal/skills"
	"github.com/Arthur1010885/xclaude/internal/tokens"
	"github.com/Arthur1010885/xclaude/internal/tools"
	"github.com/Arthur1010885/xclaude/internal/ui"
)

// handleCommand processa comandos iniciados por "/". Devolve true para sair.
func handleCommand(app *App, line string) bool {
	fields := strings.Fields(line)
	cmd := strings.ToLower(strings.TrimPrefix(fields[0], "/"))
	args := fields[1:]
	arg := strings.Join(args, " ")

	switch cmd {
	case "exit", "quit", "q", "sair":
		return true

	case "help", "h", "?":
		printSlashHelp()

	case "model", "m":
		cmdModel(app, arg)

	case "models":
		cmdModels(app)

	case "pull", "baixar":
		if arg == "" {
			ui.Note("uso: /pull qwen2.5-coder:3b")
			return false
		}
		pullModel(app.Client, arg)

	case "skills":
		cmdSkills(app)

	case "skill":
		cmdSkill(app, arg)

	case "tokens", "ctx", "contexto":
		cmdTokens(app)

	case "compact", "resumir":
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		if err := app.Agent.Compact(ctx); err != nil {
			fmt.Println("  " + ui.Err(err.Error()))
		}

	case "clear", "limpar":
		app.Agent.Reset()
		ui.Note("histórico limpo (a sessão anterior continua salva em /sessions)")

	case "undo", "desfazer":
		path, err := tools.UndoLast(app.Env)
		if err != nil {
			fmt.Println("  " + ui.Err(err.Error()))
			return false
		}
		ui.Note("restaurado: " + path)

	case "init":
		runInitIn(app.Env.Cwd)

	case "diff":
		cmdDiff(app)

	case "sessions", "historico":
		cmdSessions(app)

	case "resume", "retomar":
		cmdResume(app, arg)

	case "mode", "modo", "permissions":
		cmdMode(app, arg)

	case "full", "yolo", "total":
		cmdFull(app, arg)

	case "normal", "padrao", "padrão":
		cmdFull(app, "off")

	case "doctor":
		runDoctor()

	case "config":
		cmdConfig(app)

	case "tools":
		ui.Table([]string{"ferramenta", "tipo", "descrição"}, toolRows())

	case "mascot", "xico":
		for _, expr := range []string{"idle", "blink", "happy"} {
			for _, l := range ui.RenderMascot(expr) {
				fmt.Println("  " + l)
			}
			fmt.Println()
		}

	case "about", "sobre":
		fmt.Println()
		fmt.Println("  " + ui.Gradient("x C l a u d e", ui.HexAccent, ui.HexAccent2) + ui.Faint("  v"+app.Version))
		fmt.Println("  " + ui.Muted("agente de código local, feito em Go, sem dependências."))
		fmt.Println("  " + ui.Faint("github.com/Arthur1010885/xclaude"))
		fmt.Println()

	case "cd":
		cmdCd(app, arg)

	case "chat", "novo", "new":
		cmdChat(app, args)

	case "trust", "confiar":
		cmdTrust(app, args)

	case "adobe", "ae", "premiere", "photoshop", "illustrator":
		cmdBridge(app, "adobe", arg)

	case "capcut", "jianying":
		cmdBridge(app, "capcut", arg)

	case "motion", "motiongraphics":
		cmdBridge(app, "motion", arg)

	case "memory", "memoria":
		cmdMemory(app)

	case "verbose":
		app.Agent.Verbose = !app.Agent.Verbose
		ui.Note(fmt.Sprintf("verbose = %v", app.Agent.Verbose))

	default:
		fmt.Println("  " + ui.Err("comando desconhecido: /"+cmd) + ui.Faint("  ·  /help para a lista"))
	}
	return false
}

func printSlashHelp() {
	type row struct{ cmd, desc string }
	rows := []row{
		{"/help", "esta ajuda"},
		{"/model [nome]", "troca o modelo (sem argumento abre o seletor)"},
		{"/models", "modelos instalados + catálogo recomendado"},
		{"/pull <modelo>", "baixa um modelo do Ollama"},
		{"/skills", "lista as skills carregadas"},
		{"/skill <nome>", "mostra o conteúdo de uma skill"},
		{"/tokens", "uso de contexto e orçamento de tokens"},
		{"/compact", "resume o histórico para liberar contexto"},
		{"/clear", "zera a conversa atual"},
		{"/undo", "desfaz a última alteração de arquivo"},
		{"/diff", "mostra o diff do git colorido"},
		{"/sessions", "conversas salvas"},
		{"/resume <id>", "retoma uma conversa"},
		{"/mode [ask|auto|yolo]", "nível de permissão das ferramentas"},
		{"/full", "alterna: não pergunta nada ↔ pergunta antes de executar"},
		{"/init", "cria o XCLAUDE.md do projeto"},
		{"/memory", "mostra a memória do projeto"},
		{"/config", "configuração atual e caminho do arquivo"},
		{"/tools", "ferramentas disponíveis"},
		{"/doctor", "diagnóstico do ambiente"},
		{"/mascot", "o Xico em todas as expressões"},
		{"/cd <pasta>", "muda o diretório de trabalho"},
		{"/chat new [pasta]", "conversa nova: escolhe a pasta e pede confiança"},
		{"/chat list", "conversas salvas"},
		{"/trust [rm] <pasta>", "pastas confiáveis (sem argumento, lista)"},
		{"/adobe <pedido>", "edita/animar em After Effects, Premiere, Photoshop"},
		{"/capcut <pedido>", "monta projeto do CapCut com timeline"},
		{"/motion <pedido>", "motion graphics em código, renderiza MP4"},
		{"/exit", "sai"},
	}
	fmt.Println()
	ui.Table([]string{"comando", "o que faz"}, func() [][]string {
		out := make([][]string, 0, len(rows))
		for _, r := range rows {
			out = append(out, []string{ui.Accent2(r.cmd), ui.Paint(ui.HexText, r.desc)})
		}
		return out
	}())
	fmt.Println()
	fmt.Println("  " + ui.Faint("dica: termine a linha com \\ para continuar em várias linhas"))
	fmt.Println()
}

func cmdModel(app *App, arg string) {
	if arg != "" {
		app.Cfg.Model = arg
		app.Session.Model = arg
		app.Agent.System = agent.BuildSystemPrompt(app.Cfg, app.Env, app.Skills)
		if err := app.Cfg.Save(); err != nil {
			fmt.Println("  " + ui.Err("não consegui salvar: "+err.Error()))
		}
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		installed, _ := app.Client.List(ctx)
		cancel()
		if ollama.HasModel(installed, arg) {
			ui.Note("modelo ativo: " + ui.Paint(ui.HexText, arg))
		} else {
			ui.Note("modelo definido para " + arg + " (ainda não instalado — use /pull " + arg + ")")
		}
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	installed, err := app.Client.List(ctx)
	if err != nil {
		fmt.Println("  " + ui.Err(err.Error()))
		return
	}
	var options []string
	for _, m := range installed {
		label := m.Name + "  " + ui.Faint(humanGB(m.Size)+" · "+m.Details.ParameterSize+" "+m.Details.QuantizationLevel)
		if m.Name == app.Cfg.Model {
			label += "  " + ui.OK("(ativo)")
		}
		options = append(options, label)
	}
	for _, e := range models.Catalog {
		if ollama.HasModel(installed, e.Name) {
			continue
		}
		options = append(options, e.Name+"  "+ui.Faint(e.Size+" · "+e.Note))
	}
	if len(options) == 0 {
		ui.Note("nenhum modelo instalado. Rode /pull " + models.Recommended().Name)
		return
	}
	idx := app.Prompt.Select("qual modelo usar?", options)
	name := stripDecor(options[idx])
	if !ollama.HasModel(installed, name) {
		ui.Note("esse modelo ainda não está instalado")
		if app.Prompt.Confirm("baixar " + name + " agora?") {
			pullModel(app.Client, name)
		}
	}
	cmdModel(app, name)
}

func stripDecor(s string) string {
	if i := strings.Index(s, "  "); i > 0 {
		return strings.TrimSpace(s[:i])
	}
	return strings.TrimSpace(s)
}

func cmdModels(app *App) {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	installed, err := app.Client.List(ctx)
	if err != nil {
		fmt.Println("  " + ui.Err(err.Error()))
		return
	}
	fmt.Println()
	if len(installed) == 0 {
		fmt.Println("  " + ui.Warn("nenhum modelo instalado"))
	} else {
		var rows [][]string
		for _, m := range installed {
			mark := " "
			if m.Name == app.Cfg.Model {
				mark = ui.OK(ui.G("●", "*"))
			}
			rows = append(rows, []string{mark, ui.Paint(ui.HexText, m.Name), humanGB(m.Size), m.Details.ParameterSize, m.Details.QuantizationLevel})
		}
		ui.Table([]string{"", "modelo", "tamanho", "params", "quant"}, rows)
	}
	fmt.Println()
	fmt.Println("  " + ui.Faint("catálogo recomendado (leve para CPU)"))
	rec := models.Recommended()
	var rows [][]string
	for _, e := range models.Catalog {
		mark := " "
		if e.Name == rec.Name {
			mark = ui.Accent2(ui.G("★", "*"))
		}
		state := ui.Faint("não instalado")
		if ollama.HasModel(installed, e.Name) {
			state = ui.OK("instalado")
		}
		rows = append(rows, []string{mark, ui.Paint(ui.HexText, e.Name), e.Size, e.RAM, state, ui.Faint(e.Note)})
	}
	ui.Table([]string{"", "modelo", "download", "RAM", "estado", "por quê"}, rows)
	fmt.Println()
}

func humanGB(n int64) string {
	return fmt.Sprintf("%.1f GB", float64(n)/1e9)
}

func cmdSkills(app *App) {
	if len(app.Skills.Skills) == 0 {
		ui.Note("nenhuma skill instalada em " + config.SkillsDir())
		return
	}
	fmt.Println()
	var rows [][]string
	for _, s := range app.Skills.Skills {
		src := ui.Faint(s.Source)
		rows = append(rows, []string{ui.Paint(ui.HexText, s.Name), src, ui.Muted(s.Description)})
	}
	ui.Table([]string{"skill", "origem", "descrição"}, rows)
	fmt.Println("\n  " + ui.Faint("carregue com: use_skill (o modelo decide) ou /skill <nome>"))
	fmt.Println("  " + ui.Faint("pasta: "+config.SkillsDir()))
}

func cmdSkill(app *App, name string) {
	if name == "" {
		ui.Note("uso: /skill <nome>  (veja /skills)")
		return
	}
	s, ok := app.Skills.Get(name)
	if !ok {
		fmt.Println("  " + ui.Err("skill não encontrada: "+name))
		return
	}
	fmt.Println()
	fmt.Println("  " + ui.Accent(ui.G("▸ ", "> ")) + ui.Style(ui.HexText, true, s.Name))
	fmt.Println("  " + ui.Faint(s.Description))
	fmt.Println("  " + ui.Faint(s.Path))
	fmt.Println()
	for _, l := range strings.Split(s.Body, "\n") {
		fmt.Println("  " + ui.Paint(ui.HexText, l))
	}
	fmt.Println()
}

func cmdTokens(app *App) {
	used := app.Agent.ContextUsed()
	sys := tokens.Estimate(app.Agent.System)
	msgs := tokens.MessagesTokens(app.Agent.Messages)
	pct := tokens.Percent(used, app.Cfg.NumCtx)
	fmt.Println()
	ui.Table([]string{"bloco", "tokens"}, [][]string{
		{"prompt de sistema", tokens.Format(sys)},
		{"histórico (" + fmt.Sprint(len(app.Agent.Messages)) + " mensagens)", tokens.Format(msgs)},
		{"total", ui.Paint(ui.HexText, tokens.Format(used))},
		{"janela (num_ctx)", tokens.Format(app.Cfg.NumCtx)},
		{"livre", tokens.Format(app.Cfg.NumCtx - used)},
	})
	fmt.Println()
	color := ui.HexGreen
	if pct >= 85 {
		color = ui.HexRed
	} else if pct >= 65 {
		color = ui.HexYellow
	}
	fmt.Printf("  %s %s %s\n\n", ui.Faint("uso"), ui.Paint(color, tokens.Bar(used, app.Cfg.NumCtx, 28)), ui.Paint(color, fmt.Sprintf("%d%%", pct)))
}

func cmdSessions(app *App) {
	list, err := session.List(config.SessionsDir())
	if err != nil || len(list) == 0 {
		ui.Note("nenhuma sessão salva")
		return
	}
	fmt.Println()
	var rows [][]string
	for _, s := range list {
		mark := " "
		if app.Session != nil && s.ID == app.Session.ID {
			mark = ui.OK(ui.G("●", "*"))
		}
		rows = append(rows, []string{mark, s.ID, s.Updated.Format("02/01 15:04"), humanGB(int64(len(s.Messages))), ui.Muted(s.Title)})
	}
	ui.Table([]string{"", "id", "quando", "msg", "título"}, rows)
	fmt.Println("\n  " + ui.Faint("retome com: /resume <id>"))
}

func cmdResume(app *App, id string) {
	if id == "" {
		cmdSessions(app)
		return
	}
	s, err := session.Load(config.SessionsDir(), id)
	if err != nil {
		fmt.Println("  " + ui.Err(err.Error()))
		return
	}
	app.Agent.Load(s)
	app.Session = s
	app.Agent.System = agent.BuildSystemPrompt(app.Cfg, app.Env, app.Skills)
	ui.Note(fmt.Sprintf("sessão %s retomada (%d mensagens)", s.ID, len(s.Messages)))
}

func cmdMode(app *App, arg string) {
	if arg == "" {
		fmt.Println()
		ui.Table([]string{"modo", "comportamento"}, [][]string{
			{ui.Accent2("normal"), "pergunta antes de editar arquivos e rodar comandos (padrão)"},
			{ui.Accent2("auto"), "edita sozinho, pergunta só em comandos de risco"},
			{ui.Accent2("full"), "não pergunta nada — executa tudo direto"},
		})
		fmt.Println("\n  " + ui.Faint("atual: ") + ui.Paint(ui.HexText, app.Cfg.ModeLabel()) +
			ui.Faint("  ·  atalhos: /full e /normal"))
		return
	}
	if err := app.Cfg.SetPermissionMode(arg); err != nil {
		fmt.Println("  " + ui.Err(err.Error()))
		return
	}
	_ = app.Cfg.Save()
	ui.Note("modo de permissão: " + app.Cfg.ModeLabel())
	if app.Cfg.PermissionMode == config.ModeYolo {
		fmt.Println("  " + ui.Warn("full: não vou pedir permissão para nada — edições e comandos passam direto"))
	}
}

// cmdFull alterna entre o modo full (não pergunta nada) e o normal (pergunta).
func cmdFull(app *App, arg string) {
	switch strings.ToLower(strings.TrimSpace(arg)) {
	case "off", "no", "normal", "0":
		app.Cfg.PermissionMode = config.ModeAsk
	case "", "on", "yes", "sim", "1", "full":
		if app.Cfg.PermissionMode == config.ModeYolo && arg == "" {
			// sem argumento: alterna
			app.Cfg.PermissionMode = config.ModeAsk
		} else {
			app.Cfg.PermissionMode = config.ModeYolo
		}
	default:
		ui.Note("uso: /full (alterna)  ·  /full on  ·  /full off")
		return
	}
	_ = app.Cfg.Save()
	if app.Cfg.PermissionMode == config.ModeYolo {
		fmt.Println("  " + ui.OK(ui.G("●", "*")) + " " + ui.Style(ui.HexText, true, "modo full") +
			ui.Faint("  ·  nada de permissão: edito, executo e sigo"))
	} else {
		fmt.Println("  " + ui.OK(ui.G("●", "*")) + " " + ui.Style(ui.HexText, true, "modo normal") +
			ui.Faint("  ·  pergunto antes de editar e executar"))
	}
}

func cmdConfig(app *App) {
	fmt.Println()
	fmt.Println("  " + ui.Faint("arquivo  ") + config.Path())
	fmt.Println("  " + ui.Faint("estado   ") + config.Home())
	data, _ := json.MarshalIndent(app.Cfg, "  ", "  ")
	for _, l := range strings.Split(string(data), "\n") {
		fmt.Println("  " + ui.Paint(ui.HexText, l))
	}
	fmt.Println()
}

func cmdDiff(app *App) {
	out, err := runGitCmd(app.Env.Cwd, "diff", "--stat")
	if err != nil || strings.TrimSpace(out) == "" {
		ui.Note("sem alterações não commitadas")
		return
	}
	fmt.Println()
	for _, l := range strings.Split(strings.TrimRight(out, "\n"), "\n") {
		fmt.Println("  " + ui.Muted(l))
	}
	full, _ := runGitCmd(app.Env.Cwd, "diff", "--no-color", "-U3")
	fmt.Println()
	for _, l := range strings.Split(strings.TrimRight(full, "\n"), "\n") {
		switch {
		case strings.HasPrefix(l, "+++"), strings.HasPrefix(l, "---"):
			fmt.Println("  " + ui.Faint(l))
		case strings.HasPrefix(l, "+"):
			fmt.Println("  " + ui.Paint(ui.HexGreen, l))
		case strings.HasPrefix(l, "-"):
			fmt.Println("  " + ui.Paint(ui.HexRed, l))
		case strings.HasPrefix(l, "@@"):
			fmt.Println("  " + ui.Accent2(l))
		default:
			fmt.Println("  " + ui.Faint(l))
		}
	}
	fmt.Println()
}

func runGitCmd(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func cmdCd(app *App, dir string) {
	if dir == "" {
		dir, _ = os.UserHomeDir()
	}
	if strings.HasPrefix(dir, "~") {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, strings.TrimPrefix(dir, "~"))
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(app.Env.Cwd, dir)
	}
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		fmt.Println("  " + ui.Err("pasta inválida: "+dir))
		return
	}
	app.Env.Cwd = dir
	_ = os.Chdir(dir)
	app.Agent.System = agent.BuildSystemPrompt(app.Cfg, app.Env, app.Skills)
	app.Skills = skills.Load(config.SkillsDir(), dir)
	app.Env.Skills = app.Skills
	app.Agent.Skills = app.Skills
	ui.Note("agora em " + dir)
}

func cmdMemory(app *App) {
	for _, name := range []string{"XCLAUDE.md", "CLAUDE.md"} {
		p := filepath.Join(app.Env.Cwd, name)
		if data, err := os.ReadFile(p); err == nil {
			fmt.Println()
			fmt.Println("  " + ui.Faint(p))
			fmt.Println()
			for _, l := range strings.Split(strings.TrimRight(string(data), "\n"), "\n") {
				fmt.Println("  " + ui.Paint(ui.HexText, l))
			}
			fmt.Println()
			return
		}
	}
	ui.Note("sem XCLAUDE.md neste projeto — crie com /init")
}

func toolRows() [][]string {
	r := tools.NewRegistry()
	var rows [][]string
	names := r.Names()
	sort.Strings(names)
	for _, n := range names {
		t, _ := r.Get(n)
		kind := ui.Warn("altera")
		if t.ReadOnly {
			kind = ui.OK("leitura")
		}
		desc := t.Description
		if len([]rune(desc)) > 80 {
			desc = string([]rune(desc)[:80]) + "…"
		}
		rows = append(rows, []string{ui.Paint(ui.HexText, n), kind, ui.Muted(desc)})
	}
	return rows
}
