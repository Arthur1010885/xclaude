package main

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/Arthur1010885/xclaude/internal/ui"
)

// appsConhecidos mapeia o que aparece no processo para o nome amigável.
var appsConhecidos = []struct{ match, nome string }{
	{"afterfx", "After Effects"},
	{"after effects", "After Effects"},
	{"premiere", "Premiere Pro"},
	{"photoshop", "Photoshop"},
	{"illustrator", "Illustrator"},
	{"media encoder", "Media Encoder"},
	{"capcut", "CapCut"},
	{"jianying", "CapCut (JianYing)"},
}

// detectApps lista os programas criativos abertos agora.
func detectApps() []string {
	var saida string
	switch runtime.GOOS {
	case "windows":
		out, err := exec.Command("tasklist", "/FO", "CSV", "/NH").Output()
		if err == nil {
			saida = string(out)
		}
	default:
		out, err := exec.Command("ps", "-Ao", "comm=").Output()
		if err == nil {
			saida = string(out)
		}
	}
	low := strings.ToLower(saida)
	var nomes []string
	vistos := map[string]bool{}
	for _, a := range appsConhecidos {
		if strings.Contains(low, a.match) && !vistos[a.nome] {
			vistos[a.nome] = true
			nomes = append(nomes, a.nome)
		}
	}
	return nomes
}

// cmdBridge injeta o pedido no agente com a skill certa e os apps detectados.
//
//	/adobe  <pedido>   After Effects, Premiere, Photoshop, Illustrator
//	/capcut <pedido>   CapCut / JianYing
//	/motion <pedido>   motion graphics em código (ffmpeg, HTML, Remotion)
func cmdBridge(app *App, kind, arg string) {
	if strings.TrimSpace(arg) == "" {
		switch kind {
		case "adobe":
			ui.Note("uso: /adobe <o que editar>   ex.: /adobe anima o logo em 3s com easing suave")
		case "capcut":
			ui.Note("uso: /capcut <o que montar>   ex.: /capcut corta os 3 clipes e legenda")
		default:
			ui.Note("uso: /motion <o que animar>   ex.: /motion gráfico de barras com os números do CSV")
		}
		return
	}

	abertos := detectApps()
	if len(abertos) > 0 {
		fmt.Println("  " + ui.Faint("programas abertos") + "  " + ui.Paint(ui.HexAccent2, strings.Join(abertos, ", ")))
	} else {
		fmt.Println("  " + ui.Faint("nenhum programa criativo aberto — vou gerar os arquivos mesmo assim"))
	}

	prompt := buildBridgePrompt(kind, arg, abertos)
	fmt.Println("  " + ui.Faint("skill") + "  " + ui.Paint(ui.HexText, skillDoBridge(kind)) + ui.Faint("  ·  arquivos em ./motion/"))
	fmt.Println()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	if err := app.Agent.Run(ctx, prompt); err != nil {
		fmt.Println("  " + ui.Err(err.Error()))
	}
}

func skillDoBridge(kind string) string {
	switch kind {
	case "adobe":
		return "adobe-suite"
	case "capcut":
		return "capcut"
	default:
		return "motion-graphics"
	}
}

func buildBridgePrompt(kind, arg string, abertos []string) string {
	lista := "nenhum"
	if len(abertos) > 0 {
		lista = strings.Join(abertos, ", ")
	}
	switch kind {
	case "adobe":
		return fmt.Sprintf(`Use a skill adobe-suite para atender este pedido: %s

Programas Adobe abertos agora: %s.

Entregue em ./motion/:
1. o script ou projeto que realiza o pedido (ExtendScript .jsx para After Effects/Photoshop/Illustrator, FCPXML ou .prproj-import para Premiere);
2. um README.md curto com o passo a passo exato para aplicar no programa;
3. se o programa estiver aberto, o comando para executar o script sem sair do terminal (macOS: osascript, Windows: afterfx.exe -r).

No fim, resuma em até 3 linhas o que devo fazer agora.`, arg, lista)

	case "capcut":
		return fmt.Sprintf(`Use a skill capcut para atender este pedido: %s

Programas abertos agora: %s.

Entregue em ./motion/capcut/:
1. a estrutura de projeto do CapCut (draft_content.json e draft_meta_info.json) gerada com pyJianYingDraft quando for possível, com clipes, cortes, textos e trilha posicionados na timeline;
2. se a geração direta não for possível, entregue SRT + EDL + roteiro de montagem para importar;
3. um README.md dizendo onde colocar a pasta de draft e como abrir no CapCut.

No fim, resuma em até 3 linhas o que devo fazer agora.`, arg, lista)

	default:
		return fmt.Sprintf(`Use a skill motion-graphics para atender este pedido: %s

Programas abertos agora: %s.

Entregue em ./motion/:
1. o código que desenha a animação (HTML/CSS/JS com window.seek(frame) ou script Remotion, conforme o ambiente);
2. o comando de render com ffmpeg gerando MP4 H.264 (e o GIF quando pedido);
3. um README.md com duração, resolução, fps e as decisões de movimento.

Regras da skill: fatos conferidos, marca definida, nada de texto datilografado, glow, bounce ou gradiente em texto; os 3 primeiros segundos carregam o gancho; confira um frame do meio de cada cena antes de exportar.

No fim, resuma em até 3 linhas o que devo fazer agora.`, arg, lista)
	}
}
