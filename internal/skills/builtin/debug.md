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
