---
name: api-design
description: Desenha ou revisa APIs HTTP, RPC e de biblioteca — contratos claros, erros previsíveis, compatibilidade e evolução sem quebrar consumidores.
---

# Desenhar API

## Princípios
1. **Modele o recurso, não a tela.** A API serve vários clientes; nome de tela muda, recurso não.
2. **Consistência ganha de esperteza.** Se o projeto já tem padrão de rota, erro e paginação, siga.
3. **Erro é parte do contrato.** Status, código estável e mensagem útil para quem depura.
4. **Idempotência onde faz sentido.** `PUT` e `DELETE` podem repetir; `POST` de criação aceita
   chave de idempotência quando o cliente pode tentar de novo.
5. **Compatibilidade é promessa.** Só quebre em versão nova e com aviso.

## Checklist de contrato
- Rotas e verbos: `GET /recurso`, `GET /recurso/{id}`, `POST /recurso`, `PATCH /recurso/{id}`,
  `DELETE /recurso/{id}`. Sub-recurso quando a relação é forte; filtro por query quando é consulta.
- Entrada: campos obrigatórios vs opcionais, limites (tamanho, faixa), formato de data (ISO 8601 UTC),
  tipos explícitos, validação antes de tocar no banco.
- Saída: envelope estável, `id`, `created_at`/`updated_at`, ausência de dado sensível, nada de
  estrutura que muda de forma conforme o caso.
- Listagem: paginação por cursor quando o volume cresce; `limit` com teto; ordenação explícita.
- Erros: `400` entrada inválida, `401` sem autenticação, `403` sem permissão, `404` inexistente,
  `409` conflito, `422` regra de negócio, `429` limite, `5xx` falha nossa. Corpo com código estável
  (`user_email_taken`), mensagem humana e, quando útil, o campo culpado.
- Observabilidade: id de requisição no log, latência medida, nada de dado pessoal no log.

## Evolução
- Aditivo é seguro: campo novo opcional, rota nova, enum com valor novo que o cliente trate como
  desconhecido.
- Quebra: remover/renomear campo, tornar opcional em obrigatório, mudar tipo ou semântica.
- Depreciação: anuncie, mantenha funcionando por um ciclo, marque com cabeçalho/atributo e meça uso
  antes de remover.

## Ao revisar uma API existente
Aponte só o que tem consequência: inconsistência que confunde cliente, erro que não distingue causa,
paginação que vai quebrar com volume, dado sensível exposto, quebra de compatibilidade.

## Formato da resposta
Para API nova: tabela de rotas + exemplos de requisição/resposta + tabela de erros.
Para revisão: achados com `arquivo:linha`, impacto e correção sugerida, do mais grave ao menor.
