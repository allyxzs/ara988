#!/usr/bin/env python3
"""Print e GIF da escavação em grade do ARA 988 (PIL, offline)."""
import os, random
from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(__file__), "..")
ASSETS = os.path.join(RAIZ, "assets")
os.makedirs(ASSETS, exist_ok=True)

def fonte(tam, negrito=False):
    for nome in ["DejaVuSerif-Bold.ttf" if negrito else "DejaVuSerif.ttf",
                 "DejaVuSans-Bold.ttf" if negrito else "DejaVuSans.ttf"]:
        try:
            return ImageFont.truetype("/usr/share/fonts/truetype/dejavu/" + nome, tam)
        except OSError:
            pass
    return ImageFont.load_default()

# (x, y, tipo, cor) dos fragmentos da demo
FRAGS = [(1,0,"vidro",(95,138,122)),(3,1,"cerâmica",(181,101,69)),(6,0,"metal",(93,110,122)),
         (3,2,"cerâmica",(181,101,69)),(4,2,"osso",(232,220,192)),(4,3,"cerâmica",(181,101,69)),
         (2,3,"pedra",(125,116,102)),(5,3,"osso",(232,220,192)),(2,4,"pedra",(125,116,102)),
         (3,4,"carvão",(51,48,44)),(6,5,"osso",(232,220,192)),(5,4,"cerâmica",(181,101,69))]

def cena(revelados):
    rng = random.Random(988)
    img = Image.new("RGB", (960, 620), (200, 171, 118))
    d = ImageDraw.Draw(img)
    d.rectangle([40, 30, 920, 585], fill=(168, 127, 78), outline=(110, 79, 42), width=6)
    d.text((480, 66), "ARQUEOLOGIA DIGITAL", font=fonte(32, True), fill=(255, 243, 214), anchor="mm")
    d.text((480, 96), "ARA 988 · sítio fictício · simulação rotulada", font=fonte(17), fill=(255, 243, 214), anchor="mm")
    gx, gy, cel = 110, 116, 70
    for y in range(6):
        for x in range(8):
            tom = rng.randint(-14, 14)
            base = (190 + tom, 152 + tom, 102 + tom)
            d.rectangle([gx + x*cel, gy + y*cel, gx + (x+1)*cel - 3, gy + (y+1)*cel - 3],
                        fill=base, outline=(255, 243, 214), width=2)
            for _ in range(14):  # grãos de terra
                px, py = gx + x*cel + rng.randint(4, cel-8), gy + y*cel + rng.randint(4, cel-8)
                d.ellipse([px, py, px+3, py+3], fill=(150, 115, 72))
    for i, (x, y, tipo, cor) in enumerate(FRAGS[:revelados]):
        cx, cy = gx + x*cel + cel//2, gy + y*cel + cel//2
        d.polygon([(cx-20, cy+12), (cx-6, cy-16), (cx+16, cy-10), (cx+20, cy+14)],
                  fill=cor, outline=(58, 44, 28), width=2)
        d.ellipse([cx-13, cy-34, cx+13, cy-8], fill=(255, 248, 231), outline=(58, 44, 28), width=2)
        d.text((cx, cy-21), str(i+1), font=fonte(15, True), fill=(58, 44, 28), anchor="mm")
    # pincel varrendo
    bx = 862
    d.line([bx, gy-6, bx+44, gy-52], fill=(110, 79, 42), width=9)
    d.polygon([(bx-10, gy+8), (bx+12, gy+8), (bx, gy-12)], fill=(240, 225, 190))
    d.text((480, 560), "fragmentos numerados revelados pelo pincel — célula vazia é hipótese",
           font=fonte(16), fill=(58, 44, 28), anchor="mm")
    return img

cena(12).save(os.path.join(ASSETS, "print.png"))
quadros = [cena(i) for i in range(0, 13)]
quadros[0].save(os.path.join(ASSETS, "demo.gif"), save_all=True,
                append_images=quadros[1:], duration=220, loop=0)
print("assets: print.png e demo.gif escritos")
