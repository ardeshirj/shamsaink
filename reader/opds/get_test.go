package opds

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/readium/go-toolkit/pkg/manifest"
)

// epub is the smallest file the download takes for a book: a ZIP with META-INF/container.xml; text tells editions
// apart.
func epub(t *testing.T, text string) []byte {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for name, body := range map[string]string{"mimetype": "application/epub+zip", "META-INF/container.xml": "<container/>", "book.opf": text} {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(body))
	}
	z.Close()
	return b.Bytes()
}

const catalogue = `<?xml version="1.0" encoding="utf-8"?>
<feed xmlns="http://www.w3.org/2005/Atom">
  <id>urn:test</id><title>Test</title>
  <entry>
    <id>urn:test:one</id><title>One</title><updated>2026-10-20T00:00:00Z</updated>
    <link rel="http://opds-spec.org/acquisition/buy" href="/buy/one" type="application/epub+zip"/>
    <link rel="http://opds-spec.org/acquisition/open-access" href="/books/one.epub" type="application/epub+zip"/>
  </entry>
</feed>`

// server is a catalogue at /opds; its book at /books/one.epub is served as books[0] with the name name[0] (headers as
// the test sets them).
type server struct {
	*httptest.Server
	book       []byte
	name       string
	status     int
	contentLen string
}

func newServer(t *testing.T) *server {
	s := &server{status: 200}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/opds":
			w.Header().Set("Content-Type", "application/atom+xml;profile=opds-catalog")
			w.Write([]byte(catalogue))
		case "/books/one.epub":
			if s.name != "" {
				w.Header().Set("Content-Disposition", `attachment; filename="`+s.name+`"`)
			}
			if s.contentLen != "" {
				w.Header().Set("Content-Length", s.contentLen)
			}
			w.WriteHeader(s.status)
			w.Write(s.book)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(s.Close)
	return s
}

func TestFetch(t *testing.T) {
	s := newServer(t)
	dir := t.TempDir()
	c := Catalogue{Name: "Test", URL: s.URL + "/opds", Folder: "test"}
	f, err := Get(context.Background(), s.Client(), c.URL)
	if err != nil {
		t.Fatal(err)
	}
	book := &f.Publications[0]
	if l := EPUB(book); l == nil || l.Href.String() != s.URL+"/books/one.epub" {
		t.Fatalf("the open-access EPUB, not the one to buy: %+v", l)
	}
	rec := LoadRecord(dir)

	// the first download: the server's name, in the catalogue's folder, recorded
	s.book, s.name = epub(t, "first"), "Buried Alive.epub"
	got, err := Fetch(context.Background(), s.Client(), dir, c, book, false, rec, nil)
	if err != nil || got != "books/test/Buried Alive.epub" {
		t.Fatalf("%q %v", got, err)
	}
	if again := LoadRecord(dir); again.Find(dir, c.URL, "urn:test:one") != got {
		t.Errorf("not recorded: %+v", again.Downloads)
	}
	if rec.Newer(c, book) {
		t.Error("the same <updated> is not newer")
	}

	// the entry again, the server naming it otherwise: over the same file (a new edition of the same book)
	s.book, s.name = epub(t, "second"), "buried-alive-2nd.epub"
	if got2, err := Fetch(context.Background(), s.Client(), dir, c, book, false, rec, nil); err != nil || got2 != got {
		t.Fatalf("%q %v, not over %q", got2, err, got)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, got)); !bytes.Equal(b, s.book) {
		t.Error("the file is not the new edition")
	}
	if names := list(t, filepath.Join(dir, "books", "test")); names != "Buried Alive.epub" {
		t.Errorf("the folder: %s", names)
	}

	// its file gone (the reader removed it): a new book, under the server's name
	os.Remove(filepath.Join(dir, got))
	if got3, err := Fetch(context.Background(), s.Client(), dir, c, book, false, rec, nil); err != nil || got3 != "books/test/buried-alive-2nd.epub" {
		t.Fatalf("%q %v", got3, err)
	}
}

