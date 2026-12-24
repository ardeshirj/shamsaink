# ShamsaInk's design: the parts, from the book to the ink (2026-10-25; the reader 2026-10-29)

What each part is, how a page goes from an EPUB to ink, how the panels are drawn, what the reader stands on on a
device, where we stand against crengine, and what it depends on. The work ahead is in `ROADMAP.md`; every measurement
in the experiments' NOTES.md (the numbers here: 08 on the reMarkable 2, 09–10 on the Kindle).

## 1. The layers

- **Go runs the reader:** readium/go-toolkit reads the book (zip, manifest, spine, table of contents, positions, the
  media overlays' timings); Go owns the screen (the framebuffer and its refreshes), touch, the reader's state.
- **The layout engine sits behind one narrow interface,** so it can be swapped and judged: Blitz (Rust, through cgo)
  is the one we use; our Go engine on go-text (03) is the reference for rtlbook's books; crengine (02, KOReader's) is
  the bar to measure against, never shipped (GPL-2.0).
- **The engine draws into a buffer Go owns,** a byte of grey a pixel, so a page is not copied across the boundary.

**The interface keeps state; it is not one call per page.** Page 40 depends on everything laid out before it,
read-along asks which page and boxes hold a word's id, Readium positions ask the reverse, and a tap asks what is under
a finger. So a book is opened once and kept behind a handle:

```
open(book source, page size, settings)    lay out (the chapter shown first, the rest after), or restore from cache
page count
draw page n into a buffer Go owns
page and boxes of an element id           read-along
words on page n, their text               selection, a word's meaning
what a tap on page n can do               speakers (<audio>, its sound), links (href, epub:type) (2026-12-09)
```

In Go: `bench/` (`engine.Document`: `Pages`, `Draw`, `Find`, `Close`; engines by name: "gotext", "cre"
with `-tags cre`, "blitz" with `-tags blitz`, an adapter over the binding in `engine/go`, module `shamsainkengine`). Across cgo (`engine/src/capi.rs`, `engine/blitz_engine.h`) Go passes
its buffers in, strings as pointer and length, and answers the engine's file requests through a callback, so
go-toolkit stays in charge of the EPUB. 08's chapter-first opening and the cache go through it too (`Save`, `Restore`
in `engine/go`, used by `reader/book.go`).

## 2. From the book to the ink

Every part a page goes through, whose it is, and its time on the Kindle (two Cortex-A53 cores, *Buried Alive* and
Holmes).

```mermaid
flowchart TB
  subgraph go1 ["Go: the reader"]
    direction LR
    epub["book.epub<br/>(zip)"] --> tk["readium/go-toolkit<br/>manifest, spine, positions,<br/>SMIL timings"]
    tk --> rd["the reader (reader/)<br/>touch, place, panels,<br/>read-along clock"]
  end

  rd -- "cgo: capi.rs<br/>open · draw · find" --> bk

  subgraph rust ["Rust: the Blitz engine"]
    direction TB
    bk["our Book (lib.rs)<br/>chapters, cache file (saved.rs)"]
    subgraph blitz ["Blitz: one long page per chapter"]
      direction LR
      h5["html5ever<br/>blitz-html"] --> dom["blitz-dom<br/>the document tree"]
      dom --> sty["Stylo<br/>Firefox's CSS engine"]
      sty --> taf["Taffy<br/>boxes: block, flex, grid"]
      sty --> par["Parley: text<br/>fontique (fonts) · HarfRust (shaping)<br/>ICU4X (bidi, line breaks) · skrifa (outlines)"]
    end
    bk --> blitz
    blitz --> pag["our pagination (lib.rs)<br/>cut between lines:<br/>widows, orphans, headings"]
    pag --> paint["blitz-paint<br/>walks the page's part of the tree<br/>(+ our line-culling patch)"]
    paint -- "anyrender: a scene" --> split{"our glyph layer<br/>(glyphs.rs, Split)"}
    split -- "plain text" --> masks["glyph masks<br/>made once, both cores,<br/>copied onto the page"]
    split -- "everything else" --> vc["vello_cpu<br/>shapes, rules, SVG → RGBA → grey"]
    split -- "pictures" --> pic["pictures.rs + image crates<br/>decoded at the size drawn"]
  end

  masks --> buf
  vc --> buf
  pic --> buf
  buf["grey page, 1236×1648<br/>a buffer Go owns<br/><b>15–25 ms</b> to draw"]

  subgraph dev ["Go + Linux: screen"]
    direction LR
    fb["/dev/fb0, mapped<br/>page copied in<br/><b>~6 ms</b>"] --> io["refresh ioctl (ours, 10)<br/>MXCFB_SEND_UPDATE_MTK<br/>rectangle + waveform<br/><b>sent in under 2.5 ms</b>"]
    io --> drv["the kernel's e-ink driver<br/>hwtcon_v2 (MediaTek)"]
    drv --> ink["e-ink panel<br/><b>A2 121 ms · REAGL 299 · GC16 366</b>"]
  end
  buf --> fb
```

| Step | Part | Whose | Notes |
|---|---|---|---|
| Read the book | readium/go-toolkit | Readium, BSD | v0.16.2 built with its tag `readium_nocloud`: no cloud SDKs |
| Parse | html5ever, blitz-html, blitz-dom | Servo's parser; Blitz | XHTML into a tree |
| Style | Stylo | Firefox's CSS engine (MPL-2.0) | the books' real CSS; why Blitz matches Chromium on 383 of 388 pages (05) |
| Boxes | Taffy | Dioxus Labs | block, flex, grid; not text |
| Text | Parley, with fontique, HarfRust, skrifa, ICU4X | Linebender; HarfRust: HarfBuzz's; ICU4X: Unicode | fonts, shaping (Farsi joined right), bidi, line breaking; Blitz's text layouts on both cores (`parallel-construct`) |
| Pages | `lib.rs` | ours | Blitz has no pagination: we cut its long page between line boxes, 03's rules |
| Keep | `saved.rs` | ours | a cache file per book (pages, glyph masks): a reopen lays out only the chapter shown |
| Paint | blitz-paint, anyrender | Blitz | a scene of drawing commands for the page; our patch skips lines off the page |
| Glyphs | `glyphs.rs` | ours | each glyph drawn once into a mask (by vello_cpu), then copied: 266 → 20 ms a page (07) |
| The rest | vello_cpu; usvg, anyrender_svg for SVG | Linebender | shapes and SVG; runs only on pages that have any |
| Pictures | `pictures.rs`, image, zune-jpeg, png | ours; image-rs | only their size read for layout (our Blitz patch); decoded when drawn, at that size; one whose decoding would take over 64 MB (`DECODE_LIMIT`: a PNG or GIF over about 16 MP, a progressive JPEG over about 10, counted from its header) left blank, the reader's note "Picture too large to show" in its place (`Book::too_large`, `notePictures`; the maintainer's choice, 2026-12-12) |
| Screen | `/dev/fb0` mapped; one ioctl a refresh | ours, Go (10) | a file per controller family; Kindle MediaTek done |
| Ink | the kernel's driver and the panel | Amazon, E Ink | the waveform decides time and look |

### A page turn and a narrated word, in time

```mermaid
sequenceDiagram
  participant T as touch / clock
  participant R as reader (Go)
  participant E as Blitz engine
  participant S as framebuffer + ioctl
  participant P as e-ink panel
  T->>R: tap (or the narration reaches the next page)
  R->>E: draw page n+1 into the grey buffer
  E-->>R: 15–25 ms
  R->>S: copy into /dev/fb0 (~6 ms), refresh REAGL, whole screen
  S-->>R: sent (< 2.5 ms): the reader is free again
  S->>P: ink moves, ~299 ms
  Note over R,E: meanwhile the next page can be drawn ahead
  T->>R: a word's time comes (SMIL)
  R->>S: underline into /dev/fb0, refresh A2, a 12 px strip
  S->>P: ~121 ms, a word due while busy is skipped (4% of words)
```

