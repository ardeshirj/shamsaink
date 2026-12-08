package library

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"shamsainkreader/files"
)

// A book in the library: its ID, its files, what its metadata says. What is kept for it (its place, mark, highlights,
// page direction) is kept by its ID, which never changes; its cache by its hash (Scan; docs/DESIGN.md, "The library's
// books").
type Book struct {
	ID       string   `json:"id"`
	Path     string   `json:"path"`             // the file opened, relative to DIR: the first of its files by path
	Copies   []string `json:"copies,omitempty"` // its other files, the same bytes, by path
	Hash     string   `json:"hash"`             // its files' (Hash)
	Key      string   `json:"key,omitempty"`    // library.json before IDs (until 2026-11-21): its ID and hash; read, never written
	Title    string   `json:"title"`
	Author   string   `json:"author"`
	Lang     string   `json:"lang"`
	Source   string   `json:"source"`             // its folder under books/ ("farsiepub"), "" when directly in books/
	Added    int64    `json:"added"`              // the file's modification time, Unix seconds
	Narrated bool     `json:"narrated,omitempty"` // it has media overlays (SMIL in its manifest)
	AI       bool     `json:"ai,omitempty"`       // translated by AI: its package says it was translated by AI (aiTranslated)
	Year     string   `json:"year,omitempty"`     // the year its dc:date starts with, its digits as written ("1851", "۱۳۹۸"); "" when none
	Cover    string   `json:"cover,omitempty"`    // its cover picture's path inside the EPUB, "" when it names none (covers.go)
	V        int      `json:"v,omitempty"`        // metaVersion when read; older entries are read again
	Size     int64    `json:"size,omitempty"`     // Path's size when last hashed or seen unchanged (unchanged), 0 when not known
	Mod      int64    `json:"mod,omitempty"`      // Path's modification time then, Unix seconds as the kernel gave it
}

// metaVersion is what an entry of library.json was read with: 1 since a book's narration is read too, 2 its year
// (2026-11-23, the library's tiles), 3 its cover picture (2026-11-23), 4 whether it was translated by AI (2026-12-06).
const metaVersion = 4

// hashSample is how much of a book's start and end its hash reads.
const hashSample = 64 << 10

// Hash is a file's hash, 12 hex digits of a SHA-256 over its size, its first 64 KB and its last 64 KB (the whole file
// when it is under 128 KB): which bytes it is, not which book (Book.ID). Not the name or the modification time: the
// Kobo's storage is FAT, whose times the kernel turns into UTC with a timezone it may not have been given (every
// book's time was 8 hours earlier after a reboot on 2026-11-05). An EPUB is a ZIP file whose central directory, at
// the end, lists the CRC of every file in it, so a changed book changes its last 64 KB. 10 ms a book on the Kindle
// whatever its size, against 6.4 s for the whole of a narrated one (2026-11-21). A book's ID is its hash when first
// seen, so to make it in a shell (docs/devices/kobo/README.md): { echo SIZE; head -c 65536 F; tail -c 65536 F; } |
// sha256sum | cut -c1-12 (a small file: cat F instead of head and tail).
func Hash(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return "", err
	}
	h := sha256.New()
	fmt.Fprintf(h, "%d\n", st.Size())
	if st.Size() <= 2*hashSample {
		_, err = io.Copy(h, f)
	} else if _, err = io.CopyN(h, f, hashSample); err == nil {
		if _, err = f.Seek(-hashSample, io.SeekEnd); err == nil {
			_, err = io.CopyN(h, f, hashSample)
		}
	}
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil))[:12], nil
}

// readMeta reads an EPUB's metadata; a variable so a test can count the books read.
var readMeta = epubMeta

// hashFile hashes a file (Hash); a variable so a test can count the files hashed.
var hashFile = Hash

