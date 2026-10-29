package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/Arthur1010885/xclaude/internal/config"
	"github.com/Arthur1010885/xclaude/internal/models"
	"github.com/Arthur1010885/xclaude/internal/ollama"
	"github.com/Arthur1010885/xclaude/internal/skills"
	"github.com/Arthur1010885/xclaude/internal/tokens"
	"github.com/Arthur1010885/xclaude/internal/ui"
)

// --- doctor ----------------------------------------------------------------

func runDoctor() {
	ui.InitTheme(false)
	_ = config.EnsureDirs()
	if _, err := os.Stat(config.Path()); err != nil {
		if c := config.Default(); c != nil {
			_ = c.Save()
		}
	}
	if entries, err := os.ReadDir(config.SkillsDir()); err == nil && len(entries) == 0 {
		_, _ = skills.Seed(config.SkillsDir())
	}
	cfg, err := config.Load()
	if err != nil {
		fmt.Println("  " + ui.Err("config inválido: "+err.Error()))
		return
	}
	cwd, _ := os.Getwd()

	fmt.Println()
	fmt.Println("  " + ui.Gradient("xclaude doctor", ui.HexAccent, ui.HexAccent2))
	fmt.Println()

	check := func(ok bool, label, detail string) {
		icon := ui.OK(ui.G("✓", "ok"))
		if !ok {
			icon = ui.Err(ui.G("✗", "x"))
		}
		fmt.Printf("  %s %-28s %s\n", icon, ui.Paint(ui.HexText, label), ui.Muted(detail))
	}

	// Config
	_, statErr := os.Stat(config.Path())
	check(statErr == nil, "config", config.Path())
	check(true, "estado", config.Home())
	check(true, "sistema", fmt.Sprintf("%s/%s · %d GB RAM · %s", runtime.GOOS, runtime.GOARCH, models.TotalRAMGB(), runtime.Version()))

	// Ollama
	client := ollama.New(cfg.Host)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	ver, verr := client.Version(ctx)
	cancel()
	check(verr == nil, "ollama", func() string {
		if verr != nil {
			return "não respondeu em " + cfg.Host + " — rode `ollama serve`"
		}
		return "v" + ver + " em " + cfg.Host
	}())

	var installed []ollama.ModelInfo
	if verr == nil {
		ctx, cancel = context.WithTimeout(context.Background(), 3*time.Second)
		installed, _ = client.List(ctx)
		cancel()
	}
	check(len(installed) > 0, "modelos instalados", fmt.Sprintf("%d", len(installed)))
	check(cfg.Model != "" && ollama.HasModel(installed, cfg.Model), "modelo configurado", func() string {
		if cfg.Model == "" {
			return "nenhum — use /model"
		}
		if ollama.HasModel(installed, cfg.Model) {
			return cfg.Model + " (pronto)"
		}
		return cfg.Model + " (não instalado: xclaude pull " + cfg.Model + ")"
	}())

	// Skills
	reg := skills.Load(config.SkillsDir(), cwd)
	check(len(reg.Skills) > 0, "skills", fmt.Sprintf("%d em %s", len(reg.Skills), config.SkillsDir()))

	// Git
	_, gitErr := exec.LookPath("git")
	_, repoErr := os.Stat(filepath.Join(cwd, ".git"))
	check(gitErr == nil, "git", func() string {
		if gitErr != nil {
			return "não encontrado no PATH"
		}
		if repoErr != nil {
			return "instalado (esta pasta não é um repositório)"
		}
		return "instalado (repositório detectado)"
	}())

	// Sessões
	sess, _ := os.ReadDir(config.SessionsDir())
	check(true, "sessões salvas", fmt.Sprintf("%d", len(sess)))
	check(true, "contexto padrão", tokens.Format(cfg.NumCtx)+" tokens · modo "+string(cfg.PermissionMode))

	fmt.Println()
	if verr != nil {
		fmt.Println("  " + ui.Warn("próximo passo: rode `xclaude setup` para instalar o Ollama e baixar um modelo automaticamente"))
	} else if !ollama.HasModel(installed, cfg.Model) {
		fmt.Println("  " + ui.Warn("próximo passo: xclaude setup  (ou xclaude pull "+models.Recommended().Name+")"))
	} else {
		fmt.Println("  " + ui.OK("tudo pronto.") + ui.Faint("  rode `xclaude` para começar."))
	}
	fmt.Println()
}

