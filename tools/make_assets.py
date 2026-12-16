#!/usr/bin/env python3
"""Gera logo.svg, print.png e demo.gif do ARA 184 (PIL, offline).

O print imita a UI real: painel de instrumentos escuro premium,
acento vermelho neon, medidores grandes e cartões de vidro.
"""
import math
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ASSETS = os.path.join(RAIZ, "assets")
FONTE = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf"
FONTE_R = "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"

FUNDO = (7, 8, 12)
CARTAO = (22, 25, 34)
BORDA = (52, 58, 72)
TEXTO = (245, 246, 248)
MUTED = (154, 163, 178)
VERMELHO = (255, 45, 63)
AMBAR = (255, 176, 46)
VERDE = (55, 224, 139)


def fonte(tam, negrito=True):
    return ImageFont.truetype(FONTE if negrito else FONTE_R, tam)


def fundo_gradiente(w, h):
    img = Image.new("RGB", (w, h), FUNDO)
    d = ImageDraw.Draw(img, "RGBA")
    for i in range(60):
        r = 520 - i * 8
        d.ellipse([w - 260 - r, -320 - r, w - 260 + r, -320 + r],
                  fill=(255, 45, 63, 3))
    return img


def medidor(d, cx, cy, r, pct, cor):
    d.arc([cx - r, cy - r, cx + r, cy + r], 180, 360, fill=(27, 31, 41), width=26)
    fim = 180 + 180 * min(pct, 100) / 100
    d.arc([cx - r, cy - r, cx + r, cy + r], 180, fim, fill=cor, width=26)
    ang = math.radians(180 - 180 * min(pct, 100) / 100)
    d.line([cx, cy, cx + (r - 34) * math.cos(ang), cy - (r - 34) * math.sin(ang)],
           fill=TEXTO, width=7)
    d.ellipse([cx - 13, cy - 13, cx + 13, cy + 13], fill=TEXTO)


def cartao(d, caixa):
    d.rounded_rectangle(caixa, 26, fill=CARTAO, outline=BORDA, width=2)


def desenhar_painel(saude):
    w, h = 1280, 800
    img = fundo_gradiente(w, h)
    d = ImageDraw.Draw(img, "RGBA")
    d.rounded_rectangle([48, 40, 124, 116], 20, fill=VERMELHO)
    d.text((86, 78), "184", font=fonte(30), fill=(255, 255, 255), anchor="mm")
    d.text((146, 52), "Carro sem Mistério", font=fonte(42), fill=TEXTO)
    d.text((148, 104), "Manutenção básica e sinais de alerta · painel local",
           font=fonte(20, False), fill=MUTED)
    for i, rotulo in enumerate(["Painel", "Manutenção", "Sinais de alerta", "Analisar meu carro"]):
        x = 48 + i * 250
        ativo = i == 0
        d.rounded_rectangle([x, 150, x + 228, 202], 26,
                            fill=VERMELHO if ativo else CARTAO, outline=BORDA, width=2)
        d.text((x + 114, 176), rotulo, font=fonte(20), fill=TEXTO, anchor="mm")
    # cartão saúde com medidor-herói
    cartao(d, [48, 232, 500, 560])
    d.text((80, 262), "SAÚDE DO CARRO", font=fonte(19), fill=MUTED)
    d.text((80, 292), f"{saude}", font=fonte(84), fill=TEXTO)
    d.text((80 + d.textlength(f"{saude}", font=fonte(84)) + 8, 338), "/100",
           font=fonte(28), fill=MUTED)
    cor = VERDE if saude >= 70 else AMBAR if saude >= 45 else VERMELHO
    medidor(d, 274, 520, 150, saude, cor)
    # cartão odômetro
    cartao(d, [528, 232, 880, 560])
    d.text((560, 262), "ODÔMETRO", font=fonte(19), fill=MUTED)
    d.text((560, 292), "68.450", font=fonte(76), fill=TEXTO)
    d.text((560, 392), "Hatch 1.0 2019 (fictício)", font=fonte(21, False), fill=MUTED)
    d.text((560, 432), "Próxima parada: Correia dentada", font=fonte(21, False), fill=AMBAR)
    d.text((560, 464), "já venceu há 8.450 km", font=fonte(21, False), fill=AMBAR)
    medidor(d, 704, 545, 92, 68, VERMELHO)
    # cartão custo
    cartao(d, [908, 232, 1232, 560])
    d.text((940, 262), "CUSTO DO URGENTE", font=fonte(19), fill=MUTED)
    d.text((940, 296), "R$ 1.720", font=fonte(62), fill=VERMELHO)
    d.text((940, 392), "1 vencido · 1 próximo", font=fonte(21, False), fill=MUTED)
    for i, (nome, pct, c) in enumerate([("Correia dentada", 100, VERMELHO),
                                        ("Óleo do motor", 97, AMBAR),
                                        ("Pastilhas de freio", 78, VERDE)]):
        y = 448 + i * 38
        d.text((940, y), nome, font=fonte(17, False), fill=TEXTO)
        d.rounded_rectangle([940, y + 22, 1200, y + 32], 5, fill=(27, 31, 41))
        d.rounded_rectangle([940, y + 22, 940 + int(260 * pct / 100), y + 32], 5, fill=c)
    # faixa de alerta
    cartao(d, [48, 588, 1232, 740])
    d.rounded_rectangle([48, 588, 60, 740], 6, fill=VERMELHO)
    d.text((88, 616), "PARE · Freios — pedal de freio macio", font=fonte(27), fill=VERMELHO)
    d.text((88, 662), "Não rode: pode ser ar ou vazamento no circuito hidráulico.",
           font=fonte(21, False), fill=(207, 214, 225))
    d.text((88, 696), "Reboque e oficina antes de qualquer trajeto.",
           font=fonte(21, False), fill=(207, 214, 225))
    return img


def main():
    os.makedirs(ASSETS, exist_ok=True)
    logo = """<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 128 128">
<rect width="128" height="128" rx="28" fill="#0b0d12"/>
<path d="M20 92 A48 48 0 0 1 108 92" fill="none" stroke="#1b1f29" stroke-width="13" stroke-linecap="round"/>
<path d="M20 92 A48 48 0 0 1 92 56" fill="none" stroke="#ff2d3f" stroke-width="13" stroke-linecap="round"/>
<line x1="64" y1="92" x2="88" y2="64" stroke="#f5f6f8" stroke-width="6" stroke-linecap="round"/>
<circle cx="64" cy="92" r="8" fill="#f5f6f8"/>
<text x="64" y="122" text-anchor="middle" font-family="sans-serif" font-size="17" font-weight="bold" fill="#f5f6f8">184</text>
</svg>
"""
    with open(os.path.join(ASSETS, "logo.svg"), "w", encoding="utf-8") as f:
        f.write(logo)
    desenhar_painel(48).save(os.path.join(ASSETS, "print.png"))
    quadros = [desenhar_painel(s).resize((854, 534)) for s in
               (8, 22, 36, 48, 48, 48, 60, 74, 88, 96, 96, 96)]
    quadros[0].save(os.path.join(ASSETS, "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=420, loop=0)
    print("assets gerados: logo.svg, print.png, demo.gif")


if __name__ == "__main__":
    main()
