// Command xclaude é um agente de código para o terminal que roda modelos
// locais via Ollama. Sem nuvem, sem chave de API, sem telemetria.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/Arthur1010885/xclaude/internal/agent"
	"github.com/Arthur1010885/xclaude/internal/config"
	"github.com/Arthur1010885/xclaude/internal/models"
	"github.com/Arthur1010885/xclaude/internal/ollama"
	"github.com/Arthur1010885/xclaude/internal/session"
	"github.com/Arthur1010885/xclaude/internal/skills"
	"github.com/Arthur1010885/xclaude/internal/tools"
	"github.com/Arthur1010885/xclaude/internal/ui"
)

// version é sobrescrita no build: -ldflags "-X main.version=..."
var version = "0.1.0"

func main() {
	ui.EnableANSI()
	ui.InitTheme(false)

	args := os.Args[1:]
	if len(args) > 0 {
		switch args[0] {
		case "setup", "instalar", "install":
			setupCmd(args[1:])
			return
		case "doctor":
			runDoctor()
			return
		case "models":
			runModels()
			return
		case "pull":
			runPull(args[1:])
			return
		case "skills":
			runSkills(args[1:])
			return
		case "init":
			runInit()
			return
		case "version", "--version", "-v":
			fmt.Printf("xclaude %s\n", version)
			return
		case "help", "--help", "-h":
			printHelp()
			return
		}
	}

	fs := flag.NewFlagSet("xclaude", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	var (
		printMode  = fs.Bool("p", false, "modo não interativo: executa o prompt e imprime a resposta")
		printLong  = fs.Bool("print", false, "igual a -p")
		modelFlag  = fs.String("m", "", "modelo Ollama (ex: qwen2.5-coder:3b)")
		modelLong  = fs.String("model", "", "igual a -m")
		hostFlag   = fs.String("host", "", "endereço do Ollama (padrão http://127.0.0.1:11434)")
		contFlag   = fs.Bool("continue", false, "continua a última sessão")
		resumeFlag = fs.String("resume", "", "retoma uma sessão pelo id")
		yoloFlag   = fs.Bool("yolo", false, "não pedir permissão para nada (modo full)")
		fullFlag   = fs.Bool("full", false, "igual a --yolo: executa tudo sem perguntar")
		normalFlag = fs.Bool("normal", false, "pergunta antes de editar e executar (padrão)")
		autoFlag   = fs.Bool("auto", false, "aceitar edições automaticamente, confirmar só comandos de risco")
		setupFlag  = fs.Bool("setup", false, "roda o setup automático (instala Ollama e baixa o modelo) antes de começar")
		noSetup    = fs.Bool("no-setup", false, "não roda o setup automático nem que o Ollama esteja fora do ar")
		noColor    = fs.Bool("no-color", false, "desliga cores")
		verbose    = fs.Bool("verbose", false, "mostra detalhes de execução")
	)
	fs.Usage = printHelp
	if err := fs.Parse(args); err != nil {
		os.Exit(2)
	}

	ui.InitTheme(*noColor)
	if *noColor {
		ui.InitTheme(true)
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, ui.Err("erro de configuração: "+err.Error()))
		os.Exit(1)
	}
	if *modelFlag != "" {
		cfg.Model = *modelFlag
	}
	if *modelLong != "" {
		cfg.Model = *modelLong
	}
	if *hostFlag != "" {
		cfg.Host = *hostFlag
		cfg.Normalize()
	}
	if *yoloFlag || *fullFlag {
		cfg.PermissionMode = config.ModeYolo
	}
	if *normalFlag {
		cfg.PermissionMode = config.ModeAsk
	}
	if *autoFlag {
		cfg.PermissionMode = config.ModeAuto
	}

	if err := config.EnsureDirs(); err != nil {
		fmt.Fprintln(os.Stderr, ui.Err("não consegui criar ~/.xclaude: "+err.Error()))
		os.Exit(1)
	}
	// Primeiro uso: grava o config padrão para o usuário ter o que editar.
	if _, err := os.Stat(config.Path()); err != nil {
		_ = cfg.Save()
	}
	// Instala as skills embutidas no primeiro uso.
	if entries, err := os.ReadDir(config.SkillsDir()); err == nil && len(entries) == 0 {
		if n, err := skills.Seed(config.SkillsDir()); err == nil && n > 0 && *verbose {
			ui.Note(fmt.Sprintf("%d skills instaladas em %s", n, config.SkillsDir()))
		}
	}

	client := ollama.New(cfg.Host)
	ctx, cancel := context.WithTimeout(context.Background(), 1200*time.Millisecond)
	ready := ping(ctx, client)
	cancel()

	ui.SetPalette(cfg.Theme)

	// Escolha automática de modelo quando não houver configuração.
	if cfg.Model == "" {
		cfg.Model = autoModel(client, cfg)
	}

	cwd, _ := os.Getwd()
	reg := skills.Load(config.SkillsDir(), cwd)

	var sess *session.Session
	switch {
	case *resumeFlag != "":
		s, err := session.Load(config.SessionsDir(), *resumeFlag)
		if err != nil {
			fmt.Fprintln(os.Stderr, ui.Err(err.Error()))
			os.Exit(1)
		}
		sess = s
	case *contFlag:
		if s, err := session.Latest(config.SessionsDir()); err == nil {
			sess = s
		}
	}
	if sess == nil {
		sess = session.New(cfg.Model, cwd)
	}

	prompt := ui.NewPrompt()
	env := &tools.Env{
		Cwd:     cwd,
		Cfg:     cfg,
		Skills:  reg,
		Prompt:  prompt,
		Backups: config.Home() + "/backups",
	}
	ag := agent.New(cfg, client, reg, env, prompt, sess)
	ag.Verbose = *verbose

	app := &App{
		Cfg:     cfg,
		Client:  client,
		Skills:  reg,
		Env:     env,
		Prompt:  prompt,
		Agent:   ag,
		Session: sess,
		Version: version,
		Ready:   ready,
	}

	// Prompt via linha de comando: modo print.
	words := fs.Args()
	if len(words) > 0 && !ready {
		fmt.Fprintln(os.Stderr, ui.Err("o Ollama não está respondendo em "+cfg.Host))
		fmt.Fprintln(os.Stderr, ui.Faint("  rode `xclaude setup` para instalar e baixar um modelo automaticamente"))
		os.Exit(1)
	}
	if len(words) > 0 {
		runPrint(app, strings.Join(words, " "))
		return
	}
	if *printMode || *printLong {
		data, _ := io.ReadAll(os.Stdin)
		if strings.TrimSpace(string(data)) == "" {
			fmt.Fprintln(os.Stderr, "uso: xclaude -p \"sua pergunta\"")
			os.Exit(2)
		}
		runPrint(app, strings.TrimSpace(string(data)))
		return
	}

	runInteractive(app, runOptions{ForceSetup: *setupFlag, NoSetup: *noSetup})
}

