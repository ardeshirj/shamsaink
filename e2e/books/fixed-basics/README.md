# fixed-basics

Four Panels: a fixed-layout book (`rendition:layout` `pre-paginated`), the way manga and comics come, in English with
`page-progression-direction="rtl"` (as the English edition of a manga keeps the Japanese page order). Five pages (1–4 and 7) are
each a document with a 1200×1696 viewport holding one picture of that size: panels, a big page number, an arrow the
way the pages turn; and two more not as HTML, straight in the spine as many comics come: page 5 a picture (PNG), page
6 an SVG (vector panels and page 4's picture placed in one, an SVG `<image>`). Page 7 is in colour (a flat colour in each panel, live text over the red one), shown in colour on a colour screen and
grey on a grey one (colour pages, experiment 24). Page 2 has a patch of screentone (dots
3 px apart), which a colour screen's filter shows as a rainbow and the reader softens there (`softenColour`,
experiment 22); page 3 has live text over its picture, a speech bubble laid out at the page's size and scaled with it.
Contents: pages 1 and 3.

Tests (`e2e/scenarios/fixed-layout.txt`): each page drawn whole, fitted to the screen and centred, without the text's
margins; the screentone softened on the simulator and the Kobo, not on the Kindle; the bubble's text scaled; pages
turned right to left; Contents to its second entry; the picture and the SVG in the spine each a page of their own,
fitted as the others, page 4's picture inside the SVG; page 7's colours on the simulator and the Kobo, grey on the
Kindle; the book left by the bar.

The PNGs are drawn by `pages.sh` (ImageMagick in Docker, DejaVu Sans Bold from `reader/fonts`) and committed; it stays
out of the zip. Everything here is ours, made for these tests (Apache-2.0, as the repository).
