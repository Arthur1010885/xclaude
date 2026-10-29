// Package ollama fala com a API local do Ollama (/api/chat, /api/tags, /api/pull).
package ollama

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

// Args aceita argumentos de tool call como objeto JSON ou string JSON.
type Args json.RawMessage

// UnmarshalJSON normaliza as duas formas usadas pelos modelos locais.
func (a *Args) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if len(b) == 0 || string(b) == "null" {
		*a = Args("{}")
		return nil
	}
	if b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		s = strings.TrimSpace(s)
		if s == "" {
			s = "{}"
		}
		if !json.Valid([]byte(s)) {
			*a = Args("{}")
			return nil
		}
		*a = Args(s)
		return nil
	}
	if !json.Valid(b) {
		*a = Args("{}")
		return nil
	}
	*a = Args(b)
	return nil
}

// ToolCall é uma chamada de ferramenta emitida pelo modelo.
type ToolCall struct {
	ID       string `json:"id,omitempty"`
	Function struct {
		Name      string `json:"name"`
		Arguments Args   `json:"arguments"`
	} `json:"function"`
}

// Name devolve o nome da função chamada.
func (t ToolCall) Name() string { return t.Function.Name }

// Message é uma mensagem do protocolo de chat.
type Message struct {
	Role      string     `json:"role"`
	Content   string     `json:"content"`
	Thinking  string     `json:"thinking,omitempty"`
	ToolCalls []ToolCall `json:"tool_calls,omitempty"`
	ToolName  string     `json:"tool_name,omitempty"`
	Images    []string   `json:"images,omitempty"`
}

// Tool descreve uma ferramenta no formato aceito pelo Ollama/OpenAI.
type Tool struct {
	Type     string      `json:"type"`
	Function FunctionDef `json:"function"`
}

// FunctionDef é o schema JSON de uma ferramenta.
type FunctionDef struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}

// ChatRequest é o corpo de /api/chat.
type ChatRequest struct {
	Model     string         `json:"model"`
	Messages  []Message      `json:"messages"`
	Tools     []Tool         `json:"tools,omitempty"`
	Stream    bool           `json:"stream"`
	Options   map[string]any `json:"options,omitempty"`
	Format    string         `json:"format,omitempty"`
	KeepAlive string         `json:"keep_alive,omitempty"`
}

// Chunk é um pedaço do stream de resposta.
type Chunk struct {
	Message    Message `json:"message"`
	Done       bool    `json:"done"`
	DoneReason string  `json:"done_reason"`
	PromptEval int     `json:"prompt_eval_count"`
	EvalCount  int     `json:"eval_count"`
	EvalDur    int64   `json:"eval_duration"`
	PromptDur  int64   `json:"prompt_eval_duration"`
	TotalDur   int64   `json:"total_duration"`
}

// ModelInfo descreve um modelo instalado.
type ModelInfo struct {
	Name       string    `json:"name"`
	Model      string    `json:"model"`
	Size       int64     `json:"size"`
	Digest     string    `json:"digest"`
	ModifiedAt time.Time `json:"modified_at"`
	Details    struct {
		Family            string `json:"family"`
		ParameterSize     string `json:"parameter_size"`
		QuantizationLevel string `json:"quantization_level"`
	} `json:"details"`
}

// PullStatus é uma linha de progresso de download.
type PullStatus struct {
	Status    string `json:"status"`
	Digest    string `json:"digest"`
	Total     int64  `json:"total"`
	Completed int64  `json:"completed"`
}

// Running é um modelo carregado na memória.
type Running struct {
	Name      string    `json:"name"`
	Model     string    `json:"model"`
	Size      int64     `json:"size"`
	SizeVRAM  int64     `json:"size_vram"`
	ExpiresAt time.Time `json:"expires_at"`
}

// Client é o cliente HTTP do Ollama.
type Client struct {
	Host string
	HTTP *http.Client
}

