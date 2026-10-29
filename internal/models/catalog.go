// Package models mantém o catálogo de modelos locais recomendados,
// priorizando modelos que rodam bem em CPU sem travar a máquina.
package models

import (
	"os"
	"runtime"
	"strconv"
	"strings"
)

// Entry descreve um modelo do catálogo.
type Entry struct {
	Name  string
	Size  string
	RAM   string
	Tools bool
	Note  string
}

// Catalog lista modelos testados com o xClaude, do mais leve ao mais capaz.
var Catalog = []Entry{
	{"qwen2.5-coder:1.5b", "986 MB", "4 GB", true, "ultra leve, responde rápido até em notebook antigo"},
	{"qwen2.5-coder:3b", "1.9 GB", "8 GB", true, "melhor equilíbrio qualidade/CPU — recomendado"},
	{"llama3.2:3b", "2.0 GB", "8 GB", true, "conversa geral + ferramentas, ótimo em português"},
	{"phi4-mini:3.8b", "2.5 GB", "8 GB", true, "raciocínio curto e bom em instruções"},
	{"qwen3:4b", "2.6 GB", "12 GB", true, "raciocínio com modo thinking, mais lento em CPU"},
	{"qwen2.5-coder:7b", "4.7 GB", "16 GB", true, "qualidade alta, use se tiver folga de RAM"},
	{"deepseek-coder:6.7b", "3.8 GB", "16 GB", false, "forte em código, sem tool calling confiável"},
}

// Preference é a ordem usada para escolher automaticamente um modelo instalado.
var Preference = []string{
	"qwen2.5-coder:7b", "qwen2.5-coder:3b", "qwen3:4b", "llama3.2:3b",
	"qwen2.5-coder:1.5b", "phi4-mini:3.8b", "qwen2.5:3b", "qwen2.5-coder:14b",
	"llama3.1:8b", "mistral:7b", "codellama:7b",
}

// Recommended devolve o modelo sugerido para a máquina atual.
func Recommended() Entry {
	ram := TotalRAMGB()
	switch {
	case ram >= 32:
		return Catalog[5] // 7b
	case ram >= 16:
		return Catalog[1] // 3b, com folga para o 7b
	case ram >= 8:
		return Catalog[1]
	default:
		return Catalog[0]
	}
}

// TotalRAMGB tenta descobrir a memória total da máquina.
func TotalRAMGB() int {
	if runtime.GOOS == "linux" {
		data, err := os.ReadFile("/proc/meminfo")
		if err == nil {
			for _, line := range strings.Split(string(data), "\n") {
				if strings.HasPrefix(line, "MemTotal:") {
					fields := strings.Fields(line)
					if len(fields) >= 2 {
						kb, err := strconv.Atoi(fields[1])
						if err == nil {
							return kb / 1024 / 1024
						}
					}
				}
			}
		}
	}
	return 8
}

// Find procura um modelo no catálogo. O nome exato (com tag) tem prioridade;
// só depois cai para a comparação pela família do modelo.
func Find(name string) (Entry, bool) {
	name = strings.TrimSpace(name)
	for _, e := range Catalog {
		if e.Name == name {
			return e, true
		}
	}
	base := name
	if i := strings.Index(base, ":"); i > 0 {
		base = base[:i]
	}
	for _, e := range Catalog {
		eb := e.Name
		if i := strings.Index(eb, ":"); i > 0 {
			eb = eb[:i]
		}
		if eb == base {
			return e, true
		}
	}
	return Entry{}, false
}
