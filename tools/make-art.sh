#!/bin/bash
# Draws the app's pictures from their sources (run once after a change; the PNGs are committed):
#   games/chess/pieces/<c><P>.png   the cburnett pieces (svg/) at 180 px, grey levels, with a white edge
#                                   that keeps them clear of the hatched squares
#   games/chess/pieces/hatch.png    the tile of the dark squares in the "hatch" style (black and white only)
#   icon.png                        the app's icon in AppLoad (a black knight, 1 bit)
# Needs Docker; builds the images gamespaper-tools and gamespaper-art (tools/) when they are missing.
# GAMESPAPER_TIME_LIMIT: the time the drawing may take inside the container (as timeout(1) reads it); default 20m.
set -euo pipefail
cd "$(dirname "$0")/.."
limit=${GAMESPAPER_TIME_LIMIT:-20m}
docker image inspect gamespaper-tools >/dev/null 2>&1 || nice -n 19 docker build -q -t gamespaper-tools tools >/dev/null
docker image inspect gamespaper-art >/dev/null 2>&1 || nice -n 19 docker build -q -t gamespaper-art -f tools/Dockerfile.art tools >/dev/null
nice -n 19 docker run --rm --network none --memory=3g --memory-swap=3g -u "$(id -u):$(id -g)" -v "$PWD:/src" -w /src gamespaper-art timeout -k 30s "$limit" bash -c '
set -euo pipefail
t=$(mktemp -d)
for f in games/chess/pieces/svg/*.svg; do
  n=$(basename "$f" .svg)
  rsvg-convert -w 168 -h 168 "$f" -o "$t/raw.png"
  convert "$t/raw.png" -background none -gravity center -extent 180x180 "$t/raw.png"
  convert "$t/raw.png" -alpha extract -morphology Dilate Disk:5 "$t/mask.png"
  convert "$t/mask.png" -background white -alpha shape "$t/halo.png"
  convert "$t/halo.png" "$t/raw.png" -composite -colorspace Gray -posterize 16 -strip PNG32:"games/chess/pieces/$n.png"
done
python3 - <<"PY"
import struct, zlib
def png(path, w, h, px):
    raw = b"".join(b"\0" + bytes(px[y*w:(y+1)*w]) for y in range(h))
    def chunk(t, d): return struct.pack(">I", len(d)) + t + d + struct.pack(">I", zlib.crc32(t + d) & 0xffffffff)
    open(path, "wb").write(b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", struct.pack(">IIBBBBB", w, h, 8, 0, 0, 0, 0))
                           + chunk(b"IDAT", zlib.compress(raw, 9)) + chunk(b"IEND", b""))
# Diagonal lines, 2 px wide, every 10 px: about a fifth of the square is black.
P = 10
png("games/chess/pieces/hatch.png", P, P, [0 if ((x + y) % P) in (0, 1) else 255 for y in range(P) for x in range(P)])
PY
rsvg-convert -w 400 -h 400 games/chess/pieces/svg/bN.svg -o "$t/n.png"
convert -size 512x512 xc:white "$t/n.png" -gravity center -composite -fill none -stroke black -strokewidth 16 \
  -draw "roundrectangle 12,12 499,499 48,48" -colorspace Gray -threshold 50% -type bilevel -strip icon.png
rm -rf "$t"
'
ls -la games/chess/pieces/*.png icon.png | awk '{print $5, $9}'
