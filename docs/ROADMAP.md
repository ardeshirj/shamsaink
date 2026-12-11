# ShamsaInk roadmap

This file holds what isn't built yet, in order of priority, and why; it is a plan, not a promise, and nothing here has
a date. What is built and why is in [DESIGN.md](DESIGN.md), [the design system](design/README.md),
[TESTING.md](TESTING.md) and [devices/](devices/); what each release brought, in [CHANGELOG.md](../CHANGELOG.md). An
item leaves this file once it is done and tried on a device, its design going to those files, so the two never
overlap. New work goes where it belongs as it is decided; nothing is built before the maintainer says yes.

The sections follow the pattern FarsiEPUB's projects share: Vision · Where it stands · Now · Next · Later · Open
decisions. The order of work across FarsiEPUB's projects is set by [FarsiEPUB](https://farsiepub.org), whose e-ink
reader this is; this file follows it.

## 1. Vision
ShamsaInk is an EPUB reader for e-ink devices, for right-to-left languages, English and many others: Farsi first,
Arabic, Urdu and Hebrew set right to left properly, and narrated books read along word by word.

## 2. Where it stands
- In beta since 11 November 2026 (the latest in [CHANGELOG.md](../CHANGELOG.md)): one command over USB installs,
  upgrades or removes it ([the README](../README.md), [devices/install.md](devices/install.md)); since 0.4.0-beta it
  updates itself over Wi-Fi.
- Works on the **Kobo Libra Colour** (firmware 6.0; 5 or newer), the primary device, as its own reader that takes over
  the screen while a book is open, and on a jailbroken **Kindle Paperwhite** (11th generation, firmware 5.19.2) the same
  way, started from the Kindle's own library.
- Opens an EPUB as it is, with real CSS, right-to-left text and Farsi shaping, at the speed of KOReader's engine, as a
  single static binary. Experiments 01–22 showed how (`experiments/README.md`).
- A library of covers, catalogues over Wi-Fi (FarsiEPUB's built in), right-to-left books in any language, fixed-layout
  and colour pages, highlights, a word's meaning, footnotes where you are, the dock in the book's language, the light,
  dark mode and sleep screens.
- Reads aloud over Bluetooth headphones on the Kobo, marking each word of a narrated book as it is spoken
  (experimental).

## 3. Now
**Decided 2026-11-19 (the maintainer): the reader over Wi-Fi, updates first**, so the beta testers get every later
feature and fix without a computer. Done: Wi-Fi on demand on both devices, updates over Wi-Fi, OPDS (`DESIGN.md`,
"Wi-Fi on demand", "Updates over Wi-Fi", "Books from catalogues"). Left, in order, not started:
1. The keyboard designed once, its digit layout built first for Get a book (stage 7)
2. Its English and Farsi layouts (stage 7)

**Daily use on the Kobo** (stage 5) carries on alongside, done when ShamsaInk is the reader picked for Farsi books.
Then stage 6, the rest of 7, 8, and the Kindle's (9).

### Why this order
Daily use decides what the reader needs before more is designed, so what blocks a week of reading comes first. The
keyboard is designed once so Get a book's digits are not thrown away. The layout comes before the rest of the library
because every new screen is built from its layers and components. Read-along waits for steady daily reading, its
sound running through the same session; on the Kindle it waits for its own player.

## 4. Next
### The stages
Stages 0–4 are done (the proof of concept, experiments 01–09; refresh, 10; a minimal reader inside KOReader, 11–12; the
Kobo's own host, 13; the reader's code). From stage 5 on, in order of priority, the keyboard first ("Now").

**5. Daily use on the Kobo** (alongside "Now")
- A night asleep on battery
- The Kobo's second core on while the reader is used (built 2026-11-22, `reader/device/cores.go`; to try on the
  Kindle, where it does nothing): off while we run, since Kobo's interface manages it and we stop that interface; now
  on at a touch, a page button or a wake, off 2 s after and before a suspend. `make perf` on the Kobo, the same build
  with `dev/one-core` and without: a turn 468 → 433 ms, an open 598 → 497, a reopen 738 → 658; the battery's draw the
  same (180 and 179 mA on average, the core on 21% of the run). Next, measured: on while read-aloud plays (its log shows
  late chunks with one core)
