#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif do ARA 132 (PIL, determinístico).

Print: dashboard índigo escuro, vidro, neon rosa, mapa radial da
fotossíntese como herói e formulário/esboço ao lado. GIF: os ramos
do mapa crescendo do centro para fora.
"""
import math
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ASSETS = os.path.join(RAIZ, "assets")
SANS = "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
SANS_B = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf"

FUNDO = (13, 6, 33)
ROSA = (236, 72, 153)
ROSA_CLARO = (244, 114, 182)
TEXTO = (245, 239, 255)
SUAVE = (183, 168, 232)
VIDRO = (27, 15, 61)
CORES = [(244, 114, 182), (236, 72, 153), (167, 139, 250)]

# (titulo, profundidade, pai) na ordem do layout radial da demo.
NOS = [
    ("Fotossíntese", 0, -1),
    ("Luz", 1, 0), ("Clorofila", 2, 1), ("Fase clara", 2, 1),
    ("Água", 1, 0), ("Raízes", 2, 4), ("Transpiração", 2, 4),
    ("CO₂", 1, 0), ("Estômatos", 2, 7), ("Ciclo de Calvin", 2, 7),
    ("Produtos", 1, 0), ("Glicose", 2, 10), ("Oxigênio", 2, 10),
]


def posicoes(cx, cy, passo):
    folhas = [i for i, n in enumerate(NOS) if n[1] == 2]
    angulos = {}
    for ordem, i in enumerate(folhas):
        angulos[i] = -math.pi / 2 + 2 * math.pi * (ordem + 0.5) / len(folhas)
    for i, (_, profundidade, _) in enumerate(NOS):
        if profundidade == 1:
            filhos = [j for j, n in enumerate(NOS) if n[2] == i]
            angulos[i] = sum(angulos[j] for j in filhos) / len(filhos)
    resultado = []
    for i, (_, profundidade, _) in enumerate(NOS):
        if profundidade == 0:
            resultado.append((cx, cy))
        else:
            r = passo * profundidade
            resultado.append((cx + r * math.cos(angulos[i]),
                              cy + r * math.sin(angulos[i])))
    return resultado


def fonte(tamanho, negrito=False):
    return ImageFont.truetype(SANS_B if negrito else SANS, tamanho)


def cartao(d, caixa):
    d.rounded_rectangle(caixa, radius=26, fill=VIDRO, outline=(74, 44, 120), width=2)


def pilula(d, x, y, texto, ativa=False):
    f = fonte(16, ativa)
    largura = int(d.textlength(texto, font=f)) + 36
    d.rounded_rectangle([x, y, x + largura, y + 40], radius=20,
                        fill=ROSA if ativa else VIDRO,
                        outline=None if ativa else (110, 66, 150), width=2)
    d.text((x + 18, y + 9), texto, font=f, fill=(255, 255, 255) if ativa else TEXTO)
    return x + largura + 12


def cena(fracao=1.0):
    img = Image.new("RGB", (1280, 800), FUNDO)
    d = ImageDraw.Draw(img)
    d.ellipse([-240, -320, 580, 250], fill=(38, 14, 66))
    d.text((48, 40), "ARA 132 · ", font=fonte(34, True), fill=TEXTO)
    d.text((48 + d.textlength("ARA 132 · ", font=fonte(34, True)), 40),
           "Mapas Mentais", font=fonte(34, True), fill=ROSA_CLARO)
    d.text((48, 88), "Organize ideias visualmente para estudar e planejar.",
           font=fonte(18), fill=SUAVE)
    x = 880
    for texto, ativa in [("mapa radial", True), ("esboço", False), ("métricas", False)]:
        x = pilula(d, x, 42, texto, ativa)
    cartao(d, [48, 150, 800, 700])
    cx, cy = 424, 425
    pts = posicoes(cx, cy, 118)
    visiveis = max(1, int(len(NOS) * fracao))
    for i, (titulo, profundidade, pai) in enumerate(NOS[:visiveis]):
        if pai >= 0:
            d.line([*pts[pai], *pts[i]], fill=CORES[profundidade], width=4)
    for i, (titulo, profundidade, pai) in enumerate(NOS[:visiveis]):
        raio = 46 if profundidade == 0 else (36 if profundidade == 1 else 25)
        px, py = pts[i]
        d.ellipse([px - raio, py - raio, px + raio, py + raio],
                  fill=VIDRO, outline=CORES[profundidade], width=4)
        d.text((px, py + raio + 16), titulo, font=fonte(15), fill=TEXTO, anchor="mm")
    for i, (valor, rotulo) in enumerate([("13", "nós"), ("2", "profundidade"),
                                          ("8", "folhas"), ("4", "ramos")]):
        nx = 84 + i * 180
        d.text((nx, 612), valor, font=fonte(40, True), fill=ROSA_CLARO)
        d.text((nx, 660), rotulo.upper(), font=fonte(12), fill=SUAVE)
    cartao(d, [832, 150, 1232, 430])
    d.text((868, 182), "Adicionar ramo", font=fonte(20, True), fill=TEXTO)
    d.text((868, 228), "PENDURAR EM", font=fonte(12), fill=SUAVE)
    d.rounded_rectangle([868, 252, 1196, 300], radius=12, fill=(20, 10, 46),
                        outline=(110, 66, 150), width=2)
    d.text((884, 264), "ramo · Luz", font=fonte(16), fill=TEXTO)
    d.text((868, 322), "NOVO RAMO", font=fonte(12), fill=SUAVE)
    d.rounded_rectangle([868, 346, 1196, 394], radius=12, fill=(20, 10, 46),
                        outline=(110, 66, 150), width=2)
    d.text((884, 358), "Cloroplasto", font=fonte(16), fill=SUAVE)
    cartao(d, [832, 456, 1232, 700])
    d.text((868, 488), "Esboço em Markdown", font=fonte(20, True), fill=TEXTO)
    linhas = ["- Fotossíntese", "  - Luz", "    - Clorofila", "    - Fase clara",
              "  - Água", "    - Raízes", "  - CO₂", "  - Produtos"]
    for i, linha in enumerate(linhas):
        d.text((868, 532 + i * 20), linha, font=fonte(15), fill=TEXTO)
    return img


def main():
    os.makedirs(ASSETS, exist_ok=True)
    cena().save(os.path.join(ASSETS, "print.png"))
    quadros = [cena((i + 1) / 20).resize((640, 400)) for i in range(20)]
    quadros[0].save(os.path.join(ASSETS, "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=120, loop=0)
    print("assets gerados: print.png, demo.gif")


if __name__ == "__main__":
    main()
