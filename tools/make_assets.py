#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif: mesa do leiloeiro em madeira
escura, martelo, plaqueta numerada e fichas de lote com os dados da demo.
O GIF anima a plaqueta 13 subindo, o lance crescendo e o martelo batendo."""
import math
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
W, H = 960, 600
SERIF = "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf"
SERIF_B = "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf"
CREME = (246, 236, 212)
OURO = (201, 151, 63)
MARROM = (58, 36, 16)
VERMELHO = (179, 64, 42)


def fonte(tam, bold=False):
    try:
        return ImageFont.truetype(SERIF_B if bold else SERIF, tam)
    except OSError:
        return ImageFont.load_default()


LOTES = [
    ("LOTE 1", "Relógio de bolso de prata", "3 elos de procedência · 87 anos",
     "R$ 1.300,00", "plaqueta 07 · teto R$ 1.500,00", None),
    ("LOTE 2", "Vaso de cerâmica azul", "2 elos de procedência · 44 anos",
     "R$ 650,00", "plaqueta 13 · teto R$ 600,00", "ALERTA: passou do teto definido"),
    ("LOTE 3", "Mapa antigo emoldurado", "sem procedência registrada",
     "sem lances", "próximo sugerido R$ 450,00", None),
]


def madeira(d):
    for x in range(0, W, 54):
        tom = 38 + (x // 54 % 3) * 6
        d.rectangle([x, 0, x + 54, H], fill=(tom + 8, tom - 12, 14))
    for i in range(46):
        x = (i * 97) % W
        d.line([x, 0, x + 18, H], fill=(30, 18, 9), width=1)


def martelo(d, cx, cy, angulo):
    """Martelo de leilão: cabeça com anéis dourados e cabo, girando em cx,cy."""
    def rot(px, py):
        r = math.radians(angulo)
        return (cx + px * math.cos(r) - py * math.sin(r),
                cy + px * math.sin(r) + py * math.cos(r))
    # cabo
    d.line([rot(0, 0), rot(0, 118)], fill=(138, 90, 43), width=17)
    # cabeça
    hx, hy = rot(0, -6)
    d.rounded_rectangle([hx - 72, hy - 26, hx + 72, hy + 26], 12, fill=(107, 66, 28))
    for dx in (-58, 44):
        d.rectangle([hx + dx, hy - 26, hx + dx + 14, hy + 26], fill=OURO)
    # base de batida
    d.ellipse([cx - 88, cy + 128, cx + 88, cy + 162], fill=(74, 44, 18))
    d.ellipse([cx - 70, cy + 124, cx + 70, cy + 150], fill=(122, 74, 33))


def plaqueta(d, x, y, numero="13"):
    d.rectangle([x + 38, y + 108, x + 48, y + 168], fill=(107, 66, 28))
    d.rounded_rectangle([x, y, x + 86, y + 112], 7, fill=CREME, outline=(138, 90, 43), width=4)
    d.text((x + 43, y + 16), "PLAQUETA", font=fonte(11, True), fill=MARROM, anchor="ma")
    d.text((x + 43, y + 36), numero, font=fonte(52, True), fill=MARROM, anchor="ma")


def cena(t=1.0, lance_extra=0, vendido=False):
    img = Image.new("RGB", (W, H), (43, 26, 16))
    d = ImageDraw.Draw(img)
    madeira(d)
    d.text((36, 26), "ARA 593 · Antiguidades & Leilões", font=fonte(32, True), fill=(243, 226, 194))
    d.text((36, 68), "mesa do leiloeiro local — não avalia autenticidade nem valor",
           font=fonte(16), fill=(205, 184, 148))
    angulo = -28 + 28 * min(1.0, max(0.0, (t - 0.72) / 0.18)) if t > 0.72 else -28
    martelo(d, 812, 108, angulo)
    sobe = int(58 * min(1.0, t / 0.45))
    plaqueta(d, 668, 150 - sobe)
    x = 36
    for i, (num, nome, proc, valor, detalhe, alerta) in enumerate(LOTES):
        y = 116 + i * 148
        d.rounded_rectangle([x, y, x + 600, y + 132], 5, fill=CREME)
        d.rectangle([x, y, x + 600, y + 12], fill=(122, 74, 33))
        d.rounded_rectangle([x + 486, y + 20, x + 580, y + 48], 3, fill=VERMELHO)
        d.text((x + 533, y + 25), num, font=fonte(16, True), fill=(255, 255, 255), anchor="ma")
        d.text((x + 20, y + 24), nome, font=fonte(23, True), fill=(51, 32, 14))
        d.text((x + 20, y + 56), proc, font=fonte(15), fill=(122, 90, 51))
        v = valor
        if i == 0 and lance_extra:
            v = "R$ %s,00" % format(1300 + lance_extra, ",d").replace(",", ".")
            detalhe = "plaqueta 13 · teto R$ 1.500,00"
        d.text((x + 20, y + 82), v, font=fonte(27, True), fill=MARROM)
        d.text((x + 250, y + 92), detalhe, font=fonte(15), fill=(51, 32, 14))
        if alerta:
            d.text((x + 386, y + 60), alerta, font=fonte(14, True), fill=VERMELHO)
    if vendido:
        d.rounded_rectangle([330, 252, 640, 330], 8, outline=VERMELHO, width=6)
        d.text((485, 268), "VENDIDO", font=fonte(48, True), fill=VERMELHO, anchor="ma")
    d.text((36, H - 30), "127.0.0.1:5930 · só organiza registros do usuário",
           font=fonte(14), fill=(205, 184, 148))
    return img


def main():
    assets = os.path.join(ROOT, "assets")
    os.makedirs(assets, exist_ok=True)
    cena(1.0).save(os.path.join(assets, "print.png"))
    quadros = []
    for i in range(16):
        t = i / 15
        extra = 0 if t < 0.45 else (100 if t < 0.62 else 200)
        quadros.append(cena(t, lance_extra=extra, vendido=t > 0.9))
    quadros[0].save(os.path.join(assets, "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=180, loop=0)
    print("assets/print.png e assets/demo.gif gerados")


if __name__ == "__main__":
    main()