// A narrated copy as FarsiEPUB's feed gives it (0.19.1): a second open-access EPUB link with media:duration, both
// with Atom's length. EPUB is the plain one, Narrated the other; the narrated downloaded after the plain goes over it,
// recorded as narrated.
func TestNarrated(t *testing.T) {
	const feed = `<feed xmlns="http://www.w3.org/2005/Atom" xmlns:media="http://www.idpf.org/epub/vocab/overlays/#">
  <id>urn:test</id><title>Test</title>
  <entry><id>urn:test:two</id><title>Two</title>
    <link rel="http://opds-spec.org/acquisition/open-access" href="/books/two.epub" type="application/epub+zip" length="293575"/>
    <link rel="http://opds-spec.org/acquisition/open-access" href="/books/two-narrated.epub" type="application/epub+zip" length="97942856" media:duration="3:22:28.036" title="With narration (3 h 22 min, 98 MB)"/>
  </entry>
  <entry><id>urn:test:three</id><title>Three, only narrated</title>
    <link rel="http://opds-spec.org/acquisition/open-access" href="/books/three.epub" type="application/epub+zip" media:duration="12:00"/>
  </entry>
</feed>`
	files := map[string][]byte{"/books/two.epub": epub(t, "plain"), "/books/two-narrated.epub": epub(t, "narrated")}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/opds" {
			w.Write([]byte(feed))
			return
		}
		if b, ok := files[r.URL.Path]; ok {
			w.Write(b)
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()
	c := Catalogue{Name: "Test", URL: srv.URL + "/opds", Folder: "test"}
	f, err := Get(context.Background(), srv.Client(), c.URL)
	if err != nil {
		t.Fatal(err)
	}
	two, three := &f.Publications[0], &f.Publications[1]
	p, n := EPUB(two), Narrated(two)
	if p == nil || !strings.HasSuffix(p.Href.String(), "/two.epub") || p.Size != 293575 || p.Duration != 0 {
		t.Fatalf("plain: %+v", p)
	}
	if n == nil || !strings.HasSuffix(n.Href.String(), "/two-narrated.epub") || n.Size != 97942856 || n.Duration < 12148 || n.Duration > 12149 {
		t.Fatalf("narrated: %+v", n)
	}
	if l := EPUB(three); l == nil || Narrated(three) != nil {
		t.Errorf("a narrated copy alone is the book's EPUB, no second choice: %+v", l)
	}
	if plain := (&manifest.Manifest{Links: manifest.LinkList{*p}}); !HasNarration(two) || !HasNarration(three) || HasNarration(plain) {
		t.Error("HasNarration: a book with a narrated copy, beside a plain one or alone, and not one with a plain copy only")
	}

	dir := t.TempDir()
	rec := LoadRecord(dir)
	got, err := Fetch(context.Background(), srv.Client(), dir, c, two, false, rec, nil)
	if err != nil {
		t.Fatal(err)
	}
	if d, _ := rec.Get(c.URL, "urn:test:two"); d.Narrated {
		t.Error("the plain copy recorded as narrated")
	}
	got2, err := Fetch(context.Background(), srv.Client(), dir, c, two, true, rec, nil)
	if err != nil || got2 != got {
		t.Fatalf("%q %v: the narrated copy not over the plain %q", got2, err, got)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, got)); !bytes.Equal(b, files["/books/two-narrated.epub"]) {
		t.Error("the file is not the narrated copy")
	}
	if d, _ := rec.Get(c.URL, "urn:test:two"); !d.Narrated {
		t.Error("the narrated copy not recorded as narrated")
	}
}

func TestClock(t *testing.T) {
	for in, want := range map[string]float64{"3:22:28.036": 12148.036, "22:28.5": 1348.5, "28.5s": 28.5, "28": 28, "": 0, "x": 0, "1:-2": 0} {
		if got := clock(in); got < want-1e-6 || got > want+1e-6 {
			t.Errorf("clock(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestDownloadRefused(t *testing.T) {
	s := newServer(t)
	for _, c := range []struct {
		name       string
		book       []byte
		status     int
		contentLen string
		want       error
	}{
		{"a 206 for the whole file", epub(t, "x"), 206, "", ErrUnreachable},
		{"not found", nil, 404, "", ErrRefused}, // the site's answer: waiting will not change it
		{"forbidden", nil, 403, "", ErrRefused},
		{"the server down", nil, 503, "", ErrUnreachable}, // may come right
		{"not an EPUB", []byte("<html>Down for maintenance</html>"), 200, "", ErrNotEPUB},
		{"a ZIP that is not an EPUB", func() []byte {
			var b bytes.Buffer
			z := zip.NewWriter(&b)
			z.Create("a.txt")
			z.Close()
			return b.Bytes()
		}(), 200, "", ErrNotEPUB},
	} {
		dir := t.TempDir()
		s.book, s.status, s.contentLen = c.book, c.status, c.contentLen
		_, err := Download(context.Background(), s.Client(), s.URL+"/books/one.epub", dir, "", nil)
		if !errors.Is(err, c.want) {
			t.Errorf("%s: %v, not %v", c.name, err, c.want)
		}
		if names := list(t, dir); names != "" {
			t.Errorf("%s: left %s", c.name, names)
		}
	}
}

func TestDownloadCut(t *testing.T) {
	book := epub(t, "x")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "100000") // more than is sent: the connection ends early
		w.Write(book)
	}))
	defer srv.Close()
	dir := t.TempDir()
	_, err := Download(context.Background(), srv.Client(), srv.URL+"/b.epub", dir, "", nil)
	if !errors.Is(err, ErrCut) {
		t.Errorf("%v, not cut", err)
	}
	if names := list(t, dir); names != "" {
		t.Errorf("left %s", names)
	}
}

