#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) desenhando o palco
de stand-up do ARA 824 com os valores reais da demo (lidos da saída do
binário): parede de tijolos, foco de luz, banquinho, microfone, o meme
de impacto e a nota da piada. No GIF o foco balança, o medidor de
risos sobe e a punchline aparece no tempo certo."""
import math
import os
import pathlib
import re
import subprocess

from PIL import Image, ImageDraw, ImageFont

RAIZ = pathlib.Path(__file__).resolve().parent.parent
W, H = 820, 460

TIJOLO = (110, 52, 35)
TIJOLO_CLARO = (125, 61, 40)
ARGAMASSA = (61, 29, 22)
CREME = (247, 234, 210)
AMBAR = (255, 179, 71)
LUZ = (255, 233, 184)
MADEIRA = (42, 26, 16)
PRETO = (20, 16, 12)


def fonte(tamanho, negrito=False, impacto=False):
    if impacto:
        candidatos = ["/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf"]
    else:
        nome = "DejaVuSerif-Bold.ttf" if negrito else "DejaVuSerif.ttf"
        candidatos = [f"/usr/share/fonts/truetype/dejavu/{nome}"]
    for c in candidatos:
        if pathlib.Path(c).exists():
            return ImageFont.truetype(c, tamanho)
    return ImageFont.load_default()


def valores_demo():
    env = dict(os.environ)
    saida = subprocess.run(
        [str(RAIZ / "bin" / "ara824"), "demo"],
        capture_output=True, text=True, check=True, env=env,
    ).stdout
    topo = re.search(r'topo: ".+?" → corpo (\d+), \d+ linha\(s\): (.+)', saida)
    base = re.search(r'base: ".+?" → corpo (\d+), \d+ linha\(s\): (.+)', saida)
    nota = re.search(r"nota (\d+)/100 — (.+)", saida)
    tempo = re.search(r"entrega estimada em ([\d,]+) s", saida)
    palavras = re.search(r"(\d+) palavras em (\d+) frases", saida)
    estrutura = re.search(r"Estrutura da semente 824: (.+)", saida)
    return {
        "topo_linhas": topo.group(2).split(" / "),
        "base_linhas": base.group(2).split(" / "),
        "nota": int(nota.group(1)), "veredito": nota.group(2),
        "tempo": tempo.group(1), "palavras": palavras.group(1),
        "estrutura": estrutura.group(1),
    }


V = valores_demo()


def texto_impacto(d, x, y, texto, tamanho):
    f = fonte(tamanho, impacto=True)
    d.text((x, y), texto, font=f, fill=(255, 255, 255), anchor="mm",
           stroke_width=max(3, tamanho // 9), stroke_fill=(0, 0, 0))


def desenhar(quadro=0, total_quadros=12):
    img = Image.new("RGB", (W, H), ARGAMASSA)
    d = ImageDraw.Draw(img, "RGBA")
    # Parede de tijolos.
    for linha in range(14):
        y = linha * 34
        desloc = -45 if linha % 2 else 0
        for x in range(desloc, W, 90):
            cor = TIJOLO_CLARO if (linha + x // 90) % 3 == 0 else TIJOLO
            d.rounded_rectangle([x + 3, y + 3, x + 87, y + 31], 3, fill=cor)
    # Cone de luz balançando.
    balanco = 46 * math.sin(quadro / total_quadros * 2 * math.pi)
    centro_chao = 410 + balanco
    d.polygon([(410, -10), (centro_chao - 210, 392), (centro_chao + 210, 392)],
              fill=LUZ + (52,))
    d.ellipse([centro_chao - 200, 374, centro_chao + 200, 410], fill=LUZ + (66,))
    # Letreiro.
    d.rounded_rectangle([196, 18, 624, 74], 10, fill=(20, 10, 8, 205), outline=AMBAR, width=3)
    d.text((410, 47), "ARA 824 · HUMOR & MEMES", font=fonte(25, True),
           fill=AMBAR, anchor="mm")
    # Meme de impacto da demo, um de cada lado do palco.
    y = 116
    for linha in V["topo_linhas"]:
        texto_impacto(d, 196, y, linha, 30)
        y += 38
    d.text((196, y + 6), "— o meme da demo —", font=fonte(14), fill=CREME, anchor="mm")
    # Nota da piada à direita, como placar de aplausos.
    cx, cy = 648, 150
    d.ellipse([cx - 52, cy - 52, cx + 52, cy + 52], fill=(24, 12, 10, 220),
              outline=AMBAR, width=4)
    d.text((cx, cy - 12), str(V["nota"]), font=fonte(42, True), fill=AMBAR, anchor="mm")
    d.text((cx, cy + 24), "/ 100", font=fonte(15), fill=CREME, anchor="mm")
    d.text((cx, cy + 74), V["veredito"], font=fonte(15, True), fill=CREME, anchor="mm")
    d.text((cx, cy + 96), f"{V['palavras']} palavras · {V['tempo']} s",
           font=fonte(14), fill=(232, 201, 160), anchor="mm")
    # Banquinho.
    bx = 316
    d.rounded_rectangle([bx - 58, 306, bx + 58, 322], 6, fill=MADEIRA)
    d.line([bx - 44, 322, bx - 56, 392], fill=MADEIRA, width=9)
    d.line([bx + 44, 322, bx + 56, 392], fill=MADEIRA, width=9)
    d.line([bx, 322, bx, 392], fill=MADEIRA, width=9)
    # Microfone no pedestal.
    mx = 500
    d.line([mx + 26, 392, mx, 236], fill=PRETO, width=8)
    d.ellipse([mx - 30, 196, mx + 30, 256], fill=(36, 27, 51), outline=(141, 124, 179), width=4)
    for dy in (-14, 0, 14):
        d.arc([mx - 24, 202 + dy, mx + 24, 250 + dy], 15, 165, fill=(141, 124, 179), width=2)
    d.rounded_rectangle([mx - 8, 388, mx + 62, 398], 4, fill=PRETO)
    # Ondas de riso saindo do microfone conforme o quadro.
    for i in range(3):
        raio = 44 + ((quadro * 9 + i * 26) % 78)
        alfa = max(0, 190 - raio * 2)
        d.arc([mx - raio, 226 - raio, mx + raio, 226 + raio], -55, 35,
              fill=AMBAR + (alfa,), width=3)
    d.text((mx + 92, 196), "ha!", font=fonte(24, True), fill=AMBAR, anchor="mm")
    # Punchline na base, surgindo nos quadros finais.
    if quadro >= 5 or total_quadros == 1:
        y = 400
        for linha in V["base_linhas"]:
            texto_impacto(d, 410, y, linha, 25)
            y += 31
    else:
        d.text((410, 428), "…pausa…", font=fonte(19), fill=CREME, anchor="mm")
    # Medidor de risos.
    progresso = min(1.0, quadro / 8) if total_quadros > 1 else 1.0
    d.rounded_rectangle([28, 420, 238, 440], 9, fill=(24, 12, 10, 220), outline=AMBAR, width=2)
    if progresso > 0:
        d.rounded_rectangle([31, 423, 31 + 204 * progresso, 437], 7, fill=AMBAR)
    d.text((133, 406), "medidor de risos", font=fonte(13), fill=CREME, anchor="mm")
    d.text((700, 428), f"estrutura: {V['estrutura']}", font=fonte(13),
           fill=(232, 201, 160), anchor="mm")
    return img


def main():
    assets = RAIZ / "assets"
    assets.mkdir(exist_ok=True)
    desenhar(quadro=9).save(assets / "print.png")
    quadros = [desenhar(quadro=i) for i in range(12)]
    quadros[0].save(
        assets / "demo.gif", save_all=True, append_images=quadros[1:],
        duration=170, loop=0,
    )
    print(f"print.png e demo.gif (820x460, 12 quadros) gerados; "
          f"nota {V['nota']}/100 ({V['veredito']}), {V['palavras']} palavras, "
          f"{V['tempo']} s, estrutura {V['estrutura']}")


if __name__ == "__main__":
    main()
