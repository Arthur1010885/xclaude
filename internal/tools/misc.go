package tools

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// --- use_skill -------------------------------------------------------------

func toolUseSkill() *Tool {
	return &Tool{
		Name:        "use_skill",
		ReadOnly:    true,
		Description: "Carrega as instruções completas de uma skill pelo nome. Use quando a tarefa combinar com a descrição de uma skill listada no prompt.",
		Schema: schema(map[string]any{
			"name": prop("string", "Nome exato da skill."),
		}, "name"),
		Run: func(ctx context.Context, args map[string]any, env *Env) (string, error) {
			name := str(args, "name")
			if env.Skills == nil {
				return "", fmt.Errorf("nenhuma skill carregada")
			}
			s, ok := env.Skills.Get(name)
			if !ok {
				return "", fmt.Errorf("skill %q não existe. Disponíveis: %s", name, strings.Join(env.Skills.Names(), ", "))
			}
			return fmt.Sprintf("# Skill: %s\n%s\n\n---\n%s", s.Name, s.Description, s.Body), nil
		},
	}
}

// --- todo_write ------------------------------------------------------------

func toolTodoWrite() *Tool {
	return &Tool{
		Name:        "todo_write",
		Description: "Cria ou atualiza a lista de tarefas da sessão. Use em tarefas com 3+ etapas para mostrar progresso ao usuário.",
		Schema: schema(map[string]any{
			"todos": map[string]any{
				"type":        "array",
				"description": "Lista completa de tarefas (substitui a anterior).",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"content": prop("string", "Descrição da tarefa."),
						"status":  map[string]any{"type": "string", "enum": []string{"pending", "in_progress", "done"}},
					},
					"required": []string{"content", "status"},
				},
			},
		}, "todos"),
		Run: func(ctx context.Context, args map[string]any, env *Env) (string, error) {
			raw, ok := args["todos"].([]any)
			if !ok {
				return "", fmt.Errorf("'todos' deve ser uma lista")
			}
			env.Todos = env.Todos[:0]
			for _, item := range raw {
				m, ok := item.(map[string]any)
				if !ok {
					continue
				}
				t := Todo{Content: str(m, "content"), Status: str(m, "status")}
				if t.Content == "" {
					continue
				}
				if t.Status == "" {
					t.Status = "pending"
				}
				env.Todos = append(env.Todos, t)
			}
			done := 0
			for _, t := range env.Todos {
				if t.Status == "done" {
					done++
				}
			}
			return fmt.Sprintf("lista atualizada: %d tarefa(s), %d concluída(s)", len(env.Todos), done), nil
		},
	}
}

// --- web_fetch -------------------------------------------------------------

var tagRe = regexp.MustCompile(`(?s)<(script|style)[^>]*>.*?</(script|style)>`)
var anyTag = regexp.MustCompile(`(?s)<[^>]+>`)
var spaces = regexp.MustCompile(`[ \t]+`)

func toolWebFetch() *Tool {
	return &Tool{
		Name:        "web_fetch",
		ReadOnly:    true,
		Description: "Baixa uma URL e devolve o texto limpo (HTML é convertido em texto). Útil para ler documentação.",
		Schema: schema(map[string]any{
			"url":       prop("string", "URL http(s) completa."),
			"max_chars": prop("integer", "Limite de caracteres retornados. Padrão 12000."),
		}, "url"),
		Run: func(ctx context.Context, args map[string]any, env *Env) (string, error) {
			url := strings.TrimSpace(str(args, "url"))
			if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
				return "", fmt.Errorf("URL precisa começar com http:// ou https://")
			}
			maxChars := num(args, "max_chars", 12000)
			cctx, cancel := context.WithTimeout(ctx, 25*time.Second)
			defer cancel()
			req, err := http.NewRequestWithContext(cctx, http.MethodGet, url, nil)
			if err != nil {
				return "", err
			}
			req.Header.Set("User-Agent", "xclaude/1.0 (+https://github.com/Arthur1010885/xclaude)")
			req.Header.Set("Accept", "text/html,text/plain,application/json")
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				return "", err
			}
			defer resp.Body.Close()
			body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
			if err != nil {
				return "", err
			}
			text := string(body)
			ct := resp.Header.Get("Content-Type")
			if strings.Contains(ct, "html") {
				text = tagRe.ReplaceAllString(text, " ")
				text = anyTag.ReplaceAllString(text, " ")
				text = strings.ReplaceAll(text, "&nbsp;", " ")
				text = strings.ReplaceAll(text, "&amp;", "&")
				text = strings.ReplaceAll(text, "&lt;", "<")
				text = strings.ReplaceAll(text, "&gt;", ">")
				text = strings.ReplaceAll(text, "&quot;", `"`)
			}
			lines := strings.Split(text, "\n")
			var cleaned []string
			for _, l := range lines {
				l = strings.TrimSpace(spaces.ReplaceAllString(l, " "))
				if l == "" {
					continue
				}
				cleaned = append(cleaned, l)
			}
			text = strings.Join(cleaned, "\n")
			if len(text) > maxChars {
				text = text[:maxChars] + "\n… (truncado)"
			}
			return fmt.Sprintf("HTTP %d · %s\n\n%s", resp.StatusCode, url, text), nil
		},
	}
}
