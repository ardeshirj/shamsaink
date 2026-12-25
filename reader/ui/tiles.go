package ui

import (
	"fmt"
	"image"
	"math"
	"slices"

	blitz "shamsainkengine"

	"shamsainkreader/device"
	"shamsainkreader/library"
)

// The library as tiles (2026-11-23, in place of its rows): a book a tile, four a row, three rows a page (2026-11-24),
// each the shape of a book (2 by 3): its cover picture shown whole when it has one (kept small when the book was added,
// library/covers.go), else a cover of its own words (title and author; the year is in its dialog) in its own direction,
// centred on plain paper, so a mixed shelf has no column to share. One mark on a tile, headphones over its cover's top
// corner, partly outside it, when the book can be listened to (2026-12-24; paintBadge): the share read, new and finished are in the dialog a finger held on it opens (DrawBookDetails), and the filters; but in the Reading
// filter, the share read as a thin line beside each cover, filled from its foot (2026-12-03).

type tile struct {
	ID, Title, Author, Dir string
	Size                   string // the library's cover of words, its title's size (titleSize); "" for a catalogue's, small
	Pic                    bool
	// Blank: an empty slot filling a page's last row and rows, so a page of one book has the grid of a full page,
	// its tiles from the top left and in the places tapped (the slots, from a full page)
	Blank bool
	// Bar: the share read (Pct, per cent) as a line in the gap after the cover, filled from its foot (Book.Bar)
	Bar bool
	Pct int
	// Narrated: the headphones over the cover's top corner (Book.Narrated; a catalogue's, a narrated copy to download)
	Narrated bool
}

// A picture is a cover as painted on a tile: its grey, and its colours when they are kept (nil: grey alone).
type picture struct {
	grey   *image.Gray
	colour *library.Cover
}

// readCover is a kept cover's picture (library.CoverFile), or a blank one if it cannot be read (made again later).
func readCover(file string) picture {
	if c, err := library.ReadCover(file); err == nil {
		return picture{c.Grey(), &c}
	}
	g := image.NewGray(image.Rect(0, 0, 2, 3))
	for i := range g.Pix {
		g.Pix[i] = 255
	}
	return picture{grey: g}
}

// paintPicture draws pic into r of img, filling it (cut evenly at the sides that are too long), each pixel the mean
// of those under it; inverted in dark mode (List.SetDark). With colour (a colour screen, List.SetColour) and pic's
// colours, it is also the patch that shows them there (device.Patch), the same pixels in colour, never inverted.
func paintPicture(img *image.Gray, r image.Rectangle, pic picture, inverted, colour bool) *device.Patch {
	pb := pic.grey.Rect
	var patch *device.Patch
	if colour && pic.colour != nil && pic.colour.W == pb.Dx() && pic.colour.H == pb.Dy() {
		patch = &device.Patch{R: r, RGB: make([]byte, r.Dx()*r.Dy()*3), Grey: make([]byte, r.Dx()*r.Dy())}
	}
	// the part of the picture with r's shape
	cw, ch := pb.Dx(), pb.Dx()*r.Dy()/r.Dx()
	if ch > pb.Dy() {
		cw, ch = pb.Dy()*r.Dx()/r.Dy(), pb.Dy()
	}
	x0, y0 := pb.Min.X+(pb.Dx()-cw)/2, pb.Min.Y+(pb.Dy()-ch)/2
	for y := 0; y < r.Dy(); y++ {
		sy0, sy1 := y0+y*ch/r.Dy(), y0+max((y+1)*ch/r.Dy(), y*ch/r.Dy()+1)
		for x := 0; x < r.Dx(); x++ {
			sx0, sx1 := x0+x*cw/r.Dx(), x0+max((x+1)*cw/r.Dx(), x*cw/r.Dx()+1)
			var s, sr, sg, sb, n int
			for yy := sy0; yy < sy1; yy++ {
				for xx := sx0; xx < sx1; xx++ {
					s += int(pic.grey.Pix[pic.grey.PixOffset(xx, yy)])
					if patch != nil {
						c := pic.colour.RGB[(yy*pic.colour.W+xx)*3:]
						sr, sg, sb = sr+int(c[0]), sg+int(c[1]), sb+int(c[2])
					}
					n++
				}
			}
			g := uint8(s / n)
			if inverted {
				g = 255 - g
			}
			img.Pix[img.PixOffset(r.Min.X+x, r.Min.Y+y)] = g
			if patch != nil {
				i := y*r.Dx() + x
				patch.Grey[i] = g
				patch.RGB[i*3], patch.RGB[i*3+1], patch.RGB[i*3+2] = uint8(sr/n), uint8(sg/n), uint8(sb/n)
			}
		}
	}
	return patch
}

