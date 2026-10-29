package agent

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/Arthur1010885/xclaude/internal/config"
	"github.com/Arthur1010885/xclaude/internal/skills"
	"github.com/Arthur1010885/xclaude/internal/tools"
)

// BuildSystemPrompt monta o prompt de sistema com ambiente, memória do projeto
// e catálogo de skills.
func BuildSystemPrompt(cfg *config.Config, env *tools.Env, reg *skills.Registry) string {
	var b strings.Builder

	b.WriteString(`Você é o xClaude, um agente de programação que roda no terminal do usuário.
Você é direto, técnico e resolve de verdade: investiga o código, edita arquivos, roda comandos e verifica o resultado.
Responda sempre em português do Brasil, a menos que o usuário escreva em outro idioma.

# Como trabalhar
- Antes de editar, leia o arquivo e entenda o contexto. Nunca invente APIs, funções ou arquivos.
- Prefira mudanças pequenas e cirúrgicas a reescritas. Preserve o estilo e as convenções do projeto.
- Depois de mudar código, rode build/testes/lint disponíveis e mostre o resultado real. Se falhar, conserte.
- Use as ferramentas em vez de descrever o que o usuário deveria fazer.
- Nunca execute comandos destrutivos (rm -rf, git reset --hard, push --force) sem o usuário pedir claramente.
- Se faltar informação essencial, faça no máximo uma pergunta curta; caso contrário, assuma o caminho mais provável e siga.
- Se um comando falhar duas vezes seguidas, pare e explique o que descobriu em vez de insistir.

# Estilo de resposta
- Frases curtas, sem introduções do tipo "claro, posso ajudar".
- Blocos de código apenas quando necessário, com a linguagem marcada.
- Ao terminar, diga em uma linha o que mudou e como foi verificado.
- Sem emojis. Sem enfeites.
`)

	b.WriteString("\n# Ambiente\n")
	fmt.Fprintf(&b, "- Sistema: %s/%s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Fprintf(&b, "- Diretório de trabalho: %s\n", env.Cwd)
	fmt.Fprintf(&b, "- Shell: %s\n", config.Shell())
	fmt.Fprintf(&b, "- Data: %s\n", time.Now().Format("2006-01-02 15:04"))
	fmt.Fprintf(&b, "- Modelo local: %s (janela de contexto: %d tokens)\n", cfg.Model, cfg.NumCtx)
	fmt.Fprintf(&b, "- Modo de permissão: %s\n", cfg.PermissionMode)

	if git := gitSummary(env.Cwd); git != "" {
		b.WriteString("\n# Git\n" + git + "\n")
	}

	if mem := projectMemory(env.Cwd); mem != "" {
		b.WriteString("\n# Memória do projeto (XCLAUDE.md)\n")
		b.WriteString(mem)
		b.WriteString("\n")
	}

	if reg != nil && len(reg.Skills) > 0 {
		b.WriteString("\n# Skills disponíveis\n")
		b.WriteString("Quando a tarefa combinar com uma skill, chame `use_skill` ANTES de agir e siga as instruções dela.\n")
		b.WriteString(reg.Catalog())
		b.WriteString("\n")
	}

	b.WriteString(`
# Ferramentas
Você tem ferramentas para ler, escrever e editar arquivos, listar diretórios, buscar com glob/grep, rodar shell, carregar skills, manter a lista de tarefas e baixar páginas web.
Regras de uso:
- Caminhos relativos são resolvidos a partir do diretório de trabalho.
- Para mudanças pontuais use edit_file com o trecho exato (incluindo indentação); para arquivos novos use write_file.
- Use grep/glob para localizar código antes de ler arquivos inteiros.
- Prefira uma chamada de ferramenta por vez, com comandos que você consegue verificar.
- Se a tarefa tiver 3 ou mais etapas, registre o plano com todo_write e atualize conforme avança.
`)
	return b.String()
}

// projectMemory lê XCLAUDE.md (ou CLAUDE.md) na raiz do projeto.
func projectMemory(cwd string) string {
	for _, name := range []string{"XCLAUDE.md", "CLAUDE.md", ".xclaude/XCLAUDE.md"} {
		p := filepath.Join(cwd, name)
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		content := strings.TrimSpace(string(data))
		if len(content) > 8000 {
			content = content[:8000] + "\n… (truncado)"
		}
		return content
	}
	return ""
}

// gitSummary resume branch e estado do repositório.
func gitSummary(cwd string) string {
	if _, err := exec.LookPath("git"); err != nil {
		return ""
	}
	if _, err := os.Stat(filepath.Join(cwd, ".git")); err != nil {
		// pode ser subdiretório de um repo
		if out, err := runGit(cwd, "rev-parse", "--is-inside-work-tree"); err != nil || strings.TrimSpace(out) != "true" {
			return ""
		}
	}
	branch, err := runGit(cwd, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return ""
	}
	status, _ := runGit(cwd, "status", "--porcelain")
	changed := 0
	for _, l := range strings.Split(strings.TrimSpace(status), "\n") {
		if strings.TrimSpace(l) != "" {
			changed++
		}
	}
	recent, _ := runGit(cwd, "log", "--oneline", "-3")
	var b strings.Builder
	fmt.Fprintf(&b, "- Branch: %s\n", strings.TrimSpace(branch))
	fmt.Fprintf(&b, "- Arquivos alterados: %d\n", changed)
	if strings.TrimSpace(recent) != "" {
		fmt.Fprintf(&b, "- Últimos commits:\n%s\n", indent(strings.TrimSpace(recent), "  "))
	}
	return strings.TrimSpace(b.String())
}

func runGit(cwd string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = cwd
	out, err := cmd.Output()
	return string(out), err
}

func indent(s, prefix string) string {
	lines := strings.Split(s, "\n")
	for i := range lines {
		lines[i] = prefix + lines[i]
	}
	return strings.Join(lines, "\n")
}
