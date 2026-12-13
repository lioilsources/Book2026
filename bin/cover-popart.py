#!/usr/bin/env python3
"""Pop-art 2x2 cover from a portrait run: four random portraits, each posterized
into its own four-tone palette, on a black 170x240 mm page with 3 mm bleed.

usage: bin/cover-popart.py <run_dir> <seed> <out.jpg> [--models a,b,...]

The seed picks portraits and palettes, so one seed = one unique, reproducible cover
(e.g. the buyer's order number). Inputs (faces) stay outside git.
"""
import argparse
import os
import random

from PIL import Image, ImageDraw, ImageFilter, ImageFont, ImageOps

DPI = 300
MM = DPI / 25.4
BLEED = 3
W, H = round((170 + 2 * BLEED) * MM), round((240 + 2 * BLEED) * MM)
FONT = "/System/Library/Fonts/Supplemental/Impact.ttf"
REALISTIC = "cyberrealistic-xl,juggernaut-xl,juggernaut-xl-lightning,realvis-xl,sdxl-base"

# Each palette: shadow-mid, mid, highlight, background. Darkest tone is always black.
PALETTES = [
    ("#ff2a6d", "#ffb000", "#fff3b0", "#ff2a6d"),
    ("#8a2be2", "#ffd400", "#fff8d0", "#00e5e5"),
    ("#00c853", "#ff3df2", "#ffffff", "#39ff14"),
    ("#ff6d00", "#00b0ff", "#fff59d", "#ff6d00"),
    ("#d50000", "#00e676", "#f4ff81", "#2962ff"),
    ("#6200ea", "#ff9100", "#ffe0b2", "#ff1744"),
    ("#00bfa5", "#ff4081", "#fce4ec", "#ffea00"),
    ("#304ffe", "#76ff03", "#ffffff", "#ff3d00"),
    ("#c51162", "#18ffff", "#e0f7fa", "#aeea00"),
    ("#ff1744", "#2979ff", "#ffff8d", "#ffc400"),
]


def hex2rgb(h):
    return tuple(int(h[i:i + 2], 16) for i in (1, 3, 5))


def popart(img, pal, w, h):
    g = ImageOps.grayscale(ImageOps.fit(img.convert("RGB"), (w, h), Image.LANCZOS))
    g = ImageOps.autocontrast(g, cutoff=2).filter(ImageFilter.MedianFilter(5))
    cols = [(0, 0, 0)] + [hex2rgb(c) for c in pal[:3]]
    cuts = [70, 125, 185]
    tone = [cols[sum(v >= c for c in cuts)] for v in range(256)]
    out = Image.merge("RGB", [g.point([t[ch] for t in tone]) for ch in range(3)])
    # Background colour: flood the brightest flat area from the corners.
    bg = hex2rgb(pal[3])
    for xy in ((0, 0), (w - 1, 0)):
        if out.getpixel(xy) == cols[3]:
            ImageDraw.floodfill(out, xy, bg, thresh=0)
    return out


def fit_text(draw, text, max_w, size):
    while size > 10:
        f = ImageFont.truetype(FONT, size)
        if draw.textlength(text, font=f) <= max_w:
            return f
        size -= 4
    return ImageFont.truetype(FONT, size)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("run")
    ap.add_argument("seed", type=int)
    ap.add_argument("out")
    ap.add_argument("--models", default=REALISTIC)
    ap.add_argument("--title", default="ROK OHNIVÉHO KONĚ")
    ap.add_argument("--subtitle", default="NEKONEČNÝ VIBE")
    a = ap.parse_args()

    models = a.models.split(",")
    imgdir = os.path.join(a.run, "img")
    pool = sorted(f for f in os.listdir(imgdir)
                  if f.endswith(".png") and f.split("__")[1] in models)
    rnd = random.Random(a.seed)
    picks = rnd.sample(pool, 4)
    pals = rnd.sample(PALETTES, 4)

    page = Image.new("RGB", (W, H), "black")
    d = ImageDraw.Draw(page)
    m = round((BLEED + 12) * MM)          # outer margin inside trim
    gap = round(4 * MM)
    top = round((BLEED + 30) * MM)        # title band
    bottom = round((BLEED + 22) * MM)     # subtitle band
    cw = (W - 2 * m - gap) // 2
    ch = (H - top - bottom - gap) // 2
    for i, (f, pal) in enumerate(zip(picks, pals)):
        x = m + (i % 2) * (cw + gap)
        y = top + (i // 2) * (ch + gap)
        page.paste(popart(Image.open(os.path.join(imgdir, f)), pal, cw, ch), (x, y))

    ft = fit_text(d, a.title, W - 2 * m, round(22 * MM))
    d.text((W / 2, top / 2 + BLEED * MM / 2), a.title, font=ft, fill="white", anchor="mm")
    fs = ImageFont.truetype(FONT, round(9 * MM))
    d.text((W / 2, H - bottom / 2 - BLEED * MM / 2), a.subtitle, font=fs, fill="white", anchor="mm")
    page.save(a.out, quality=92, dpi=(DPI, DPI))
    print(a.out, *(p.split("__")[1] + ":" + p.split("__")[-1][:-4] for p in picks))


if __name__ == "__main__":
    main()
