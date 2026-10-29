---
name: sql
description: Escreve, revisa e otimiza SQL — consultas corretas, índices adequados, migrações seguras e diagnóstico de consulta lenta.
---

# SQL sem dor de cabeça

## Escrever consulta
1. **Escreva a pergunta em português** antes do SQL. Se a pergunta tem "todos os X que têm Y e nunca
   Z", o SQL tem `JOIN`/`NOT EXISTS` — não `DISTINCT` para esconder duplicata.
2. Comece simples e vá adicionando filtro. `EXPLAIN` (ou `EXPLAIN ANALYZE`) antes de considerar pronto.
3. Prefira `JOIN` explícito a `JOIN` implícito na cláusula `WHERE`.
4. `LEFT JOIN` + `WHERE coluna IS NULL` é o jeito certo de achar ausência; `NOT IN` com `NULL` no
   conjunto devolve vazio — use `NOT EXISTS`.

## Revisar consulta lenta
- Rode `EXPLAIN ANALYZE` e procure: varredura completa em tabela grande, estimativa muito distante do
  real, ordenação em disco, laço aninhado sobre conjunto grande.
- Índice ajuda quando a coluna aparece em filtro seletivo, junção ou ordenação. Índice composto:
  coluna mais seletiva primeiro, na ordem em que as consultas filtram.
- Índice tem custo: escrita mais lenta e mais disco. Não crie por reflexo.
- `SELECT *` em tabela larga, função aplicada sobre a coluna do filtro (`WHERE date(col) = ...`) e
  `LIKE '%algo'` impedem uso de índice.
- Paginação grande: `LIMIT/OFFSET` alto custa; prefira cursor por chave (`WHERE id > ? ORDER BY id`).

## Migração segura
1. Adicione coluna como anulável (ou com default barato) — nunca `NOT NULL` sem default em tabela grande.
2. Faça backfill em lotes, com pausa, e acompanhe o impacto.
3. Só depois aplique `NOT NULL`/constraint, em migração separada.
4. Crie índice de forma concorrente quando o banco permitir (`CREATE INDEX CONCURRENTLY`).
5. Escreva o `DOWN` e teste o rollback em base de teste.
6. Nunca renomeie ou remova coluna em uso no mesmo deploy que muda o código: faça em duas fases.

## Transações
- Mantenha transação curta; nada de chamada de rede dentro dela.
- Saiba o nível de isolamento e o que ele permite: leitura fantasma, escrita perdida.
- Ordem de acesso consistente entre transações evita deadlock. Se houver deadlock, o banco mata uma —
  trate com retry.

## Segurança
- Parâmetro vinculado sempre. Concatenação de string em SQL é injeção, mesmo "interno".
- `DELETE`/`UPDATE` sem `WHERE` em revisão: aponte como bloqueante. Sugira rodar o `SELECT`
  equivalente antes.

## Formato da resposta
Mostre a consulta, o plano (`EXPLAIN`) quando for otimização, e o ganho medido antes/depois.
