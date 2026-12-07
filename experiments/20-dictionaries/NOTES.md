# Experiment 20: dictionaries, StarDict against ODict, on free sources (2026-12-07)

The question (ROADMAP, "A dictionary on a word held", decided 2026-12-07: same language first, free sources only): which
format the reader reads, StarDict (2000s, the format KOReader, GoldenDict and PyGlossary use) or ODict (2020s, "a modern
alternative to StarDict"), and how much of FarsiEPUB's books the free Farsi sources cover.

## Scripts (run in order; everything in Docker, results in `out/`, not in git)
- `fetch.sh`: the sources into `out/src`.
- `Dockerfile`: `eink-dict`, Python with PyGlossary (GPL-3.0, run, never shipped) and python-idzip.
- `convert.py` (in `eink-dict`): each source to a tab file (`out/tab`) and ODict's XML (`out/odxml`); Farsi headwords
  normalised (Arabic ي ك to Persian ی ک, short vowels and tatweel dropped), the written form kept as an alternate.
- `stardict.sh` (in `eink-dict`): the tab files to StarDict with PyGlossary (`out/stardict/NAME/`, dictzip, `.syn`).
- ODict's CLI, built from its repository at `919fde3` (3.3.0): `odict compile` to `out/odict/NAME.odict`.
- `coverage.py` (in `eink-dict`, the books mounted read only): how many of a book's words each Farsi dictionary finds;
  numbers only, the words not found in `out/missing.html` (book text: local only).
- `queries.py`: 500 headwords and 500 non-words per dictionary (`out/queries`), the device's queries (no book text).
- `device.sh` (on the device, over `ssh kobo 'sh -s' < device.sh`): both formats, cold and warm.
- `build.sh`: the two benchmarks, for Docker and as static ARMv7 binaries (`out/bin`): `cmd/stardict` (Go, our own
  lookup; below), `cmd/odict` (Rust, ODict's crate).

## Sources
| name | source | licence | headwords |
|---|---|---|---|
| en-en | Open English WordNet 2025 | CC BY 4.0, on Princeton WordNet (WordNet licence) | 128,009 |
| fa-en | the English Wiktionary's Persian entries, as wiktextract extracted them (kaikki.org, dump of 2026-10-01) | CC BY-SA 4.0 | 17,520 |
| fa-fa | the Persian Wiktionary's Persian entries, our extraction from its dump of 2026-12-01 | CC BY-SA 4.0 (see below) | 75,787 |
| fa-fa-open | fa-fa without the entries naming Moein, Dehkhoda or Amid | CC BY-SA 4.0 | 45,660 |

kaikki.org extracts 20 Wiktionary editions besides the English one; the Persian one is not among them, so fa-fa is our
own extraction (`convert.py`: the `==فارسی==` section, its `#` lines, templates dropped; rough, enough to measure).

**Where the Persian Wiktionary's entries come from.** Each names its source; of its 98,412 Persian entries:
| source named | entries |
|---|---|
| the Academy of Persian Language and Literature (فرهنگستان, its approved terms, mostly technical) | 33,705 (34.2%) |
| Moein's dictionary (فرهنگ معین) | 32,016 (32.5%) |
| none | 31,707 (32.2%) |
| Dehkhoda, Amid, or several of the four | ~1,000 (1%) |

So a third of it is Moein's text, and those are the common words. Wikisource's page on Iran's copyright term
(fa.wikisource, "دورهٔ حمایت از حق تکثیر") reads Iran's 1348 (1969) law and its 1389 (2010) amendment as leaving in the
public domain the works of authors who died before 31 Shahrivar 1359 (September 1980); Moein died in 1971, so his
original dictionary may be public domain in Iran, which would be why Wiktionary carries it. Not checked further: the
editions in print (revised by their publishers) are not the original, and other countries' terms differ. **An open
decision for the maintainer.**

## Coverage of FarsiEPUB's books
Words found / distinct words found, by how much a word is taken apart first: `exact` (normalised), `zwnj` (also
without its zero-width non-joiner, or its first part), `affixes` (also without attached endings such as ها ی ام ان تر
and verb prefixes می نمی ب ن, verbs to their infinitive). `affixes` is a ceiling: a stripped word can match another
headword by chance.

| book | words | fa-fa exact | fa-fa affixes | fa-fa-open affixes | fa-en affixes |
|---|---|---|---|---|---|
| Buried Alive (Hedayat) | 23,564 | 64.4% / 41.4% | 88.0% / 82.6% | 32.6% / 25.1% | 91.2% / 79.5% |
| Three Drops of Blood (Hedayat) | 33,045 | 69.2% / 44.5% | 88.3% / 84.5% | 32.5% / 25.5% | 91.0% / 79.7% |
| Charand-o-Parand (Dehkhoda) | 33,786 | 66.5% / 40.3% | 85.4% / 77.1% | 32.2% / 23.7% | 87.2% / 70.2% |
| Golestan (Saadi) | 41,855 | 67.5% / 39.7% | 85.7% / 77.3% | 31.1% / 21.4% | 88.0% / 67.7% |
| Thought | 15,452 | 64.1% / 39.6% | 87.9% / 86.9% | 32.3% / 28.6% | 93.4% / 84.9% |

- **Taking words apart matters most:** exact lookups find 64–69% of the words, endings and prefixes removed 85–88%.
  The reader needs that step (the rules above, as a start) whatever the format.
- **Without Moein, the Persian Wiktionary finds a third of the words:** what is left is mostly the Academy's technical
  terms. fa-fa-open is not a usable dictionary for these books.
- **The English Wiktionary's Persian entries do as well as the whole Persian Wiktionary** (87–93% of words), in English.
- Classical text (Golestan, Charand-o-Parand) misses more distinct words (68–77%): the old words the roadmap's gloss
  would cover. Which words: `out/missing.html`, local.

## The two formats
**Licences.** StarDict: a file format (its description in `huzheng001/stardict-3`, `dict/doc/StarDictFileFormat`); the
app and sdcv are GPL, not used. ODict: its crate is MIT on crates.io, its repository's `LICENSE` GPL-3.0 (since 2020):
to ask its author before depending on it.

**How each is read.** A StarDict dictionary is a sorted word list (`.idx`) pointing into the articles (`.dict.dz`, gzip
in chunks, read from the middle): the word list in memory, an article read when looked up. An ODict file is one Brotli
block of the whole dictionary (rkyv inside): opening it decompresses everything into memory (`compress.rs`,
`read.rs`).

**go-stardict cannot read Farsi.** `github.com/ianlewis/go-stardict` (Apache-2.0) reads a query as a glob and tests each
letter for a wildcard by its lowest byte (`idx.go`, `syntax.Special(byte(r))`): ت (U+062A) is `*` to it, so a word
with ت (and others) fails or matches wrong; its default folding also drops the zero-width non-joiner. Worth reporting
upstream. `cmd/stardict` uses its sister `go-dictzip` (Apache-2.0) for the articles and our own lookup: ~100 lines, a
binary search over the `.idx` in StarDict's order (ASCII case ignored, then bytes), `.syn` too.

**Sizes on disk**
| | StarDict (`.idx` + `.syn` + `.dict.dz`) | ODict |
|---|---|---|
| en-en | 9.0 MB | 7.4 MB |
| fa-fa | 5.4 MB | 4.2 MB |
| fa-fa-open | 3.4 MB | 2.5 MB |
| fa-en | 0.7 MB | 0.7 MB |

**On the Mac (Docker, arm64), 500 headwords and 500 non-words each**
| | StarDict: open | memory (peak) | a word found | ODict: open | memory (peak) | a word found |
|---|---|---|---|---|---|---|
| en-en | 8 ms | 13 MB | 0.26 ms (p95 0.69) | 100 ms | 71 MB | <0.01 ms |
| fa-fa | 8 ms | 11 MB | 0.19 ms (p95 0.44) | 50 ms | 43 MB | <0.01 ms |
| fa-fa-open | 5 ms | 9 MB | 0.15 ms | 31 ms | 29 MB | <0.01 ms |
| fa-en | 2 ms | 11 MB | 0.15 ms | 11 ms | 13 MB | <0.01 ms |

Both find all 500 headwords and none of the non-words. ODict's open is the decompression plus reaching its contents;
its lookups are a hash map in memory.

**On the Kobo Libra Colour** (firmware 6.0, one core on as in use, ShamsaInk's library open; `device.sh`, output in
`out/kobo.txt`): the dictionaries in the user storage (`/mnt/onboard/dict-test`, where a reader's would be), the
binaries in `/tmp`, both deleted after. Cold: the page cache dropped first. ODict's open is reading and decompressing
plus reaching its contents.

| | StarDict open, cold / warm | memory (peak) | a word found: mean, p95 | ODict open, cold / warm | memory (peak) | a word found |
|---|---|---|---|---|---|---|
| en-en | 58 / 46 ms | 8.6 MB | 1.9 ms, 3.8 | 1,202 / 1,142 ms | 65 MB | 0.01 ms |
| fa-fa | 44 / 38 ms | 7.1 MB | 1.5 ms, 3.3 | 781 / 687 ms | 41 MB | 0.03 ms |
| fa-fa-open | 36 / 30 ms | 6.2 MB | 1.4 ms, 2.8 | 431 / 398 ms | 27 MB | 0.03 ms |
| fa-en | 16 / 13 ms | 6.2 MB | 1.1 ms, 1.7 | 133 / 116 ms | 11 MB | 0.01 ms |

A word not found: 0.01–0.02 ms in either. Both found all 500 headwords and none of the non-words.

- **StarDict opens 13–25× faster and uses 2–8× less memory;** ODict looks a word up faster, but both are far under
  anything a reader sees: a word held, with its endings tried one by one (tens of lookups, most of them misses), stays
  under ~10 ms with StarDict.
- **ODict's cost grows with the dictionary:** the English WordNet takes 1.1–1.2 s and 65 MB to open, every time the
  reader starts (or kept open, 46 MB held for the whole session). Two or three dictionaries open (fa-fa, fa-en, en-en)
  would be ~2 s and over 100 MB on a 1 GB device whose reader already holds a book. StarDict holds only its word list.

## Conclusion
**StarDict**, read by our own small Go lookup (the code in `cmd/stardict`, with `go-dictzip` for the articles): fast
to open, light, the format readers' dictionaries already come in, no licence question. ODict brings nothing the reader
needs (lookups are already instant) and costs a second and tens of MB per dictionary, with an unclear licence.

For the Farsi sources, the open decision above (Moein): with it, the Persian Wiktionary finds 85–88% of the books'
words; without, a third, and fa-en (87–93%, in English) is the better free Farsi source. Either way the lookup has to
take Farsi's endings and prefixes off first (64–69% without).

**On the Kindle Paperwhite 11th gen** (firmware 5.19.2, two cores; `out/kindle.txt`): the dictionaries in its user
storage (`/mnt/us/dict-test`, FUSE), the binaries in `/var/tmp`, both deleted after. Cold and warm are alike: reads
through its FUSE storage cost the same either way (09's NOTES.md).

| | StarDict open, cold / warm | memory (peak) | a word found: mean, p95 | ODict open, cold / warm | memory (peak) | a word found |
|---|---|---|---|---|---|---|
| en-en | 205 / 205 ms | 8.7 MB | 4.0 ms, 8.4 | 2,080 / 1,650 ms | 65 MB | 0.04 ms |
| fa-fa | 174 / 172 ms | 7.1 MB | 3.1 ms, 6.3 | 1,292 / 1,037 ms | 41 MB | 0.06 ms |
| fa-fa-open | 148 / 114 ms | 6.2 MB | 2.8 ms, 6.2 | 770 / 620 ms | 27 MB | 0.07 ms |
| fa-en | 44 / 41 ms | 6.2 MB | 2.2 ms, 3.2 | 231 / 175 ms | 11 MB | 0.03 ms |

- **The Kindle's storage shows, but nothing needs changing:** StarDict opens 3–4× slower than on the Kobo (the whole
  `.idx` read through FUSE) and a word takes 2–4 ms (its chunk read and decompressed); ODict 1.5–2× slower, up to 2 s.
- **No e-ink-specific format work:** a lookup stays far under the panel's drawing and refresh (~300 ms). The open is
  paid once a session; the reader can open a book's dictionary in the background when the book opens, so a word held
  never waits for it. Smaller dictzip chunks or a memory-mapped `.idx` would shave milliseconds no one sees.

**Decided after (2026-12-07, the maintainer):** StarDict; the dictionaries a project of their own, **SoheilDict**
(`docs/ROADMAP.md`, the dictionary item).
