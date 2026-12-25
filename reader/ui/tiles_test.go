//go:build blitz

package ui

import (
	"image"
	"os"
	"testing"

	blitz "shamsainkengine"
)

// The narration's badge over a cover picture: the disc as laid out, the picture kept outside it and
// nothing touched off the picture, so a colour screen
// (device.Patch: colour where the page still has the picture's grey) shows the picture round it.
func TestPaintBadge(t *testing.T) {
	r := image.Rect(10, 10, 10+badgeSize, 10+badgeSize)
	laid, img := image.NewGray(image.Rect(0, 0, 80, 80)), image.NewGray(image.Rect(0, 0, 80, 80))
	for i := range img.Pix {
		laid.Pix[i], img.Pix[i] = 255, 90
	}
	paintBadge(img, laid, r, image.Rect(20, 0, 80, 80)) // the picture from x 20 on: the badge hangs out of it
	if g := img.GrayAt(36, 36).Y; g != 255 {
		t.Errorf("the disc's middle is %d, not the paper laid out", g)
	}
	for _, p := range []image.Point{r.Min, {r.Max.X - 1, r.Max.Y - 1}, {5, 36}, {14, 36}} {
		if g := img.GrayAt(p.X, p.Y).Y; g != 90 {
			t.Errorf("%v, outside the disc or off the picture, is %d, not the picture", p, g)
		}
	}
}

// The badge hangs out of its cover whole on every row: the first row's too, at the page's top, where the engine draws
// nothing above the first line (cut there until tilePad): the first and the second row's badge are the same picture.
func TestBadgeWholeOnFirstRow(t *testing.T) {
	dir := os.Getenv("FONTS")
	if dir == "" {
		t.Skip("FONTS not set")
	}
	f := blitz.LoadFonts(dir)
	books := make([]Book, tileCols+1)
	for i := range books {
		books[i] = Book{Title: "A", Narrated: true, Read: -1}
	}
	const w, h = 1264, 1680
	l := NewLibraryTiles(books, "", libraryHead(f, w), f, w, h)
	defer l.Close()
	img := screenOf(w, h, l.Draw)
	first, below := l.Boxes()["e0"].Min, l.Boxes()["e4"].Min
	for y := -18; y < 34; y++ {
		for x := -18; x < 34; x++ {
			if a, b := img.GrayAt(first.X+x, first.Y+y).Y, img.GrayAt(below.X+x, below.Y+y).Y; a != b {
				t.Fatalf("the first row's badge differs from the second's at %d,%d: %d, not %d", x, y, a, b)
			}
		}
	}
	if g := img.GrayAt(first.X+8, first.Y-17).Y; g > 100 {
		t.Errorf("no outline at the badge's top: %d", g)
	}
}
