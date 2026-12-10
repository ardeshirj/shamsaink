package main

import (
	"strings"
	"testing"

	xhtml "golang.org/x/net/html"
)

// A note as a lesson has one: its text and marks kept, its link back to the page left out, a link out of the book kept
// as its text, a picture and a script left out, the note's own language and direction found on it or above it.
func TestCleanNote(t *testing.T) {
	page := `<html xmlns="http://www.w3.org/1999/xhtml" lang="en"><body>
<aside epub:type="footnote" id="q1-b"><p>Right! <i>âb</i>, <span lang="fa" dir="rtl">آب</span>. <a href="#q1">Back</a></p></aside>
<aside epub:type="footnote" id="n2" dir="rtl" xml:lang="fa"><div><p>یک</p><p>دو <a href="https://example.org/">پیوند</a><img src="a.png"/><script>x()</script></p></div></aside>
<aside id="n3">Bare text &amp; more</aside>
</body></html>`
	doc, err := xhtml.Parse(strings.NewReader(page))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ id, want string }{
		{"q1-b", `<p>Right! <i>âb</i>, <span lang="fa" dir="rtl">آب</span>. </p>`},
		{"n2", `<p>یک</p><p>دو پیوند</p>`},
		{"n3", `Bare text &amp; more`},
	} {
		n := byID(doc, c.id)
		if n == nil {
			t.Fatalf("%s: not found", c.id)
		}
		var b strings.Builder
		cleanNote(&b, n, true)
		if got := strings.TrimSpace(b.String()); got != strings.TrimSpace(c.want) {
			t.Errorf("%s: %q, want %q", c.id, got, c.want)
		}
	}
	if n := byID(doc, "n2"); cmpOr(attr(n, "lang"), attr(n, "xml:lang")) != "fa" || attr(n, "dir") != "rtl" {
		t.Errorf("n2: its own language and direction not found")
	}
}

// A note link's target as a path in the book and its fragment.
func TestResolveRef(t *testing.T) {
	for _, c := range []struct{ doc, ref, path, id string }{
		{"OEBPS/practice.xhtml", "#q1-a", "OEBPS/practice.xhtml", "q1-a"},
		{"OEBPS/text/c1.xhtml", "../notes.xhtml#n4", "OEBPS/notes.xhtml", "n4"},
		{"OEBPS/c1.xhtml", "https://example.org/#x", "", ""},
	} {
		if p, id := resolveRef(c.doc, c.ref); p != c.path || id != c.id {
			t.Errorf("resolveRef(%q, %q) = %q %q, want %q %q", c.doc, c.ref, p, id, c.path, c.id)
		}
	}
}