The narration reaches the next page when a narrated element's first line is on it, or, for a sentence or paragraph
that runs onto it (narration by sentence or paragraph, as IDPF's Moby-Dick), when the voice reaches the element's first
line there (2026-11-08): the engine gives every line of the element with its page (`find_lines_all`), and the moment is
the element's share of its time as its lines' share of its width (`underline`, `pageTurn` in `reader/booknarration.go`).
Until then the page turned with the next element only, its end spoken over the old page.

### The reader's panels

The menu, the contents, the navigation panel, the highlight's panel and the clock's digits are HTML too, drawn by the
same engine as the book: **Go writes the HTML, Rust only draws it.** Nothing in the engine knows a menu or a button.

```mermaid
flowchart LR
  tpl["reader/ui/templates/<br/>a template per panel,<br/>components.html, ui.css"] --> rnd["render (ui/ui.go)<br/>Go's html/template<br/>→ HTML + the buttons' ids"]
  rnd -- "the HTML, as a one-chapter book" --> eng["Blitz engine<br/>lays out, draws<br/>into Go's buffer"]
  eng -- "Find: each id's boxes" --> taps["the panel's buttons<br/>(ui/panel.go: a tap → an id)"]
  eng --> scr["the panel's area<br/>refreshed on the screen"]
```

- **Components:** `components.html` defines the pieces (`button`, `choice`, `toggle`, `segments`, `stepper`, `switch`)
  as Go template blocks; each panel's template uses them. The functions that build a component's value (`btn`, `pick`,
  `step`, `list`) record each button's id as they go, so a button drawn is a button that can be tapped, with no list
  kept in Go. The templates are in the binary (`go:embed`), parsed once.
- **Modern CSS** (Blitz is a modern browser engine): custom properties, flex with `gap`, grid, logical sides. Not all CSS is in
  Blitz, and a page ends at its last line of text (a box's edge below it is cut off; `drawPanel` adds an empty line),
  so panels are checked by drawing them: `TestScreenRenders` (every screen against its kept render), `TestPanelEdges`,
  `TestBoxCornersShowThePage`.
- **A tap redraws the panel:** the settings change in Go, the panel is rendered and laid out again, and only its area
  is refreshed. No state lives in the HTML; on e-ink nothing animates, and a panel is small next to its refresh.
- **The clock** is drawn once as glyphs by the engine (in Parastoo, FarsiEPUB's font) and put together for each
  time: a page turn costs no layout, and its own box is refreshed once a minute (`ui/clock.go`). It is centred over the
  text, between the edges most of the page's lines share, measured on the page's ink (the book's own margins count;
  0.2 ms a page on the Mac). Drawing it in each book's own font was tried: ~70 ms more a book opened on the Kindle.
- Why not in Rust (askama, Dioxus): the panels' data and logic are Go's; a Rust interface would need them across the C
  API or moved, for no measured cost today. `dioxus-native-dom` was tried (14: identical drawings, 1.3–1.7 ms either
  way, +0.7 MB), so the panels stay Go templates, and their HTML and CSS carry over if the reader ever moves to Rust.
- **Interface language** (2026-12-06; from 2026-10-31 a switch, "Follow book language", that took each book's): **the
  library, the catalogues and the bar in English**, the open book never changing them; no setting (Settings › Language,
  English or Farsi, was built and dropped the same day, the maintainer; its hidden `language` key in `settings.json`
  went on 2026-12-07, with the Farsi renders of the library's screens). **The dock is the book's** (2026-12-06,
  the maintainer): its tabs and what they open (Navigation's row, Contents, Text, Listen) in the open book's language when
  the interface has words in it, else English (`ui.InLanguage`, `session.dockLang`), the bar and the Light panel in the
  interface's; the tabs in one order, left to right, in every language. Its words
  in `ui/words/en.json` and `fa.json` (whole sentences with `%s` slots, a test checks the tables have the same keys). Farsi digits,
  `dir` and `lang` on each panel, pointing icons mirrored (`.flip`). **A right-to-left book with no table** (Hebrew,
  Arabic, Urdu, ...): the interface in English, **left to right** as for any book; the book's own parts take the
  book's direction: its pages and page turns, the dock's progress row (filled from the book's start, its chapter arrows
  pointing to its start and end), the order of its contents. From 2026-11-12 to 11-22 the interface was English
  mirrored, laid out as a Farsi book's (`ui.SetMirrored`, its renders a third language `en-rtl`); the maintainer,
  2026-11-22: it read oddly (an icon after its words, the back arrow on the right), for nothing gained in English.
  Their renders: the dock's and contents' case `rtl-book`, in English.

### Highlights: selected, changed by their brackets (2026-12-03)

A selection (`reader/bookhighlights.go`) is words chosen (a finger held on a word, then dragged) or a highlight tapped.
Its ends are places in its document's text, as a highlight's (`from`: its first word's start, `to`: its last word's
end), not words of a page, so it outlives a page turn; the page's words are read again on each page it is shown on, and
a bracket (`ui.Bracket`) is drawn at each end that is on that page. While no end is dragged the reader tells the touch
screen where the brackets are (`device.Grab`, set after every event): a finger that lands within 45 px of one is held at
once instead of after the 1 s hold, so a bracket is dragged straight away. Dragging keeps the other end where it is
(dragged past it, the two change places) and underlines the words with A2, the highlight's own grey band left out of the
layers meanwhile (A2 shows black and white only); lifted, a highlight changed is kept as it now is (taken out and added
again: overlaps taken in, its time made kept), and the brackets and the menu come back with the whole screen drawn
again with a flash (GC16, the "Clean every" count started again): the underline moved word by word with A2 leaves
ghosts. Words chosen by a first hold and drag come back with REAGL, as before. Choosing words starts at a press: while
a book's page is shown with nothing over it the reader turns on `device.QuickHold`, and a finger still for 0.6 s on a
word is `Pressed` (the word underlined with A2); moved from there it is dragged, as a hold is; held still to 1 s it is
held; lifted still before that the touch screen sends the tap it would have sent anyway, and the reader, seeing the
word underlined, takes it as the word chosen, its menu by it, as after a hold (`liftPress`; a press in the margins or
on a highlight underlines nothing, so its tap is answered as one). Elsewhere (the library, the panels)
holds stay at 1 s. A finger dragging an
end that rests past the page's text, above or below it, or on the page's last or first word in the text's order
(`nearEdge`), starts a 0.6 s timer the event loop waits on with the others (`edgeTurn`): the page turns and the end goes
to the end of the sentence running onto that page, or back to the start of its last sentence (`sentenceEdge`: `. ! ? ؟
…` past closing quotes and brackets, or a paragraph's end; a page with none is taken whole). One page a drag: the end
stays there until the finger is lifted, and its bracket drags it on. A selection
stays in its document: at its first or last page nothing turns. The design's rule: "A highlight is changed where it is"
(`reader/design/spec/principles.yaml`); the journey: `e2e/scenarios/highlight-adjust.txt`.

### A word's meaning: dictionaries (2026-12-07)
One word chosen (held, or pressed and lifted) is looked up in the dictionary for the book's language
(`reader/bookmeaning.go`, `reader/dict`): the highlight menu then starts with the word as the dictionary has it and its
first meaning (`dict.FirstSense`), and Meaning puts the whole article in the menu's place, by the word (the Card,
`ui.DrawMeaning`, at most half the screen: cut after the last sense that fits, More under it), More on a page of its
own under the book's bar (`ui.NewMeaningPage`, turned as a book's page). A word it hasn't, or a language with no
dictionary, starts the menu with a grey line instead: "Not found in the dictionary", "No English dictionary yet".
Measured in `experiments/20-dictionaries` (NOTES.md):

- **StarDict** (`.ifo`, `.idx`, `.syn`, `.dict.dz`), not ODict: on the Kobo it opens in 13–58 ms with 6–9 MB, ODict in
  0.1–1.2 s with 11–65 MB; a lookup 1–2 ms; on the Kindle's slow storage 41–205 ms and 2–4 ms. A book's dictionary is
  opened in the background when the book opens (`Shelf.Warm`). Read through SoheilDict's `stardict` package
  (`go-dictzip` for the articles).
- **One dictionary a language, same language only** (fa→fa, en→en; 2026-12-07, the maintainer): SoheilDict's
  (`dictionaries/soheildict-*`) when it is there, else the first found (`Shelf.forLang`). The language is the book's;
  an element's own `lang`, and across languages (fa→en), later.
- **Another dictionary's HTML is cleaned, SoheilDict's is not** (2026-12-12, the maintainer; review R22): any StarDict
  dictionary copied over USB is shown, and nothing vouches for its articles, so they are cleaned by an allow-list as a
  book's note is (`dict.clean`): text, inline marks, blocks and lists with only `lang`, `dir` and `class`; scripts,
  styles, `<plaintext>`, frames and pictures left out with what they hold; any other element unwrapped; written back
  well-formed, so a tag left open, or an `id` of the panel's own, cannot take the panel's buttons into it. SoheilDict's own come from its release,
  checked by `dictionaries.json`'s sha256, and are shown as they are.
- **Farsi words taken apart before the lookup** by SoheilDict's `farsi` package (letters normalised, ZWNJ, endings,
  verb prefixes, verbs to their infinitive); English by its case. On Andreyev's *Thought* (FarsiEPUB's) 70% of the
  text is found in the Persian dictionary; none of the 1,401 words missed is in it in any form: the Persian
  Wiktionary is thin, not the lookup (2026-12-07).
- **SoheilDict** (`farsiepub/soheildict`) makes the dictionaries from free sources (Open English WordNet, CC BY 4.0;
  the Persian Wiktionary, CC BY-SA 4.0) and releases them as StarDict zips with a `dictionaries.json` (each one's
  language, licence, size and sha256) on its GitHub releases. Settings' Dictionaries row (Manage) opens a screen of
  its same-language ones (`reader/librarydicts.go`, `ui.DrawDictionaries`): the list read over Wi-Fi on demand (asked
  for as the catalogues do) and kept (`dictionaries/.soheildict.json`), a dictionary downloaded, checked against its
  size and sha256 and unpacked into `dictionaries/.NAME.part`, then put in place of the old one (`dict.Get`), or
  removed. Dot folders are never read as dictionaries. Copied over USB into `dictionaries/` works as well. In dev
  mode `dev/dictionaries-url` points elsewhere (`e2e/scenarios/dictionaries.txt` serves its own).

### Fixed-layout books: manga and comics (2026-12-08)
A fixed-layout book (`rendition:layout` `pre-paginated`, as manga, comics and picture books come; the reader asks the
toolkit, `Metadata.EffectiveLayout()`) is shown page for page as its maker drew it (`blitz.Options.Fixed`, the engine's
`Options::fixed`): each spine document is one page, laid out at the size its `<meta name="viewport" content="width=W,
height=H">` states (the screen's if it states none), without our margins, text size or line spacing, and painted whole
at the scale that fits the screen (`Book::fit`: the smaller of width and height ratios, so its proportions kept, never
stretched), centred, white around it. Live text on such a page is laid out at the page's size and scaled with it (the
glyph layer leaves scaled text to vello_cpu); a found element's boxes, a word's, read-along's lines go through the same
scale and offset (`Book::place`), so highlights and Contents work as on any page. Its pages turn in the order the spine
declares (right to left for manga, an English edition included: its panels keep the Japanese order). The cache keeps
the setting among the page settings (format 4).

**Softened on a colour screen:** the Kobo Libra Colour's filter shows fine grey detail as a rainbow (its README,
"Limits"). On it a fixed-layout book's pictures are blurred once scaled, a Gaussian of 0.8 px (`softenColour`,
`Options::soften`, `pictures.rs`'s `blur`: one channel for a grey picture, rows then whole rows down, 5 weights): the
best of four tried by eye (experiment 22), and less rainbow than Kobo's own reader shows. It costs nothing measurable:
a KCC page (1264×1680 JPEG) is ready in 835–906 ms against 870–890 unsoftened, nearly all of it the JPEG's decoding; a
turn to a page drawn ahead 100 ms. The Kindle's grey screen is not softened. The 0.8 px is on the screen: a picture
enlarged is blurred by 0.8 over its scale before it is scaled (`Cache::get`), so a 600-pixel page shown at 1264 is not
softened twice as much (it was, until 2026-12-08: *Haruko* looked blurred). A picture inside an SVG, which reaches the
glyph layer already decoded, is softened the same (`Cache::soften`).

**Enlarged bicubic:** a fixed-layout book's picture drawn larger than it is (most publishers' pages are 600–800 pixels
wide, the Kobo's screen 1264) is sampled bicubic, not bilinear (vello_cpu's `ImageQuality::High`, `glyphs.rs`'s
`fill`), on both devices; pictures in a reflowable book and the reader's own screens are not changed. Five enlargings
of a *Haruko* page compared by eye on the Kobo (experiment 22): bilinear, bicubic, Lanczos, softened before enlarging,
bicubic then softened; bicubic, the maintainer's choice, as sharp as Lanczos and cheaper.

**Pages that are not HTML, and SVG** (tried on IDPF's epub3-samples, the standard's own: *Haruko* as HTML pages and as
JPEGs, *Page Blanche*, *svg-in-spine*, *Sous le vent*). EPUB 3 lets a picture or an SVG stand in the spine itself, as
many comics come; the engine reads only HTML, so the reader hands it a page of its own for each
(`reader/bookpicture.go`): under the picture's path with `.page.xhtml` added (contents, places and links keep the
book's paths), its viewport the picture's size (an SVG's `width` and `height` in pixels, else its `viewBox`), a picture
as an `<img>` across it, an SVG put in the page itself, since an SVG shown as a picture loads no files of its own and a
comic's SVG page is often a JPEG placed by an `<image>`. SVG is drawn since 2026-12-08 (Blitz's `svg`: usvg and
anyrender_svg, +1.58 MB, 29.08 → 30.66 MB on the Kobo; off since experiment 04 to keep the binary small), with a fourth
patch on Blitz for pictures inside an SVG (section 6). A picture inside an SVG is decoded whole.

**In colour on a colour screen** (2026-12-08, experiment 24; the Kobo Libra Colour). The engine paints a page's
pictures in colour anyway and made them grey at the end; for a fixed-layout book on a colour screen it also keeps the
colours (`Book::draw_colour`, `DrawColour`): the pictures on white, the page's text put in (a pixel darkened by text
keeps its hue, scaled), white around the page. A page is colour when one pixel in a thousand has its channels more than
24 apart (more than a grey JPEG's noise): a black-and-white manga's pages stay grey, their colours not kept. The page's
buffer keeps them (`drawn.rgb`, 3 bytes a pixel: ~19 MB for the three buffers, only once a colour book is open), and
the screen shows them as the library shows its covers (`Screen.ShowPatched`): wherever the screen still has the page's
grey, so a panel, the menu or a highlight over the page is grey there with nothing new to know. Drawing costs the same
(*Page Blanche*: 2.4–2.8 s a page either way, its 1200×1577 JPEGs); the turn after a colour page ~50 ms later, the
screen's colour refresh still going (as the covers', experiment 19). The Kindle's grey screen draws them grey. The
snapshots check them (`TESTING.md`, section 4): `fixed-basics`' page 7.

