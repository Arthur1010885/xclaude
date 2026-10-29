---
name: mcp-builder
description: Cria servidor MCP (Model Context Protocol) para expor uma API, banco ou ferramenta interna a agentes — tools bem descritas, erros claros e teste com o protocolo real.
---

# Construir servidor MCP

## Decisões iniciais
1. **Transporte**: `stdio` para ferramenta local (o cliente sobe o processo); HTTP/SSE para serviço
   compartilhado. Comece por `stdio` — é mais simples e não exige hospedagem.
2. **Linguagem**: a que já existe no projeto. Python (`mcp` + `FastMCP`) e TypeScript
   (`@modelcontextprotocol/sdk`) têm o caminho mais curto.
3. **Superfície mínima**: cada tool é uma decisão que o modelo precisa acertar. Exponha poucas tools
   com parâmetros claros, não vinte tools sobrepostas.

## Anatomia de uma tool boa
```python
@mcp.tool()
def buscar_pedido(pedido_id: str) -> dict:
    """Busca um pedido pelo id.

    Use quando o usuário citar um número de pedido (formato PED-1234).
    Devolve status, itens e data de entrega; erro se o pedido não existir.
    """
```
- **Nome** no imperativo e específico (`buscar_pedido`, não `consultar`).
- **Docstring é o contrato**: o que faz, quando usar, o que devolve, o que pode dar errado. É o texto
  que o modelo lê para decidir.
- **Parâmetros tipados**, com unidade e formato no nome (`data_inicio_iso`, `limite`).
- **Saída pequena e estável**: JSON com campos nomeados, sem despejar objeto interno inteiro. Se a
  resposta for grande, ofereça paginação e `limite` com teto.
- **Erro útil**: mensagem que diz o que fazer ("pedido PED-999 não existe; confira o número"), não
  stack trace cru.

## Regras de segurança
- Valide toda entrada: a tool é chamada por um modelo, que erra e às vezes inventa.
- Operação destrutiva (apagar, enviar, pagar) precisa de confirmação explícita ou de dois passos.
- Segredo vem do ambiente do servidor, nunca de parâmetro da tool.
- Aplique escopo mínimo na credencial usada (só leitura, se for o caso).
- Registre chamadas com o id da requisição, sem dado pessoal.

## Testar
1. **Unitário**: chame a função da tool direto com entrada válida e inválida.
2. **Protocolo**: rode o servidor e faça o handshake real — `initialize`, `tools/list`, `tools/call`.
   Em `stdio`, um script que escreve JSON-RPC na entrada e lê na saída resolve.
3. **Registrar no cliente** e fazer uma pergunta em linguagem natural que deva disparar a tool.
4. Confira o caso de erro: o cliente mostra a mensagem ou quebra?

## Formato da resposta
Entregue: árvore de arquivos, o código do servidor, o comando de execução, o trecho de configuração
para o cliente (`mcpServers` em JSON) e a saída do teste de handshake.
