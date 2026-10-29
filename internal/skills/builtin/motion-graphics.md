---
name: motion-graphics
description: Cria motion graphics com código — kinetic typography, gráfico animado, abertura, reel — desenhando cada frame em HTML/canvas e renderizando MP4 com ffmpeg. Use quando pedirem animação, vinheta, motion, reel ou vídeo sem gravar tela.
---

# Motion graphics em código

Baseado no *Motion Graphics Skill Pack* de Charlie Hills (MIT), com o pipeline adaptado ao xClaude:
sem After Effects, sem gerador de vídeo — o frame é código, o render é ffmpeg.

## Regras da casa
1. **Fato primeiro.** Todo nome, data e número na tela vem de uma lista que o usuário aprovou. Nada
   inventado, nada "arredondado para ficar bonito".
2. **Marca definida.** Cor hex, fonte e logo vêm do usuário ou de um `MOTION.md`/`brand.md` no
   projeto. Sem isso, pergunte — não use o padrão genérico e chame de pronto.
3. **Proibido por padrão:** texto datilografado, glow, bounce, gradiente em texto, fundo
   roxo-para-azul.
4. **Movimento em dois quadros** (motion on twos) quando o visual é artesanal: segure cada pose por 2
   quadros a 24 fps.
5. **Os 3 primeiros segundos carregam o gancho.** Primeiro frame vazio é corte.
6. **Confira antes de exportar:** um frame do meio de cada cena, olhando texto cortado, sobreposição e
   número errado.
7. **Asset real só do usuário.** Logo e screenshot vêm do arquivo dele, nunca redesenhados de memória.

## Pipeline
```bash
# 1. ambiente
ffmpeg -version | head -1
node -v && npm -v          # só se for usar Remotion/GSAP via node

# 2. desenhar: um HTML por cena com função de seek determinística
#    window.seek = (frame) => { ... }  → mesmo frame, mesmo pixel, sempre

# 3. render frame a frame (Playwright/Chromium headless) e montar com ffmpeg
python3 render.py --frames 0..359 --out frames/    # gera PNG por frame
ffmpeg -y -framerate 24 -i frames/%04d.png -c:v libx264 -pix_fmt yuv420p \
       -crf 18 -movflags +faststart saida.mp4

# 4. conferir
ffprobe -v error -show_entries format=duration:stream=width,height,r_frame_rate saida.mp4
ffmpeg -y -ss 2 -i saida.mp4 -frames:v 1 check-2s.png     # olhe o frame
```

### Sem Chromium: ffmpeg puro
Título, contador, barra e gráfico simples saem direto com `drawtext`, `drawbox`, `geq` e `xfade`.
Menos flexível, zero dependência:
```bash
ffmpeg -y -f lavfi -i color=c=0x0F0E0D:s=1920x1080:d=5:r=24 \
  -vf "drawtext=text='RECEITA +18%':fontcolor=0xF5C6A5:fontsize=96:x=(w-text_w)/2:y=(h-text_h)/2:alpha='min(1,t/0.6)'" \
  -c:v libx264 -pix_fmt yuv420p saida.mp4
```

## Estrutura de uma animação
| Tempo | Papel |
|---|---|
| 0–0.5s | gancho visual (forma, número ou pergunta) |
| 0.5–3s | contexto: o que é isso |
| 3–80% | desenvolvimento, uma ideia por cena |
| último 10% | fecho: marca, CTA ou número final |

- Transição: corte seco é o padrão. `xfade` para mudança de assunto.
- Easing: `easeOutCubic` para entrada, `easeInOutQuad` para movimento contínuo. Nada de linear em
  entrada de elemento.
- Tipografia: 1 família, 2 pesos, corpo ≥ 48px em 1080p para leitura em celular.
- Contraste: texto claro em fundo escuro ou o inverso; nunca texto sobre área ocupada.

## Entregáveis
`./motion/<slug>/` com `index.html` (ou `render.py`), `frames/` (opcional), `saida.mp4`,
`check-*.png` e `README.md` dizendo duração, resolução, fps, fontes de fato e decisões de movimento.

## Formato da resposta
Diga o que foi gerado, duração e resolução, o comando de render e o que conferir. Se algum fato veio
do usuário, liste. Se ficou pendente (logo, cor, número), diga em uma linha.
