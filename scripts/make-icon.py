#!/usr/bin/env python3
"""Draw the Traymark icon for the tray, editor and Windows executable."""

from pathlib import Path

from PIL import Image, ImageDraw

ASSETS = Path(__file__).resolve().parents[1] / "assets"
SIZES = (16, 20, 24, 32, 48, 64, 128, 256)
SCALE = 16


def icon(size):
    # Draw in a 64-unit grid and rasterize each frame from the same artwork.
    art = Image.new("RGBA", (64 * SCALE, 64 * SCALE))
    draw = ImageDraw.Draw(art)

    def box(coords):
        return tuple(n * SCALE for n in coords)

    draw.rounded_rectangle(box((2, 2, 62, 62)), radius=14 * SCALE,
                           fill="#14243B", outline="#647BA1", width=2 * SCALE)
    draw.polygon([box(point) for point in ((19, 11), (45, 11), (45, 43),
                                          (32, 35), (19, 43))], fill="#5FE5C2")
    draw.rounded_rectangle(box((14, 49, 50, 54)), radius=2 * SCALE, fill="#D3E1F5")
    return art.resize((size, size), Image.Resampling.LANCZOS)


frames = [icon(size) for size in SIZES]
frames[SIZES.index(64)].save(ASSETS / "icon.png")
frames[-1].save(ASSETS / "icon.ico", sizes=[(size, size) for size in SIZES],
                append_images=frames[:-1])