// runOptions controla o modo interativo.
type runOptions struct {
	ForceSetup bool
	NoSetup    bool
}

// App agrupa o estado compartilhado da CLI.
type App struct {
	Cfg     *config.Config
	Client  *ollama.Client
	Skills  *skills.Registry
	Env     *tools.Env
	Prompt  *ui.Prompt
	Agent   *agent.Agent
	Session *session.Session
	Version string
	Ready   bool
}

func ping(ctx context.Context, c *ollama.Client) bool {
	_, err := c.Version(ctx)
	return err == nil
}

// autoModel escolhe o modelo instalado mais adequado.
func autoModel(client *ollama.Client, cfg *config.Config) string {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	installed, err := client.List(ctx)
	if err != nil {
		return models.Recommended().Name
	}
	for _, pref := range models.Preference {
		if ollama.HasModel(installed, pref) {
			for _, m := range installed {
				if m.Name == pref || strings.HasPrefix(m.Name, pref) {
					return m.Name
				}
			}
			return pref
		}
	}
	if len(installed) > 0 {
		return installed[0].Name
	}
	return models.Recommended().Name
}

// runInteractive é o REPL principal.
func runInteractive(app *App, opts runOptions) {
	// Setup automático: instala o Ollama e baixa o modelo quando necessário.
	if opts.ForceSetup || (!app.Ready && !opts.NoSetup) {
		if !autoSetup(app, opts.ForceSetup) {
			fmt.Println("  " + ui.Warn("seguindo sem o Ollama — nada vai responder até ele subir"))
			fmt.Println()
		}
	}

	// Confiança na pasta, como o Claude Code: só pergunta uma vez por diretório.
	if home, err := os.UserHomeDir(); err == nil && app.Env.Cwd != home && !app.Cfg.IsTrusted(app.Env.Cwd) {
		if !askTrust(app, app.Env.Cwd) {
			fmt.Println("  " + ui.Muted("sem confiança não mexo nos arquivos. Rode de novo em outra pasta ou use /trust <pasta>."))
			return
		}
		fmt.Println()
	}

	fmt.Print(ui.Banner(ui.BannerInfo{
		Version: app.Version,
		Model:   app.Cfg.Model,
		Host:    app.Cfg.Host,
		Cwd:     app.Env.Cwd,
		Skills:  len(app.Skills.Skills),
		Mode:    app.Cfg.ModeLabel(),
		Ready:   app.Ready,
	}))
	if !app.Ready {
		fmt.Println("  " + ui.Warn("Ollama não respondeu em "+app.Cfg.Host) + ui.Faint("  ·  rode `ollama serve` e tente de novo"))
		fmt.Println()
	} else if app.Cfg.Model != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		installed, _ := app.Client.List(ctx)
		cancel()
		if !ollama.HasModel(installed, app.Cfg.Model) {
			fmt.Println("  " + ui.Warn("modelo "+app.Cfg.Model+" não instalado") + ui.Faint("  ·  baixe com /pull "+app.Cfg.Model))
			fmt.Println()
		}
	}

	var (
		mu     sync.Mutex
		cancel context.CancelFunc
	)
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		for range sigCh {
			mu.Lock()
			if cancel != nil {
				cancel()
				cancel = nil
				fmt.Println()
				ui.Note("interrompido")
			}
			mu.Unlock()
		}
	}()

	for {
		hint := ""
		if app.Agent.ContextUsed() > app.Cfg.NumCtx/2 {
			hint = fmt.Sprintf("contexto em %d%% — use /compact para resumir", app.Agent.ContextUsed()*100/app.Cfg.NumCtx)
		}
		line, err := app.Prompt.Ask(hint)
		if err != nil {
			fmt.Println()
			goodbye()
			return
		}
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "/") {
			if quit := handleCommand(app, line); quit {
				goodbye()
				return
			}
			continue
		}

		ctx, c := context.WithCancel(context.Background())
		mu.Lock()
		cancel = c
		mu.Unlock()
		if err := app.Agent.Run(ctx, line); err != nil {
			fmt.Fprintln(os.Stderr, "\n  "+ui.Err(err.Error()))
		}
		c()
		mu.Lock()
		cancel = nil
		mu.Unlock()
	}
}