- Sleep while plugged in: awake behind the sleep screen, no suspend (built, to try)
- The first page from the cache faster (*Buried Alive*, 98 MB: 3.1–3.6 s; where it goes measured first)
- A week or two of reading: whatever hurts, the battery against KOReader's, memory over days (09: 0.1–0.2 MB more
  per book, cause not found); dark mode judged in use
- The watchdog's rest (`DESIGN.md`, "Keeping the reader alive"): the quiet tests (idle, sleep and wake, a narration,
  the library list), the reboot fallback tried, a heartbeat in the library's first scan, its battery cost, the test
  pause removed. Later: a hold to quit, a Power panel (Back to Kobo, Restart, Power off)
- A failsafe: a crash or hang gets the device back to its own interface on its own, checked by killing it in every
  state (a book open, asleep, narrating); the watchdog covers the hang
- Words chosen by accident: built (since 0.11.0-beta; a finger held still 0.6 s starts choosing words, lifted before
  1 s it was a tap after all; `device.QuickHold`), from the logs read 2026-12-03 (a hold under 1 s would have chosen
  words by accident about once in 160 page turns). Left: holds selecting only on the text, not in the margins

**Over Wi-Fi, what is left**
- The launcher's row from the reader's folder (an update still replaces the launcher's library when it differs,
  loaded when Nickel next starts): (a) the launcher (`reader/kobo/launcher/plugin.cpp`) reads its row's mark (a small
  PNG) and name from `.adds/shamsaink/`, its built-in ones as fallback, so brand changes ride with the reader; after
  that the launcher changes only when Kobo's firmware forces it, and then the reader places `Kobo.tgz` and says it
  takes effect after the Kobo restarts; (b) tried: whether a Kobo firmware update removes the launcher from
  `/usr/local/Kobo/imageformats/`
- The cache's format versioned, an old one dropped cleanly (an upgrade already keeps the user's data:
  `devices/install.md`)

**6. The layout** (`design/system.html`)
- Layers: the page buffers hold the engine's pixels only, the clock and highlights over them
- The interface's languages (since 0.13.0-beta): `walk-fa` run on the Kobo since (it passes on CI's simulator, and
  on the Kindle 2026-12-10 with 0.18.0)
- A book's dock and panels in Arabic, Hebrew and Urdu words (today in English, laid out right to left): promised as
  "planned" on FarsiEPUB's ShamsaInk page (2026-11-12)
- A book with no stated direction, read right to left (`ur-basics`, 2026-11-13: its pages turn right to left but its
  paragraphs are laid out left to right; `LANGUAGES.md`, "Known gaps"): the reader giving the engine `direction: rtl`
- A highlight across a change of direction (`mixed`, chapter 1, 2026-11-13): its band also shades part of "Prince"
  in the English title next to it; cosmetic, left for later
- Components: the battery as one of its own (drawn by the bar's template today; icon button, slider, tabs and list
  rows are built, `reader/design/spec/components/`)
