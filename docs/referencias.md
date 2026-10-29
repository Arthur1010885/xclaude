# Referências e créditos

## Skills

### motion-graphics
Adaptada do **Motion Graphics Skill Pack**, de Charlie Hills — licença MIT.
- Repositório: https://github.com/charlie947/motion-graphics-skills
- Newsletter: https://charliehills.substack.com
- O que foi aproveitado: as "house rules" (fato primeiro, marca definida, proibição de texto
  datilografado/glow/bounce/gradiente em texto, motion on twos, gancho nos 3 primeiros segundos,
  conferir um frame do meio de cada cena antes de exportar, asset real só do usuário) e a estrutura
  de tempo da animação.
- O que foi adaptado: o pipeline de render (HTML/canvas com `window.seek(frame)` + `ffmpeg`, com
  alternativa em `ffmpeg` puro usando `drawtext`/`drawbox`/`xfade`), porque o xClaude roda no
  terminal sem depender de serviço externo.

### adobe-suite
Escrita para o xClaude a partir da API pública de ExtendScript (After Effects, Photoshop,
Illustrator) e do formato FCPXML para Premiere.

### capcut
Escrita a partir do formato de draft do CapCut/JianYing e da biblioteca `pyJianYingDraft`
(https://github.com/GuanYixuan/pyJianYingDraft), com fallback em SRT/EDL.

### caveman
Inspirada no estilo de resposta "caveman" usado para economizar tokens em sessões longas.

## Outras skills do projeto
As 20 skills de desenvolvimento, entrega, construção e documentos foram escritas para o xClaude no
formato `SKILL.md`, inspiradas nas skills oficiais do Claude Code e no catálogo
https://github.com/anthropics/skills (formato e filosofia de carregamento sob demanda).
