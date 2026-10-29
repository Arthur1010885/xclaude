---
name: security
description: Auditoria de segurança focada em segredos, injeção, autorização e dependências.
---

# Auditoria de segurança

## Checklist
- **Segredos**: chaves, tokens e senhas fora do repositório. Verifique histórico (`git log -S`), `.env`, configs e logs.
- **Injeção**: SQL/NoSQL montado por string, `exec` com entrada do usuário, template sem escape, path traversal (`../`).
- **Autorização**: toda rota valida o dono do recurso? Há IDOR (acesso por id sequencial)? O tenant é checado no servidor?
- **Entrada**: validação de tipo/tamanho, upload sem verificação de conteúdo, SSRF em URL fornecida pelo usuário.
- **Criptografia**: hash de senha com bcrypt/argon2, TLS verificado, aleatoriedade criptográfica (`crypto/rand`).
- **Dependências**: versões com CVE conhecida, pacote abandonado, script de pós-instalação suspeito.

## Saída
Para cada achado: severidade (crítica/alta/média/baixa), local, cenário de exploração em uma frase e correção concreta. Sem alarmismo: se não for explorável no contexto, diga.
