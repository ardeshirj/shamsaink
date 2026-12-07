#!/bin/sh
# Step 1 of experiment 21: the voices by ear (listen.py). Writes out/index.html and out/sound/, both ignored.
#   ./listen.sh [PARAGRAPH_IDS]   (default: three of Buried Alive with many spoken-form changes)
# BOOK: the book's work folder in FarsiEPUB's pipeline; EPUB: its narrated EPUB there.
set -e
cd "$(dirname "$0")"
BOOK=${BOOK:-$HOME/Github/farsiepub/pipeline/.work/books/buried-alive}
EPUB=${EPUB:-buried-alive-narrated-Roya.epub}
IDS=${1:-p037-10,p093-20,p113-22}
mkdir -p out/cache
[ -d out/cache/piper ] || tar xzf out/cache/piper_aarch64.tar.gz -C out/cache
chmod +x out/cache/piper/espeak-ng  # not executable in Piper's tarball
docker run --rm --platform linux/arm64 -e EPUB="$EPUB" -e LD_LIBRARY_PATH=/piper -v "$PWD":/x -v "$PWD/out/cache/piper":/piper:ro \
  -v "$BOOK":/book:ro debian:trixie-slim sh -c \
  'apt-get -qq update >/dev/null && apt-get -qq install -y python3 python3-pip ffmpeg >/dev/null 2>&1 && pip install -q --break-system-packages piper-tts 2>&1 | tail -1; pip show piper-tts | grep Version; python3 /x/listen.py '"$IDS"
