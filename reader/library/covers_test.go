package library

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A cover is kept in colour (2026-11-24): its file read back is the picture made small, its shape kept, red where the
// picture is red and blue where it is blue; its grey is the colours' light; a grey PNG kept before is removed, and the
// listing of kept covers finds the new one.
func TestCoverKeptInColour(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "books"), 0o755)
	f, _ := os.Create(filepath.Join(dir, "books", "c.epub"))
	z := zip.NewWriter(f)
	w, _ := z.Create("OEBPS/cover.png")
	pic := image.NewRGBA(image.Rect(0, 0, 200, 300)) // red above, blue below
	for y := range 300 {
		for x := range 200 {
			c := color.RGBA{220, 20, 20, 255}
			if y >= 150 {
				c = color.RGBA{20, 20, 220, 255}
			}
			pic.Set(x, y, c)
		}
	}
	png.Encode(w, pic)
	z.Close()
	f.Close()
	os.MkdirAll(filepath.Join(dir, "covers"), 0o755)
	os.WriteFile(oldCoverFile(dir, "h"), []byte("a grey PNG"), 0o644)

	b := Book{Path: "books/c.epub", Cover: "OEBPS/cover.png", Hash: "h"}
	if err := MakeCover(dir, b, 20, 30); err != nil {
		t.Fatal(err)
	}
	c, err := ReadCover(CoverFile(dir, "h"))
	if err != nil {
		t.Fatal(err)
	}
	if c.W != 20 || c.H != 30 {
		t.Fatalf("kept %d by %d, want 20 by 30", c.W, c.H)
	}
	at := func(x, y int) []byte { return c.RGB[(y*c.W+x)*3 : (y*c.W+x)*3+3] }
	if p := at(10, 5); p[0] != 220 || p[2] != 20 {
		t.Errorf("top %v, want red", p)
	}
	if p := at(10, 25); p[0] != 20 || p[2] != 220 {
		t.Errorf("bottom %v, want blue", p)
	}
	if g, want := c.Grey().GrayAt(10, 5).Y, color.GrayModel.Convert(color.RGBA{220, 20, 20, 255}).(color.Gray).Y; g != want {
		t.Errorf("red's grey %d, want %d", g, want)
	}
	if _, err := os.Stat(oldCoverFile(dir, "h")); err == nil {
		t.Error("the grey PNG kept before is still there")
	}
	if !CoversMade(dir)["h"] {
		t.Error("CoversMade does not list it")
	}
	// a file cut short is not read as a cover (made again)
	os.WriteFile(CoverFile(dir, "cut"), []byte{20, 0, 0, 0, 30, 0, 0, 0, 1, 2, 3}, 0o644)
	if _, err := ReadCover(CoverFile(dir, "cut")); err == nil {
		t.Error("a cut file read as a cover")
	}
}

// coverEPUB writes an EPUB at file whose cover picture (EPUB 3's cover-image) is pic.
func coverEPUB(t *testing.T, file string, pic image.Image) {
	t.Helper()
	os.MkdirAll(filepath.Dir(file), 0o755)
	f, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	add := func(name string) io.Writer { w, _ := z.Create(name); return w }
	io.WriteString(add("mimetype"), "application/epub+zip")
	io.WriteString(add("META-INF/container.xml"), `<?xml version="1.0"?><container xmlns="urn:oasis:names:tc:opendocument:xmlns:container" version="1.0"><rootfiles><rootfile full-path="OEBPS/content.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`)
	io.WriteString(add("OEBPS/content.opf"), `<?xml version="1.0"?><package xmlns="http://www.idpf.org/2007/opf" version="3.0"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>C</dc:title></metadata><manifest><item id="c" href="cover.png" media-type="image/png" properties="cover-image"/></manifest></package>`)
	png.Encode(add("OEBPS/cover.png"), pic)
	z.Close()
	f.Close()
}

