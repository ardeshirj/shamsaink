# Experiment 22: manga, a fixed-layout book of pictures, 2026-12-08

A manga or a comic arrives as a fixed-layout EPUB (`rendition:layout` `pre-paginated`): one document per page, each
holding one picture, at a size its viewport states, in the order `page-progression-direction` gives (right to left for
manga). The question: what the reader does with one today, and what it would take to show such a book well.

## The book: *Give My Regards to Black Jack* (ブラックジャックによろしく), Shuho Sato

Thirteen volumes, offered free for secondary use by Sato Manga Works (佐藤漫画製作所) since 2012, Japanese and English,
as unprotected PDFs: <https://densho810.com/free/> (`dl/001bj.zip`… `013bj.zip`, English `enbj001.zip`…, covers
`cover.zip`). The terms, on that page (in force since 2012-09-15, last revised 2017-08-31):

- **Allowed:** copied and published, commercial or not, without asking first; any adaptation (translations, parody,
  audio, …). Only their own files from densho810.com, not scans of the printed books.
- **Must:** show the title and the author as given, unchanged, with each use: 「ブラックジャックによろしく」「佐藤秀峰」, or
  outside Japanese "Give My Regards to Black Jack", "SHUHO SATO"; and **report each published use by e-mail within a
  month** (info@densho810.com).
- **Not covered:** the sequel 『新ブラックジャックによろしく』 and the author's other works; the Kindle store; selling on
  an e-book store under 1 yen; illegal sites; use implying the author's views.
- **Lyrics managed by JASRAC**, cleared by the user, not by them: volume 2 pages 35, 54, 150, 151, 153; volume 7 page
  192; volume 11 page 77. Kept out of anything we publish.

So pages of it could, unlike other books, be committed as references (`e2e/refs/`), credited, the use reported by
e-mail: the maintainer's decision, not taken here. Nothing of it is in the repository yet; the books stay local.

## The files (volume 1)

| | Japanese (`001bj.pdf`) | English (`enbj001.pdf`) |
|---|---|---|
| download | 343 MB | 404 MB |
| pages | 209 | 209 |
| each page | one JPEG, 1414×2000 (1:1.414, A/B paper), nothing else | the same |
| a page's JPEG | 0.8–3 MB | 0.8–3.9 MB |
| colour | 9 pages (cover, opening); the rest stored grey | 9 pages; the rest stored RGB though grey |

The English edition is not mirrored: its panels keep the Japanese order, so it too reads right to left, an English book
declaring `page-progression-direction="rtl"` (a case of "direction is declared, not guessed").

## The EPUB

Packed as stores ship manga (`pack_fxl.py`, in this folder): EPUB3, `rendition:layout` `pre-paginated`,
`rendition:spread` `landscape`, `page-progression-direction="rtl"`, one XHTML a page (viewport `width=1414,
height=2000`, the `<img>` that size), the JPEGs stored as they came, not recompressed. Volume 1: 354 MB (Japanese),
423 MB (English); a sample of its first 24 pages, 47 MB.

### The same through Kindle Comic Converter (KCC)

