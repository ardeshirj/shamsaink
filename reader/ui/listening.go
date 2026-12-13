package ui

import (
	"fmt"
	"image"
	"image/draw"

	blitz "shamsainkengine"
)

// Listening is what the Listening screen shows (planned 2026-12-12, "Narration through sleep"): the book, the chapter the
// voice is in, how far into it, and whether it plays.
type Listening struct {
	Title, Author, Chapter string
	Dir, Lang              string  // the book's direction ("rtl", "ltr") and language: its title, author and chapter in them
	Share                  float64 // how much of the chapter has been heard, 0 to 1
	MinutesLeft            int     // of the chapter
	Playing                bool    // else paused
	StopsIn                int     // minutes until Stop after stops the narration; 0: not set
}

// DrawListening draws the Listening screen (planned), w by h, its buttons' boxes with it: the page's place while the
// narration plays on with the page put away (listening.html). Its small cover is the book's picture fitted to the box
// the page leaves for it (SleepCover), or its cover of words (DrawSleepWords); cover nil: the words of book.
func DrawListening(cover image.Image, book SleepBook, l Listening, dark bool, fonts *blitz.Fonts, w, h int) (*image.RGBA, map[string]image.Rectangle) {
	stops := ""
	if l.StopsIn > 0 {
		stops = fmt.Sprintf(word("listening-stops"), l.StopsIn)
	}
	cw := w * 3 / 10 // a small cover: under a third of the screen's width, the controls the screen's middle
	ch := cw * 3 / 2
	html, ids := render("listening.html", struct {
		Listening
		CoverW, CoverH, Top   int
		Left, ShareCSS, Stops string
	}{l, cw, ch, h / 30, fmt.Sprintf(word("listening-left"), l.MinutesLeft), fmt.Sprintf("%.1f", 100*l.Share), stops})
	o := blitz.Options{Width: w, Height: h, Margin: panelMarginPx, FontSize: panelFontPx}
	b := blitz.New([]string{"listening.html"}, readFor(html), o, fonts)
	defer b.Close()
	b.Layout(0)
	g := image.NewGray(image.Rect(0, 0, w, h))
	b.Draw(0, g)
	boxes := map[string]image.Rectangle{}
	for _, id := range ids {
		if p, rs := b.Find(0, id); p == 0 {
			boxes[id] = union(rs)
		}
	}
	if dark {
		g = invertGray(g)
	}
	img := image.NewRGBA(g.Rect)
	draw.Draw(img, img.Rect, g, image.Point{}, draw.Src)
	if _, rs := b.Find(0, "cover"); len(rs) > 0 {
		at := union(rs)
		var c image.Image
		if cover != nil {
			c = SleepCover(cover, at.Dx(), at.Dy(), dark)
		} else {
			wg := DrawSleepWords(book, fonts, at.Dx(), at.Dy())
			if dark {
				wg = invertGray(wg)
			}
			c = wg
		}
		draw.Draw(img, at, c, image.Point{}, draw.Src)
	}
	return img, boxes
}

// invertGray is g with every grey inverted, as dark mode shows a page.
func invertGray(g *image.Gray) *image.Gray {
	o := image.NewGray(g.Rect)
	for i, v := range g.Pix {
		o.Pix[i] = 255 - v
	}
	return o
}
