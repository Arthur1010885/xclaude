---
name: adobe-suite
description: Edita e anima em After Effects, Premiere, Photoshop e Illustrator com o programa aberto — gera ExtendScript (.jsx), FCPXML ou projeto e entrega o comando para aplicar, sem clicar em menu.
---

# Adobe com o programa aberto

## Antes de gerar
1. Descubra o que está aberto (o comando `/adobe` já mostra) e a versão do app: a API de script muda
   entre versões — `app.version` no ExtendScript diz a verdade.
2. Pergunte só o que falta e trava a execução: caminho do projeto, composição/sequência alvo,
   duração, resolução e fps.
3. Trabalhe em cópia: gere `projeto_v2.aep`/`.prproj` ou instrua "salvar como" antes de rodar.

## After Effects (ExtendScript)
```javascript
// motion/logo-in.jsx  — rodar com: afterfx -r motion/logo-in.jsx
app.beginUndoGroup("logo-in");
var comp = app.project.activeItem;
if (!comp || !(comp instanceof CompItem)) { alert("Abra uma composição."); }
else {
  var logo = comp.layers.add("logo.png");        // asset precisa existir no projeto
  logo.startTime = 0;
  var p = logo.property("Position");
  p.setValueAtTime(0, [comp.width / 2, comp.height + 200]);
  p.setValueAtTime(1.2, [comp.width / 2, comp.height / 2]);
  var e = new KeyframeEase(0, 75);               // easeOutCubic aproximado
  p.setTemporalEaseAtKey(2, [e], [e]);
  logo.property("Opacity").setValueAtTime(0, 0);
  logo.property("Opacity").setValueAtTime(0.4, 100);
}
app.endUndoGroup();
```
- `beginUndoGroup`/`endUndoGroup` sempre — o usuário precisa poder desfazer com um Ctrl+Z.
- Verifique `activeItem` antes de agir; nunca presuma composição aberta.
- Texto: crie com `comp.layers.addText()` e ajuste `sourceText` via `TextDocument`.
- Para animar por expressão, prefira `expression` a dezenas de keyframes.

## Photoshop e Illustrator (ExtendScript)
```javascript
// Photoshop: abre, redimensiona e salva em PNG
app.open(File("/caminho/entrada.psd"));
var d = app.activeDocument;
d.resizeImage(UnitValue(1920, "px"), null, 72, ResampleMethod.BICUBIC);
var opt = new PNGSaveOptions(); opt.compression = 9;
d.saveAs(File("/caminho/saida.png"), opt, true, Extension.LOWERCASE);
```
Illustrator usa `app.activeDocument.exportFile(file, ExportType.PNG24)`. Em ambos, feche o documento
sem salvar por cima do original.

## Premiere Pro
- Automação por script é limitada: o caminho confiável é **FCPXML** (importa sequência com clipes,
  cortes e textos) ou um `.prproj` gerado por template.
- Para cortes em lote, gere um EDL/FCPXML e instrua `Arquivo > Importar`.
- ExtendScript no Premiere existe (via CEP), mas exige painel instalado — não prometa sem verificar.

## Executar sem sair do terminal
```bash
# macOS
osascript -e 'tell application "Adobe After Effects 2025" to DoScriptFile "/caminho/motion/logo-in.jsx"'
# Windows
"C:\Program Files\Adobe\Adobe After Effects 2025\Support Files\afterfx.exe" -r "C:\caminho\motion\logo-in.jsx"
```
Se o app não estiver aberto, avise: o script precisa dele rodando.

## Regras
- Nunca sobrescreva o projeto do usuário: salve como novo arquivo.
- Script tem que ser idempotente: rodar duas vezes não pode duplicar camada.
- Diga o resultado esperado em uma linha e o que fazer se der erro (versão, caminho, permissão).
- Sem inventar API: se não tiver certeza do método na versão, escreva o script defensivo
  (`if (typeof x === "function")`) e diga o que validar.

## Formato da resposta
Arquivos gerados (caminho), comando para aplicar, o que deve acontecer na tela, e como desfazer.
