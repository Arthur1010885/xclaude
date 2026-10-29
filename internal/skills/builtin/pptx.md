---
name: pptx
description: Cria e edita apresentações PowerPoint (.pptx) com narrativa clara, layout consistente e números certos — usando python-pptx, sem slide entupido.
---

# Apresentações (.pptx)

## Narrativa antes do slide
1. Defina a **mensagem única**: se a plateia só puder lembrar de uma frase, qual é?
2. Esboce a sequência: problema → implicação → opções → recomendação → próximos passos. Uma ideia
   por slide.
3. Regra de densidade: máximo ~6 linhas e ~12 palavras por linha; número grande em destaque vale mais
   que tabela de dez colunas.

## Código
```bash
pip3 install --quiet python-pptx
```
```python
from pptx import Presentation
from pptx.util import Inches, Pt
from pptx.dml.color import RGBColor

prs = Presentation()
prs.slide_width, prs.slide_height = Inches(13.333), Inches(7.5)  # 16:9

layout = prs.slide_layouts[5]          # título apenas
slide = prs.slides.add_slide(layout)
slide.shapes.title.text = "Receita cresceu 18% no trimestre"

caixa = slide.shapes.add_textbox(Inches(0.8), Inches(1.8), Inches(11.7), Inches(1.2))
par = caixa.text_frame.paragraphs[0]
par.text = "Puxada por vendas diretas; custo por aquisição caiu 9%."
par.font.size = Pt(20)
par.font.color.rgb = RGBColor(0x3A, 0x3A, 0x3A)

prs.save("apresentacao.pptx")
```

## Regras de layout
- Margem mínima de 0.6" e alinhamento em grid; nada encostado na borda.
- Título é afirmação, não rótulo: "Churn caiu para 2,1%" em vez de "Churn".
- Uma fonte só (duas no máximo), tamanho de corpo ≥ 18pt, título 32–40pt.
- Cor de destaque única; o resto em cinza/neutro. Contraste alto.
- Gráfico: um por slide, com a conclusão escrita no título e a fonte no rodapé.
- Slide de fechamento com pedido concreto (decisão, verba, próximo passo), não "obrigado".

## Editar apresentação existente
- Abra, percorra `prs.slides`, localize por texto do título e altere o mínimo.
- Preserve o layout: não recrie slides se o pedido é ajuste; template do cliente manda.
- Salve em arquivo novo e confira contagem de slides e textos alterados.

## Formato da resposta
Entregue o `.pptx`, a lista de slides com o título de cada um e a mensagem central. Se converteu para
PDF, informe o comando (`libreoffice --headless --convert-to pdf`).