// New cria um cliente apontando para o host informado.
func New(host string) *Client {
	return &Client{
		Host: strings.TrimRight(host, "/"),
		HTTP: &http.Client{
			Timeout: 0,
			Transport: &http.Transport{
				Proxy:               http.ProxyFromEnvironment,
				DialContext:         (&net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
				MaxIdleConns:        10,
				IdleConnTimeout:     90 * time.Second,
				TLSHandshakeTimeout: 10 * time.Second,
			},
		},
	}
}

func (c *Client) do(ctx context.Context, method, path string, body any) (*http.Response, error) {
	var rdr io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		rdr = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.Host+path, rdr)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("não consegui falar com o Ollama em %s (%v). Ele está rodando? Tente `ollama serve`.", c.Host, err)
	}
	if resp.StatusCode >= 400 {
		defer resp.Body.Close()
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		var e struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(msg, &e) == nil && e.Error != "" {
			return nil, fmt.Errorf("%s", e.Error)
		}
		return nil, fmt.Errorf("Ollama respondeu %d: %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	return resp, nil
}

// ChatStream executa /api/chat em modo streaming, chamando fn a cada pedaço.
func (c *Client) ChatStream(ctx context.Context, req ChatRequest, fn func(Chunk) error) error {
	req.Stream = true
	resp, err := c.do(ctx, http.MethodPost, "/api/chat", req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		var ch Chunk
		if err := json.Unmarshal(line, &ch); err != nil {
			continue
		}
		if ch.Message.Content != "" || ch.Message.Thinking != "" || len(ch.Message.ToolCalls) > 0 || ch.Done {
			if err := fn(ch); err != nil {
				return err
			}
		}
		if ch.Done {
			return nil
		}
	}
	if err := sc.Err(); err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	return sc.Err()
}

// Chat executa uma chamada sem streaming (usada para resumos e títulos).
func (c *Client) Chat(ctx context.Context, req ChatRequest) (Message, error) {
	req.Stream = false
	resp, err := c.do(ctx, http.MethodPost, "/api/chat", req)
	if err != nil {
		return Message{}, err
	}
	defer resp.Body.Close()
	var out struct {
		Message Message `json:"message"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return Message{}, err
	}
	return out.Message, nil
}

// List devolve os modelos instalados.
func (c *Client) List(ctx context.Context) ([]ModelInfo, error) {
	resp, err := c.do(ctx, http.MethodGet, "/api/tags", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var out struct {
		Models []ModelInfo `json:"models"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return out.Models, nil
}

// Running devolve os modelos carregados na memória.
func (c *Client) Running(ctx context.Context) ([]Running, error) {
	resp, err := c.do(ctx, http.MethodGet, "/api/ps", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var out struct {
		Models []Running `json:"models"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return out.Models, nil
}

// Version devolve a versão do servidor Ollama.
func (c *Client) Version(ctx context.Context) (string, error) {
	resp, err := c.do(ctx, http.MethodGet, "/api/version", nil)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var out struct {
		Version string `json:"version"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	return out.Version, nil
}

// Pull baixa um modelo reportando o progresso.
func (c *Client) Pull(ctx context.Context, model string, fn func(PullStatus)) error {
	resp, err := c.do(ctx, http.MethodPost, "/api/pull", map[string]any{"model": model, "stream": true})
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		var st PullStatus
		if err := json.Unmarshal(sc.Bytes(), &st); err != nil {
			continue
		}
		if fn != nil {
			fn(st)
		}
		if st.Status == "success" {
			return nil
		}
	}
	return sc.Err()
}

// Delete remove um modelo instalado.
func (c *Client) Delete(ctx context.Context, model string) error {
	resp, err := c.do(ctx, http.MethodDelete, "/api/delete", map[string]any{"model": model})
	if err != nil {
		return err
	}
	return resp.Body.Close()
}

// Show devolve metadados detalhados de um modelo.
func (c *Client) Show(ctx context.Context, model string) (map[string]any, error) {
	resp, err := c.do(ctx, http.MethodPost, "/api/show", map[string]any{"model": model})
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var out map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return out, nil
}

// HasModel informa se o modelo (com ou sem tag) está instalado.
func HasModel(models []ModelInfo, name string) bool {
	if name == "" {
		return false
	}
	for _, m := range models {
		if m.Name == name || m.Model == name {
			return true
		}
		if !strings.Contains(name, ":") && (m.Name == name+":latest" || strings.HasPrefix(m.Name, name+":")) {
			return true
		}
	}
	return false
}

// BaseName remove a tag de um modelo.
func BaseName(name string) string {
	if i := strings.Index(name, ":"); i > 0 {
		return name[:i]
	}
	return name
}
