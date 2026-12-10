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
- In beta since 11 November 2026 (`v0.3.6-beta` the latest): one command over USB installs, upgrades or removes it
  ([the README](../README.md), [devices/install.md](devices/install.md)).
- Works on the **Kobo Libra Colour** (firmware 6.0; 5 or newer), the primary device, as its own reader that takes over
  the screen while a book is open, and on a jailbroken **Kindle Paperwhite** (11th generation, firmware 5.19.2) the same
  way, started from the Kindle's own library.
- Opens an EPUB as it is, with real CSS, right-to-left text and Farsi shaping, at the speed of KOReader's engine, as a
  single static binary. Experiments 01–15 showed how (`experiments/README.md`).
- A library of books, page turns by touch or by the Kobo's page buttons, contents, highlights, text size, the light
  and its warmth, a dark mode, sleep and wake, sleep screens, and an interface in English or in Farsi.
- Reads aloud over Bluetooth headphones on the Kobo, marking each word of a narrated book as it is spoken
  (experimental).

## 3. Now
**Decided 2026-11-19 (the maintainer): the reader over Wi-Fi, updates first**, so the beta testers get every later
feature and fix without a computer. In this order:
1. Wi-Fi on demand on the Kobo, the crash on opening after a long sleep (stage 5) fixed first: done 2026-11-20
   (`DESIGN.md`, "Wi-Fi on demand"; the crash was a double tap, `devices/kobo/README.md`)
2. Updates installed over Wi-Fi: done 2026-11-20 (`DESIGN.md`, "Updates over Wi-Fi"): v0.4.0-beta, the first signed
   release, installed itself on the Kobo and the Kindle from farsiepub.org's `latest.json`
3. OPDS (stage 7): done, first in 0.6.0-beta (2026-11-22; `DESIGN.md`, "Books from catalogues"): FarsiEPUB's catalogue
   built in, other catalogues by a file, Browse and Filter; narrated copies (0.12.0) and covers (0.15.0) since
4. The keyboard designed once, its digit layout built first for Get a book (stage 7)
5. Its English and Farsi layouts (stage 7)
6. The Kindle's Wi-Fi: done 2026-11-20, early, with step 2 (through Amazon's `lipc`, simpler than the Kobo's;
   `DESIGN.md`, "Wi-Fi on demand"; `devices/kindle/README.md`)

Steps 1, 2 and 6 are in "Over Wi-Fi" below, step 3 in stage 7 ("Books over the air"); the keyboard (steps 4 and 5)
has not started. **Daily use on the Kobo** (stage 5) carries on alongside, done when
ShamsaInk is the reader picked for Farsi books. Then stage 6, the rest of 7, 8, and the Kindle's (9).

### Why this order
Daily use decides what the reader needs before more is designed, so what blocks a week of reading comes first. With
the betas out (2026-11-19), updates over Wi-Fi come before the rest: every later feature and fix then reaches the
testers without a computer. Wi-Fi on demand is the least they need; OPDS and the keyboard follow on the same Wi-Fi, the
keyboard designed once so Get a book's digits are not thrown away. The layout comes before the rest of the library
because every new screen is built from its layers and components. Read-along waits for steady daily reading, its
sound running through the same session. The Kindle joined the beta (2026-11-07) once its launcher made it the same
reader as the Kobo's; read-along on it waits for its own player.

## 4. Next
### The stages
Stages 0–4 are done (the proof of concept, experiments 01–09; refresh, 10; a minimal reader inside KOReader, 11–12; the
Kobo's own host, 13; the reader's code). From stage 5 on, in order of priority, "Over Wi-Fi" and stage 7's OPDS and
keyboard first ("Now").

**5. Daily use on the Kobo** (alongside "Over Wi-Fi")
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
- Words chosen by accident (2026-11-07: three of four holds in a day on the left edge, while going back): the holds
  and long taps logged since (`touch: hold|long tap at X,Y, N ms down`, `held at X,Y: word ..., N px from it`) read
  2026-12-03: of about 800 page turns on the Kobo (Nov 17 to Dec 4), 9 taps lasted 500–999 ms (5 of them 800–999), and
  as many on the Kindle, so a hold under 1 s would choose words by accident about once in 160 turns. Decided then: a
  press at 0.6 s on the page starts choosing words (a drag may start), lifted still before 1 s it was a tap after all (since 2026-12-07 its word chosen: the underline shown, the page turning surprised)
  (`device.QuickHold`; `holdTime` stays 1000 ms). Left: holds selecting only on the text, not in the margins, or not