- The screens not built, each specified when built: the glance (a held margin), the word panel (a held word:
  meaning, four colours, a note, Listen from here; replaces the highlight's menu), listening and its paused player,
  Sound (the headphones), landscape (two pages), the keyboard
- Settings on a page of their own, in sections, if the panels outgrow a panel (2026-11-22, the maintainer: each
  setting now has a grey line saying what it does, so Settings is about 570 px tall on the Kobo; to look at again as
  settings are added)

**7. A library** (its text rows are in the betas)
- **OPDS, what is left** (shipped since 0.6.0-beta; `DESIGN.md`, "Books from catalogues"): groups, search and logins
  (with the keyboard); our own filters for a catalogue whole on one page (Wikisource's) if wanted; OPDS 2 after
  Readium's rework; one entry with several EPUBs (one kept per device) checked against Gutenberg's and Standard Ebooks'
  real feeds
- **The keyboard, designed once as one component** (step 1 of "Now"): its layouts, how taps reach it (Blitz's
  events, or `Panel.At` with big keys and the field drawn again from Go at each key), the keys' sizes
  (`docs/design/TODO.md`, "The keyboard"); then **its digit layout built first**, for Get a book (not a separate keypad
  to throw away). Kobo's own keyboard can't be used: it is part of Nickel, which is stopped while we run (only our
  launcher, inside Nickel, could open one, and only before the reader starts), and the Kindle and PocketBook would need
  theirs too (2026-11-12)
- **Get a book** from FarsiEPUB by code (2026-11-12, with the keyboard's digit layout; FarsiEPUB's
  side): a visitor's converted book, no account. On the job page they press Send to ShamsaInk and
  get 8 digits, alive 15 minutes, one use; in the library's menu, Get a book, the digits on the keyboard, then one
  request (`GET /api/v1/codes/{code}/book`): the EPUB saved into the library and opened. Refusals in plain words:
  expired (press the button again), too many tries (wait an hour), shared too widely. Wi-Fi is "Over Wi-Fi"'s, the
  download into the library the OPDS work's
- The keyboard's **English and Farsi layouts** (step 2 of "Now"): the library's search, catalogues added on the device,
  maybe joining a Wi-Fi network without the device's settings

**8. Read-along on the Kobo** (experimental in the betas; how it plays: `DESIGN.md`, section 4, sound)
- The hour: no drop-outs or drift over an hour, Nickel stopped
- The screen and the narration together across the power button
- `lead_ms` tuned by ear (250 by default); a page the narration turns counted for "Clean every N" (built, to try)
- A narrated book anyone can try: our own public-domain text with a recorded or synthesised voice and its SMIL (the
  tests' narrated book has a tone, not a voice); FarsiEPUB's narrated books work as well
- Headphones tried: a short list, in the release notes
- Not there yet, said in the release notes: Opus, clips without `clipEnd`, text-to-speech, speed

**9. The Kindle** (in the betas since 2026-11-07, read-along on it after)
- A week of daily reading on it, as on the Kobo: sleep and wake, the battery over a night, a crash back to the
  Kindle's home screen on its own (the launcher's watchdog), checked by killing it with a book open and asleep
- Its notes in `devices/kindle/` checked: the jailbreak it needs (not ours to give), the firmware tried, its limits
  (no page buttons, no Listen, its own Dark Mode kept apart)
- Listen on the Kindle: a notice that it is not there yet (with the dialog component), then read-along. Its sound
  route (2026-11-19, with FarsiEPUB):
  - With Amazon's software running (today's beta), through a player of the Kindle's own (Amazon's `mplay`, experiment
    12): its Bluetooth service (`acsbtfd`) drops headphones 20 minutes after they connect, and the only workaround is
    ours to do: reconnect on purpose at a paragraph break shortly before 20 minutes (the timer counts from the
    connection), narration and the word clock paused a few seconds, and the same after an unexpected drop; measure a
    reconnect's time and whether every pair comes back (`devices/kindle/README.md`).
  - The route that removes the drop, **proven** (ShamsaOS 10, step 4, 2026-11-10): ShamsaOS's own Bluetooth stack
    (Bumble over `/dev/stpbt`, Amazon's `btmanagerd` and `acsbtfd` stopped) and its player `btplayer`: a narrated Farsi
    book 40 minutes unbroken, past the 20-minute mark; ShamsaOS's userspace settled for the Kindle the same day
    (OpenRC in our namespace, real suspend with our Bluetooth, back to stock with no reboot). The Kobo unchanged:
    firmware 6's own BlueZ and PulseAudio. Left, in order (ShamsaOS 10's NOTES.md, "Not yet shown"):
    - **The reader's sound to `btplayer`**, the one piece missing for Listen on the Kindle, and ShamsaInk's: S16LE
      48 kHz stereo, as `reader/booksink.go` writes it, SBC through `libsbc` since Bumble has no encoder; how it is handed
      over (a pipe, a socket) to design. Its plan to write first: ShamsaOS's next experiment (12; its empty
      `11-kindle-narration/` dropped and 11 given to Kobo firmware 6, 2026-11-22).
    - Connect counts only once `btplayer` streams, as on the Kobo since 2026-11-22 (`docs/devices/kobo/README.md`,
      "Headphones also connected to a phone"): headphones held by a phone refused ShamsaOS 10's first try too.
    - Sleep during narration: the player re-arms powerd's timeout each minute (the power button still sleeps),
      fixed 2026-11-10, not yet tried: 15 min untouched past the timeout, then the power button, narration back on
      wake.
    - Long runs: hours streaming, the battery against stock.
    - Amazon's chip set-up (address, radio, TX power, Wi-Fi coexistence) sent by our stack: the commands captured
      (ShamsaOS 08), not sent yet; range and Wi-Fi may suffer without them.
  - Its size: Bumble's image is 26 MB compressed (Alpine, Python 3.12, cryptography, Bumble), ~3× the Kindle package's
    ~12.7 MB; Python's memory not measured. In order: (a) an optional "Kindle sound" add-on, offered the first time
    Listen is tapped, downloaded and signature-checked over Wi-Fi like updates (so after "Over Wi-Fi" and the Kindle's
    Wi-Fi), the package staying ~12.7 MB. To consider (the maintainer, 2026-12-03): a separate release artifact
    instead or first, a Kindle package with sound beside the plain one (about 40 MB against ~12.7), installed over
    USB like the plain one: readers who want read-along take it, the rest keep the small one, and it needs no Wi-Fi,
    so it could come before the Kindle's; (b) the image trimmed to what Bumble imports, measured; (c) only if read-along
    on the Kindle proves popular, the part needed rewritten in Go inside the reader (A2DP over AVDTP and L2CAP; no Go
    library for classic Bluetooth audio known). Licences to the packages' third-party list (`reader/scripts/licenses.sh`) when shipped: Bumble
    Apache-2.0, Python PSF, `libsbc` LGPL-2.1 as a separate library