// --- models ----------------------------------------------------------------

func runModels() {
	ui.InitTheme(false)
	cfg, _ := config.Load()
	client := ollama.New(cfg.Host)
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	installed, err := client.List(ctx)
	if err != nil {
		fmt.Println("  " + ui.Err(err.Error()))
		fmt.Println("  " + ui.Faint("o Ollama está rodando? `ollama serve`"))
		return
	}
	fmt.Println()
	if len(installed) > 0 {
		var rows [][]string
		for _, m := range installed {
			mark := " "
			if m.Name == cfg.Model {
				mark = ui.OK(ui.G("●", "*"))
			}
			rows = append(rows, []string{mark, ui.Paint(ui.HexText, m.Name), humanGB(m.Size), m.Details.ParameterSize, m.Details.QuantizationLevel})
		}
		ui.Table([]string{"", "instalado", "tamanho", "params", "quant"}, rows)
	} else {
		fmt.Println("  " + ui.Warn("nenhum modelo instalado"))
	}
	fmt.Println()
	rec := models.Recommended()
	var rows [][]string
	for _, e := range models.Catalog {
		mark := " "
		if e.Name == rec.Name {
			mark = ui.Accent2(ui.G("★", "*"))
		}
		state := ui.Faint("—")
		if ollama.HasModel(installed, e.Name) {
			state = ui.OK("instalado")
		}
		rows = append(rows, []string{mark, ui.Paint(ui.HexText, e.Name), e.Size, e.RAM, state, ui.Faint(e.Note)})
	}
	fmt.Println("  " + ui.Faint("catálogo (★ = recomendado para esta máquina)"))
	ui.Table([]string{"", "modelo", "download", "RAM", "estado", "por quê"}, rows)
	fmt.Println("\n  " + ui.Faint("baixe com: xclaude pull <modelo>"))
	fmt.Println()
}

// --- pull ------------------------------------------------------------------

func runPull(args []string) {
	ui.InitTheme(false)
	if len(args) == 0 {
		fmt.Println("  uso: xclaude pull qwen2.5-coder:3b")
		fmt.Println("  " + ui.Faint("veja opções com: xclaude models"))
		return
	}
	cfg, _ := config.Load()
	client := ollama.New(cfg.Host)
	pullModel(client, args[0])
}

func pullModel(client *ollama.Client, name string) {
	fmt.Println()
	fmt.Println("  " + ui.Accent(ui.G("↓ ", ">> ")) + "baixando " + ui.Paint(ui.HexText, name))
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Hour)
	defer cancel()

	last := time.Now()
	started := time.Now()
	err := client.Pull(ctx, name, func(st ollama.PullStatus) {
		if time.Since(last) < 120*time.Millisecond && st.Status != "success" {
			return
		}
		last = time.Now()
		if st.Total > 0 {
			pct := int(float64(st.Completed) / float64(st.Total) * 100)
			bar := tokens.Bar(pct, 100, 26)
			fmt.Printf("\r\x1b[2K  %s %s %3d%%  %s / %s  %s",
				ui.Accent(ui.G("⠿", "*")), ui.Paint(ui.HexAccent2, bar), pct,
				humanGB(st.Completed), humanGB(st.Total), ui.Faint(st.Status))
		} else {
			fmt.Printf("\r\x1b[2K  %s %s", ui.Accent(ui.G("⠿", "*")), ui.Muted(st.Status))
		}
	})
	fmt.Print("\r\x1b[2K")
	if err != nil {
		fmt.Println("  " + ui.Err("falhou: "+err.Error()))
		return
	}
	fmt.Println("  " + ui.OK(ui.G("✓ ", "ok ")) + ui.Paint(ui.HexText, name) + ui.Faint(fmt.Sprintf("  pronto em %.1fs", time.Since(started).Seconds())))
	fmt.Println("  " + ui.Faint("ative com: /model "+name))
	fmt.Println()
}

