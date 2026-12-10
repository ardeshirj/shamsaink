package main

import (
	"image"
	"os"
	"testing"

	blitz "shamsainkengine"
)

// A page's speakers and links (Book.Hits): an <audio> drawn by its fallback icon has the icon's box, its sound its src or
// else its first <source>'s; a note's link has its target and epub:type, its footnote is not drawn; the order is the
// document's.
func TestHits(t *testing.T) {
	dir := os.Getenv("FONTS")
	if dir == "" {
		t.Skip("FONTS not set")
	}
	fonts := blitz.LoadFonts(dir)
	// a 1×1 picture, its size set by the style as lesson 1's speaker is
	svg := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1 1"><rect width="1" height="1"/></svg>`
	html := `<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops"><head><style>img { width: 1.6em; height: 1.6em; }</style></head><body>` +
		`<p>A word <audio controls="controls" src="audio/ab.mp3"><img id="i1" src="s.svg" alt="Listen"/></audio> said.</p>` +
		`<p>Another <audio controls="controls"><source src="audio/ba.mp3" type="audio/mpeg"/><img id="i2" src="s.svg" alt="Listen"/></audio>.</p>` +
		`<p>A choice: <a epub:type="noteref" href="#n1">yes</a>.</p><aside epub:type="footnote" id="n1"><p>Right.</p></aside></body></html>`
	files := map[string]string{"t/a.xhtml": html, "t/s.svg": svg}
	b := blitz.New([]string{"t/a.xhtml"}, func(p string) ([]byte, error) { return []byte(files[p]), nil },
		blitz.Options{Width: 600, Height: 800, Margin: 20, FontSize: 20}, fonts)
	defer b.Close()
	b.Layout(0) // as the reader has, a page shown
	hs := b.Hits(0)
	if len(hs) != 3 {
		t.Fatalf("%d hits, want 3: %+v", len(hs), hs)
	}
	for i, want := range []blitz.Hit{{Kind: "audio", URL: "audio/ab.mp3"}, {Kind: "audio", URL: "audio/ba.mp3"}, {Kind: "link", URL: "#n1", Role: "noteref"}} {
		if h := hs[i]; h.Kind != want.Kind || h.URL != want.URL || h.Role != want.Role {
			t.Errorf("hit %d: %s %q %q, want %s %q %q", i, h.Kind, h.URL, h.Role, want.Kind, want.URL, want.Role)
		}
	}
	for i, id := range []string{"i1", "i2"} {
		_, icon := b.Find(0, id)
		if len(icon) != 1 || hs[i].Box != icon[0] {
			t.Errorf("speaker %d: box %v, want its icon's %v", i+1, hs[i].Box, icon)
		}
	}
	if hs[2].Box.Empty() {
		t.Error("the note's link has no box")
	}
	if _, note := b.Find(0, "n1"); len(note) != 0 { // a footnote is shown by its link, not in the text
		t.Errorf("the footnote drawn in the text: %v", note)
	}
}

// A speaker's sound as a path in the book: against its document's path, fragment and query dropped; none outside it.
func TestResolve(t *testing.T) {
	for _, c := range []struct{ doc, ref, want string }{
		{"OEBPS/words.xhtml", "audio/ab.mp3", "OEBPS/audio/ab.mp3"},
		{"OEBPS/text/words.xhtml", "../audio/ab.mp3#t=1", "OEBPS/audio/ab.mp3"},
		{"words.xhtml", "audio/a%20b.mp3", "audio/a%20b.mp3"},
		{"OEBPS/words.xhtml", "https://example.com/a.mp3", ""},
	} {
		if got := resolve(c.doc, c.ref); got != c.want {
			t.Errorf("resolve(%q, %q) = %q, want %q", c.doc, c.ref, got, c.want)
		}
	}
}

// A speaker smaller than a finger is taken within sayReach of its middle.
func TestReach(t *testing.T) {
	r := reach(image.Rect(100, 100, 155, 155))
	if !image.Pt(127-sayReach+1, 127).In(r) || image.Pt(100-sayReach, 127).In(r) {
		t.Errorf("reach %v", r)
	}
	big := image.Rect(0, 0, 300, 300)
	if reach(big) != big {
		t.Errorf("a box larger than the reach grown: %v", reach(big))
	}
}

// TestAway: a tap at the end of a long link, by a short one, is the long one's (by their middles it was the short's).
func TestAway(t *testing.T) {
	long, short := image.Rect(0, 100, 400, 140), image.Rect(410, 100, 440, 140)
	p := image.Pt(395, 120)
	if away(p, long) != 0 || away(p, short) <= away(p, long) {
		t.Errorf("a tap inside the long link: %d from it, %d from the short one", away(p, long), away(p, short))
	}
	if d := away(image.Pt(405, 150), long); d != 6*6+11*11 {
		t.Errorf("off a corner: %d", d)
	}
}
