---
name: docx
description: Cria e edita documentos Word (.docx) com formatação real — títulos, tabelas, listas, cabeçalho, sumário e controle de alterações — usando python-docx.
---

# Documentos Word (.docx)

## Ambiente
```bash
pip3 install --quiet python-docx
python3 -c "import docx; print(docx.__version__)"
```
Leitura de texto rápido: `unzip -p arquivo.docx word/document.xml | sed 's/<[^>]*>//g'` (bom para
conferir conteúdo sem abrir).

## Estrutura mínima
```python
from docx import Document
from docx.shared import Pt, Cm, RGBColor
from docx.enum.text import WD_ALIGN_PARAGRAPH

doc = Document()
sec = doc.sections[0]
sec.top_margin = sec.bottom_margin = Cm(2.5)

# estilos base
normal = doc.styles["Normal"]
normal.font.name = "Calibri"
normal.font.size = Pt(11)

doc.add_heading("Título do documento", level=0)
doc.add_paragraph("Resumo em uma ou duas frases.")
doc.add_heading("1. Seção", level=1)
p = doc.add_paragraph("Texto com ")
p.add_run("ênfase").bold = True
p.add_run(" e código ")
p.add_run("var x = 1").font.name = "Consolas"

tabela = doc.add_table(rows=1, cols=3)
tabela.style = "Light Grid Accent 1"
cab = tabela.rows[0].cells
for i, titulo in enumerate(["Item", "Valor", "Obs."]):
    cab[i].text = titulo

doc.save("relatorio.docx")
```

## Regras de qualidade
- **Hierarquia**: `level=0` só para o título do documento; seções em `level=1`, subseções em `level=2`.
  Nunca pule nível para "ficar maior".
- **Estilo, não formatação solta**: ajuste o estilo (`Normal`, `Heading 1`) uma vez; evite mudar fonte
  parágrafo por parágrafo.
- **Tabela**: cabeçalho em negrito, primeira coluna alinhada à esquerda, números à direita, largura
  fixa quando o conteúdo é previsível.
- **Sumário**: `doc.add_paragraph()._p` não cria campo; para sumário de verdade, insira o campo
  `TOC` e avise que o Word precisa atualizar (F9).
- **Quebra de página** antes de seção longa: `doc.add_page_break()`.
- **Cabeçalho/rodapé**: `sec.header.paragraphs[0].text = "..."`; número de página exige campo.
- **Imagem**: `doc.add_picture("grafico.png", width=Cm(15))`, sempre com legenda em itálico abaixo.

## Editar documento existente
1. `Document("entrada.docx")` preserva estilos e conteúdo.
2. Localize o trecho por texto (`for p in doc.paragraphs: if "termo" in p.text`).
3. Substitua em `run` (mantém formatação) e não em `paragraph.text` (apaga formatação).
4. Salve em arquivo novo; nunca sobrescreva o original sem cópia.

## Formato da resposta
Entregue o arquivo `.docx`, um resumo do que ele contém e o comando para regenerar. Se converteu para
PDF, diga a ferramenta usada (`libreoffice --headless --convert-to pdf`).
