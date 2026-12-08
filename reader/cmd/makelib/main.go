// Command makelib makes a large library of made-up books, our own words, for timing the library as it grows (perf/,
// "A large library"), and times the library's own steps on it.
//
//	makelib make DIR N [SEED]   N EPUBs into DIR/books (some in DIR/books/SOURCE/), the same books for the same seed
//	makelib time DIR            the library's scan and shelf on DIR, first (no library.json) and again, as the reader
//	                            does them; then a few covers made
//	makelib scan DIR [rehash]   the scan and shelf alone, library.json kept (after a reboot's empty file cache, say);
//	                            rehash: its sizes forgotten first, so every file is hashed (the scan before 2026-12-08)
//
// Never committed: what it makes goes to an out/ folder (git-ignored).
package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"shamsainkreader/library"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: makelib make DIR N [SEED] | makelib time DIR | makelib scan DIR [rehash]")
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "make":
		n, seed := 0, uint64(1)
		if len(os.Args) > 3 {
			n, _ = strconv.Atoi(os.Args[3])
		}
		if len(os.Args) > 4 {
			s, _ := strconv.Atoi(os.Args[4])
			seed = uint64(s)
		}
		err = makeLibrary(os.Args[2], n, seed)
	case "time":
		err = timeLibrary(os.Args[2])
	case "scan":
		if len(os.Args) > 3 && os.Args[3] == "rehash" { // the sizes kept forgotten: every file hashed, as before 2026-12-08
			err = forgetSizes(os.Args[2])
			if err != nil {
				break
			}
		}
		t := time.Now()
		books := library.Scan(os.Args[2])
		fmt.Printf("time\tscan, library.json kept\t%.0f ms\n", float64(time.Since(t).Microseconds())/1000)
		t = time.Now()
		library.Shelf(books, os.Args[2])
		fmt.Printf("time\tshelf\t%.0f ms\n", float64(time.Since(t).Microseconds())/1000)
	default:
		err = fmt.Errorf("no command %q", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "makelib:", err)
		os.Exit(1)
	}
}

// The library's shape, from the books on the Kobo and FarsiEPUB's (library/covers.go): most books a few hundred KB, a
// few narrated ones large; most with a cover, from small to near the 2 MB cap.
var (
	sources  = []string{"", "", "farsiepub", "calibre", "standard-ebooks", "wikisource"} // "": directly in books/
	langs    = []string{"fa", "fa", "fa", "en", "en", "ar", "he", "ur"}
	narrated = 0.01 // the share of books narrated (an audio file of 30–80 MB)
	noCover  = 0.2  // the share with no cover picture
	copies   = 0.01 // the share kept twice, the same bytes in another folder (Book.Copies)
)

// Letters to make words from, by script: made-up words, nobody's text.
var letters = map[string][]rune{
	"latin":  []rune("abcdefghijklmnopqrstuvwxyz"),
	"arabic": []rune("ابپتثجچحخدذرزژسشصضطظعغفقکگلمنوهی"),
	"hebrew": []rune("אבגדהוזחטיכלמנסעפצקרשת"),
}

func script(lang string) string {
	switch lang {
	case "fa", "ar", "ur":
		return "arabic"
	case "he":
		return "hebrew"
	}
	return "latin"
}

type gen struct{ r *rand.Rand }

func (g gen) word(sc string) string {
	ls := letters[sc]
	w := make([]rune, 2+g.r.IntN(7))
	for i := range w {
		w[i] = ls[g.r.IntN(len(ls))]
	}
	return string(w)
}

func (g gen) words(sc string, n int) string {
	ws := make([]string, n)
	for i := range ws {
		ws[i] = g.word(sc)
	}
	return strings.Join(ws, " ")
}

