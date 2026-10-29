// Package agent implementa o laço conversacional: prompt, streaming, ferramentas
// e compactação de contexto.
package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/Arthur1010885/xclaude/internal/config"
	"github.com/Arthur1010885/xclaude/internal/ollama"
	"github.com/Arthur1010885/xclaude/internal/session"
	"github.com/Arthur1010885/xclaude/internal/skills"
	"github.com/Arthur1010885/xclaude/internal/tokens"
	"github.com/Arthur1010885/xclaude/internal/tools"
	"github.com/Arthur1010885/xclaude/internal/ui"
)

// Agent conduz a conversa com o modelo local.
type Agent struct {
	Cfg      *config.Config
	Client   *ollama.Client
	Registry *tools.Registry
	Env      *tools.Env
	Skills   *skills.Registry
	Prompt   *ui.Prompt
	Sess     *session.Session
	Messages []ollama.Message
	System   string
	Verbose  bool
	Raw      bool
}

// New cria um agente para a sessão informada.
func New(cfg *config.Config, client *ollama.Client, reg *skills.Registry, env *tools.Env, prompt *ui.Prompt, sess *session.Session) *Agent {
	a := &Agent{
		Cfg:      cfg,
		Client:   client,
		Registry: tools.NewRegistry(),
		Env:      env,
		Skills:   reg,
		Prompt:   prompt,
		Sess:     sess,
	}
	if sess != nil && len(sess.Messages) > 0 {
		a.Messages = append([]ollama.Message{}, sess.Messages...)
	}
	a.System = BuildSystemPrompt(cfg, env, reg)
	return a
}

// Reset limpa o histórico mantendo o prompt de sistema.
func (a *Agent) Reset() {
	a.Messages = nil
	if a.Sess != nil {
		a.Sess.Messages = nil
	}
}

// Load troca a sessão ativa.
func (a *Agent) Load(s *session.Session) {
	a.Sess = s
	a.Messages = append([]ollama.Message{}, s.Messages...)
	if s.Model != "" {
		a.Cfg.Model = s.Model
	}
}

// Save persiste a sessão atual.
func (a *Agent) Save() {
	if a.Sess == nil {
		return
	}
	a.Sess.Messages = a.Messages
	a.Sess.Model = a.Cfg.Model
	if err := a.Sess.Save(config.SessionsDir()); err != nil && a.Verbose {
		ui.Note("não consegui salvar a sessão: " + err.Error())
	}
}

// ContextUsed estima os tokens em uso na janela.
func (a *Agent) ContextUsed() int {
	return tokens.MessagesTokens(a.Messages) + tokens.Estimate(a.System)
}

