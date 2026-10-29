#!/usr/bin/env bash
# Gerador das skills embutidas (executado uma vez durante o desenvolvimento).
set -euo pipefail
cd "$(dirname "$0")"

cat > code-review.md <<'EOF'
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
EOF

cat > debug.md <<'EOF'
---
name: debug
description: Investiga um erro ou comportamento inesperado com hipóteses, evidências e teste da causa raiz.
---

# Debug sistemático

## Loop
1. **Reproduza**: comando exato, entrada, ambiente. Se não reproduz, colete logs e o caminho do erro.
2. **Localize**: leia o stack trace de baixo para cima e abra o primeiro frame do seu código. Use `grep` para achar a mensagem de erro e quem a emite.
3. **Hipótese**: escreva uma frase falsificável ("o cache devolve objeto antigo porque a chave ignora o tenant").
4. **Teste a hipótese** com o menor experimento possível: um print, um teste unitário, uma query. Não altere o sistema inteiro para descobrir.
5. **Corrija a causa**, não o sintoma. Se corrigir o sintoma, registre o débito.
6. **Prove**: rode o teste que falhava antes e passa agora.

## Regras
- Uma variável por vez. Reverter experimentos que não confirmaram nada.
- Nunca "consertar" com try/catch silencioso, retry cego ou sleep.
- Se o bug depender de tempo/concorrência, colete evidência com log estruturado antes de mudar o desenho.
- Ao terminar, explique em 3 linhas: causa raiz, correção, como evitar recorrência.
EOF

cat > tests.md <<'EOF'
---
name: tests
description: Escreve e roda testes focados, com casos de borda, seguindo o padrão já usado no projeto.
---

# Testes

## Antes de escrever
- Descubra o padrão existente: framework, local dos arquivos, helpers, fixtures. `grep` por `Test`/`describe`/`it(`.
- Rode a suíte atual e registre o estado (verde/vermelho).

## O que cobrir
1. Caminho felizesó o essencial.
2. Bordas: vazio, zero, negativo, limite, unicode, nil, erro de rede, timeout.
3. Regressão: o caso exato do bug, que falha sem a correção.
4. Determinismo: nada de depender de relógio, rede ou ordem de execução; injete dependências.

## Estilo
- Nome do teste descreve comportamento, não implementação.
- Um motivo para falhar por teste; asserções específicas com mensagem útil.
- Sem snapshot gigante, sem mock de tudo. Prefira fakes simples.

## Entrega
Rode a suíte e mostre a saída real (não invente resultados). Se algum teste não puder rodar no ambiente, diga o comando exato que falta.
EOF

cat > commit.md <<'EOF'
---
name: commit
description: Prepara commits limpos em Conventional Commits, com diff revisado e mensagem que explica o porquê.
---

# Commit

1. `git status` e `git diff` para ver o que mudou de fato. Nunca commite arquivos gerados, segredos ou lixo (`.env`, `dist/`, `node_modules`).
2. Agrupe mudanças por assunto. Se o diff mistura refatoração e feature, proponha commits separados.
3. Rode formatação, lint e testes relevantes antes de commitar.
4. Mensagem no padrão Conventional Commits:
   - `feat(escopo): resumo no imperativo`
   - `fix(escopo): ...`, `refactor:`, `docs:`, `test:`, `chore:`, `perf:`
   - Corpo (opcional): o porquê, trade-offs e o que ficou de fora. Linhas ≤ 72 colunas.
5. Um commit = uma intenção. Nunca `git add -A` sem olhar.

## Saída esperada
Mostre o comando de commit pronto para rodar e o diff resumido. Só execute o commit se o usuário pediu.
EOF

cat > explain.md <<'EOF'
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
EOF

cat > docs.md <<'EOF'
---
name: docs
description: Escreve ou atualiza README, comentários e documentação de API no tom e formato do projeto.
---

# Documentação

## README
Ordem que funciona: o que é (1 parágrafo) → instalação → uso rápido (comando copiável) → configuração → exemplos → arquitetura em 5 linhas → limitações → licença.

## Comentários de código
- Comente o **porquê** e as restrições, nunca o óbvio (`// incrementa i` é ruído).
- Doc comment em toda API pública: o que faz, parâmetros, erros, exemplo de uso.
- Marque dívida com `TODO(nome): motivo` e condição de remoção.

## Regras
- Escreva no idioma do projeto (verifique o restante dos arquivos).
- Exemplos precisam ser reais e executáveis; teste o comando antes de publicar.
- Sem adjetivos de marketing. Sem "simplesmente", "basta".
EOF

cat > perf.md <<'EOF'
---
name: perf
description: Diagnostica gargalos com medição antes e depois, otimizando o que realmente pesa.
---

# Performance

1. **Meça primeiro.** Sem número, não há otimização. Use benchmark, profiler, `time`, log de duração.
2. Encontre o hot path: 80% do tempo costuma estar em poucos lugares. Não otimize o que roda uma vez.
3. Cheque o óbvio antes do exótico:
   - consulta N+1, índice ausente, full scan;
   - alocação em loop, concatenação de string, cópia de slice grande;
   - trabalho repetido que poderia ser cacheado;
   - serialização/deserialização desnecessária;
   - I/O de rede em série que poderia ser paralelo.
4. Aplique **uma** mudança, meça de novo, mantenha só o que ganhou.
5. Relate: linha de base, mudança, resultado, custo de complexidade introduzido.

Nunca troque clareza por micro-otimização sem ganho medido.
EOF

cat > security.md <<'EOF'
---
name: security
description: Auditoria de segurança focada em segredos, injeção, autorização e dependências.
---

# Auditoria de segurança

## Checklist
- **Segredos**: chaves, tokens e senhas fora do repositório. Verifique histórico (`git log -S`), `.env`, configs e logs.
- **Injeção**: SQL/NoSQL montado por string, `exec` com entrada do usuário, template sem escape, path traversal (`../`).
- **Autorização**: toda rota valida o dono do recurso? Há IDOR (acesso por id sequencial)? O tenant é checado no servidor?
- **Entrada**: validação de tipo/tamanho, upload sem verificação de conteúdo, SSRF em URL fornecida pelo usuário.
- **Criptografia**: hash de senha com bcrypt/argon2, TLS verificado, aleatoriedade criptográfica (`crypto/rand`).
- **Dependências**: versões com CVE conhecida, pacote abandonado, script de pós-instalação suspeito.

## Saída
Para cada achado: severidade (crítica/alta/média/baixa), local, cenário de exploração em uma frase e correção concreta. Sem alarmismo: se não for explorável no contexto, diga.
EOF

cat > plan.md <<'EOF'
---
name: plan
description: Planeja uma tarefa grande em etapas verificáveis antes de escrever código.
---

# Planejamento

1. Reformule o pedido em uma frase e liste os critérios de aceite observáveis.
2. Mapeie o que já existe: arquivos, convenções, dependências, testes. Leia antes de propor.
3. Divida em etapas pequenas, cada uma com:
   - objetivo em uma linha;
   - arquivos tocados;
   - como verificar (comando de teste/build).
4. Identifique riscos e o que precisa de decisão do usuário. Faça no máximo 2 perguntas, só se bloquearem.
5. Execute na ordem, atualizando o plano com `todo_write` conforme avança.
6. Ao final, rode a verificação completa e relate o que mudou.

Nunca comece a editar antes de ter o plano mínimo. Nunca entregue um plano sem executar quando o usuário pediu implementação.
EOF

echo "ok"