// unchanged says whether a file at a book's path is the one last hashed there, so its hash is kept and not made again:
// the same size, and the same modification time or one a whole number of hours from it, up to 14. Hashing every book
// took 4.5 s a scan for 1,000 books on the Kobo (experiment 23, 2026-12-08: SHA-256 alone, 2.8 s for their 128 MB),
// and every time the library is shown. FAT keeps a file's time as local time with no zone, and the kernel makes it
// UTC with the timezone it has when asked (none given at the mount), which is not always the same: after a reboot
// every book's time was 8 hours earlier (2026-11-05); a summer time change moves it an hour. A changed file whose size
// and time are both kept so is not seen (a rare case; its entry removed from library.json hashes it again).
func unchanged(was Book, size, mod int64) bool {
	if was.Hash == "" || was.Size <= 0 || was.Size != size {
		return false
	}
	d := mod - was.Mod
	return d%3600 == 0 && d >= -14*3600 && d <= 14*3600
}

// Scan lists the EPUBs in DIR/books/*.epub and DIR/books/*/*.epub (hidden ones left out: see hidden) as the library's
// books: each file matched to a book of DIR/library.json (match), the metadata read from the EPUB only for a book new
// or changed. A book none of whose files is left is dropped; library.json is written again only if anything changed.
func Scan(dir string) []Book {
	t := time.Now()
	raw, _ := os.ReadFile(filepath.Join(dir, "library.json"))
	var old []Book
	if raw != nil {
		if err := json.Unmarshal(raw, &old); err != nil {
			fmt.Printf("library: library.json does not parse (%v); made again\n", err)
			old = nil
		}
	}
	byPath := map[string]Book{} // the books kept, by the path opened: their size and time, to hash only what changed
	for _, o := range old {
		byPath[o.Path] = o
	}
	epubs, _ := filepath.Glob(filepath.Join(dir, "books", "*.epub"))
	more, _ := filepath.Glob(filepath.Join(dir, "books", "*", "*.epub"))
	epubs = append(epubs, more...)
	slices.Sort(epubs)

	var found []file
	hashed := 0
	for _, f := range epubs {
		st, err := os.Stat(f)
		if err != nil || st.IsDir() {
			continue
		}
		rel, err := filepath.Rel(dir, f)
		if err != nil {
			continue
		}
		rel = filepath.ToSlash(rel)
		if hidden(rel) {
			continue
		}
		size, mod := st.Size(), st.ModTime().Unix()
		if was, ok := byPath[rel]; ok && unchanged(was, size, mod) {
			found = append(found, file{rel, was.Hash, mod, size})
			continue
		}
		hashed++
		hash, err := hashFile(f)
		if err != nil {
			fmt.Printf("library: %s: %v\n", rel, err)
			continue
		}
		found = append(found, file{rel, hash, mod, size})
	}

	books, fresh := match(dir, old, found)
	seen := map[string]file{}
	for _, f := range found {
		seen[f.rel] = f
	}
	for i := range books { // the size and time of the path opened, as now (a copy's are not kept: it is hashed every scan)
		f := seen[books[i].Path]
		books[i].Size, books[i].Mod = f.size, f.mod
	}
	read := 0
	for i := range books {
		b := &books[i]
		if !fresh[b.ID] && b.V == metaVersion {
			continue
		}
		read++
		m, err := readMeta(filepath.Join(dir, b.Path))
		if err != nil {
			fmt.Printf("library: %s: %v\n", b.Path, err)
		}
		b.Title, b.Author, b.Lang = strings.TrimSpace(m.Title), strings.TrimSpace(m.Author), strings.TrimSpace(m.Lang)
		b.Narrated, b.AI, b.Year, b.Cover, b.V = m.Narrated, m.AI, year(m.Date), m.Cover, metaVersion
		if b.Title == "" {
			b.Title = tidyName(path.Base(b.Path))
		}
	}
	if out, err := json.MarshalIndent(books, "", "  "); err == nil && !bytes.Equal(append(out, '\n'), raw) {
		if err := files.Write(filepath.Join(dir, "library.json"), append(out, '\n')); err != nil {
			fmt.Printf("library: library.json not written: %v\n", err)
		}
	}
	fmt.Printf("library: %d books, %d files hashed, %d read from their files, %.0f ms\n", len(books), hashed, read, float64(time.Since(t).Microseconds())/1000)
	return books
}

