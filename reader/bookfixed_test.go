//go:build blitz

package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	blitz "shamsainkengine"
)

// A fixed-layout book's files: two pages with a 400×600 viewport (the second states it with its attributes the other
// way round), each a picture of the page's size, black on its left half and white on its right, and a box placed at
// (100, 200), 100 px square, on the first.
func fixedBook(t *testing.T) blitz.ReadFunc {
	pic := image.NewGray(image.Rect(0, 0, 400, 600))
	for y := 0; y < 600; y++ {
		for x := 0; x < 400; x++ {
			pic.SetGray(x, y, color.Gray{Y: map[bool]uint8{true: 0, false: 255}[x < 200]})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, pic); err != nil {
		t.Fatal(err)
	}
	page := func(meta, extra string) []byte {
		return []byte(`<html xmlns="http://www.w3.org/1999/xhtml"><head>` + meta + `<style>body{margin:0}img{display:block;width:400px;height:600px}` +
			`#box{position:absolute;left:100px;top:200px;width:100px;height:100px}</style></head><body><img src="p.png"/>` + extra + `</body></html>`)
	}
	files := map[string][]byte{
		"a.xhtml": page(`<meta name="viewport" content="width=400, height=600"/>`, `<div id="box"></div>`),
		"b.xhtml": page(`<meta content="width=400,height=600" name="viewport"/>`, ""),
		"p.png":   b.Bytes(),
	}
	return func(path string) ([]byte, error) { return files[strings.TrimPrefix(path, "/")], nil }
}

// Each document is one page, drawn whole at the scale that fits the screen (300×300: half size, 200×300) and centred
// (50 px in), white around it; the margin and the text size are not used.
func TestFixedLayoutFitted(t *testing.T) {
	b := blitz.New([]string{"a.xhtml", "b.xhtml"}, fixedBook(t),
		blitz.Options{Width: 300, Height: 300, Margin: 40, FontSize: 30, Fixed: true}, nil)
	defer b.Close()
	b.Layout(0)
	b.Layout(1)
	if b.Pages() != 2 {
		t.Fatalf("%d pages, want one a document: 2", b.Pages())
	}
	for n := range 2 {
		img := image.NewGray(image.Rect(0, 0, 300, 300))
		b.Draw(n, img)
		for _, c := range []struct {
			x, y int
			want uint8
			what string
		}{
			{25, 150, 255, "left of the page"},
			{275, 150, 255, "right of the page"},
			{55, 2, 0, "the picture's black half, at the top (no margin)"},
			{55, 297, 0, "the picture's black half, at the bottom (the page's whole height)"},
			{145, 150, 0, "the black half's end"},
			{155, 150, 255, "the white half"},
		} {
			if got := img.GrayAt(c.x, c.y).Y; got != c.want {
				t.Errorf("page %d at (%d, %d), %s: grey %d, want %d", n, c.x, c.y, c.what, got, c.want)
			}
		}
	}
}

// An element's box on a fixed-layout page is where the page is drawn: scaled and moved with it.
func TestFixedLayoutFind(t *testing.T) {
	b := blitz.New([]string{"a.xhtml", "b.xhtml"}, fixedBook(t),
		blitz.Options{Width: 300, Height: 300, Margin: 40, FontSize: 30, Fixed: true}, nil)
	defer b.Close()
	page, boxes := b.Find(0, "box")
	want := image.Rect(50+50, 100, 50+100, 150)
	if page != 0 || len(boxes) != 1 || boxes[0] != want {
		t.Fatalf("the box: page %d, %v; want page 0, [%v]", page, boxes, want)
	}
}

// Softened, a picture's sharp edge (black to white at the page's middle) runs through greys; not softened, it does
// not.
func TestFixedLayoutSoften(t *testing.T) {
	edge := func(soften float32) []uint8 {
		b := blitz.New([]string{"a.xhtml"}, fixedBook(t),
			blitz.Options{Width: 300, Height: 300, Fixed: true, Soften: soften}, nil)
		defer b.Close()
		b.Layout(0)
		img := image.NewGray(image.Rect(0, 0, 300, 300))
		b.Draw(0, img)
		var row []uint8
		for x := 146; x < 154; x++ {
			row = append(row, img.GrayAt(x, 150).Y)
		}
		return row
	}
	greys := func(row []uint8) (n int) {
		for _, g := range row {
			if g > 10 && g < 245 {
				n++
			}
		}
		return n
	}
	sharp, soft := edge(0), edge(0.8)
	if n := greys(sharp); n > 0 {
		t.Errorf("not softened, the edge %v has %d greys, want none", sharp, n)
	}
	if n := greys(soft); n < 2 {
		t.Errorf("softened by 0.8 px, the edge %v has %d greys, want 2 or more", soft, n)
	}
}
