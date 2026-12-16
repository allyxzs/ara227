"""Gera print.png e demo.gif do ARA 227 com PIL (preto alto contraste + amarelo)."""
import os
from PIL import Image, ImageDraw, ImageFont
RAIZ = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
def fonte(t):
    for p in ("/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf",
              "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"):
        if os.path.exists(p): return ImageFont.truetype(p, t)
    return ImageFont.load_default()
def cena(larg, alt, passo=0):
    img = Image.new("RGB", (larg, alt), (0, 0, 0)); d = ImageDraw.Draw(img)
    d.rounded_rectangle([36, 28, 340, 66], 19, outline=(250, 204, 21), width=3)
    d.text((54, 38), "ARA 227 · 127.0.0.1:2270", font=fonte(17), fill=(250, 204, 21))
    d.text((36, 86), "Acessibilidade na Comunicação", font=fonte(40), fill=(250, 204, 21))
    d.text((38, 142), "Legendas, descrição e linguagem simples", font=fonte(23), fill=(255, 255, 255))
    itens = [("✓ Linguagem simples", (74, 222, 128)), ("! Frases curtas", (250, 204, 21)),
             ("✗ Links descritivos", (248, 113, 113)), ("✗ Descrição de imagens", (248, 113, 113)),
             ("! Legendas do vídeo", (250, 204, 21)), ("✗ Contraste de cores", (248, 113, 113)),
             ("✓ Hierarquia de títulos", (74, 222, 128))]
    y = 206
    for i, (texto, cor) in enumerate(itens):
        fundo = (38, 38, 38) if i == passo % len(itens) else (23, 23, 23)
        d.rounded_rectangle([36, y, larg * 3 // 5, y + 52], 14, fill=fundo,
                            outline=(250, 204, 21) if i == passo % len(itens) else None, width=2)
        d.text((56, y + 13), texto, font=fonte(21), fill=cor)
        y += 64
    x0 = larg * 3 // 5 + 24
    d.rounded_rectangle([x0, 206, larg - 36, alt - 40], 20, outline=(250, 204, 21), width=3, fill=(10, 10, 10))
    d.text((x0 + 24, 230), "Legibilidade", font=fonte(22), fill=(255, 255, 255))
    d.text((x0 + 24, 268), "78.7", font=fonte(76), fill=(250, 204, 21))
    d.rounded_rectangle([x0 + 24, 372, larg - 60, 402], 15, outline=(250, 204, 21), width=3)
    d.rounded_rectangle([x0 + 24, 372, x0 + 24 + (larg - 60 - x0 - 24) * 79 // 100, 402], 15, fill=(250, 204, 21))
    d.text((x0 + 24, 430), "muito fácil (fundamental)", font=fonte(20), fill=(255, 255, 255))
    d.text((x0 + 24, 486), "Score 55/100", font=fonte(28), fill=(250, 204, 21))
    return img
os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
cena(1200, 750).save(os.path.join(RAIZ, "assets", "print.png"))
quadros = [cena(880, 560, passo=i) for i in range(12)]
quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                append_images=quadros[1:], duration=420, loop=0)
print("assets gerados")