// year is the year a dc:date starts with (2026-11-23: "1851", "1851-03-01", "۱۳۹۸/۰۱/۰۱"), its four digits as written,
// Latin or Persian; "" when it does not start with one.
func year(date string) string {
	r := []rune(strings.TrimSpace(date))
	if len(r) < 4 {
		return ""
	}
	for _, c := range r[:4] {
		if !(c >= '0' && c <= '9' || c >= '۰' && c <= '۹') {
			return ""
		}
	}
	if len(r) > 4 && (r[4] >= '0' && r[4] <= '9' || r[4] >= '۰' && r[4] <= '۹') {
		return "" // more digits: not a year
	}
	return string(r[:4])
}

// tidyName makes a title from a file's name: no extension, "-" and "_" as spaces, the first letter upper case.
func tidyName(name string) string {
	name = strings.TrimSuffix(name, filepath.Ext(name))
	name = strings.TrimSpace(strings.NewReplacer("-", " ", "_", " ").Replace(name))
	c, n := utf8.DecodeRuneInString(name)
	return string(unicode.ToUpper(c)) + name[n:]
}

// meta is what an EPUB's package document says of the book: Narrated when its manifest has a media overlay (SMIL), AI
// when its metadata says the book was translated by AI (aiTranslated).
type meta struct {
	Title, Author, Lang, Date string
	Cover                     string // the cover picture's path in the EPUB: the manifest's cover-image (EPUB 3), else the item <meta name="cover"> names (EPUB 2), if a picture
	Narrated, AI              bool
}

const dcNS = "http://purl.org/dc/elements/1.1/"

// aiTranslated is the property of a book translated by AI: FarsiEPUB's term (2026-12-06), the same as its feed's
// category (scheme https://farsiepub.org/opds/terms, term ai-translated; opds.AITranslated), declared in the package as
// <meta property="P:ai-translated">true</meta>, P a prefix the package's prefix attribute maps to its scheme. Declared,
// never guessed from a translator's name.
const aiTranslated = "https://farsiepub.org/opds/terms#ai-translated"

// prefixes reads an EPUB 3 package's prefix attribute ("rtlbook: https://... farsiepub: https://..."): each prefix's
// IRI.
func prefixes(attr string) map[string]string {
	m, f := map[string]string{}, strings.Fields(attr)
	for i := 0; i+1 < len(f); i += 2 {
		if p, ok := strings.CutSuffix(f[i], ":"); ok {
			m[p] = f[i+1]
		}
	}
	return m
}

