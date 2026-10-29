---
name: docs
description: Escreve ou atualiza README, comentários e documentação de API no tom e formato do projeto.
---

# Documentação

## README
Ordem que funciona: o que é (1 parágrafo) → instalação → uso rápido (comando copiável) → configuração → exemplos → arquitetura em 5 linhas → limitações → licença.

## Comentários de código
- Comente o **porquê** e as restrições, nunca o óbvio (`// incrementa i` é ruído).
- Doc comment em toda API pública: o que faz, parâmetros, erros, exemplo de uso.
- Marque dívida com `TODO(nome): motivo` e condição de remoção.

## Regras
- Escreva no idioma do projeto (verifique o restante dos arquivos).
- Exemplos precisam ser reais e executáveis; teste o comando antes de publicar.
- Sem adjetivos de marketing. Sem "simplesmente", "basta".