- `install.ps1` for Windows, once it can be tried there

**Learn to read Farsi** (decided 2026-12-10, the maintainer): a graded series of plain EPUB 3 books for people who know
no Farsi, made in FarsiEPUB (its `learn/`; its roadmap holds the series' plan: levels, the books' two templates, the
word list, narration). ShamsaInk's part:
- Measured 2026-12-10 (experiment 25): the vowel marks and a letter's four forms draw right; **`<ruby>` is not laid
  out** (the reading drawn inline after its word): a ruby patch for Blitz to size first (FarsiEPUB told). Left, on the
  Kobo: a single letter tapped reliably; the word timings exact enough for one word underlined at a time
- One tiny lesson of our own text in `e2e/books/` for the tests, as `fa-basics`
- The reader's side, built from what a book holds (no scripts in the book; Blitz has no JavaScript engine): a tapped
  word's sound in Latin letters and its meaning (the book's glossary or SoheilDict), kept for review; "tap the letter
  you hear" after a lesson (a sound, four letters, no timer, one refresh a tap); review on later days, each word a gap
  in its own sentence, spaced out, so every narrated book gains it
- Progress kept by the reader, not in the book (a changed EPUB would be a new edition by its hash, and a copy given
  away would carry it): by the book's ID, as `places/` and `highlights/`, the lessons finished and the games' answers;
  one review list across all books; the levels finished, from those and the series (`belongs-to-collection`,
  `group-position`); carried to another device by copying the folder over USB

**Alongside**
- End-to-end tests (`TESTING.md`, `e2e/README.md`; on CI):
  - Controls' effects in the spec (`emits:`, `press:`, `undo:` started 2026-11-06), scenarios moved to it
  - Scenarios for read aloud and sleep; page-button presses in the harness; the Kindle
