# Changelog

ShamsaInk's versions, newest first. A version is a git tag `vX.Y.Z`; pushing one builds the Kobo's and the Kindle's
packages and puts them on GitHub's Releases page. A version's section here is its release's notes. How versions are numbered and released
is at the end, under "Versions and releases".

## 0.25.0 (2026-12-24)
Narrated books marked on their covers, and a book that opens clean, with nothing of the library left behind its text.
- **Headphones on narrated books:** in the library, a small headphones badge over the corner of a cover says the book
  can be listened to; in a catalogue, that it can be downloaded with its narration (FarsiEPUB's say so; other
  catalogues have no standard way to).
- **A book opens clean:** its first page is a full refresh, so the library's covers no longer show faintly behind the
  text. The page turns after it are as smooth as before.
- **One flash, not two, for a slow book:** the "Opening…" screen of a book that takes over 3 seconds comes without a
  flash of its own.
- **Clean screen automatically, a page at a time:** in Settings, any number from every page to every 20 pages, or never,
  for light and dark mode apart (3, 5, 10 or 20 before).

## 0.24.0 (2026-12-23)
The headphones' own button, Wi-Fi that stays on once you turn it on, and a Kobo that no longer restarts after a
sleep with headphones.
- **The headphones' play/pause button** pauses and resumes the narration, on the page or on the Listening screen;
  the first press starts it from the page shown. Pressed twice quickly, it skips 15 s on; three times, 15 s back.
  On the Kobo.
- **Woken from the Listening screen, back to the book:** the Kobo woke to the Listening screen with its light off,
  as if still asleep; it now shows the book's page with the light on. On the Kobo.
- **No more restarts after a sleep with headphones connected:** Bluetooth's service on the Kobo could crash as the
  Kobo went to sleep, and Kobo's home screen, started without it later, restarted the Kobo. ShamsaInk now keeps it
  running through a sleep, starts it again if it is gone, and connects the headphones again after the wake.
- **Wi-Fi stays on once you turn it on:** after you say Turn on, it stays on for the next catalogue, dictionary or
  update check, with no wait to connect again, until the device sleeps or you leave ShamsaInk. After a sleep it is
  off, and the next action turns it on again without asking. On both the Kobo and the Kindle.
- **Wi-Fi no longer comes back after every sleep on the Kobo:** Wi-Fi that Kobo's own software had left on stayed on
  all day, ShamsaInk bringing it back after each wake, more than twice the battery while awake. Now it comes back only
  for Force Wi-Fi On in Kobo's developer settings.
- **Kobo firmware 6.1:** tried in full. Leaving ShamsaInk could, rarely, leave neither Kobo's home screen nor
  ShamsaInk on the screen until a restart; fixed.
- **No speaker in a held word's menu, for now:** the one that said just that word is gone. A book's own speakers still
  play their sounds, and Listen from here still starts the narration at the word.
- **An installer for Windows:** in PowerShell, with the Kobo or the Kindle plugged in,
  `irm https://raw.githubusercontent.com/farsiepub/shamsaink/main/install.ps1 | iex` does what `install.sh` does on a
  Mac or Linux: finds the device's drive by its name, whatever its letter, downloads and checks the newest release,
  puts it on the device and ejects it. Not yet tried on a Windows PC.
- **ShamsaInk's home on GitHub is now `farsiepub/shamsaink`;** the old address leads there.

## 0.23.1 (2026-12-20)
Left-to-right pieces in right-to-left books, in the right order.
- **A piece of text marked left-to-right keeps its signs in place:** in a Farsi book, "© FarsiEPUB" no longer shows
  as "FarsiEPUB ©". The same goes for any marked piece that starts or ends with a number, a bracket, a quote mark or a
  sign. Highlights already made stay where they were. On both the Kobo and the Kindle.
- **A long Farsi title in the top bar** is cut at its end, with "…" on the left, instead of at its start.

## 0.23.0 (2026-12-20)
Hearing of a new version without asking.
- **A new version found on its own:** once a week at most, while Wi-Fi is on for a catalogue or a dictionary,
  ShamsaInk also looks for a new version and, if there is one, offers it as Check does. It never turns Wi-Fi on or
  asks for it to do this: with Wi-Fi off, nothing happens. On both the Kobo and the Kindle.
- **Requests say the kind of device:** ShamsaInk's requests already named its version; they now also say Kobo or
  Kindle, and nothing else about you or the device.
- **No "-beta" in version numbers** from this one on. ShamsaInk is still being tested: every 0.x version stays a
  pre-release on GitHub.

## 0.22.2-beta (2026-12-17)
Asked about Wi-Fi once.
- **Wi-Fi's question once per visit:** after you say Turn on and Wi-Fi connects, ShamsaInk no longer asks again
  before each catalogue, update check or dictionary list until you leave it. Wi-Fi still goes off after each use, so
  it's on only while something needs it. On both the Kobo and the Kindle.

## 0.22.1-beta (2026-12-17)
The Kobo no longer runs flat when it can't sleep.
- **Sleep on the Kobo when the battery's readings stop:** Kobo's battery software can stop reading the battery, and
  then it refuses every sleep. The reader stayed awake behind the sleep screen until the battery was empty. Now it
  asks for a fresh reading and sleeps a few seconds later; if sleep is still refused after 30 minutes, it restarts
  the Kobo.

## 0.22.0-beta (2026-12-15)
Where a catalogue's book came from.
- **Source and Rights** on a catalogue book's page, when the catalogue gives them: where the copy was made from, by
  its site's name (Internet Archive, Wikimedia Commons, Wikisource; another site by its address's domain), and who
  may do what with it ("Public domain"). On both the Kobo and the Kindle.

