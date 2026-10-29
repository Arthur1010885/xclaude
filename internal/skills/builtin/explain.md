---
name: explain
description: Explica um código ou arquitetura em camadas, do propósito ao detalhe, sem encher linguiça.
---

# Explicar código

Estrutura a resposta em três níveis, do mais alto ao mais baixo:

1. **O que é e para que serve** — duas frases, sem jargão.
2. **Como funciona** — fluxo de dados ponta a ponta, com os nomes reais de funções/arquivos. Um diagrama ASCII quando ajudar.
3. **Detalhes que importam** — decisões não óbvias, invariantes, armadilhas, custo computacional.

Regras:
- Cite `arquivo:linha` ao apontar trechos.
- Explique o *porquê* das escolhas, não só o *o quê*.
- Se houver mais de uma leitura possível do código, diga qual é a mais provável e por quê.
- Termine com "o que mudar se..." (extensibilidade) quando fizer sentido.
