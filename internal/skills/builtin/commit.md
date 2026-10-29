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