## 0.21.0-beta (2026-12-14)
Narration at your own speed, on the Kobo.
- **Speed** in the Listen tab: 0.75×, 1×, 1.25× or 1.5×, the voice's pitch kept and each word still underlined as
  it's said. Each book keeps its own speed. Set it before Play.
- **The voice starts within a second** of Play, at any speed.
- **The light goes off** with the Listening screen and comes back at its level with the page.
- **The getting-started guide** says so in its Listening chapter.

## 0.20.0-beta (2026-12-13)
Listening without the page, on the Kobo.
- **The power button while a book reads aloud** puts the page away for a small player and the voice goes on: the
  cover, the chapter, how far into it, the minutes left in it, and three controls. The device sleeps
  only once the voice has stopped.
- **⏸ / ▶ plays on from the word it stopped on,** not the start of the page; **15** goes 15 seconds back or on, and
  held, to the previous or next chapter. The page buttons do the same.
- **Back to book,** or the power button again, shows the page where the voice is, still reading aloud.
- **Stop after** in the Listen tab: 15, 30 or 60 minutes, or the end of the chapter. It's off unless you set it, and
  goes back to off once it has stopped.
- **The getting-started guide** has a Listening chapter.
- On the Kindle the reader doesn't read aloud yet, so there is no Listening screen there.

## 0.19.0-beta (2026-12-12)
One odd book no longer stops the reader, and an update cut short is undone.
- **A chapter that can't be shown is skipped:** if a chapter makes the reader fail, it's left out and a notice says
  so once you turn a page; the rest of the book reads as before. A cover, a catalogue's cover or a sleep screen that
  fails no longer takes the reader with it.
- **Pictures too large to show get a note,** "Picture too large to show", in the book's language, in place of the
  picture; huge covers and pictures (over 64 MB once decoded) are no longer opened at all, so they can't run the
  device out of memory. JPEGs are still shown scaled down.
- **A damaged saved layout is laid out again,** never a crash at every open; and after an update every book is laid
  out once more, so a change in the reader always shows.
- **An update cut short by a power loss is undone** at the next start, as the design always said.
- **Other dictionaries' entries are cleaned** before they're shown (scripts, styles and anything else outside plain
  text and lists are dropped); SoheilDict's are shown as they are.
- **A book in a right-to-left language with no stated direction** reads right to left.
- **Dragging the end of a long highlight follows the finger at once,** across lines, no longer catching up a line at
  a time.
- **The getting-started guide** shows today's interface, with a footnote to try.
- **Releases are safer to build:** CI's token is read-only except for the release itself, the compiler is checked by
  its checksum, and the build images are pinned.

## 0.18.0-beta (2026-12-09)
Footnotes and sound in place, without leaving the page.
- **Footnotes open where you are:** tapping a note's number shows the note in a card beside it, in the note's own
  language and direction; tap anywhere else to close it. The page no longer turns, and notes are no longer shown
  again at the end of the chapter, as in Kobo's reader and Apple Books.
- **Speakers in a book play their sound:** a speaker beside a word or a sentence plays it once through your
  headphones, as language books have by each word. No headphones connected: the Listen tab opens, to connect them.
  The Kindle shows that it can't play sound yet.
- **Hear a single word:** in a narrated book, a held word's menu has a speaker that says just that word.
- **Boxes drawn whole:** a framed box at the top or bottom of a page, such as a question's choice, is no longer cut
  off; nor is the catalogue's "Show N books" button at the bottom of Filter.
- **Not yet:** a box kept whole with what follows it across a page (CSS `break-inside`), and the small text over a
  word (ruby), drawn beside it for now.

## 0.17.0-beta (2026-12-09)
Comics and picture books in colour on the Kobo Libra Colour.
- **Pages in colour:** a manga's, comic's or picture book's colour pages keep their colours on the Kobo Libra Colour,
  as covers do; a page of greys stays grey, and the bar, the panels and highlights over a page too. The Kindle's grey
  screen shows them in grey, as before.
- **No page turned by itself on the Kobo:** while a whole page of pictures was being drawn, the Kobo Libra Colour's
  screen sometimes reported a stylus near it with none there, and the reader took it for a tap and turned a page
  further. A stylus near the screen without touching it is no longer a tap.
- **Not yet:** text inside an SVG drawing, two pages side by side.

## 0.16.0-beta (2026-12-08)
Manga and comics, each page as its maker drew it, and a large library opened faster.
- **Fixed-layout books** (manga, comics, picture books): each page is shown whole, fitted to the screen and centred,
  without the margins and text settings of an ordinary book, and turned in the book's own order (right to left for
  manga). Contents and highlights work on them as on any page.
- **Pages made as pictures or drawings open too:** a book whose pages are pictures or SVG drawings, as many comics and
  Japanese manga are made, used to show blank pages or garbled text; each now shows as a page.
- **Small pages enlarged sharply:** a page smaller than the screen, as most publishers' are, is enlarged smoothly
  rather than blurred.
- **Less rainbow on the Kobo Libra Colour:** its colour screen shows fine grey patterns, such as manga's shading, as
  rainbow stripes; pictures in these books are softened very slightly there. The Kindle's grey screen is unchanged.
