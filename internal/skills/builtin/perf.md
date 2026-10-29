---
name: perf
description: Diagnostica gargalos com medição antes e depois, otimizando o que realmente pesa.
---

# Performance

1. **Meça primeiro.** Sem número, não há otimização. Use benchmark, profiler, `time`, log de duração.
2. Encontre o hot path: 80% do tempo costuma estar em poucos lugares. Não otimize o que roda uma vez.
3. Cheque o óbvio antes do exótico:
   - consulta N+1, índice ausente, full scan;
   - alocação em loop, concatenação de string, cópia de slice grande;
   - trabalho repetido que poderia ser cacheado;
   - serialização/deserialização desnecessária;
   - I/O de rede em série que poderia ser paralelo.
4. Aplique **uma** mudança, meça de novo, mantenha só o que ganhou.
5. Relate: linha de base, mudança, resultado, custo de complexidade introduzido.

Nunca troque clareza por micro-otimização sem ganho medido.
