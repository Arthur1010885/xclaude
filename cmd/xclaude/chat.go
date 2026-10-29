package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Arthur1010885/xclaude/internal/agent"
	"github.com/Arthur1010885/xclaude/internal/config"
	"github.com/Arthur1010885/xclaude/internal/session"
	"github.com/Arthur1010885/xclaude/internal/skills"
	"github.com/Arthur1010885/xclaude/internal/ui"
)

// cmdChat atende /chat, /chat new e /chat list.
func cmdChat(app *App, args []string) {
	if len(args) == 0 {
		ui.Note("uso: /chat new [pasta]  ·  /chat list")
		fmt.Println("  " + ui.Faint("sem argumento: escolhe a pasta interativamente e começa uma conversa nova"))
		return
	}
	switch strings.ToLower(args[0]) {
	case "new", "novo", "nova", "n":
		newChat(app, strings.Join(args[1:], " "))
	case "list", "lista", "ls":
		cmdSessions(app)
	default:
		// /chat <pasta> é atalho para /chat new <pasta>
		newChat(app, strings.Join(args, " "))
	}
}

// newChat abre uma conversa nova numa pasta escolhida, pedindo confiança como
// o Claude Code faz antes de deixar o agente mexer nos arquivos.
func newChat(app *App, target string) {
	dir := strings.TrimSpace(target)
	if dir == "" {
		dir = askFolder(app)
		if dir == "" {
			return
		}
	}
	dir = expandPath(app, dir)
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		fmt.Println("  " + ui.Err("pasta inválida: "+dir))
		return
	}

	if !app.Cfg.IsTrusted(dir) {
		if !askTrust(app, dir) {
			ui.Note("cancelado — nada foi alterado")
			return
		}
		if err := app.Cfg.Trust(dir); err != nil {
			ui.Note("não consegui salvar a confiança: " + err.Error())
		}
	}

	startChat(app, dir)
}

// startChat troca o diretório, recarrega skills e abre sessão nova.
func startChat(app *App, dir string) {
	if err := os.Chdir(dir); err == nil {
		app.Env.Cwd = dir
	}
	app.Skills = skills.Load(config.SkillsDir(), dir)
	app.Env.Skills = app.Skills

	sess := session.New(app.Cfg.Model, dir)
	app.Session = sess
	app.Agent.Load(sess)
	app.Agent.Skills = app.Skills
	app.Agent.System = agent.BuildSystemPrompt(app.Cfg, app.Env, app.Skills)

	fmt.Println()
	fmt.Println("  " + ui.OK(ui.G("✓", "ok")) + " " + ui.Style(ui.HexText, true, "nova conversa") +
		ui.Faint("  ·  "+dir))
	if len(app.Skills.Skills) > 0 {
		fmt.Println("  " + ui.Faint(fmt.Sprintf("%d skills carregadas · sessão %s", len(app.Skills.Skills), sess.ID)))
	}
	fmt.Println()
}

// askFolder mostra a pasta atual, as subpastas e lê o caminho desejado.
func askFolder(app *App) string {
	cwd := app.Env.Cwd
	fmt.Println()
	fmt.Println("  " + ui.Faint("pasta atual") + "  " + ui.Paint(ui.HexText, cwd))

	if subs := subdirs(cwd); len(subs) > 0 {
		var linhas []string
		for i, s := range subs {
			linhas = append(linhas, fmt.Sprintf("%s %s", ui.Accent2(fmt.Sprintf("[%d]", i+1)), ui.Muted(s)))
		}
		fmt.Println("  " + ui.Faint("subpastas") + "   " + strings.Join(linhas, "  "))
	}

	resp, err := app.Prompt.Ask("pasta da nova conversa (Enter = atual, número = subpasta, ~ = home)")
	if err != nil {
		return ""
	}
	resp = strings.TrimSpace(resp)
	if resp == "" {
		return cwd
	}
	if n, ok := atoiSafe(resp); ok {
		if subs := subdirs(cwd); n >= 1 && n <= len(subs) {
			return filepath.Join(cwd, subs[n-1])
		}
	}
	return resp
}

// askTrust é a pergunta de confiança, igual à do Claude Code.
func askTrust(app *App, dir string) bool {
	fmt.Println()
	fmt.Println("  " + ui.Warn("Confiar nos arquivos desta pasta?"))
	fmt.Println("  " + ui.Paint(ui.HexText, dir))
	fmt.Println("  " + ui.Faint("o agente vai poder ler, editar e executar comandos aqui."))
	resp, err := app.Prompt.Ask("confiar? [S/n]")
	if err != nil {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(resp)) {
	case "", "s", "sim", "y", "yes":
		ui.Note("pasta confiável: " + dir)
		return true
	default:
		return false
	}
}

// cmdTrust lista, adiciona e remove pastas confiáveis.
func cmdTrust(app *App, args []string) {
	switch {
	case len(args) == 0:
		if len(app.Cfg.TrustedDirs) == 0 {
			ui.Note("nenhuma pasta confiável registrada — /chat new pergunta na primeira vez")
			return
		}
		ui.Table([]string{"pasta confiável"}, func() [][]string {
			var out [][]string
			for _, d := range app.Cfg.TrustedDirs {
				out = append(out, []string{ui.Paint(ui.HexText, d)})
			}
			return out
		}())
	case strings.ToLower(args[0]) == "rm" || strings.ToLower(args[0]) == "remove":
		dir := expandPath(app, strings.Join(args[1:], " "))
		if err := app.Cfg.Untrust(dir); err != nil {
			fmt.Println("  " + ui.Err(err.Error()))
			return
		}
		ui.Note("removida da lista: " + dir)
	default:
		dir := expandPath(app, strings.Join(args, " "))
		if err := app.Cfg.Trust(dir); err != nil {
			fmt.Println("  " + ui.Err(err.Error()))
			return
		}
		ui.Note("pasta confiável: " + dir)
	}
}

func expandPath(app *App, p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return app.Env.Cwd
	}
	if p == "~" || strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			p = filepath.Join(home, strings.TrimPrefix(p, "~"))
		}
	}
	if !filepath.IsAbs(p) {
		p = filepath.Join(app.Env.Cwd, p)
	}
	return filepath.Clean(p)
}

func subdirs(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		out = append(out, e.Name())
	}
	sort.Strings(out)
	if len(out) > 6 {
		out = out[:6]
	}
	return out
}

func atoiSafe(s string) (int, bool) {
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, false
		}
		n = n*10 + int(r-'0')
	}
	return n, s != ""
}