Not yet (`ROADMAP.md`, "Later"): text inside an SVG (usvg has
its own font list, empty here: *Sous le vent*'s title pages are blank), two pages side by side with the
device turned (`page-spread-*` is read by nobody yet), zooming into a panel, a page's own `rendition:layout` (only the
book's is read), and the text settings hidden for such a book (they change nothing on it). The journey:
`e2e/scenarios/fixed-layout.txt` on our own `fixed-basics`.

### The library as tiles (2026-11-23)
The library shows its books as tiles, four a row and three rows a page (3 by 2 until 2026-11-24), in place of a row each (`reader/ui/tiles.go`,
`library-tiles.html`; the rule "A book is its own cover", `principles.yaml`). Each tile is the shape of a book (2 by
3): its cover picture shown whole when it has one, else a cover of its own words (title and author, its type in proportion to
the cover; the year its `dc:date` starts with is in its dialog), centred in the book's direction, so a mixed shelf has no column to share. A page of tiles is
laid out on its own (the engine cuts pages between lines of text, which could cut a tile across two), when first
shown; every page's twelve slots are in the same places, so a tap is placed without laying the page out
(`List.pageHTML`).

- **Nothing on a tile.** What a tile used to mark (the share read, narrated, new, finished) is in the dialog a finger
  held on it opens (`library-book-details.html`, in place of a menu and then a details panel): the book's facts,
  those first; Cover: Picture or Words; Mark as: Finished, New; Remove book. Tried on the Kindle and left out on the
  way (2026-11-23): a bar under the cover (it ran from the left on one book, the right on the next), then a ring
  filled clockwise (painted by us: Blitz draws no `conic-gradient`, and drew no SVG here until 2026-12-08), page edges for a book's
  thickness, the marks in a strip over the cover or a footer under it, and on the picture with a halo of paper. The
  covers read cleaner bare.
- **Covers** (`reader/library/covers.go`). The scan notes each book's cover picture (`Book.Cover`: the manifest's
  `cover-image`, else the item EPUB 2's `<meta name="cover">` names; library.json's metadata version 3). Decoding one
  as it is shown costs too much on these chips (measured on the Kindle: Standard Ebooks' 1400×2100 JPEGs 420–460 ms
  each, twelve a page), so each is made once into a small picture, `covers/HASH.rgb` beside `cache/` (by the book's
  hash: a new edition has its own), at the least size filling a tile, kept in colour as raw pixels (since 2026-11-24,
  experiment 19: 8 bytes of width and height, then three bytes a pixel; read in 6–8 ms on the Kobo, quicker than the
  grey PNG kept before, for about 320 KB a book; a PNG kept before is made again, then removed). It is made in the background while the library is open (`reader/librarycovers.go`: the books shown first;
  stopped when a book opens, carried on next time), each one's hash sent to the library's loop, which draws the page
  again once all its covers are in (one refresh, not one a tile). Measured on the Kindle: 70–840 ms a cover, 11 covers
  in 4.4 s; a kept one is read in 10–25 ms. Written whole (a hidden name, then renamed); removing a book removes it.
- **The sleep screen's cover** (2026-12-02, Settings' Sleep screen on Cover; `reader/sleepcover.go`,
  `library.MakeSleepCover`, `ui.SleepCover`; principles.yaml, "The cover sleeps whole"). The open book's cover, in the
  library the last book read's, whole and centred on the page's colour (white, black in dark mode). Scaling a picture
  to the screen took 2.6 s on the Kindle (2026-11-06), so the cover is made to fit the screen once, in the background
  when the book opens (or when Cover is chosen, for the last book read), and kept as `cache/sleep-HASH.rgb` in the
  small covers' format; one is kept, the last book's. Going to sleep reads it and puts it on the page's colour. It is
  sent as colour (`Screen.ShowRGBA`), so neither our dark mode nor the Kindle's own inverts it, and a grey screen
  shows its grey. No cover picture, the book's cover set to Words, or none made yet: its cover of words, as the library's
  tile (`ui.DrawSleepWords`, 2026-12-03): the tile's type and frame scaled to a book-shaped cover as large as fits,
  drawn at sleep (it is text: no file to make first), grey, so dark mode inverts it as a page.
- **Picture or words is the reader's choice, per book** (`settings.json`'s `cover`, by the book's ID, as its page
  direction): a picture that is no proper cover (a banner, a square, a tiny one) is switched to words from the book's
  dialog. No rule hides some pictures: a reader would not see why one book shows its picture and another not.
- **Dark mode** inverts every grey as the screen is written (`device.Screen`); a cover would come out as a negative,
  so the tiles paint it inverted in dark mode (`List.SetDark`, asked as each page is drawn) and the screen's
  inversion shows it as it is. No exception in the screen's copy loop (the low battery's red, the one before, went
  the same day: its warning icon says it on every device).
