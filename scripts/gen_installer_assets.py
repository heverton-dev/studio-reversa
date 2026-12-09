import math
import os
from pathlib import Path
from PIL import Image, ImageDraw, ImageFont

ROOT = Path(__file__).resolve().parent.parent
OUT = ROOT / "assets" / "installer"
WEB = ROOT / "web"
APP_VERSION = (ROOT / "VERSION").read_text(encoding="utf-8").strip() if (ROOT / "VERSION").exists() else "4.1.0"
SHORT_VER = ".".join(APP_VERSION.split(".")[:2])

BRAND = (11, 83, 76)       # #0B534C
BRAND_DARK = (7, 47, 43)   # #072F2B
SLATE_900 = (15, 23, 42)   # #0F172A
SLATE_600 = (71, 85, 105)  # #475569
CANVAS = (248, 249, 250)   # #F8F9FA
BORDER = (226, 232, 240)   # #E2E8F0
WHITE = (255, 255, 255)
MINT = (153, 246, 228)     # #99F6E4


def draw_squircle_mark(size: int, bg_rgba, fg_rgba) -> Image.Image:
    scale = 4
    s = size * scale
    img = Image.new("RGBA", (s, s), (0, 0, 0, 0))
    d = ImageDraw.Draw(img)

    pad = int(s * 0.04)
    rad = int(s * 0.28)
    d.rounded_rectangle([pad, pad, s - pad - 1, s - pad - 1], radius=rad, fill=bg_rgba)

    cx = s / 2.0
    cy = s / 2.0
    rx = s * 0.29
    ry = s * 0.165
    v_off = s * 0.27

    top = (cx, cy - v_off)
    tr = (cx + rx, cy - ry * 0.55)
    br = (cx + rx, cy + ry * 0.85)
    bot = (cx, cy + v_off)
    bl = (cx - rx, cy + ry * 0.85)
    tl = (cx - rx, cy - ry * 0.55)
    center = (cx, cy + s * 0.015)

    lw = max(2, int(round(s * 0.072)))
    pts = [top, tr, br, bot, bl, tl, top]
    for a, b in zip(pts, pts[1:]):
        d.line([a, b], fill=fg_rgba, width=lw)
    for p in (tl, tr, bot):
        d.line([center, p], fill=fg_rgba, width=lw)

    jr = lw / 2.0
    for p in (top, tr, br, bot, bl, tl, center):
        d.ellipse([p[0] - jr, p[1] - jr, p[0] + jr, p[1] + jr], fill=fg_rgba)

    return img.resize((size, size), Image.Resampling.LANCZOS)


def make_pwa_icons():
    WEB.mkdir(parents=True, exist_ok=True)
    for filename, px in (
        ("icon-192.png", 192),
        ("icon-512.png", 512),
        ("apple-touch-icon.png", 180),
    ):
        img = draw_squircle_mark(px, BRAND + (255,), WHITE + (255,))
        img.save(WEB / filename, format="PNG")


def make_ico():
    sizes = [256, 128, 64, 48, 32, 24, 16]
    base = draw_squircle_mark(256, BRAND + (255,), WHITE + (255,))
    base.save(OUT / "studio-reversa-256.png", format="PNG")
    base.save(
        OUT / "studio-reversa.ico",
        format="ICO",
        sizes=[(sz, sz) for sz in sizes],
    )


def load_font(px: int, bold: bool = False):
    cands = (
        ["C:/Windows/Fonts/segoeuib.ttf", "C:/Windows/Fonts/arialbd.ttf"]
        if bold
        else ["C:/Windows/Fonts/segoeui.ttf", "C:/Windows/Fonts/arial.ttf"]
    )
    for p in cands:
        if os.path.exists(p):
            return ImageFont.truetype(p, px)
    return ImageFont.load_default()


def make_banner():
    w, h = 493, 58
    img = Image.new("RGB", (w, h), CANVAS)
    d = ImageDraw.Draw(img)
    d.line([(0, h - 1), (w - 1, h - 1)], fill=BORDER, width=1)
    d.rectangle([w - 64, 0, w - 1, h - 2], fill=CANVAS)

    mark = draw_squircle_mark(40, BRAND + (255,), WHITE + (255,))
    img.paste(mark, (w - 50, (h - 40) // 2), mark)
    img.save(OUT / "banner.bmp", format="BMP")


def make_dialog():
    w, h = 493, 312
    img = Image.new("RGB", (w, h), WHITE)
    d = ImageDraw.Draw(img)

    panel_w = 164
    for y in range(h):
        t = y / float(h - 1)
        if t < 0.5:
            k = t * 2.0
            c = tuple(int(BRAND_DARK[i] + (BRAND[i] - BRAND_DARK[i]) * k) for i in range(3))
        else:
            k = (t - 0.5) * 2.0
            c = tuple(int(BRAND[i] + (SLATE_900[i] - BRAND[i]) * k) for i in range(3))
        d.line([(0, y), (panel_w - 1, y)], fill=c)

    d.line([(panel_w, 0), (panel_w, h - 1)], fill=BORDER, width=1)

    mark = draw_squircle_mark(64, WHITE + (255,), BRAND + (255,))
    img.paste(mark, (22, 26), mark)

    f_bold = load_font(17, bold=True)
    f_reg = load_font(12, bold=False)
    f_small = load_font(10, bold=False)

    d.text((22, 108), "Studio", fill=WHITE, font=f_bold)
    d.text((22, 129), "Reversa", fill=MINT, font=f_bold)
    d.line([(22, 158), (138, 158)], fill=(45, 130, 120), width=1)
    d.text((22, 170), "Spec Suite Engine", fill=MINT, font=f_small)
    d.text((22, 186), f"v{APP_VERSION} Desktop", fill=(203, 213, 225), font=f_reg)
    d.text((22, 272), "Licenca MIT", fill=(203, 213, 225), font=f_small)
    d.text((22, 286), "2026 Heverton E. Peres", fill=(148, 163, 184), font=f_small)

    img.save(OUT / "dialog.bmp", format="BMP")


def make_license_rtf():
    rtf = (
        r"{\rtf1\ansi\deff0"
        r"{\fonttbl{\f0 Segoe UI;}}"
        rf"\fs20\b Studio Reversa v{APP_VERSION} - Licenca MIT\b0\par\par"
        r"Copyright (c) 2026 Heverton Eduardo Peres\par\par"
        r"O uso, copia, modificacao e distribuicao deste software sao permitidos sob os termos da Licenca MIT, mantendo-se este aviso de direitos autorais e isencao de garantias nos arquivos distribuidos.\par\par"
        r"O software e fornecido no estado em que se encontra, sem garantias expressas ou implicitas de adequacao a qualquer finalidade especifica.\par"
        r"}"
    )
    (OUT / "license.rtf").write_text(rtf, encoding="ascii")


def main():
    OUT.mkdir(parents=True, exist_ok=True)
    make_ico()
    make_pwa_icons()
    make_banner()
    make_dialog()
    make_license_rtf()
    print("Assets gerados em:", OUT)


if __name__ == "__main__":
    main()
