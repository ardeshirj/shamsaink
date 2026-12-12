# Languages (2026-11-12)

What ShamsaInk does for a book's language, language by language: the font its text is drawn in, which way its pages
turn, what language its menus and panels are in, and how each is tested. For the same in a reader's words, see
FarsiEPUB's ShamsaInk page.

## In short
- **Any language** opens: its text is drawn by the engine (Blitz) with the book's own CSS. The fonts the reader brings
  cover Latin, Greek and Cyrillic (DejaVu), Farsi (Parastoo), Hebrew and Yiddish (Frank Ruhl Libre), and the Arabic
  script's other languages (Noto Naskh Arabic). A font the book's CSS names is used when the reader has it (an Arabic
  book asking for Noto Naskh Arabic gets it by name).
- **Right to left:** a book's stated direction (`page-progression-direction` in its OPF) is followed. With none
  stated, a book whose one language is written right to left turns its pages right to left (the list below).
  Its text too: a document whose root states no direction (`dir`) is set right to left when the book's one language
  is written right to left, as Readium does, a browser default the book's own `dir` and CSS override (2026-12-11:
  `writesRTL`, the engine's `RTL_UA_CSS`). From its language alone, not its page order: an English manga turning its
  pages right to left keeps its text left to right.
- **Mixed directions in a paragraph** (an English title in a Farsi sentence): Unicode's bidi algorithm, as in a
  browser, Chromium's lines included: a line broken inside the other direction's words keeps its last space at the
  line's end (Unicode's rule L1, a Parley patch: `engine/patches/parley-trailing-whitespace.patch`, 2026-11-13). A
  paragraph marked `dir="auto"` takes its direction from its first strong letter, as in a browser (`engine/src/lib.rs`,
  `OUR_UA_CSS`, 2026-11-13; before, it took the book's).
- **The interface** has words in English and Farsi: the library, the catalogues and the bar over a book in English
  (no setting since 2026-12-06; Settings → Language was built and dropped that day, its hidden `language` key in
  `settings.json` on 2026-12-07; before, "Follow book language" set it from each book and the library was always
  English). The open book never changes it. A book's own parts take its direction whatever the interface: its pages, the
  dock's progress row, its contents (since 2026-11-22; before, English mirrored). In the library each book's title and
  author are in their own direction (a right-to-left language's from the right, since 2026-11-22; before, Farsi's
  only), the share read or a tag in one column (since 2026-11-23: the principle "The interface's frame, the content's
  direction", `reader/design/spec/principles.yaml`). **The dock is in the book's language** (its tabs, Navigation's row,
  Contents, Text, Listen; English for a book in a language with no words of ours), its tabs in the same places in both.
- **Read-along** (EPUB media overlays) does not depend on the language: words are highlighted by the SMIL's ids and
  times. On the Kobo only (the Kindle has no sound of ours yet).

## Language by language

| Language | Codes (`dc:language`) | Book text in | Pages, with no stated direction | Interface | Tested |
|---|---|---|---|---|---|
| Farsi | `fa`, `per`, `fas` (a book with no language but a title in the Arabic script: its dock only) | Parastoo | right to left | Farsi | unit tests; kept renders of every screen in `fa`; e2e on our own `fa-basics` (`rtl-fa`: pages, contents, a highlight; `walk-fa`, `follow-language`; read-along by a tone at word, sentence and paragraph, `readalong-granularity`; simulator, Kobo, Kindle; the simulator's pages committed as pictures) |
| Arabic | `ar` | Noto Naskh Arabic | right to left | English | unit tests; kept renders of a right-to-left book in English (`rtl-book`); e2e on our own `ar-basics` (`languages/rtl-ar`: pages, contents, a highlight, the bar; simulator, CI's languages group) |
| Urdu | `ur` | Noto Naskh Arabic (Naskh, not Nastaliq) | right to left | English | unit tests; kept renders of a right-to-left book in English (`rtl-book`); e2e on our own `ur-basics`, with **no direction stated** (`languages/rtl-ur`: pages and paragraphs right to left from the language alone) |
| Pashto, Sindhi, Sorani Kurdish, Uyghur | `ps`, `sd`, `ckb`, `ug` | Noto Naskh Arabic | right to left | English | unit tests (direction); fonts' coverage checked (experiment 15) |
| Hebrew | `he`, `iw` | Frank Ruhl Libre (vowel points included) | right to left | English | unit tests; kept renders of a right-to-left book in English (`rtl-book`); e2e on our own `he-basics` (`languages/rtl-he`: vowel points, the bar's back arrow) |
| Yiddish | `yi` | Frank Ruhl Libre | right to left | English | unit tests (direction) |
| Dhivehi, Syriac | `dv`, `syr` | no font of ours (the book's own, else boxes) | right to left | English | unit tests (direction) |
| Several, Farsi among them | `fa` with others | as each language above (`lang` on the words) | the book's stated direction, else left to right | Farsi | e2e on our own `mixed` (`languages/rtl-mixed`: English, numbers, an email and a URL inside Farsi sentences; Arabic, Hebrew and Urdu words quoted; Farsi inside an English paragraph; `dir="auto"`; a highlight across a change of direction) |
| English and other left-to-right languages | anything else | DejaVu Serif or Sans, as the book's CSS asks | left to right | English | everything else; e2e on our own `en-basics` (`walk-en`) |

A book listing more than one language has no direction from them (Readium's rule): its stated direction, else left to
right. Farsi among them still puts its dock in Farsi.

## Where it is decided (for changing it)
The lists are in several places and nothing yet checks them against each other: a new language is added to each.

| What | Where |
|---|---|
| The interface's words | `reader/ui/words/en.json`, `fa.json` (`reader/ui/words.go`: `SetLanguage`, `SetMirrored`, `RTL`) |
| The interface for a book | `reader/lang.go` (`languageCode`, `bookLanguage`), `reader/bookmenu.go` (`applyLanguage`); the library: `reader/libraryview.go` |
| Which book is Farsi | `reader/book.go` (`persian`), `reader/library/shelf.go` (`LangCode`, `Lang`) |
| Pages' direction | `reader/lang.go` (`rtlLanguages`, `readsRTL`): adds `ur ps sd ckb ug yi dv syr` and Farsi's old codes to Readium's `ar fa he` |
| A script's font first | `engine/src/lib.rs` (`BookScript::from_lang`: `he iw yi` Hebrew, `ar ur ps sd ckb ug` Arabic; `fallback_fonts`, `font_context`) |
| The fonts themselves | `reader/fonts/README.md` (files, versions, licences, hashes) |
| A title's language in the library | `reader/ui/ui.go` (`textLang`: every Arabic-script title marked Farsi) |

## Known gaps
- **Interface words** in Farsi only besides English: Arabic, Urdu and Hebrew readers get English (left to right).
- **Urdu in Nastaliq**, what its readers expect: waits for a timing on the Kobo (the slowest script to shape, lines
  twice as tall; experiment 15).
- **The Kindle:** the Hebrew, Arabic and Urdu books not tried on it yet (same binary and fonts as the Kobo; their scenarios are `on: kindle`).
- **Tests:** our own books (`e2e/books/`, 2026-11-13) cover Farsi (narrated), English, Arabic, Hebrew and Urdu (no
  direction stated) and several languages in one book (`mixed`, 2026-11-13: both directions in one paragraph). Their
  Arabic, Hebrew and Urdu text is not yet checked by a reader of those languages.
- ~~A book with no direction stated has its paragraphs laid out left to right~~ (found 2026-11-13, `ur-basics`): its
  pages turned right to left but a paragraph's short last line sat at the left. Fixed 2026-12-11: its text set right
  to left from its language (above).
- **Found, not changed** (experiment 15): a Farsi book asking for `sans-serif` gets DejaVu Sans's Arabic letters
  before Parastoo's; the library marks every Arabic-script title as Farsi (`textLang`).
- ~~devtest's `close` on a right-to-left book with the interface in English taps the bar's menu~~: gone by 2026-11-13,
  `close` leaves the Hebrew, Arabic and Urdu books by the bar's back arrow.