// The sleep screen's cover (2026-12-02): the book's cover whole, as large as fits the screen (smaller covers made
// larger, larger ones smaller), its colours kept; made once (kept: not made again); one kept, the last book's; a book
// with no cover picture is an error, nothing kept.
func TestSleepCover(t *testing.T) {
	dir := t.TempDir()
	pic := image.NewRGBA(image.Rect(0, 0, 200, 300)) // red above, blue below; 2 by 3
	for y := range 300 {
		for x := range 200 {
			c := color.RGBA{220, 20, 20, 255}
			if y >= 150 {
				c = color.RGBA{20, 20, 220, 255}
			}
			pic.Set(x, y, c)
		}
	}
	small := filepath.Join(dir, "books", "small.epub")
	coverEPUB(t, small, pic)
	made, err := MakeSleepCover(dir, small, "a", 600, 800) // a 3 by 4 screen: as tall as it, narrower
	if err != nil || !made {
		t.Fatalf("made %v, %v", made, err)
	}
	c, err := ReadCover(SleepCoverFile(dir, "a"))
	if err != nil {
		t.Fatal(err)
	}
	if c.W != 533 || c.H != 800 {
		t.Errorf("kept %d by %d, want 533 by 800 (whole, as tall as the screen)", c.W, c.H)
	}
	if p := c.RGB[(100*c.W+266)*3:]; p[0] < 200 || p[2] > 40 {
		t.Errorf("top %v, want red", p[:3])
	}
	if p := c.RGB[(700*c.W+266)*3:]; p[2] < 200 || p[0] > 40 {
		t.Errorf("bottom %v, want blue", p[:3])
	}
	if made, err := MakeSleepCover(dir, small, "a", 600, 800); made || err != nil {
		t.Errorf("kept already: made again (%v, %v)", made, err)
	}
	big := filepath.Join(dir, "books", "big.epub")
	bigPic := image.NewRGBA(image.Rect(0, 0, 1600, 1600)) // square, larger than the screen: as wide as it
	coverEPUB(t, big, bigPic)
	if _, err := MakeSleepCover(dir, big, "b", 600, 800); err != nil {
		t.Fatal(err)
	}
	if c, _ := ReadCover(SleepCoverFile(dir, "b")); c.W != 600 || c.H != 600 {
		t.Errorf("kept %d by %d, want 600 by 600", c.W, c.H)
	}
	if _, err := os.Stat(SleepCoverFile(dir, "a")); err == nil {
		t.Error("the other book's sleep cover is still kept")
	}
	none := filepath.Join(dir, "books", "none.epub")
	makeEPUB(t, none, "<dc:title>N</dc:title>")
	if _, err := MakeSleepCover(dir, none, "n", 600, 800); err == nil {
		t.Error("a book with no cover picture: no error")
	}
	if _, err := os.Stat(SleepCoverFile(dir, "n")); err == nil {
		t.Error("a sleep cover kept for a book with no cover picture")
	}
}

