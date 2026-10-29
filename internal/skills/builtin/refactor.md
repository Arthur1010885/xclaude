---
name: refactor
description: Refatora código existente sem mudar comportamento — cobre com testes primeiro, move em passos pequenos e verifica a cada passo.
---

# Refatoração segura

Refatorar é mudar a forma mantendo o comportamento. Se o comportamento muda, é feature (ou bug) —
trate como tal, separadamente.

## Como conduzir
1. **Trave o comportamento.** Rode a suíte. Se o trecho não tem teste, escreva testes de
   caracterização que capturem a saída atual, inclusive as esquisitices: eles são a sua rede.
2. **Meça o alvo.** Complexidade, duplicação, tamanho da função, número de parâmetros, dependências.
   Escolha um único eixo por rodada.
3. **Mova em passos que compilam e passam**: extrair função, renomear, inverter dependência,
   introduzir tipo, mover arquivo. Rode os testes a cada passo — não acumule cinco mudanças para
   testar no fim.
4. **Mantenha o diff revisável.** Um commit por intenção, mensagem dizendo o "porquê".
5. **Pare quando o objetivo foi atingido.** Refatoração sem critério de parada vira reescrita.

## Catálogo rápido
| Sintoma | Movimento |
|---|---|
| Função longa com blocos comentados | extrair função com nome que explica o bloco |
| Mesmo cálculo em vários pontos | extrair e chamar de um lugar só |
| `if/else` gigante por tipo | tabela de despacho ou polimorfismo |
| Parâmetro booleano que muda tudo | duas funções com nomes claros |
| Função que busca, valida e grava | separar em camadas |
| Estado global mutável | passar dependência explícita |
| Aninhamento profundo | cláusulas de saída antecipada |

## Regras
- Nunca misture refatoração com mudança de comportamento no mesmo diff.
- Não renomeie coisa pública sem checar consumidores: `grep` no repositório e no `go.mod`/`package.json`.
- Não persiga 100% de cobertura: cubra o que a mudança toca.
- Se o teste de caracterização revelou um bug, **registre e não conserte agora** — corrija depois,
  com o comportamento novo documentado.

## Formato da resposta
Antes: o problema medido (com números). Depois: o diff resumido por passo e a suíte verde no fim.
Se algo ficou de fora, diga o que e por quê.
