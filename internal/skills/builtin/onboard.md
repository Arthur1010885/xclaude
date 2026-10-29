---
name: onboard
description: Entende um repositório desconhecido rápido — stack, arquitetura, como rodar, como testar e por onde começar a mexer — e registra o essencial no XCLAUDE.md.
---

# Entender um projeto novo

## Varredura em ordem
1. **Porta de entrada**: `list_dir` na raiz. Leia `README.md`, `Makefile`/`justfile`, `package.json`,
   `pyproject.toml`, `go.mod`, `docker-compose.yml`. Eles dizem stack, comandos e serviços.
2. **Estrutura**: `list_dir` nas pastas de código (2 níveis). Identifique onde vive o domínio, onde
   vive a interface e onde ficam testes.
3. **Como rodar**: procure os alvos de `make`, scripts em `scripts/`, `.env.example`. Descubra
   variáveis obrigatórias.
4. **Como testar**: `grep` por arquivos de teste e leia o comando no README/CI
   (`.github/workflows/*.yml`). Rode a suíte uma vez para saber o estado real.
5. **Fluxo principal**: siga uma requisição/comando do ponto de entrada até o efeito. `grep` pelo nome
   da rota, do handler ou do comando e leia a cadeia.
6. **Convenções**: como erros são tratados, como logs são emitidos, como config é carregada, como
   dependências são injetadas. É isso que você deve imitar.

## O que responder ao final
```
## Stack e versões
Linguagem, framework, banco, runtime.

## Como rodar
Comandos, variáveis, serviços externos.

## Como testar
Comando da suíte e tempo aproximado. Estado atual (verde/vermelho).

## Mapa
| Pasta | Responsabilidade |
|---|---|

## Fluxo principal
Do ponto de entrada até o efeito, em 4–6 passos, com arquivo:linha.

## Onde mexer para X
Tarefa comum → arquivo que costuma ser tocado.

## Armadilhas
O que quebra fácil, o que é gerado, o que não se edita à mão.
```

## Registrar para depois
Crie ou atualize o `XCLAUDE.md` na raiz com o essencial (comandos, convenções, armadilhas). Ele é
lido em toda sessão e evita redescobrir o mesmo toda vez. Se já existir, acrescente sem apagar o que
está lá.

## Regras
- Não altere código durante o reconhecimento, exceto o `XCLAUDE.md`.
- Não presuma: se o README diz uma coisa e o código faz outra, registre a divergência.
- Prefira evidência (comando rodado, saída) a impressão.