KCC, the usual tool for comics on e-readers, from its own image (`ghcr.io/ciromattia/kcc:latest`, image `2dc02485ddc1`,
comic2ebook v13.0.4; the `v13.0.4` tag's image is broken: its command line imports PySide6, which it lacks), profile
`KoLC` (the Kobo Libra Colour), manga style:

    docker run --rm -v DIR:/w ghcr.io/ciromattia/kcc:latest -p KoLC -m -f EPUB [--nokepub] --language ja \
      -t TITLE -a AUTHOR -o /w/kcc /w/src/PAGES

- The same kind of book as ours: `pre-paginated`, `rendition:spread` `landscape`, right to left, one XHTML a page,
  `page-spread-right`/`-left` alternating; `--nokepub` changes only the file's name.
- **Pictures made for the screen:** margins cropped, then fitted inside 1264×1680 (951×1680, 1264×1460, ...), grey
  JPEG, 0.2–0.7 MB a page; the cover grey too on this colour device (`--forcecolor` keeps colour). The viewport is the
  picture's size, the page's background black (`<body style="background-color:#000000">`), the picture centred.
- The 24-page sample: 47 MB → 12.7 MB, in about 4 s on the Mac.

## What the reader does today (simulated Kobo, the 24-page sample)

- Opens it, reads it right to left (the spine's declared direction), turns from the right as for a Farsi book.
- **Draws each page at the EPUB's size, unscaled:** 1414×2000 CSS px on a 1264×1680 screen, so a page shows its top
  left (about 85% of the width, 80% of the height), the bottom and the right-hand panels cut off. Nothing reads the
  viewport or `pre-paginated`.
- With text margin 60 and the bar's space, the picture starts at the margin, not the screen's corner.
- One screen a document (the picture's overflow clipped): 24 pages for 24 documents, paginated in 421 ms.
- First page 302–313 ms to the screen (pictures decoded at the size drawn, `pictures.rs`); the next drawn ahead in
  66–83 ms; a turn to it 3–46 ms (all on the Mac's simulator, not the device).

KCC's EPUB of the same pages, the same way: each page's picture now about the screen's size, so nearly whole, but the
text's margin still applies: the picture starts 60 px down (and, when narrower than the screen, 60 px in, not
centred), so a picture 1680 tall loses its bottom 60 px (3.6%); the black background fills the width under the top
margin's white strip. Turns 3 ms to a page drawn ahead (simulator).

## On the Kobo (Libra Colour, `v0.15.2-beta-dirty` from branch `exp/manga-cfa`)

KCC's 24-page sample, opened from SSH (`launch.sh BOOK`): the first page to the screen in 1147 ms (drawn in 943), the
next drawn ahead in 679 ms; the time is the JPEG's decoding (66–83 ms on the Mac's simulator). Text margin 40 here.

### The rainbow

The maintainer saw coloured fringes over the grey pages ("rainbow") while turning them: the Kaleido 3 screen's colour
filter over fine grey detail (screentone, hatching).

- **Not the driver's colour processing.** Each update is sent with no flags (the driver's standard,
  `HWTCON_FLAG_CFA_EINK_G1`). A switch for grey updates only (`SHAMSAINK_CFA` in `reader/device/screen.go`, a
  build for this test only, not kept; colour pictures, covers patched in and Kobo's own screen keep theirs) set to `skip`
  (`HWTCON_FLAG_CFA_SKIP`, 0x8000: no colour processing, black and white): the rainbow still there. The flags the
  reader sends are logged at its start (`screen: grey updates with flags ...`).
- **The picture's finest detail.** A test book (`rainbow-test.epub`): three pages heavy with screentone (9, 20, 30),
  each made grey and fitted to 1264×1680 four ways, labelled on the page: `a-original` (Lanczos, as most tools),
  `b-blur05` (then a Gaussian blur of 0.5 px), `c-blur08` (0.8 px), `d-triangle` (a resize that does not sharpen).
  With the standard processing (no flag): **`c-blur08` almost no rainbow** (the maintainer, 2026-12-08); the others
  showed it. With `skip` (logged: `flags 0x8000`): the same order, the rainbow fading from `a` to `c` and back on
  `d`, whose resize keeps more of the finest detail than `c`'s blur.

**Kobo's reader** (firmware 6, KCC's KEPUB of volume 1, imported over USB): the rainbow there too, about as strong as
`b-blur05` (the maintainer, 2026-12-08). Softened as `c-blur08`, ShamsaInk's manga would show less of it than Kobo's
own reader.

So a grey picture shown on the Libra Colour wants its finest detail softened (about 0.8 px at the screen's size) once
fitted, not the driver's flags; the Kindle (no colour filter) needs none.

## What was built (2026-12-08, the maintainer's yes)

Fixed-layout books shown page for page (`docs/DESIGN.md`, "Fixed-layout books"): each document laid out at its own
viewport's size, without our margins or text size, painted whole at the scale that fits the screen, centred, white
around it; element and word boxes through the same scale. Of the two ways first weighed (every page through Blitz,
scaled; or a picture-only page drawn directly), the first: pictures are decoded at the size drawn anyway
(`pictures.rs`), so laying out a page of one picture costs little, and pages with live text come with it. On the Libra
Colour the pictures are softened by 0.8 px once scaled; the flag switch (`SHAMSAINK_CFA`) was dropped, as it changed
nothing.

The blur's cost, KCC's volume on the Kobo, the next page drawn ahead:

| | ms |
|---|---|
| not softened | 870–890 |
| softened, four channels, down the columns one pixel at a time (7 weights) | 1170–1480 |
| softened, one channel for a grey picture | ~1080 |
| softened, one channel, whole rows at a time (5 weights: past 2.5 sigma a weight is under a thousandth) | 835–906 |

So the softening costs nothing measurable; the rest is the JPEG's decoding. A turn to a page drawn ahead: ~100 ms.

The unscaled volume (our `pack_fxl.py`, 1414×2000 JPEGs, 354 MB) on the Kobo: the first page in 2.4 s, the next drawn
ahead in 1.40–1.47 s (a JPEG this size is decoded whole: half its size would be under the 0.84 it is drawn at), a turn
to it 63–65 ms; every page whole, centred, 38 px of white each side.

Our own test book `fixed-basics` (four PNG pages, 1200×1696) and its scenario `fixed-layout`: the simulator's and the
Kobo's pages byte for byte the same; on the Kindle the screentone stays sharp (4 greys in it; 25 on the Kobo, 189–250).
On the Kobo its PNG pages take 1–1.4 s to draw ahead; in one of two runs a tap on the dock's Contents, made meanwhile,
turned the page instead (`ROADMAP.md`, "Later").

## Real fixed-layout books (2026-12-08)

Everything above was made by us (KCC, `pack_fxl.py`, `fixed-basics`). Six of IDPF's epub3-samples (release 20230704,
the standard's own examples; downloaded for the test, not kept in the repository), in the simulator first:

| Book | Made as | Before | After |
|---|---|---|---|
| *Haruko*, a Japanese manga | an HTML page each, one `<img>` | right | right |
| *Page Blanche*, a French comic | HTML pages, the picture placed by CSS | right (its two blank pages are blank in the book) | right |
| *Haruko* again | its JPEGs straight in the spine, no HTML | each page the JPEG's bytes as text | right, as the HTML version |
| *svg-in-spine*, origami | SVG files straight in the spine, vector and JPEGs placed by `<image>` | blank | right, a photo across two pages included |
| *Sous le vent*, a French comic | HTML pages of inline SVG: a JPEG by `<image>`, or `<text>` in the book's fonts | blank | comic pages right; text pages still blank |
| *The Voyage of Life*, paintings | a reflowable book with four pages fixed (`rendition:layout` per item) | reflowed | reflowed (later) |

Three causes, two fixed:
- **A picture or SVG in the spine:** the engine reads only HTML. The reader now gives it a page of its own for each
  (`reader/bookpicture.go`; `DESIGN.md`, "Fixed-layout books").
- **SVG not drawn at all:** Blitz's `svg` feature had been off since experiment 04, for the binary's size. On: the
  Kobo's binary 29,082,084 → 30,660,876 bytes (+1.58 MB, +5.4%), 20 crates more (usvg, anyrender_svg, roxmltree,
  fontdb, ...), all MIT / Apache-2.0 or BSD. A picture inside an SVG still came out blank: our `blitz-lazy-images.patch`
  keeps a picture as its file, where Blitz's SVG code expects pixels; `blitz-svg-pictures.patch` (~15 lines) hands
  usvg the file as it is.
- **Text inside an SVG** (left): usvg looks fonts up in its own list, empty in our build (no system fonts), so
  *Sous le vent*'s title pages are blank. To give it our fallback fonts and a book's `@font-face` ones: a fifth patch.

On the Kobo (a page drawn ahead; a turn to it):

| | drawn ahead | turn |
|---|---|---|
| *svg-in-spine*: vector pages | 94–108 ms | 75–111 ms |
| *svg-in-spine*: pages with JPEGs inside the SVG | 444–613 ms | 31–77 ms |
| *Sous le vent*: a comic page (one JPEG inside inline SVG) | ~290 ms | 30–113 ms |
| *Haruko*, JPEGs straight in the spine (600×837) | 534–824 ms | 35–85 ms |

`fixed-basics` gained page 5 (a PNG straight in the spine) and page 6 (an SVG in the spine, page 4's picture inside
it). On the Kobo page 5 is the simulator's byte for byte; page 6 differs by one grey level in a few pixels (rounding
on 32-bit ARM), kept as the Kobo's own reference. The Kindle: not yet run (asleep).

