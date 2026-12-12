# ur-basics

A day in the city, in Urdu: a title page and three short chapters (morning, the bazaar, evening), and a contents.
**No direction stated anywhere:** no `page-progression-direction` in the OPF, no `dir` in the markup, no `direction` in
the CSS; only `dc:language ur`. Readium's rule for such a book knows only Arabic, Farsi and Hebrew; the reader's own
(`readsRTL`, `reader/lang.go`) adds Urdu, so its pages turn right to left. No font named: Noto Naskh Arabic, the engine's
choice for the Arabic script, with Urdu's own letters (ہ ے ٹ ڈ ں).

Tests (`e2e/scenarios/languages/rtl-ur.txt`): a book with no stated direction read right to left, Urdu complete in Noto
Naskh Arabic, the interface in English, left to right, contents, pages turned, a highlight made and removed.

**Its text right to left from its language** (2026-12-11; found 2026-11-13: its paragraphs were laid out left to right,
a short last line at the left): a document's root with no `dir` is set right to left for a book whose one language is
written so (`writesRTL`, `docs/LANGUAGES.md`). The bazaar's chapter holds an English paragraph marked only by `lang="en"`
(a sign over a stall), no `dir`: as in a browser, `lang` sets no direction, so its words run left to right in a
paragraph laid out right to left (its short last line at the right). Its references show both.

The text is ours, written for these tests (Apache-2.0, as the repository). **Not yet checked by a reader of Urdu.**
