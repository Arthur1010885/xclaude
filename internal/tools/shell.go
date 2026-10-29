package tools

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/Arthur1010885/xclaude/internal/tokens"
)

const maxShellOutput = 20000

func toolBash() *Tool {
	return &Tool{
		Name: "bash",
		Description: "Executa um comando de shell na pasta do projeto e devolve a saída combinada. " +
			"Use para rodar testes, builds, git e inspeção de ambiente. Comandos destrutivos pedem confirmação.",
		Schema: schema(map[string]any{
			"command":     prop("string", "Comando a executar."),
			"timeout":     prop("integer", "Timeout em segundos (padrão 120, máximo 900)."),
			"description": prop("string", "Descrição curta em 5 palavras do que o comando faz."),
		}, "command"),
		Run: func(ctx context.Context, args map[string]any, env *Env) (string, error) {
			command := strings.TrimSpace(str(args, "command"))
			if command == "" {
				return "", fmt.Errorf("comando vazio")
			}
			timeout := num(args, "timeout", env.Cfg.BashTimeout)
			if timeout <= 0 {
				timeout = 120
			}
			if timeout > 900 {
				timeout = 900
			}
			cctx, cancel := context.WithTimeout(ctx, time.Duration(timeout)*time.Second)
			defer cancel()

			name, shellArgs := shellCommand(command)
			cmd := exec.CommandContext(cctx, name, shellArgs...)
			cmd.Dir = env.Cwd
			cmd.Env = append(os.Environ(), "XCLAUDE=1", "TERM=dumb", "NO_COLOR=1", "CI=1")

			var buf bytes.Buffer
			cmd.Stdout = &buf
			cmd.Stderr = &buf
			err := cmd.Run()

			out := buf.String()
			if len(out) > maxShellOutput {
				out = tokens.TruncateMiddle(out, maxShellOutput)
			}
			out = strings.TrimRight(out, "\n")

			if cctx.Err() == context.DeadlineExceeded {
				return fmt.Sprintf("(timeout de %ds)\n%s", timeout, out), nil
			}
			if err != nil {
				code := -1
				if ee, ok := err.(*exec.ExitError); ok {
					code = ee.ExitCode()
				}
				if out == "" {
					out = err.Error()
				}
				return fmt.Sprintf("(exit %d)\n%s", code, out), nil
			}
			if out == "" {
				out = "(sem saída)"
			}
			return out, nil
		},
		Preview: func(args map[string]any, env *Env) string {
			return "$ " + str(args, "command")
		},
	}
}

// shellCommand escolhe o interpretador adequado à plataforma.
func shellCommand(command string) (string, []string) {
	if runtime.GOOS == "windows" {
		if p, err := exec.LookPath("pwsh"); err == nil {
			return p, []string{"-NoProfile", "-NonInteractive", "-Command", command}
		}
		if p, err := exec.LookPath("powershell"); err == nil {
			return p, []string{"-NoProfile", "-NonInteractive", "-Command", command}
		}
		if p, err := exec.LookPath("bash"); err == nil {
			return p, []string{"-lc", command}
		}
		return "cmd", []string{"/C", command}
	}
	if p, err := exec.LookPath("bash"); err == nil {
		return p, []string{"-lc", command}
	}
	return "/bin/sh", []string{"-c", command}
}

// IsRiskyCommand sinaliza comandos que merecem confirmação explícita.
func IsRiskyCommand(cmd string) bool {
	low := strings.ToLower(cmd)
	risky := []string{
		"rm -rf", "rm -fr", "rmdir /s", "del /f", "format ", "mkfs", "dd if=",
		"git push", "git reset --hard", "git clean -", "git checkout --",
		"npm publish", "cargo publish", "pip install --upgrade",
		"shutdown", "reboot", "kill -9", "pkill", "chmod -r 777",
		"> /dev/sd", "drop database", "truncate table", ":(){", "sudo ",
	}
	for _, r := range risky {
		if strings.Contains(low, r) {
			return true
		}
	}
	return false
}