- Upstream (any time; the maintainer posts; "Upstream to Blitz" below):
  - go-text's justification fix
  - Blitz: line culling; pictures sized from their headers and decoded when drawn; a right-to-left list's bullets on
    its right (`blitz-rtl-markers.patch`, 2026-11-13)
  - Parley: linebender/parley#907 (a line's trailing space at its end, Unicode's rule L1), carried as
    `engine/patches/parley-trailing-whitespace.patch` since 2026-11-13; upstream since Parley 0.14 (#1000, in place of
    #907). We follow Blitz's releases (v0.3.0-beta.6 since 2026-12-03, on Parley 0.13): once a Blitz release uses
    Parley 0.14, the patch, its fetch and `Cargo.toml`'s `[patch.crates-io]` go, and `mixed`'s pages are held unchanged
  - The stray Wi-Fi loaders, to KOReader and Plato (`devices/kobo/README.md`)
  - Right-to-left languages for a book with no stated direction, to Readium (an issue on readium-css first, its
    "missing page-progression-direction" rule, then the toolkits): only `ar`, `fa`, `he` now, so Urdu, Pashto, Sindhi,
    Sorani, Uyghur, Yiddish, Dhivehi and Syriac open backwards; better, the tag's script (`-Arab`, `-Hebr`). Ours:
    `readsRTL` in `reader/lang.go` (experiment 15)

### Left from the first beta's list
- History audit (the repository went public without one on record): no book, book text, drawn page, key, IP or
  hostname anywhere in git history
- What stays public of `CLAUDE.md`, the experiments' notes and `docs/`: decided, the rest trimmed or moved out
- Release notes gathered: the known limits (the devices and their firmware, read-along's headphones, the Kobo's
  bugs, no Listen on the Kindle) from `devices/README.md` and each device's README, and how to report a problem

### Toward 1.0
- The stages above finished (5 to 9, "Over Wi-Fi", Alongside), the dictionary below
- Voice timing: every pair of headphones has its own delay (Bluetooth: 0.1–0.3 s) nothing on our side can measure;
  a stepper in the Listen tab, 50 ms steps, heard at once, remembered per Bluetooth address
- Listen controls: volume (a gain in `sinkFormat`, a slider) and speed (a pitch-preserving stretch such as WSOLA,
  pure Go, the cues' times scaled; the Kobo's CPU measured first)
- Read-along smoother: more headphones, the player's screens (listening, paused)
- Listen without read-along, like an audiobook (2026-11-09): no underline or page turns, the screen asleep, the
  place kept by the voice
- Dictionaries, what is left (done and on both devices since 0.14.0-beta: docs/DESIGN.md, "A word's meaning"):
  a word's own `lang` (an element's) before the book's; across languages (fa→en, 2026-12-07: later); a fuller
  Persian–Persian dictionary (SoheilDict's: the Persian Wiktionary misses common words; Dehkhoda, Amid, Vajehyab and
  Abadis are not openly licensed, not offered unless their owners agree in writing; a third of the Wiktionary's
  entries are Moein's, public domain in Iran by Wikisource's reading); a gloss of old Farsi words for FarsiEPUB's
  classics (Golestan: 77% of its distinct words found); "Get a dictionary" from the menu of a word not found
- Tested on more than ours: Farsi and English, a picture-heavy book and a scan; a scenario for each feature
- A month of daily use without a crash or a wrong page, memory flat over days
- More devices: another Kobo model or firmware, read-along on the Kindle; each a tested line in the notes
- A user guide on FarsiEPUB's ShamsaInk page
- The tag `v1.0`

## 5. Later
### Ideas, not yet planned
- Smarter flashes: flashing the screen only when the ink changed enough for ghosting to show, not every few pages.
- You were here: on reopening or after a reflow, the word you were at underlined for a moment; your place remembered by
  word, so it survives a change of text size.
