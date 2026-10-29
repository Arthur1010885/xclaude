---
name: xlsx
description: Cria e edita planilhas Excel (.xlsx) com fórmulas, formatação, tabelas e gráficos usando openpyxl — e analisa planilhas existentes sem quebrar fórmulas.
---

# Planilhas Excel (.xlsx)

## Ambiente
```bash
pip3 install --quiet openpyxl
```

## Estrutura recomendada
```python
from openpyxl import Workbook
from openpyxl.styles import Font, PatternFill, Alignment
from openpyxl.utils import get_column_letter
from openpyxl.chart import BarChart, Reference

wb = Workbook()
ws = wb.active
ws.title = "Resumo"

ws["A1"] = "Relatório de vendas"
ws["A1"].font = Font(size=14, bold=True)
ws.merge_cells("A1:D1")

cabecalho = ["Mês", "Receita", "Custo", "Margem"]
for i, titulo in enumerate(cabecalho, start=1):
    c = ws.cell(row=3, column=i, value=titulo)
    c.font = Font(bold=True, color="FFFFFF")
    c.fill = PatternFill("solid", fgColor="D97757")
    c.alignment = Alignment(horizontal="center")

ws["A4"] = "Janeiro"
ws["B4"] = 12000
ws["C4"] = 8000
ws["D4"] = "=B4-C4"                    # fórmula, não valor calculado
ws["B4"].number_format = '#,##0.00'
ws.column_dimensions["B"].width = 14

grafico = BarChart()
grafico.title = "Receita por mês"
grafico.add_data(Reference(ws, min_col=2, min_row=3, max_row=4), titles_from_data=True)
grafico.set_categories(Reference(ws, min_col=1, min_row=4, max_row=4))
ws.add_chart(grafico, "F3")

wb.save("relatorio.xlsx")
```

## Regras
- **Fórmula em vez de número fixo** quando o dado deriva de outro: planilha que não recalcula é
  armadilha. Referência por célula (`=B4-C4`), nunca valor colado.
- **Uma aba por assunto**, com nome curto e sem acento (`Resumo`, `Dados`, `Parametros`).
- **Cabeçalho congelado**: `ws.freeze_panes = "A4"`.
- **Largura definida** para coluna de texto; número com formato (`#,##0.00`, `0%`, `dd/mm/aaaa`).
- **Sem célula mesclada em tabela de dados** — quebra ordenação, filtro e fórmula.
- **Validação** em campo de escolha: `DataValidation(type="list", formula1='"Sim,Não"')`.
- **Aba de dados crus separada** da aba de apresentação; o resumo lê da aba crua.

## Ler planilha existente
```python
from openpyxl import load_workbook
wb = load_workbook("entrada.xlsx", data_only=True)   # data_only lê o valor calculado
for linha in wb["Dados"].iter_rows(min_row=2, values_only=True):
    print(linha)
```
`data_only=True` devolve `None` se o arquivo nunca foi aberto no Excel (fórmula sem valor em cache).
Nesse caso, leia com `data_only=False` e calcule você mesmo, ou avise o usuário.

## Editar sem destruir
- Carregue, altere células específicas, salve em arquivo novo.
- Não recrie a planilha do zero se o pedido é "ajustar": gráfico, formato condicional e validação se
  perdem.
- Confira o resultado reabrindo e imprimindo algumas células — não confie só no `save()`.

## Formato da resposta
Entregue o `.xlsx`, diga as abas criadas, quais células têm fórmula e o comando para regenerar.
