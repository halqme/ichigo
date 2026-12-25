"""Draws resources/icon.png: a strawberry on a rounded square, in the grid
of macOS icons (an 824 px square on a 1024 px canvas); and
resources/tray.png, its menu bar template. Run with
`python3 scripts/icon.py`."""

import math
import random
from pathlib import Path

from PIL import Image, ImageDraw, ImageFilter

S = 4  # supersampling
W = 1024 * S


def lerp(a, b, t):
    return tuple(round(x + (y - x) * t) for x, y in zip(a, b))


def vertical_gradient(size, top, bottom):
    w, h = size
    g = Image.new("RGBA", size)
    d = ImageDraw.Draw(g)
    for y in range(h):
        d.line([(0, y), (w, y)], fill=lerp(top, bottom, y / (h - 1)) + (255,))
    return g


def rounded_mask(box, radius):
    m = Image.new("L", (W, W), 0)
    ImageDraw.Draw(m).rounded_rectangle(box, radius, fill=255)
    return m


def berry_outline(cx, top, width, height, steps=240):
    """A strawberry: rounded shoulders narrowing to a rounded point."""
    shoulder = 0.24  # where the berry is widest, from the top

    def half_width(y):
        if y < shoulder:  # the shoulders: a quarter ellipse
            return math.sqrt(max(0.0, 1 - ((shoulder - y) / shoulder) ** 2))
        u = (y - shoulder) / (1 - shoulder)  # toward the tip
        return math.cos(u * math.pi / 2) ** 0.85

    right = []
    for i in range(steps + 1):
        y = i / steps
        right.append((cx + width / 2 * half_width(y), top + height * y))
    left = [(2 * cx - x, y) for x, y in reversed(right)]
    return right + left


img = Image.new("RGBA", (W, W), (0, 0, 0, 0))
inset = 100 * S
box = (inset, inset, W - inset, W - inset)
radius = 185 * S

# Shadow under the tile.
shadow = Image.new("RGBA", (W, W), (0, 0, 0, 0))
ImageDraw.Draw(shadow).rounded_rectangle((box[0], box[1] + 12 * S, box[2], box[3] + 12 * S), radius, fill=(0, 0, 0, 90))
img.alpha_composite(shadow.filter(ImageFilter.GaussianBlur(14 * S)))

# The tile: a warm cream gradient.
tile = vertical_gradient((W, W), (255, 250, 244), (255, 228, 222))
img.paste(tile, (0, 0), rounded_mask(box, radius))

cx = W / 2
top, width, height = 300 * S, 560 * S, 560 * S

# The berry, with a soft gradient and a highlight.
berry_mask = Image.new("L", (W, W), 0)
ImageDraw.Draw(berry_mask).polygon(berry_outline(cx, top, width, height), fill=255)
berry = vertical_gradient((W, W), (247, 66, 86), (196, 22, 52))
img.paste(berry, (0, 0), berry_mask)

hl = Image.new("L", (W, W), 0)
ImageDraw.Draw(hl).ellipse((cx - 210 * S, top + 90 * S, cx - 60 * S, top + 260 * S), fill=70)
hl = Image.composite(hl.filter(ImageFilter.GaussianBlur(30 * S)), Image.new("L", (W, W), 0), berry_mask)
img.paste((255, 255, 255, 255), (0, 0), hl)

# Seeds, in staggered rows inside the berry.
d = ImageDraw.Draw(img)
random.seed(3)
for row in range(8):
    y = top + (120 + row * 56) * S
    n = 7 - row // 2
    for i in range(n):
        x = cx + (i - (n - 1) / 2) * 70 * S + (35 * S if row % 2 else 0) * 0.5
        if berry_mask.getpixel((int(x), int(y + 22 * S))) and berry_mask.getpixel((int(x), int(y - 8 * S))):
            d.ellipse((x - 9 * S, y - 13 * S, x + 9 * S, y + 13 * S), fill=(255, 226, 140, 255))

# The calyx: leaves fanning over the shoulders, and a stem.
green_dark, green = (36, 138, 72, 255), (64, 178, 96, 255)
for angle, length in [(-75, 190), (-38, 170), (0, 120), (38, 170), (75, 190)]:
    a = math.radians(angle)
    base = (cx, top + 10 * S)
    tip = (cx + math.sin(a) * length * S, top + 10 * S + math.cos(a) * length * S * 0.5)
    nx, ny = math.cos(a) * 40 * S, -math.sin(a) * 20 * S
    d.polygon([(base[0] - nx, base[1] - ny), tip, (base[0] + nx, base[1] + ny)], fill=green)
d.ellipse((cx - 75 * S, top - 40 * S, cx + 75 * S, top + 44 * S), fill=green_dark)
d.rounded_rectangle((cx - 14 * S, top - 120 * S, cx + 14 * S, top - 20 * S), 14 * S, fill=green_dark)

out = Path(__file__).resolve().parent.parent / "resources" / "icon.png"
img.resize((1024, 1024), Image.LANCZOS).save(out)
print(out)

# The menu bar icon: the berry in black on transparent, 16 pt at 2x, its
# seeds and the gap under the calyx cut out.
T = 32
K = 32  # supersampling
glyph = Image.new("L", (T * K, T * K), 0)
g = ImageDraw.Draw(glyph)
g.polygon(berry_outline(16 * K, 8 * K, 25 * K, 23 * K), fill=255)
for x, y in [(10.5, 15.5), (16, 17), (21.5, 15.5), (13, 21.5), (19, 21.5)]:
    g.ellipse(((x - 1.1) * K, (y - 1.6) * K, (x + 1.1) * K, (y + 1.6) * K), fill=0)
leaves = [(16, 4.5), (23.5, 5.5), (20.5, 8), (18.5, 11), (16, 9), (13.5, 11), (11.5, 8), (8.5, 5.5)]
leaves = [(x * K, y * K) for x, y in leaves]
g.line(leaves + leaves[:2], fill=0, width=4 * K, joint="curve")
g.polygon(leaves, fill=255)
g.rounded_rectangle((15 * K, 1 * K, 17 * K, 7 * K), K, fill=255)

tray = Image.new("RGBA", (T, T), (0, 0, 0, 0))
tray.putalpha(glyph.resize((T, T), Image.LANCZOS))
out = out.with_name("tray.png")
tray.save(out)
print(out)
