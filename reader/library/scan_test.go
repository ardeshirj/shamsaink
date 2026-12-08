package library

import (
	"archive/zip"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// makeEPUB writes a small EPUB whose package document has the given metadata lines.
func makeEPUB(t *testing.T, file, metadata string) {
	t.Helper()
	makeEPUBWith(t, file, metadata, "")
}

// makeEPUBWith writes a small EPUB whose package document has the given metadata lines and manifest items.
func makeEPUBWith(t *testing.T, file, metadata, manifest string) {
	t.Helper()
	makeEPUBPackage(t, file, "", metadata, manifest)
}

// makeEPUBPackage writes a small EPUB whose <package> has the given attributes, metadata lines and manifest items.
func makeEPUBPackage(t *testing.T, file, attrs, metadata, manifest string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	add := func(name, body string) {
		w, _ := z.Create(name)
		w.Write([]byte(body))
	}
	add("mimetype", "application/epub+zip")
	add("META-INF/container.xml", `<?xml version="1.0"?><container xmlns="urn:oasis:names:tc:opendocument:xmlns:container" version="1.0"><rootfiles><rootfile full-path="OEBPS/content.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`)
	add("OEBPS/content.opf", `<?xml version="1.0"?><package xmlns="http://www.idpf.org/2007/opf" version="3.0"`+attrs+`><metadata xmlns:dc="http://purl.org/dc/elements/1.1/">`+metadata+`</metadata><manifest>`+manifest+`</manifest></package>`)
	z.Close()
	f.Close()
}

func libDir(t *testing.T) string {
	dir := t.TempDir()
	books := filepath.Join(dir, "books")
	makeEPUB(t, filepath.Join(books, "a.epub"), `<dc:title> The Title </dc:title><dc:creator>An Author</dc:creator><dc:creator>Second</dc:creator><dc:language>fa</dc:language>`)
	makeEPUB(t, filepath.Join(books, "haji-agha_ocr.epub"), `<dc:creator>Someone</dc:creator>`)
	os.WriteFile(filepath.Join(books, "broken.epub"), []byte("not a zip"), 0o644)
	makeEPUB(t, filepath.Join(books, "farsiepub", "c.epub"), `<dc:title>In a folder</dc:title>`)
	// what a Mac leaves on a FAT drive: never listed
	os.WriteFile(filepath.Join(books, "._a.epub"), []byte("AppleDouble"), 0o644)
	os.WriteFile(filepath.Join(books, "farsiepub", "._c.epub"), []byte("AppleDouble"), 0o644)
	makeEPUB(t, filepath.Join(books, ".Trashes", "e.epub"), `<dc:title>Deleted</dc:title>`)
	return dir
}

func byPath(books []Book) map[string]Book {
	m := map[string]Book{}
	for _, b := range books {
		m[b.Path] = b
	}
	return m
}

func TestScanLibrary(t *testing.T) {
	dir := libDir(t)
	reads := 0
	readMeta = func(f string) (meta, error) { reads++; return epubMeta(f) }
	defer func() { readMeta = epubMeta }()

	books := Scan(dir)
	if len(books) != 4 || reads != 4 {
		t.Fatalf("%d books, %d read; want 4, 4", len(books), reads)
	}
	m := byPath(books)
	if b := m["books/a.epub"]; b.Title != "The Title" || b.Author != "An Author" || b.Lang != "fa" || b.Source != "" || b.Added == 0 {
		t.Errorf("a: %+v", b)
	}
	if b := m["books/haji-agha_ocr.epub"]; b.Title != "Haji agha ocr" || b.Author != "Someone" {
		t.Errorf("no title: %+v", b)
	}
	if b := m["books/broken.epub"]; b.Title != "Broken" || b.Author != "" {
		t.Errorf("broken: %+v", b)
	}
	if b := m["books/farsiepub/c.epub"]; b.Title != "In a folder" || b.Source != "farsiepub" {
		t.Errorf("source: %+v", b)
	}
	if _, err := os.Stat(filepath.Join(dir, "library.json")); err != nil {
		t.Fatal(err)
	}

	// the second scan reads no file, and does not write library.json again
	before, _ := os.Stat(filepath.Join(dir, "library.json"))
	old := time.Now().Add(-time.Hour)
	os.Chtimes(filepath.Join(dir, "library.json"), old, old)
	reads = 0
	books = Scan(dir)
	if len(books) != 4 || reads != 0 {
		t.Fatalf("second scan: %d books, %d read; want 4, 0", len(books), reads)
	}
	after, _ := os.Stat(filepath.Join(dir, "library.json"))
	if after.ModTime().Unix() != old.Unix() || before.ModTime().Unix() == old.Unix() {
		t.Errorf("library.json written again")
	}

	// a removed book is dropped; a new one is read
	os.Remove(filepath.Join(dir, "books", "a.epub"))
	makeEPUB(t, filepath.Join(dir, "books", "d.epub"), `<dc:title>New</dc:title>`)
	reads = 0
	books = Scan(dir)
	m = byPath(books)
	if _, ok := m["books/a.epub"]; ok || len(books) != 4 || reads != 1 || m["books/d.epub"].Title != "New" {
		t.Errorf("after change: %d books, %d read, %+v", len(books), reads, books)
	}
}

func TestLibraryOrder(t *testing.T) {
	dir := libDir(t)
	now := time.Now()
	// the two never opened: c is newer than haji
	for p, ago := range map[string]time.Duration{"books/haji-agha_ocr.epub": 10 * time.Hour, "books/farsiepub/c.epub": 5 * time.Hour} {
		os.Chtimes(filepath.Join(dir, p), now.Add(-ago), now.Add(-ago))
	}
	books := Scan(dir)
	m := byPath(books)
	place := func(path, body string, ago time.Duration) {
		p := filepath.Join(dir, "places", m[path].ID+".place")
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(body), 0o644)
		os.Chtimes(p, now.Add(-ago), now.Add(-ago))
	}
	place("books/broken.epub", "3 4 0.5000\n", time.Hour)
	place("books/a.epub", "1 2\n", time.Minute) // the old form
	order := Shelf(books, dir)
	Sort(order, "recent")
	var got []string
	for _, b := range order {
		got = append(got, b.Path)
	}
	want := []string{"books/a.epub", "books/broken.epub", "books/farsiepub/c.epub", "books/haji-agha_ocr.epub"}
	if len(got) != 4 {
		t.Fatalf("order %v", got)
	}
	if got[0] != want[0] || got[1] != want[1] || got[2] != want[2] || got[3] != want[3] {
		t.Errorf("order %v; want %v", got, want)
	}
	if p := progress(dir, m["books/broken.epub"]); p != 0.5 {
		t.Errorf("progress %v; want 0.5", p)
	}
	if p := progress(dir, m["books/a.epub"]); p != -1 {
		t.Errorf("old form: %v; want -1", p)
	}
	if p := progress(dir, m["books/farsiepub/c.epub"]); p != 0 {
		t.Errorf("never opened: %v; want 0", p)
	}
}