// Run executa um turno completo do usuário, incluindo chamadas de ferramentas.
func (a *Agent) Run(ctx context.Context, input string) error {
	if a.Cfg.Model == "" {
		return fmt.Errorf("nenhum modelo configurado. Use /model ou `xclaude pull qwen2.5-coder:3b`")
	}
	a.Messages = append(a.Messages, ollama.Message{Role: "user", Content: input})
	defer a.Save()

	started := time.Now()
	totalIn, totalOut := 0, 0

	for step := 0; step < a.Cfg.MaxSteps; step++ {
		if err := a.maybeCompact(ctx); err != nil {
			ui.Note("compactação falhou: " + err.Error())
		}

		req := ollama.ChatRequest{
			Model:     a.Cfg.Model,
			Messages:  append([]ollama.Message{{Role: "system", Content: a.System}}, a.Messages...),
			Tools:     a.Registry.Specs(),
			Stream:    true,
			KeepAlive: a.Cfg.KeepAlive,
			Options: map[string]any{
				"temperature": a.Cfg.Temperature,
				"top_p":       a.Cfg.TopP,
				"num_ctx":     a.Cfg.NumCtx,
				"num_predict": a.Cfg.NumPredict,
			},
		}
		if a.Cfg.NumThread > 0 {
			req.Options["num_thread"] = a.Cfg.NumThread
		}

		var (
			content  strings.Builder
			thinking strings.Builder
			calls    []ollama.ToolCall
			gotFirst bool
			evalTok  int
			prompt   int
		)

		var sp *ui.Spinner
		stream := ui.NewStream(io.Discard)
		if !a.Raw {
			sp = ui.StartSpinner("pensando")
			stream = ui.NewStream(os.Stdout)
		}

		err := a.Client.ChatStream(ctx, req, func(ch ollama.Chunk) error {
			if ch.Message.Thinking != "" {
				if !gotFirst {
					if sp != nil {
						sp.Stop()
					}
					gotFirst = true
					if a.Cfg.ShowThinking && !a.Raw {
						fmt.Fprint(os.Stdout, "  "+ui.Faint(ui.G("∴ ", ".. ")))
					}
				}
				thinking.WriteString(ch.Message.Thinking)
				if a.Cfg.ShowThinking && !a.Raw {
					fmt.Fprint(os.Stdout, ui.Faint(strings.ReplaceAll(ch.Message.Thinking, "\n", "\n  ")))
				}
			}
			if ch.Message.Content != "" {
				if !gotFirst {
					if sp != nil {
						sp.Stop()
					}
					gotFirst = true
					if thinking.Len() > 0 && !a.Raw {
						fmt.Fprintln(os.Stdout)
					}
				}
				content.WriteString(ch.Message.Content)
				if a.Raw {
					fmt.Fprint(os.Stdout, ch.Message.Content)
				} else {
					stream.WriteString(ch.Message.Content)
				}
			}
			if len(ch.Message.ToolCalls) > 0 {
				calls = append(calls, ch.Message.ToolCalls...)
			}
			if ch.PromptEval > 0 {
				prompt = ch.PromptEval
			}
			if ch.EvalCount > 0 {
				evalTok = ch.EvalCount
			}
			return nil
		})
		if sp != nil {
			sp.Stop()
		}
		if !a.Raw {
			stream.Flush()
		}
		if content.Len() > 0 || (thinking.Len() > 0 && !a.Raw) {
			fmt.Fprintln(os.Stdout)
		}

		if err != nil {
			a.Messages = a.Messages[:len(a.Messages)-1]
			return a.friendlyError(err)
		}

		totalIn += prompt
		totalOut += evalTok

		assistant := ollama.Message{Role: "assistant", Content: content.String(), ToolCalls: calls}
		a.Messages = append(a.Messages, assistant)

		if len(calls) == 0 {
			a.printStatus(started, totalIn, totalOut)
			return nil
		}

		for _, call := range calls {
			result, ok := a.execTool(ctx, call)
			a.Messages = append(a.Messages, ollama.Message{
				Role:     "tool",
				Content:  result,
				ToolName: call.Name(),
			})
			_ = ok
		}
	}

	ui.Note(fmt.Sprintf("limite de %d passos atingido; interrompendo", a.Cfg.MaxSteps))
	a.printStatus(started, totalIn, totalOut)
	return nil
}

func (a *Agent) printStatus(started time.Time, in, out int) {
	if !a.Cfg.ShowTokens || a.Raw {
		return
	}
	ui.StatusBar(ui.Stats{
		Elapsed:  time.Since(started),
		InTokens: in,
		OutTok:   out,
		CtxUsed:  a.ContextUsed(),
		CtxMax:   a.Cfg.NumCtx,
		Model:    a.Cfg.Model,
	})
}

