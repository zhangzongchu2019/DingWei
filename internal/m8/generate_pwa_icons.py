#!/usr/bin/env python3
"""Generate traceable DingWei temporary DW-mark PNG icons using only Python stdlib."""
from __future__ import annotations
import argparse
import hashlib
import json
from pathlib import Path
import struct
import zlib

BACKGROUND = (29, 78, 121, 255)
FOREGROUND = (255, 255, 255, 255)
GLYPHS = {
    "D": ("11110", "10001", "10001", "10001", "10001", "10001", "11110"),
    "W": ("10001", "10001", "10001", "10101", "10101", "10101", "01010"),
}

def chunk(kind: bytes, data: bytes) -> bytes:
    body = kind + data
    return struct.pack(">I", len(data)) + body + struct.pack(">I", zlib.crc32(body) & 0xffffffff)

def render(size: int, maskable: bool) -> bytes:
    pixels = bytearray(BACKGROUND * (size * size))
    scale = size // (18 if maskable else 14)
    gap = max(1, scale // 4)
    width = 11 * scale + gap
    height = 7 * scale
    x0 = (size - width) // 2
    y0 = (size - height) // 2
    for gi, letter in enumerate(("D", "W")):
        gx = x0 + gi * (5 * scale + gap)
        for row, bits in enumerate(GLYPHS[letter]):
            for col, bit in enumerate(bits):
                if bit != "1":
                    continue
                for y in range(y0 + row * scale, y0 + (row + 1) * scale):
                    start = (y * size + gx + col * scale) * 4
                    pixels[start:start + scale * 4] = FOREGROUND * scale
    raw = b"".join(b"\0" + pixels[y * size * 4:(y + 1) * size * 4] for y in range(size))
    return (b"\x89PNG\r\n\x1a\n" +
            chunk(b"IHDR", struct.pack(">IIBBBBB", size, size, 8, 6, 0, 0, 0)) +
            chunk(b"IDAT", zlib.compress(raw, 9)) + chunk(b"IEND", b""))

def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--out-dir", default="internal/m8/pwa-assets")
    args = parser.parse_args()
    out = Path(args.out_dir)
    out.mkdir(parents=True, exist_ok=True)
    outputs = []
    for name, size, maskable in (("icon-192", 192, False), ("icon-512-any", 512, False),
                                 ("icon-512-maskable", 512, True), ("apple-touch-icon", 180, False)):
        data = render(size, maskable)
        digest = hashlib.sha256(data).hexdigest()
        path = out / f"{name}-{digest[:16]}.png"
        path.write_bytes(data)
        outputs.append({"file": str(path), "bytes": len(data), "height": size,
                        "sha256": digest, "width": size, "purpose": "maskable" if maskable else "any"})
    print(json.dumps({"artwork": "DW letters on solid #1d4e79; temporary, pending owner brand approval",
                      "files": outputs, "generator": "internal/m8/generate_pwa_icons.py"},
                     sort_keys=True, indent=2))

if __name__ == "__main__":
    main()