- **Not yet:** pages in colour (shown in grey, as every page), text inside an SVG drawing, two pages side by side.
- **A large library opens faster:** a book is read again only when its file has changed, so looking for new books
  among 1,000 takes a fraction of a second rather than several (4.5 s → 0.14 s on the Kobo, 22 s → 0.35 s on the
  Kindle). The first time after updating, every book is read once more.

## 0.15.2-beta (2026-12-08)
The clock over a Farsi book in Persian digits again.
- **The bar's clock follows the book:** over a Farsi book its time is in Persian digits, as it was before the
  interface became English only; in the library, and over other books, it stays in Latin digits.

## 0.15.1-beta (2026-12-08)
Covers from Standard Ebooks and Wikisource.
- **Standard Ebooks' books show their covers:** its free feed gives them in its own way (Media RSS), now read too.
- **Wikisource's covers come:** its picture servers refused the reader's requests, which didn't say what sent them;
  every request now names ShamsaInk, its version and its home page, and nothing about you.
- **A book the catalogue's site won't give** (refused, gone, not found) says so, with its HTTP code, instead of
  "Try again later": waiting won't change it.

## 0.15.0-beta (2026-12-08)
Covers in catalogues, and a limit on every cover picture.
- **Catalogues show their books' covers:** a catalogue that gives covers (FarsiEPUB's, Wikisource's) shows them on
  its books, the page you are on fetched in the background: its books' titles first, then the page once more with
  their pictures. Covers seen recently are kept, so going back to a page shows them at once.
- **A limit on cover pictures:** a cover over 2 MB or 12 megapixels, a book's or a catalogue's, is not opened (it could
  take more memory than the device has free); the book shows its title and author instead.

## 0.14.0-beta (2026-12-07)
A word's meaning in the book, and dictionaries to download.
- **Hold a word to see its meaning:** the menu by the word starts with the word as the dictionary has it and its first
  meaning. Meaning shows the whole entry by the word; a long one ends with More, which opens it on a page of its own,
  turned like a book's pages. A word the dictionary hasn't says "Not found in the dictionary". One dictionary a
  language, for words in the same language: Farsi explained in Farsi, English in English.
- **Dictionaries in Settings:** Manage lists SoheilDict's dictionaries, made from free sources (the Persian
  Wiktionary, Open English WordNet), to download over Wi-Fi or remove. Each is checked before it is used.
- **A word pressed and lifted stays chosen:** a finger on a word until it is underlined, then lifted, now chooses it
  with its menu, as a longer hold does, instead of turning the page.
