#!/usr/bin/env python3
"""Converte a saída colorida do xClaude em uma imagem de terminal (PNG).

Uso: python3 scripts/term2png.py entrada.raw saida.png ["título da janela"] [linhas]

Ferramenta de documentação: gera os screenshots usados no README.
"""
import re
import sys

from fontTools.ttLib import TTFont
from PIL import Image, ImageDraw, ImageFont

MONO = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"
MONO_BOLD = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono-Bold.ttf"
FALLBACKS = [
    "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
    "/usr/share/fonts/truetype/noto/NotoSansSymbols2-Regular.ttf",
]

SIZE = 17
PAD = 26
BAR = 42
BG = (13, 11, 20)
BAR_BG = (24, 21, 34)
FG = (229, 231, 235)

SGR = re.compile(r"\x1b\[([0-9;]*)m")
OTHER_CSI = re.compile(r"\x1b\[[0-9;]*[A-NS-Ta-ln-su-z]")

# Blocos são desenhados como retângulos para as células ficarem coladas,
# exatamente como num terminal de verdade.
BLOCKS = {
    "█": (0, 0, 1.0),   # bloco cheio
    "▀": (0, 0, 0.5),   # metade superior
    "▄": (0, 0.5, 0.5), # metade inferior
}


def clean(text: str) -> str:
    text = text.replace("\r", "")
    text = OTHER_CSI.sub("", text)
    return "".join(ch for ch in text if ch in "\t\x1b" or ord(ch) >= 32)


def parse(line: str):
    """Devolve lista de (texto, cor, negrito)."""
    spans = []
    fg, bold, dim = None, False, False
    pos = 0
    for m in SGR.finditer(line):
        text = line[pos:m.start()]
        if text:
            spans.append((text, fg if not dim or fg else (110, 110, 122), bold))
        pos = m.end()
        codes = [c for c in m.group(1).split(";") if c != ""]
        i = 0
        while i < len(codes):
            c = codes[i]
            if c == "0":
                fg, bold, dim = None, False, False
            elif c == "1":
                bold = True
            elif c == "2":
                dim = True
            elif c == "39":
                fg = None
            elif c == "38" and i + 4 < len(codes) and codes[i + 1] == "2":
                fg = (int(codes[i + 2]), int(codes[i + 3]), int(codes[i + 4]))
                i += 4
            elif c == "48" and i + 4 < len(codes) and codes[i + 1] == "2":
                i += 4
            i += 1
    rest = line[pos:]
    if rest:
        spans.append((rest, fg if not dim or fg else (110, 110, 122), bold))
    return spans


class Fonts:
    """Cadeia de fontes: monoespaçada + fallbacks para símbolos."""

    def __init__(self):
        self.mono = ImageFont.truetype(MONO, SIZE)
        self.mono_bold = ImageFont.truetype(MONO_BOLD, SIZE)
        self.fallbacks = [ImageFont.truetype(p, SIZE) for p in FALLBACKS]
        self.coverage = []
        for path in FALLBACKS:
            self.coverage.append(set(TTFont(path, lazy=True).getBestCmap().keys()))
        self.mono_cov = set(TTFont(MONO, lazy=True).getBestCmap().keys())
        self.cw = self.mono.getlength("M")

    def pick(self, ch: str, bold: bool):
        code = ord(ch)
        if code in self.mono_cov:  # ASCII, latim e símbolos que a mono cobre
            return self.mono_bold if bold else self.mono
        for i, cov in enumerate(self.coverage):
            if code in cov:
                return self.fallbacks[i]
        return self.mono_bold if bold else self.mono


def render(raw_path: str, out_path: str, title: str, skip: int = 0, limit: int = 40):
    with open(raw_path, encoding="utf-8", errors="replace") as fh:
        lines = [clean(l) for l in fh.read().split("\n")]
    lines = lines[skip:]
    if limit:
        lines = lines[:limit]
    # o pty ecoa o que foi digitado: descarta as primeiras linhas sem cor
    while lines and "\x1b" not in lines[0]:
        lines.pop(0)
    while lines and lines[-1].strip() == "":
        lines.pop()
    while lines and ("$ " in lines[-1][:40] or lines[-1].startswith("ubuntu@")):
        lines.pop()

    fonts = Fonts()
    cw = fonts.cw
    lh = int(SIZE * 1.42)

    cols = 60
    for line in lines:
        cols = max(cols, sum(len(t) for t, *_ in parse(line)))
    width = int(PAD * 2 + cw * cols) + 8
    height = PAD * 2 + BAR + lh * len(lines) + 12

    img = Image.new("RGB", (width, height), BAR_BG)
    d = ImageDraw.Draw(img)
    d.rounded_rectangle([0, 0, width - 1, height - 1], radius=14, fill=BAR_BG)
    d.rectangle([0, BAR, width, height], fill=BG)
    d.rectangle([0, BAR - 2, width, BAR], fill=(40, 34, 56))

    for i, color in enumerate([(255, 95, 86), (255, 189, 46), (39, 201, 63)]):
        cx = 22 + i * 20
        d.ellipse([cx - 7, BAR // 2 - 7, cx + 7, BAR // 2 + 7], fill=color)
    d.text((width / 2, BAR / 2), title, font=fonts.mono, fill=(150, 145, 165), anchor="mm")

    y = BAR + PAD
    for line in lines:
        x = PAD
        for text, color, bold in parse(line):
            fill = color or FG
            for ch in text:
                if ch == "\t":
                    x += cw * 4
                    continue
                if ch in BLOCKS:
                    dx, dyf, hf = BLOCKS[ch]
                    top = y + dyf * lh
                    d.rectangle([x + dx, top, x + cw - 0.4, top + hf * lh], fill=fill)
                    x += cw
                    continue
                font = fonts.pick(ch, bold)
                d.text((x, y), ch, font=font, fill=fill)
                x += cw
        y += lh

    img.save(out_path)
    print(f"{out_path}  {width}x{height}")


if __name__ == "__main__":
    args = sys.argv[1:]
    render(args[0], args[1], args[2] if len(args) > 2 else "xclaude",
           limit=int(args[3]) if len(args) > 3 else 40)
