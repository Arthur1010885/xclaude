---
name: pdf
description: Lê, extrai, junta, divide, preenche e gera arquivos PDF — texto, tabelas e formulários — usando as ferramentas de linha de comando e Python.
---

# Arquivos PDF

## Ler e extrair
```bash
pdftotext -layout entrada.pdf saida.txt      # texto preservando colunas
pdftotext -f 3 -l 5 entrada.pdf -            # páginas 3 a 5 na tela
pdfinfo entrada.pdf                          # páginas, tamanho, metadados
pdftoppm -png -r 150 entrada.pdf pagina      # páginas como imagem (para OCR/visão)
```
- `-layout` é obrigatório para tabela; sem ele as colunas se misturam.
- PDF escaneado não tem texto: extraia imagem e faça OCR (`tesseract pagina-1.png - -l por`).
- Confira a extração: número quebrado em duas linhas e acento perdido são comuns.

## Manipular
```bash
qpdf --empty --pages a.pdf b.pdf 1-3 -- saida.pdf   # juntar
qpdf entrada.pdf --pages . 1-5 -- parte1.pdf        # dividir
qpdf --decrypt --password=SENHA entrada.pdf saida.pdf
gs -sDEVICE=pdfwrite -dCompatibilityLevel=1.5 -dPDFSETTINGS=/ebook -o pequeno.pdf grande.pdf
```

## Gerar PDF
1. **A partir de HTML** (melhor controle visual):
   ```bash
   wkhtmltopdf --enable-local-file-access pagina.html saida.pdf
   # ou: weasyprint pagina.html saida.pdf
   ```
2. **A partir de markdown**: `pandoc doc.md -o doc.pdf --pdf-engine=xelatex` (ou `typst`).
3. **Programático** (`reportlab`): útil para recibo, etiqueta, certificado com posição exata.
4. **A partir de documento existente**: `libreoffice --headless --convert-to pdf arquivo.docx`.

## Formulários
```bash
pdftk formulario.pdf dump_data_fields            # lista os campos
```
Preencher com `pypdf` (`PdfWriter`, `update_page_form_field_values`) e salvar como novo arquivo.
Campo com fonte embutida estranha pode não aceitar acento — teste com o valor real.

## Regras
- Nunca sobrescreva o original; gere `saida.pdf`.
- Se o PDF tem senha, pergunte ao usuário antes de tentar quebrar qualquer coisa.
- Verifique o resultado: contagem de páginas, primeira página renderizada como imagem e texto
  extraído de novo.
- Tamanho importa: acima de ~10 MB para documento simples, comprima e confira legibilidade.

## Formato da resposta
Entregue o arquivo, o que mudou (páginas, campos, tamanho) e o comando para repetir o processo.