- Time left at your pace, learnt from your page turns in this book.
- A reading ruler: an underline moved line by line by the buttons (dense classical text, dyslexia).
- The light by a swipe along one edge; warmth that follows the time of day.
- Kashida: Persian lines justified by stretching letters instead of spaces (whether Blitz can, to check first).
- More fonts (2026-11-21, the maintainer): a font chosen in the Text panel, in place of the book's own, as other readers
  offer. Today a book's own CSS fonts are used, ours (`reader/fonts/README.md`) filling in. Three sources, each a
  choice: (a) more fonts of our own, open-licensed and in the packages (Farsi and Latin, a serif and a sans each); (b)
  the device's own, read where they are and never copied or shipped: the Kindle has 109 files, 130 MB, in
  `/usr/java/lib/fonts` (Bookerly, Amazon Ember, Caecilia, Baskerville, Palatino, Futura, Helvetica, OpenDyslexic, and
  for the Arabic script Noto Naskh, Diwan Muna, Sakkal Kitab), the Kobo's to list; (c) the reader's own fonts, from the
  folder each device already has for them (the Kindle's `/mnt/us/fonts`; the Kobo's `fonts` on its drive). The
  engine's side: a folder's fonts registered by family (today only Mono, Serif, Sans by file name,
  `fallback_fonts`), only the chosen family loaded (memory), the book's body given it, pages and the cache per font.
  Which device fonts draw Farsi right (joining, Persian digits and letters such as پ چ ژ گ) to check, and whether
  their licences allow use in place.
- Other scripts (measured 2026-12-10, experiment 25). Drawn right today: Latin (Vietnamese included), Greek,
  Cyrillic, Armenian, Georgian, Hebrew, the Arabic script. Not supported, and what each lacks:
  - **Indian scripts, Ethiopic, Chinese, Korean:** a font, and a small change of ours: a script's font registered in
    every generic family (`fallback_fonts`, as Hebrew's and Arabic's are). Tried with Noto: Hindi and Japanese right.
  - **Japanese:** the same; `<ruby>` (below); vertical text (`writing-mode: vertical-rl`), which Blitz doesn't lay
    out: an issue on Blitz, ours only if readers ask.
  - **Thai, Lao, Khmer, Burmese:** a font, and engine work for their line breaks (a dictionary; Thai runs off the
    page today, a font or not).

  Fonts without a bigger package: the device's own folder ("More fonts", (b)); the Kindle's already has Noto for
  Devanagari, Bengali, Tamil, Telugu, Gujarati, Kannada, Malayalam, and Korean, Chinese and Japanese fonts (no Thai,
  Khmer or Burmese); the Kobo's to list.
- An interface adapting to the screen's size (2026-11-23, the maintainer): today every screen is laid out in pixels
  for the two devices we support (both 300 ppi, within 2% of each other in size): the library 3 tiles by 2 whatever
  the screen, margins, gaps and text fixed in px. On a smaller screen (a Kobo Clara, 1072×1448: covers ~25 mm wide)
  it still works; on a larger one (Sage, Elipsa: 1440×1920, 1404×1872) six books look sparse and 4 by 3 would fit,
  and at a lower ppi the text comes out larger. The idea: sizes in millimetres from each device's ppi (in
  `reader/device/`), the library's columns and rows as many as fit with a cover at least ~25–30 mm wide, and the
  other screens (panels, dock, bars) checked the same way. When a larger or lower-ppi device becomes a target.
- Import from KOReader (2026-12-08, the maintainer): a reader moving over keeps each book's place and highlights.
  KOReader keeps them per book in a Lua table (`metadata.epub.lua`), in a `.sdr` folder beside the book, in
  `koreader/docsettings/` or under a hash of the file (`hashdocsettings`), whichever its setting says: all three to
  look in. Its place (`last_xpointer`, `percent_finished`) and highlights (`annotations`, or `highlight` and
  `bookmarks` before 2024: `pos0`/`pos1` as crengine XPointers, the text, a note, the date, the colour) become ours
  (`DOC AT SHARE`, a highlight's `from`/`to` in its document's text): an XPointer names the spine item and the element,
  so mostly a walk; where it fails, found by the highlight's text, as `unplaced.json` needs anyway. Notes wait for
  notes in ShamsaInk (DESIGN.md, "The library's books"). Where: a button in Settings, run once, saying what it found
  and what it couldn't place; KOReader's files only read, never changed. Reading the Lua: a table literal, so a small
  reader of our own or gopher-lua (existing tools first). To measure first: on a library read in KOReader on the Kobo,
  how many places and highlights land on the same words. The same for Kobo's reader (`KoboReader.sqlite`, its
  `Bookmark` rows) after, if readers ask.
