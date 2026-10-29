---
name: git-workflow
description: Resolve situações de Git no dia a dia — branches, rebase, conflitos, recuperação de commits perdidos e limpeza de histórico, sem perder trabalho.
---

# Git no dia a dia

## Antes de qualquer coisa
```bash
git status --short --branch
git log --oneline --graph -15
git stash list
```
Saiba onde está, o que está sujo e o que não foi enviado. Trabalho não commitado é o que se perde.

## Branches
```bash
git switch -c feat/nome-curto        # criar a partir da atual
git switch main && git pull --ff-only
git rebase main                       # trazer a base para a sua branch
```
Rebase é para branch local ainda não compartilhada. Branch que outras pessoas usam: `merge`, não
`rebase`.

## Conflito
1. `git status` lista os arquivos em conflito.
2. Abra cada um e resolva **os dois lados com intenção**: entenda o que cada mudança queria fazer.
   Marcador `<<<<<<<`/`=======`/`>>>>>>>` não pode sobrar.
3. Rode build e testes — conflito resolvido que não compila não está resolvido.
4. `git add <arquivos>` e `git rebase --continue` (ou `git commit` no merge).
5. Desistiu? `git rebase --abort` / `git merge --abort` volta ao estado anterior.

## Recuperação
| Situação | Comando |
|---|---|
| Desfiz um commit sem querer | `git reflog` → `git reset --hard <hash>` |
| Quero desfazer o último commit mantendo as mudanças | `git reset --soft HEAD~1` |
| Commitei na branch errada | `git switch correta && git cherry-pick <hash>` e `git reset --hard HEAD~1` na errada |
| Preciso desfazer um commit já publicado | `git revert <hash>` (nunca `reset` em histórico público) |
| Perdi alterações não commitadas | `git fsck --lost-found` e olhe `.git/lost-found` |
| Quero só um arquivo de outro commit | `git checkout <hash> -- caminho/arquivo` |

## Commits
- Um assunto por commit; mensagem no imperativo, primeira linha até ~72 caracteres, corpo com o
  porquê quando não for óbvio.
- Antes de commitar: `git diff --staged` — leia o que vai entrar. Arquivo gerado, binário e segredo
  não entram.
- Nunca `git add -A` às cegas em repositório com lixo local: selecione por caminho.

## Regras de segurança
- `push --force` só em branch própria e com `--force-with-lease`.
- Não reescreva histórico de branch compartilhada.
- Antes de operação destrutiva (`reset --hard`, `clean -fd`, `branch -D`), faça um branch de segurança:
  `git branch backup/antes-da-limpeza`.

## Formato da resposta
Diga o comando executado, o resultado e como conferir que ficou certo (`git log`, `git status`).
