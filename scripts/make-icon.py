#!/usr/bin/env python3
"""Overlay a bookmark on PuTTY's original artwork. Requires Pillow."""

from pathlib import Path

from PIL import Image, ImageDraw

assets = Path(__file__).resolve().parents[1] / "assets"
original = Image.open(assets / "putty.ico")
large = Image.open(assets / "putty.png").convert("RGBA")


def icon(size):
    # Keep PuTTY's hand-tuned pixels at the native Windows tray sizes.
    if (size, size) in original.ico.sizes():
        base = original.ico.getimage((size, size), bpp=4).convert("RGBA")
    else:
        base = large.resize((size, size), Image.Resampling.LANCZOS)
    scale = 4
    badge = Image.new("RGBA", (size * scale, size * scale))
    draw = ImageDraw.Draw(badge)
    points = [(0.69, 0.53), (0.95, 0.53), (0.95, 0.96), (0.82, 0.85), (0.69, 0.96)]
    points = [(round(x * size * scale), round(y * size * scale)) for x, y in points]
    draw.polygon(points, fill="#d83240")
    draw.line(points + points[:1], fill="white", width=max(3, round(size * scale / 48)), joint="curve")
    base.alpha_composite(badge.resize((size, size), Image.Resampling.LANCZOS))
    return base


sizes = [16, 20, 24, 32, 48, 64, 128, 256]
frames = [icon(size) for size in sizes]
icon(64).save(assets / "icon.png")
frames[-1].save(assets / "icon.ico", sizes=[(s, s) for s in sizes], append_images=frames[:-1])