func TestGetRefused(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/json":
			w.Header().Set("Content-Type", "application/opds+json")
			w.Write([]byte(`{"metadata":{}}`))
		case "/html":
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte("<html><body>Temporarily Down for Maintenance</body></html>"))
		default:
			w.WriteHeader(503)
		}
	}))
	defer srv.Close()
	for path, want := range map[string]error{"/json": ErrNotFeed, "/html": ErrNotFeed, "/down": ErrUnreachable} {
		if _, err := Get(context.Background(), srv.Client(), srv.URL+path); !errors.Is(err, want) {
			t.Errorf("%s: %v, not %v", path, err, want)
		}
	}
}

func TestSafeName(t *testing.T) {
	for in, want := range map[string]string{
		"Buried Alive.epub":                "Buried Alive.epub",
		"ibsen_peer_gynt.epub":             "ibsen_peer_gynt.epub",
		"../../etc/passwd":                 "passwd.epub",
		`a:b*c?.epub`:                      "a_b_c_.epub",
		".hidden.epub":                     "hidden.epub",
		"holmes.kepub.epub":                "holmes.epub",
		"":                                 "book.epub",
		"newsendbook.php":                  "newsendbook.epub",
		"زنده بگور.epub":                   "زنده بگور.epub",
		strings.Repeat("ب", 100) + ".epub": strings.Repeat("ب", 60) + ".epub",
	} {
		if got := safeName(in); got != want {
			t.Errorf("%q: %q, not %q", in, got, want)
		}
	}
}

func list(t *testing.T, dir string) string {
	entries, _ := os.ReadDir(dir)
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return strings.Join(names, " ")
}

// A book translated by AI as FarsiEPUB's feed marks it (2026-12-06): a category of its own scheme with the term
// ai-translated, a subject the reader does not list; a subject of another scheme with that term, or the label alone,
// is not it.
func TestAITranslated(t *testing.T) {
	const feed = `<feed xmlns="http://www.w3.org/2005/Atom">
  <id>urn:test</id><title>Test</title>
  <entry><id>urn:test:ai</id><title>AI</title>
    <contributor><name>AI (Claude), translator</name></contributor>
    <category scheme="https://farsiepub.org/opds/terms" term="ai-translated" label="AI translated"/>
    <category term="Fiction"/>
  </entry>
  <entry><id>urn:test:other</id><title>Other scheme</title>
    <category scheme="https://example.org/terms" term="ai-translated" label="AI translated"/>
  </entry>
  <entry><id>urn:test:plain</id><title>Plain</title><category term="Fiction"/></entry>
</feed>`
	base, _ := url.Parse("https://example.org/opds")
	f, err := ParseOPDS1(strings.NewReader(feed), base)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"AI": true, "Other scheme": false, "Plain": false}
	for i := range f.Publications {
		m := &f.Publications[i]
		if got := AITranslated(m); got != want[m.Metadata.Title()] {
			t.Errorf("%s: AITranslated %v, want %v", m.Metadata.Title(), got, want[m.Metadata.Title()])
		}
		for _, s := range m.Metadata.Subjects {
			if IsTerm(s) != (s.Scheme == TermsScheme) {
				t.Errorf("%s: IsTerm(%+v)", m.Metadata.Title(), s)
			}
		}
	}
}
