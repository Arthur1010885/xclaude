---
name: pr
description: Prepara um pull request completo — revisa o próprio diff antes, escreve título e descrição que explicam a mudança e lista como testar.
---

# Preparar pull request

## Antes de abrir
1. **Leia o seu próprio diff** com olho de revisor: `git diff origin/HEAD...HEAD` (ou
   `git diff --staged`). Procure sobra: `fmt.Print` de debug, comentário morto, arquivo temporário,
   mudança não relacionada, segredo, dependência desnecessária.
2. **Confirme o escopo.** Um PR, um assunto. Se tem dois, separe em dois — ou explique na descrição
   por que não dá.
3. **Rode o que o CI vai rodar**: testes, lint, build. Nunca abra PR com o pipeline vermelho por
   motivo conhecido.
4. **Atualize a base**: rebase sobre a branch principal para o diff refletir só o seu trabalho.

## Título
Curto, no imperativo, dizendo o efeito: `corrige timeout no upload de arquivos grandes`,
`adiciona cache de sessão no login`. Nada de "ajustes", "wip", "fix".

## Descrição
```markdown
## O que muda
Duas ou três frases sobre o comportamento novo, do ponto de vista de quem usa.

## Por quê
O problema que existia (issue, relato, métrica). Se é refatoração, diga o ganho medido.

## Como foi feito
As decisões que um revisor precisa saber: abordagem escolhida, o que foi descartado, trade-offs.

## Como testar
1. Comando para preparar o ambiente.
2. Passo a passo do cenário principal.
3. Cenários de borda que valem conferir.

## Riscos e reversão
O que pode quebrar, quem é afetado, como reverter (feature flag? revert simples?).
```

## Revisando PR de outra pessoa
- Comece pelo contexto (descrição e issue), depois o diff de cima para baixo.
- Comente o que é **acionável**: bug, risco, contrato quebrado, teste faltando. Elogio genérico e
  gosto pessoal não ajudam.
- Classifique: `bloqueante`, `importante`, `sugestão`, `pergunta`.
- Se o diff estiver grande demais para revisar direito, peça divisão — é um achado legítimo.

## Formato da resposta
Entregue o título, a descrição pronta para colar e o comando de criação
(`gh pr create --title "..." --body-file ...`). Se encontrou problema bloqueante no próprio diff,
corrija antes de sugerir abrir.
