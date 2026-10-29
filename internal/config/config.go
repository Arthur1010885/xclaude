// Package config carrega e persiste as preferências do xClaude.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Version é injetada no build via -ldflags.
var Version = "0.1.0"

// PermissionMode define o nível de autonomia das ferramentas.
type PermissionMode string

const (
	// ModeAsk pede confirmação para qualquer ferramenta que altere arquivos ou rode comandos.
	ModeAsk PermissionMode = "ask"
	// ModeAuto confirma apenas comandos de shell destrutivos, edições passam direto.
	ModeAuto PermissionMode = "auto"
	// ModeYolo nunca pergunta.
	ModeYolo PermissionMode = "yolo"
)

// Config é o arquivo ~/.xclaude/config.json.
type Config struct {
	Host           string         `json:"host"`
	Model          string         `json:"model"`
	Temperature    float64        `json:"temperature"`
	TopP           float64        `json:"top_p"`
	NumCtx         int            `json:"num_ctx"`
	NumThread      int            `json:"num_thread"`
	NumPredict     int            `json:"num_predict"`
	KeepAlive      string         `json:"keep_alive"`
	PermissionMode PermissionMode `json:"permission_mode"`
	AutoCompact    bool           `json:"auto_compact"`
	CompactAt      float64        `json:"compact_at"`
	MaxSteps       int            `json:"max_steps"`
	BashTimeout    int            `json:"bash_timeout"`
	ShowThinking   bool           `json:"show_thinking"`
	ShowMascot     bool           `json:"show_mascot"`
	ShowTokens     bool           `json:"show_tokens"`
	Allow          []string       `json:"allow"`
	Deny           []string       `json:"deny"`
	Theme          string         `json:"theme"`
	TrustedDirs    []string       `json:"trusted_dirs"`
}

// IsTrusted diz se a pasta já foi aprovada pelo usuário.
func (c *Config) IsTrusted(dir string) bool {
	dir = filepath.Clean(dir)
	for _, t := range c.TrustedDirs {
		if filepath.Clean(t) == dir {
			return true
		}
	}
	return false
}

// Trust marca a pasta como confiável e persiste.
func (c *Config) Trust(dir string) error {
	dir = filepath.Clean(dir)
	if c.IsTrusted(dir) {
		return nil
	}
	c.TrustedDirs = append(c.TrustedDirs, dir)
	return c.Save()
}

// Untrust remove a pasta da lista de confiáveis.
func (c *Config) Untrust(dir string) error {
	dir = filepath.Clean(dir)
	out := c.TrustedDirs[:0]
	for _, t := range c.TrustedDirs {
		if filepath.Clean(t) != dir {
			out = append(out, t)
		}
	}
	c.TrustedDirs = out
	return c.Save()
}

// Default devolve a configuração padrão, afinada para modelos pequenos em CPU.
func Default() *Config {
	host := "http://127.0.0.1:11434"
	if v := os.Getenv("OLLAMA_HOST"); v != "" {
		host = v
	}
	return &Config{
		Host:           host,
		Model:          "",
		Temperature:    0.2,
		TopP:           0.9,
		NumCtx:         16384,
		NumThread:      0,
		NumPredict:     -1,
		KeepAlive:      "15m",
		PermissionMode: ModeAsk,
		AutoCompact:    true,
		CompactAt:      0.78,
		MaxSteps:       24,
		BashTimeout:    120,
		ShowThinking:   true,
		ShowMascot:     true,
		ShowTokens:     true,
		Allow:          []string{"read_file", "list_dir", "glob", "grep", "todo_write", "use_skill", "web_fetch"},
		Deny:           []string{},
		Theme:          "claude",
	}
}

// Home devolve o diretório de estado do xClaude.
func Home() string {
	if v := os.Getenv("XCLAUDE_HOME"); v != "" {
		return v
	}
	h, err := os.UserHomeDir()
	if err != nil || h == "" {
		h = "."
	}
	return filepath.Join(h, ".xclaude")
}

// Path é o caminho do config.json.
func Path() string { return filepath.Join(Home(), "config.json") }