- Manga and comics, after fixed-layout books (2026-12-08, experiment 22; `DESIGN.md`, "Fixed-layout books"):
  - **Faster pictures:** a page is ready in ~0.85 s on the Kobo, nearly all of it the JPEG's decoding (jpeg-decoder,
    no SIMD on ARM): zune-jpeg, already a dependency, to measure; and PNG pages (1–1.4 s, our `fixed-basics`).
  - **A tap lost while a page is drawn ahead** (once in two runs of `fixed-layout` on the Kobo): the dock's Contents
    tapped while the next page was being drawn (1–1.4 s for its PNG) turned the page instead; to reproduce and explain
    before the pages are made faster, which would hide it.
  - **Text inside an SVG** (*Sous le vent*, IDPF's epub3-samples: its title pages are SVG `<text>` in the book's own
    fonts, blank here): usvg looks fonts up in a list of its own, empty in our build; to give it our fallback fonts and
    a book's `@font-face` ones (a fifth Blitz patch), and its timing on the Kobo.
  - **A Farsi picture book** to try fixed layout on: children's books are a likely way Farsi readers meet it.
  - Two pages side by side with the device turned (`page-spread-left`/`-right`), a panel zoomed, a page's own
    `rendition:layout` (IDPF's *The Voyage of Life*: a reflowable book with four fixed pages, shown reflowed), the Text
    panel's settings hidden for such a book.

### Upstream to Blitz (2026-10-29)
None of these is planned or proposed there (roadmap #119, tracking #255 and #259), and neither is e-ink only.
- **Line culling** (`engine/patches/blitz-cull-lines.patch`, ~20 lines): a small PR. Blitz skips whole elements off the
  screen; ours skips a paragraph's lines off it. Mention #1012 (culling cuts descenders; ours keeps a line's height of
  slack: see first whether Parley gives a line's ink bounds) and #809. Numbers: 04's NOTES.md.
- **Pictures decoded when drawn** (`blitz-lazy-images.patch`, our `pictures.rs`): an issue first, the design theirs
  (decoding in blitz-paint or anyrender, a bounded cache). Next to #1221, #896, #795, #286. Numbers: a scan's 76 MB (08).
- **A right-to-left list's bullets on its right** (`blitz-rtl-markers.patch`, 2026-11-13, a few lines in blitz-paint's
  `draw_marker`): a small PR; still so on Blitz's main. `mixed`'s list page shows it.
- **Pictures inside an SVG** (`blitz-svg-pictures.patch`, 2026-12-08, ~15 lines in blitz-dom's `svg_image_kind`): only
  needed with pictures left undecoded, so it goes with that one.
- Paginated layout is in Blitz's backlog (#119): if it comes, ours could move into Blitz.

## 6. Open decisions
- **Updates over Wi-Fi, the details left** (2026-11-20): a "Checking…" screen while Wi-Fi connects and the check runs
  (now nothing shows for those few seconds); whether `previous/` stays after a good update (it does, for a later "go
  back" in Settings); immutable releases on GitHub (the maintainer's setting); the update scenario on the simulator too,
  on CI (a local server, and the launcher's restart loop in a script the simulator shares).
- **All Rust, without go-toolkit** (raised 2026-10-26). For: the Go reader starts in ~480 ms cold, 110 warm, against
  60–70 and 20 for Rust alone; 21 MB against ~13; one toolchain instead of Rust, Go, cgo and zig; symphonia decodes MP3
  70× real time on the Kindle, go-mp3 5× (12). Against: go-toolkit is the existing tool (contents, page lists,
  locators, obfuscated fonts, direction, SMIL) and Rust has no Readium. First: where the 480 ms goes, and go-toolkit's
  part checked against Rust's EPUB crates, SMIL first.
- **Pages of *Give My Regards to Black Jack* in the repository?** (2026-12-08) Its author lets anyone copy and publish it
  (<https://densho810.com/free/>), so unlike other books its pages could be committed (references, the README), with
  its title and author shown as the author asks and each published use reported by e-mail within a month; some pages quote
  lyrics managed by JASRAC (experiment 22's notes), never those. Today only our own `fixed-basics` is committed.