// execTool aplica permissões, mostra progresso e executa uma ferramenta.
func (a *Agent) execTool(ctx context.Context, call ollama.ToolCall) (string, bool) {
	name := call.Name()
	if name == "" {
		return "erro: chamada de ferramenta sem nome", false
	}
	t, ok := a.Registry.Get(name)
	if !ok {
		return fmt.Sprintf("erro: ferramenta %q não existe. Disponíveis: %s", name, strings.Join(a.Registry.Names(), ", ")), false
	}

	args := map[string]any{}
	if len(call.Function.Arguments) > 0 {
		if err := json.Unmarshal(call.Function.Arguments, &args); err != nil {
			return fmt.Sprintf("erro: argumentos inválidos para %s: %v", name, err), false
		}
	}

	summary := toolSummary(name, args, a.Env)
	if !a.Raw {
		ui.ToolStart(name, summary)
	}

	if !a.approve(t, args) {
		ui.Note("ação recusada pelo usuário")
		return "o usuário recusou esta ação; não repita sem pedir outra abordagem", false
	}

	start := time.Now()
	// Timeout de segurança por ferramenta (bash já tem o seu).
	tctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()

	out, err := t.Run(tctx, args, a.Env)
	elapsed := time.Since(start)
	if err != nil {
		msg := "erro: " + err.Error()
		if !a.Raw {
			ui.ToolResult(msg, false, elapsed)
		}
		return msg, false
	}
	if out == "" {
		out = "(ok, sem saída)"
	}
	out = tokens.TruncateMiddle(out, 30000)
	if !a.Raw {
		ui.ToolResult(out, true, elapsed)
		a.renderTodos()
	}
	return out, true
}

func (a *Agent) renderTodos() {
	if len(a.Env.Todos) == 0 {
		return
	}
	var b strings.Builder
	for _, t := range a.Env.Todos {
		switch t.Status {
		case "done":
			b.WriteString("  " + ui.OK(ui.G("☑ ", "[x] ")) + ui.Faint(t.Content) + "\n")
		case "in_progress":
			b.WriteString("  " + ui.Warn(ui.G("◐ ", "[~] ")) + ui.Paint(ui.HexText, t.Content) + "\n")
		default:
			b.WriteString("  " + ui.Faint(ui.G("☐ ", "[ ] ")+t.Content) + "\n")
		}
	}
	fmt.Fprint(os.Stdout, b.String())
}

// approve decide se a ferramenta pode rodar, pedindo confirmação quando preciso.
func (a *Agent) approve(t *tools.Tool, args map[string]any) bool {
	if a.Cfg.Denied(t.Name) {
		ui.Note("ferramenta bloqueada pela configuração: " + t.Name)
		return false
	}
	if a.Cfg.Allowed(t.Name) || t.ReadOnly {
		return true
	}
	needsAsk := false
	switch a.Cfg.PermissionMode {
	case config.ModeYolo:
		needsAsk = false
	case config.ModeAuto:
		needsAsk = t.Name == "bash" && tools.IsRiskyCommand(str(args, "command"))
	default:
		needsAsk = true
	}
	if !needsAsk {
		return true
	}

	// Mostra o que vai acontecer antes de perguntar.
	switch t.Name {
	case "write_file", "edit_file":
		if path, oldText, newText, ok := tools.PreviewEdit(t.Name, args, a.Env); ok {
			ui.Note("vou alterar " + path)
			ui.PrintDiff(oldText, newText, 3, 40)
		}
	case "bash":
		fmt.Fprintf(os.Stdout, "  %s %s\n", ui.Faint("$"), ui.Paint(ui.HexText, str(args, "command")))
	}

	choice := a.Prompt.ConfirmChoice("permitir " + t.Name + "?")
	switch choice {
	case 0:
		return true
	case 2:
		a.Cfg.AllowTool(t.Name)
		_ = a.Cfg.Save()
		ui.Note("sempre permitido: " + t.Name)
		return true
	default:
		return false
	}
}

func str(m map[string]any, k string) string {
	if v, ok := m[k].(string); ok {
		return v
	}
	return ""
}

func toolSummary(name string, args map[string]any, env *tools.Env) string {
	short := func(s string, n int) string {
		r := []rune(s)
		if len(r) <= n {
			return s
		}
		return string(r[:n]) + "…"
	}
	switch name {
	case "read_file":
		return str(args, "path")
	case "write_file", "edit_file":
		return str(args, "path")
	case "list_dir":
		if p := str(args, "path"); p != "" {
			return p
		}
		return "."
	case "glob":
		return str(args, "pattern")
	case "grep":
		return "/" + short(str(args, "pattern"), 40) + "/"
	case "bash":
		return short(str(args, "command"), 70)
	case "use_skill":
		return str(args, "name")
	case "todo_write":
		if list, ok := args["todos"].([]any); ok {
			return fmt.Sprintf("%d tarefas", len(list))
		}
		return ""
	case "web_fetch":
		return short(str(args, "url"), 60)
	}
	return ""
}