// epubMeta reads the first title, creator and language of the EPUB's package document, and whether its manifest has a
// media overlay, with the standard library
// only (go-toolkit is heavier). On an error it returns what it found, if anything, with the error.
func epubMeta(file string) (m meta, err error) {
	z, err := zip.OpenReader(file)
	if err != nil {
		return m, err
	}
	defer z.Close()
	open := func(name string) ([]byte, error) {
		for _, f := range z.File {
			if f.Name == name {
				rc, err := f.Open()
				if err != nil {
					return nil, err
				}
				defer rc.Close()
				return io.ReadAll(io.LimitReader(rc, 8<<20))
			}
		}
		return nil, fmt.Errorf("%s not in the EPUB", name)
	}
	c, err := open("META-INF/container.xml")
	if err != nil {
		return m, err
	}
	var root string
	d := xml.NewDecoder(strings.NewReader(string(c)))
	d.Strict = false
	for root == "" {
		tok, err := d.Token()
		if err != nil {
			return m, fmt.Errorf("container.xml: no rootfile")
		}
		if se, ok := tok.(xml.StartElement); ok && se.Name.Local == "rootfile" {
			for _, a := range se.Attr {
				if a.Name.Local == "full-path" {
					root = a.Value
				}
			}
		}
	}
	pkg, err := open(path.Clean(root))
	if err != nil {
		return m, err
	}
	d = xml.NewDecoder(strings.NewReader(string(pkg)))
	d.Strict = false
	d.CharsetReader = func(_ string, r io.Reader) (io.Reader, error) { return r, nil }
	coverID, pictures := "", map[string]string{} // EPUB 2's cover: an item's id, the pictures' hrefs by id
	var prefix map[string]string                 // the package's prefixes' IRIs
	inEPUB := func(href string) string {
		if h, err := url.PathUnescape(href); err == nil {
			href = h
		}
		return path.Join(path.Dir(path.Clean(root)), href)
	}
	for {
		tok, err := d.Token()
		if err != nil {
			if err == io.EOF {
				err = nil
			}
			return m, err
		}
		if ee, ok := tok.(xml.EndElement); ok && ee.Name.Local == "manifest" {
			if m.Cover == "" && pictures[coverID] != "" {
				m.Cover = inEPUB(pictures[coverID])
			}
			return m, nil // the metadata comes before it
		}
		se, ok := tok.(xml.StartElement)
		if ok && se.Name.Local == "item" {
			var id, href, mt, props string
			for _, a := range se.Attr {
				switch a.Name.Local {
				case "id":
					id = a.Value
				case "href":
					href = a.Value
				case "media-type":
					mt = a.Value
				case "properties":
					props = a.Value
				}
			}
			if mt == "application/smil+xml" {
				m.Narrated = true
			}
			if strings.HasPrefix(mt, "image/") {
				pictures[id] = href
				if m.Cover == "" && slices.Contains(strings.Fields(props), "cover-image") {
					m.Cover = inEPUB(href)
				}
			}
			continue
		}
		if ok && se.Name.Local == "package" {
			for _, a := range se.Attr {
				if a.Name.Local == "prefix" && a.Name.Space == "" {
					prefix = prefixes(a.Value)
				}
			}
			continue
		}
		if ok && se.Name.Local == "meta" && se.Name.Space != dcNS {
			var name, content, property string
			for _, a := range se.Attr {
				switch a.Name.Local {
				case "name":
					name = a.Value
				case "content":
					content = a.Value
				case "property":
					property = a.Value
				}
			}
			if name == "cover" {
				coverID = content
			}
			if p, term, ok := strings.Cut(property, ":"); ok && prefix[p] != "" && prefix[p]+term == aiTranslated {
				var s string
				if err := d.DecodeElement(&s, &se); err != nil {
					return m, err
				}
				m.AI = strings.TrimSpace(s) == "true"
			}
			continue
		}
		if !ok || se.Name.Space != dcNS {
			continue
		}
		var dst *string
		switch se.Name.Local {
		case "title":
			dst = &m.Title
		case "creator":
			dst = &m.Author
		case "language":
			dst = &m.Lang
		case "date":
			dst = &m.Date
		default:
			continue
		}
		var s string
		if err := d.DecodeElement(&s, &se); err != nil {
			return m, err
		}
		if *dst == "" {
			*dst = strings.TrimSpace(s)
		}
	}
}

// Place reads a book's place file: when it was last kept, and the share of the book read (0 to 1, -1 if the old
// form without one); ok false when the book was never opened.
func Place(dir, id string) (when time.Time, share float64, ok bool) {
	p := filepath.Join(dir, "places", id+".place")
	st, err := os.Stat(p)
	if err != nil {
		return time.Time{}, 0, false
	}
	share = -1
	if b, err := os.ReadFile(p); err == nil {
		var doc, at int
		var s float64
		if n, _ := fmt.Sscan(string(b), &doc, &at, &s); n == 3 {
			share = min(max(s, 0), 1)
		}
	}
	return st.ModTime(), share, true
}

// progress is how much of the book is read, 0 to 1: 0 if never opened, -1 if opened but not known (a place kept
// before the share was).
func progress(dir string, b Book) float64 {
	if _, share, ok := Place(dir, b.ID); ok {
		return share
	}
	return 0
}

// hidden says whether a book's path (relative to DIR, with slashes) has a part starting with a dot: macOS's `._name`
// beside each file a Mac copies onto the devices' FAT drives (Finder metadata, not an EPUB), `.Trashes` and the like.
func hidden(rel string) bool {
	for _, part := range strings.Split(rel, "/") {
		if strings.HasPrefix(part, ".") {
			return true
		}
	}
	return false
}