func makeLibrary(dir string, n int, seed uint64) error {
	if n <= 0 {
		return fmt.Errorf("N must be over 0")
	}
	g := gen{rand.New(rand.NewPCG(seed, 0x5a4d5341))}
	t, total := time.Now(), int64(0)
	start := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := range n {
		src := sources[g.r.IntN(len(sources))]
		name := fmt.Sprintf("book-%05d.epub", i)
		file := filepath.Join(dir, "books", src, name)
		size, err := g.writeEPUB(file, i)
		if err != nil {
			return err
		}
		added := start.Add(time.Duration(g.r.IntN(700*24)) * time.Hour)
		os.Chtimes(file, added, added)
		total += size
		if g.r.Float64() < copies { // the same bytes again, elsewhere
			if err := copyFile(file, filepath.Join(dir, "books", "copies", name)); err != nil {
				return err
			}
			total += size
		}
		if (i+1)%250 == 0 {
			fmt.Printf("%d books, %.0f MB\n", i+1, float64(total)/1e6)
		}
	}
	fmt.Printf("makelib: %d books into %s, %.0f MB, in %.1f s\n", n, dir, float64(total)/1e6, time.Since(t).Seconds())
	return nil
}

// writeEPUB writes book i (epub) to file as it is made, so a narrated one is never in memory whole (the Kindle has
// about 170 MB free): its size.
func (g gen) writeEPUB(file string, i int) (int64, error) {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return 0, err
	}
	f, err := os.Create(file)
	if err != nil {
		return 0, err
	}
	w := bufio.NewWriterSize(f, 1<<20)
	err = g.epub(w, i)
	if err == nil {
		err = w.Flush()
	}
	var size int64
	if st, serr := f.Stat(); serr == nil {
		size = st.Size()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return size, err
}

