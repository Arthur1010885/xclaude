package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNormalize(t *testing.T) {
	c := &Config{Host: "127.0.0.1:11434", NumCtx: -5, MaxSteps: 0, BashTimeout: 0, PermissionMode: "x"}
	c.Normalize()
	if c.Host != "http://127.0.0.1:11434" {
		t.Fatalf("host = %q", c.Host)
	}
	if c.NumCtx != Default().NumCtx || c.MaxSteps != Default().MaxSteps || c.BashTimeout != Default().BashTimeout {
		t.Fatalf("defaults não aplicados: %+v", c)
	}
	if c.PermissionMode != ModeAsk {
		t.Fatalf("modo inválido deveria virar ask, veio %q", c.PermissionMode)
	}
	c.Host = "http://localhost:11434/"
	c.Normalize()
	if c.Host != "http://localhost:11434" {
		t.Fatalf("barra final não removida: %q", c.Host)
	}
}

func TestAllowDeny(t *testing.T) {
	c := Default()
	if !c.Allowed("read_file") {
		t.Fatal("read_file deveria estar liberada por padrão")
	}
	c.AllowTool("bash")
	if !c.Allowed("bash") {
		t.Fatal("bash deveria estar liberada após AllowTool")
	}
	c.AllowTool("bash")
	count := 0
	for _, a := range c.Allow {
		if a == "bash" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("AllowTool duplicou entradas: %v", c.Allow)
	}
	c.Deny = []string{"bash"}
	if !c.Denied("bash") {
		t.Fatal("Denied não reconheceu a lista")
	}
}

func TestSaveELoad(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XCLAUDE_HOME", dir)
	c := Default()
	c.Model = "qwen2.5-coder:3b"
	c.Temperature = 0.5
	if err := c.Save(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "config.json")); err != nil {
		t.Fatalf("config não gravado: %v", err)
	}
	got, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if got.Model != "qwen2.5-coder:3b" || got.Temperature != 0.5 {
		t.Fatalf("config relido errado: %+v", got)
	}
	if Home() != dir {
		t.Fatalf("XCLAUDE_HOME ignorado: %q", Home())
	}
}

func TestSetPermissionMode(t *testing.T) {
	c := Default()
	if err := c.SetPermissionMode("yolo"); err != nil || c.PermissionMode != ModeYolo {
		t.Fatalf("modo yolo não aplicado: %v", err)
	}
	if err := c.SetPermissionMode("invalido"); err == nil {
		t.Fatal("modo inválido deveria retornar erro")
	}
}
