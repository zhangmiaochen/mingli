"""Generate the PWA / favicon raster assets from the same geometry as public/favicon.svg.

Usage: python scripts/generate_icons.py
Requires Pillow. The generated files are committed; this script is only for regenerating them.
"""

from __future__ import annotations

import math
from pathlib import Path

from PIL import Image, ImageDraw

ROOT = Path(__file__).resolve().parents[1]
PUBLIC = ROOT / "public"
ICONS = PUBLIC / "icons"

INK = (23, 41, 60, 255)
CREAM = (243, 235, 218, 255)
CINNABAR = (193, 69, 47, 255)
SUPERSAMPLE = 4

# Geometry expressed in the 64x64 design space shared with public/favicon.svg.
STAR_OUTER = 20.0
STAR_INNER = 34.0 / 10.0


def rgba(alpha: float) -> tuple[int, int, int, int]:
    return (CREAM[0], CREAM[1], CREAM[2], round(alpha * 255))


def star_polygon(cx: float, cy: float, outer: float, inner: float) -> list[tuple[float, float]]:
    points: list[tuple[float, float]] = []
    for index in range(8):
        radius = outer if index % 2 == 0 else inner
        angle = -math.pi / 2 + index * math.pi / 4
        points.append((cx + radius * math.cos(angle), cy + radius * math.sin(angle)))
    return points


def draw_mark(image: Image.Image, scale: float = 1.0, full_bleed: bool = False) -> None:
    """Draw the brand mark at ``scale`` (1.0 = the 64x64 design fills the canvas)."""
    size = image.size[0]
    factor = size / 64.0 * scale
    offset = (size - 64.0 * factor) / 2.0

    def pt(x: float, y: float) -> tuple[float, float]:
        return (offset + x * factor, offset + y * factor)

    def length(value: float) -> int:
        return max(1, round(value * factor))

    draw = ImageDraw.Draw(image, "RGBA")

    if full_bleed:
        draw.rectangle([0, 0, size, size], fill=INK)
    else:
        draw.rounded_rectangle(
            [pt(2, 2), pt(62, 62)],
            radius=17 * factor,
            fill=INK,
            outline=rgba(0.22),
            width=length(1.2),
        )

    # Orbit rings.
    draw.ellipse([pt(11, 11), pt(53, 53)], outline=rgba(0.38), width=length(1.1))
    # Dashed inner ring: 24 short arcs.
    for index in range(24):
        start = index * 15 + 3
        draw.arc(
            [pt(16.5, 16.5), pt(47.5, 47.5)],
            start=start,
            end=start + 3.2,
            fill=rgba(0.26),
            width=length(1.0),
        )

    # Four-point compass star.
    draw.polygon([pt(x, y) for x, y in star_polygon(32, 32, STAR_OUTER, STAR_INNER)], fill=CREAM)

    # Cinnabar sun and centre.
    sun_x, sun_y = 46.5, 18.5
    draw.ellipse([pt(sun_x - 4.4, sun_y - 4.4), pt(sun_x + 4.4, sun_y + 4.4)], fill=CINNABAR)
    draw.ellipse([pt(32 - 2.2, 32 - 2.2), pt(32 + 2.2, 32 + 2.2)], fill=CINNABAR)

    # Small stars.
    draw.ellipse([pt(19.5 - 0.9, 21.5 - 0.9), pt(19.5 + 0.9, 21.5 + 0.9)], fill=rgba(0.6))
    draw.ellipse([pt(46 - 1, 45 - 1), pt(46 + 1, 45 + 1)], fill=rgba(0.4))


def render(size: int, *, scale: float = 1.0, full_bleed: bool = False, opaque: bool = False) -> Image.Image:
    canvas = Image.new("RGBA", (size * SUPERSAMPLE, size * SUPERSAMPLE), (0, 0, 0, 0))
    draw_mark(canvas, scale=scale, full_bleed=full_bleed)
    image = canvas.resize((size, size), Image.Resampling.LANCZOS)
    if opaque:
        background = Image.new("RGBA", (size, size), INK if full_bleed else CREAM)
        background.alpha_composite(image)
        return background.convert("RGB")
    return image


def main() -> None:
    ICONS.mkdir(parents=True, exist_ok=True)

    # Purpose "any": transparent corners so the rounded ink seal keeps its shape.
    render(192).save(ICONS / "icon-192.png", optimize=True)
    render(512).save(ICONS / "icon-512.png", optimize=True)
    # Purpose "maskable": full-bleed ink background, mark inside the safe zone.
    render(512, scale=0.74, full_bleed=True).save(ICONS / "icon-maskable-512.png", optimize=True)
    # iOS home-screen icon: opaque, full-bleed, mark a little inside the edge.
    render(180, scale=0.84, full_bleed=True, opaque=True).save(ICONS / "apple-touch-icon.png", optimize=True)

    favicon = render(64)
    favicon.save(
        PUBLIC / "favicon.ico",
        format="ICO",
        sizes=[(16, 16), (32, 32), (48, 48)],  # type: ignore[arg-type]
    )

    for name in (
        "icon-192.png",
        "icon-512.png",
        "icon-maskable-512.png",
        "apple-touch-icon.png",
    ):
        path = ICONS / name
        with Image.open(path) as image:
            print(f"{name}: {image.size[0]}x{image.size[1]} {path.stat().st_size} bytes")
    print(f"favicon.ico: {(PUBLIC / 'favicon.ico').stat().st_size} bytes")


if __name__ == "__main__":
    main()
