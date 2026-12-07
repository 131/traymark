#!/usr/bin/env python3
"""Draw the Traymark icon for the tray, editor and Windows executable."""

from pathlib import Path

from PIL import Image, ImageDraw

ASSETS = Path(__file__).resolve().parents[1] / "assets"
SIZES = (16, 20, 24, 32, 48, 64, 128, 256)


def icon(size):
    # Draw at native resolution for 16 px, and supersample the larger frames.
    scale = 1 if size == 16 else 32
    art = Image.new("RGBA", (16 * scale, 16 * scale))
    draw = ImageDraw.Draw(art)

    def polygon(points, fill):
        draw.polygon([(x * scale, y * scale) for x, y in points], fill=fill)

    polygon([(0, 3), (1, 2), (6, 2), (8, 4), (14, 4), (15, 5),
             (15, 12), (14, 13), (1, 13), (0, 12)], "#805020")
    polygon([(1, 3), (6, 3), (8, 5), (14, 5), (14, 7), (1, 7)], "#F3AD42")
    polygon([(1, 7), (2, 6), (14, 6), (14, 12), (1, 12)], "#FFD068")
    return art if size == 16 else art.resize((size, size), Image.Resampling.LANCZOS)


frames = [icon(size) for size in SIZES]
frames[SIZES.index(64)].save(ASSETS / "icon.png")
frames[-1].save(ASSETS / "icon.ico", sizes=[(size, size) for size in SIZES],
                append_images=frames[:-1])
