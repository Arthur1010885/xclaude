---
name: tdd
description: Implementa comportamento novo ou corrige bug pelo ciclo red-green-refactor — escreve o teste que falha primeiro e só então o código que faz passar.
---

# Desenvolvimento guiado por teste

## Como conduzir
1. **Descubra como o projeto testa**: `grep` por arquivos de teste, leia o runner (`Makefile`,
   `package.json`, `pyproject.toml`, `go.mod`) e rode a suíte atual. Se ela já está vermelha, anote
   quais falhas são pré-existentes e não mexa nelas.
2. **Escreva o teste primeiro**, no estilo do projeto (mesma biblioteca, mesmo padrão de nomes,
   mesmo nível de abstração). O teste descreve o comportamento, não a implementação.
3. **Rode e veja falhar** pelo motivo certo — não por erro de sintaxe ou import faltando. Falha pelo
   motivo certo é a prova de que o teste mede alguma coisa:
   - Go: `go test ./caminho/... -run TestNome -count=1 -v`
   - JS/TS: `npx vitest run caminho/arquivo.test.ts` (ou `jest`, conforme o projeto)
   - Python: `python3 -m pytest caminho/test_x.py::test_nome -x -q`
4. **Implemente o mínimo** que faz passar. Sem generalidade preventiva.
5. **Rode o teste novo e depois a suíte inteira** para garantir que nada quebrou.
6. **Refatore com a suíte verde**: nomes, duplicação, extração. Rode de novo a cada passo.
7. Repita para o próximo comportamento.

## O que testar
- O caminho feliz, e **um caso de borda por vez**: vazio, limite, negativo, nulo, duplicado, erro de
  rede/IO, entrada grande.
- Bug reportado: primeiro um teste que **reproduz** o bug (vermelho), depois a correção.
- Prefira testes rápidos e determinísticos: sem rede real, sem relógio real, sem ordem implícita.

## O que evitar
- Teste que passa sempre (sem asserção real) ou que testa o mock.
- Teste gigante com dez asserções: quebre em casos nomeados.
- Corrigir o teste para o código passar, quando o comportamento é que está errado.
- Escrever código antes do teste e depois "encaixar" um teste — isso não é TDD, é decoração.

## Formato da resposta
Mostre o teste que falhou (com a saída real), o código mínimo que passou e a suíte completa no fim.
Se preferiu não usar TDD, diga o motivo concreto.