// friendlyError traduz erros comuns do Ollama em instruções acionáveis.
func (a *Agent) friendlyError(err error) error {
	msg := err.Error()
	low := strings.ToLower(msg)
	switch {
	case strings.Contains(low, "does not support tools"):
		return fmt.Errorf("o modelo %s não suporta ferramentas. Troque para um modelo com tool calling (ex: qwen2.5-coder:3b, llama3.2:3b) com /model", a.Cfg.Model)
	case strings.Contains(low, "not found"):
		return fmt.Errorf("modelo %s não está instalado. Rode: xclaude pull %s", a.Cfg.Model, a.Cfg.Model)
	case strings.Contains(low, "context length"), strings.Contains(low, "too long"):
		return fmt.Errorf("contexto estourou a janela de %d tokens. Use /compact ou aumente num_ctx no config", a.Cfg.NumCtx)
	case strings.Contains(low, "connection refused"), strings.Contains(low, "não consegui falar"):
		return fmt.Errorf("Ollama não está respondendo em %s. Inicie com `ollama serve`", a.Cfg.Host)
	}
	return err
}

// maybeCompact resume o histórico quando ele se aproxima do limite da janela.
func (a *Agent) maybeCompact(ctx context.Context) error {
	if !a.Cfg.AutoCompact || len(a.Messages) < 8 {
		return nil
	}
	used := a.ContextUsed()
	limit := int(float64(a.Cfg.NumCtx) * a.Cfg.CompactAt)
	if used < limit {
		return nil
	}
	ui.Note(fmt.Sprintf("contexto em %s/%s tokens, compactando…", tokens.Format(used), tokens.Format(a.Cfg.NumCtx)))
	return a.Compact(ctx)
}

// Compact resume as mensagens antigas em um bloco de contexto.
func (a *Agent) Compact(ctx context.Context) error {
	if len(a.Messages) < 6 {
		return fmt.Errorf("histórico curto demais para compactar")
	}
	keep := 4
	head := a.Messages[:len(a.Messages)-keep]
	tail := a.Messages[len(a.Messages)-keep:]

	var transcript strings.Builder
	for _, m := range head {
		content := m.Content
		if m.Role == "tool" {
			content = tokens.TruncateMiddle(content, 800)
		}
		if len(content) > 2000 {
			content = tokens.TruncateMiddle(content, 2000)
		}
		fmt.Fprintf(&transcript, "[%s] %s\n", m.Role, content)
	}

	prompt := `Resuma a conversa abaixo em tópicos objetivos, preservando:
- o objetivo do usuário e decisões tomadas;
- arquivos criados/editados (caminho e o que mudou);
- comandos executados e resultados relevantes;
- erros conhecidos e o que falta fazer.
Seja compacto (máximo 400 palavras). Responda em português.

Conversa:
` + tokens.TruncateMiddle(transcript.String(), 24000)

	msg, err := a.Client.Chat(ctx, ollama.ChatRequest{
		Model:    a.Cfg.Model,
		Messages: []ollama.Message{{Role: "user", Content: prompt}},
		Stream:   false,
		Options: map[string]any{
			"temperature": 0.1,
			"num_ctx":     a.Cfg.NumCtx,
			"num_predict": 700,
		},
	})
	if err != nil {
		return err
	}
	summary := strings.TrimSpace(msg.Content)
	if summary == "" {
		return fmt.Errorf("resumo vazio")
	}
	a.Messages = append([]ollama.Message{{
		Role:    "system",
		Content: "Contexto compactado da conversa anterior:\n" + summary,
	}}, tail...)
	a.Save()
	ui.Note(fmt.Sprintf("contexto compactado: %s → %s tokens", tokens.Format(tokens.MessagesTokens(head)), tokens.Format(a.ContextUsed())))
	return nil
}
