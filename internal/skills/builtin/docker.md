---
name: docker
description: Cria e revisa Dockerfile, docker-compose e builds de imagem — imagem enxuta, cache eficiente, segurança e depuração de container que não sobe.
---

# Docker e containers

## Dockerfile
Ordem que aproveita cache (do que muda menos para o que muda mais):
1. Base fixa por digest ou versão exata (`node:22.11-alpine`, `golang:1.23-alpine`) — `latest` não.
2. Dependências primeiro: copie só o manifesto (`package.json`, `go.mod`, `requirements.txt`) e
   instale. Depois copie o código.
3. Build em estágio separado e runtime enxuto:
   - Go: `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w"` → imagem `scratch`/`alpine` só com o binário.
   - Node: build no estágio de build, `npm ci --omit=dev` no runtime, `node` sem devDependencies.
   - Python: virtualenv no build, `--no-cache-dir`, runtime slim.
4. `USER` não-root, `WORKDIR` explícito, `EXPOSE` documentando a porta.
5. `HEALTHCHECK` quando o serviço tem endpoint de saúde.
6. `.dockerignore` com `.git`, `node_modules`, `dist`, `*.log`, `.env`, testes — sem ele o cache morre
   e a imagem engorda.

## Segurança
- Não coloque segredo em `ENV`/`ARG`: fica gravado na camada. Use `--secret` do BuildKit ou injete em runtime.
- Não monte o socket do Docker em container de aplicação.
- Rode como usuário sem privilégio; `--cap-drop=ALL` e `--cap-add` só do necessário.
- Base atualizada: imagem antiga é dívida de CVE.

## Compose
- Um serviço por container; dependência com `depends_on` + healthcheck (`condition: service_healthy`).
- Volume nomeado para dado persistente; bind mount só para desenvolvimento.
- Variáveis em `.env` (fora do Git) e `env_file` no compose.
- `restart: unless-stopped` para serviço de longa duração.

## Depurar container que não sobe
1. `docker logs <container>` e `docker logs --tail 100 <container>` — a causa costuma estar nas
   primeiras linhas, não nas últimas.
2. `docker inspect <container>` → `State.ExitCode`, `OOMKilled`, `Health`.
3. Exit `137` = morto por memória (`OOMKilled`) ou SIGKILL; exit `1` = erro da aplicação;
   `127` = comando não encontrado no PATH da imagem.
4. Entre na imagem parada para investigar: `docker run --rm -it --entrypoint sh <imagem>`.
5. Porta em uso, bind em `127.0.0.1` em vez de `0.0.0.0`, caminho relativo errado e permissão de
   arquivo são as causas mais comuns depois de log.

## Formato da resposta
Entregue o Dockerfile/compose completo, o comando de build e o de execução, e o tamanho final da
imagem (`docker images`) quando o objetivo for enxugar.
