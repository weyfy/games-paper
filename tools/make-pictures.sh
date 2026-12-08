#!/bin/bash
# Draws the game pictures from their sources (run once after a change of a tile.svg; the results are committed):
#   games/<id>/tile.svg                 the source, drawn by hand (docs/pictures.md)
#   games/<id>/tile-<size>.png          the picture at each size the shell shows (96, 144), in colour
#   games/<id>/tile-<size>-grey.png     the same in 16 greys, for Colour: off
#   games/<id>/tile.sha256              the sha256 of tile.svg that the PNG files were drawn from
#   shell/pics/colours-*.png            the colour test page's picture, from tools/pics/colours.svg
#   games/pairs/art/<set>/<n>-<size>[-grey].png   the Pairs card pictures at the sizes the cards show them
#                                       (152 184 232 280); their hash: games/pairs/art/<set>.sha256
#                                       (its hash: tools/pics/colours.sha256)
#   room/web/pics/<id>.svg              a copy of each source for the room's browser page
#   docs/screenshots/pictures.png       a sheet of all pictures at 96 and 240 px, colour and grey, under 1,000,000 bytes
# The PNG files hold only image chunks: no time, no text (the export check refuses them).
# helper/pictures_test.go fails when a game of games.list has no picture or a PNG is older than its SVG.
#   tools/make-pictures.sh          everything
#   tools/make-pictures.sh sheet    only the sheet (for a look while drawing)
# Needs Docker; builds the images gamespaper-tools and gamespaper-art (tools/) when they are missing.
# GAMESPAPER_TIME_LIMIT: the time the drawing may take inside the container (as timeout(1) reads it); default 60m.
set -euo pipefail
cd "$(dirname "$0")/.."
limit=${GAMESPAPER_TIME_LIMIT:-60m}
docker image inspect gamespaper-tools >/dev/null 2>&1 || nice -n 19 docker build -q -t gamespaper-tools tools >/dev/null
docker image inspect gamespaper-art >/dev/null 2>&1 || nice -n 19 docker build -q -t gamespaper-art -f tools/Dockerfile.art tools >/dev/null
nice -n 19 docker run --rm --network none --memory=3g --memory-swap=3g -u "$(id -u):$(id -g)" -e MODE="${1:-all}" -v "$PWD:/src" -w /src gamespaper-art timeout -k 30s "$limit" bash -c '
set -euo pipefail
t=$(mktemp -d)
sizes="96 144"
# strip FILE...: keeps only the image chunks of a PNG (IHDR PLTE tRNS IDAT IEND and the colour chunks).
strip() { python3 tools/png-strip.py "$@"; }
# draw SVG PREFIX: PREFIX-<size>.png and PREFIX-<size>-grey.png for each size.
draw() {
  for s in $sizes; do
    rsvg-convert -w "$s" -h "$s" "$1" -o "$t/raw.png"
    convert "$t/raw.png" -strip PNG32:"$2-$s.png"
    convert "$t/raw.png" -colorspace Gray +dither -posterize 16 -strip -define png:color-type=4 -define png:bit-depth=8 "$2-$s-grey.png"
    strip "$2-$s.png" "$2-$s-grey.png"
  done
}
ids=()
for f in games/*/tile.svg; do ids+=("$(basename "$(dirname "$f")")"); done
if [ "$MODE" != sheet ]; then
  rm -rf room/web/pics && mkdir -p room/web/pics shell/pics
  for id in "${ids[@]}"; do
    draw "games/$id/tile.svg" "games/$id/tile"
    (cd "games/$id" && sha256sum tile.svg > tile.sha256)
    cp "games/$id/tile.svg" "room/web/pics/$id.svg"
  done
  draw tools/pics/colours.svg shell/pics/colours
  (cd tools/pics && sha256sum colours.svg > colours.sha256)
  for d in games/pairs/art/*/; do
    for f in "$d"*.svg; do sizes="152 184 232 280" draw "$f" "${f%.svg}"; done
    (cd "$d" && sha256sum *.svg > "../$(basename "$d").sha256")
  done
fi
# The sheet: four blocks, each with every picture and its name: 240 colour, 240 grey, 96 colour, 96 grey.
font=shell/fonts/Inter-Regular.ttf
block() { # SIZE GREY COLS
  local s=$1 g=$2 cols=$3 n=0 row=() rows=() src
  for id in "${ids[@]}" colours; do
    src=games/$id/tile.svg; [ "$id" = colours ] && src=tools/pics/colours.svg
    rsvg-convert -w "$s" -h "$s" "$src" -o "$t/p.png"
    [ "$g" = grey ] && convert "$t/p.png" -colorspace Gray +dither -posterize 16 "$t/p.png"
    convert -size $((s + 24))x$((s + 44)) xc:white "$t/p.png" -geometry +12+8 -composite \
      -font "$font" -pointsize 16 -fill black -gravity south -annotate +0+6 "$id" "$t/c$n.png"
    row+=("$t/c$n.png"); n=$((n + 1))
    if [ ${#row[@]} -eq "$cols" ]; then convert "${row[@]}" +append "$t/r${#rows[@]}.png"; rows+=("$t/r${#rows[@]}.png"); row=(); fi
  done
  [ ${#row[@]} -gt 0 ] && { convert "${row[@]}" +append "$t/r${#rows[@]}.png"; rows+=("$t/r${#rows[@]}.png"); }
  convert -background white "${rows[@]}" -gravity west -append "$t/block-$s-$g.png"
}
title() { convert -size 2112x56 xc:white -font "$font" -pointsize 30 -fill black -gravity west -annotate +12+0 "$1" "$t/title-$2.png"; }
block 240 colour 8; block 240 grey 8; block 96 colour 16; block 96 grey 16
title "240 px, colour" a; title "240 px, grey (Colour: off)" b; title "96 px, colour" c; title "96 px, grey" d
mkdir -p docs/screenshots
convert -background white "$t/title-a.png" "$t/block-240-colour.png" "$t/title-b.png" "$t/block-240-grey.png" \
  "$t/title-c.png" "$t/block-96-colour.png" "$t/title-d.png" "$t/block-96-grey.png" -gravity west -append \
  -strip "$t/sheet.png"
# The sheet stays under 1,000,000 bytes (the lint refuses a picture over 1 MB): 8 bits a channel and the strongest
# compression, which keeps every pixel (the 16-bit sources round by at most one step); only when that is still too
# large, a palette of 256 colours without dither.
max=1000000
convert "$t/sheet.png" -depth 8 -define png:compression-level=9 -define png:compression-filter=5 PNG24:docs/screenshots/pictures.png
if [ "$(stat -c %s docs/screenshots/pictures.png)" -ge $max ]; then
  convert "$t/sheet.png" +dither -colors 256 -define png:compression-level=9 PNG8:docs/screenshots/pictures.png
fi
strip docs/screenshots/pictures.png
size=$(stat -c %s docs/screenshots/pictures.png)
[ "$size" -lt $max ] || { echo "docs/screenshots/pictures.png: $size bytes, over $max" >&2; exit 1; }
rm -rf "$t"
'
[ "${1:-}" = sheet ] || du -cb games/*/tile-*.png shell/pics/*.png games/pairs/art/*/*.png | tail -1 | awk '{print "PNG files: " $1 " bytes"}'
echo docs/screenshots/pictures.png
