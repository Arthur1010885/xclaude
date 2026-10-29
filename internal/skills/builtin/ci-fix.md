---
name: ci-fix
description: Conserta build ou pipeline quebrado — acha a causa real no log, reproduz localmente e corrige sem mascarar a falha.
---

# Build ou CI quebrado

## Como conduzir
1. **Pegue o log real**, não o resumo: `gh run view <id> --log-failed` (GitHub), o log do job no
   GitLab, ou a saída local do `make build`/`npm run build`. Leia a **primeira** mensagem de erro,
   não a última — o resto costuma ser consequência.
2. **Classifique a falha**:
   - Compilação/typecheck → erro de código, versão de linguagem ou dependência.
   - Teste → flaky, ordem, ambiente, dado real faltando.
   - Dependência → versão travada, lockfile fora de sincronia, registry indisponível.
   - Ambiente → variável/segredo ausente, permissão, imagem base, cache velho.
   - Infra → timeout, disco, limite de memória, runner sem serviço (banco, redis).
3. **Reproduza localmente** no mesmo estado do CI: mesma versão de runtime, instalação limpa
   (`go clean -testcache`, `rm -rf node_modules && npm ci`, `pip install -r ...`), mesmas variáveis.
4. **Corrija a causa.** Exemplos legítimos: travar versão, corrigir import, ajustar config do
   runner, consertar o teste. Exemplos ilegítimos: `--force`, pular teste, aumentar timeout sem
   entender, `continue-on-error`.
5. **Rode o pipeline equivalente local** (`make ci`, `npm test && npm run lint`) antes de empurrar.
6. Se a falha era intermitente, **prove a estabilidade**: rode o teste 10–20 vezes
   (`go test -count=20 -run TestX`, `for i in $(seq 20); do ...; done`).

## Cache e estado
Sintoma clássico de "passa local, falha no CI": cache de build velho, lockfile divergente, artefato
de execução anterior. Solução: rodar do zero com cache limpo antes de acusar o código.

## Formato da resposta
```
## Falha
Mensagem de erro exata (primeira causa).

## Diagnóstico
Por que acontecia, com arquivo:linha ou config.

## Correção
O diff e por que ele resolve a causa.

## Verificação
Comando que reproduzia e agora passa; repetições se era flaky.
```
Nunca declare consertado sem ter rodado o pipeline equivalente.