// --- skills ----------------------------------------------------------------

func runSkills(args []string) {
	ui.InitTheme(false)
	cwd, _ := os.Getwd()
	sub := "list"
	if len(args) > 0 {
		sub = args[0]
	}
	reg := skills.Load(config.SkillsDir(), cwd)

	switch sub {
	case "list", "ls":
		if len(reg.Skills) == 0 {
			fmt.Println("  nenhuma skill. Rode `xclaude skills seed`.")
			return
		}
		fmt.Println()
		var rows [][]string
		for _, s := range reg.Skills {
			rows = append(rows, []string{ui.Paint(ui.HexText, s.Name), ui.Faint(s.Source), ui.Muted(s.Description)})
		}
		ui.Table([]string{"skill", "origem", "descrição"}, rows)
		fmt.Println("\n  " + ui.Faint("pasta global: "+config.SkillsDir()))
		fmt.Println("  " + ui.Faint("pasta do projeto: "+filepath.Join(cwd, ".xclaude", "skills")))
		fmt.Println()

	case "show", "cat":
		if len(args) < 2 {
			fmt.Println("  uso: xclaude skills show <nome>")
			return
		}
		s, ok := reg.Get(args[1])
		if !ok {
			fmt.Println("  " + ui.Err("skill não encontrada: "+args[1]))
			return
		}
		fmt.Println()
		fmt.Println("  " + ui.Style(ui.HexText, true, s.Name) + "  " + ui.Faint(s.Path))
		fmt.Println()
		for _, l := range strings.Split(s.Body, "\n") {
			fmt.Println("  " + l)
		}
		fmt.Println()

	case "new", "create":
		name := ""
		if len(args) > 1 {
			name = args[1]
		}
		if name == "" {
			fmt.Println("  uso: xclaude skills new <nome> [\"descrição\"]")
			return
		}
		desc := ""
		if len(args) > 2 {
			desc = strings.Join(args[2:], " ")
		}
		path, err := skills.Create(config.SkillsDir(), name, desc, "")
		if err != nil {
			fmt.Println("  " + ui.Err(err.Error()))
			return
		}
		fmt.Println("  " + ui.OK(ui.G("✓ ", "ok ")) + "skill criada em " + path)
		fmt.Println("  " + ui.Faint("edite o arquivo e ela aparece automaticamente na próxima sessão"))

	case "path":
		fmt.Println(config.SkillsDir())

	case "seed":
		n, err := skills.Seed(config.SkillsDir())
		if err != nil {
			fmt.Println("  " + ui.Err(err.Error()))
			return
		}
		fmt.Printf("  %s %d skills instaladas em %s\n", ui.OK(ui.G("✓", "ok")), n, config.SkillsDir())

	default:
		fmt.Println("  uso: xclaude skills [list|show <nome>|new <nome>|path|seed]")
	}
}

// --- init ------------------------------------------------------------------

func runInit() {
	ui.InitTheme(false)
	cwd, _ := os.Getwd()
	runInitIn(cwd)
}

func runInitIn(cwd string) {
	path := filepath.Join(cwd, "XCLAUDE.md")
	if _, err := os.Stat(path); err == nil {
		fmt.Println("  " + ui.Warn("XCLAUDE.md já existe: "+path))
		return
	}
	name := filepath.Base(cwd)
	content := fmt.Sprintf(`# %s

<!-- Memória do projeto para o xClaude. Ele lê este arquivo em toda sessão. -->

## O que é
Descreva em 2 linhas o objetivo do projeto.

## Stack
- linguagem:
- framework:
- banco:

## Comandos
- build: 
- testes: 
- lint: 

## Convenções
- estilo de código:
- nomes de branch/commit:
- pastas importantes:

## Cuidados
- arquivos gerados que não devem ser editados:
- segredos e variáveis de ambiente:
`, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		fmt.Println("  " + ui.Err(err.Error()))
		return
	}
	fmt.Println("  " + ui.OK(ui.G("✓ ", "ok ")) + "criado " + path)
	fmt.Println("  " + ui.Faint("preencha as seções: o agente passa a respeitar essas regras"))
}
