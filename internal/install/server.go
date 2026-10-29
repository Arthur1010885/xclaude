package install

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// IsRunning informa se a API do Ollama responde no host informado.
func IsRunning(ctx context.Context, host string) bool {
	ctx, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(host, "/")+"/api/version", nil)
	if err != nil {
		return false
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode < 400
}

// StartServer sobe `ollama serve` em segundo plano, escrevendo o log em
// <home>/ollama.log. Não bloqueia e não mantém o processo filho preso ao CLI.
func StartServer(path, home string) error {
	if err := os.MkdirAll(home, 0o755); err != nil {
		return err
	}
	logPath := filepath.Join(home, "ollama.log")
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		logFile = nil
	}

	cmd := exec.Command(path, "serve")
	cmd.SysProcAttr = detachAttr()
	cmd.Stdin = nil
	if logFile != nil {
		cmd.Stdout = logFile
		cmd.Stderr = logFile
	}
	env := os.Environ()
	if !hasEnv(env, "OLLAMA_HOST") {
		env = append(env, "OLLAMA_HOST=127.0.0.1:11434")
	}
	cmd.Env = env

	if err := cmd.Start(); err != nil {
		if logFile != nil {
			logFile.Close()
		}
		return fmt.Errorf("não consegui iniciar `ollama serve`: %v", err)
	}
	go func() {
		_ = cmd.Wait()
		if logFile != nil {
			logFile.Close()
		}
	}()
	return nil
}

func hasEnv(env []string, key string) bool {
	for _, e := range env {
		if strings.HasPrefix(e, key+"=") {
			return true
		}
	}
	return false
}

// WaitReady espera a API ficar disponível, tentando subir o servidor se preciso.
func WaitReady(ctx context.Context, host, binary, home string, timeout time.Duration, log Logger) error {
	deadline := time.Now().Add(timeout)
	triedStart := false
	for time.Now().Before(deadline) {
		if IsRunning(ctx, host) {
			return nil
		}
		if !triedStart && binary != "" {
			triedStart = true
			if log != nil {
				log("iniciando o servidor do Ollama em segundo plano")
			}
			if err := StartServer(binary, home); err != nil && log != nil {
				log(err.Error())
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
	return fmt.Errorf("o Ollama não respondeu em %s. Rode `ollama serve` manualmente (log em ~/.xclaude/ollama.log)", host)
}
