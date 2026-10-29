---
name: webapp-testing
description: Testa aplicação web de ponta a ponta — sobe o app, exercita os fluxos principais no navegador, confere console e rede, e registra evidência do resultado.
---

# Testar aplicação web

## Preparar
1. Descubra como o app sobe: `read_file` no `package.json`, `Makefile`, `docker-compose.yml`.
   Rode em segundo plano e confirme que responde:
   ```bash
   npm run dev &        # ou: make dev, docker compose up -d
   sleep 3 && curl -sSf -o /dev/null -w '%{http_code}\n' http://localhost:3000
   ```
2. Confirme porta e host reais — dev server pode subir em `127.0.0.1:5173` e não em `:3000`.
3. Se houver banco/serviço externo, garanta que está no ar antes de culpar a interface.

## Roteiro de teste
Cubra, nesta ordem:
1. **Carrega?** Página inicial sem erro, título certo, conteúdo principal visível.
2. **Fluxo principal** — o caminho que o usuário faz de verdade, passo a passo, com dado realista.
3. **Estado vazio** — listagem sem itens, busca sem resultado.
4. **Erro tratado** — formulário inválido, dado que não existe, requisição que falha: a mensagem
   aparece para o usuário ou o app só quebra?
5. **Bordas** — texto longo, caracteres especiais/acentos, muitos itens, clique duplo, voltar do
   navegador, recarregar a página no meio do fluxo.
6. **Responsivo** — largura de celular (375px) e desktop (1280px).

## O que olhar além da tela
- **Console do navegador**: erro de JS, aviso de chave duplicada, promessa rejeitada.
- **Aba de rede**: requisição que retornou 4xx/5xx, resposta lenta, chamada repetida em loop,
  requisição que sai com dado sensível na URL.
- **Acessibilidade mínima**: foco visível, `label` em campo, navegação por teclado no formulário.
- **Sem JavaScript pesado**: hidratação que pisca, layout que salta (CLS).

## Ferramentas
- Navegação e clique: use a ferramenta de browser quando precisar de interação real; `curl` serve
  para conferir status, cabeçalho e HTML inicial.
- Automação reproduzível: Playwright (`npx playwright test`) ou um script Puppeteer curto quando o
  projeto já usa.
- Teste de componente isolado é mais rápido que E2E: use quando o alvo é a lógica da tela.

## Registrar evidência
Guarde o resultado observável: saída do comando, código HTTP, trecho do console, captura de tela.
"Testei e funciona" não é evidência.

## Formato da resposta
```
## Como subir
Comandos usados.

## Casos verificados
| Caso | Resultado | Evidência |
|---|---|---|

## Problemas encontrados
- [severidade] descrição + como reproduzir.

## Não verificado
O que ficou fora e por quê.
```
