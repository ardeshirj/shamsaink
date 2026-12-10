package main

import (
	"image"
	"os"
	"strings"
	"testing"

	blitz "shamsainkengine"
)

// A box with a border (lesson 1's answer choices, display: block; its "Try it", around paragraphs) is drawn whole on its page wherever the page breaks
// near it: a page reaches from its first line's box to its last's, their borders and padding included (2026-12-09, the
// maintainer: a choice's border was cut off at a page's top or bottom).
func TestBoxWholeOnPage(t *testing.T) {
	dir := os.Getenv("FONTS")
	if dir == "" {
		t.Skip("FONTS not set")
	}
	fonts := blitz.LoadFonts(dir)
	const w, h, m = 600, 400, 10
	for n := 1; n <= 16; n++ { // the box's place moved down a line at a time, across the first page break
		html := `<html><body>` + strings.Repeat("<p style=\"margin: 0\">A line.</p>", n) +
			`<p id="b" style="margin: 0; border: 3px solid black; padding: 18px 8px">Choice</p>` +
			`<p style="margin: 0"><a id="a" href="#x" style="display: block; margin: 0.3em 0; border: 2px solid black; border-radius: 0.3em; padding: 0 0.4em; box-sizing: border-box">(a) a choice</a></p>` +
			`<div id="d" style="margin: 0; border: 3px solid black; padding: 18px 8px"><p style="margin: 0">Try it.</p><p style="margin: 0">Read it.</p></div>` +
			strings.Repeat("<p style=\"margin: 0\">A line.</p>", 20) + `</body></html>`
		b := blitz.New([]string{"a.html"}, func(string) ([]byte, error) { return []byte(html), nil },
			blitz.Options{Width: w, Height: h, Margin: m, FontSize: 20}, fonts)
		for _, id := range []string{"b", "a", "d"} { // a box around its lines, a block link in a paragraph (lesson 1's choice), a box around paragraphs
			page, box := b.Find(0, id)
			if id == "d" && page >= 0 && len(box) == 0 { // split between its paragraphs: on no one page whole
				continue
			}
			if page < 0 || len(box) != 1 {
				t.Fatalf("%d lines before: box %s not found: page %d, %v", n, id, page, box)
			}
			img := image.NewGray(image.Rect(0, 0, w, h))
			b.Draw(page, img)
			r, x := box[0], (box[0].Min.X+box[0].Max.X)/2
			if r.Max.Y > h-m { // runs onto the next page: its top only on this one
				r.Max.Y = r.Min.Y + 3
			}
			for _, y := range []int{r.Min.Y + 1, r.Max.Y - 2} { // inside its top and bottom borders
				if y < 0 || y >= h || img.GrayAt(x, y).Y > 128 {
					t.Errorf("%d lines before: box %s %v on page %d not drawn at y %d", n, id, r, page, y)
				}
			}
		}
		b.Close()
	}
}
