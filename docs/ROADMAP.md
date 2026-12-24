# ShamsaInk roadmap

What isn't built yet, in order of priority, and why: a plan, not a promise, with no dates. What is built is in
[DESIGN.md](DESIGN.md), [the design system](design/README.md), [TESTING.md](TESTING.md) and [devices/](devices/);
what each release brought, in [CHANGELOG.md](../CHANGELOG.md). An item leaves this file once done and tried on a
device, its design moving to those files. Nothing is built before the maintainer says yes.

The sections follow FarsiEPUB's projects: Vision · Where it stands · Now · Next · Later · Open decisions. The order of
work across them is set by [FarsiEPUB](https://farsiepub.org); this file follows it.

## 1. Vision
An EPUB reader for e-ink devices, for right-to-left languages, English and many others: Farsi first, Arabic, Urdu
and Hebrew set right to left properly, and narrated books read along word by word.

## 2. Where it stands
- In beta since 11 November 2026 (0.22.2-beta the latest; from 0.23.0 versions drop "-beta"): one command over USB
  installs, upgrades or removes it ([the README](../README.md), [devices/install.md](devices/install.md)); it updates
  itself over Wi-Fi.
- Runs on the **Kobo Libra Colour** (firmware 5 or newer, 6.0 tried), the primary device, and a jailbroken **Kindle
  Paperwhite** (11th generation, firmware 5.19.2), taking over the screen while it runs.
- Opens an EPUB as it is, with real CSS, right-to-left text and Farsi shaping, at the speed of KOReader's engine, as a
  single static binary (experiments 01–25, `experiments/README.md`).
- A library of covers, catalogues over Wi-Fi (FarsiEPUB's built in), fixed-layout and colour pages, highlights, a
  word's meaning, footnotes in place, the dock in the book's language, the light, dark mode, sleep screens.
- On the Kobo, read-along over Bluetooth headphones, each word marked as it is spoken, at a speed of your choice
  (experimental).

## 3. Now
**Decided 2026-11-19 (the maintainer): the reader over Wi-Fi**, so testers get every later feature and fix
without a computer. Done: Wi-Fi on demand, updates over Wi-Fi, OPDS. Left, in order:
1. The keyboard designed once, its digit layout built first for Get a book (stage 7)
2. Its English and Farsi layouts (stage 7)

**Daily use on the Kobo** (stage 5) carries on alongside, done when ShamsaInk is the reader picked for Farsi books.
Then stage 6, the rest of 7, 8, and 9.

**Why this order.** Daily use decides what the reader needs, so what blocks a week of reading comes first. The
keyboard is designed once so Get a book's digits are not thrown away. The layout comes before the rest of the library
because every new screen is built from its layers and components. Read-along waits for steady daily reading; on the
Kindle it waits for its own player.

## 4. Next
Stages 0–4 are done (proof of concept, refresh, a reader inside KOReader, the Kobo's own host, the reader's code).

**5. Daily use on the Kobo** (alongside "Now")
- A night asleep on battery; sleep while plugged in (awake behind the sleep screen; built, to try)
- A week or two of reading: whatever hurts, the battery against KOReader's, memory over days (0.1–0.2 MB more per
  book, experiment 09, cause not found), dark mode judged in use
- The first page from the cache faster (*Buried Alive*, 98 MB: 3.1–3.6 s; where it goes measured first)
- The second core on while read-aloud plays (its log shows late chunks with one core); on the Kindle, where it does
  nothing today, tried
- The watchdog's rest (`DESIGN.md`, "Keeping the reader alive"): the quiet tests (idle, sleep and wake, a narration,
  the library list), the reboot fallback tried, a heartbeat in the library's first scan, its battery cost, the test
  pause removed. Later: a hold to quit, a Power panel (Back to Kobo, Restart, Power off)
- A failsafe: a crash or hang returns to the device's own interface, checked by killing it in every state (a book
  open, asleep, narrating)