func goodbye() {
	art := ui.RenderMascot("happy")
	fmt.Println()
	for _, l := range art {
		fmt.Println("  " + l)
	}
	fmt.Println("  " + ui.Muted("até a próxima. tudo local, nada saiu da sua máquina."))
	fmt.Println()
}

// runPrint executa um prompt sem interface interativa.
func runPrint(app *App, prompt string) {
	app.Agent.Raw = true
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	if err := app.Agent.Run(ctx, prompt); err != nil {
		fmt.Fprintln(os.Stderr, "erro: "+err.Error())
		os.Exit(1)
	}
}

func printHelp() {
	fmt.Print(`
  xClaude — seu Claude Code local, rodando com Ollama

  USO
    xclaude                      abre o modo interativo (instala o Ollama e baixa o modelo se faltar)
    xclaude "pergunta"           executa uma tarefa e imprime a resposta
    xclaude -p "pergunta"        idem (ideal para scripts/pipe)
    xclaude --continue           retoma a última conversa
    xclaude --resume <id>        retoma uma conversa específica
    xclaude setup                prepara tudo: instala o Ollama e baixa o modelo

  OPÇÕES
    -m, --model <nome>           modelo Ollama a usar
        --host <url>             endereço do Ollama (padrão 127.0.0.1:11434)
        --auto                   aceita edições, confirma só comandos de risco
        --full, --yolo           não pede permissão para nada (modo full)
        --normal                 pergunta antes de editar e executar
        --setup                  força o setup automático antes de começar
        --no-setup               não tenta instalar nada
        --no-color               desliga cores
        --verbose                mostra detalhes

  COMANDOS
    xclaude setup [--model nome] [--force]   setup automático
    xclaude doctor               diagnóstico do ambiente
    xclaude models               modelos instalados e recomendados
    xclaude pull <modelo>        baixa um modelo
    xclaude skills [list|show|new|path]
    xclaude init                 cria o XCLAUDE.md do projeto
    xclaude version

  DENTRO DO MODO INTERATIVO
    /help  /model  /pull  /skills  /tokens  /compact  /clear  /undo
    /init  /diff  /sessions  /resume  /mode  /doctor  /exit

  Tudo roda local. Nenhum dado sai da sua máquina.
`)
}

// handleCommand é implementado em commands.go.