- **A long title in the book's bar** stays on one line, cut with "…".
- **The Kindle:** the page comes back from sleep as touch does, so the first taps are not lost; plugged into a
  computer, the reader closes (the book's place kept) and the Kindle's own USB screen comes up, as it does under the
  Kindle's own software.

## 0.13.0-beta (2026-12-06)
A new bar and dock in a book, the dock in the book's language, and highlights that stop at a sentence's end.
- **One bar in a book:** the time at the start, the book's title in the middle, then the light, the battery and ×,
  back to the library. A long title goes on two smaller lines. The headphones are gone from both bars; the library's
  bar keeps its menu.
- **The dock in four tabs:** Navigation (where you are, a bar to go anywhere, and Back after a jump), Contents, Text
  and Listen, in the same places in every book. Text has two views, Text (size, line spacing, margins) and Page (which
  way the pages turn); Listen has Play, the volume and Disconnect, or Connect first. Reading settings and the book's
  menu are gone: everything is in the dock.
- **The dock in the book's language:** a Farsi book's dock is in Farsi, an English book's in English; the library, the
  catalogues and the bar are always in English. Settings' Language and "Follow book language" are gone.
- **Cleaning the screen:** Clean screen and Dark mode are in the Light panel; how often the page turns clean the screen
  on their own, in light mode and in dark, is in Settings, under Clean screen automatically.
- **Highlights dragged onto the next page stop at a sentence's end:** the page turns and the highlight runs on to the
  end of the sentence carried onto it (or back to the start of the previous page's last sentence), one page a drag.
- **Books translated by AI say so** in their dialogs, the catalogue's and the library's, when the book or FarsiEPUB's
  catalogue declares it.

## 0.12.2-beta (2026-12-04)
A fix for the library's right edge.
- **The covers end under the menu:** in the library and the catalogues, the last column of covers ended past the icons
  of the bar above it, and in Reading the bar of how much is read beside the last cover went further still. Both now
  end under the menu icon, and the covers stay in place when you change between Reading, New, Finished and All.

## 0.12.1-beta (2026-12-04)
A fix for the page buttons.
- **Page buttons pressed quickly turn pages only** (Kobo): pressing a page button again while the page was still being
  drawn could open the bars at the top and bottom, as a tap at the top of the page does. Each press now turns a page.

## 0.12.0-beta (2026-12-03)
A catalogue's book downloaded from its dialog, with its narrated copy when there is one.
- **Twelve books a page in a catalogue,** four by three as in the library: the button under each book is gone, and a
  tap on a book opens its dialog, where it is downloaded and then read. The dialog stays open while it downloads,
  showing how much has come.
- **Each download says its size:** a book's dialog shows how large its file is before it is downloaded.
- **Narrated books from FarsiEPUB:** a book with a narrated copy offers both, EPUB and EPUB + Audio, each with its size,
  and says how long the narration is. With the book already here, Add audio fetches the narrated copy in its place: the
  same book, where you were in it kept.
- The library's book dialog counts megabytes as the catalogues do (a million bytes), so a book's size reads the same on
  both sides.

## 0.11.0-beta (2026-12-03)
The book's cover as the sleep screen, highlights changed where they are, and how much is read beside each cover in
Reading.
- **The cover as the sleep screen:** Settings' new Sleep screen row chooses Custom (the sleep folder's screens, as
  before) or Cover: the open book's cover, in the library the last book read's, shown whole and centred, in colour on
  the Kobo Libra Colour. A book with no cover picture, or its cover set to Words, sleeps behind its cover of words, as
  the library shows it.
- **Highlights changed where they are:** a tap on a highlight selects it, with a bracket at each end and its menu
  under it; drag a bracket to move that end word by word, and past the bottom or top of the text to carry on onto the
  next or previous page. Choosing words starts sooner: a finger held still for 0.6 s.
- **How much is read, in Reading:** a thin line beside each book's cover, filled from its foot, says how much of it is
  read. The other filters' covers stay bare.
- **Listen in a book with no narration** now says so when tapped ("This book has no narration."), instead of doing
  nothing.
- Dialogs and menus no longer leave a square of paper outside their rounded corners (black ones in dark mode).

## 0.10.0-beta (2026-12-03)
The engine on Blitz's latest release, v0.3.0-beta.6: italics drawn as italics, and paragraphs the old one cut short
shown whole. A catalogue's books as the library's tiles.
- **A catalogue's books as the library's tiles:** four a row and two rows a page, each the size and shape of the
  library's, a cover of the book's own words with its button under it; switching between Library and Catalogues shows
  one grid.
- **Italics slant forward:** the italic of a book whose font has no italic face of its own (every book in the reader's
  fonts) leaned backwards, so it looked like another typeface; it now slants as printed italic does.
- **Paragraphs shown whole:** a paragraph whose CSS opens it with a box of its own (Standard Ebooks' colophon, a rule
  above each paragraph) lost its text after that box; it now reads as in a browser. Text set straight beside paragraphs
  (the Internet Archive's "estimated N% accurate" line above a scanned page) is now part of the page: it can be chosen and
  highlighted, and the page breaks count it.
- **A word broken across two lines** is chosen line by line, each part with its own box; before, it was one word whose
  box sat on its first line.
- A highlight made before this version in such a paragraph, or on such a word, may no longer match its words; it is
  set aside, not lost (`highlights/*.unplaced.json`).
- **Mixed directions unchanged:** a line's trailing space after text of the other direction still goes to the line's
  end (Unicode's rule L1), by our Parley patch, kept until a Blitz release brings Parley 0.14, which has the rule itself.
- The interface's boxes may sit a pixel apart from before; nothing else in it changes.

## 0.9.0-beta (2026-11-24)
The library's covers in colour on the Kobo Libra Colour.
- **Covers in colour:** on the Kobo Libra Colour the library shows each book's cover in its own colours; a panel or a
  dialog opened over the covers hides them cleanly, and dark mode leaves them as they are. The Kindle, with no colour,
  shows the same covers in grey. Covers made before are made again once, in the background, the first time the
  library is opened.
- **The covers line up with the top bar:** the first cover starts and the last ends at the page's margins, where the
  bar, the filters and the pager do.

## 0.8.0-beta (2026-11-24)
The library as a shelf of covers, and a catalogue's books as covers too, with Browse and Filter.
- **Covers:** the library shows each book as its cover, twelve a page: the book's own cover picture, made once in the
  background the first time the library sees it, or, for a book with none, a cover of its own words, the title as
  large as a printed cover's and the author under it, in a frame. Nothing else is on a tile.
- **A book's dialog:** a finger held on a book opens one dialog in place of its menu and its details: its language,
  when it was published, its size, how far you have read it, with Mark as finished or Mark as new, its cover as its
  picture or its words, and Remove (asked first).
- **A catalogue's books as covers:** nine a page, each with its button under it (download, how much has come, then
  Read). A tap on a cover opens the book's dialog: its language, year, publisher, subjects and summary, and the same
  button. More books: › on the list's last page.
- **Browse and Filter** in a catalogue: the list icon shows its sections as rows, one place at a time, a section of
  sections with its way back; the funnel, only where the catalogue offers filters, shows them as chips, those in force
  under the title with an × each, and Clear all. The menu of catalogues hangs from its dropdown.
- **Text in its own direction:** a chapter's name in the contents reads from its own start (a Farsi name in an English
  book); a catalogue's summary or a book's details that do not say their language follow their own letters
  (FarsiEPUB's English summaries of Farsi books no longer run right to left).
- **Low battery:** the battery's warning icon alone, the same on every device; the red on the Kobo's colour screen is
  gone (it once turned a word on the page red).
- **Sleep screens:** the quote layout is gone; a file that asks for it is drawn as a title.
- **Fixes:** a page with a few books starts them at the top left, where taps reach them (they sat in the middle, their
  tap areas at the top). In a book, a finger that slips while pressing a button of the Light or Sound panel leaves the
  panel open, as the library already did. A catalogue's page asked for while Check for updates also waited for Wi-Fi
  is now read. Closing a dialog over a panel no longer leaves that panel's icon filled in the bar.

## 0.7.0-beta (2026-11-22)
Right-to-left books in English read more naturally.
- **Hebrew, Arabic, Urdu and other right-to-left books:** with the menus in English (these languages have no words of
  their own in the reader yet), the bar, the dock and the panels are now laid out left to right, as English is
  everywhere else; before, they were mirrored, with the back arrow on the right and icons after their words. The
  book's own parts still follow the book: its pages and page turns, the progress bar (filled from the right, its
  chapter arrows pointing the reading way) and the order of its contents. Farsi books are unchanged: their menus are
  in Farsi, right to left.

## 0.6.0-beta (2026-11-22)
Books from catalogues, over Wi-Fi: no computer or cable.
- **Catalogues** (Kobo and Kindle): the cloud in the library's bar shows FarsiEPUB's library, built in, and any other
  catalogue you add. Wi-Fi is asked for when it is off, and turned off again when you leave the catalogues and no
  download is running.
- **Get a book in one tap:** each book's button downloads it, shows how much has come, then becomes **Read**, which
  opens it. The book is in your library too, in a folder of its catalogue's name; a book downloaded again later (a new
  edition) goes over the same file and keeps your place and highlights. Downloads go on while you read or switch back
  to the library.