// SessionsDir guarda as conversas.
func SessionsDir() string { return filepath.Join(Home(), "sessions") }

// SkillsDir guarda as skills globais.
func SkillsDir() string { return filepath.Join(Home(), "skills") }

// HistoryPath é o histórico de linhas digitadas.
func HistoryPath() string { return filepath.Join(Home(), "history") }

// LogPath é o arquivo de log de eventos.
func LogPath() string { return filepath.Join(Home(), "xclaude.log") }

// EnsureDirs cria a árvore de diretórios necessária.
func EnsureDirs() error {
	for _, d := range []string{Home(), SessionsDir(), SkillsDir(), filepath.Join(Home(), "backups")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	return nil
}

// Load lê o config do disco, aplicando defaults para campos ausentes.
func Load() (*Config, error) {
	cfg := Default()
	data, err := os.ReadFile(Path())
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, err
	}
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("config.json inválido: %w", err)
	}
	cfg.Normalize()
	return cfg, nil
}

// Normalize corrige valores fora de faixa.
func (c *Config) Normalize() {
	d := Default()
	if c.Host == "" {
		c.Host = d.Host
	}
	c.Host = strings.TrimRight(c.Host, "/")
	if !strings.HasPrefix(c.Host, "http") {
		c.Host = "http://" + c.Host
	}
	if c.NumCtx <= 0 {
		c.NumCtx = d.NumCtx
	}
	if c.MaxSteps <= 0 {
		c.MaxSteps = d.MaxSteps
	}
	if c.BashTimeout <= 0 {
		c.BashTimeout = d.BashTimeout
	}
	if c.CompactAt <= 0 || c.CompactAt > 0.95 {
		c.CompactAt = d.CompactAt
	}
	if c.Temperature < 0 {
		c.Temperature = 0
	}
	if c.KeepAlive == "" {
		c.KeepAlive = d.KeepAlive
	}
	switch c.PermissionMode {
	case ModeAsk, ModeAuto, ModeYolo:
	default:
		c.PermissionMode = ModeAsk
	}
	if c.Theme == "" {
		c.Theme = d.Theme
	}
}

// Save grava o config no disco.
func (c *Config) Save() error {
	if err := EnsureDirs(); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(Path(), append(data, '\n'), 0o644)
}

// SetPermissionMode valida e aplica um modo de permissão.
func (c *Config) SetPermissionMode(m string) error {
	switch strings.ToLower(strings.TrimSpace(m)) {
	case "ask", "normal", "padrao", "padrão", "default", "perguntar":
		c.PermissionMode = ModeAsk
	case "auto", "automatico", "automático":
		c.PermissionMode = ModeAuto
	case "yolo", "full", "total", "completo", "livre":
		c.PermissionMode = ModeYolo
	default:
		return fmt.Errorf("modo inválido %q (use full, normal ou auto)", m)
	}
	return nil
}

// ModeLabel devolve o nome amigável do modo para a interface.
func (c *Config) ModeLabel() string {
	if c.PermissionMode == ModeYolo {
		return "full"
	}
	return string(c.PermissionMode)
}

// Allowed informa se uma ferramenta está na lista de auto-aprovação.
func (c *Config) Allowed(tool string) bool {
	for _, t := range c.Allow {
		if t == tool {
			return true
		}
	}
	return false
}

// Denied informa se uma ferramenta está bloqueada.
func (c *Config) Denied(tool string) bool {
	for _, t := range c.Deny {
		if t == tool {
			return true
		}
	}
	return false
}

// AllowTool adiciona uma ferramenta à lista de auto-aprovação (sem duplicar).
func (c *Config) AllowTool(tool string) {
	if !c.Allowed(tool) {
		c.Allow = append(c.Allow, tool)
	}
}

// Shell devolve o shell padrão da plataforma.
func Shell() string {
	if runtime.GOOS == "windows" {
		return "powershell"
	}
	if s := os.Getenv("SHELL"); s != "" {
		return s
	}
	return "/bin/sh"
}
