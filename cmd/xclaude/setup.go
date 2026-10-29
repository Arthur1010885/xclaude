package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/Arthur1010885/xclaude/internal/agent"
	"github.com/Arthur1010885/xclaude/internal/config"
	"github.com/Arthur1010885/xclaude/internal/install"
	"github.com/Arthur1010885/xclaude/internal/models"
	"github.com/Arthur1010885/xclaude/internal/ollama"
	"github.com/Arthur1010885/xclaude/internal/tokens"
	"github.com/Arthur1010885/xclaude/internal/ui"
)

var setupHTTP = &http.Client{}

// setupOptions controla o assistente de primeira execução.
type setupOptions struct {
	Model     string
	Force     bool
	SkipModel bool
}

// runSetup deixa o ambiente pronto: Ollama instalado, servidor no ar e um
// modelo baixado. Sem root e sem perguntas.
func runSetup(app *App, opts setupOptions) bool {
	fmt.Println()
	fmt.Println("  " + ui.Gradient("preparando o ambiente", ui.HexAccent, ui.HexAccent2) + ui.Faint("  ·  tudo local, sem root"))
	fmt.Println()

	ctx := context.Background()

	// 1. Ollama instalado?
	binary, hasBinary := install.Find(config.Home())
	if opts.Force && hasBinary {
		ui.Note("reinstalando o Ollama (--force)")
		hasBinary = false
	}
	if !hasBinary {
		step("instalando o Ollama")
		path, installed, err := install.Ensure(ctx, install.Options{
			Home: config.Home(),
			Log: func(msg string) {
				fmt.Printf("\r\x1b[2K  %s %s", ui.Faint("·"), ui.Muted(msg))
			},
			Progress: func(label string, done, total int64) {
				drawDownload(label, done, total)
			},
			Client: setupHTTP,
		})
		fmt.Print("\r\x1b[2K")
		if err != nil {
			fmt.Println("  " + ui.Err("✗ não consegui instalar o Ollama: "+err.Error()))
			fmt.Println("  " + ui.Faint("  instale manualmente em https://ollama.com/download e rode `xclaude setup` de novo"))
			return false
		}
		binary = path
		if installed {
			fmt.Println("  " + ui.OK("✓ ") + "Ollama instalado em " + ui.Paint(ui.HexText, binary))
		} else {
			fmt.Println("  " + ui.OK("✓ ") + "Ollama encontrado: " + ui.Paint(ui.HexText, binary))
		}
	} else {
		fmt.Println("  " + ui.OK("✓ ") + "Ollama já instalado " + ui.Faint(binary))
	}

	// 2. servidor no ar
	if install.IsRunning(ctx, app.Cfg.Host) {
		fmt.Println("  " + ui.OK("✓ ") + "servidor respondendo em " + ui.Faint(app.Cfg.Host))
	} else {
		step("subindo o servidor do Ollama")
		if err := install.WaitReady(ctx, app.Cfg.Host, binary, config.Home(), 45*time.Second, func(m string) {
			fmt.Println("  " + ui.Faint("· ") + ui.Muted(m))
		}); err != nil {
			fmt.Println("  " + ui.Err("✗ "+err.Error()))
			return false
		}
		fmt.Println("  " + ui.OK("✓ ") + "servidor no ar em " + ui.Faint(app.Cfg.Host))
	}

	if opts.SkipModel {
		return true
	}

	// 3. modelo
	client := app.Client
	if client == nil {
		client = ollama.New(app.Cfg.Host)
		app.Client = client
	}
	listCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	installedModels, err := client.List(listCtx)
	cancel()
	if err != nil {
		fmt.Println("  " + ui.Err("✗ não consegui listar os modelos: "+err.Error()))
		return false
	}

	target := opts.Model
	switch {
	case target != "":
		// respeita o pedido explícito
	case app.Cfg.Model != "" && ollama.HasModel(installedModels, app.Cfg.Model):
		target = app.Cfg.Model
	case app.Cfg.Model != "" && len(installedModels) == 0:
		target = app.Cfg.Model
	case len(installedModels) > 0:
		target = installedModels[0].Name
	default:
		target = models.Recommended().Name
	}

	if ollama.HasModel(installedModels, target) {
		entry, ok := models.Find(target)
		note := "pronto para uso"
		if ok && entry.Note != "" {
			note = entry.Note
		}
		fmt.Println("  " + ui.OK("✓ ") + "modelo " + ui.Paint(ui.HexText, target) + ui.Faint("  "+note))
	} else {
		detail := ""
		if entry, ok := models.Find(target); ok {
			detail = fmt.Sprintf("  %s · pede ~%s de RAM", entry.Size, entry.RAM)
		}
		step("baixando o modelo " + target + detail)
		if err := pullWithProgress(client, target); err != nil {
			fmt.Println("  " + ui.Err("✗ falha ao baixar o modelo: "+err.Error()))
			return false
		}
		fmt.Println("  " + ui.OK("✓ ") + "modelo " + ui.Paint(ui.HexText, target) + " instalado")
	}

	app.Cfg.Model = target
	if err := app.Cfg.Save(); err != nil {
		fmt.Println("  " + ui.Warn("não consegui salvar a configuração: "+err.Error()))
	}
	if app.Agent != nil {
		app.Agent.Cfg = app.Cfg
		if p := rebuildSystemPrompt(app); p != "" {
			app.Agent.System = p
		}
	}

	fmt.Println()
	fmt.Println("  " + ui.OK("tudo pronto.") + ui.Faint("  digite sua tarefa e pressione Enter."))
	fmt.Println()
	return true
}

