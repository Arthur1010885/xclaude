# xClaude

```
         ▄▄▄▄▄
       ▄▄█████▄▄
      ▄█████████▄
  ▄▄▄▄██●█████●██▄▄▄▄
▄▄███████████████████▄▄
▀▀████████‿‿‿████████▀▀
  ▀▀▀▀███████████▀▀▀▀
      ▀█████████▀
       ▀▀█████▀▀
         ▀▀▀▀▀
```

**Seu Claude Code local.** Um agente de programação para o terminal, escrito em Go, que roda
modelos abertos no seu próprio computador via [Ollama](https://ollama.com). Sem nuvem, sem chave
de API, sem telemetria — e sem precisar de GPU.

O mascote é o **Xico**, uma faísca laranja que aparece na abertura, pisca enquanto você conversa e
se despede no fim — na paleta do Claude (`#D97757`), com tema `aurora` disponível no config.

![Abertura do xClaude no terminal](assets/banner.png)

[![Go](https://img.shields.io/badge/Go-1.23+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Licença](https://img.shields.io/badge/licen%C3%A7a-MIT-8B5CF6)](LICENSE)
[![Ollama](https://img.shields.io/badge/Ollama-local-22D3EE)](https://ollama.com)
[![Sem dependências](https://img.shields.io/badge/depend%C3%AAncias-zero-FBBF24)](go.mod)

---

## Por que existe

Ferramentas como o Claude Code são excelentes, mas dependem de nuvem: custo por token, latência de
rede e o seu código saindo da máquina. O xClaude leva a mesma experiência de terminal para modelos
locais:

| | xClaude | Agentes na nuvem |
|---|---|---|
| Custo por uso | zero | por token |
| Seu código | nunca sai da máquina | enviado ao provedor |
| Funciona offline | sim | não |
| Requisitos | 4–8 GB de RAM, CPU | conta + internet |
| Modelos | abertos (Qwen, Llama, Phi…) | fechados |

## O que ele faz

- **Setup automático** — `xclaude setup` (ou simplesmente abrir o xclaude pela primeira vez) detecta, baixa e instala o Ollama na pasta do usuário, **sem root**, sobe o servidor e baixa o modelo ideal para a sua RAM. Tudo com barra de progresso.
- **Conversa com ferramentas** — lê, escreve e edita arquivos, lista diretórios, busca com `glob` e `grep`, roda comandos de shell e baixa páginas web.
- **Skills** — habilidades em markdown (`SKILL.md`) que o modelo carrega sob demanda. Já vêm **33 prontas**, no espírito das skills do Claude Code (veja a [tabela abaixo](#skills-embutidas)).
- **Gestão de tokens** — contagem em tempo real, barra de contexto, compactação automática do histórico quando a janela aperta.
- **Permissões** — dois jeitos de trabalhar: **normal** (pergunta antes de editar e executar) ou **full** (não pergunta nada, vai direto), com o modo `auto` no meio do caminho. Diff com número de linha antes de qualquer edição, lista de ferramentas sempre liberadas e `undo` de qualquer alteração.
- **Sessões** — cada conversa é salva em `~/.xclaude/sessions`; retome com `--continue`, `--resume <id>` ou `/resume`.
- **Memória do projeto** — o `XCLAUDE.md` na raiz é lido em toda sessão (crie com `xclaude init`).
- **Modo script** — `xclaude -p "resuma o diff"` imprime a resposta e sai, ideal para pipes e CI.
- **Zero dependências** — só a biblioteca padrão do Go. Um binário, sem instalação, sem `npm install`.

![Edição de arquivo com diff e confirmação](assets/demo.png)

## Instalação

O xClaude cuida do resto sozinho: ao abrir pela primeira vez ele instala o Ollama e baixa um modelo
se ainda não houver nenhum. Se preferir fazer antes, rode `xclaude setup`.

### Windows

Baixe `xclaude-windows-amd64.exe` na página de [releases](../../releases/latest), renomeie para
`xclaude.exe` e coloque em uma pasta do `PATH` (ou rode direto). O console do Windows 10+ já é
preparado automaticamente para as cores.

### Linux e macOS

```sh
curl -fsSL https://raw.githubusercontent.com/Arthur1010885/xclaude/main/scripts/install.sh | sh
```

Ou baixe o binário da sua plataforma em [releases](../../releases/latest) (`linux-amd64`,
`linux-arm64`, `darwin-arm64`, `darwin-amd64`).

### Do código-fonte

```sh
git clone https://github.com/Arthur1010885/xclaude
cd xclaude
make build          # gera ./bin/xclaude
make install        # copia para /usr/local/bin
```

Precisa apenas do Go 1.23 ou superior.

## Primeiro uso

```sh
xclaude setup        # instala o Ollama, sobe o servidor e baixa o modelo recomendado
xclaude              # abre o agente
```

O `setup` não pede senha: no Linux e no macOS ele baixa o pacote oficial para `~/.xclaude/ollama`, e
no Windows usa o instalador oficial do Ollama. Se você já tem o Ollama instalado, ele é encontrado e
reaproveitado. Para escolher outro modelo: `xclaude setup --model qwen2.5-coder:7b`.

### Fazendo na mão

```sh
# 1. Instale o Ollama (https://ollama.com/download) e deixe o serviço rodando
ollama serve

# 2. Baixe um modelo leve — o xClaude sugere o ideal para a sua RAM
xclaude models
xclaude pull qwen2.5-coder:3b

# 3. Diagnóstico e início
xclaude doctor
xclaude
```

Na primeira execução o xClaude cria `~/.xclaude/config.json`, instala as skills embutidas e escolhe
automaticamente o melhor modelo já instalado na sua máquina.

## Uso

```
xclaude setup                prepara tudo: Ollama + modelo (sem root)
xclaude                      abre o modo interativo
xclaude "explique o main.go" executa e imprime a resposta
xclaude -p "..." < arquivo   modo script (pipe)
xclaude --continue           retoma a última conversa
xclaude --resume 20261029    retoma pelo id
xclaude --auto               aceita edições, confirma só comandos de risco
xclaude --full               modo full: não pergunta nada (mesmo que --yolo)
xclaude --normal             volta a perguntar antes de editar e executar
```

### Comandos dentro da sessão

| Comando | O que faz |
|---|---|
| `/model [nome]` | troca de modelo, com seletor interativo |
| `/models` | modelos instalados + catálogo recomendado para a sua RAM |
| `/pull <modelo>` | baixa um modelo mostrando o progresso |
| `/skills`, `/skill <nome>` | lista e abre as skills |
| `/tokens` | orçamento de contexto em detalhe |
| `/compact` | resume o histórico para liberar contexto |
| `/undo` | desfaz a última alteração de arquivo |
| `/diff` | diff do git colorido |
| `/sessions`, `/resume <id>` | conversas salvas |
| `/mode [normal\|auto\|full]` | nível de permissão |
| `/full`, `/normal` | alterna entre não perguntar nada e perguntar tudo |
| `/init`, `/memory` | cria e mostra o `XCLAUDE.md` |
| `/chat new [pasta]` | conversa nova: escolhe a pasta e pede confiança nela |
| `/chat list` | conversas salvas |
| `/trust [rm] <pasta>` | gerencia as pastas confiáveis |
| `/adobe <pedido>` | After Effects, Premiere, Photoshop, Illustrator |
| `/capcut <pedido>` | monta projeto do CapCut com timeline |
| `/motion <pedido>` | motion graphics em código, renderiza MP4 |
| `/doctor`, `/config`, `/tools` | diagnóstico e configuração |
| `/exit` | sai |

### Pasta confiável

Na primeira vez que você abre o xClaude numa pasta, ele pergunta se pode confiar nos arquivos dali —
como o Claude Code faz. A resposta fica salva em `~/.xclaude/config.json` (`trusted_dirs`), então a
pergunta não volta. `/chat new` repete o fluxo para cada pasta nova: escolhe (ou aceita um caminho),
pede confiança e abre uma conversa limpa ali, recarregando as skills do projeto.

### Adobe, CapCut e motion

`/adobe` e `/capcut` detectam os programas abertos, carregam a skill correspondente e geram em
`./motion/` o que dá para aplicar sem clicar em menu: ExtendScript `.jsx` para After Effects,
Photoshop e Illustrator, FCPXML para Premiere, e pasta de draft (`draft_content.json`) para o CapCut,
com o comando de execução e o passo a passo. `/motion` faz motion graphics em código — HTML/canvas
com `window.seek(frame)` e render por `ffmpeg` — sem After Effects.

Termine uma linha com `\` para continuar em várias linhas. `Ctrl+C` interrompe a resposta atual sem
sair da sessão.

## Skills

Uma skill é um arquivo markdown com um cabeçalho simples:

```markdown
---
name: migracao
description: Conduz migrações de banco sem downtime
---

# Migração segura

1. Sempre crie o índice antes de subir o código que o usa.
2. ...
```

Coloque em `~/.xclaude/skills/migracao/SKILL.md` (global) ou `.xclaude/skills/migracao/SKILL.md`
(do projeto). O modelo vê apenas nome e descrição no prompt e carrega o corpo com a ferramenta
`use_skill` quando a tarefa combina. Você também pode forçar com `/skill migracao`.

```sh
xclaude skills list
xclaude skills new revisao-de-pr "checklist para revisar pull requests"
xclaude skills show code-review
```

### Skills embutidas

**Desenvolvimento** — `write-plan` (planeja antes de codar), `tdd` (red-green-refactor),
`root-cause` (caça à causa raiz), `refactor` (refatoração segura), `debug`, `tests`, `code-review`,
`perf`, `security`, `explain`, `docs`, `onboard` (entender repositório novo).

**Entrega** — `commit`, `pr` (preparar/revisar pull request), `git-workflow` (rebase, conflito,
recuperação), `ci-fix` (build quebrado), `release-notes` (changelog), `plan`.

**Construção** — `api-design`, `sql`, `docker`, `webapp-testing`, `mcp-builder` (servidor MCP),
`artifacts` (HTML/dashboard/pôster), `skill-creator` (criar novas skills).

**Criação e mídia** — `motion-graphics` (animação em código + render ffmpeg), `adobe-suite`
(ExtendScript para After Effects, Premiere, Photoshop e Illustrator), `capcut` (draft e timeline),
`caveman` (resposta curta, economia de tokens).

**Documentos** — `docx`, `xlsx`, `pptx`, `pdf` (criar, extrair, converter, preencher).

## Tokens e contexto

O xClaude conta tokens em cada resposta usando as métricas reais do Ollama
(`prompt_eval_count` / `eval_count`) e uma estimativa calibrada para pré-visualização. Ao fim de
cada turno aparece a linha de status:

```
  ⏱ 6.4s   ⇣ 3.1k tok   ⇡ 412 tok   ⚡ 64 tok/s   ctx ███░░░░░░░ 34% · 5.6k/16.4k
```

Quando o histórico passa de ~78% da janela (`compact_at`), as mensagens antigas são resumidas
automaticamente por um turno extra do próprio modelo. Você pode disparar na mão com `/compact` e
inspecionar o uso com `/tokens`.

## Ferramentas

| Ferramenta | Tipo | Para quê |
|---|---|---|
| `read_file` | leitura | ler arquivos com linhas numeradas e faixa `offset`/`limit` |
| `list_dir` | leitura | árvore de diretórios com tamanhos |
| `glob` | leitura | achar arquivos por padrão (`**/*.go`) |
| `grep` | leitura | busca por regex no conteúdo |
| `web_fetch` | leitura | baixar documentação e converter HTML em texto |
| `use_skill` | leitura | carregar o corpo de uma skill |
| `todo_write` | leitura | lista de tarefas visível no terminal |
| `write_file` | escrita | criar/sobrescrever arquivo (com diff de confirmação) |
| `edit_file` | escrita | substituir trecho exato, exigindo contexto único |
| `bash` | escrita | comandos de shell com timeout e confirmação de risco |

## Modelos recomendados

Modelos pequenos rodam bem em CPU e não travam a máquina:

| Modelo | Download | RAM | Observação |
|---|---|---|---|
| `qwen2.5-coder:1.5b` | 986 MB | 4 GB | ultra leve, responde na hora |
| `qwen2.5-coder:3b` | 1.9 GB | 8 GB | **melhor equilíbrio para CPU** |
| `llama3.2:3b` | 2.0 GB | 8 GB | conversa geral, bom em português |
| `phi4-mini:3.8b` | 2.5 GB | 8 GB | raciocínio curto, ótimo em instruções |
| `qwen3:4b` | 2.6 GB | 12 GB | raciocínio com modo thinking |
| `qwen2.5-coder:7b` | 4.7 GB | 16 GB | qualidade alta com folga de RAM |

Dica para economizar processador: mantenha `num_thread` igual aos núcleos físicos e use
`keep_alive` alto para não recarregar o modelo a cada pergunta.

## Configuração

`~/.xclaude/config.json`:

```json
{
  "host": "http://127.0.0.1:11434",
  "model": "qwen2.5-coder:3b",
  "temperature": 0.2,
  "top_p": 0.9,
  "num_ctx": 16384,
  "num_thread": 0,
  "keep_alive": "15m",
  "permission_mode": "ask",
  "auto_compact": true,
  "compact_at": 0.78,
  "max_steps": 24,
  "bash_timeout": 120,
  "show_thinking": true,
  "show_mascot": true,
  "show_tokens": true,
  "allow": ["read_file", "list_dir", "glob", "grep", "todo_write", "use_skill", "web_fetch"],
  "deny": []
}
```

| Campo | Para quê |
|---|---|
| `num_ctx` | janela de contexto; 16384 é um bom teto para modelos 3B |
| `num_thread` | 0 = automático; defina igual aos núcleos físicos para poupar CPU |
| `keep_alive` | por quanto tempo manter o modelo na memória entre perguntas |
| `permission_mode` | `ask` (normal), `auto` ou `yolo` (full) |
| `compact_at` | fração da janela que dispara a compactação automática |
| `allow` / `deny` | listas de ferramentas sempre liberadas ou sempre bloqueadas |

### Variáveis de ambiente

| Variável | Efeito |
|---|---|
| `XCLAUDE_HOME` | troca a pasta de estado (padrão `~/.xclaude`) |
| `XCLAUDE_ASCII=1` | usa glifos ASCII no lugar de símbolos Unicode (terminais antigos) |
| `NO_COLOR=1` | desliga as cores |
| `OLLAMA_HOST` | endereço alternativo do Ollama, se você não usar `--host` |

## Arquitetura

```
cmd/xclaude/            CLI: flags, REPL, comandos de barra, subcomandos
internal/agent/         laço do agente, prompt de sistema, compactação
internal/ollama/        cliente HTTP do Ollama (streaming, tools, pull)
internal/tools/         ferramentas (arquivos, busca, shell, skills, web)
internal/skills/        carregamento de SKILL.md + skills embutidas
internal/tokens/        estimativa de tokens, barra de contexto, truncamento
internal/ui/            mascote, banner, streaming com markdown, diff, spinner
internal/session/       persistência das conversas
internal/config/        configuração e caminhos (~/.xclaude)
internal/models/        catálogo de modelos leves para CPU
```

Sem dependências externas: `go.mod` não tem nenhum `require`.

## Desenvolvimento

```sh
make test      # go test ./...
make build     # binário local
make release   # todos os alvos (linux/amd64, linux/arm64, darwin, windows)
make lint      # go vet
```

## Perguntas frequentes

**Preciso de GPU?** Não. Os modelos do catálogo rodam em CPU; `qwen2.5-coder:3b` responde alguns
tokens por segundo em notebooks comuns.

**Funciona com qualquer modelo do Ollama?** Funciona melhor com modelos que suportam *tool
calling* (Qwen 2.5/3, Llama 3.2, Phi-4 mini). Modelos sem ferramentas ainda servem para conversar,
mas não editam arquivos.

**Onde ficam meus dados?** Em `~/.xclaude`. Nada é enviado para fora da máquina, exceto quando
você usa explicitamente `web_fetch`.

**Ele estraga meus arquivos?** Toda alteração passa por backup em `~/.xclaude/backups` e pode ser
desfeita com `/undo`. No modo `ask` (padrão) você vê o diff antes de aprovar.

## Licença

MIT — veja [LICENSE](LICENSE).