func copyFile(from, to string) error {
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(to)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// epub makes book i, written to out as it is made: its metadata, a few chapters of made-up words, a cover picture
// (most), an audio file and its SMIL (a few). Every book's bytes differ (its words and number), so none is taken for
// another's copy.
func (g gen) epub(out io.Writer, i int) error {
	lang := langs[g.r.IntN(len(langs))]
	sc := script(lang)
	title := g.words(sc, 1+g.r.IntN(4))
	if g.r.IntN(20) == 0 { // a long title
		title = g.words(sc, 12+g.r.IntN(10))
	}
	author := g.words(sc, 2)
	epub3 := g.r.IntN(5) != 0
	cover := g.r.Float64() >= noCover
	narr := g.r.Float64() < narrated
	chapters := 3 + g.r.IntN(25)
	words := 800 + g.r.IntN(4000) // a chapter's

	z := zip.NewWriter(out)
	add := func(name string, body []byte, method uint16) error {
		w, err := z.CreateHeader(&zip.FileHeader{Name: name, Method: method})
		if err != nil {
			return err
		}
		_, err = w.Write(body)
		return err
	}
	if err := add("mimetype", []byte("application/epub+zip"), zip.Store); err != nil {
		return err
	}
	add("META-INF/container.xml", []byte(`<?xml version="1.0"?><container xmlns="urn:oasis:names:tc:opendocument:xmlns:container" version="1.0"><rootfiles><rootfile full-path="OEBPS/content.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`), zip.Deflate)

	dir := "ltr"
	if sc != "latin" {
		dir = "rtl"
	}
	var manifest, spine, nav strings.Builder
	for c := range chapters {
		var body strings.Builder
		fmt.Fprintf(&body, `<?xml version="1.0" encoding="utf-8"?><html xmlns="http://www.w3.org/1999/xhtml" lang="%s" dir="%s"><head><title>%d</title></head><body><h1>%d</h1>`, lang, dir, c+1, c+1)
		for left := words; left > 0; left -= 80 {
			fmt.Fprintf(&body, "<p>%s</p>", g.words(sc, min(left, 80)))
		}
		body.WriteString("</body></html>")
		add(fmt.Sprintf("OEBPS/c%03d.xhtml", c), []byte(body.String()), zip.Deflate)
		fmt.Fprintf(&manifest, `<item id="c%03d" href="c%03d.xhtml" media-type="application/xhtml+xml"/>`, c, c)
		fmt.Fprintf(&spine, `<itemref idref="c%03d"/>`, c)
		fmt.Fprintf(&nav, `<li><a href="c%03d.xhtml">%d</a></li>`, c, c+1)
	}
	add("OEBPS/nav.xhtml", []byte(`<?xml version="1.0" encoding="utf-8"?><html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops"><head><title>nav</title></head><body><nav epub:type="toc"><ol>`+nav.String()+`</ol></nav></body></html>`), zip.Deflate)
	manifest.WriteString(`<item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/>`)

	meta := ""
	if cover {
		pic, err := g.cover()
		if err != nil {
			return err
		}
		add("OEBPS/cover.jpg", pic, zip.Store)
		if epub3 {
			manifest.WriteString(`<item id="cover" href="cover.jpg" media-type="image/jpeg" properties="cover-image"/>`)
		} else {
			manifest.WriteString(`<item id="cover" href="cover.jpg" media-type="image/jpeg"/>`)
			meta = `<meta name="cover" content="cover"/>`
		}
	}
	if narr { // made-up sound: random bytes, stored, 30–80 MB, written 1 MB at a time
		w, err := z.CreateHeader(&zip.FileHeader{Name: "OEBPS/audio.mp3", Method: zip.Store})
		if err != nil {
			return err
		}
		chunk := make([]byte, 1<<20)
		for range 30 + g.r.IntN(50) {
			for j := 0; j+8 <= len(chunk); j += 8 {
				v := g.r.Uint64()
				for k := range 8 {
					chunk[j+k] = byte(v >> (8 * k))
				}
			}
			if _, err := w.Write(chunk); err != nil {
				return err
			}
		}
		add("OEBPS/c000.smil", []byte(`<smil xmlns="http://www.w3.org/ns/SMIL" version="3.0"><body><par><text src="c000.xhtml"/><audio src="audio.mp3" clipBegin="0s" clipEnd="1s"/></par></body></smil>`), zip.Deflate)
		manifest.WriteString(`<item id="audio" href="audio.mp3" media-type="audio/mpeg"/><item id="smil" href="c000.smil" media-type="application/smil+xml"/>`)
	}
	version := "3.0"
	if !epub3 {
		version = "2.0"
	}
	opf := fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?><package xmlns="http://www.idpf.org/2007/opf" version="%s" unique-identifier="id"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:identifier id="id">makelib-%d</dc:identifier><dc:title>%s</dc:title><dc:creator>%s</dc:creator><dc:language>%s</dc:language><dc:date>%d</dc:date>%s</metadata><manifest>%s</manifest><spine>%s</spine></package>`,
		version, i, title, author, lang, 1850+g.r.IntN(175), meta, manifest.String(), spine.String())
	add("OEBPS/content.opf", []byte(opf), zip.Deflate)
	return z.Close()
}

// cover is a JPEG of a book's shape: mostly FarsiEPUB's size (1600×2589), some small (500 px wide), a few large and
// noisy, near the 2 MB cap (library.MaxPictureBytes).
func (g gen) cover() ([]byte, error) {
	w, h, noise := 1600, 2589, 8
	switch k := g.r.IntN(10); {
	case k < 3:
		w, h = 500, 750
	case k == 9:
		w, h, noise = 1400, 2100, 90
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	a := color.RGBA{uint8(g.r.IntN(256)), uint8(g.r.IntN(256)), uint8(g.r.IntN(256)), 255}
	b := color.RGBA{uint8(g.r.IntN(256)), uint8(g.r.IntN(256)), uint8(g.r.IntN(256)), 255}
	for y := range h {
		f := y * 255 / h
		for x := range w {
			n := g.r.IntN(2*noise+1) - noise
			img.Pix[img.PixOffset(x, y)+0] = clamp((int(a.R)*(255-f)+int(b.R)*f)/255 + n)
			img.Pix[img.PixOffset(x, y)+1] = clamp((int(a.G)*(255-f)+int(b.G)*f)/255 + n)
			img.Pix[img.PixOffset(x, y)+2] = clamp((int(a.B)*(255-f)+int(b.B)*f)/255 + n)
			img.Pix[img.PixOffset(x, y)+3] = 255
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85}); err != nil {
		return nil, err
	}
	if buf.Len() > library.MaxPictureBytes { // over the cap: smaller, as a real book's would have to be to show
		buf.Reset()
		jpeg.Encode(&buf, img, &jpeg.Options{Quality: 60})
	}
	return buf.Bytes(), nil
}

// forgetSizes rewrites DIR/library.json with no book's size kept.
func forgetSizes(dir string) error {
	p := filepath.Join(dir, "library.json")
	raw, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	var books []library.Book
	if err := json.Unmarshal(raw, &books); err != nil {
		return err
	}
	for i := range books {
		books[i].Size = 0
	}
	out, err := json.MarshalIndent(books, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, append(out, '\n'), 0o644)
}

func clamp(v int) uint8 { return uint8(min(max(v, 0), 255)) }

// timeLibrary times the library's steps on DIR as the reader takes them (libraryview.go's choose): the scan with no
// library.json (every book's metadata read), the scan again (the hashes alone), each twice; the shelf (every book's
// place and mark), before and after a tenth of the books were opened; then a few covers made.
func timeLibrary(dir string) error {
	os.Remove(filepath.Join(dir, "library.json"))
	os.RemoveAll(filepath.Join(dir, "places"))
	os.RemoveAll(filepath.Join(dir, "covers"))
	step := func(name string, f func()) {
		t := time.Now()
		f()
		fmt.Printf("time\t%s\t%.0f ms\n", name, float64(time.Since(t).Microseconds())/1000)
	}
	var books []library.Book
	step("scan, first (no library.json)", func() { books = library.Scan(dir) })
	step("scan, again", func() { library.Scan(dir) })
	step("scan, again", func() { library.Scan(dir) })
	step("shelf, none opened", func() { library.Shelf(books, dir) })
	// a tenth opened (a place file each), a few marked finished
	os.MkdirAll(filepath.Join(dir, "places"), 0o755)
	for i, b := range books {
		if i%10 == 0 {
			os.WriteFile(filepath.Join(dir, "places", b.ID+".place"), []byte(fmt.Sprintf("%d 0 %.3f\n", i%7, float64(i%100)/100)), 0o644)
		}
		if i%50 == 0 {
			library.MarkFinished(dir, b.ID)
		}
	}
	step("shelf, a tenth opened", func() { library.Shelf(books, dir) })
	if st, err := os.Stat(filepath.Join(dir, "library.json")); err == nil {
		fmt.Printf("size\tlibrary.json\t%d KB\n", st.Size()>>10)
	}
	// covers: the first 20 with a picture, at the Kobo's tile size (1264 px wide: librarycovers.go's coverTileW)
	tw := (1264 - 2*40 - 3*36) / 4
	made, t := 0, time.Now()
	var size int64
	for _, b := range books {
		if b.Cover == "" || made == 20 {
			continue
		}
		if err := library.MakeCover(dir, b, tw, tw*3/2); err != nil {
			fmt.Printf("cover\t%s\t%v\n", b.Path, err)
			continue
		}
		if st, err := os.Stat(library.CoverFile(dir, b.Hash)); err == nil {
			size += st.Size()
		}
		made++
	}
	if made > 0 {
		fmt.Printf("time\ta cover made (of %d)\t%.0f ms\n", made, float64(time.Since(t).Microseconds())/1000/float64(made))
		fmt.Printf("size\ta cover kept\t%d KB\n", size/int64(made)>>10)
	}
	return nil
}
