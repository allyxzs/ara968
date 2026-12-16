#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) com PIL a partir da
saída REAL de `./bin/ara968 demo`. Cena: carta náutica de pergaminho com
boias amarelas, correntes e rosa dos ventos; diário de bordo ao lado.
Simulação rotulada, como no resto do agente."""
import math
import re
import subprocess
import sys
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parent.parent
L, A = 820, 460
FD = "/usr/share/fonts/truetype/dejavu/"
SERIF_B = lambda t: ImageFont.truetype(FD + "DejaVuSerif-Bold.ttf", t)  # noqa: E731
SERIF_I = lambda t: ImageFont.truetype(FD + "DejaVuSerif.ttf", t)  # noqa: E731
MONO = lambda t: ImageFont.truetype(FD + "DejaVuSansMono.ttf", t)  # noqa: E731


def ler_demo():
    saida = subprocess.run([str(RAIZ / "bin" / "ara968"), "demo"],
                           capture_output=True, text=True, check=True, cwd=RAIZ).stdout
    dados = {}
    for chave in ("temp_media_c", "anomalia_media_c", "ph_medio", "corrente_media_ms"):
        m = re.search(rf"^{chave}: (-?[\d.]+)", saida, re.M)
        if not m:
            sys.exit(f"demo inesperada: sem {chave}")
        dados[chave] = float(m.group(1))
    boias = re.findall(r"^  (\S+(?: \(fictício\))?)\s+(-?[\d.]+)\s+(-?[\d.]+)\s+"
                       r"([\d.]+)±", saida, re.M)
    if not boias:
        sys.exit("demo inesperada: sem boias")
    dados["boias"] = [(n, float(lat), float(lon), float(t)) for n, lat, lon, t in boias]
    return dados


def cena(d, frac=1.0):
    img = Image.new("RGB", (L, A), (201, 181, 134))
    dr = ImageDraw.Draw(img, "RGBA")
    dr.text((30, 16), "ARA 968 · Oceanos Inteligentes", font=SERIF_B(26), fill=(67, 48, 31))
    dr.text((30, 50), "carta náutica com boias amarelas — simulação rotulada",
            font=SERIF_I(14), fill=(107, 90, 62))
    # pergaminho da carta
    dr.rounded_rectangle([28, 84, 556, 432], 6, fill=(233, 223, 196),
                         outline=(138, 107, 66), width=3)
    dr.polygon([(28, 84), (120, 150), (98, 280), (150, 432), (28, 432)],
               fill=(216, 198, 156), outline=(169, 143, 95))
    dr.text((36, 392), "terra", font=SERIF_I(13), fill=(138, 107, 66))
    dr.text((36, 410), "firme (fictícia)", font=SERIF_I(11), fill=(138, 107, 66))
    dr.text((36, 428), "", font=SERIF_I(12), fill=(138, 107, 66))
    px = lambda lon: 28 + (lon + 56) / 38 * 528  # noqa: E731
    py = lambda lat: 84 + (6 - lat) / 42 * 348  # noqa: E731
    for lon in range(-50, -19, 10):
        for y in range(92, 428, 14):
            dr.line([px(lon), y, px(lon), y + 7], fill=(185, 196, 168), width=1)
    for lat in range(-30, 1, 10):
        for x in range(36, 550, 14):
            dr.line([x, py(lat), x + 7, py(lat)], fill=(185, 196, 168), width=1)
    # rosa dos ventos
    cx, cy = 492, 140
    for k in range(8):
        ang = k * math.pi / 4
        raio = 38 if k % 2 == 0 else 22
        dr.line([cx, cy, cx + raio * math.sin(ang), cy - raio * math.cos(ang)],
                fill=(138, 107, 66), width=2)
    dr.text((cx, cy - 58), "N", font=SERIF_B(16), fill=(67, 48, 31), anchor="ma")
    dr.ellipse([cx - 5, cy - 5, cx + 5, cy + 5], fill=(179, 84, 46))
    # boias surgindo com frac + correntes
    visiveis = max(1, int(len(d["boias"]) * frac))
    for i, (nome, lat, lon, temp) in enumerate(d["boias"][:visiveis]):
        x, y = px(lon), py(lat)
        ang = math.radians(40 + i * 47)
        comp = 34
        x2, y2 = x + comp * math.sin(ang), y - comp * math.cos(ang)
        dr.line([x, y, x2, y2], fill=(44, 95, 124), width=3)
        dr.ellipse([x2 - 4, y2 - 4, x2 + 4, y2 + 4], fill=(44, 95, 124))
        dr.polygon([(x, y - 16), (x - 11, y + 9), (x + 11, y + 9)],
                   fill=(232, 182, 76), outline=(138, 107, 66))
        dr.rectangle([x - 9, y + 9, x + 9, y + 15], fill=(179, 84, 46))
        dr.text((max(x, 92), y + 19), f"{nome.split(' ')[0]} {temp:.1f}°C",
                font=MONO(11), fill=(67, 48, 31), anchor="ma")
    # diário de bordo
    dr.rounded_rectangle([580, 84, 792, 432], 4, fill=(253, 248, 234),
                         outline=(201, 181, 134))
    dr.rectangle([580, 84, 592, 432], fill=(138, 107, 66))
    dr.text((606, 100), "DIÁRIO DE BORDO", font=SERIF_B(16), fill=(67, 48, 31))
    linhas = [(f"{d['temp_media_c']:.1f} °C", "temperatura média"),
              (f"{d['anomalia_media_c']:+.2f} °C", "anomalia média"),
              (f"{d['ph_medio']:.2f}", "pH médio"),
              (f"{d['corrente_media_ms']:.2f} m/s", "corrente média"),
              (f"{len(d['boias'])} boias", "fictícias, rotuladas")]
    for i, (valor, rotulo) in enumerate(linhas):
        y = 142 + i * 56
        dr.text((606, y), valor, font=SERIF_B(19), fill=(44, 95, 124))
        dr.text((606, y + 26), rotulo, font=SERIF_I(12), fill=(107, 90, 62))
    return img


def main():
    d = ler_demo()
    cena(d).save(RAIZ / "assets" / "print.png")
    quadros = [cena(d, frac=(i + 1) / 12) for i in range(12)]
    quadros += [cena(d)] * 4
    quadros[0].save(RAIZ / "assets" / "demo.gif", save_all=True,
                    append_images=quadros[1:], duration=140, loop=0)
    print("assets/print.png e assets/demo.gif gerados (820x460)")


if __name__ == "__main__":
    main()