// tilePad is the part of the page's margin (tileMargin) given to the grid as its padding: the engine draws nothing
// above a page's first line, so the badge over the first row's corners, 18 px out of the covers, would be cut there.
const tilePad = 20

// badgeSize is the narration's badge, a disc, across, its outline (3 px) with it, as library-tiles.html draws it.
const badgeSize = 52

// paintBadge puts the narration's badge back over a cover picture painted on it: from is the page as it was laid out,
// r the badge's box, pic the picture's, only the part over it touched (the rest of the badge, outside the cover, is as
// laid out); the disc alone, the picture kept outside it, its edge (the outline's ink) blended into the picture.
// What it covers no longer has the picture's grey, so on a colour screen it shows as drawn (device.Patch).
func paintBadge(img, from *image.Gray, r, pic image.Rectangle) {
	cx, cy, rad := float64(r.Min.X+r.Max.X)/2, float64(r.Min.Y+r.Max.Y)/2, float64(r.Dx())/2
	b := r.Intersect(pic).Intersect(img.Rect)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			i := img.PixOffset(x, y)
			switch in := rad - math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cy); {
			case in >= 1.5:
				img.Pix[i] = from.Pix[from.PixOffset(x, y)]
			case in > -0.5: // the outline's outer edge
				img.Pix[i] = uint8(float64(img.Pix[i]) * (1 - min(in+0.5, 1)))
			}
		}
	}
}

// The library's grid, and the longest a title and an author may be on a cover, in letters: the engine cuts no text.
const (
	tileCols, tileRows  = 4, 3 // the library's grid (2026-11-24: twelve a page, half the page turns of 3 by 2)
	tileTitle, tileWho  = 48, 28
	tileMargin, tileGap = 40, 36 // the page's margin; between tiles
	tileSlack           = 12     // the line after the last row (4 px of text), which keeps its edges (the engine's page ends at a line)
	// the grid's end inside the right margin: where the bars' last icon's ink ends (the menu's and the sort's, 24 px
	// inside the margin: an icon button is wider than its glyph), so the last column ends under them (2026-12-04)
	tileInset = 24
	// a library tile's room after its cover for the share read (a 10 px gap, the 6 px line), counted in its width in
	// every filter, so the covers stay put from one filter to another and the last bar ends under the menu
	tileBarGap, tileBarW = 10, 6
)

// NewLibraryTiles lays out the library (docs/design/system.html) as tiles under head, twelve a page (e0, e1... over all
// pages, as the rows were: EntryAt and EntryBox the same), each page laid out when first shown, every page's slots
// in the same places; a pager when there are more than twelve. With no books, the rows' placeholder (NewLibrary).
func NewLibraryTiles(books []Book, folder string, head *Panel, fonts *blitz.Fonts, w, h int) *List {
	if len(books) == 0 {
		return NewLibrary(nil, folder, head, fonts, w, h)
	}
	ts := make([]tile, len(books))
	for i, b := range books {
		t := tile{ID: fmt.Sprint("e", i), Title: cut(b.Title, tileTitle), Author: cut(b.Author, tileWho),
			Dir: dirOf(b.RTL), Narrated: b.Narrated}
		t.Pic = b.Cover != nil || b.CoverFile != ""
		t.Size = titleSize(t.Title)
		if b.Bar {
			t.Bar, t.Pct = true, min(max(b.Read, 0), 100)
		}
		ts[i] = t
	}
	// the kept covers read, by book: the page shown's only (a page's are read again when it is shown again, ~0.1 s; a
	// colour cover takes 430 KB once read, too much to keep a whole library's)
	pics, picsOf := map[int]picture{}, -1
	return newTiles(ts, func(i int) picture {
		if books[i].Cover != nil {
			return picture{grey: books[i].Cover}
		}
		if p := i / (tileCols * tileRows); p != picsOf {
			pics, picsOf = map[int]picture{}, p
		}
		pic, ok := pics[i]
		if !ok {
			pic = readCover(books[i].CoverFile)
			pics[i] = pic
		}
		return pic
	}, tileCols, tileRows, tileBarGap+tileBarW, head, fonts, w, h)
}

// titleSize is the size of a cover of words' title, by its length: short ones big, as a printed cover's, long ones
// smaller so they fit the cover.
func titleSize(title string) string {
	switch n := len([]rune(title)); {
	case n <= 16:
		return "s"
	case n <= 30:
		return "m"
	}
	return "l"
}

