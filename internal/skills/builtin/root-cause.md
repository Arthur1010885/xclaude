---
name: root-cause
description: Investiga bug ou comportamento estranho de forma sistemática — reproduz, isola, acha a causa real e só então corrige, em vez de tentar remédios aleatórios.
---

# Caça à causa raiz

Remédio sem diagnóstico é chute. Siga a ordem.

## Como conduzir
1. **Reproduza.** Encontre o comando, o input ou a sequência que dispara o problema. Sem reprodução
   confiável não há correção verificável. Se não reproduz, colete evidência (log, stack trace,
   versão, ambiente) antes de tocar no código.
2. **Reduza.** Corte o caso até o menor cenário que ainda falha: menos dados, menos passos, menos
   código. O bug costuma aparecer na diferença entre o que funciona e o que não funciona.
3. **Leia a mensagem de erro inteira.** Arquivo, linha, tipo, causa encadeada (`Unwrap`, `cause`,
   `Caused by`). Erro de permissão, de caminho, de versão e de tipo se parecem — não se confunda.
4. **Formule hipóteses e teste uma por vez**, da mais provável à menos:
   - Dado errado? Imprima o valor real antes do ponto de falha.
   - Estado compartilhado? Concorrência, cache, variável global, singleton.
   - Ordem? Dependência de inicialização, teste que passa isolado e falha na suíte.
   - Ambiente? Versão de runtime, variável de ambiente, caminho relativo, locale.
   - Mudança recente? `git log -p -- arquivo`, `git bisect` quando o histórico permitir.
5. **Confirme a causa** mexendo só nela: se remover a causa remove o sintoma, você achou. Se o
   sintoma muda mas continua, a hipótese estava errada — volte um passo.
6. **Corrija na causa**, não no sintoma. Depois escreva o teste que falharia sem a correção.
7. **Varra irmãos.** O mesmo padrão errado costuma existir em outros pontos: `grep` pelo padrão.

## Sinais de que você ainda não achou a causa
- A correção depende de "tentar de novo".
- Você adicionou `try/catch` vazio, `sleep`, `retry` ou `if` defensivo sem explicar o porquê.
- Não consegue dizer em uma frase por que o bug acontecia.

## Formato da resposta
```
## Sintoma
O que o usuário vê.

## Reprodução
Comando mínimo que falha.

## Causa
O que realmente acontece, com arquivo:linha.

## Correção
O diff e por que ele ataca a causa.

## Prova
Teste/comando que antes falhava e agora passa.
```
