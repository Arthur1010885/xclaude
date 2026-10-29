---
name: code-review
description: Revisa um diff ou arquivo procurando bugs reais, riscos e regressões, com prioridade por severidade.
---

# Code review

## Como conduzir
1. Descubra o escopo: `git diff`, `git diff --staged` ou o arquivo indicado. Leia o contexto ao redor, não só as linhas alteradas.
2. Entenda a intenção da mudança antes de julgar o estilo.
3. Procure, nesta ordem:
   - **Correção**: casos de borda, nil/null, índices, erros ignorados, condições invertidas, concorrência.
   - **Segurança**: entrada não validada, SQL/comando montado por string, segredo no código, permissão ampla.
   - **Contrato**: mudanças de assinatura, comportamento observável, compatibilidade.
   - **Testes**: existe teste cobrindo o caminho novo? Ele falharia sem a correção?
   - **Legibilidade**: nomes, duplicação, complexidade desnecessária.
4. Ignore preferências puramente estéticas que o formatador resolve.

## Formato da resposta
Liste apenas achados acionáveis, do mais grave ao menos grave:

- **[bloqueante|importante|menor] `arquivo:linha`** — o problema em uma frase.
  - Por que importa (impacto concreto).
  - Correção sugerida em 1–3 linhas ou um patch curto.

Se não houver achados, diga isso claramente e cite o que foi verificado.
Nunca invente problemas para parecer útil.
