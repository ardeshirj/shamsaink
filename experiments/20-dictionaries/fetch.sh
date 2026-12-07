#!/bin/sh
# The free sources, into out/src (not in git): Open English WordNet (en→en, CC BY 4.0 and the WordNet licence),
# the English Wiktionary's Persian entries as extracted by wiktextract (fa→en, kaikki.org, CC BY-SA 4.0),
# the Persian Wiktionary's dump (fa→fa, dumps.wikimedia.org, CC BY-SA 4.0).
set -e
cd "$(dirname "$0")/out/src"
get() { [ -s "$2" ] || curl -fL --retry 3 -o "$2" "$1"; }
get https://github.com/globalwordnet/english-wordnet/releases/download/2025-edition/english-wordnet-2025-json.zip oewn-2025-json.zip
get https://kaikki.org/dictionary/Persian/kaikki.org-dictionary-Persian.jsonl kaikki-Persian.jsonl
get https://dumps.wikimedia.org/fawiktionary/latest/fawiktionary-latest-pages-articles.xml.bz2 fawiktionary.xml.bz2
ls -l
