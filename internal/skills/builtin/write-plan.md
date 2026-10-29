---
name: write-plan
description: Planeja uma mudança não trivial antes de escrever código — levanta o estado atual, decide a abordagem e escreve um plano revisável passo a passo.
---

# Planejar antes de implementar

Use quando a tarefa toca mais de um arquivo, muda comportamento existente ou tem mais de um caminho
razoável de solução. Para trocar uma linha, não planeje: faça.

## Como conduzir
1. **Levante o terreno antes de opinar.** `list_dir`, `glob`, `grep` e `read_file` no que existe.
   Descubra como o projeto já resolve problemas parecidos e siga o padrão da casa.
2. **Escreva o problema em uma frase**, com o resultado observável esperado. Se não conseguir, o
   pedido está ambíguo — resolva a ambiguidade primeiro.
3. **Liste as restrições reais**: linguagem/versão, dependências que não podem crescer, contrato
   público que não pode quebrar, prazo, ambiente de execução.
4. **Gere 2–3 abordagens** e compare em uma linha cada: esforço, risco, o que fica pior depois.
   Escolha uma e diga o motivo em uma frase.
5. **Quebre em passos verificáveis.** Cada passo precisa ter um jeito de saber que funcionou:
   comando, teste ou comportamento observável. Ordem: primeiro o que reduz incerteza.
6. **Aponte o que fica de fora** (não escopo) — evita que a execução cresça sozinha.
7. Registre os passos com `todo_write` para acompanhar o progresso.

## Formato do plano
```
## Objetivo
Uma frase, resultado observável.

## Estado atual
O que existe hoje e por que não serve (com arquivo:linha).

## Abordagem escolhida
O que fazer e por quê. O que foi descartado.

## Passos
1. <ação> — <arquivo> — verificação: <comando/teste>
2. ...

## Riscos
O que pode dar errado e como detectar cedo.

## Fora de escopo
O que não será feito agora.
```

## Regras
- Não escreva o plano depois de já ter implementado.
- Prefira o menor passo que produza valor verificável.
- Se durante a execução o plano se mostrar errado, **pare e atualize o plano** — não empilhe
  improviso em cima de suposição furada.
- Não peça aprovação a cada passo: execute e mostre o resultado.
