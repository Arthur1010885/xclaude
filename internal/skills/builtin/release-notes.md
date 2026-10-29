---
name: release-notes
description: Prepara changelog e notas de versão a partir do histórico real do Git — agrupa por impacto para quem usa, separa do ruído interno e avisa quebras.
---

# Notas de versão e changelog

## Levantar o que mudou
```bash
git log --oneline v1.2.0..HEAD
git log --no-merges --pretty='%h %s' --since='2 weeks ago'
git tag --sort=-creatordate | head -5
```
Se não houver tag anterior, use a data do último release ou o ponto de divergência da branch principal.

## Classificar por impacto, não por commit
- **Novo** — funcionalidade que passa a existir.
- **Melhorado** — comportamento existente ficou melhor (mais rápido, mais claro, mais seguro).
- **Corrigido** — bug que afetava alguém.
- **Quebrado (breaking)** — exige ação de quem usa: mudança de contrato, remoção, migração de dado.
  Escreva o que fazer, não só o que mudou.
- **Interno** — refatoração, CI, dependência. Fica de fora, ou no fim, em uma linha.

Descarte commit de merge, `wip`, formatação automática e correção de typo sem impacto.

## Escrever para quem usa
- Comece pelo efeito: "uploads acima de 100 MB não estouram mais timeout", não "refatora o
  processamento de upload".
- Diga o que fazer quando há ação necessária: comando de migração, variável nova, passo de upgrade.
- Cite o PR/issue quando existir (`#123`), para quem quiser o detalhe.
- Sem jargão interno, sem nome de branch, sem "diversas melhorias".

## Modelo
```markdown
## v1.3.0 — 2026-10-29

### Novo
- Suporte a múltiplos modelos por sessão (#142).

### Melhorado
- Busca de arquivos 3x mais rápida em repositórios grandes (#150).

### Corrigido
- Sessão não perde mais o histórico ao trocar de modelo (#151).

### Quebrado
- `--context` agora espera tamanho em tokens, não em porcento. Ajuste seus scripts:
  `--context 8192` em vez de `--context 80`.

### Interno
- CI passa a rodar em Go 1.23; imagens de release 12% menores.
```

## Fechar a versão
1. Confirme que o `CHANGELOG.md` (se existir) segue o mesmo formato do projeto — não invente padrão novo.
2. Atualize a versão no arquivo canônico (`package.json`, `Cargo.toml`, `version.go`).
3. Gere a tag e publique: `git tag -a v1.3.0 -m "v1.3.0" && git push --tags`.
4. Se houver release no GitHub: `gh release create v1.3.0 --notes-file notas.md`.

## Formato da resposta
Entregue as notas prontas para colar, a lista de commits que ficaram de fora e o motivo, e os comandos
de tag/release quando o pedido incluir publicar.