- **In colour on a colour screen** (2026-11-24, experiment 19; the Kobo Libra Colour, `Device.Colour`). The library's
  page is still drawn grey, the covers painted into it as before; the tiles also give each cover's colours, and where
  on the screen (`List.Patches`), and every refresh of the library goes through `Screen.ShowPatched`, which writes a
  cover's colours wherever the page still holds the grey that cover was painted with. So a panel or a dialog over a
  cover hides it without the library knowing what lies over what, and dark mode leaves the colours as they are (the
  page's greys inverted, the colours not, as the sleep screens' pictures). Measured on the Kobo: a whole page 40 ms
  slower than in grey (539 against 499 ms, GC16), a panel over the covers no slower (~390 ms). A grey screen is given
  no colours: the Kindle's covers are their grey, from the same file.

### The library's books: an ID each, and what is kept for it (2026-11-21)
**Each book has an ID that never changes,** in `library.json` with its metadata, its files (identical copies are one
book) and their hash (`library.Hash`: size, first and last 64 KB; 10 ms a book on the Kindle). A new book's ID is its
hash when first seen, so books from before kept their keys as IDs (no files renamed). The place, mark, highlights and
`direction[ID]` are kept by ID; the cache by hash (`cache/HASH.cache`: pages from one file never shown for another). A cache file is headed by
the version of the reader that wrote it, and one from another version is not used: an update lays each book out once
more (the maintainer's choice, 2026-12-12: a new Blitz, Parley or font can move lines without the engine's own format
`VERSION` changing).
- **The scan matches each file** (`match` in `reader/library/ids.go`; `library.Find` for a book opened by path), logged
  as `library: PATH: …`:

  | the file found | means |
  |---|---|
  | a known path, the same hash | unchanged |
  | a known path, a new hash | a new edition: the same book (a changed copy leaves its book instead) |
  | a new path, a book's hash | moved (its file gone) or an identical copy (its file still there) |
  | a new path, the hash in a place file no book holds | the book it was kept for (`library.json` lost, or moved meanwhile) |
  | nothing | a new book, its hash as ID (taken: `-2`, ...) |
- **Hashed only when changed** (2026-12-08, experiment 23): hashing every book each time the library was shown took
  4.5 s on the Kobo and 22 s on the Kindle for 1,000 books (SHA-256 on 32-bit ARM). `library.json` keeps the opened
  path's size and modification time; a file with the same path, the same size and the same time, or one a whole
  number of hours from it up to 14 (FAT's local time read with another timezone, or summer time), keeps its hash
  (`unchanged` in `scan.go`); 0.14 s on the Kobo, 0.35 s on the Kindle. A copy is hashed every scan. The shelf lists
  `places/` once and reads only the files there (`library.Shelf`; 1.24 s → 0.29 s on the Kindle, cache emptied).
- **Rebuildable:** a place file is `DOC AT SHARE`, then the file's hash and path (older readers read the first line
  only), so a lost `library.json` is made again by the next scan. A book changed and moved in one go is a new book.
- **A new edition, opened:** the place's hash differs, so it opens at the same share read (`atShare`); highlights whose
  text is no longer where they were go to `highlights/ID.unplaced.json`, not drawn (found again by text: later).
- **Copies:** the first by path is opened; the details show "Copies N", and Remove deletes them all.
- **From a catalogue:** a book downloaded over OPDS is matched to its catalogue entry by `downloads.json`, beside
  `library.json` ("Books from catalogues", below), so a new edition goes over its file and the rule above keeps it the
  same book.
- **Later:** notes as a field of a highlight, as Kobo's `Bookmark` rows.
- **Considered:** the path as key (Kobo's and the Kindle's, checked on ours: copies separate, but a rename starts
  again); folders beside each book (KOReader's `.sdr`: clutter, reading scattered); the modification time as the key
  (FAT's moved 8 hours on the Kobo, 2026-11-05; used only to skip a hash, above); the whole file hashed (6.4 s for a
  narrated book on the Kindle); the ZIP's central directory alone hashed (as good an identity, less to hash, but every
  book's hash changed once: only if a large library's first scan bothers readers, experiment 23).

## 3. The engines

| Engine | What it is | Use |
|---|---|---|
| **Blitz** ("blitz") | Blitz's CSS and layout, our pagination, glyph layer, pictures and cache | the engine (decided 2026-10-25): real CSS, Farsi right, crengine's speed |
| Go engine ("gotext") | our layout on go-text, rtlbook's CSS subset | the reference on rtlbook's books (94–100% of Chromium's line starts) |
| crengine ("cre") | KOReader's engine, C++, its own HTML, CSS, pagination | the bar to measure against; GPL-2.0, never shipped |

Any engine is judged the same way: 03's `compare.sh` (every word in a span, then each engine and Chromium say where it
went), the read-along test (`bench/cmd/readalong`), times and memory on a device.

## 4. On the device

Two devices so far (`devices/README.md`): the Kobo Libra Colour, started from our row in Kobo's More tab with
Kobo's interface stopped while reading (firmware 5 and 6 since 2026-11-11; NickelMenu on 4.x before), and the Kindle
Paperwhite 11th gen, started from a scriptlet in its library with Amazon's framework paused (since 2026-11-06; inside
KOReader before).

```mermaid
flowchart LR
  ko["the launcher (the host)<br/>Kobo: the row in More → launch.sh, Nickel stopped<br/>Kindle: a scriptlet → launch.sh, the framework paused"] -- "runs, watches (the watchdog)" --> app["ShamsaInk reader, Go<br/>one static ARMv7 binary<br/>+ the Blitz engine (Rust, cgo)"]
  app -- "exits: the host's interface back" --> ko
  app --> scr["screen: /dev/fb0, mapped;<br/>refresh ioctls, a file<br/>per controller family"]
  app --> inp["touch and buttons:<br/>/dev/input/eventN, grabbed<br/>while the reader runs"]
  app --> pw["sleep: Kobo ours (suspend, Wi-Fi);<br/>Kindle powerd's, its events answered;<br/>power: the kernel's uevents"]
  app --> snd["sound: Kobo's PulseAudio, over BlueZ<br/>(GStreamer); the Kindle not yet"]
  scr --> panel["e-ink controller<br/>Kindle PW5: MediaTek hwtcon_v2"]
```

| Part | What it does | Whose |
|---|---|---|
| the launcher | starts the reader on the library, stops (Kobo) or pauses (Kindle) the device's interface and brings it back after, logs, the watchdog | ours, shell (`reader/kobo/launch.sh`, `reader/kindle/launch.sh`). Kobo: started by our row in More, `reader/kobo/launcher`, a Qt 6 plugin Nickel loads from `.kobo/Kobo.tgz` (parks itself until a start is confirmed, removes itself once ShamsaInk is deleted). Kindle: a scriptlet (the jailbreak's shell integration) |
| screen refresh | the page into the framebuffer, refreshed with a waveform: REAGL page turns, A2 the read-along mark (10) | ours, Go: the Kindle's MediaTek and the Kobo's; NXP and PocketBook later |
| input | touches as Linux input events, the device grabbed (`EVIOCGRAB`) so its interface does not see them; taps, swipes, a held finger | ours, Go (`touch.go`) |
| Wi-Fi | on demand, asked first ("Wi-Fi on demand" below; `device/wifi.go`) | ours, over Kobo's `wpa_supplicant` and `dhcpcd`; Amazon's `wirelessEnable` through `lipc` (Kindle) |
| sleep | the same sleep screen everywhere (`device/sleep.go`). Kobo: ours, the power button and idle time, Wi-Fi down, suspend (`device/kobo.go`). Kindle: `powerd`'s; the reader draws its sleep screen on `goingToScreenSaver` and the page on `outOfScreenSaver`, the book kept open (`device/kindle.go`) | ours (Kobo); Amazon's, answered (Kindle) |
| power | the charger plugged or not: the kernel's power_supply uevents over netlink (`device/power.go`); the bar redrawn if shown | the kernel's |
| sound | narration's audio, decoded in the background (symphonia: MP3, AAC LC in MP4). Kobo: one `gst-launch-1.0` into PulseAudio's `pulsesink` over BlueZ, kept open a session (`reader/booksink.go`): raw 48 kHz stereo through a pipe cut to one page, silence between narrations; the narration's clock is what the pipe has taken, so a stalled link stalls the underline, and the event loop never waits on sound. Kindle: Amazon's `mplay`, our decoded parts from RAM (12; `reader/booknarration.go`). Not yet: Opus (EPUB 3.3 asks for it; symphonia 0.5 has none), a clip with no `clipEnd` (left out and counted in the log) | ours, over the devices' own |

### Where the device-specific code lives (2026-11-06)
**Nothing outside `reader/device/` asks which device it is on:** the book, the library, the panels and the settings are
the same everywhere, and the reader asks a `Device` (`device.Open()`, which knows it by the screen: a byte a pixel on
the Kindle, four on the Kobo). In `reader/device/` (about 1,770 lines of Go):

