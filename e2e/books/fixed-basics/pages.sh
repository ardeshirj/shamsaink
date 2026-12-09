#!/bin/sh
# Draws fixed-basics' pictures (OEBPS/img/pN.png, 1200×1696, grey but page 7's, in colour; page 5's straight in the spine, page 6 is
# OEBPS/img/p6.svg, written by hand, placing page 4's picture in one of its panels) with ImageMagick in Docker: panels, a big page
# number, an arrow the way the pages turn (right to left), and in page 2 a patch of screentone (dots 3 px apart, what a
# colour screen's filter shows as a rainbow: the reader softens it there). Run from this folder; the pictures are
# committed, so it is only for changing them.
#     sh pages.sh
set -e
cd "$(dirname "$0")"
docker run --rm -v "$PWD":/b -v "$PWD/../../../reader/fonts":/f:ro -w /b alpine:3.20 sh -c '
apk add -q imagemagick >/dev/null
F=/f/DejaVuSans-Bold.ttf
for n in 1 2 3 4 5; do
  magick -size 1200x1696 xc:white -fill none -stroke black -strokewidth 8 \
    -draw "rectangle 60,60 1140,620" -draw "rectangle 60,660 580,1636" -draw "rectangle 620,660 1140,1636" \
    -stroke none -fill black -font $F -pointsize 360 -gravity north -annotate +0+120 "$n" \
    -pointsize 64 -gravity northwest -annotate +730+1480 "page $n" \
    -stroke black -strokewidth 14 -draw "line 1000,1120 760,1120" -draw "line 760,1120 830,1060" -draw "line 760,1120 830,1180" \
    /tmp/p.png
  if [ $n = 2 ]; then
    magick -size 3x3 xc:white -fill black -draw "point 1,1" -write mpr:dot +delete \
      /tmp/p.png \( -size 440x880 tile:mpr:dot \) -gravity northwest -geometry +100+700 -composite /tmp/p.png
  fi
  magick /tmp/p.png -colorspace Gray -depth 8 -define png:color-type=0 -strip OEBPS/img/p$n.png
done
# page 7 in colour: each panel a flat colour (red, blue, yellow), the number and the arrow black over them
magick -size 1200x1696 xc:white -stroke black -strokewidth 8 \
  -fill "#d62828" -draw "rectangle 60,60 1140,620" -fill "#1d4e89" -draw "rectangle 60,660 580,1636" \
  -fill "#f6c90e" -draw "rectangle 620,660 1140,1636" \
  -stroke none -fill black -font $F -pointsize 360 -gravity north -annotate +0+120 "7" \
  -pointsize 64 -gravity northwest -annotate +730+1480 "page 7" \
  -stroke black -strokewidth 14 -draw "line 1000,1120 760,1120" -draw "line 760,1120 830,1060" -draw "line 760,1120 830,1180" \
  -depth 8 -define png:color-type=2 -strip OEBPS/img/p7.png
ls -l OEBPS/img'
