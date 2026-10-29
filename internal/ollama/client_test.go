package ollama

import (
	"encoding/json"
	"testing"
)

func TestArgsAceitaObjetoEString(t *testing.T) {
	cases := []string{
		`{"path":"a.txt"}`,
		`"{\"path\":\"a.txt\"}"`,
		`{}`,
		`null`,
	}
	for _, raw := range cases {
		var a Args
		if err := json.Unmarshal([]byte(raw), &a); err != nil {
			t.Fatalf("unmarshal de %s falhou: %v", raw, err)
		}
		if len(a) == 0 {
			t.Fatalf("args vazios para %s", raw)
		}
	}
}

func TestToolCallDecode(t *testing.T) {
	payload := `{
      "message": {
        "role": "assistant",
        "content": "",
        "tool_calls": [
          {"function": {"name": "read_file", "arguments": {"path": "main.go"}}},
          {"function": {"name": "bash", "arguments": "{\"command\":\"ls\"}"}}
        ]
      },
      "done": false
    }`
	var ch Chunk
	if err := json.Unmarshal([]byte(payload), &ch); err != nil {
		t.Fatal(err)
	}
	if len(ch.Message.ToolCalls) != 2 {
		t.Fatalf("esperado 2 chamadas, veio %d", len(ch.Message.ToolCalls))
	}
	if ch.Message.ToolCalls[0].Name() != "read_file" {
		t.Fatalf("nome = %q", ch.Message.ToolCalls[0].Name())
	}
	var args map[string]any
	if err := json.Unmarshal(ch.Message.ToolCalls[1].Function.Arguments, &args); err != nil {
		t.Fatal(err)
	}
	if args["command"] != "ls" {
		t.Fatalf("argumentos não normalizados: %v", args)
	}
}

func TestHasModel(t *testing.T) {
	models := []ModelInfo{{Name: "qwen2.5-coder:3b"}, {Name: "llama3.2:3b"}}
	if !HasModel(models, "qwen2.5-coder:3b") {
		t.Error("deveria encontrar com tag exata")
	}
	if !HasModel(models, "llama3.2") {
		t.Error("deveria encontrar sem tag")
	}
	if HasModel(models, "mistral:7b") {
		t.Error("não deveria encontrar modelo ausente")
	}
	if BaseName("qwen2.5-coder:3b") != "qwen2.5-coder" {
		t.Error("BaseName errado")
	}
}