| File | Lines | What |
|---|---|---|
| `device.go`, `screen.go`, `touch.go`, `power.go`, `sleep.go`, `heartbeat.go`, most of `light.go` | ~1,020 | shared: events, the screen and its refreshes (each controller's ioctl), touches, power events, the sleep screen, the watchdog's heartbeat, the light panel's values |
| `kobo.go` | ~410 | the Kobo: the power and page buttons, sleeping after idle minutes, suspend and Wi-Fi around it, not suspending on a charger, a refused suspend tried again (the battery's reading asked for) and the Kobo restarted after 30 minutes of it |
| `wifi.go` | ~330 | Wi-Fi on demand: its state, brought up and released (the Kobo's own way; the Kindle's through Amazon's service) |
| `kindle.go` | ~110 | the Kindle: `powerd`'s events answered, its idle timer kept going, the screen's own inversion |
| `sim.go` | ~130 | the simulated device (`docs/TESTING.md`) |

The Kobo has three times the Kindle's code because Kobo's interface is stopped while we run: sleep, suspend, Wi-Fi and
the buttons are ours. On the Kindle Amazon's `powerd` keeps them, and the reader only answers its events. Around the
reader, per host and in shell: each launcher (`reader/kobo/launch.sh` ~180 lines, with Nickel's restart and its Wi-Fi
loaders; `reader/kindle/launch.sh` ~90), the Kobo's `install.sh`, the Kindle's scriptlet. A new device is a file in
`reader/device/`, a launcher of its own, and a folder in `docs/devices/`.

**Waveforms** (10, by eye): page turns REAGL without a flash (they look alike in day mode; a flash shows most in night
mode), a flash now and then (how often: in use); the read-along mark A2, an underline that never touches the
letters. Night mode driven by us is not tried yet.

### Wi-Fi on demand (2026-11-20)
**Nothing turns Wi-Fi on without the person's yes, and the reader has no Wi-Fi switch** (the maintainer). Wi-Fi is
left as the device has it.
- **Asking:** an action that needs the network (updates; downloads later) asks `Device.WiFiState()`. On: it just runs.
  Off: the dialog in the place of the panel that asked (`wifi-ask`: "Wi-Fi is off. Turn it on to ...?", Turn on,
  Cancel; Cancel changes nothing). A check that runs by itself (later) runs only when Wi-Fi is already on. **Asked
  once:** Turn on, once Wi-Fi has connected after it, is kept until the reader is left (2026-12-17, the maintainer:
  asked again at each catalogue after Kobo's interface had let Wi-Fi go off). **And Wi-Fi with it** (2026-12-23, the
  maintainer: off after each use, it had to come on again for the next): once connected after a Turn on, Wi-Fi stays
  on (`KeepWiFi`) until the device sleeps (the Kobo's `doze`, the Kindle's `sleepWiFi`) or the reader is left
  (`LeaveWiFi`); after a wake the next action turns it on with no question, and keeps it. A Turn on whose connection
  failed is not kept: asked again, a network maybe joined since.
- **On** (`ConnectWiFi`, in the background, its end an `Event{WiFi}`, so the loop and its heartbeat go on: an address
  may take the watchdog's 20 s). Kobo, as its interface does: the chip on (`/dev/wmtWifi`), `wlan0` up,
  `wpa_supplicant` with Kobo's saved networks (`.kobo/wpa_supplicant.conf`), `dhcpcd`, each only if not running;
  2.7–2.8 s to an address. Kindle: Amazon's Wi-Fi service (`cmd`, `wifid`) keeps running while the framework is
  paused; `wirelessEnable` to 1 (`lipc`, `com.lab126.cmd`) joins a saved network itself (2.2 s); its saved networks are
  Amazon's own, counted from `wifid`'s property `711` ("3- Networks"; another shape counts as one).
- **Off** (`ReleaseWiFi`, after an action; nothing while kept on): only what the reader turned on (Kobo: dhcpcd, wpa_supplicant, `wlan0`, the chip; Kindle:
  `wirelessEnable` back to 0), so the device's interface finds Wi-Fi as it left it.
- **Failures,** each with a crossed-out Wi-Fi: no network saved, a notice to join one in the device's settings; no
  address in 20 s, "Couldn't connect, try again later", what was turned on off again.
- **Sleep:** the Kobo's turns Wi-Fi off for the suspend, and back after it only if it was up and something keeps it
  on (`doze`, `wifiKept`): Force Wi-Fi On ticked in Kobo's developer settings, the development SSH on, or an action of
  ours holding it; else it stays off, Kobo's programs stopped as its own switch does, and the next action asks
  (2026-12-23: Wi-Fi Kobo's interface left on, after a restart, came back after every wake, on all day: 5.3 %/h awake
  against 2.1 off). The Kindle's needs nothing.
- **Development** (dev mode only): the Developer panel's Wi-Fi switch, its state under it; on connects with no
  question and stays on, off turns it off as Kobo's switch does (`TurnOffWiFi`).

### Books from catalogues: OPDS (2026-11-22)
`reader/opds`, from experiment 18 (its NOTES.md: the catalogues surveyed, the timings on both devices).
- **Reading a catalogue:** OPDS 1.2 (Atom) read as a stream into go-toolkit's model, each book a `manifest.Manifest`
  as in Readium's Kotlin and Swift toolkits, the page around them a `Feed` (its links: next, search; its menus, facets
  and groups). go-toolkit only recognises OPDS; Readium asked us to wait for their Swift rework before a port to Go
  (2026-11-22), so the parser is ours. `Get` reads a page with the updater's client (its timeouts, Go's CA roots when
  the device has none); an OPDS 2 (JSON) or HTML answer is refused in plain words. A page of 100 books: 65 ms on the
  Kobo, 163 on the Kindle.
- **Which file:** `EPUB` takes a book's open-access EPUB, else its plain acquisition EPUB; never one to buy, borrow or
  sample, nor one behind another step (an indirect acquisition).
- **The download** (`Download`): into a hidden part file beside its place (`.download-*.part`, which the scan never
  lists), a 200 only (a 206 for a whole file is a server's mistake: FarsiEPUB's until 2026-11-22), the length checked
  against the one announced, the file checked to be an EPUB (`META-INF/container.xml`) whatever the server called it,
  then moved into place; any failure leaves nothing. Its name is the server's (`Content-Disposition`, else the final
  address), made safe for FAT. Memory stays at about 10 MB whatever the size; the time is the CPU's (HTTPS on one core:
  13.6 MB in 4 s on the Kobo, 6 s on the Kindle).
- **Where, and new editions** (`Fetch`): a catalogue's books go into `books/FOLDER/` (FarsiEPUB's: `farsiepub`, its
  source in the library), and `downloads.json` records each entry (the catalogue's address and the entry's Atom id) with
  its file and `<updated>`. The entry downloaded again goes over the same file, so the scan sees a new edition of the
  same book, its place and highlights kept, whatever the server now calls it; a file moved or removed since is
  forgotten and the entry comes as a new book. `Newer` tells a newer edition from `<updated>`, without downloading.
  (Of `ROADMAP.md`'s layers: the entry's id and a fixed file per entry; a book's own `dc:identifier` is not used: FarsiEPUB's
  entries' ids are not their EPUBs'.)