**Over Wi-Fi** (2026-11-19, the maintainer: steps 1, 2 and 6 of "Now"; stage 7 has 3 to 5)
- The launcher's row from the reader's folder (the first self-updating release, 0.4.0-beta, went without it; an
  update still replaces the launcher's library when it differs, loaded when Nickel next starts): (a) the launcher (`reader/kobo/launcher/plugin.cpp`) reads its row's mark (a small
  PNG) and name from `.adds/shamsaink/`, its built-in ones as fallback, so brand changes ride with the reader; after
  that the launcher changes only when Kobo's firmware forces it, and then the reader places `Kobo.tgz` and says it
  takes effect after the Kobo restarts; (b) tried: whether a Kobo firmware update removes the launcher from
  `/usr/local/Kobo/imageformats/`
- An upgrade keeps the user's data: effectively done (`devices/install.md`: a package never holds settings, places,
  highlights, the cache or books; the first update over Wi-Fi, 2026-11-20, moved only the package's 25 files). Left:
  the cache format versioned, an old one dropped cleanly

**6. The layout** (`design/system.html`)
- Layers: the page buffers hold the engine's pixels only, the clock and highlights over them
- **The interface's languages** (built 2026-12-06, in place of Follow book language): the library, the catalogues and
  the bar in English, a book's dock (its tabs in one order, and what they open) in the book's language; Settings'
  Language was built and dropped the same day, its hidden `language` key on 2026-12-07. Planned: the book's
  title in the middle of the bar, the time at the start (topbar's centred renders). Left: tried on the Kobo; the walks'
  and scenarios' references kept anew on the devices (`walk-fa`, its library now in English; the dock's tabs changed
  every dock snapshot)
- **The book's bars** (decided 2026-12-06, planned renders): no headphones in the bar; no menu in a book: Close (×)
  in its place, back to the library, in place of the back arrow, so the bar's end is the same on both; the dock's tools
  named under their icons, Listen showing headphones connected and opening Connect when none are (the Sound panel's
  place); Reading settings' cleaning moved to the Light panel under Clean screen; later a Font tab in Text, with More
  fonts
- The interface in the other right-to-left languages (Arabic, Hebrew and more; today English laid out right to
  left): promised as "planned" on FarsiEPUB's ShamsaInk page (2026-11-12)
- A book with no stated direction, read right to left (`ur-basics`, 2026-11-13: its pages turn right to left but its
  paragraphs are laid out left to right; `LANGUAGES.md`, "Known gaps"): the reader giving the engine `direction: rtl`
- A highlight across a change of direction (`mixed`, chapter 1, 2026-11-13): its band also shades part of "Prince"
  in the English title next to it; cosmetic, left for later
- Components: icon button, slider, tabs, list, battery
- The dock (status and battery, place, Close, Contents, Mark, Light, Text, Listen), in place of today's menu
- The screens not built, each specified when built: the glance (a held margin), the word panel (a held word:
  meaning, four colours, a note, Listen from here; replaces the highlight's menu), footnotes in place, listening and
  its paused player, Sound (the headphones), landscape (two pages), the keyboard
- Settings on a page of their own, in sections, if the panels outgrow a panel (2026-11-22, the maintainer: each
  setting now has a grey line saying what it does, so Settings is about 570 px tall on the Kobo; to look at again as
  settings are added)

**7. A library** (its text rows are in the betas)
- Books over the air, **OPDS** (2026-11-02; step 3 of "Now" since 2026-11-19, after updates; **shipped**, first in
  0.6.0-beta, 2026-11-22): the aim is one tap
  from a list of books to a book ready to read, no computer or cable. **FarsiEPUB's library built in** (its feed's
  address ships with the reader, nothing to type), and **other catalogues allowed** (Standard Ebooks, Gutenberg, any
  OPDS feed): added by a small file in `shamsaink/` copied over USB until there is a keyboard. In the library's header,
  a two-part choice (Library | Catalogues, 2026-11-20; On this Kobo | FarsiEPUB before), not a setting; the list, and
  downloads into the library. **Built 2026-11-22: reading catalogues and downloading into the library** (`DESIGN.md`,
  "Books from catalogues"; tried on both devices). **The screens built and wired 2026-11-22** (sections, two
  dropdowns, downloads and Read; tried on both devices, a scenario in CI). **Browse, Filter and books first built 2026-11-23**
  (in place of the second dropdown; "Only what the catalogue can answer", "A place is a row, a filter a chip", "Books on
  the catalogue's screen": the list icon opens Browse, the sections as ticked rows; the funnel opens Filter, the OPDS
  facets as chips, what is in force under the title, removable; the main screen books alone, a first page of sections
  only landing on a section's books; tried on the Kobo by hand, the scenario rewritten and not yet run; the Kindle not
  yet). Next: OPDS groups, search and logins (with the keyboard), our own filters for a catalogue whole
  on one page (Wikisource's) if wanted, OPDS 2 after Readium's rework.
  FarsiEPUB's feed is live (OPDS 1.2, since 2026-11-20); go-toolkit only recognises OPDS (experiment 18), so the
  parser is ours. Narrated books, large and hard to copy by hand, gain the most. **New editions, settled 2026-11-22:**
  (1) the catalogue's address and the entry's Atom `<id>` recorded at download and (2) the entry's file gone over by a
  later download, so the library's new-edition rule applies as it is (`DESIGN.md`, "Books from catalogues"). Not used:
  a book's own `dc:identifier` (FarsiEPUB's entries' ids are not their EPUBs'). Still to check against Gutenberg's and
  Standard Ebooks' real feeds: one entry with several EPUBs (one kept per device)
- **The keyboard, designed once as one component** (step 4, 2026-11-19): its layouts, how taps reach it (Blitz's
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
- The keyboard's **English and Farsi layouts** (step 5): the library's search, catalogues added on the device,
  maybe joining a Wi-Fi network without the device's settings
- Covers in the list, with a cache of them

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
- **Learn to read Persian** (2026-12-09, the maintainer), for people who know no Persian: reading taught on e-ink
  with real narration, where phone apps already drill vocabulary. Four pieces, from a mockup of four screens:
  - **Letter lessons:** a small book per few letters, each letter in its four joined forms (alone, start, middle, end),
    its sound and example words, each narrated.
  - **Graded mini-books:** short stories of our own text using only the letters and words taught so far, read along
    word by word; a tapped word shows its sound in Latin letters and its meaning and is kept for review.
  - **Tap the letter you hear:** after a lesson, a sound played and four letters to tap; no timer, one refresh a tap.
  - **Review:** the words tapped in any narrated book come back on later days as a gap in their own sentence, spaced
    out (fewer when known), so every narrated book gains it, not only the lessons.

  **Levels**, a series of books per level, the reading aids dropped one at a time:
  - **0, the letters:** the letter lessons, with a mini-book after every few.
  - **1, first words** (about 300): sounds over every word, every vowel mark written.
  - **2** (about 800): sounds only over a word's first use, vowel marks only where a word could be misread.
  - **3** (about 1,500): no aids; a tapped word still shows its sound and meaning.
  - **Then real books:** easy books from FarsiEPUB's library, children's books first.

  A book's level, and for level 0 the letters it covers, is in its metadata. Then a catalogue can offer the next book
  (an OPDS facet, "Level"). Each level's word list is the one the next level's stories assume.

  **Progress kept by the reader, not in the book:** the EPUB stays as it came (a change would make it a new edition
  by its hash, a catalogue's new edition would wipe it, a copy given away would carry it, and a zip rewritten on the
  device risks the book). The book holds what never changes: its level, a lesson's letters, its glossary, its place
  in the series (`belongs-to-collection`, `group-position`). The reader holds what the reader does, by the book's ID
  as `places/` and `highlights/`: per book, the lessons finished and the games' answers (kept across a new edition);
  one review list across all books, each word with where it was met and when it comes back; the levels finished,
  from those and the series. Carried to another device later, by copying the folder over USB.

  Over EPUB: the lessons and mini-books are plain EPUB 3 (media overlays for the narration, `<ruby>` for the sounds,
  the book's own glossary or SoheilDict for meanings), readable in other EPUB 3 readers without the games. The games
  are the reader's, built from what a book holds: no scripts in the book (Blitz has no JavaScript engine). To measure
  first, on the Kobo: Blitz drawing `<ruby>` and the vowel marks cleanly; a single letter tapped reliably; the
  narration's word timings exact enough for one word underlined at a time. Most of the work is the books themselves
  (the order, the word lists, sounds and meanings) and their narration: who writes and records them is FarsiEPUB's to
  decide, or open beginner material found first. A first lesson and mini-book made by hand and tried on the Kobo
  before any game.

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
