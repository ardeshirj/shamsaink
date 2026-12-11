# Experiment 25: which scripts the reader draws out of the box, 2026-12-10

The question (the maintainer, after Learn to read Farsi and "other scripts" in the roadmap): beyond Farsi, Arabic,
Urdu and Hebrew, which languages does ShamsaInk draw today, and what does each lack? And for the learner books: does
Blitz draw Farsi's vowel marks, a letter's joined forms on their own, and `<ruby>`?

## How

`main.go`: one short sample of our own text a script (`samples` in it), each laid out and drawn as a one-document book
by the reader's own engine (Blitz, `engine/go`) with the reader's own fallback fonts (`reader/fonts`), the book's
language given as the reader gives it, at the Kobo Libra Colour's page (1264×1680, margin 60, text 34 px); and each
sample's characters looked up in those fonts (`golang.org/x/image/font/sfnt`), so a missing glyph is counted, not only
seen. Run in Docker after `make engine` (the command is at the top of `main.go`); it writes `out/NAME-N.png`,
`out/coverage.tsv` and `out/index.html` (each page beside the browser's own drawing of the same text). The engine and
fonts are the devices' (the design renders match the devices'), so these pages are what the Kobo and the Kindle show.

## Results

| Script | Characters missing from our fonts | Drawn |
|---|---|---|
| Vietnamese, Greek, Russian (Cyrillic), Armenian, Georgian | 0 | right: Vietnamese's stacked marks (ằ ẳ ữ ự) clean |
| Hebrew, with and without niqqud | 0 | right (Frank Ruhl Libre), the points placed |
| Arabic, with harakat; Urdu | 0 | right (Noto Naskh Arabic) |
| Farsi with vowel marks (kasra, fatha, damma, shadda, tanvin, sukun) | 0 | right (Parastoo), every mark over or under its letter |
| Farsi letters alone in their four forms (with U+200D, the zero-width joiner) | 0 | right: initial, medial, final and alone as a lesson shows them |
| Hindi (Devanagari), Bengali, Tamil | all | empty boxes |
| Thai, Khmer, Burmese | all | empty boxes; and Thai's line never breaks: it runs off the page's edge |
| Amharic (Ethiopic) | all | empty boxes |
| Chinese, Japanese, Korean | all | empty boxes; Chinese breaks between characters as it should |
| `<ruby>` (Farsi with Latin readings, Japanese furigana) | — | **not laid out**: the reading is drawn inline after its word, at a smaller size, not above it |
| `writing-mode: vertical-rl` | — | not tried past the boxes (no Japanese font); Blitz has no vertical layout |

So out of the box: every script of Europe and the Caucasus, Hebrew and the Arabic script. The rest of Asia and
Ethiopic need a font; Thai, Lao, Khmer and Burmese also need their line breaks (a dictionary: Unicode's line-break
class SA), which our build lacks; Japanese also needs vertical text for most of its books.

**For Learn to read Farsi:** vowel marks and a letter's forms are ready. `<ruby>` is not: a sound over a word needs
ruby layout in Blitz (or our patch), or the books must show the sound another way until then (a line under the word,
a table). Tapping a single letter is still to measure on a device.

## Fonts on the devices (2026-12-10)

The Kindle's own folder (`/usr/java/lib/fonts`, Amazon's, read in place, never copied or shipped) already has Noto Sans
Devanagari, Bengali, Gujarati, Tamil, Telugu, Kannada, Malayalam and Korean (Sans and Serif KR), Chinese (STSong,
STHeiti, simplified and traditional), Japanese (TBMincho, TBGothic) and code2000; no Thai, Khmer or Burmese. So
"fonts from the device's own folder" (ROADMAP, Later, "More fonts") would give most of Asia on the Kindle with no font
of ours. The Kobo's to list.

## With a font added (2026-12-10)

Open-licensed Noto fonts from Google Fonts (Sans Devanagari, Sans Thai, Sans JP; downloaded to `out/`, not kept) beside
the reader's fonts. In a book's default serif text: **still empty boxes**, though no character is missing, since
`fallback_fonts` (`engine/src/lib.rs`) files a font by its file name under one generic family ("Sans": sans-serif
only), and Parley falls back within the family asked for, not across. In `font-family: sans-serif` they draw:
**Hindi** right (its joined consonants and marks), **Japanese** right and wrapped between characters, **Thai** drawn
but still on one line off the page. So:
- **A font, plus a small change of ours:** a script's font registered in every generic family after the others, as
  Hebrew's and the Arabic script's already are; then Indian scripts, Chinese, Japanese (horizontal), Korean and
  Ethiopic need nothing more.
- **Engine work:** Thai, Lao, Khmer and Burmese line breaks (a dictionary in the line breaker); `<ruby>`; vertical text.