// coverFont is a cover of words' type size, in px, for a cover w px wide: 44 on a cover 354 px wide (3 by 2 on the
// Kobo), in proportion on smaller ones (about 28 on 4 by 3's 222); the title's sizes are ems of it.
func coverFont(w int) int { return 44 * w / 354 }

// whoFont is the author's size on a cover of words, in px: 0.8 of coverFont, never under 26 (about 6 pt at 300 ppi),
// so a small cover's author stays readable (2026-11-24).
func whoFont(w int) int { return max(26, coverFont(w)*8/10) }

// newTiles lays out tiles under head, cols a row and rows rows a page, pic giving tile i's cover picture when it has
// one, bar px after each cover for the share read (0: none). Every tile is book-shaped, 2 by 3, so a picture shows
// whole; a catalogue's the same, with nothing under it (a tap opens its dialog, 2026-12-03; a button under each until
// then).
func newTiles(ts []tile, pic func(i int) picture, cols, rows, bar int, head *Panel, fonts *blitz.Fonts, w, h int) *List {
	per := cols * rows
	v := &List{head: head, rtl: RTL(), fonts: fonts, w: w, h: h, docs: map[int]*blitz.Book{}} // the pager in the frame's direction
	pager := v.drawPager(0, 2)                                                                // its height does not depend on the count
	lh := h - head.img.Rect.Dy() - pager.img.Rect.Dy()
	v.opts = blitz.Options{Width: w, Height: lh, Margin: tileMargin - tilePad, FontSize: 44}
	v.img = image.NewGray(image.Rect(0, 0, w, lh))
	cover := (lh - 2*tileMargin - tileSlack - (rows-1)*tileGap) / rows
	col := (w-2*tileMargin-tileInset-(cols-1)*tileGap)/cols - bar
	coverW := min(cover*2/3, col)         // a book's shape, 2 by 3: a cover's picture shown whole
	cover = min(cover, coverW*3/2)        // on a wide screen the width decides: the shape kept
	align := "center"                     // the rows in the middle of the page
	room := lh - 2*tileMargin - tileSlack // the grid's height: CSS puts its rows in the middle of it (align-content)
	page := func(p int) []tile {          // page p's tiles, blanks after them up to a full page
		pt := append([]tile{}, ts[p*per:min(len(ts), (p+1)*per)]...)
		for len(pt) < per {
			pt = append(pt, tile{Blank: true})
		}
		return pt
	}
	grid := func(ts []tile) string {
		html, _ := render("library-tiles.html", struct {
			Tiles                     []tile
			Cols                      int
			Cover, CoverW, TileW, Gap int
			BarAt, Inset              int
			Room                      int
			Align                     string
			CoverFont, WhoFont, Badge int
			Pad                       int
		}{ts, cols, cover, coverW, coverW + bar, tileGap, coverW + tileBarGap, tileInset, room, align,
			coverFont(coverW), whoFont(coverW), badgeSize, tilePad})
		return html
	}
	v.pageHTML = func(p int) string { return grid(page(p)) }
	v.paint = func(d *blitz.Book, img *image.Gray) {
		laid := &image.Gray{Pix: slices.Clone(img.Pix), Stride: img.Stride, Rect: img.Rect} // the badges, before the pictures cover them
		for i, t := range ts {
			if t.Pic {
				if _, rs := d.Find(0, "cov-"+t.ID); len(rs) > 0 {
					r := union(rs).Inset(2) // inside its border
					if p := paintPicture(img, r, pic(i), v.dark != nil && v.dark(), v.colour); p != nil {
						v.patches = append(v.patches, *p)
					}
					if t.Narrated {
						if _, rs := d.Find(0, "nar-"+t.ID); len(rs) > 0 {
							paintBadge(img, laid, union(rs), r)
						}
					}
				}
			}
		}
	}
	v.pages = (len(ts) + per - 1) / per
	full := make([]tile, per)
	for i := range full {
		full[i] = ts[0]
		full[i].ID = fmt.Sprint("e", i)
	}
	// the slots, from a full page laid out once: every page's tiles in the same places
	html := grid(full)
	probe := blitz.New([]string{"list.html"}, readFor(html), v.opts, fonts)
	probe.Layout(0)
	slots := make([]image.Rectangle, per)
	for i := range slots {
		_, rs := probe.Find(0, fmt.Sprint("e", i))
		slots[i] = union(rs)
	}
	probe.Close()
	for i := range ts {
		v.on = append(v.on, i/per)
		v.at = append(v.at, slots[i%per])
	}
	if v.pages > 1 {
		v.pager = v.drawPager(0, v.pages)
	}
	return v
}