// A book whose manifest has a media overlay is narrated, and an entry of library.json read before narration was looked
// for is read again once.
func TestNarrated(t *testing.T) {
	dir := t.TempDir()
	makeEPUBWith(t, filepath.Join(dir, "books", "n.epub"), `<dc:title>Told</dc:title>`,
		`<item id="t" href="t.xhtml" media-type="application/xhtml+xml" media-overlay="s"/><item id="s" href="t.smil" media-type="application/smil+xml"/>`)
	makeEPUB(t, filepath.Join(dir, "books", "p.epub"), `<dc:title>Plain</dc:title>`)
	m := byPath(Scan(dir))
	if !m["books/n.epub"].Narrated || m["books/p.epub"].Narrated {
		t.Fatalf("narrated: %+v", m)
	}

	old := m["books/n.epub"]
	old.V, old.Narrated = 0, false
	b, _ := json.Marshal([]Book{old, m["books/p.epub"]})
	os.WriteFile(filepath.Join(dir, "library.json"), b, 0o644)
	reads := 0
	readMeta = func(f string) (meta, error) { reads++; return epubMeta(f) }
	defer func() { readMeta = epubMeta }()
	m = byPath(Scan(dir))
	if reads != 1 || !m["books/n.epub"].Narrated {
		t.Errorf("%d read, %+v; want the old entry read again", reads, m["books/n.epub"])
	}
}

// A book is translated by AI when its package says so with FarsiEPUB's term, whatever prefix names it; not with
// another vocabulary's term of the same name, an undeclared prefix, a value other than true, or a translator's name.
func TestAITranslated(t *testing.T) {
	dir := t.TempDir()
	const terms = ` prefix="rtlbook: https://github.com/ardeshirj/rtlbook# fe: https://farsiepub.org/opds/terms#"`
	cases := map[string]struct {
		attrs, meta string
		want        bool
	}{
		"yes":        {terms, `<meta property="fe:ai-translated">true</meta>`, true},
		"false":      {terms, `<meta property="fe:ai-translated">false</meta>`, false},
		"undeclared": {"", `<meta property="fe:ai-translated">true</meta>`, false},
		"other":      {terms, `<meta property="rtlbook:ai-translated">true</meta>`, false},
		"name":       {terms, `<dc:contributor id="trl">AI (Claude)</dc:contributor><meta refines="#trl" property="role" scheme="marc:relators">trl</meta>`, false},
	}
	for name, c := range cases {
		makeEPUBPackage(t, filepath.Join(dir, "books", name+".epub"), c.attrs, `<dc:title>`+name+`</dc:title>`+c.meta, "")
	}
	m := byPath(Scan(dir))
	for name, c := range cases {
		if got := m["books/"+name+".epub"].AI; got != c.want {
			t.Errorf("%s: AI %v, want %v", name, got, c.want)
		}
	}
}

