---
name: capcut
description: Monta projeto do CapCut com timeline pronta — cortes, textos, trilha e legendas — gerando pasta de draft (draft_content.json) ou SRT/EDL para importar quando a geração direta não for possível.
---

# CapCut: montar pela timeline

## Caminhos possíveis
| Caminho | Quando usar | Como |
|---|---|---|
| Draft gerado por código | precisa de cortes, texto e trilha posicionados | `pyJianYingDraft` monta `draft_content.json` + `draft_meta_info.json` |
| SRT + EDL | legenda e corte simples, sem depender de formato interno | importar no CapCut e ajustar |
| Roteiro de montagem | quando o usuário quer decidir no app | markdown com timecode, clipe e efeito |

## Draft com pyJianYingDraft
```bash
pip3 install --quiet pyJianYingDraft
```
```python
import pyJianYingDraft as draft
from pyJianYingDraft import trange, ClipSettings

pasta = "motion/capcut"
script = draft.ScriptFile(1080, 1920, 30)          # reel vertical 30 fps

video = draft.VideoMaterial("assets/clipe1.mp4")
script.add_track(draft.TrackType.video)
script.add_segment(draft.VideoSegment(video, trange("0s", "3.5s")))

texto = draft.TextSegment("Seu texto aqui", trange("0.3s", "3s"))
texto.style = draft.TextStyle(size=12, color=(1.0, 0.92, 0.82), align=1)
script.add_track(draft.TrackType.text)
script.add_segment(texto)

script.dump(pasta)                                  # grava o draft
```
- Resolução: 1080×1920 (reel/TikTok), 1080×1350 (feed), 1920×1080 (YouTube).
- Corte sempre em frame, não em segundo quebrado.
- Texto: tamanho relativo à altura, alinhamento central, contraste alto.
- Trilha: `AudioMaterial` + `AudioSegment`, com fade in/out de 0.3s.

## Onde o CapCut lê o draft
- Windows: `%LOCALAPPDATA%\CapCut\User Data\Projects\com.lveditor.draft\`
- macOS: `~/Movies/CapCut/User Data/Projects/com.lveditor.draft/`
- JianYing (chinês): `%LOCALAPPDATA%\JianyingPro\User Data\Projects\com.lveditor.draft\`
Copie a pasta gerada para lá, reabra o CapCut e o projeto aparece na lista. Versões novas podem
migrar o draft ao abrir — avise o usuário.

## Fallback: SRT + EDL
```bash
# SRT de legendas
printf '1\n00:00:00,300 --> 00:00:03,000\nSeu texto aqui\n\n' > motion/capcut/legendas.srt
```
EDL (CMX3600) para cortes:
```
TITLE   montagem
FCM: NON-DROP FRAME
001  AX       V     C        00:00:00:00 00:00:03:12 00:00:00:00 00:00:03:12
```
O CapCut importa SRT direto; EDL entra via "Importar mídia" em alguns builds — se não entrar, entregue
o roteiro de montagem.

## Regras
- Nunca mover nem sobrescrever draft existente do usuário: gere pasta com nome próprio.
- Confira duração total e que todo clipe existe no disco antes de gravar o draft.
- Se a versão do CapCut for nova e o draft não abrir, o plano B é SRT + roteiro — diga isso antes.
- Áudio e vídeo com fps diferente do projeto causam drift: normalize antes com ffmpeg.

## Formato da resposta
Pasta gerada, onde copiar, o que aparece ao abrir e o que conferir (duração, cortes, legenda).