- **Sections:** a catalogue organised in sections (by author, by subject...) is browsed by tapping them. A second
  button beside the catalogue's name switches between its sections; the catalogue chosen again in its own menu goes
  back to its main page. Going back is instant, and the last list read shows at once, even offline.
- **Other catalogues:** a `catalogues.json` file in the reader's folder (`.adds/shamsaink` on the Kobo, `shamsaink` on
  the Kindle), copied over USB, adds them: `[{"name": "Ebooksgratuits", "url": "https://www.ebooksgratuits.com/opds/"}]`.
  OPDS 1 catalogues work, and plain Atom feeds that attach their EPUBs (Standard Ebooks' new releases,
  `https://standardebooks.org/feeds/atom/new-releases`). Not yet: catalogues that need a login (Standard Ebooks' full
  one), search, and OPDS 2 (the Internet Archive's).
- **The library's bar:** Library and Catalogues are two icons, books and a cloud; tap the side you are on to see its
  name.
- **The library's pages line up:** turning a page no longer moves the rows up a little.
- **Settings say what they do:** each setting has a short grey line under its name (Sleep after, Follow book
  language, Reverse page buttons; Clean screen automatically in a book's Reading settings).

## 0.5.3-beta (2026-11-22)
Fixes in the library, and headphones that connect properly on the Kobo.
- **Right-to-left books in the library, whatever their language:** an Arabic, Urdu, Hebrew or other right-to-left
  book's row is laid out from the right, as a Farsi book's always was (before, only Farsi's were; the others were set
  as English rows). The same for a book's details and the question before removing it.
- **A page of the library holds every book that fits:** the last row that fit used to go to the next page, leaving
  its room empty (in every language).
- **Mark as new:** in a book's menu, in place of Start again; the book goes back to New, its place forgotten. A
  finished book opened from the library starts again from its beginning, and Mark as not finished is gone.
- **Headphones connect for music** (Kobo): headphones also paired with a phone could connect to the Kobo only as a
  headset for calls, and the reader took them for connected with no sound. The reader now asks for their music
  channel and uses only that.
- **Quicker on the Kobo:** its second core is on while you read (Kobo's own interface switches it on, and the reader
  stops that interface): page turns about 7% quicker, books open 10–15% sooner, the battery's use the same.
- The library's bar shows **Library | Catalogues**: Catalogues, to get books from FarsiEPUB and other catalogues,
  comes in the next version.

## 0.5.2-beta (2026-11-21)
Books open sooner.
- **A book opens from the library about 0.2–0.3 s sooner** (Kobo and Kindle): a new book 0.8 s on the Kobo (was 1.1),
  a book reopened 0.7 s (was 1.0); on the Kindle 0.7 and 0.6 s (were 0.9 and 0.8). Leaving a book for the library is
  quicker too. The touch screen and the buttons are now taken once, not let go and taken again at every switch, and
  the opening screen is no longer read again at every open.
- **Less memory while reading:** 81 MB on the Kobo, was 98.
- **Nothing left running after the reader** (Kindle): when the reader was stopped by an update or a restart, its
  listener for the Kindle's sleep stayed behind.

## 0.5.1-beta (2026-11-21)
Three fixes, found while timing ShamsaInk against the other readers.
- **Dark mode cleans the screen again** (Kobo and Kindle): in a book, dark mode's "Clean every" was ignored, so its
  pages were never cleaned with a full refresh, and the Light panel's switch could start from the wrong state.
- **Contents open at the start of a part:** a part chosen in Contents ("I" under "A Scandal in Bohemia", say) opened
  several pages into it.
- **The charging sign at 100%** (Kindle): on a wall charger and full, the battery showed no charging sign.

## 0.5.0-beta (2026-11-21)
Your books keep their place: copied, moved, renamed or updated.
- **Each book is remembered** (Kobo and Kindle): a book moved to another folder, renamed, or replaced by a new edition
  (a fixed version of the same book) keeps its place, its highlights and its finished mark. A new edition opens about
  where you were; a highlight whose words are no longer where they were is kept aside, not drawn in the wrong place.
- **Identical copies are one book:** two copies of the same file show once in the library, and its details say how
  many. Removing it removes every copy. Before, removing one copy also deleted the other's place and highlights.
- **Dark mode follows the device** until you choose one in the Light panel: on the Kindle, its own Dark Mode at each
  start; on the Kobo, light.
- **Faster page turns in the Kindle's Dark Mode:** about 380 ms from your finger to the ink, from 900.
- **Memory** (Kobo): leaving ShamsaInk no longer leaves Kobo's web view helpers behind (about 15 MB each time, until
  the Kobo restarted).

## 0.4.0-beta (2026-11-20)
Updates over Wi-Fi: the first version that can update itself.
- **Updates over Wi-Fi** (Kobo and Kindle): Settings, Updates, Check looks for a newer version and, on Update, downloads
  it, checks it is ours (signed), installs it and restarts on it; if the new version does not start, the previous one
  is put back and says so. Wi-Fi is asked for first when it is off, and turned off again after; nothing is checked by
  itself. Your books, places, highlights and settings are not touched. This version is installed by USB, as before;
  the ones after it can come over Wi-Fi.
- **Words chosen by accident** (Kobo): a swipe, or a finger left a moment on the page, could select a word, as the Kobo
  reports one touch as many. One touch is one touch now.
- **Opening ShamsaInk twice by accident** (Kobo): a double tap on ShamsaInk's row in More could start it twice, and the
  Kobo restarted. The second tap is ignored now.
- **Dialogs:** the main button has its icon before its word, Remove's a trash can.

## 0.3.6-beta (2026-11-16)
Sleep screens without a lone last word.
- **Sleep screens:** an explanation, a title or a quote never ends on a line of one word: the word before it comes
  down with it.

## 0.3.5-beta (2026-11-16)
FarsiEPUB's logos, every gap on the golden ratio from the star's points.
- **Logos:** the opening screen, the Kindle library's cover and the sleep screens' signature use FarsiEPUB's latest
  logos: every space is still a golden step, now measured from the star's points to the letters, so the name sits a
  little closer to the star in the stack and "by FarsiEPUB" a little closer to the name in the signature.

## 0.3.4-beta (2026-11-16)
FarsiEPUB's logos on the golden ratio.
- **Logos:** the opening screen, the Kindle library's cover and the sleep screens' signature use FarsiEPUB's new logos,
  every size a step of the golden ratio (1.618) from the star, so the star leads: the stack's name smaller, the
  credited logo's name smaller and its "by FarsiEPUB" a step under it.
- **Couplet sleep screens:** the same ratio down from the poem: the poet and the explanation a little smaller, the
  spaces between the verses, around the rule and above the signature tighter. Long explanations take a line less.
  The signature's "by FarsiEPUB" stays 18 pixels high, the least that reads well on these screens.

## 0.3.3-beta (2026-11-16)
A fix to 0.3.2-beta on the Kobo Libra Colour.
- **A red word at low battery:** with the battery at 15% or less and off the charger, opening the menu (its bar shows
  the battery in red) left the word under the battery's spot red once the menu had closed. The red now goes with
  the bar.
- **For development:** CI also plays a scenario with the battery low; every build, on the Mac and on CI, uses the same
  Go (1.27.4).

## 0.3.2-beta (2026-11-16)
FarsiEPUB's new logos, and fixes to text that mixes directions.
- **FarsiEPUB's new logos:** the opening screen, the sleep screens' signature and the Kindle library's cover for
  ShamsaInk are drawn from FarsiEPUB's new brand files.
- **Mixed directions:** where a line breaks inside an English phrase in a Farsi paragraph (or a Farsi phrase in an
  English one), the space at the break no longer opens a gap inside the line; it goes to the line's end, as in a
  browser. Paragraphs marked `dir="auto"` take their direction from their own text.
- **Lists in right-to-left books:** the bullets and numbers are on the right, where the items start.
- **Readium's go-toolkit 0.16.2,** built with its new `readium_nocloud` tag (contributed from ShamsaInk), in place of
  our own trimmed copy: the same size, nothing else changes.
- **For development:** every simulator scenario at once (`make e2e-sim-all`); a device test run starts from its own
  places and highlights and puts the owner's back after; CI builds once beside the checks, then tests on that build.

## 0.3.1-beta (2026-11-12)
Fixes to 0.3.0-beta: the leaving screen, and every library's licence in the package.
- **Leaving always in English:** "Exiting…" now shows in English whatever book was read last, as the library is; after
  a Farsi book it showed in Farsi.
- **Every library's licence in the package:** `licenses/THIRD-PARTY-LICENSES.md` has the licence and copyright notices of
  each of the 204 Rust crates and 15 Go modules built into the reader, and of Go's, Rust's and musl's own libraries,
  made from the build itself (cargo-about and `go list`). NOTICE now says that Blitz is built with two changes of
  ours (`engine/patches/`), that go-toolkit is trimmed, and that Symphonia (narration's audio) is MPL-2.0 as Stylo.
- **Tried on:** a Kobo Libra Colour (firmware 6.0) and a Kindle Paperwhite 11th gen (firmware 5.19.2, jailbroken).
- **For development:** our own test books, written for the tests (Farsi with a narration by a tone, English, Hebrew,
  Arabic and Urdu; `e2e/books/`), so every scenario in CI runs with nothing downloaded; CI runs them in four groups at
  once; the Kindle's development SSH is our own (KOReader no longer needed); `docs/LANGUAGES.md`, what the reader
  does for each language.

## 0.3.0-beta (2026-11-12)
Sleep fixed on Kobo firmware 6, and books in Hebrew, Urdu and more of the right-to-left languages.
- **Sleep on firmware 6:** in 0.2.0-beta, putting the Kobo to sleep in ShamsaInk could leave its Wi-Fi (and Bluetooth)
  dead once you left ShamsaInk, until the Kobo was restarted. Now Wi-Fi and Bluetooth go off for the sleep and come
  back a few seconds after waking, as with Kobo's own sleep. A Kobo on its charger stays awake behind the sleep screen,
  as it should (it tried to sleep again and again), and the charge light no longer stays on after the charger is out.
- **Hebrew and more Arabic-script languages:** Hebrew books no longer show empty boxes, and Urdu, Pashto, Sindhi and
  the other Arabic-script languages get their own letters (two new fonts: Frank Ruhl Libre and Noto Naskh Arabic).
  Their pages turn right to left even when the book does not say so.
- **The interface mirrored for them:** a Hebrew, Arabic or Urdu book has the bar, dock and contents laid out right to
  left, as a Farsi book has, with the words in English.
- **The light kept on leaving:** a level or warmth set in ShamsaInk now stays when you go back to Kobo's interface,
  where Kobo used to set its own again.
- **Leaving:** on the Kobo, ShamsaInk's mark and "Exiting…" while Kobo's home screen comes back (8 to 10 s),
  where the screen was blank or still showed the library. (On the Kindle its own screen is back at once.) Leave is now
  in the library's menu only: from a book, the bar's arrow goes back to the library first.
- **Tried on:** a Kobo Libra Colour (firmware 6.0) and a Kindle Paperwhite 11th gen (firmware 5.19.2, jailbroken).
- **For development:** sleep is now tested on the Kobo itself, woken by its clock's alarm (`sleep`, `sleep-more`,
  `sleep-narration`); reopening ShamsaInk right after leaving it no longer restarts the Kobo, and a test's settings no
  longer stay in ShamsaInk after it (one had every sleep woken after 20 s).

## 0.2.0-beta (2026-11-12)
For Kobo's new firmware: ShamsaInk now runs on Kobo firmware 5 and 6, which Kobos install by themselves, and no longer
needs NickelMenu (which does not run there).
- **Starting it:** a row of its own in Kobo's More tab, with ShamsaInk's mark. The installer puts it there; after a
  Kobo firmware update, run the installer again to bring the row back (books, settings and highlights stay).
- **Installing:** the same one command over USB. It also keeps ShamsaInk's books and files out of Kobo's own library
  (`ExcludeSyncFolders` in Kobo's settings, left alone if you set your own). Uninstalling removes the row the next time
  the Kobo restarts.
- **Reads along on firmware 6:** Bluetooth headphones connect from the Sound panel in about a second, through Kobo's
  new Bluetooth and sound (BlueZ and PulseAudio).
- **Settings:** Sleep after comes first.
- **Tried on:** a Kobo Libra Colour (firmware 6.0) and a Kindle Paperwhite 11th gen (firmware 5.19.2, jailbroken,
  unchanged).
- **No longer supported:** Kobo firmware 4.x. 0.1.0-beta stays for it (`install.sh` says how on a 4.x Kobo).
- **For development:** dev mode (a `dev/` folder beside the reader) shows a Developer panel with an SSH server of our
  own (Dropbear, built static; `make kobo-dev-ssh`), which stays up through a USB connection. Never in a release.

## 0.1.0-beta (2026-11-11)
The first public beta: an EPUB reader for e-ink devices, Farsi first. It is early, tried on two devices, and we would
like to hear how it does on yours (contact@farsiepub.org, or an issue here). More on
[farsiepub.org/shamsaink](https://farsiepub.org/shamsaink/), with a two-minute tour.
- **Right to left, properly:** joined letters and a browser's line breaks for Farsi; any EPUB, English left to right.
- **Quick:** fast to open, and pages turn without flashes.
- **Yours to adjust:** text size, highlights, dark mode, light and warmth.
- **Reads along:** each narrated word underlined as it is spoken, with Bluetooth headphones on the Kobo.
- **Sleep screens:** a poem from FarsiEPUB, or your own pictures.
- **Tried on:** a Kobo Libra Colour (firmware 4.46, with NickelMenu) and a Kindle Paperwhite 11th gen (firmware 5.19.2,
  jailbroken). Install with one command over USB (`docs/devices/install.md`); `install.sh uninstall` removes it.
- **Known:** no sound on the Kindle yet (Amazon's software drops Bluetooth headphones after 20 minutes unless its own
  player is playing), so read-along with sound is on the Kobo only. Other Kobo models, PocketBook and reMarkable are not
  tried yet.
- **Since 0.0.3:** nothing a reader sees; the README and its video.

## 0.0.3 (2026-11-08)
Read-along on the Kobo, made for daily use; before the beta still, for the maintainer's devices.
- **Leaving after Bluetooth:** back to Kobo's home screen, no more restart: the cause found in Kobo's Wi-Fi/Bluetooth
  driver and stepped around (KOReader's and Plato's exits too, once ShamsaInk has been opened in a boot).
- **Headphones:** in the bar on the Kobo; the Sound panel connects them (Bluetooth switched on if
  it is off, Kobo's stuck Bluetooth restarted if need be) and disconnects them, and sets the narration's volume, kept
  per pair.
- **Listening:** no more glitches (the next part decoded ahead; a larger buffer for Kobo's player); a clean start (the
  first word underlined at once, the voice once the headphones are awake); the page turns inside a sentence or
  paragraph that runs onto the next page, a little early; cleaning every Nth page counts the pages the narration turns.
- **Icons:** play starts listening (the dock, the word menu, in every book); headphones are the device's sound.
- **The library:** a long title cut with "…" before its progress bar.
- **Fixed:** a sleep screen file macOS leaves beside one copied from a Mac (`._name`) is skipped, as the library does.
- **For development:** NickelMenu's Toggle SSH (`make kobo-dev-ssh`), SSH without KOReader; the Kindle's end-to-end
  tests run with its own Dark Mode on.
- **Known:** the narration logs its pauses and decoding times while we watch it (`reader.log`); Kobo's player still
  stalls briefly every few seconds, covered by its buffer.

## 0.0.2 (2026-11-07)
Before the beta still, for the maintainer's devices: the Kobo Libra Colour (firmware 4.46) and now the jailbroken
Kindle Paperwhite 11th gen (firmware 5.19.2).
- **The Kindle:** ShamsaInk in the Kindle's own library (a scriptlet, its cover), Amazon's framework paused while it
  runs and resumed after; the same reader as the Kobo's: the library, books, highlights, Light (level and warmth through
  the Kindle's own), dark mode kept apart from the Kindle's, the sleep screen when the Kindle sleeps and the page back
  on waking, the watchdog. Not on it yet: Listen (a notice says so), page buttons (it has none). KOReader's plugin, the
  way it ran before, is gone.
- **Installing:** one command over USB for both, `install.sh` (the Kobo's package as `KoboRoot.tgz`; the Kindle's
  unpacked onto its drive, its jailbreak checked); `install.sh uninstall` removes it after a typed yes; one page,
  `docs/devices/install.md`.
- **The library:** a getting-started guide on a fresh install; "No books here", and where books go when there are none;
  hidden files (a Mac's `._`) left out; the NEW tag centred.
- **Sleep screens** from YAML only (`sleep/*.yml`), a picture when a screen names one; **Sleep after** 5 to 60
  minutes (no never), on the Kindle too.
- **The bar:** the battery follows the charger at once, the clock the minute, on both devices.
- **Reading:** line spacing in steps of 0.1; a page button with the bar, the dock or a panel open closes it and turns
  the page; a dialog for deleting a book, and the notice where Listen has no player; the opening screen held 1 s, not 2.
- **Fixed:** a tap could land at 0,0 after moving between the library and a book (the touch screen read afresh without
  the finger's last place); on the Kindle, after a crash the reader's page stayed in the status bar's strip.
- **Tested:** the end-to-end scenarios run on the Kindle too (`make e2e DEVICE=kindle`), its screens checked at its
  size.

## 0.0.1 (2026-11-06)
The first tagged build, before the beta: for the maintainer's Kobo Libra Colour (firmware 4.46) only. Not for anyone
else yet: the beta (`v0.1.0-beta`) is when a user can install it and read for a week (`docs/PLAN.md`, "Releases").
- **What it is:** an EPUB reader for the Kobo, started from NickelMenu, with Kobo's own interface stopped while it
  runs. The library (text rows), the book's pages drawn by our engine (Blitz), Farsi and right-to-left books done
  properly, Contents, highlights, Light (level, warmth, dark mode), Text, Reading settings, the sleep screen, the
  page buttons, sleep after idle minutes, and read-along (experimental: narrated EPUBs over Bluetooth headphones;
  leaving the reader after Bluetooth reboots the Kobo, Kobo's own bug).
- **The version** shows at the end of Settings, small and grey, and as the first line of `logs/reader.log`.
- **Installing:** the package goes on as `.kobo/KoboRoot.tgz` over USB, or over SSH (`docs/devices/install.md`).
  NickelMenu is needed. An install over an older one keeps the settings, places, highlights and books.

## Versions and releases

The same pattern as rtlbook's and FarsiEPUB's: a version is a git tag `vX.Y.Z`. Like FarsiEPUB's, the number lives only
in the tag; the build writes it into the binary (`shamsaink -version`, the first line of `reader.log`, the package's
`VERSION`), so there is nothing to bump.

### When the version changes

- **Before the beta, `v0.0.x`:** a build worth keeping or installing from a release (on the maintainer's devices).
  Every one is a pre-release on GitHub.
- **`v0.1.0-beta`** was the first public beta (2026-11-11), the betas up to `v0.22.2-beta` named so; from `v0.23.0`
  (2026-12-20) no suffix, every `0.x` still a pre-release on GitHub.
- **After it**, a new middle number (0.1.0 → 0.2.0) for something a reader notices: a feature, a screen, a setting, a
  device; a new last number (0.1.0 → 0.1.1) for a fix that changes none of that. **No release** for docs and tidying.
- **`v1.0.0`** is the stable release (`docs/ROADMAP.md`, "Toward 1.0").

### How to release

```bash
# add the version at the top of this file (its section is the release's notes), and commit
make e2e-sim                           # when the design spec or a scenario changed: the screen walk, as CI runs it
git push origin main                   # then wait for CI to pass on it (gh run watch)
make tag V=0.0.1 NOTE="What changed"   # tag v0.0.1: the note, then the commits since the last tag
git show v0.0.1                        # check it
git push origin v0.0.1                 # GitHub runs the checks again, then builds and publishes the release
```

`make tag` (`reader/scripts/release.sh`) only tags a clean `main` with a version newer than the last, that is
`origin/main` and that CI has passed (2026-11-08: v0.0.3 was first tagged on a commit whose screen walk failed, and its
release was never built). It never pushes, and reminds you when this file has no entry for the version.

The release (`.github/workflows/ci.yml`, the job `release`) has a package per device and their `.sha256`:
`shamsaink-vX.Y.Z-kobo.tgz`, whose paths start at the Kobo's root, so it installs two ways
(`docs/devices/install.md`): over USB by `install.sh` (since 0.2.0-beta the folder copied and the launcher given to
Kobo as `.kobo/Kobo.tgz`; before, the whole package as `.kobo/KoboRoot.tgz`), or over SSH with `make
kobo-release-install V=X.Y.Z`; and `shamsaink-vX.Y.Z-kindle.tgz` (2026-11-07), whose paths start at the Kindle's drive, unpacked onto it
over USB.