- **Catalogues:** FarsiEPUB's built in (`opds.FarsiEPUB`); others from `catalogues.json` beside the reader, copied over USB
  until there is a keyboard (`opds.Catalogues`: `[{"name": ..., "url": ..., "folder": ...}]`, a folder made from the name
  when none). Plain Atom feeds are read too: an entry's EPUB enclosure is its download when it has no OPDS acquisition
  link (Standard Ebooks' open feed of new releases; their full OPDS feed needs a Patrons Circle login, not yet). Not yet:
  OPDS 2 (JSON: the Internet Archive's), logins, search, OPDS groups.
- **The screens** (2026-11-22; the spec's `catalogue`, `catalogue-menu`, `catalogue-filters`, `shelf-name`, all
  English only, as the library; renders on `docs/design/system.html`; `catalogues.go` and the library's loop):
  - **The bar:** a choice of two icons in place of the title, books (Library) and a cloud (Catalogues), on every library
    screen; a tap on the side shown says its name in a box under it, as the battery's level.
  - **The head:** "Catalogue" and the catalogue shown, a dropdown opening the choice of catalogues (FarsiEPUB's first,
    then `catalogues.json`'s); the catalogue chosen again goes back to its main page as it was left (landed again). After the name
    Loading… while a page is read, in one place whatever icons a catalogue has (a read refreshes that line only, and the
    list only when what it shows changed: no refresh for Wi-Fi coming up, or the same page read again); at the line's
    end the funnel, which opens Filter, and last the list icon, which opens Browse. Names cut with an ellipsis (18 and
    30 letters).
  - **Browse and Filter** (2026-11-23, in place of 2026-11-22's second dropdown of sections; `catalogues.go`,
    `filtersView`), one panel with two pages, each behind its own icon (2026-11-23, after a genre picked undid an
    author: sections drawn as filters read as filters that combine): the list icon (list-bullets, as a book's Contents)
    opens Browse, the catalogue's places as rows, ticked, one at a time, a section of sections its own list, and
    closes on a place's books once read; the funnel opens Filter, the level's facets as chips. Each shows only when the
    catalogue has it, by the rule "Only what the catalogue can answer" (`principles.yaml`): its sections, and its facets when it gives them (OPDS 1's
    `opds:facetGroup`, `activeFacet`, `thr:count`); later its search, and our own filters only for a catalogue whole on
    one page. Never a filter over the one page loaded (Ebooksgratuits sends 100 of 3,278), never a meaning read from a
    section's title. Read 2026-11-23: none of FarsiEPUB's, Standard Ebooks' Atom feed, Wikisource's or Ebooksgratuits'
    has facets, so on them it is the list icon alone (FarsiEPUB's one page: neither). The list icon filled once a section
    is chosen; the funnel filled with how many facets are in force. Filter's Clear all takes the facets off and keeps
    the section (`clearFacets`); Browse's goes back to the front page. Several
    groups combine as the catalogue's links do (each facet's link carries the others it keeps); what is chosen is what
    the catalogue marks (`activeFacet`), and on a level where it marks none, the facet followed last alone, its page
    being the one shown: an earlier one, perhaps dropped by the catalogue's links, is not shown rather than shown wrong
    (`chosen`, 2026-11-23; `TestCatalogueFacetsChosen`). The panel
    takes the list's place under the bar, paged: Browse (the front page's sections, the one the list is under chosen),
    then each facet group as chips (eight, then More…, the group alone a row each); Browse's sections as rows, ticked, one place at a time, the facets as chips, filters that combine (rule "A place is a row, a filter a chip"); under the title, on every page, what is in force a chip each: below a front page's section its final pick (no x), then each facet chosen with an x back to its group's first choice (`unpick`); a tap follows the choice's link at
    once, the panel staying as it was, Loading… in its title, until the new feed's choices come (its choices not taken
    meanwhile; Close, Clear all and the back arrow are; 2026-11-23: drawn from the level emptied, it showed Browse alone
    a moment); Show N books (the feed's OpenSearch total; Done without one) or ✕ closes it, to the level's list (on
    the page it was on, when the level is the same). A section's link often says no kind (Ebooksgratuits' are plain
    `application/atom+xml`), so whether it holds books or more sections is known only once read: no chip is marked
    for it (a › shown once a section had been visited read as "visited", 2026-11-23); a menu (sections, no books: Authors) is shown in the panel as its own list,
    its title and the way back above, and a level below a section has no way back of its own: Browse's heading names the final pick (Austen, not Authors), and its section's chip, filled, opens that list again (2026-11-23). Clear all goes
    back to the front page as it was left, then reads it again; a facet that matches nothing leaves the list saying so,
    with Clear filters. Counts grouped by thousands from four digits ("3,278"), "1 book" for one.
  - **The list:** books alone (2026-11-23, rule "Books on the catalogue's screen"; sections are Browse's). Entered, a
    catalogue whose first page holds sections only lands on a section's books (`landNext`, `landOrder`): the one it
    marks newest (OPDS's `sort/new`), then featured, recommended or popular, then those whose link says they hold books
    (`kind=acquisition`), then the rest in order, three read at most, a section of sections left for the next; its name
    in bold under the head; the list icon left unfilled on it (filled once another place is chosen). None found, or a
    level of sections only: Choose what to browse, with Browse. Landed again on Clear all and on the catalogue chosen
    again; a choice in Browse or Filter meanwhile stops it. The books as tiles (2026-11-23, in place of rows: a mixed shelf
    pushed a Farsi title against the button column), the library's grid (`ui/tiles.go`, `newTiles`) four by three, as
    the library's, each tile book-shaped and the library's size (2026-12-03; four by two with a button under each from
    2026-12-02, three by three before; under a section's name, whose line the page gives up, a little smaller): its cover picture once kept, else a cover of its own words in its own direction. The pictures (2026-12-07, the
    maintainer, after a trial on 2026-12-02 left out: 3–4 s after the page on the Kobo, about 0.5 s a cover) are the
    feed's thumbnail, else its picture (`opds.Cover`), downloaded for the page shown alone in the background
    (`librarycatcovers.go`; Wikisource's single page has 711 books), made small as a book's and kept as
    `cache/catalogue-covers/KEY.rgb` by address, the 120 last shown (about 320 KB each; the rest removed as new ones come);
    the page is drawn again once its
    covers are in, so it changes once, not a tile at a time. One that fails or is over the cap keeps its cover of words,
    not tried again until the reader starts again. Every cover picture, a book's or a catalogue's, is capped before it
    is decoded (`library.DecodePicture`): 2 MB of file and 12 megapixels, as decoding takes memory by pixels (a 6000×9000
    JPEG of a few MB would want over 200 MB; the Kindle has about 186 MB free). Measured 2026-12-07: the books on the
    Kobo, their largest picture 8 KB to 1.16 MB; FarsiEPUB's covers 1600×2589 (4.1 MP, 90–130 KB; its thumbnail is the
    same picture), Wikisource's 500 px wide, up to 670 KB on 74 of 711 books (Wikimedia's servers refuse a program
    that does not name itself: every request says ShamsaInk, its version, the kind of device and its home, `update.UserAgent`, 2026-12-08);
    Standard Ebooks' free feed, plain Atom, gives each book's in Media RSS's `media:thumbnail` (350×525), read as a
    thumbnail after the entry's own links; Ebooksgratuits' none. Nothing on a tile (2026-12-03: a
    button under each until then): a tap on the cover, or a finger held on it, opens its dialog (2026-11-23, as a
    store's book) (`catalogue-book.html`): what the feed gives (language by our own names, `langName`: Go's tables would
    add 2.4 MB; year, publisher, subjects, the narration's length, the summary as plain text), then its downloads, each
    with its size (rule "A download says what it costs"). The dialog stays open while it downloads, its per cent
    redrawn a second apart at most, then **Read** (one downloaded before shows Read at once, by `downloads.json`).
  - **A narrated copy** (2026-12-03): no standard marks one (OPDS 1.2 and 2, Readium's link properties: none; the
    W3C's `synchronizedAudioText` describes a publication, not one of an entry's links), so FarsiEPUB's feed (0.19.1)
    gives its narrated copy as a second open-access EPUB link with `media:duration` (EPUB's overlays vocabulary, the
    same term and clock value as the EPUB's own `<meta property="media:duration">`), and every EPUB link Atom's
    `length`; readers that do not know them see two EPUB links. `opds.EPUB` takes the plain copy, `opds.Narrated` the
    one with `media:duration` (a narrated copy alone is the book's EPUB). The dialog offers EPUB and EPUB + Audio (the
    site's words), each with its size. Both are one entry (`<id>`), one edition in two forms: the second downloaded
    goes over the first, the same book with its place, and `downloads.json` records which copy is here (`narrated`).
    With the plain copy here the dialog offers Read and Add audio; with the narrated one, Read alone, so a tap never
    drops the audio. Sizes in megabytes of a million bytes, as the site says them, the library's dialog the same.
  - **A book translated by AI** (2026-12-06, rule "A book translated by AI says so"): no standard term marks one either,
    so FarsiEPUB declares it in both places a book is read from. Its feed: an Atom category of its own scheme,
    `<category scheme="https://farsiepub.org/opds/terms" term="ai-translated"/>` (`opds.AITranslated`; other readers
    list it as a subject or ignore it; ours leaves it out of Subjects). Its EPUB: `<meta property="P:ai-translated">true</meta>`,
    P a prefix the package's `prefix` maps to `https://farsiepub.org/opds/terms#` (`library.Book.AI`), so a book copied in
    over USB is marked too. Never guessed from a translator's name. Both dialogs then start with Translation: By AI.
  - **Where a copy came from, and its rights** (2026-12-14): standard Dublin Core in the entry, `dc:source` (what the
    book was made from: a scan's or a text's page; FarsiEPUB's on every book from 2026-12-15) and `dc:rights` (a plain
    sentence; Atom's own `<rights>` read the same), both namespaces, the first of each kept in the entry's
    `OtherMetadata` (Readium's model has no field for them; an OPDS 2 feed's `rights` and `source` land there too).
    The dialog's last rows: Source as its site's name (`opds.SourceName`: Internet Archive, Wikimedia Commons,
    Wikisource, Project Gutenberg, Standard Ebooks; another site its domain; what is not an address as it is), never the
    address, which e-ink cannot follow; Rights as the feed's sentence. The book's own closing page says the rest.
    **More books** is the pager's ›: on the
    last page it reads the level's next page and turns to it, the count saying "1 of 1+" while there is more. That the
    catalogue could not be reached (Try again) or has no books, in the middle.
  - **Levels:** a section opened keeps the levels above it in memory (its facets and total too), so going back is
    instant and offline; a facet narrows the level in place (its section is still the one the list is under); only a
    catalogue's main page, not narrowed, is kept on disk (`catalogues/FOLDER.json`), shown at once on entering, then read again.
  - **Wi-Fi:** asked for when off (the Wi-Fi question; Cancel stays on Library); turned off again once the catalogues are
    left and no download goes on. Downloads go on on the Library side, or in a book.
- **Tested:** `TestCatalogueFilters` (Browse, facets, the funnel's count, a menu, none matching, back, Clear);
  `go test ./opds` (a local server: every refusal leaves nothing, an edition goes over its file, a removed
  file comes back new; the catalogues file, the kept page, enclosures); `e2e/scenarios/catalogue.txt` on the simulated
  Kobo (CI) and both devices (`docs/TESTING.md`, "Catalogues"); `OPDS_LIVE=1` reads farsiepub.org and downloads its first book into a scratch library, run on
  the Mac and, compiled for ARM (`go test -c`), on the Kobo and the Kindle (2026-11-22: 0.8 and 1.0 s).

### Updates over Wi-Fi (2026-11-20)
Settings' last row, Updates (`reader/update`, the library's `updates.go`). **Asked for:** Check goes through Wi-Fi
on demand, and Wi-Fi turned on for it is turned off at the end.
- **Once a week by itself** (2026-12-20, `autoCheck`): when a connection the reader turned on for something else (a
  catalogue, a dictionary) comes up and the last check (`update-checked`, either kind) is a week old, latest.json is
  read with it. Wi-Fi is never turned on, nor asked for, for this. Nothing shows unless a newer version is found and
  nothing else is open: then the same dialog as Check's; Later leaves Wi-Fi to what turned it on, Update turns it on
  again if it went off meanwhile. Not in the simulator, nor with Wi-Fi on already (a test run's SSH, the Developer
  panel): those are not readers. So a reader who never taps Check hears of a new version, and FarsiEPUB's count of
  checks a week is near the number of readers, with no ID sent or kept. Each request says the kind of device
  (`ShamsaInk/VERSION (Kobo; +URL)`), nothing more.
- **What is newest:** `farsiepub.org/shamsaink/latest.json` (from this repository's GitHub releases, the newest not a
  draft, pre-releases included): the version, and per device the package's URL, size, `.sha256` and `.sig`. Semantic
  versioning's order (`-beta` before the release; `dev` older than all). Not newer: "This is the latest version.".
- **Signed:** each package has a `.sig`, the ed25519 signature of `shamsaink DEVICE VERSION sha256:HEX`
  (`update.Message`), so an older package or the other device's cannot pass for the one announced. No `.sig`, no
  install. The release job signs with GitHub's secret `SHAMSAINK_SIGNING_KEY` (`reader/cmd/sign`); the reader carries
  the public keys (`update/keys.go`, several allowed). The key pair is made by the maintainer only, `SIGNING_KEY_BACKUP=
  'COMMAND' make signing-key` (the private half piped into the backup command, then the secret: never a file, printed
  or on a command line). **A new key:** its public half shipped beside the old in a release signed with the old, then
  the secret switched, the old public key dropped a release later.
- **The download:** into `update/` (storage, not RAM: ~13 MB), in the background, a bar at most every half second,
  Cancel changes nothing; size then signature checked. HTTPS with Go's own CA roots when the system has none
  (`x509roots/fallback`).
- **The install** (`update.Install`): unpacked into `update/new`, each file moved in, the one it replaces first into
  `previous/` (files dropped from the package too); the Kobo launcher's library written beside its place and moved in
  (`previous/launcher.so`), loaded at Nickel's next start. `update/pending` and `update/added` written before anything
  moves. User data is never touched (only the cached opening and loading screens, drawn anew).
- **The restart and the way back:** "Restarting with the new version…", exit code 85 (`update.RestartCode`); the old
  `launch.sh` starts the new reader, which removes `update/pending` once it shows the library (`update.Reached`). If
  `pending` is still there when it ends (a crash, the watchdog), the launcher puts `previous/` back, removes
  what was added, writes `update/undone`, and the old reader says "The update did not start, so the previous version
  was put back." The old launcher supervises every trial; `previous/` stays until the next update. The power lost
  during the install or the trial leaves `pending` for the next start: the launcher, whichever is in place, undoes it
  before starting the reader (a finished update restarts within one launch, so `pending` at the start never reached
  the library). A launcher from before 2026-12 does not: only an update from a version with this is undone so.
- **The Kindle:** the same, with its package (`shamsaink/` and the scriptlet `documents/ShamsaInk.sh`, the old one
  `previous/scriptlet.sh`); a reader started after an update is not given `RESTORE_SCREEN` (it would put back the
  restarting screen), the launcher puts back its own copy of the screen found at the start.
- **Trying it before a release** (dev mode): `dev/update-url` and `dev/update-key` point the reader at a test
  `latest.json` and key; `make update-serve` serves a test package from the Mac, `make kobo-update-dev` sets the files
  (`docs/TESTING.md`).

### Keeping the reader alive: the watchdog (2026-11-05, the Kobo)

The reader stops Kobo's interface while a book is open, and with it Kobo's own watchdog (`sickel`: Nickel pings it over
D-Bus, and when the pings stop it reboots the Kobo; `launch.sh` stops it with Nickel, since a paused Nickel made it
reboot, 13's NOTES.md). A reader that hangs would therefore leave a frozen screen, no home screen and no way out but the
power button (seen 2026-11-02). So the reader gets a watchdog of the same kind, aimed at the reader only.

```mermaid
flowchart LR
  loops["the reader's event loops<br/>library list · open book<br/>(one process, <code>shamsaink</code>)"] -- "every 5 s: a number" --> f["/tmp/shamsaink-alive<br/>(RAM)"]
  sl["sleep screen"] -- "writes: sleep" --> f
  w["watcher in launch.sh<br/>(its own process)"] -- "every 10 s: reads" --> f
  w -- "same value twice (20–30 s):<br/>SIGQUIT, 3 s, SIGKILL" --> loops
  w -- "still alive 5 s later:<br/>sync, reboot" --> k["the Kobo restarts"]
  loops -- "ends" --> l["launch.sh's exit:<br/>Nickel back (a reboot if Bluetooth ran)"]
```

| Part | What it does | Where |
|---|---|---|
| heartbeat | each event loop that waits for events also waits for a tick (`Device.Beats`, every 5 s) and answers it with `Device.Beat`: the counter goes up by one in `/tmp/shamsaink-alive`. A loop that is stuck stops answering. A ticker in a goroutine would keep ticking while the loop is stuck, so the loop itself answers | `reader/device/heartbeat.go`; the loops in `reader/booksession.go` (`next`) and `libraryview.go` |
| sleep | the sleep screen waits on purpose, so before it starts the file says `sleep`, and the watcher stands down; a beat on waking ends it | `Device.Doze` |
| watcher | a shell function started in the background before the reader: every 10 s it reads the file; the same value twice in a row, or no file (the launcher removes it before the reader starts), is a freeze; it logs why, sends SIGQUIT (Go prints every goroutine's stack to `reader.log`: what the reader was stuck on), waits 3 s, sends SIGKILL; then waits up to 5 s and, if the reader is still there (a thread stuck in the kernel, such as the screen's driver), runs `sync` and `reboot` | `reader/launch-common.sh`, `watch` (both launchers source it) |
| the way back | the reader is the launcher's last command: when it dies, the launcher's exit trap starts Nickel again (a reboot instead when Bluetooth has run: 13's NOTES.md) | `launch.sh`, `leave` |

**Why outside the reader:** the watcher shares nothing with it, so a stopped process, a deadlocked engine or a stuck
loop cannot stop it, and SIGKILL works on a stopped process; a goroutine inside would stop with it. **Why 20 to 30 s:**
the longest stall seen is 4 s (a first open); a false kill costs a session, a late rescue only time.

**Not watched:** the sleep screen (it can last hours), the launcher itself, a reader killed before it started. The
backstop is the hardware: **holding the power button about 5 s cuts the power** and the Kobo restarts (tried
2026-11-05): the release notes' answer to a frozen screen.

**Trying it:** `e2e/scenarios/watchdog-freeze.txt` (`freeze` sends SIGSTOP; the watchdog line, exit 137 and Kobo's
interface back expected) and `watchdog-quiet.txt` (a book idle 30 s, a narration 40 s: no `watchdog:` line), on a
faster clock (`env HEARTBEAT_EVERY=1s WATCH_EVERY=4`: caught in 8–12 s). By hand: `kill -STOP $(pidof shamsaink)`, and
`touch /tmp/shamsaink-nowatch` pauses the watcher. Not covered: sleep and wake, the library left alone, a reader that
survives SIGKILL (the reboot never run).

**Others:** KOReader's `koreader.sh` restarts on exit codes and shows a crash screen, with no freeze detection we found;
Kobo's `sickel` is the model. **Not done:** the heartbeat's battery cost (a wake every 5 s), a beat in the library's
first scan of a large library, a Power panel (Back to Kobo, Restart, Power off).

**A panic, before the watchdog** (2026-12-12, the maintainer's choice; review R4): a crash, unlike a freeze, needs no
watchdog, but one bad chapter or picture should not end the reader. In the engine, a panic crossing `extern "C"` aborts
(edition 2024), so `Book::load` catches one in a document's layout and skips that document (no pages, never laid out
again, `be_failed`), and every `be_*` call is guarded (`capi.rs`, `guard`): a page that panics while drawn is white, a
lookup finds nothing. The reader says so once a page is turned ("A chapter of this book could not be shown, so it was
skipped.", in the book's language, over the page; `tellSkipped`). Such a book keeps no cache (`save`), so each open
lays it out again and says so again, rather than skipping the chapter in silence. In Go, each step of background work (a book's
opening, a cover, a catalogue's cover, the narration's words, the sleep cover) runs under `safely`: a panic is that
step's error, with its stack in the log. The event loop is not wrapped: a panic there is a bug, and the launcher brings
the device's interface back.

## 5. Where we stand against crengine

Blitz built with NEON and `parallel` (both cores); crengine as KOReader runs it on the same device.

| | reMarkable 2 (08) | | Kindle PW 11th gen (09) | |
|---|---|---|---|---|
| | **Blitz** | crengine | **Blitz** | crengine |
| draw a page | 13–20 ms | 16–19 | 15–25 ms | 19–24 |
| open a book, first time | 0.12–0.28 s | 0.47–2.25 | 0.28–0.43 s | 0.54–2.55 |
| reopen (from the cache) | 50–57 ms (Haji Agha); 128–241 ms (long chapters) | 57–85 | 0.17–0.38 s (`/mnt/us` is slow FUSE) | 0.09–0.14 |
| memory, reading through | 22 / 43 / 56 MB | 18 / 29 / 20 | | |
| a scan's first draw | 1.1–1.5 s | ~0.3 | | |

Left against crengine: a reopen's own chapter layout (Blitz cannot keep it on disk), memory (1.2–2.8×), scans
(jpeg-decoder has no SIMD on ARM), Holmes's SVG title page (284 ms) and one long first page (65 ms). How each speed-up
was found and measured: 06, 07 and 08's NOTES.md.

## 6. What we carry on top of others' code

| Patch | On | Why | Where |
|---|---|---|---|
| line culling | Blitz v0.3.0-beta.6 | its painter drew every line of a paragraph crossing the page's edge | `engine/patches/blitz-cull-lines.patch` |
| pictures left undecoded | Blitz v0.3.0-beta.6 | it decoded every picture at full size while loading and kept it (a scan: 76 MB); now only the size, the file kept for our `pictures.rs` to decode when drawn | `engine/patches/blitz-lazy-images.patch` |
| a right-to-left list's bullets on the right | Blitz v0.3.0-beta.6 | it drew an outside list marker left of the item whatever its direction: a Farsi list's bullets past the left margin (still so on Blitz's main) | `engine/patches/blitz-rtl-markers.patch` |
| pictures inside an SVG | Blitz v0.3.0-beta.6 | with pictures left undecoded (the patch above), an SVG's `<image>` got a file where Blitz expected pixels and was left out; now the file goes to usvg as it is (JPEG, PNG, GIF, WebP), and is no longer re-encoded as a PNG | `engine/patches/blitz-svg-pictures.patch` |
| a span with its own direction | Blitz v0.3.0-beta.6 | it gave Parley only a paragraph's direction, not a span's (`dir`, `<bdi>`: `unicode-bidi: isolate`), so the span's neutral characters took the paragraph's: *Buried Alive*'s `<span dir="ltr">© FarsiEPUB</span>` drawn "FarsiEPUB ©" (2026-12-20); now Unicode's isolate controls around the span's text (LRI, RLI, FSI for `dir="auto"`, then PDI), which Parley's bidi resolves; the engine counts places in the text without them (`doc_place`, `parley_place`), so highlights keep theirs | `engine/patches/blitz-bidi-isolate.patch` |
| synthetic italics leaning forward | Blitz | its painter skewed a font with no italic face (DejaVu, the reader's own) the wrong way for anyrender's y-down glyph transform: every such italic leaned back into the word before (Holmes's "always *the* woman") | upstream since Blitz's d02c094 (2026-11-17), in v0.3.0-beta.6; our backport (`blitz-italic-skew.patch`) dropped 2026-12-03 |
| a line's trailing space at its end | Parley 0.13.0 | it kept a line's last space inside text of the other direction (Unicode's bidi rule L1 not applied): an English phrase broken in a Farsi line showed a word-wide gap before its quote mark; Chromium's lines now | `engine/patches/parley-trailing-whitespace.patch`, linebender/parley#907 rebased onto 0.13; upstream since Parley 0.14 (#1000): dropped once a Blitz release uses it |
| measuring switches | Blitz | `BLITZ_NO_HINT`, `BLITZ_NO_GLYPHS`, for one profiling build only | `experiments/06-device-timing/blitz-knobs.patch` |
| justification fix | go-text | one line; lines ended a gap short | experiment 01 (to report upstream) |
| trim | readium/go-toolkit | drops the AWS and Google Cloud SDKs (+27 MB binary, +26 MB memory) | upstream since v0.16.2 as the build tag `readium_nocloud` (ours, readium/go-toolkit#338); `reader/nocloud.go` stops a build without it |

## 7. What ShamsaInk depends on, and the licences

The reader is to be one static binary: what is linked into it is what its licence has to live with. Rust crates
counted from `cargo metadata` of `blitz-engine` for the ARMv7 target (2026-10-25): 215 crates, none GPL; the only
copyleft is MPL-2.0 (file by file: a changed file of theirs has to be published; we change none). Since 2026-11-12
the packages carry every one of their licences, made from the build (`make licenses`, `reader/scripts/licenses.sh`:
cargo-about for the crates actually linked, 204 then, 21 of them MPL-2.0 with Symphonia; `go list` for the 15 Go
modules; Go's, musl's and Rust's own libraries): `licenses/THIRD-PARTY-LICENSES.md`.

| Dependency | For | Licence | In the reader |
|---|---|---|---|
| readium/go-toolkit | EPUB, positions, SMIL timings | BSD-3 | yes (tag `readium_nocloud`) |
| Blitz: blitz-dom, blitz-html, blitz-paint | HTML, CSS, layout, painting | MIT / Apache-2.0 | yes, with our four patches (section 6) |
| Stylo, cssparser, selectors, and small crates with them (app_units, dtoa-short, to_shmem, uluru) | Firefox's CSS engine, inside Blitz | **MPL-2.0** (14 crates) | yes, unchanged |
| Symphonia | narration's MP3 and AAC decoded for read-along | **MPL-2.0** (7 crates) | yes, unchanged |
| Parley, fontique, HarfRust, skrifa | text: fonts, shaping, lines | MIT / Apache-2.0 | yes; Parley with one patch (section 6) |
| Taffy | boxes (flex, grid, block) | MIT | yes |
| vello_cpu, anyrender | drawing what is not text | MIT / Apache-2.0 | yes |
| html5ever | parsing XHTML | MIT / Apache-2.0 | yes |
| Go's `html/template` | the reader's panels from components | BSD-3 (Go's) | yes (+2 MB) |
| ICU4X | bidi, line breaking, Unicode data | Unicode-3.0 (22 crates) | yes |
| image, png, zune-jpeg, jpeg-decoder | pictures | MIT / Apache-2.0 (/ Zlib) | yes |
| usvg, anyrender_svg, and what they bring (roxmltree, svgtypes, tiny-skia-path, fontdb, ...) | SVG (since 2026-12-08) | MIT / Apache-2.0 (tiny-skia-path, arrayref: BSD) | yes |
| rayon | both cores | MIT / Apache-2.0 | yes |
| Linux's framebuffer, mxcfb/MediaTek and input interfaces | screen and touch | the kernel's interface (numbers and struct layouts, no code) | called |
| SoheilDict (`stardict`, `farsi`) | reading dictionaries, Farsi words taken apart for the lookup | Apache-2.0 | yes |
| go-dictzip | a dictionary's compressed articles | Apache-2.0 | yes |
| go-text | the Go engine | BSD-3 / Unlicense | only if the Go engine stays (the reference) |
| NickelModManager | the Kobo launcher's way into Nickel and its row's painting, adapted (`reader/kobo/launcher/plugin.cpp`) | MIT (its notice in the Kobo package's `licenses/`) | no: in the launcher, a separate library loaded by Nickel |
| Qt 6, Kobo's own build (Nickel's) | the launcher, linked against it at run time | Kobo's (Qt itself: LGPL-3 or commercial) | no: the launcher only |
| Dropbear | the Kobo's and the Kindle's SSH server while developing (dev mode; `reader/kobo/dev/`, `reader/kindle/dev/`, built static from source) | MIT | no: never in a release |
| KOReader | once the Kindle's host (until 2026-11-07) and its SSH server while developing (until 2026-11-12; the Kobo's on 4.x) | AGPL-3 | no: a separate program. Its framebuffer code (`ffi/framebuffer_mxcfb.lua`, `mxcfb_kindle_h.lua`) and `koreader.sh` read as a reference, nothing copied |
| FBInk (`fbink`) | trying refreshes by hand | GPL-3 (to confirm) | no |
| crengine | the bar to measure against | GPL-2.0 | no |
| the Kindle's `powerd`, `lipc`, `mplay` | sleep watched; sound | Amazon's | no: run as commands |
| Go, Rust (musl, static), zig (cgo cross-builds), Docker images `eink-go`, `eink-rust`, `eink-cre`, `eink-koreader`, kobuild's Qt 6 image (`ghcr.io/nicoverbruggen/kobuild`, the Kobo launcher), Alpine (Dropbear) | building and measuring | — | build tools |

## 8. Words used here
- **Scene:** the list of drawing commands for a page (fill this shape, draw these glyphs), built before anything is drawn.
- **Glyph mask:** a glyph drawn once at a size into a small grey image, then copied wherever it appears.
- **Outline, strips:** a glyph is stored as curves (its outline); vello_cpu cuts outlines into strips of pixel
  coverage, which rendering then paints.
- **Inline root, line box:** in Blitz, an element holding text and its lines, which our pagination cuts between.
- **Framebuffer:** the screen's memory, `/dev/fb0`; writing it changes nothing on e-ink until a refresh is sent.
- **Refresh, waveform:** the controller told to move the ink in a rectangle, and how: A2 (black and white, fastest),
  DU, GL16 and REAGL (keep the greys, no flash), GC16 (full greys, the most thorough). A **flash** turns the area
  black and back to clear what earlier pages left (ghosting).
- **Marker:** the number a refresh is sent with; waiting on it tells when that refresh's ink has stopped.
- **NEON:** ARM's instructions working on several numbers at once; every chip we target has them; Rust's 32-bit ARM
  target leaves them off unless asked.
- **cgo:** Go calling C (and so Rust or C++ behind a C interface); it brings a C toolchain into the build.
- **Static binary:** one file with everything inside, so it runs on any ARM Linux with nothing installed.
- **Heartbeat, watchdog:** a number the reader's event loops write every 5 s; a watcher in the launcher that kills the
  reader when the number stops changing (the section on keeping the reader alive).
- **SMIL, media overlay:** an EPUB's timings of recorded narration, word by word; what read-along plays.
