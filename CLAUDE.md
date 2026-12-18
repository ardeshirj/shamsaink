# ShamsaInk — context for Claude

A light EPUB reader for **Linux e-ink devices** (not Android: heavier on battery), Farsi and right-to-left done
properly, with read-along (recorded narration, each word underlined). Public repo `ardeshirj/shamsaink`, Apache-2.0
(`LICENSE`, `NOTICE`), the names and marks reserved (`BRAND.md`). Part of **FarsiEPUB** (`~/Github/farsiepub`,
private), whose website is its home for readers; this repo keeps the code, technical docs and release packages. The
order of work across FarsiEPUB's projects is set by FarsiEPUB. Change nothing in `~/Github/farsiepub` unless asked
(its pages are the maintainer's), and don't add ShamsaInk to **rtlbook** (`~/Github/rtlbook`) or its docs; ask before
mentioning it anywhere public there. The name: README, "About the name".

## Where things are
- `docs/DESIGN.md` first: the parts from the EPUB to the ink, the engines and why Blitz, the device code, against
  crengine, every dependency and licence. `docs/ROADMAP.md`: Vision · Where it stands · Now · Next · Later · Open
  decisions; an item leaves it once done and tried on a device (design to DESIGN.md, what readers see to CHANGELOG.md).
- `docs/design/README.md` + `docs/design/system.html`: the design system (spec in `reader/design/spec`, rules in
  `principles.yaml`); `docs/design/TODO.md` is local, untracked. `docs/TESTING.md`, `e2e/README.md`: tests and scenarios.
- `docs/devices/`: `README.md` (what runs where), `install.md`, and per device `kobo/`, `kindle/` (`README.md` with
  paths, limits and a dated findings log; `setup.md`). A device's new bug or limit goes there.
- `experiments/NN-*/NOTES.md`: the measurements behind every decision (renderers, crengine, Blitz, timings, Kindle,
  Kobo, sound, ...). Full code behind the `experiments-archive` tag; `kobo-fw4` holds firmware 4.x's launcher. Never
  move a pushed tag; tag a later experiment `experiment/NN-name` just before trimming it; rerun old ones from the tag
  (`experiments/README.md`).
- Code: `engine/` (Rust, Blitz; fetched by `engine/fetch-blitz.sh`), `reader/` (Go; every build `-tags
  blitz,readium_nocloud`), `bench/` (engines behind one Go interface; `compare.sh` judges an engine against Chromium).
  In `reader/` a file's prefix says its screen: `library*.go`, `book*.go`, `panel*.go` (both); the rest is the reader
  as a whole. Device-specific code only in `reader/device/` and each host's launcher.
- `make` targets are the entry points (`check`, `test`, `e2e`, `design-update`, `kobo-*`, `kindle-*`, `tag`).

## Devices
Kobo Libra Colour, the primary target (firmware 6, `ssh kobo`); jailbroken Kindle Paperwhite 11th gen (`ssh
kindle`; sleeps when untouched: `make kindle-status`, `make kindle-wait`; long runs `nohup`, results read from a file;
clean up `/var/tmp`, it's RAM); reMarkable 2 for timings only. Our dev Dropbear is switched on from the reader's
Developer panel, never in a release. Details and history: `docs/devices/`.

## Rules for the work
- **One reader, the same on every device:** behaviour, timings, screens, settings; a difference only where a device
  lacks or forces something, written in its `docs/devices/DEVICE/README.md`. A change tried on one device is tried on
  the other before it is called done.
- **Panels are HTML templates in modern CSS** (`reader/ui/templates/`, built from `components.html`), not HTML put
  together in Go; checked by drawing (`TestScreenRenders`, `TestPanelEdges`). E-ink: refresh only what changed.
  Details: DESIGN.md, "The reader's panels".
- **Farsi only inside a book:** the interface (library, catalogues, settings, their panels and notices) is English
  only; Farsi words (`ui/words/fa.json`) and Farsi renders are for what a book shows in its own language (the dock,
  its panels, the highlight menu, the clock in the bar over a book). A new interface word needs no Farsi: its screen
  `english: true` in the spec, or the word in `english_words` on a screen a book shows too (`notice`).
- **Direction is declared, not guessed:** content takes the direction its source declares; undeclared, `<bdi>` inside
  a line or `dir="auto"` on a block; `textdir` only where Blitz falls short, with the reason in the template
  (`principles.yaml`, `TestTextSaysItsDirection`).
- **The EPUB standard, nothing of our own:** a book needs nothing from ShamsaInk that EPUB 3 (and the HTML and CSS
  it uses) doesn't define. Where the reader falls short (ruby, links, notes in place), the reader is fixed, never the
  book. Our own books (`e2e/books/`) use only standard markup and work in other EPUB 3 readers;
  ShamsaInk's extras (tap games, a word heard on its own) read only standard data or what other readers ignore
  (`data-*` attributes, metadata under a declared prefix).
- **Deciding something new in the design system:** our rules (`principles.yaml`) first, then WCAG 2.2, Material 3,
  Apple's HIG, GOV.UK, NN/g, noting where e-ink changes the answer; recommend one; draw the options (`samples.html` or
  `planned:` renders); once chosen, a rule in `principles.yaml` naming the guideline, the other options removed.
- **Testing:** a control's effect goes in the design spec, a journey gets a scenario (`docs/TESTING.md` §6). Before
  committing, `make check` and `make test`; device code also `make e2e` on the Kobo. `make e2e-sim` runs on CI; locally
  only to chase a CI failure or keep references (`SAVE=1`). A scenario runs on the simulator too (`on: sim kobo`, in CI's
  groups) wherever it can, so CI catches it; only what the simulator can't do (suspend, the launcher's watchdog) is
  `on: kobo`, the reason on its `on:` line. When the simulator gains one of those, move those scenarios over.