// rebuildSystemPrompt recalcula o prompt de sistema depois do setup.
func rebuildSystemPrompt(app *App) string {
	if app.Env == nil || app.Skills == nil {
		return ""
	}
	return agent.BuildSystemPrompt(app.Cfg, app.Env, app.Skills)
}

func step(label string) {
	fmt.Printf("\n  %s %s\n", ui.Accent(ui.G("▸", ">")), ui.Style(ui.HexText, true, label))
}

// drawDownload desenha a barra de progresso do download do Ollama.
func drawDownload(label string, done, total int64) {
	if total <= 0 {
		fmt.Printf("\r\x1b[2K  %s %s %s", ui.Accent(ui.G("⠿", "*")), ui.Muted(label), ui.Faint(humanGB(done)))
		return
	}
	pct := int(done * 100 / total)
	bar := tokens.Bar(pct, 100, 28)
	fmt.Printf("\r\x1b[2K  %s %s %3d%%  %s / %s", ui.Accent(ui.G("⠿", "*")), ui.Paint(ui.HexAccent2, bar), pct, humanGB(done), humanGB(total))
}

// pullWithProgress baixa um modelo mostrando barra de progresso.
func pullWithProgress(client *ollama.Client, name string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Hour)
	defer cancel()
	last := time.Time{}
	err := client.Pull(ctx, name, func(st ollama.PullStatus) {
		if time.Since(last) < 120*time.Millisecond && st.Status != "success" {
			return
		}
		last = time.Now()
		if st.Total > 0 {
			pct := int(float64(st.Completed) / float64(st.Total) * 100)
			fmt.Printf("\r\x1b[2K  %s %s %3d%%  %s / %s  %s",
				ui.Accent(ui.G("⠿", "*")), ui.Paint(ui.HexAccent2, tokens.Bar(pct, 100, 24)), pct,
				humanGB(st.Completed), humanGB(st.Total), ui.Faint(st.Status))
			return
		}
		fmt.Printf("\r\x1b[2K  %s %s", ui.Accent(ui.G("⠿", "*")), ui.Muted(st.Status))
	})
	fmt.Print("\r\x1b[2K")
	return err
}

// autoSetup roda o assistente quando o ambiente ainda não está pronto.
func autoSetup(app *App, forced bool) bool {
	if !forced && app.Ready {
		return true
	}
	if !runSetup(app, setupOptions{}) {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	app.Ready = install.IsRunning(ctx, app.Cfg.Host)
	cancel()
	return app.Ready
}

// setupCmd atende `xclaude setup`.
func setupCmd(args []string) {
	ui.InitTheme(false)
	cfg, err := config.Load()
	if err != nil {
		fmt.Println("  " + ui.Err(err.Error()))
		return
	}
	if err := config.EnsureDirs(); err != nil {
		fmt.Println("  " + ui.Err(err.Error()))
		return
	}
	opts := setupOptions{}
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--model", "-m":
			if i+1 < len(args) {
				opts.Model = args[i+1]
				i++
			}
		case "--force":
			opts.Force = true
		case "--skip-model":
			opts.SkipModel = true
		case "--help", "-h":
			fmt.Println("  uso: xclaude setup [--model nome] [--force] [--skip-model]")
			return
		}
	}
	app := &App{Cfg: cfg, Client: ollama.New(cfg.Host), Version: version}
	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	app.Ready = install.IsRunning(ctx, cfg.Host)
	cancel()
	if !runSetup(app, opts) {
		os.Exit(1)
	}
}