// A book's year is the one its dc:date starts with, as written; nothing for a date that does not start with one.
func TestYear(t *testing.T) {
	for in, want := range map[string]string{"1851": "1851", "1851-03-01": "1851", " 2026-11-23T00:00:00Z": "2026",
		"۱۳۹۸/۰۱/۰۱": "۱۳۹۸", "March 1851": "", "185": "", "18510": "", "": ""} {
		if got := year(in); got != want {
			t.Errorf("year(%q) = %q, want %q", in, got, want)
		}
	}
}

// A scan hashes only the files that changed: a book's path with its size and modification time as last seen, or the
// time a whole number of hours from it (FAT's local time read with another timezone), keeps its hash.
func TestHashOnlyChanged(t *testing.T) {
	dir := libDir(t)
	var hashed []string
	hashFile = func(f string) (string, error) {
		rel, _ := filepath.Rel(dir, f)
		hashed = append(hashed, filepath.ToSlash(rel))
		return Hash(f)
	}
	defer func() { hashFile = Hash }()
	scan := func() map[string]Book {
		hashed = nil
		return byPath(Scan(dir))
	}
	a := filepath.Join(dir, "books", "a.epub")
	setTime := func(at time.Time) {
		if err := os.Chtimes(a, at, at); err != nil {
			t.Fatal(err)
		}
	}
	base := time.Now().Add(-48 * time.Hour).Truncate(time.Second)
	setTime(base)

	first := scan()
	if len(hashed) != 4 {
		t.Fatalf("first scan hashed %v; want every file", hashed)
	}
	if b := first["books/a.epub"]; b.Size == 0 || b.Mod != base.Unix() {
		t.Fatalf("size and time not kept: %+v", b)
	}
	if scan(); len(hashed) != 0 {
		t.Errorf("unchanged: hashed %v", hashed)
	}

	for _, shift := range []time.Duration{-8 * time.Hour, time.Hour, 14 * time.Hour} {
		setTime(base.Add(shift))
		m := scan()
		if len(hashed) != 0 {
			t.Errorf("time moved %v: hashed %v", shift, hashed)
		}
		if b := m["books/a.epub"]; b.Mod != base.Add(shift).Unix() || b.ID != first["books/a.epub"].ID {
			t.Errorf("time moved %v: %+v", shift, b)
		}
		setTime(base)
		scan()
	}
	for _, shift := range []time.Duration{90 * time.Minute, time.Second, 15 * time.Hour} {
		setTime(base.Add(shift))
		if scan(); len(hashed) != 1 || hashed[0] != "books/a.epub" {
			t.Errorf("time moved %v: hashed %v; want a.epub", shift, hashed)
		}
		setTime(base)
		scan()
	}

	// a new edition: other bytes and size, the same time: hashed, the same book, its metadata read again
	makeEPUB(t, a, `<dc:title>Second edition</dc:title><dc:language>fa</dc:language>`)
	setTime(base)
	m := scan()
	if len(hashed) != 1 || m["books/a.epub"].Title != "Second edition" || m["books/a.epub"].ID != first["books/a.epub"].ID ||
		m["books/a.epub"].Hash == first["books/a.epub"].Hash {
		t.Errorf("new edition: hashed %v, %+v", hashed, m["books/a.epub"])
	}

	// moved: its new path hashed once, the same book; then not again
	moved := filepath.Join(dir, "books", "farsiepub", "a.epub")
	if err := os.Rename(a, moved); err != nil {
		t.Fatal(err)
	}
	m = scan()
	if len(hashed) != 1 || m["books/farsiepub/a.epub"].ID != first["books/a.epub"].ID {
		t.Errorf("moved: hashed %v, %+v", hashed, m["books/farsiepub/a.epub"])
	}
	if scan(); len(hashed) != 0 {
		t.Errorf("moved, scanned again: hashed %v", hashed)
	}

	// library.json from before (no size or time): every file hashed once, then not
	raw, _ := os.ReadFile(filepath.Join(dir, "library.json"))
	var old []map[string]any
	json.Unmarshal(raw, &old)
	for _, b := range old {
		delete(b, "size")
		delete(b, "mod")
	}
	raw, _ = json.Marshal(old)
	os.WriteFile(filepath.Join(dir, "library.json"), raw, 0o644)
	if scan(); len(hashed) != 4 {
		t.Errorf("library.json from before: hashed %v; want every file", hashed)
	}
	if scan(); len(hashed) != 0 {
		t.Errorf("then: hashed %v", hashed)
	}
}
