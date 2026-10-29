---
name: skill-creator
description: Cria, revisa ou melhora skills do xClaude — ensina o formato, o que entra no corpo e como testar que a skill dispara na hora certa.
---

# Criar e melhorar skills

## O que é uma skill
Uma skill é um playbook em markdown que o modelo carrega **sob demanda**. No prompt ele vê apenas
`nome + descrição`; o corpo só entra no contexto quando é útil. Isso significa que a descrição é o
gatilho e o corpo é o procedimento.

Formato (arquivo `.md` solto ou pasta com `SKILL.md`):

```markdown
---
name: nome-curto-em-kebab-case
description: O que faz + quando usar. Escreva pensando no momento em que o modelo deve lembrar dela.
---

# Título

## Como conduzir
1. Passos concretos, com os comandos reais.
2. O que olhar antes de agir.

## Formato da resposta
Como a saída deve sair.

## Erros comuns
O que evitar.
```

## Onde colocar
- Global (vale em todos os projetos): `~/.xclaude/skills/nome.md`
- Do projeto (versionada junto do código): `<projeto>/.xclaude/skills/nome/SKILL.md`

Para criar pelo CLI: `xclaude skills new <nome>` gera o esqueleto no lugar certo.
Confira o que está carregado com `/skills` dentro do agente ou `xclaude skills list`.

## Como escrever bem
1. **Descrição = gatilho.** Cite os sintomas que devem ativar a skill ("quando o build quebra",
   "antes de abrir PR"). Descrição vaga nunca dispara.
2. **Um assunto por skill.** Se o corpo tem três temas independentes, são três skills.
3. **Procedimento, não teoria.** Passos numerados, comandos prontos, decisões explícitas.
4. **Concrete o suficiente para não precisar de contexto extra**, curto o bastante para caber no
   orçamento de tokens: mire entre 40 e 120 linhas.
5. **Nada de segredo** (chave, token, caminho privado) — a skill vai para o Git do projeto.
6. Use os nomes reais das ferramentas: `read_file`, `write_file`, `edit_file`, `list_dir`, `glob`,
   `grep`, `bash`, `use_skill`, `todo_write`, `web_fetch`.

## Testando
1. `xclaude skills list` — a skill aparece? O nome e a descrição saíram certo?
2. Peça a tarefa em linguagem natural, do jeito que um usuário pediria, e veja se o modelo chama
   `use_skill` sozinho.
3. Force com `/skill <nome>` para validar o corpo: ele é executável sem perguntas?
4. Se o modelo não usou a skill, o problema quase sempre está na descrição, não no corpo.

## Revisão de skill existente
- O corpo ainda descreve as ferramentas atuais? Comando que não existe mais é ruído.
- Há passo que depende de contexto que a skill não fornece? Torne explícito ou remova.
- Dá para cortar 30% sem perder decisão nenhuma? Corte.

## Formato da resposta
Ao criar uma skill, entregue: o caminho do arquivo, a descrição escolhida e por que ela dispara, e
o comando para testar. Não explique o formato de novo — já está aqui.