// A cover picture is capped (2026-12-07): one over MaxPicturePixels or MaxPictureBytes is refused before it is decoded
// (ErrTooLarge), and a book whose cover is so makes no cover (its cover of words is shown); one under both is decoded.
func TestPictureCapped(t *testing.T) {
	enc := func(pic image.Image) []byte {
		var b bytes.Buffer
		png.Encode(&b, pic)
		return b.Bytes()
	}
	if _, err := DecodePicture(bytes.NewReader(enc(image.NewGray(image.Rect(0, 0, 1600, 2589))))); err != nil {
		t.Errorf("FarsiEPUB's size: %v", err)
	}
	big := image.NewGray(image.Rect(0, 0, 4000, 3001)) // 12,004,000 pixels, a small file
	if _, err := DecodePicture(bytes.NewReader(enc(big))); !errors.Is(err, ErrTooLarge) {
		t.Errorf("12 MP and more: %v, want ErrTooLarge", err)
	}
	noise := image.NewRGBA(image.Rect(0, 0, 1000, 1000)) // 1 MP, but noise: about 4 MB as a PNG
	r := rand.New(rand.NewPCG(1, 2))
	for i := range noise.Pix {
		noise.Pix[i] = byte(r.Uint32())
	}
	if _, err := DecodePicture(bytes.NewReader(enc(noise))); !errors.Is(err, ErrTooLarge) {
		t.Errorf("over 2 MB: %v, want ErrTooLarge", err)
	}
	// a small JPEG whose header says 50000 by 50000: 2.5 billion pixels, over int's range on the devices (32-bit ARM),
	// where the cap's product once overflowed and let it through to the decoder (review R1, 2026-12-12)
	var small bytes.Buffer
	jpeg.Encode(&small, image.NewGray(image.Rect(0, 0, 8, 8)), nil)
	huge := small.Bytes()
	for i := 0; i+8 < len(huge); i++ {
		if huge[i] == 0xFF && huge[i+1] == 0xC0 { // SOF0: length (2), precision (1), height (2), width (2)
			binary.BigEndian.PutUint16(huge[i+5:], 50000)
			binary.BigEndian.PutUint16(huge[i+7:], 50000)
			break
		}
	}
	if cfg, err := jpeg.DecodeConfig(bytes.NewReader(huge)); err != nil || cfg.Width != 50000 {
		t.Fatalf("the patched JPEG: %v %v", cfg, err)
	}
	if _, err := DecodePicture(bytes.NewReader(huge)); !errors.Is(err, ErrTooLarge) {
		t.Errorf("a JPEG saying 50000×50000: %v, want ErrTooLarge", err)
	}
	// the same count with the devices' 32-bit int, here too: 50000 × 50000 wraps to a negative int32
	if !overCap(int32(50000), int32(50000)) || !overCap(int32(65535), int32(65535)) || overCap(int32(4000), int32(3000)) {
		t.Error("the cap counted in 32 bits")
	}
	dir := t.TempDir()
	coverEPUB(t, filepath.Join(dir, "books", "big.epub"), big)
	if err := MakeCover(dir, Book{Path: "books/big.epub", Hash: "big", Cover: "OEBPS/cover.png"}, 100, 150); !errors.Is(err, ErrTooLarge) {
		t.Errorf("MakeCover of a cover too large: %v, want ErrTooLarge", err)
	}
	if _, err := os.Stat(CoverFile(dir, "big")); err == nil {
		t.Error("a cover too large was kept")
	}
}

// A catalogue's cover: made small from its picture, capped as a book's, and only the newest PictureCoversKept kept.
func TestPictureCover(t *testing.T) {
	dir := t.TempDir()
	var b bytes.Buffer
	png.Encode(&b, image.NewGray(image.Rect(0, 0, 400, 600)))
	f := PictureCoverFile(dir, "https://example.org/covers/1.png")
	if err := MakePictureCover(f, b.Bytes(), 100, 150); err != nil {
		t.Fatal(err)
	}
	if c, err := ReadCover(f); err != nil || c.W != 100 || c.H != 150 {
		t.Errorf("kept %d by %d (%v), want 100 by 150", c.W, c.H, err)
	}
	if !PictureCoversMade(dir)[f] {
		t.Error("PictureCoversMade does not list it")
	}
	var big bytes.Buffer
	png.Encode(&big, image.NewGray(image.Rect(0, 0, 4000, 3001)))
	tooBig := PictureCoverFile(dir, "https://example.org/covers/big.png")
	if err := MakePictureCover(tooBig, big.Bytes(), 100, 150); !errors.Is(err, ErrTooLarge) {
		t.Errorf("a picture too large: %v, want ErrTooLarge", err)
	}
	if _, err := os.Stat(tooBig); err == nil {
		t.Error("a picture too large was kept")
	}
	// one more than are kept: the one unused longest goes, not one made earlier but used since
	old := time.Now().Add(-time.Hour)
	os.Chtimes(f, old, old)
	used := PictureCoverFile(dir, "used")
	if err := MakePictureCover(used, b.Bytes(), 10, 15); err != nil {
		t.Fatal(err)
	}
	os.Chtimes(used, old.Add(-time.Hour), old.Add(-time.Hour))
	UsePictureCover(used)
	for i := range PictureCoversKept - 1 { // with f and used: one over
		if err := MakePictureCover(PictureCoverFile(dir, fmt.Sprint("p", i)), b.Bytes(), 10, 15); err != nil {
			t.Fatal(err)
		}
	}
	if n := len(PictureCoversMade(dir)); n != PictureCoversKept {
		t.Errorf("%d kept, want %d", n, PictureCoversKept)
	}
	if _, err := os.Stat(f); err == nil {
		t.Error("the one unused longest was kept")
	}
	if _, err := os.Stat(used); err != nil {
		t.Error("one used again was removed")
	}
}