### Enlarged pages looked blurred

*Haruko*'s pages are 600×837, shown at 1204×1680 on the Kobo (2.0×): its lettering looked blurred. Two causes: the
softening (0.8 px) was applied to the picture before it was enlarged, so it came out 1.7 px on the screen; and the
enlarging was bilinear. A test book of five versions of one page, each drawn at the screen's size (the scratch
`upscale-test.epub`, not kept), compared on the Kobo:

| | Page | By eye |
|---|---|---|
| A | bilinear (the SVG form then) | soft |
| B | bicubic | sharp |
| C | Lanczos | sharp, about as B |
| D | softened 0.8 px, then enlarged bilinear (the HTML form then) | the softest |
| E | bicubic, then softened 0.8 px on the screen | between B and A |

The maintainer chose B. Built: bicubic for a picture enlarged in a fixed-layout book (both devices; reflowable books
and the reader's screens unchanged, `TestPanels` and the ui tests identical), the softening measured on the screen (an
enlarged picture blurred by 0.8 over its scale), and a picture inside an SVG softened as well (it was not: an EBPAJ
book, a JPEG in inline SVG on each page, would have shown more rainbow). `TestFixedLayoutSoftenEnlarged` checks both
forms of a page alike. `fixed-basics`' page 6 changed (its picture now softened) and was saved again on both the
simulator and the Kobo; pages 1–5 unchanged. The maintainer looked at the EBPAJ *Haruko* on the Kobo: good.

Left for later (`ROADMAP.md`, "Later"): colour pages, faster pictures (zune-jpeg), the lost tap, two pages side by
side, a panel zoomed. Kobo's reader on the same book: it fills the screen but sometimes stretches a page out of shape;
ours keeps the proportions.
