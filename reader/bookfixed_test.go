//go:build blitz

package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"slices"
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

// A picture straight in the spine (in a folder of its own, its name with a space) is drawn as a page of its own size,
// fitted as the HTML pages are.
func TestFixedLayoutPictureInSpine(t *testing.T) {
	files := fixedBook(t)
	read := readPictures(func(path string) ([]byte, error) {
		if path == "img/the page.png" {
			return files("p.png")
		}
		return nil, nil
	})
	b := blitz.New([]string{"img/the page.png" + pictureSuffix}, read,
		blitz.Options{Width: 300, Height: 300, Margin: 40, FontSize: 30, Fixed: true}, nil)
	defer b.Close()
	b.Layout(0)
	img := image.NewGray(image.Rect(0, 0, 300, 300))
	b.Draw(0, img)
	for _, c := range []struct {
		x, y int
		want uint8
	}{{25, 150, 255}, {55, 2, 0}, {55, 297, 0}, {145, 150, 0}, {155, 150, 255}, {275, 150, 255}} {
		if got := img.GrayAt(c.x, c.y).Y; got != c.want {
			t.Errorf("at (%d, %d): grey %d, want %d", c.x, c.y, got, c.want)
		}
	}
}

// An SVG's size, as its page's viewport: width and height in pixels, else its viewBox.
func TestSVGSize(t *testing.T) {
	for _, c := range []struct {
		svg  string
		w, h int
	}{
		{`<svg xmlns="http://www.w3.org/2000/svg" width="1100" height="1700">`, 1100, 1700},
		{`<?xml version="1.0"?><svg version="1.1" width="100%" height="100%" viewBox="0 0 1100 1700">`, 1100, 1700},
		{`<svg width='600px' height='800px' viewBox="0,0,30,40">`, 600, 800},
		{`<svg width="368.5pt" height="581.1pt" viewBox="0.00 0.00 368.5 581.1">`, 369, 581},
		{`<svg>`, 0, 0},
	} {
		if w, h := svgSize([]byte(c.svg)); w != c.w || h != c.h {
			t.Errorf("%s: %d×%d, want %d×%d", c.svg, w, h, c.w, c.h)
		}
	}
}

// A picture drawn larger than it is (the 400×600 page on an 800×1200 screen, twice its size) is softened as much on the
// screen as one drawn smaller (not twice as much: the blur is made before it is enlarged), as an <img> and as an SVG's
// <image>; and enlarged bicubic, its edge no wider than a few pixels.
func TestFixedLayoutSoftenEnlarged(t *testing.T) {
	files := fixedBook(t)
	svg := []byte(`<html xmlns="http://www.w3.org/1999/xhtml" xmlns:xlink="http://www.w3.org/1999/xlink"><head>` +
		`<meta name="viewport" content="width=400, height=600"/><style>body{margin:0}</style></head><body>` +
		`<svg xmlns="http://www.w3.org/2000/svg" width="400" height="600" viewBox="0 0 400 600">` +
		`<image width="400" height="600" xlink:href="p.png"/></svg></body></html>`)
	read := func(p string) ([]byte, error) {
		if strings.TrimPrefix(p, "/") == "s.xhtml" {
			return svg, nil
		}
		return files(p)
	}
	fonts := blitz.LoadFonts(os.Getenv("FONTS"))
	defer fonts.Free()
	edge := func(doc string, soften float32) (n int, row []uint8) {
		// the reader's fonts: without any, a line (the SVG's, inline) has no room
		b := blitz.New([]string{doc}, read, blitz.Options{Width: 800, Height: 1200, FontSize: 30, Fixed: true, Soften: soften}, fonts)
		defer b.Close()
		b.Layout(0)
		img := image.NewGray(image.Rect(0, 0, 800, 1200))
		b.Draw(0, img)
		for x := 390; x < 410; x++ {
			g := img.GrayAt(x, 600).Y
			row = append(row, g)
			if g > 10 && g < 245 {
				n++
			}
		}
		return n, row
	}
	for _, doc := range []string{"a.xhtml", "s.xhtml"} {
		sharpN, sharp := edge(doc, 0)
		softN, soft := edge(doc, 0.8)
		t.Logf("%s: sharp %d %v, softened %d %v", doc, sharpN, sharp, softN, soft)
		if sharpN > 4 {
			t.Errorf("%s, not softened: the enlarged edge %v has %d greys, want 4 or fewer", doc, sharp, sharpN)
		}
		if slices.Equal(soft, sharp) || softN > sharpN+3 {
			t.Errorf("%s, softened by 0.8 px: the edge %v (%d greys) should differ from unsoftened %v and be no more than 3 greys wider", doc, soft, softN, sharp)
		}
	}
}

// A colour page keeps its colours (experiment 24): the picture's red and blue where they are, white around the page,
// and its greys as Draw gives them; a page of greys says it has none.
func TestFixedLayoutColour(t *testing.T) {
	pic := image.NewRGBA(image.Rect(0, 0, 400, 600))
	for y := 0; y < 600; y++ {
		for x := 0; x < 400; x++ {
			c := color.RGBA{R: 214, G: 40, B: 40, A: 255} // red on the left half, blue on the right
			if x >= 200 {
				c = color.RGBA{R: 29, G: 78, B: 137, A: 255}
			}
			pic.SetRGBA(x, y, c)
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, pic); err != nil {
		t.Fatal(err)
	}
	grey := fixedBook(t)
	read := func(p string) ([]byte, error) {
		switch strings.TrimPrefix(p, "/") {
		case "c.xhtml":
			return []byte(`<html xmlns="http://www.w3.org/1999/xhtml"><head><meta name="viewport" content="width=400, height=600"/>` +
				`<style>body{margin:0}img{display:block;width:400px;height:600px}</style></head><body><img src="c.png"/></body></html>`), nil
		case "c.png":
			return b.Bytes(), nil
		}
		return grey(p)
	}
	// 300×300: the page at half size, 200×300, from x = 50
	bk := blitz.New([]string{"a.xhtml", "c.xhtml"}, read, blitz.Options{Width: 300, Height: 300, FontSize: 30, Fixed: true}, nil)
	defer bk.Close()
	bk.Layout(0)
	bk.Layout(1)
	img, want := image.NewGray(image.Rect(0, 0, 300, 300)), image.NewGray(image.Rect(0, 0, 300, 300))
	rgb := make([]byte, 3*300*300)
	if bk.DrawColour(0, img, rgb) {
		t.Error("a page of greys says it has colour")
	}
	if !bk.DrawColour(1, img, rgb) {
		t.Fatal("the colour page says it has no colour")
	}
	bk.Draw(1, want)
	if !bytes.Equal(img.Pix, want.Pix) {
		t.Error("DrawColour's greys differ from Draw's")
	}
	at := func(x, y int) [3]byte { i := 3 * (y*300 + x); return [3]byte{rgb[i], rgb[i+1], rgb[i+2]} }
	near := func(got, want [3]byte) bool {
		for i := range got {
			if d := int(got[i]) - int(want[i]); d < -6 || d > 6 {
				return false
			}
		}
		return true
	}
	for _, c := range []struct {
		x, y int
		want [3]byte
	}{{100, 150, [3]byte{214, 40, 40}}, {200, 150, [3]byte{29, 78, 137}}, {20, 150, [3]byte{255, 255, 255}}, {280, 150, [3]byte{255, 255, 255}}} {
		if got := at(c.x, c.y); !near(got, c.want) {
			t.Errorf("at (%d, %d) the colour is %v, want %v", c.x, c.y, got, c.want)
		}
	}
}
