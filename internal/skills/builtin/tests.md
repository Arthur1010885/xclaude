---
name: tests
description: Escreve e roda testes focados, com casos de borda, seguindo o padrão já usado no projeto.
---

# Testes

## Antes de escrever
- Descubra o padrão existente: framework, local dos arquivos, helpers, fixtures. `grep` por `Test`/`describe`/`it(`.
- Rode a suíte atual e registre o estado (verde/vermelho).

## O que cobrir
1. Caminho feliz: só o essencial.
2. Bordas: vazio, zero, negativo, limite, unicode, nil, erro de rede, timeout.
3. Regressão: o caso exato do bug, que falha sem a correção.
4. Determinismo: nada de depender de relógio, rede ou ordem de execução; injete dependências.

## Estilo
- Nome do teste descreve comportamento, não implementação.
- Um motivo para falhar por teste; asserções específicas com mensagem útil.
- Sem snapshot gigante, sem mock de tudo. Prefira fakes simples.

## Entrega
Rode a suíte e mostre a saída real (não invente resultados). Se algum teste não puder rodar no ambiente, diga o comando exato que falta.
