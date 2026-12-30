"""Generate the R0 seal-style app icon (build/appicon.png, 1024x1024).

Optional developer utility; Pillow is only needed to regenerate the icon.
Run from apps/desktop:  python build/appicon-source.py
Then let `wails3 task common:generate:icons` (or `wails3 generate icons`)
derive icon.ico / icons.icns / Linux PNGs from build/appicon.png.
"""

from __future__ import annotations

import math
import os

from PIL import Image, ImageDraw, ImageFont

SIZE = 1024
BASE = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
OUT = os.path.join(BASE, "build", "appicon.png")


def vertical_gradient(size: int, top: tuple[int, int, int], bottom: tuple[int, int, int]) -> Image.Image:
    image = Image.new("RGBA", (size, size))
    pixels = image.load()
    for y in range(size):
        t = y / (size - 1)
        color = tuple(round(top[i] + (bottom[i] - top[i]) * t) for i in range(3)) + (255,)
        for x in range(size):
            pixels[x, y] = color
    return image


def rounded_mask(size: int, box: tuple[int, int, int, int], radius: int) -> Image.Image:
    mask = Image.new("L", (size, size), 0)
    ImageDraw.Draw(mask).rounded_rectangle(box, radius=radius, fill=255)
    return mask


def main() -> None:
    canvas = Image.new("RGBA", (SIZE, SIZE), (0, 0, 0, 0))

    # Ink-blue rounded tile.
    tile = vertical_gradient(SIZE, (34, 53, 72), (15, 26, 38))
    canvas.paste(tile, (0, 0), rounded_mask(SIZE, (36, 36, 988, 988), 214))

    draw = ImageDraw.Draw(canvas, "RGBA")

    # Soft top-left highlight and inner rim.
    draw.rounded_rectangle((36, 36, 988, 988), radius=214, outline=(236, 219, 189, 46), width=5)
    draw.rounded_rectangle((58, 58, 966, 966), radius=196, outline=(236, 219, 189, 22), width=3)

    # Celestial orbit behind the seal: dashed outer ring + fine inner ring.
    center = SIZE // 2
    for i in range(48):
        start = i * 7.5 + 1.2
        draw.arc(
            (center - 404, center - 404, center + 404, center + 404),
            start=start,
            end=start + 3.6,
            fill=(233, 214, 180, 58),
            width=5,
        )
    draw.ellipse((center - 352, center - 352, center + 352, center + 352), outline=(233, 214, 180, 26), width=3)

    # Small accent stars on the orbit.
    for angle, radius, color in ((270, 6, (214, 105, 79, 255)), (18, 5, (126, 170, 154, 230)), (140, 4, (222, 186, 126, 220))):
        rad = math.radians(angle)
        cx = center + 404 * math.cos(rad)
        cy = center + 404 * math.sin(rad)
        draw.ellipse((cx - radius, cy - radius, cx + radius, cy + radius), fill=color)

    # Cinnabar seal face.
    seal_box = (272, 272, 752, 752)
    seal = vertical_gradient(SIZE, (198, 79, 58), (150, 46, 31))
    canvas.paste(seal, (0, 0), rounded_mask(SIZE, seal_box, 104))
    draw = ImageDraw.Draw(canvas, "RGBA")
    draw.rounded_rectangle(seal_box, radius=104, outline=(255, 236, 213, 120), width=7)
    draw.rounded_rectangle((300, 300, 724, 724), radius=82, outline=(255, 236, 213, 58), width=4)

    # Seal glyph "理" (KaiTi when present, otherwise a bundled Windows serif).
    font_path = None
    for candidate in (
        r"C:\Windows\Fonts\simkai.ttf",
        r"C:\Windows\Fonts\simsun.ttc",
        "/System/Library/Fonts/Supplemental/Songti.ttc",
        "/usr/share/fonts/opentype/noto/NotoSerifCJK-Bold.ttc",
    ):
        if os.path.exists(candidate):
            font_path = candidate
            break
    if font_path is None:
        raise SystemExit("No CJK font found; edit font_path candidates in appicon-source.py")

    font = ImageFont.truetype(font_path, 356)
    text = "理"
    bbox = draw.textbbox((0, 0), text, font=font)
    text_w, text_h = bbox[2] - bbox[0], bbox[3] - bbox[1]
    x = (SIZE - text_w) / 2 - bbox[0]
    y = (SIZE - text_h) / 2 - bbox[1] - 10

    draw.text((x, y + 8), text, font=font, fill=(84, 22, 12, 115))
    draw.text((x, y), text, font=font, fill=(253, 244, 228, 255))

    canvas.save(OUT)
    print(f"wrote {OUT} ({SIZE}x{SIZE})")


if __name__ == "__main__":
    main()