- **Existing tools first**, our own code only where they fall short. Code from KOReader, Plato (AGPL) or FBInk (GPL)
  is read, never copied.
- **Structural improvements welcome:** point them out when they'd pay off for the next work, with gain and risk;
  build on a yes, behaviour and pages checked unchanged on a device.
- **Everything runs in Docker,** Go included (`experiments/01-renderers/go.sh`, image `eink-go`).

## What never goes in the repo
- **Other people's books, their text, or pages drawn from them.** Test books are copied in locally (FarsiEPUB's under
  `~/Github/farsiepub/pipeline/.work/books/`). Exceptions:
  - *Buried Alive* (public domain, on FarsiEPUB): only the README's reader comparison and the read-along video's
    thumbnail in `docs/images/`.
  - Our own test books (`e2e/books/`, our text) are committed, and their pages as pictures in `e2e/refs/LANG/`.
  - Standard Ebooks (CC0): pages as pictures for the README and docs, and their covers in the README's library
    screenshot with a line saying whose they are; never their EPUBs or text.
- Key or credential files: never read them.

## Wording
- Plain language; explain trade-offs and recommend one option; measure before building, build only on an explicit yes.
- Devices by their own names: "the Kindle", "Kindle's reader", "the Kindle's own software", "Kobo's reader"; "Amazon"
  only for the company itself (its tools, a licence).
- Persian renders reversed in the maintainer's terminal: describe it in English there, show Persian only in a
  browser page.

## Git and sandbox
- Confirm every push; make exactly the git step asked; small clear commits ending with the Co-Authored-By line.
- **Sandbox** off since 2026-12-17 (`"enabled": false` in the committed `.claude/settings.json`, its rules kept:
  turning it back on is that one value); it blocked more than it helped (a proxy cutting downloads short, keys
  hidden). If it's turned back on, add once to `~/.claude/settings.json` on a new Mac:
  `{"sandbox": {"filesystem": {"allowRead": ["~/.docker", "~/Github/shamsaink", "/Volumes/KOBOeReader", "/Volumes/Kindle"], "allowWrite": ["~/.docker/buildx", "~/.docker/contexts", "~/Github/shamsaink", "/Volumes/KOBOeReader", "/Volumes/Kindle"]}}}`
- **Sonnet sub-agents** (`model: "sonnet"`) without asking for decided, precisely specified work (moves, renames,
  path fixes, rebuilds with checks, mechanical refactors, write-ups of finished results), briefed completely (no
  commits, no Kindle, outputs to check). Decisions, measurement design, the Kindle and every git step stay in the main
  session; check the report before relaying it.