- Holds choosing words only on the text, not in the margins
- **Bookmarks** (2026-12-20, the maintainer): a tap on the top corner on the side the pages turn from, a ribbon there,
  listed in Contents; kept by ID with the place (`DOC AT SHARE`, so a new edition keeps them)

**Over Wi-Fi, what is left**
- The launcher's row (mark and name) read from `.adds/shamsaink/`, its built-in ones as fallback, so brand changes
  ride with the reader and the launcher changes only when Kobo's firmware forces it (then the reader places `Kobo.tgz`
  and says it takes effect after a restart); whether a firmware update removes the launcher from
  `/usr/local/Kobo/imageformats/`, tried
- The cache's format versioned, an old one dropped cleanly
- **Books from a phone or computer** (2026-12-20, the maintainer), the last thing needing USB: while Transfer is open
  (stopped on Done, sleep or a few idle minutes) the reader serves a small page on the local network to upload and
  remove books and download highlights and notes. To design first: pairing (a code on the screen, a QR code), plain
  HTTP or not, what is refused (EPUBs only, the library's folder only), the page itself (English, as the interface)

**6. The layout** (`design/system.html`)
- Layers: the page buffers hold the engine's pixels only, the clock and highlights over them
- A book's dock and panels in Arabic, Hebrew and Urdu words (in English today, laid out right to left): promised as
  "planned" on FarsiEPUB's ShamsaInk page (2026-11-12)
- The battery as a component of its own (the bar's template draws it today)
- The screens not built, each specified when built: the glance (a held margin), the word panel (a held word: meaning,
  four colours, a note, Listen from here; replaces the highlight's menu), listening and its paused player, Sound (the
  headphones), landscape (two pages), the keyboard
- **Highlights exported** (2026-12-20, the maintainer; no keyboard needed): a book's highlights as a Markdown file by
  chapter, each with its text and place, taken over USB or Wi-Fi; notes in it once there are notes
- Settings on a page of their own, in sections, if they outgrow a panel (about 570 px tall on the Kobo, 2026-11-22)
- Cosmetic: a highlight across a change of direction also shades part of the next word (`mixed`, chapter 1)

**7. A library**
- **OPDS, what is left** (`DESIGN.md`, "Books from catalogues"): groups, search and logins (with the keyboard); our
  own filters for a catalogue on one page (Wikisource's) if wanted; OPDS 2 after Readium's rework; one entry with
  several EPUBs checked against Gutenberg's and Standard Ebooks' feeds
- **The keyboard, designed once as one component** (step 1 of "Now"): its layouts, how taps reach it (Blitz's events,
  or `Panel.At` with big keys and the field redrawn from Go), the keys' sizes (`docs/design/TODO.md`); **its digit
  layout first**, for Get a book. Kobo's own keyboard can't be used: it is part of Nickel, stopped while we run
- **Get a book** from FarsiEPUB by code (2026-11-12): a visitor's converted book, no account. Send to ShamsaInk on the
  job page gives 8 digits (15 minutes, one use); Get a book in the library's menu takes them and makes one request
  (`GET /api/v1/codes/{code}/book`), the EPUB saved and opened. Refusals in plain words: expired, too many tries (wait
  an hour), shared too widely
- The keyboard's **English and Farsi layouts** (step 2 of "Now"): search, catalogues added on the device, maybe
  joining a Wi-Fi network
- **Search** (2026-12-20, the maintainer; with those layouts): the library by title, author and series; a book, with
  each result's chapter and the words around it. Farsi and Arabic matched as people type them: vowel marks and the
  tatweel ignored, ي/ی, ك/ک, ة/ه and alef's hamza forms as one, Persian and Arabic digits as Latin, the zero-width
  non-joiner ignored; Latin accents ignored
- **Notes on highlights** (2026-12-20, the maintainer; after those layouts): typed from the word panel, a field of the
  highlight, shown with it and in the export. Not handwriting: the Kindle takes no stylus, and handwriting can't be
  searched or exported as text
- **The library grouped** (2026-12-20, the maintainer): beside the filters, books by **Series** and by **Authors**, a
  group one tile of stacked covers that opens to its books. Series from EPUB 3 metadata (`belongs-to-collection`,
  `collection-type` series, `group-position`), else calibre's `calibre:series` and `calibre:series_index`. Authors by
  `file-as` where declared, else as written (a Persian surname is never guessed); a book of several authors under
  each. Titles and names in Persian order (پ چ ژ گ in their places). Collections of the reader's own: if readers ask
- **Import from KOReader** (2026-12-08; planned 2026-12-20, after notes): a reader moving over keeps each book's place,
  highlights and notes. KOReader's per-book Lua table (`metadata.epub.lua`) is in a `.sdr` beside the book, in
  `koreader/docsettings/` or under the file's hash: all three looked in. Its place (`last_xpointer`) and highlights
  (`annotations`; before 2024 `highlight` and `bookmarks`: crengine XPointers, text, note, date, colour) become ours;
  an XPointer names the spine item and element, so mostly a walk, else found by the highlight's text. A button in
  Settings, run once, saying what it found and couldn't place; KOReader's files only read. The Lua read by a small
  parser of ours or gopher-lua. To measure first: on a library read in KOReader, how many land on the same words.
  Kobo's reader (`KoboReader.sqlite`) after, if readers ask

**8. Read-along on the Kobo** (experimental; `DESIGN.md`, section 4)
- An hour with no drop-outs or drift, Nickel stopped
- Listening's rest (`reader/design/spec/screens/listening.yaml`): a touch lock; battery use per hour from the usage
  log
- `lead_ms` tuned by ear (250 by default); a page the narration turns counted for "Clean every N" (built, to try)
- A narrated book anyone can try: our own public-domain text with a voice and its SMIL (the tests' book has a tone)
- Headphones tried, a short list in the release notes; also there, what isn't supported yet: Opus, clips without
  `clipEnd`, text-to-speech

**9. The Kindle** (in the releases since 2026-11-07)
- A week of daily reading, as on the Kobo: sleep and wake, a night on battery, back to the Kindle's home screen on a
  crash (the launcher's watchdog), checked by killing it with a book open and asleep
- `devices/kindle/` checked: the jailbreak it needs (not ours to give), firmware tried, its limits
- Listen: first a notice that it isn't there yet, then read-along. Under the Kindle's own software its Bluetooth
  (`acsbtfd`) drops headphones after 20 minutes. The route that avoids this is **proven** (ShamsaOS 10, 2026-11-10):
  ShamsaOS's own Bluetooth stack (Bumble) and player `btplayer` played 40 minutes unbroken. Left, in order (ShamsaOS
  10's NOTES.md, "Not yet shown"):
  - **The reader's sound to `btplayer`** (S16LE 48 kHz stereo as `reader/booksink.go` writes it, SBC via `libsbc`;
    pipe or socket to design), ShamsaOS's experiment 12
  - Connect counted only once `btplayer` streams; sleep during narration tried; hours of streaming, the battery
    against stock; Amazon's chip set-up commands (captured in ShamsaOS 08) sent
  - Its size: Bumble's image is 26 MB against the package's ~12.7 MB. Options: a "Kindle sound" add-on downloaded on
    first Listen, or a second Kindle package with sound (~40 MB) over USB (the maintainer, 2026-12-03: to consider
    first); the image trimmed; Go in place of Bumble only if read-along there proves popular. Licences (Bumble
    Apache-2.0, Python PSF, `libsbc` LGPL-2.1) to `reader/scripts/licenses.sh` when shipped
  - Fallback under the Kindle's own software: reconnect on purpose at a paragraph break before 20 minutes
- `install.ps1` for Windows: written and checked in PowerShell 7 against made-up drives (2026-12-23); to try on a
  Windows PC with the Kobo and the Kindle plugged in (`devices/install.md`, "Not yet tried on a Windows PC")

**Alongside**
- End-to-end tests (`TESTING.md`, `e2e/README.md`): controls' effects in the spec, scenarios moved to it; scenarios
  for read-aloud and sleep; page buttons in the harness; the Kindle
- Upstream, any time, the maintainer posting ("Upstream", below)

### Left from the first public release (0.1.0-beta)
- A history audit (the repository went public without one): no book, book text, drawn page, key, IP or hostname in
  git history
- What stays public of `CLAUDE.md`, the experiments' notes and `docs/`, the rest trimmed or moved out
- Release notes gathered: known limits per device and how to report a problem

### Toward 1.0
- Stages 5 to 9, "Over Wi-Fi" and Alongside done, and the dictionaries below
- Voice timing: each pair of headphones has its own delay (0.1–0.3 s): a stepper in the Listen tab, 50 ms steps,
  remembered per Bluetooth address
- Read-along smoother: more headphones, the player's screens
- Listen without read-along, like an audiobook (2026-11-09): no underline or page turns, the screen asleep
- Dictionaries, what is left (`DESIGN.md`, "A word's meaning"): a word's own `lang` before the book's; across
  languages (fa→en, later); a fuller Persian–Persian dictionary (SoheilDict's; Dehkhoda, Amid, Vajehyab and Abadis
  only if their owners agree in writing; Moein public domain in Iran); a gloss of old words for FarsiEPUB's classics;
  "Get a dictionary" from a word not found
- Tested beyond our books: Farsi and English, a picture-heavy book, a scan; a scenario per feature
- A month of daily use without a crash or a wrong page, memory flat
- More devices, each a tested line in the notes; read-along on the Kindle
- A user guide on FarsiEPUB's ShamsaInk page; the tag `v1.0`

## 5. Later
### Ideas, not yet planned
- Smarter flashes: only when the ink changed enough for ghosting to show.
- You were here: on reopening or after a reflow, the word you were at underlined for a moment; the place kept by word,
  so it survives a change of text size.
- Reading synced between devices and FarsiEPUB's web reader, no account (2026-12-23, the maintainer): devices linked by
  a random code in a QR; places as [OPDS Progression 1.0](https://drafts.opds.io/opds-progression-1.0.html) (a draft),
  the reader asked before jumping. First measured: the same word found in Blitz and a browser; then a one-way QR to
  continue on the phone; then the linking. **Watching Thorium**
  ([#3920](https://github.com/edrlab/thorium-reader/issues/3920): built, not yet publicly tested on 2026-12-14): how it
  does across devices, and whether the draft settles.
- Time left at your pace; reading statistics (time and pages a day, per book), from the same page turns.
- A reading ruler: an underline moved line by line by the buttons (dense classical text, dyslexia).
- The light by a swipe along one edge; warmth that follows the time of day.
- Tighter justification (2026-12-20, measured against KOReader on the Kindle, same column, size and line spacing):
  our spaces only widen, KOReader's shrink to 75% to fit a word more, so our gaps are larger and more uneven (median /
  widest: *Buried Alive* 24/42 px against 20/31; *Olduz*, chapter 3, 25/46 against 19/31), with an occasional lone
  last word. A fix: Parley's line breaking letting spaces shrink a little, patched and offered upstream. With Kashida,
  below: both are about justified Persian lines.
- Kashida: Persian lines justified by stretching letters (whether Blitz can, to check first).
- More fonts (2026-11-21, the maintainer), chosen in the Text panel in place of the book's own. Sources: (a) more of
  our own, open-licensed, in the packages; (b) the device's own, read in place, never shipped (the Kindle's 109 in
  `/usr/java/lib/fonts`, Arabic-script ones included; the Kobo's to list); (c) the reader's own, from the folder each
  device has (`/mnt/us/fonts`, the Kobo's `fonts`). The engine registers a folder's fonts by family (today only Mono,
  Serif, Sans) and loads only the chosen one; pages and cache per font. To check: which draw Farsi right, and their
  licences.
- Other scripts (experiment 25). Right today: Latin, Greek, Cyrillic, Armenian, Georgian, Hebrew, the Arabic script.
  Indian scripts, Ethiopic, Chinese, Korean and Japanese need a font registered in every generic family (Hindi and
  Japanese tried right with Noto; the Kindle's folder already has most). Japanese also needs `<ruby>` and vertical
  text (Blitz lays out neither). Thai, Lao, Khmer and Burmese need line breaking by dictionary. `<ruby>` for any
  script: a fallback in the engine's styles first, a Blitz patch if books need it.
- Sizes from each device's ppi (2026-11-23, the maintainer): every screen is laid out in pixels for our two 300 ppi
  devices. On a larger screen (Sage, Elipsa) the library's 4 by 3 looks sparse; at lower ppi text grows. Millimetres
  instead, the library's columns as many as fit a cover ~25–30 mm wide. When such a device becomes a target.
- Manga and comics, after fixed-layout books (experiment 22; `DESIGN.md`, "Fixed-layout books"):
  - Faster pictures: a page takes ~0.85 s on the Kobo, nearly all JPEG decoding; zune-jpeg to measure; PNG pages too
  - A tap lost while a page is drawn ahead (once in two runs of `fixed-layout`): reproduced and explained before pages
    get faster and hide it
  - Text inside an SVG (blank today: usvg's font list is empty in our build): our fallback fonts and the book's
    `@font-face` given to it (a Blitz patch)
  - A Farsi picture book to try fixed layout on
  - Two pages side by side when turned, a panel zoomed, a page's own `rendition:layout`, the Text panel's settings
    hidden for such books

### Upstream
None is planned or proposed there yet; none is e-ink only.
- Blitz (roadmap #119, tracking #255, #259):
  - **Line culling** (`engine/patches/blitz-cull-lines.patch`, ~20 lines): a small PR; mention #1012 and #809
    (experiment 04)
  - **Pictures decoded when drawn** (`blitz-lazy-images.patch`, `pictures.rs`): an issue first, the design theirs;
    next to #1221, #896, #795, #286 (a scan's 76 MB, experiment 08). With it, `blitz-svg-pictures.patch`
  - **A right-to-left list's bullets on its right** (`blitz-rtl-markers.patch`): a small PR; `mixed`'s list page
  - **A span with its own direction isolated** (`blitz-bidi-isolate.patch`, 2026-12-20): Unicode's isolate controls
    around a `dir` or `<bdi>` span's text, until Blitz passes parlance's `BidiControl::Isolate` to Parley; a small PR
  - Paginated layout is in Blitz's backlog (#119): if it comes, ours could move into it
- Parley: our `parley-trailing-whitespace.patch` goes once a Blitz release uses Parley 0.14 (#1000), with its fetch
  and `Cargo.toml`'s `[patch.crates-io]`, `mixed`'s pages held unchanged
- go-text's justification fix
- The stray Wi-Fi loaders, to KOReader and Plato (`devices/kobo/README.md`)
- Readium: right-to-left for a book with no stated direction covers only `ar`, `fa`, `he` (Urdu, Pashto, Sindhi,
  Sorani, Uyghur, Yiddish, Dhivehi and Syriac open backwards); better by script (`-Arab`, `-Hebr`). An issue on
  readium-css first. Ours: `readsRTL` in `reader/lang.go` (experiment 15)

## 6. Open decisions
- **Updates over Wi-Fi, details** (2026-11-20): a "Checking…" screen while Wi-Fi connects; a Go back in Settings
  (`previous/` is kept after a good update for it); immutable releases on GitHub; the update scenario on the
  simulator and CI.
- **All Rust, without go-toolkit** (2026-10-26). For: Rust alone starts in 60–70 ms cold against Go's ~480; ~13 MB
  against 21; one toolchain; symphonia decodes MP3 14× faster than go-mp3 on the Kindle. Against: go-toolkit is the
  existing tool (contents, locators, obfuscated fonts, direction, SMIL); Rust has no Readium. First: where the 480 ms
  goes, and go-toolkit's part checked against Rust's EPUB crates.
- **Pages of *Give My Regards to Black Jack* in the repository?** (2026-12-08) Its author lets anyone copy and publish
  it (<https://densho810.com/free/>) with its title and author shown and each use reported by e-mail within a month;
  never the pages quoting JASRAC-managed lyrics. Only our own `fixed-basics` is committed today.
