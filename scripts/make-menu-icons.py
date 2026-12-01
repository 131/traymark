#!/usr/bin/env python3
"""Draw the compact menu catalogue. Requires Pillow."""
from pathlib import Path
from PIL import Image, ImageDraw

assets = Path(__file__).resolve().parents[1] / "assets"
destination = assets / "menu"
destination.mkdir(exist_ok=True)
scale = 4
for name in ["folder", "terminal", "web", "file", "script", "settings", "reload", "quit"]:
    im = Image.new("RGBA", (64, 64))
    d = ImageDraw.Draw(im)
    if name == "folder":
        d.rounded_rectangle((5, 12, 31, 28), radius=3, fill="#d69424")
        d.rounded_rectangle((5, 20, 59, 53), radius=5, fill="#f2bd52", outline="#b57919", width=3)
    elif name in ["terminal", "script"]:
        color = "#345e88" if name == "terminal" else "#65529b"
        d.rounded_rectangle((4, 10, 60, 53), radius=5, fill=color)
        d.line([(14, 23), (25, 32), (14, 41)], fill="white", width=4)
        d.line((32, 42, 48, 42), fill="white", width=4)
    elif name == "web":
        d.ellipse((6, 6, 58, 58), fill="#4c9bd4", outline="#296b9c", width=3)
        d.ellipse((21, 6, 43, 58), outline="white", width=3)
        d.line((8, 24, 56, 24), fill="white", width=3)
        d.line((8, 41, 56, 41), fill="white", width=3)
    elif name in ["file", "settings"]:
        d.polygon([(14, 5), (40, 5), (53, 18), (53, 58), (14, 58)], fill="#f1f3f5", outline="#6c7d8c", width=3)
        d.line([(40, 5), (40, 18), (53, 18)], fill="#6c7d8c", width=3)
        for y in [29, 39, 49]:
            d.line((23, y, 44, y), fill="#658bb5", width=3)
        if name == "settings":
            d.line((35, 54, 57, 32), fill="#d59b2e", width=8)
    elif name == "reload":
        d.arc((10, 10, 54, 54), 45, 320, fill="#39885f", width=7)
        d.polygon([(50, 5), (58, 27), (36, 24)], fill="#39885f")
    elif name == "quit":
        d.arc((10, 11, 54, 55), 305, 595, fill="#bb4e56", width=7)
        d.line((32, 4, 32, 32), fill="#bb4e56", width=7)
    im.resize((16, 16), Image.Resampling.LANCZOS).save(destination / (name + ".png"))
putty = Image.open(assets / "putty.ico")
putty.ico.getimage((16, 16), bpp=4).save(destination / "putty.png")
