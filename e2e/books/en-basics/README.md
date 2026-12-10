# en-basics

A day in the city, in English: a title page and three short chapters (morning, the market, the park), and a contents.
`dc:language en`, no direction stated (left to right, the default). The same day as the right-to-left books, so their
pages can be compared.

The park has a note: a superscript 1 after "fountain" (`epub:type="noteref"`), its note an `<aside
epub:type="footnote">` at the chapter's end with a link back.

Tests: `e2e/scenarios/walk-en.txt`, the walk of every screen on a left-to-right book, the interface in English, from its
fixture (`e2e/fixtures/en-basics`); `e2e/scenarios/notes.txt`, the note shown in place. It replaced IDPF's Moby-Dick
sample (2026-11-13), so CI downloads nothing.

The text is ours, written for these tests (Apache-2.0, as the repository).
