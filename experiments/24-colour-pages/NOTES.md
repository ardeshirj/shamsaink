# Experiment 24: a fixed-layout book's pages in colour (Kobo Libra Colour), 2026-12-08

Every page was drawn grey, a colour comic's too; only the library's covers and the opening and sleep screens were shown
in colour (experiment 19). The question: what colour pages cost on the Kobo, and how they look.

## The prototype (branch `colour-pages`)

The engine already paints a page's pictures in colour (vello_cpu, RGBA) and made them grey only at the end. Now, for a
fixed-layout book on a colour screen, it also keeps the colours (`Book::draw_colour`, `be_draw_colour`,
`DrawColour`): the pictures' colours on white, the page's text put in (a pixel darkened by text keeps its hue, scaled),
white around the page. A page counts as colour when one pixel in a thousand has its channels more than 24 apart (more
than a grey JPEG's noise); a page of greys, a black-and-white manga's, is shown grey as before, its colours not kept.

The reader keeps a page's colours with its buffer (`drawn.rgb`) and shows them as the library shows its covers
(`Screen.ShowPatched`): wherever the screen still has the page's grey. So a panel, the menu or a highlight over the
page shows grey there, with nothing new to know about what lies over what.

## Test books

IDPF's epub3-samples (downloaded for the test, not kept in the repository): *Page Blanche* (a French colour comic,
1200×1577 JPEG pages; pages 2 and 4 grey in the book), *svg-in-spine* (photos), *Sous le vent* (most of its pages are
text in SVG, still blank: `ROADMAP.md`).

## Measured on the Kobo (*Page Blanche*, two runs each)

| | grey | colour |
|---|---|---|
| first page drawn | 3.2–3.4 s | 3.4–3.7 s |
| a page drawn ahead | 2.4–2.8 s | 2.4–2.8 s |
| a page turn (to the ink starting) | ~65 ms | ~118 ms |

- Drawing costs the same: the colours are already there. The 2.5 s a page is this book's large colour JPEGs, in grey
  too (*Haruko*'s 600×837 pages: 0.5–0.8 s), to look at on its own.
- A turn after a colour page is ~50 ms slower, even to a grey page: the reader waits for the colour page's refresh to
  end before the next (as the covers', experiment 19: +40 ms). Not our copy: each row put together in memory first and
  written to the framebuffer once (it was written grey, then its colours over it) gave the same times (73/121/66/124/67/
  129 ms against 116/119/69/121/66/125), so it was taken out again.
- Memory: 3 bytes a pixel more for each of the three page buffers, ~19 MB, only once a colour book is open.
- The framebuffer read back: *Page Blanche*'s cover 91% coloured pixels, its page 7 53%, as its pictures.

Seen by the maintainer: "It looks nice."

## The tests

`fixed-basics` gained page 7, in colour (a flat colour in each panel, live text over the red one), and the snapshots
their colours (`docs/TESTING.md`, section 4: a `NAME.colour` line when a screen has colour): the Kobo's page 7 is the
simulator's, greys and colours. `TestFixedLayoutColour`: a colour page's colours where they are, white around it, its
greys as `Draw` gives them; a page of greys says it has none.

A turn too many failed `fixed-layout` on the Kobo in one run in four to two in four, here and on main's reader, charging
or not: a touch the screen made itself ~100 ms after a turn (`docs/devices/kobo/README.md`, 2026-12-08), not colour.
Its cause, found after: the screen's stylus layer reporting a pen over the glass (pressure 0) while a whole page's ink
moves; the reader now takes that as no touch (`reader/device/touch.go`), and 10 runs of 10 passed.

## A switch that leaked

The grey runs set `SHAMSAINK_GREY=1` for the reader. The Kobo's launcher keeps the reader's settings out of Nickel's
environment by a list of names, and this one was not on it: it stayed in Nickel, and every reader started from Nickel
after drew grey, the maintainer's too, until the switch was taken out of the reader. `reader/kobo/launch.sh` now keeps
every `SHAMSAINK_` name out of Nickel, listed or not.
