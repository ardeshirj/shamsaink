//go:build blitz

package ui

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	xdraw "golang.org/x/image/draw"
	blitz "shamsainkengine"

	"shamsainkreader/design"
	"shamsainkreader/library"
)

// A render of a screen of the design system (reader/design/spec/screens): what to draw, in which languages.
type renderCase struct {
	name  string
	langs []string // the interface's languages to draw it in
	draw  func(f *blitz.Fonts, w, h int) rendered
}

// The languages a screen is drawn in, by where it shows: en for the library, the catalogues, the bar and their panels
// (the interface is English); enFa for the dock and what it opens, and the book's notices, in the book's language
// (docs/design/README.md, "Renders"). English is never mirrored (2026-11-22): a right-to-left book in English has its own parts right to left
// (the dock's progress row, its contents: their cases "rtl-book").
var en = []string{"en"}
var enFa = []string{"en", "fa"}

// setRenderLanguage sets the interface for a render's language.
func setRenderLanguage(l string) { SetLanguage(l) }

// designBooks are invented books (never a real book's text) for the library's renders.
func designBooks() []Book {
	books := []Book{
		{Title: "A Long Voyage", Author: "An Author", Read: 62, Narrated: true},
		{Title: "رود کم‌آب", Author: "مارا الیس", Read: 100, Finished: true, RTL: true},
		{Title: "Tales of a Small Town", Author: "Another Author", Read: -1},
		{Title: "سفر به ماه", Read: 30, RTL: true},
		// titles too long for their row: cut with "…" before the share read (fitTitles)
		{Title: "The Remarkably Long and Winding Account of a Voyage Around Every Lighthouse of the Northern Coast", Author: "A Patient Author", Read: 45, Narrated: true},
		{Title: "سرگذشت دراز و پرپیچ‌وخم سفری به گرد همه‌ی فانوس‌های دریایی کرانه‌ی شمال", Author: "نویسنده‌ای شکیبا", Read: 20, RTL: true},
	}
	for i := range 6 {
		books = append(books, Book{Title: fmt.Sprintf("A new book %d", i), Author: "Someone", New: true, Read: -1})
	}
	return books
}

// rendered is what a render drew: the picture, and the ids of the buttons on it.
type rendered struct {
	img       *image.Gray
	rgba      *image.RGBA                // the colour picture, for a screen that has one (the img is its grey)
	boxes     map[string]image.Rectangle // where each button is
	placement string                     // "screen": the boxes are on the screen; "relative": on the panel, which is hung by something (a row, words)
}

// ids are the buttons the render drew.
func (r rendered) ids() []string {
	var ids []string
	for id := range r.boxes {
		ids = append(ids, id)
	}
	return ids
}

// pr is a panel as the reader places it on the screen; rel one that is hung by a row or by words, its boxes on itself.
// overTabs is a dock's tab (drawn by draw to end h px from the top) over the dock's tabs, tab shown, as the reader
// stacks them.
func overTabs(tab string, narrated bool, f *blitz.Fonts, w, h int, draw func(h int) *Panel) rendered {
	tabs := DrawTabs(tab, narrated, f, w, h)
	return pr(Stack(draw(tabs.Rect().Min.Y), tabs))
}

// bookBar is the bar of a book, over its contents.
func bookBar(f *blitz.Fonts, w int) *Panel {
	return DrawTopBar(TopBar{Title: chapter(), Time: "20:48", Close: true, Battery: 82}, f, w)
}

func pr(p *Panel) rendered { return rendered{img: p.img, boxes: p.Boxes(), placement: "screen"} }

func rel(p *Panel) rendered {
	r := rendered{img: p.img, boxes: map[string]image.Rectangle{}, placement: "relative"}
	for id, b := range p.Boxes() {
		r.boxes[id] = b.Sub(p.Rect().Min)
	}
	return r
}

// libraryTopBar is the bar of the library's renders (the headphones on a device with sound).
func libraryTopBar() TopBar {
	return TopBar{Time: "20:48", Battery: 82, Menu: true}
}

// designTiles is the library's shelf as tiles: designBooks and four more new ones, so it runs to a second page of
// twelve (four by three, 2026-11-24) and draws the pager.
func designTiles() []Book {
	bs := designBooks()
	for i := range 4 {
		bs = append(bs, Book{Title: fmt.Sprintf("Another new book %d", i), Author: "Someone Else", New: true, Read: -1})
	}
	return bs
}

// tiles is the library's tiles under head, its page page.
func tiles(bs []Book, head *Panel, page int, f *blitz.Fonts, w, h int) rendered {
	l := NewLibraryTiles(bs, "", head, f, w, h)
	defer l.Close()
	l.SetPage(page)
	return rendered{img: screenOf(w, h, l.Draw), boxes: l.Boxes(), placement: "screen"}
}

// markBooks is one shelf with every state a tile marks (new, reading, finished; narrated; both directions), for the
// tiles' marks, in the All filter.
func markBooks() []Book {
	return []Book{
		{Title: "A Long Voyage", Author: "An Author", Read: 62, Narrated: true},
		{Title: "رود کم‌آب", Author: "مارا الیس", Read: 100, Finished: true, RTL: true},
		{Title: "Tales of a Small Town", Author: "Another Author", New: true, Read: -1},
		{Title: "سفر به ماه", Read: 8, RTL: true},
		{Title: "زنده به گور", Author: "صادق هدایت", New: true, Narrated: true, Read: -1, RTL: true},
		{Title: "The Lighthouse Keeper", Author: "A Patient Author", Read: 91},
	}
}

// coverArt is a cover picture of our own, drawn from html (a book's cover is never committed: CLAUDE.md), 600 by 900.
func coverArt(f *blitz.Fonts, html string) *image.Gray {
	const w, h = 600, 900
	page := `<html><head><style>body { margin: 0; } .c { width: 600px; height: 900px; display: flex; flex-direction: column;
align-items: center; justify-content: center; text-align: center; font-family: "DejaVu Serif", serif; position: relative; }
.end { position: absolute; bottom: 0; left: 0; font-size: 20px; line-height: 1; }</style></head><body>` +
		strings.Replace(html, "</div></div>", `</div><span class="end">.</span></div>`, 1) + `</body></html>`
	b := blitz.New([]string{"cover.html"}, readFor(page), blitz.Options{Width: w, Height: h, FontSize: 44}, f)
	defer b.Close()
	b.Layout(0)
	img := image.NewGray(image.Rect(0, 0, w, h))
	b.Draw(0, img)
	return img
}

// coverBooks is markBooks with three of them given picture covers of our own, the rest their words.
func coverBooks(f *blitz.Fonts) []Book {
	bs := markBooks()
	bs[0].Cover = coverArt(f, `<div class="c" style="background: #1e1e1e; color: white;">
<div style="width: 300px; height: 300px; border: 10px solid white; border-radius: 50%; margin-bottom: 70px;"></div>
<div style="font-size: 76px; letter-spacing: 6px;">A LONG<br>VOYAGE</div><div style="font-size: 36px; margin-top: 40px;">AN AUTHOR</div></div>`)
	bs[3].Cover = coverArt(f, `<div class="c" style="background: #5a5a5a; color: white;">
<div style="width: 220px; height: 220px; background: #e8e8e8; border-radius: 50%; margin-bottom: 90px;"></div>
<div style="font-size: 96px; font-family: Vazirmatn, sans-serif; font-weight: bold;" lang="fa" dir="rtl">سفر به ماه</div></div>`)
	bs[5].Cover = coverArt(f, `<div class="c" style="background: #d8d8d8; color: #111; justify-content: flex-start;">
<div style="height: 330px; width: 100%; background: #9a9a9a;"></div><div style="height: 40px; width: 100%; background: #4a4a4a;"></div>
<div style="font-size: 70px; margin-top: 110px; font-style: italic;">The Lighthouse<br>Keeper</div><div style="font-size: 34px; margin-top: 50px;">A PATIENT AUTHOR</div></div>`)
	return bs
}

// sleepCoverArt is a book's cover of our own in colour (a book's cover is never committed: CLAUDE.md), 1200 by 1800
// (2 by 3, as most covers): drawn grey from html (a dot at its foot: a page ends at its last line), then its greys mapped to colours (black navy, mid grey a sun's
// orange, white cream). Its title runs nearly from edge to edge.
func sleepCoverArt(f *blitz.Fonts) *image.RGBA {
	const w, h = 1200, 1800
	page := `<html><head><style>html, body { margin: 0; background: black; } .c { width: 1200px; height: 1800px; color: white;
display: flex; flex-direction: column; align-items: center; text-align: center; font-family: "DejaVu Serif", serif; position: relative; }
.end { position: absolute; bottom: 0; left: 0; font-size: 20px; line-height: 1; color: black; }
.sun { width: 520px; height: 520px; border-radius: 50%; background: #808080; margin-top: 260px; }
.sea { width: 100%; height: 90px; background: #404040; margin-top: -130px; }
.t { font-size: 150px; letter-spacing: 14px; line-height: 1.1; margin-top: 200px; }
.a { font-size: 64px; letter-spacing: 8px; margin-top: 120px; }</style></head><body><div class="c"><div class="sun"></div>
<div class="sea"></div><div class="t">THE QUIET<br>HARBOUR</div><div class="a">AN AUTHOR</div><span class="end">.</span></div></body></html>`
	b := blitz.New([]string{"cover.html"}, readFor(page), blitz.Options{Width: w, Height: h, FontSize: 44}, f)
	defer b.Close()
	b.Layout(0)
	g := image.NewGray(image.Rect(0, 0, w, h))
	b.Draw(0, g)
	stops := [3][3]float64{{24, 42, 78}, {222, 112, 52}, {246, 236, 214}} // navy, orange, cream
	img := image.NewRGBA(g.Rect)
	for i, v := range g.Pix {
		a, b, t := stops[0], stops[1], float64(v)/128
		if v >= 128 {
			a, b, t = stops[1], stops[2], float64(v-128)/127
		}
		for c := range 3 {
			img.Pix[4*i+c] = uint8(a[c] + (b[c]-a[c])*t + 0.5)
		}
		img.Pix[4*i+3] = 255
	}
	return img
}

// sleepCover is the sleep screen of a book's cover (ui.SleepCover) with sleepCoverArt fitted to the screen first, as
// the reader keeps it: in colour on a device with a colour screen, else its greys (the screen shows an *image.RGBA's
// grey), never inverted by dark mode.
func sleepCover(dark bool) func(f *blitz.Fonts, w, h int) rendered {
	return func(f *blitz.Fonts, w, h int) rendered {
		src := sleepCoverArt(f)
		b := src.Bounds()
		cw, ch := w, b.Dy()*w/b.Dx()
		if ch > h {
			cw, ch = b.Dx()*h/b.Dy(), h
		}
		fitted := image.NewRGBA(image.Rect(0, 0, cw, ch))
		xdraw.CatmullRom.Scale(fitted, fitted.Rect, src, b, draw.Src, nil)
		img := SleepCover(fitted, w, h, dark)
		grey := image.NewGray(img.Rect)
		draw.Draw(grey, grey.Rect, img, image.Point{}, draw.Src)
		out := rendered{img: grey, boxes: map[string]image.Rectangle{}, placement: "screen"}
		if renderHas("colour") {
			out.rgba = img
		}
		return out
	}
}

// listening is the Listening screen (DrawListening, planned), in English: an English book with the invented cover
// (sleepCoverArt), or a Farsi book with none (its cover of words); playing or paused, dark as dark mode shows it.
func listening(withCover, dark, playing bool) func(f *blitz.Fonts, w, h int) rendered {
	return func(f *blitz.Fonts, w, h int) rendered {
		var cover image.Image
		book := SleepBook{"The Quiet Harbour", "An Author", "ltr"}
		l := Listening{Title: book.Title, Author: book.Author, Chapter: "Chapter three", Dir: "ltr", Lang: "en", Share: 0.35, MinutesLeft: 12, Playing: playing, StopsIn: stopsIn(playing)}
		if withCover {
			cover = sleepCoverArt(f)
		} else {
			book = SleepBook{"سفر به ماه", "نویسنده‌ای از ایران", "rtl"}
			l = Listening{Title: book.Title, Author: book.Author, Chapter: "بخش یکم: باران از صبح", Dir: "rtl", Lang: "fa", Share: 0.6, MinutesLeft: 4, Playing: playing}
		}
		img, boxes := DrawListening(cover, book, l, dark, f, w, h)
		grey := image.NewGray(img.Rect)
		draw.Draw(grey, grey.Rect, img, image.Point{}, draw.Src)
		out := rendered{img: grey, boxes: boxes, placement: "screen"}
		if renderHas("colour") {
			out.rgba = img
		}
		return out
	}
}

// stopsIn is the Listening screen's Stop after as drawn: 24 minutes left while playing, none while paused.
func stopsIn(playing bool) int {
	if playing {
		return 24
	}
	return 0
}

// sleepWords is the sleep screen of a book's cover of words (DrawSleepWords), as the screen shows it in dark mode when
// dark (grey: inverted, as a page).
func sleepWords(b SleepBook, dark bool) func(f *blitz.Fonts, w, h int) rendered {
	return func(f *blitz.Fonts, w, h int) rendered {
		img := DrawSleepWords(b, f, w, h)
		if dark {
			img = darkened(img)
		}
		return rendered{img: img, boxes: map[string]image.Rectangle{}, placement: "screen"}
	}
}

// darkened is img as the screen shows it in dark mode: every grey inverted (a List's pictures were painted inverted
// for it, List.SetDark).
func darkened(img *image.Gray) *image.Gray {
	for i, p := range img.Pix {
		img.Pix[i] = 255 - p
	}
	return img
}

func coverTiles(dark bool) func(f *blitz.Fonts, w, h int) rendered {
	return func(f *blitz.Fonts, w, h int) rendered {
		head := LibraryHead(libraryTopBar(), LibraryView{Counts: [4]int{4, 2, 1, 6}, Filter: 3}, f, w)
		l := NewLibraryTiles(coverBooks(f), "", head, f, w, h)
		defer l.Close()
		l.SetDark(func() bool { return dark })
		img := screenOf(w, h, l.Draw)
		if dark {
			img = darkened(img)
		}
		return rendered{img: img, boxes: l.Boxes(), placement: "screen"}
	}
}

// catalogueCover keeps pic as a catalogue's cover is kept (library.MakePictureCover, a tile's size for a screen w wide),
// in a folder of its own: its file.
func catalogueCover(pic *image.Gray, w int) string {
	var b bytes.Buffer
	png.Encode(&b, pic)
	dir, _ := os.MkdirTemp("", "catalogue-covers")
	file := library.PictureCoverFile(dir, "cover")
	tw := (w - 2*40 - 3*36) / 4
	if err := library.MakePictureCover(file, b.Bytes(), tw, tw*3/2); err != nil {
		panic(err)
	}
	return file
}

// progressTiles is the Reading filter's books, picture covers and covers of words in both directions, each with the
// share read beside its cover (Book.Bar), from 8 to 97%.
func progressTiles(dark bool) func(f *blitz.Fonts, w, h int) rendered {
	return func(f *blitz.Fonts, w, h int) rendered {
		bs := coverBooks(f)
		books := []Book{bs[0], bs[3], bs[5],
			{Title: "Tales of a Small Town", Author: "Another Author", Read: 45},
			{Title: "سرگذشت دراز و پرپیچ‌وخم سفری", Author: "نویسنده‌ای شکیبا", Read: 20, RTL: true},
			{Title: "Moby-Dick", Author: "Herman Melville", Read: 97}}
		for i := range books {
			books[i].Bar = true
		}
		head := LibraryHead(libraryTopBar(), LibraryView{Counts: [4]int{6, 2, 1, 9}}, f, w)
		l := NewLibraryTiles(books, "", head, f, w, h)
		defer l.Close()
		l.SetDark(func() bool { return dark })
		img := screenOf(w, h, l.Draw)
		if dark {
			img = darkened(img)
		}
		return rendered{img: img, boxes: l.Boxes(), placement: "screen"}
	}
}

func libraryHead(f *blitz.Fonts, w int) *Panel {
	return LibraryHead(libraryTopBar(), LibraryView{Counts: [4]int{4, 6, 1, 10}}, f, w)
}

// catalogueHead is the catalogues' head over FarsiEPUB's books (chooseOn: its choice open; loading: Loading… beside it).
func catalogueHead(f *blitz.Fonts, w int, chooseOn bool, loading ...bool) *Panel {
	return CatalogueHead(libraryTopBar(), CatalogueHeadView{Name: "FarsiEPUB", ChooseOn: chooseOn, Loading: len(loading) > 0 && loading[0]}, f, w)
}

// barHeight is the library's bar: where the panels that hang from it start.
func barHeight(f *blitz.Fonts, w int) int { return DrawTopBar(libraryTopBar(), f, w).Rect().Dy() }

// batteryBox is the battery's place on that bar.
func batteryBox(f *blitz.Fonts, w int) image.Rectangle {
	return DrawTopBar(libraryTopBar(), f, w).Box("topbar-battery")
}

// opened is an opening screen as a render: no buttons.
func opened(o *Opening) rendered {
	return rendered{img: o.Gray, rgba: o.RGBA, boxes: map[string]image.Rectangle{}, placement: "screen"}
}

// tmp is a folder to keep a drawing in that is not kept.
func tmp() string { d, _ := os.MkdirTemp("", "design"); return d }

func screenOf(w, h int, draw func(img *image.Gray)) *image.Gray {
	img := image.NewGray(image.Rect(0, 0, w, h))
	draw(img)
	return img
}

// chapter is a chapter's title in the interface's language: a Farsi interface is for a Farsi book, whose titles are Farsi.
func chapter() string {
	if Language() == "fa" {
		return "فصل یکم"
	}
	return "Chapter one"
}

// designRenders has, for each screen of the spec that is drawn, the states to draw it in. The page (reading) is the
// engine's and is not here.
// renderDevice is the profile being drawn for: a render of something only some devices have (the page buttons'
// setting) follows it, as the reader does on the device.
var renderDevice design.Device

func renderHas(what string) bool { return slices.Contains(renderDevice.Has, what) }

var designRenders = map[string][]renderCase{
	"splash": {{"grey", en, func(f *blitz.Fonts, w, h int) rendered { return opened(Splash(tmp(), f, w, h, false)) }},
		{"colour", en, func(f *blitz.Fonts, w, h int) rendered { return opened(Splash(tmp(), f, w, h, true)) }}},
	"sleep": {{"couplet", en, func(f *blitz.Fonts, w, h int) rendered { // the screen's own text sets its direction, not the interface
		return opened(&Opening{Gray: DrawSleep(Sleep{Layout: "couplet", Verses: []string{"بنی آدم اعضایِ یکدیگرند", "که در آفرینش ز یک گوهرند"},
			Poet: "سعدی", Gloss: "آدمیان مانند اعضای یک پیکرند، چون همه از یک گوهر آفریده شده‌اند."}, f, w, h)})
	}}, {"title", en, func(f *blitz.Fonts, w, h int) rendered {
		return opened(&Opening{Gray: DrawSleep(Sleep{Layout: "title", Text: "Buried Alive", Credit: "Arnold Bennett"}, f, w, h)})
	}},
		// the book's cover as the sleep screen (Settings' Sleep screen on Cover), whole on the page's colour; in colour
		// on a colour screen, never inverted by dark mode
		{"cover", en, sleepCover(false)},
		{"cover-dark", en, sleepCover(true)},
		// a book with no cover picture, or its cover set to Words: the library's cover of words, the shape of a book;
		// grey, so dark mode inverts it as a page
		{"words", en, sleepWords(SleepBook{"The Quiet Harbour", "An Author", "ltr"}, false)},
		{"words-fa", en, sleepWords(SleepBook{"سفر به ماه", "نویسنده‌ای از ایران", "rtl"}, false)},
		{"words-long", en, sleepWords(SleepBook{"A Short History of the Lighthouses of the Northern Coast", "A Patient Author", "ltr"}, false)},
		{"words-dark", en, sleepWords(SleepBook{"The Quiet Harbour", "An Author", "ltr"}, true)}},
	"loading": {{"grey", en, func(f *blitz.Fonts, w, h int) rendered { return opened(Loading(tmp(), f, w, h, false)) }},
		{"colour", en, func(f *blitz.Fonts, w, h int) rendered { return opened(Loading(tmp(), f, w, h, true)) }}},
	"leaving": {{"grey", en, func(f *blitz.Fonts, w, h int) rendered { return opened(Leaving(tmp(), f, w, h, false)) }},
		{"colour", en, func(f *blitz.Fonts, w, h int) rendered { return opened(Leaving(tmp(), f, w, h, true)) }}},
	"topbar": {{"battery-full", en, func(f *blitz.Fonts, w, h int) rendered {
		return pr(DrawTopBar(TopBar{Title: chapter(), Time: "20:48", Close: true, Battery: 100}, f, w))
	}}, {"book", en, func(f *blitz.Fonts, w, h int) rendered {
		return pr(DrawTopBar(TopBar{Title: chapter(), Time: "20:48", Close: true, Battery: 82}, f, w))
	}}, {"battery-medium", en, func(f *blitz.Fonts, w, h int) rendered {
		return pr(DrawTopBar(TopBar{Title: chapter(), Time: "20:48", Close: true, Battery: 50}, f, w))
	}}, {"battery-low", en, func(f *blitz.Fonts, w, h int) rendered {
		return pr(DrawTopBar(TopBar{Title: chapter(), Time: "20:48", Close: true, Battery: 25}, f, w))
	}}, {"battery-warning", en, func(f *blitz.Fonts, w, h int) rendered { // 15% or less: the battery with its !
		return pr(DrawTopBar(TopBar{Title: chapter(), Time: "20:48", Close: true, Battery: 12}, f, w))
	}}, {"battery-charging", en, func(f *blitz.Fonts, w, h int) rendered {
		return pr(DrawTopBar(TopBar{Title: chapter(), Time: "20:48", Close: true, Battery: 45, Charging: true}, f, w))
	}}, {"battery-open", en, func(f *blitz.Fonts, w, h int) rendered {
		return pr(DrawTopBar(TopBar{Title: chapter(), Time: "20:48", Close: true, Battery: 82, BatteryOn: true}, f, w))
	}}, {"english-book", en, func(f *blitz.Fonts, w, h int) rendered { // the title in the middle, an English book's
		return pr(DrawTopBar(TopBar{Title: "Chapter one", Time: "20:48", Close: true, Battery: 82}, f, w))
	}}, {"farsi-book", en, func(f *blitz.Fonts, w, h int) rendered { // the same over a Farsi book, the time in its digits
		return pr(DrawTopBar(TopBar{Title: "فصل یکم", Time: "20:48", TimeLang: "fa", Close: true, Battery: 82}, f, w))
	}}, {"long-title", en, func(f *blitz.Fonts, w, h int) rendered { // a long Farsi title: on one line, cut with "…"
		return pr(DrawTopBar(TopBar{Title: "بخش یکم: مرده‌خورها و باران از صبح تا شب در کوچهٔ خالی، و آنچه پس از آن در شهر کهنه گذشت", Time: "20:48", TimeLang: "fa", Close: true, Battery: 82}, f, w))
	}}, {"long-english-title", en, func(f *blitz.Fonts, w, h int) rendered { // a long English title, cut the same
		return pr(DrawTopBar(TopBar{Title: "The Remarkably Long and Winding Account", Time: "20:48", Close: true, Battery: 82}, f, w))
	}}},
	"dock": {{"narrated", enFa, func(f *blitz.Fonts, w, h int) rendered {
		return overTabs("progress", true, f, w, h, func(h int) *Panel {
			return DrawDock(Progress{Chapter: chapter(), At: 3, Of: 12, Page: 40, Total: 300, Share: 0.25, Back: 7,
				Ticks: []float64{0.2, 0.5}, RTL: RTL()}, f, w, h)
		})
	}}, {"plain", enFa, func(f *blitz.Fonts, w, h int) rendered { // a book with no narration: Listen light
		return overTabs("progress", false, f, w, h, func(h int) *Panel {
			return DrawDock(Progress{Chapter: chapter(), At: 3, Of: 12, Page: 40, Share: 0.6, RTL: RTL()}, f, w, h)
		})
	}}, {"rtl-book", en, func(f *blitz.Fonts, w, h int) rendered { // a Hebrew book, the interface English: its progress row right to left
		return overTabs("progress", true, f, w, h, func(h int) *Panel {
			return DrawDock(Progress{Chapter: "פרק ראשון", At: 3, Of: 12, Page: 40, Total: 300, Share: 0.25, Ticks: []float64{0.2, 0.5},
				RTL: true}, f, w, h)
		})
	}}, {"jumped", enFa, func(f *blitz.Fonts, w, h int) rendered { // a book with no narration after a jump: Back, where to tap it
		return overTabs("progress", false, f, w, h, func(h int) *Panel {
			return DrawDock(Progress{Chapter: chapter(), At: 3, Of: 12, Page: 40, Share: 0.6, Back: 7, RTL: RTL()}, f, w, h)
		})
	}}},
	"light": {{"panel", en, func(f *blitz.Fonts, w, h int) rendered {
		return pr(DrawLight(Light{Level: 40, Warmth: 7, WarmMax: 10}, barHeight(f, w), f, w))
	}}, {"dark", en, func(f *blitz.Fonts, w, h int) rendered {
		return pr(DrawLight(Light{Level: 40, Warmth: 7, WarmMax: 10, Dark: true}, barHeight(f, w), f, w))
	}}},
	"sound": {{"panel", enFa, func(f *blitz.Fonts, w, h int) rendered {
		return overTabs("listen", true, f, w, h, func(h int) *Panel {
			return DrawSound(Sound{Connected: true, Volume: 70, StopRow: true, Speed: 1}, f, w, h)
		})
	}}, {"connect", enFa, func(f *blitz.Fonts, w, h int) rendered {
		return overTabs("listen", true, f, w, h, func(h int) *Panel { return DrawSound(Sound{Paired: true}, f, w, h) })
	}}, {"connecting", enFa, func(f *blitz.Fonts, w, h int) rendered {
		return overTabs("listen", true, f, w, h, func(h int) *Panel { return DrawSound(Sound{Paired: true, State: "connecting"}, f, w, h) })
	}}, {"failed", enFa, func(f *blitz.Fonts, w, h int) rendered {
		return overTabs("listen", true, f, w, h, func(h int) *Panel { return DrawSound(Sound{Paired: true, State: "failed"}, f, w, h) })
	}}, {"unpaired", enFa, func(f *blitz.Fonts, w, h int) rendered {
		return overTabs("listen", true, f, w, h, func(h int) *Panel { return DrawSound(Sound{}, f, w, h) })
	}}, {"asleep", enFa, func(f *blitz.Fonts, w, h int) rendered { // planned: Play says it goes on through sleep
		return overTabs("listen", true, f, w, h, func(h int) *Panel {
			return DrawSound(Sound{Connected: true, Volume: 70, StopRow: true, Speed: 1, Note: "play-asleep"}, f, w, h)
		})
	}}, {"by-chapter", enFa, func(f *blitz.Fonts, w, h int) rendered { // planned: a recording timed by chapter, not by word
		return overTabs("listen", true, f, w, h, func(h int) *Panel {
			return DrawSound(Sound{Connected: true, Volume: 70, StopRow: true, Speed: 1, Note: "play-by-chapter"}, f, w, h)
		})
	}}},
	// planned (2026-12-12): narration played on with the device put to sleep, the cover over a band in the book's language
	"listening": {{"playing", en, listening(true, false, true)}, {"paused", en, listening(true, false, false)},
		{"farsi-book", en, listening(false, false, true)}, {"dark", en, listening(true, true, true)}},
	"text": {{"text", enFa, func(f *blitz.Fonts, w, h int) rendered {
		return overTabs("text", true, f, w, h, func(h int) *Panel { return DrawText(Text{Tab: "text", FontSize: 50, Lines: 1.16, Margin: 60}, f, w, h) })
	}}, {"page", enFa, func(f *blitz.Fonts, w, h int) rendered {
		return overTabs("text", false, f, w, h, func(h int) *Panel { return DrawText(Text{Tab: "page", FontSize: 50, Lines: 1.16, Margin: 60}, f, w, h) })
	}}},
	"contents": {{"list", enFa, func(f *blitz.Fonts, w, h int) rendered {
		entries := []Entry{{Title: "Chapter one"}, {Title: "Chapter two", Depth: 1}, {Title: "Chapter three"}, {Title: "Chapter four"}}
		if RTL() { // a Farsi book's
			entries = []Entry{{Title: "دیباچه"}, {Title: "بخش یکم: مرده‌خورها"}, {Title: "باران از صبح", Depth: 1}, {Title: "کوچهٔ خالی", Depth: 1}}
		}
		cv := NewContents(entries, 1, RTL(), bookBar(f, w), DrawTabs("contents", true, f, w, h), f, w, h)
		defer cv.Close()
		return rendered{img: screenOf(w, h, cv.Draw), boxes: cv.Boxes(), placement: "screen"}
	}}, {"book-language", enFa, func(f *blitz.Fonts, w, h int) rendered { // a book in the other language: the bar in the interface's, the list, its pager and the tabs in the book's (2026-12-06)
		bar, book := bookBar(f, w), map[bool]string{true: "en", false: "fa"}[RTL()]
		var r rendered
		InLanguage(book, func() {
			entries := []Entry{{Title: "Chapter one"}, {Title: "Chapter two", Depth: 1}, {Title: "Chapter three"}, {Title: "Chapter four"}}
			if book == "fa" {
				entries = []Entry{{Title: "دیباچه"}, {Title: "بخش یکم: مرده‌خورها"}, {Title: "باران از صبح", Depth: 1}, {Title: "کوچهٔ خالی", Depth: 1}}
			}
			cv := NewContents(entries, 1, book == "fa", bar, DrawTabs("contents", true, f, w, h), f, w, h)
			defer cv.Close()
			r = rendered{img: screenOf(w, h, cv.Draw), boxes: cv.Boxes(), placement: "screen"}
		})
		return r
	}}, {"rtl-book", en, func(f *blitz.Fonts, w, h int) rendered { // a Hebrew book, the interface English: its list right to left
		cv := NewContents([]Entry{{Title: "פרק ראשון"}, {Title: "פרק שני", Depth: 1}, {Title: "פרק שלישי"}, {Title: "פרק רביעי"}}, 1, true, bookBar(f, w), DrawTabs("contents", false, f, w, h), f, w, h)
		defer cv.Close()
		return rendered{img: screenOf(w, h, cv.Draw), boxes: cv.Boxes(), placement: "screen"}
	}}, {"mixed", en, func(f *blitz.Fonts, w, h int) rendered { // English and Farsi entries in one list: each in its own direction
		cv := NewContents([]Entry{{Title: "Chapter one"}, {Title: "۱. باران از صبح", Depth: 1}, {Title: "Mixed: کتاب Book"}, {Title: "Chapter four"}}, 1, false, bookBar(f, w), DrawTabs("contents", true, f, w, h), f, w, h)
		defer cv.Close()
		return rendered{img: screenOf(w, h, cv.Draw), boxes: cv.Boxes(), placement: "screen"}
	}}},
	"battery": {{"level", en, func(f *blitz.Fonts, w, h int) rendered {
		return pr(DrawBattery(82, "", barHeight(f, w), batteryBox(f, w), f, w))
	}}, {"charging", en, func(f *blitz.Fonts, w, h int) rendered {
		return pr(DrawBattery(45, BatteryState(45, true, false), barHeight(f, w), batteryBox(f, w), f, w))
	}}, {"full", en, func(f *blitz.Fonts, w, h int) rendered {
		return pr(DrawBattery(100, BatteryState(100, false, true), barHeight(f, w), batteryBox(f, w), f, w))
	}}, {"low", en, func(f *blitz.Fonts, w, h int) rendered {
		return pr(DrawBattery(12, BatteryState(12, false, false), barHeight(f, w), batteryBox(f, w), f, w))
	}}},
	"menu": {{"library", en, func(f *blitz.Fonts, w, h int) rendered { return pr(DrawMenu(barHeight(f, w), f, w)) }}},
	"library": {{"reading", en, func(f *blitz.Fonts, w, h int) rendered { // a mixed shelf: progress, finished, narrated, no author, no year, long titles
		bs := designTiles()
		for i := range bs { // the Reading filter: the share read beside the covers of the books being read
			bs[i].Bar = bs[i].Read > 0 && !bs[i].Finished
		}
		return tiles(bs, libraryHead(f, w), 0, f, w, h)
	}}, {"empty", en, func(f *blitz.Fonts, w, h int) rendered { // no books at all
		lib := NewLibrary(nil, ".adds/shamsaink/books", libraryHead(f, w), f, w, h)
		defer lib.Close()
		return rendered{img: screenOf(w, h, lib.Draw), boxes: lib.Boxes(), placement: "screen"}
	}}, {"guide", en, func(f *blitz.Fonts, w, h int) rendered {
		// the getting-started guide's picture (reader/welcome/en.md): two real books (titles and authors only), all
		// chosen so the tiles and the counts agree, cut under their row (below it the page is empty)
		books := []Book{
			{Title: "Moby-Dick", Author: "Herman Melville", Read: 35},
			{Title: "زنده به گور", Author: "صادق هدایت", Read: 62, Narrated: true, RTL: true},
		}
		head := LibraryHead(libraryTopBar(), LibraryView{Counts: [4]int{2, 0, 0, 2}, Filter: 3}, f, w)
		lib := NewLibraryTiles(books, "shamsaink/books", head, f, w, h)
		defer lib.Close()
		img := screenOf(w, h, lib.Draw).SubImage(image.Rect(0, 0, w, lib.EntryBox(0).Max.Y+24)).(*image.Gray)
		return rendered{img: img, boxes: lib.Boxes(), placement: "screen"}
	}}, {"page-2", en, func(f *blitz.Fonts, w, h int) rendered { // its second page: new books
		return tiles(designTiles(), libraryHead(f, w), 1, f, w, h)
	}}, {"new", en, func(f *blitz.Fonts, w, h int) rendered { // the New filter: when each was added, under it
		var bs []Book
		for _, b := range designTiles() {
			b.When, b.New = "12 Nov", false
			bs = append(bs, b)
		}
		return tiles(bs, LibraryHead(libraryTopBar(), LibraryView{Counts: [4]int{4, 6, 1, 10}, Filter: 1}, f, w), 0, f, w, h)
	}}, {"marks", en, func(f *blitz.Fonts, w, h int) rendered { // every mark: new, reading (8 to 91%), finished, narrated
		head := LibraryHead(libraryTopBar(), LibraryView{Counts: [4]int{4, 2, 1, 6}, Filter: 3}, f, w)
		return tiles(markBooks(), head, 0, f, w, h)
	}},
		{"covers", en, coverTiles(false)},          // planned: picture covers beside covers of words, the marks on a disc of paper
		{"covers-dark", en, coverTiles(true)},      // planned: the same in dark mode, the pictures left as they are
		{"progress", en, progressTiles(false)},     // the Reading filter: the share read as a line beside each cover, 8 to 97%
		{"progress-dark", en, progressTiles(true)}, // the same in dark mode
		{"empty-filter", en, func(f *blitz.Fonts, w, h int) rendered { // none in this filter, some in others
			lib := NewLibrary(nil, "", libraryHead(f, w), f, w, h)
			defer lib.Close()
			return rendered{img: screenOf(w, h, lib.Draw), boxes: lib.Boxes(), placement: "screen"}
		}}},
	// the interface's language (2026-12-06, in place of Follow book language), in English and in Farsi
	"library-settings": {{"plain", en, func(f *blitz.Fonts, w, h int) rendered {
		return pr(DrawLibrarySettings(LibrarySettings{SleepMin: 10, CleanDark: 5, HasButtons: renderHas("buttons"), Version: "v0.0.1"}, barHeight(f, w), f, w))
	}},
		{"buttons", en, func(f *blitz.Fonts, w, h int) rendered { // the page buttons reversed, the longest sleep
			return pr(DrawLibrarySettings(LibrarySettings{SleepMin: 60, CleanLight: 10, CleanDark: 3, HasButtons: renderHas("buttons"), ReverseButtons: true, Version: "v0.0.1"}, barHeight(f, w), f, w))
		}},
		// the sleep screen on Cover (the others: Custom)
		{"sleep-cover", en, func(f *blitz.Fonts, w, h int) rendered {
			return pr(DrawLibrarySettings(LibrarySettings{SleepMin: 10, CleanDark: 5, HasButtons: renderHas("buttons"), Version: "v0.0.1", SleepCover: true}, barHeight(f, w), f, w))
		}},
		// the Dictionaries row before Updates, English here (the others: none yet)
		{"dictionaries", en, func(f *blitz.Fonts, w, h int) rendered {
			return pr(DrawLibrarySettings(LibrarySettings{SleepMin: 10, CleanDark: 5, HasButtons: renderHas("buttons"), Version: "v0.0.1", Dictionaries: []string{"en"}}, barHeight(f, w), f, w))
		}}},
	// SoheilDict's dictionaries (2026-12-07), none here, English downloading, English here, and out of reach
	"dictionaries": {
		{"none", en, func(f *blitz.Fonts, w, h int) rendered { return dictionaries(-1, -1, false, false, f, w, h) }},
		{"downloading", en, func(f *blitz.Fonts, w, h int) rendered { return dictionaries(-1, 42, false, false, f, w, h) }},
		{"here", en, func(f *blitz.Fonts, w, h int) rendered { return dictionaries(-1, -1, true, false, f, w, h) }},
		{"unreachable", en, func(f *blitz.Fonts, w, h int) rendered { return dictionaries(-1, -1, true, true, f, w, h) }}},
	"library-developer": {{"on", en, func(f *blitz.Fonts, w, h int) rendered { // an address from the documentation range
		return pr(DrawDeveloper(Developer{WiFiOn: true, WiFi: "on: 192.0.2.10", SSH: "SSH on: 192.0.2.10, port 2222"}, barHeight(f, w), f, w))
	}},
		{"off", en, func(f *blitz.Fonts, w, h int) rendered {
			return pr(DrawDeveloper(Developer{WiFi: "off", SSH: "SSH off"}, barHeight(f, w), f, w))
		}}},
	"library-sort": {{"title", en, func(f *blitz.Fonts, w, h int) rendered {
		return pr(DrawLibrarySort(slicesIndex(library.Sorts, "title"), libraryHead(f, w).img.Rect.Dy(), f, w))
	}}},
	"catalogue": {{"books", en, func(f *blitz.Fonts, w, h int) rendered {
		// invented books as tiles: one to download, one coming, one here, a title too long for its cover; more to read: a pager
		c := NewCatalogueTiles(CatalogueView{Name: "FarsiEPUB", More: true, Books: []CatalogueBook{
			{Title: "رود کم‌آب", Author: "مارا الیس", RTL: true},
			{Title: "سفر به ماه", Author: "نویسنده‌ای شکیبا", RTL: true},
			{Title: "Tales of a Small Town", Author: "Another Author"},
			{Title: "The Remarkably Long and Winding Account of a Voyage Around Every Lighthouse of the Northern Coast", Author: "A Patient Author"},
		}}, catalogueHead(f, w, false), f, w, h)
		defer c.Close()
		return rendered{img: screenOf(w, h, c.Draw), boxes: c.Boxes(), placement: "screen"}
	}}, {"pages", en, func(f *blitz.Fonts, w, h int) rendered { // more books than a page (twelve): the pager
		var books []CatalogueBook
		for i := range 16 {
			books = append(books, CatalogueBook{Title: fmt.Sprintf("A catalogue's book %d", i+1), Author: "Someone"})
		}
		c := NewCatalogueTiles(CatalogueView{Name: "FarsiEPUB", Books: books}, catalogueHead(f, w, false), f, w, h)
		defer c.Close()
		return rendered{img: screenOf(w, h, c.Draw), boxes: c.Boxes(), placement: "screen"}
	}}, {"loading", en, func(f *blitz.Fonts, w, h int) rendered {
		c := NewCatalogue(CatalogueView{Name: "FarsiEPUB", Loading: true}, catalogueHead(f, w, false, true), f, w, h)
		defer c.Close()
		return rendered{img: screenOf(w, h, c.Draw), boxes: c.Boxes(), placement: "screen"}
	}}, {"landing-heading", en, func(f *blitz.Fonts, w, h int) rendered { // a front page of sections only, entered on its newest's books, the section's name under the head
		return landingCatalogue(CatalogueHeadView{Name: "Ebooksgratuits", Browse: true, Section: "Dernières parutions"}, false, f, w, h)
	}}, {"tiles", en, func(f *blitz.Fonts, w, h int) rendered { // its books as tiles, four by three, book-shaped covers of words, nothing under them (Ebooksgratuits landed)
		v := CatalogueView{Name: "Ebooksgratuits", More: true, Books: []CatalogueBook{
			{Title: "Le Phare du Nord", Author: "Un Auteur"},
			{Title: "Lettres de la côte", Author: "Une Autrice"},
			{Title: "Une petite ville en hiver", Author: "Un Auteur Patient"},
			{Title: "رود کم‌آب", Author: "مارا الیس", RTL: true},
			{Title: "Notes sur la mer et les phares de la côte du Nord", Author: "Quelqu'un"},
			{Title: "Contes"},
			{Title: "Voyage autour de ma chambre", Author: "Un Voyageur"},
			{Title: "Poèmes", Author: "Une Poétesse"},
			{Title: "سفر به ماه", Author: "نویسنده‌ای شکیبا", RTL: true},
		}}
		c := NewCatalogueTiles(v, CatalogueHead(libraryTopBar(), CatalogueHeadView{Name: "Ebooksgratuits", Browse: true, Section: "Dernières parutions"}, f, w), f, w, h)
		defer c.Close()
		return rendered{img: screenOf(w, h, c.Draw), boxes: c.Boxes(), placement: "screen"}
	}}, {"covers", en, func(f *blitz.Fonts, w, h int) rendered { // the feed's cover pictures, kept, beside covers of words (none, failed or over the cap)
		bs := coverBooks(f)
		v := CatalogueView{Name: "FarsiEPUB", More: true, Books: []CatalogueBook{
			{Title: "A Long Voyage", Author: "An Author", CoverFile: catalogueCover(bs[0].Cover, w)},
			{Title: "رود کم‌آب", Author: "مارا الیس", RTL: true},
			{Title: "سفر به ماه", Author: "نویسنده‌ای شکیبا", RTL: true, CoverFile: catalogueCover(bs[3].Cover, w)},
			{Title: "The Lighthouse Keeper", Author: "A Patient Author", CoverFile: catalogueCover(bs[5].Cover, w)},
			{Title: "Tales of a Small Town", Author: "Another Author"},
		}}
		c := NewCatalogueTiles(v, catalogueHead(f, w, false), f, w, h)
		defer c.Close()
		return rendered{img: screenOf(w, h, c.Draw), boxes: c.Boxes(), placement: "screen"}
	}}, {"landing-choose", en, func(f *blitz.Fonts, w, h int) rendered { // no section with books found on arriving: Browse
		return landingCatalogue(CatalogueHeadView{Name: "A Library", Browse: true}, true, f, w, h)
	}}, {"long-names", en, func(f *blitz.Fonts, w, h int) rendered { // a name cut: the head's line, its Loading… and funnel kept
		c := NewCatalogueTiles(CatalogueView{Name: "The Very Large Public Library of Classics", Books: []CatalogueBook{{Title: "Collected Works, Volume One", Author: "A Patient Author"}}},
			CatalogueHead(libraryTopBar(), CatalogueHeadView{Name: "The Very Large Public Library of Classics",
				Browse: true, Funnel: true, Chosen: true, InForce: 1, Loading: true, Section: "Collected Works of the Northern Coast and Its Lighthouses"}, f, w), f, w, h)
		defer c.Close()
		return rendered{img: screenOf(w, h, c.Draw), boxes: c.Boxes(), placement: "screen"}
	}}, {"unreachable", en, func(f *blitz.Fonts, w, h int) rendered {
		c := NewCatalogue(CatalogueView{Name: "FarsiEPUB", Unreachable: true}, catalogueHead(f, w, false), f, w, h)
		defer c.Close()
		return rendered{img: screenOf(w, h, c.Draw), boxes: c.Boxes(), placement: "screen"}
	}}, {"unreachable-rtl", en, func(f *blitz.Fonts, w, h int) rendered { // a right-to-left catalogue's name, isolated in the sentence
		c := NewCatalogue(CatalogueView{Name: "کتابخانه‌ی ۲", Unreachable: true}, CatalogueHead(libraryTopBar(), CatalogueHeadView{Name: "کتابخانه‌ی ۲"}, f, w), f, w, h)
		defer c.Close()
		return rendered{img: screenOf(w, h, c.Draw), boxes: c.Boxes(), placement: "screen"}
	}}, {"funnel", en, func(f *blitz.Fonts, w, h int) rendered { // sections and facets: the list icon and the funnel, nothing in force
		return funnelCatalogue(CatalogueHeadView{Name: "Example Catalogue", Browse: true, Funnel: true}, false, f, w, h)
	}}, {"section-chosen", en, func(f *blitz.Fonts, w, h int) rendered { // a section chosen, no facets (Ebooksgratuits): the list icon filled, no funnel
		return funnelCatalogue(CatalogueHeadView{Name: "Ebooksgratuits", Browse: true, Chosen: true}, false, f, w, h)
	}}, {"filtered", en, func(f *blitz.Fonts, w, h int) rendered { // a section and two facets in force: the list icon filled, the funnel's 2
		return funnelCatalogue(CatalogueHeadView{Name: "Example Catalogue", Browse: true, Funnel: true, Chosen: true, InForce: 2}, false, f, w, h)
	}}, {"no-match", en, func(f *blitz.Fonts, w, h int) rendered { // no books with them, on the section landed on (its heading, as always once landed)
		return funnelCatalogue(CatalogueHeadView{Name: "Example Catalogue", Browse: true, Funnel: true, InForce: 2, Section: "New releases"}, true, f, w, h)
	}}, {"no-funnel", en, func(f *blitz.Fonts, w, h int) rendered { // nothing to choose (one page, no sections): neither icon
		return funnelCatalogue(CatalogueHeadView{Name: "FarsiEPUB"}, false, f, w, h)
	}}},
	"catalogue-filters": {{"browse", en, func(f *blitz.Fonts, w, h int) rendered { // Browse's page (the list icon): the places, a row each, the one shown ticked
		return filtersScreen(FiltersView{Browse: &designBrowse, Clear: true}, 0, f, w, h)
	}}, {"filter", en, func(f *blitz.Fonts, w, h int) rendered { // Filter's page (the funnel): the facets as chips, those in force under the title, removable
		return filtersScreen(FiltersView{Groups: designFacets(), Books: 214, Clear: true, Picked: []Picked{{Label: "Newest"}, {Label: "French"}}}, 0, f, w, h)
	}}, {"loading", en, func(f *blitz.Fonts, w, h int) rendered { // a choice tapped: the page stays as it was until the new feed's choices come
		return filtersScreen(FiltersView{Groups: designFacets(), Loading: true, Clear: true, Picked: []Picked{{Label: "Newest"}, {Label: "French"}}}, 0, f, w, h)
	}}, {"many", en, func(f *blitz.Fonts, w, h int) rendered { // more groups than a screen: paged, its second page
		return filtersScreen(FiltersView{Groups: append(designFacets(), designMore()...), Books: 37, Clear: true, Picked: []Picked{{Label: "Newest"}, {Label: "French"}}}, 1, f, w, h)
	}}, {"more-language", en, func(f *blitz.Fonts, w, h int) rendered { // More… under Language: the group alone, a row each
		return filtersScreen(FiltersView{Open: &FilterGroup{Name: "Language", Choices: designLanguages()}, Books: 214}, 0, f, w, h)
	}}, {"more-authors", en, func(f *blitz.Fonts, w, h int) rendered { // By author: the section's own, paged
		return filtersScreen(FiltersView{Open: &FilterGroup{Name: "By author", Choices: designAuthors()}}, 0, f, w, h)
	}}, {"mixed-authors", en, func(f *blitz.Fonts, w, h int) rendered { // a feed's choices in both directions (invented names), a Farsi one picked: each its own (dir="auto")
		cs := []FilterChoice{{Label: "Austen, Jane", Count: 3}, {Label: "هدایت، صادق", Count: 12, On: true}, {Label: "Hugo, Victor", Count: 5},
			{Label: "نویسنده‌ای شکیبا (۱۳۰۹)", Count: 2}, {Label: "Kafka, Franz (1883)", Count: 4}}
		return filtersScreen(FiltersView{Open: &FilterGroup{Name: "نویسندگان", Choices: cs}, Clear: true, Picked: []Picked{{Label: "هدایت، صادق"}}}, 0, f, w, h)
	}}, {"author-chosen", en, func(f *blitz.Fonts, w, h int) rendered { // Browse, an author picked under By author: By author ticked, the author's name a chip under the title
		b := FilterGroup{Choices: []FilterChoice{{Label: "All books"}, {Label: "Poetry"}, {Label: "Drama"},
			{Label: "New releases"}, {Label: "By author", On: true}, {Label: "By subject"}}}
		return filtersScreen(FiltersView{Browse: &b, Books: 12, Clear: true, Picked: []Picked{{Label: "Austen, Jane", Fixed: true}}}, 0, f, w, h)
	}}, {"test-front", en, func(f *blitz.Fonts, w, h int) rendered { // the test catalogue's (devtest catalogue-serve), for e2e/scenarios/catalogue.txt's taps
		return filtersScreen(FiltersView{Browse: &FilterGroup{Choices: []FilterChoice{{Label: "Test books"}, {Label: "By language"}}}}, 0, f, w, h)
	}}, {"test-books", en, func(f *blitz.Fonts, w, h int) rendered { // its Test books' Filter: Language and Narrated
		return filtersScreen(FiltersView{Books: 2,
			Groups: []FilterGroup{{Name: "Language", Choices: []FilterChoice{{Label: "All", On: true}, {Label: "English", Count: 1}, {Label: "Farsi", Count: 1}}},
				{Name: "Narrated", Choices: []FilterChoice{{Label: "Any", On: true}, {Label: "Narrated"}}}}}, 0, f, w, h)
	}}, {"test-books-fa", en, func(f *blitz.Fonts, w, h int) rendered { // its Test books' Filter with Farsi chosen: Farsi under the title
		return filtersScreen(FiltersView{Books: 1, Clear: true, Picked: []Picked{{Label: "Farsi"}},
			Groups: []FilterGroup{{Name: "Language", Choices: []FilterChoice{{Label: "All"}, {Label: "English", Count: 1}, {Label: "Farsi", Count: 1, On: true}}},
				{Name: "Narrated", Choices: []FilterChoice{{Label: "Any", On: true}, {Label: "Narrated"}}}}}, 0, f, w, h)
	}}, {"test-language", en, func(f *blitz.Fonts, w, h int) rendered { // its By language: a section of sections
		return filtersScreen(FiltersView{Clear: true, Open: &FilterGroup{Name: "By language", Choices: []FilterChoice{{Label: "English", Count: 1}, {Label: "Farsi", Count: 1}}}}, 0, f, w, h)
	}}},
	"shelf-name": {{"library", en, func(f *blitz.Fonts, w, h int) rendered {
		tb := libraryTopBar()
		tb.Shelf = "library"
		return pr(DrawShelfName("library", barHeight(f, w), DrawTopBar(tb, f, w).Box("shelf-library"), f, w))
	}}, {"catalogues", en, func(f *blitz.Fonts, w, h int) rendered {
		tb := libraryTopBar()
		tb.Shelf = "catalogues"
		return pr(DrawShelfName("catalogues", barHeight(f, w), DrawTopBar(tb, f, w).Box("shelf-catalogues"), f, w))
	}}},
	"catalogue-menu": {{"two", en, func(f *blitz.Fonts, w, h int) rendered {
		// hung from the dropdown itself, over the section's heading (libraryview.go)
		return pr(DrawCatalogueMenu([]string{"FarsiEPUB", "Project Gutenberg"}, 0, catalogueHead(f, w, true).Box("catalogue-choose"), f, w))
	}}},
	"catalogue-book": {{"get", en, func(f *blitz.Fonts, w, h int) rendered { // planned: a held tile, what the feed gives, Download
		return rel(DrawCatalogueBook(CatalogueBookDetails{Title: "Lettres de la côte", Author: "Une Autrice", Lang: "fr", Year: "1897",
			Publisher: "Ebooksgratuits", Subjects: []string{"Romans", "Littérature française"}, Share: -1,
			Summary: "Une jeune femme écrit à sa sœur, depuis un village de pêcheurs de la côte du Nord, les lettres d'un hiver entier : la mer, les phares, les gens du port et ce qu'elle apprend d'elle-même loin de la ville. Un court roman épistolaire, publié d'abord en feuilleton, puis en volume."}, f, w))
	}}, {"farsi-full", en, func(f *blitz.Fonts, w, h int) rendered { // planned: a right-to-left book with all a feed gives, invented words
		return rel(DrawCatalogueBook(CatalogueBookDetails{Title: "سفر به ماه", Author: "نویسنده‌ای شکیبا", RTL: true, Lang: "fa", Year: "1921",
			Publisher: "نشر نمونه", Subjects: []string{"داستان", "ادبیات فارسی"}, Share: -1,
			Summary: "داستان کوتاهی دربارهٔ سفری خیالی به ماه، نوشته‌شده برای آزمودن این صفحه. چند جمله که بیش از یک خط بگیرد."}, f, w))
	}}, {"farsi-english-summary", en, func(f *blitz.Fonts, w, h int) rendered { // planned: a Farsi book whose feed's summary is in English (FarsiEPUB's), a Farsi name in it
		return rel(DrawCatalogueBook(CatalogueBookDetails{Title: "سفر به ماه", Author: "نویسنده‌ای شکیبا", RTL: true, Lang: "fa", Year: "1963",
			Publisher: "FarsiEPUB", Share: -1,
			Summary: "A Journey to the Moon. From the 2nd printing (first edition Tehran 1310/1931, چاپخانه نمونه) (Tehran, 1963), checked line by line against the scan."}, f, w))
	}}, {"sizes", en, func(f *blitz.Fonts, w, h int) rendered { // one copy, its size on Download (2026-12-03)
		return rel(DrawCatalogueBook(CatalogueBookDetails{Title: "Lettres de la côte", Author: "Une Autrice", Lang: "fr", Year: "1897",
			Publisher: "Ebooksgratuits", Share: -1, Size: 412 << 10}, f, w))
	}}, {"narrated", en, func(f *blitz.Fonts, w, h int) rendered { // a narrated copy too: Download, EPUB and EPUB + Audio, each its size
		return rel(DrawCatalogueBook(CatalogueBookDetails{Title: "سفر به ماه", Author: "نویسنده‌ای شکیبا", RTL: true, Lang: "fa", Year: "1963",
			Publisher: "FarsiEPUB", Share: -1, Size: 293575, Narration: "3 h 22 min", NarrationSize: 97942856,
			Summary: "A Journey to the Moon. From the 2nd printing (Tehran, 1963), checked line by line against the scan."}, f, w))
	}}, {"credits", en, func(f *blitz.Fonts, w, h int) rendered { // where the copy came from and its rights (dc:source, dc:rights; 2026-12-14): the site's name, the sentence
		return rel(DrawCatalogueBook(CatalogueBookDetails{Title: "سفر به ماه", Author: "نویسنده‌ای شکیبا", RTL: true, Lang: "fa", Year: "1963",
			Publisher: "FarsiEPUB", Share: -1, Size: 293575, Source: "Internet Archive", Rights: "Public domain",
			Summary: "A Journey to the Moon. From the 2nd printing (Tehran, 1963), checked line by line against the scan."}, f, w))
	}}, {"credits-ai", en, func(f *blitz.Fonts, w, h int) rendered { // an AI translation: its original's source, the longer sentence
		return rel(DrawCatalogueBook(CatalogueBookDetails{Title: "سفر به ماه", Author: "نویسنده‌ای شکیبا", RTL: true, Lang: "fa", Year: "1866",
			Publisher: "FarsiEPUB", AI: true, Share: -1, Size: 293575, Source: "Wikisource",
			Rights: "Public domain: the original, and this translation from the Russian by AI for FarsiEPUB (CC0)"}, f, w))
	}}, {"narrated-downloading", en, func(f *blitz.Fonts, w, h int) rendered { // either copy coming: how much
		return rel(DrawCatalogueBook(CatalogueBookDetails{Title: "سفر به ماه", Author: "نویسنده‌ای شکیبا", RTL: true, Lang: "fa", Year: "1963",
			Publisher: "FarsiEPUB", Share: 42, Size: 293575, Narration: "3 h 22 min", NarrationSize: 97942856}, f, w))
	}}, {"plain-here", en, func(f *blitz.Fonts, w, h int) rendered { // the plain copy here: Read, and Add audio (the narrated copy over it, the place kept)
		return rel(DrawCatalogueBook(CatalogueBookDetails{Title: "سفر به ماه", Author: "نویسنده‌ای شکیبا", RTL: true, Lang: "fa", Year: "1963",
			Publisher: "FarsiEPUB", Here: true, Share: -1, Size: 293575, Narration: "3 h 22 min", NarrationSize: 97942856}, f, w))
	}}, {"narrated-here", en, func(f *blitz.Fonts, w, h int) rendered { // the narrated copy here: Read alone
		return rel(DrawCatalogueBook(CatalogueBookDetails{Title: "سفر به ماه", Author: "نویسنده‌ای شکیبا", RTL: true, Lang: "fa", Year: "1963",
			Publisher: "FarsiEPUB", Here: true, NarratedHere: true, Share: -1, Size: 293575, Narration: "3 h 22 min", NarrationSize: 97942856}, f, w))
	}}, {"test-narrated", en, func(f *blitz.Fonts, w, h int) rendered { // the test catalogue's Farsi book (devtest catalogue-serve), for e2e/scenarios/catalogue.txt's taps: EPUB, EPUB + Audio
		return rel(DrawCatalogueBook(testCatalogueBook(false, false), f, w))
	}}, {"test-plain-here", en, func(f *blitz.Fonts, w, h int) rendered { // the same, its plain copy here: Read, Add audio
		return rel(DrawCatalogueBook(testCatalogueBook(true, false), f, w))
	}}, {"test-narrated-here", en, func(f *blitz.Fonts, w, h int) rendered { // the same, its narrated copy here: Read
		return rel(DrawCatalogueBook(testCatalogueBook(true, true), f, w))
	}}, {"ai-translated", en, func(f *blitz.Fonts, w, h int) rendered { // a book the feed marks translated by AI: Translation, By AI first (2026-12-06)
		return rel(DrawCatalogueBook(CatalogueBookDetails{Title: "سفر به ماه", Author: "نویسنده‌ای شکیبا", RTL: true, Lang: "fa", Year: "1902",
			Publisher: "FarsiEPUB", AI: true, Share: -1, Size: 248885,
			Summary: "A Journey to the Moon. Translated from the Russian by AI."}, f, w))
	}}, {"farsi-read", en, func(f *blitz.Fonts, w, h int) rendered { // planned: a right-to-left book, here already: Read; no publisher or summary
		return rel(DrawCatalogueBook(CatalogueBookDetails{Title: "رود کم‌آب", Author: "مارا الیس", RTL: true, Lang: "fa", Year: "1921", Here: true, Share: -1}, f, w))
	}}},
	"library-book-details": {{"new", en, func(f *blitz.Fonts, w, h int) rendered {
		return rel(DrawBookDetails(BookDetails{Title: "Tales of a Small Town", Author: "Another Author", Lang: "en", File: "tales.epub",
			Size: 1 << 20, Read: -1, Added: designDay(2), Year: "1923"}, f, w))
	}}, {"opened", en, func(f *blitz.Fonts, w, h int) rendered {
		return rel(DrawBookDetails(BookDetails{Title: "A Long Voyage", Author: "An Author", Lang: "en", Source: "a folder", File: "a-long-voyage.epub",
			Size: 3 << 20, Narrated: true, Opened: true, Read: 42, Added: designDay(2), LastRead: designDay(30)}, f, w))
	}}, {"picture", en, func(f *blitz.Fonts, w, h int) rendered { // a book with a cover picture: Cover, Picture or Words (no test book has one: not walked)
		return rel(DrawBookDetails(BookDetails{Title: "A Long Voyage", Author: "An Author", Lang: "en", Source: "a folder", File: "a-long-voyage.epub",
			Size: 3 << 20, Narrated: true, Opened: true, Read: 42, Added: designDay(2), LastRead: designDay(30), Picture: true}, f, w))
	}}, {"ai-translated", en, func(f *blitz.Fonts, w, h int) rendered { // its EPUB declares it translated by AI: Translation, By AI first (2026-12-06)
		return rel(DrawBookDetails(BookDetails{Title: "سفر به ماه", Author: "نویسنده‌ای شکیبا", RTL: true, Lang: "fa", Source: "farsiepub", File: "safar.epub",
			Size: 248885, AI: true, Read: -1, Added: designDay(2), Year: "1902"}, f, w))
	}}, {"finished", en, func(f *blitz.Fonts, w, h int) rendered {
		return rel(DrawBookDetails(BookDetails{Title: "رود کم‌آب", Author: "مارا الیس", RTL: true, Lang: "fa", File: "rud.epub",
			Size: 2 << 20, Opened: true, Finished: true, Read: 100, Added: designDay(2), LastRead: designDay(30)}, f, w))
	}}},
	"library-book-remove": {{"ask", en, func(f *blitz.Fonts, w, h int) rendered { return rel(DrawBookRemove("A Long Voyage", false, 1, f, w)) }}},
	"notice": {{"listen", enFa, func(f *blitz.Fonts, w, h int) rendered { return rel(DrawNotice("listen-not-here", "", f, w)) }},
		{"no-narration", enFa, func(f *blitz.Fonts, w, h int) rendered { return rel(DrawNotice("listen-no-narration", "", f, w)) }}, // Listen tapped in a book with no narration
		{"wifi-no-network", en, func(f *blitz.Fonts, w, h int) rendered { return rel(DrawNotice("wifi-no-network", "wifi-slash", f, w)) }},
		{"wifi-no-address", en, func(f *blitz.Fonts, w, h int) rendered { return rel(DrawNotice("wifi-no-address", "wifi-slash", f, w)) }},
		{"wifi-not-here", en, func(f *blitz.Fonts, w, h int) rendered { return rel(DrawNotice("wifi-not-here", "", f, w)) }},
		{"update-none", en, func(f *blitz.Fonts, w, h int) rendered {
			return rel(DrawNotice("update-none", "", f, w, "v0.3.6-beta"))
		}},
		{"update-not-here", en, func(f *blitz.Fonts, w, h int) rendered { return rel(DrawNotice("update-not-here", "", f, w)) }},
		{"update-unreachable", en, func(f *blitz.Fonts, w, h int) rendered {
			return rel(DrawNotice("update-unreachable", "warning-circle", f, w))
		}},
		{"update-cut", en, func(f *blitz.Fonts, w, h int) rendered { return rel(DrawNotice("update-cut", "warning-circle", f, w)) }},
		{"catalogue-refused", en, func(f *blitz.Fonts, w, h int) rendered { // a catalogue's book its site did not give (a 4xx)
			return rel(DrawNotice("catalogue-refused", "warning-circle", f, w, "HTTP 404"))
		}},
		{"update-unverified", en, func(f *blitz.Fonts, w, h int) rendered {
			return rel(DrawNotice("update-unverified", "warning-circle", f, w))
		}},
		{"update-undone", en, func(f *blitz.Fonts, w, h int) rendered {
			return rel(DrawNotice("update-undone", "arrow-counter-clockwise", f, w))
		}}},
	"wifi-ask": {{"check", en, func(f *blitz.Fonts, w, h int) rendered { return rel(DrawWiFiAsk("wifi-off-check", f, w)) }},
		{"update", en, func(f *blitz.Fonts, w, h int) rendered { return rel(DrawWiFiAsk("wifi-off-update", f, w)) }}},
	"update-available": {{"beta", en, func(f *blitz.Fonts, w, h int) rendered {
		return rel(DrawUpdateAvailable("v0.4.0-beta", f, w))
	}}},
	"update-progress": {{"downloading", en, func(f *blitz.Fonts, w, h int) rendered { return rel(DrawUpdateProgress("v0.4.0-beta", 40, f, w)) }},
		{"restarting", en, func(f *blitz.Fonts, w, h int) rendered { return rel(DrawUpdateProgress("v0.4.0-beta", -1, f, w)) }}},
	// a lesson's answer tapped (a note link): its note in a card, in the note's language (our own words)
	"picture-note": {{"in-a-picture", enFa, func(f *blitz.Fonts, w, h int) rendered {
		return rel(DrawPictureNote(image.Rect(w/4, h/4, 3*w/4, h/2), f, w)) // a picture half the page wide
	}}},
	"note": {{"answer", enFa, func(f *blitz.Fonts, w, h int) rendered { return rel(DrawNote(noteSample[Language()], f, w, h/2)) }}},
	"highlight-menu": {{"new", enFa, func(f *blitz.Fonts, w, h int) rendered { return rel(DrawHighlightMenu(false, true, nil, f, w)) }},
		{"made", enFa, func(f *blitz.Fonts, w, h int) rendered { return rel(DrawHighlightMenu(true, false, nil, f, w)) }},
		// a highlight tapped: its bands, a bracket at each end to move it, its menu under it
		{"selected", enFa, func(f *blitz.Fonts, w, h int) rendered { return pageSelection(f, w, h, true) }},
		// words just chosen (a hold, dragged and lifted): underlined, a bracket at each end, the menu to highlight them
		{"chosen", enFa, func(f *blitz.Fonts, w, h int) rendered { return pageSelection(f, w, h, false) }},
		// one word chosen that a dictionary has: the word and its first meaning at the top, Meaning (2026-12-07)
		{"word", enFa, func(f *blitz.Fonts, w, h int) rendered { return pageMeaning(f, w, h, false) }},
		// one word chosen that the language's dictionary hasn't: the word, a grey line saying so (2026-12-07)
		{"word-none", enFa, func(f *blitz.Fonts, w, h int) rendered { return pageNoMeaning(f, w, h, false) }},
		// one word chosen in a language with no dictionary on the device (2026-12-07)
		{"word-no-dictionary", enFa, func(f *blitz.Fonts, w, h int) rendered { return pageNoMeaning(f, w, h, true) }},
		// a word with its own sound in the book (a SMIL cue for it alone), a speaker by it, one tap plays it
		{"word-say", enFa, func(f *blitz.Fonts, w, h int) rendered {
			return pageMeaningWith(meaningSample, f, w, h, false, "", true)
		}},
		// the same, the word not in the dictionary: the speaker by the grey line
		{"word-none-say", enFa, func(f *blitz.Fonts, w, h int) rendered {
			return pageMeaningWith(meaningSample, f, w, h, false, NoneMissing, true)
		}}},
	// Meaning tapped: the whole of it in the menu's place, by the word (2026-12-07)
	"meaning": {{"card", enFa, func(f *blitz.Fonts, w, h int) rendered { return pageMeaning(f, w, h, true) }},
		// a word with many meanings: the Card cut after the last that fits, More under it saying how many are left
		{"card-more", enFa, func(f *blitz.Fonts, w, h int) rendered { return pageMeaningOf(longMeaning, f, w, h, true) }}},
	// More tapped: the whole article on a page of its own, under the book's bar (the word its title in the middle,
	// × back to the book), its first page
	"meaning-page": {{"first", enFa, func(f *blitz.Fonts, w, h int) rendered { return meaningPage(0, f, w, h) }}},
}

func slicesIndex(a []string, s string) int {
	for i, x := range a {
		if x == s {
			return i
		}
	}
	return -1
}

// Every screen of the spec that is built has renders (and the page, which the engine draws, has none), and every render
// is of a screen of the spec.
func TestEveryScreenIsRendered(t *testing.T) {
	s, err := design.Load()
	if err != nil {
		t.Fatal(err)
	}
	for n, sc := range s.Screens {
		_, has := designRenders[n]
		switch {
		case sc.Page && has:
			t.Errorf("screen %s is the engine's page: nothing to render", n)
		case sc.Status == "built" && !sc.Page && !has:
			t.Errorf("screen %s is built and has no render in designRenders", n)
		}
	}
	for n := range designRenders {
		if s.Screens[n] == nil {
			t.Errorf("a render of %s, which is no screen of the spec", n)
		}
	}
}

// Every render, per device profile and language, drawn and compared with the one kept in reader/design/golden/. They are
// compared only with FONTS set (the fonts of reader/fonts: other fonts draw other letters); GOLDEN=update keeps
// the drawings as the new ones; DESIGN_OUT: a folder for the pictures that differ.
func TestScreenRenders(t *testing.T) {
	dir := os.Getenv("FONTS")
	if dir == "" {
		t.Skip("FONTS not set: renders are compared with the fonts of reader/fonts")
	}
	fonts := blitz.LoadFonts(dir)
	s, err := design.Load()
	if err != nil {
		t.Fatal(err)
	}
	defer SetLanguage("en")
	update := os.Getenv("GOLDEN") == "update"
	var names []string
	for n := range designRenders {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, d := range s.Devices {
		renderDevice = d
		for _, screen := range names {
			for _, c := range designRenders[screen] {
				for _, lang := range c.langs {
					setRenderLanguage(lang)
					name := fmt.Sprintf("%s-%s-%s", screen, c.name, lang)
					r := c.draw(fonts, d.Screen.Width, d.Screen.Height)
					path := filepath.Join("..", "design", "golden", d.Name, name)
					if r.rgba != nil {
						compareGoldenRGBA(t, path+".png", name, r.rgba, update)
					} else {
						compareGolden(t, path+".png", name, r.img, update)
					}
					compareBoxes(t, path+".json", name, r, update)
				}
			}
		}
	}
}

func compareGolden(t *testing.T, path, name string, img *image.Gray, update bool) {
	keptRender(t, path, name, img, update, func(want image.Image) (string, bool) {
		g, ok := want.(*image.Gray)
		if !ok || g.Rect != img.Rect {
			return fmt.Sprintf("drawn %v, kept %v", img.Rect, want.Bounds()), false
		}
		diff := 0
		for y := range img.Rect.Dy() {
			a, b := img.Pix[y*img.Stride:y*img.Stride+img.Rect.Dx()], g.Pix[y*g.Stride:y*g.Stride+g.Rect.Dx()]
			for x := range a {
				if a[x] != b[x] {
					diff++
				}
			}
		}
		if diff > 0 {
			return fmt.Sprintf("%d pixels differ from the kept render", diff), true
		}
		return "", false
	})
}

// keptRender is what compareGolden and compareGoldenRGBA share: with update, img kept at path (a PNG); else the kept
// one read and given to differs, whose message (when not "") fails the test, img written to DESIGN_OUT when dump.
func keptRender(t *testing.T, path, name string, img image.Image, update bool, differs func(want image.Image) (msg string, dump bool)) {
	var buf bytes.Buffer
	png.Encode(&buf, img)
	if update {
		os.MkdirAll(filepath.Dir(path), 0o755)
		if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	f, err := os.Open(path)
	if err != nil {
		t.Errorf("%s: no kept render (GOLDEN=update keeps it): %v", name, err)
		return
	}
	defer f.Close()
	want, err := png.Decode(f)
	if err != nil {
		t.Errorf("%s: %v", name, err)
		return
	}
	msg, dump := differs(want)
	if msg == "" {
		return
	}
	t.Errorf("%s: %s", name, msg)
	if out := os.Getenv("DESIGN_OUT"); dump && out != "" {
		os.MkdirAll(out, 0o755)
		os.WriteFile(filepath.Join(out, name+".png"), buf.Bytes(), 0o644)
	}
}

func designDay(d int) time.Time { return time.Date(2026, 10, d, 0, 0, 0, 0, time.UTC) }

// The buttons every screen's renders drew are the controls the spec declares for it, no more and no fewer: the check of
// the spec's controls is against what the renderer found, not against the templates' text.
func TestControlsAreWhatIsDrawn(t *testing.T) {
	var fonts *blitz.Fonts
	if d := os.Getenv("FONTS"); d != "" {
		fonts = blitz.LoadFonts(d)
	}
	s, err := design.Load()
	if err != nil {
		t.Fatal(err)
	}
	defer SetLanguage("en")
	for _, d := range s.Devices {
		renderDevice = d
		for screen, cases := range designRenders {
			var found []string
			for _, c := range cases {
				for _, lang := range c.langs {
					setRenderLanguage(lang)
					found = append(found, c.draw(fonts, d.Screen.Width, d.Screen.Height).ids()...)
				}
			}
			for _, p := range design.CheckControls(s, d.Name, screen, found) {
				t.Errorf("%s: %s", d.Name, p)
			}
		}
	}
}

// boxesJSON is a render's buttons as the file kept beside its picture: the boxes in px, by id, and where they are
// measured from.
func boxesJSON(r rendered) []byte {
	var ids []string
	for id := range r.boxes {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var b bytes.Buffer
	fmt.Fprintf(&b, "{\n \"placement\": %q,\n \"boxes\": {", r.placement)
	for i, id := range ids {
		bx := r.boxes[id]
		if i > 0 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, "\n  %q: [%d, %d, %d, %d]", id, bx.Min.X, bx.Min.Y, bx.Max.X, bx.Max.Y)
	}
	b.WriteString("\n }\n}\n")
	return b.Bytes()
}

func compareBoxes(t *testing.T, path, name string, r rendered, update bool) {
	got := boxesJSON(r)
	if update {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Errorf("%s: no kept boxes (GOLDEN=update keeps them): %v", name, err)
		return
	}
	if !bytes.Equal(got, want) {
		t.Errorf("%s: the buttons' boxes differ from the kept ones", name)
	}
}

// compareGoldenRGBA is compareGolden for a colour picture.
func compareGoldenRGBA(t *testing.T, path, name string, img *image.RGBA, update bool) {
	keptRender(t, path, name, img, update, func(want image.Image) (string, bool) {
		g := image.NewRGBA(want.Bounds())
		draw.Draw(g, g.Rect, want, want.Bounds().Min, draw.Src)
		if g.Rect != img.Rect || !bytes.Equal(g.Pix, img.Pix) {
			return "differs from the kept render", true
		}
		return "", false
	})
}

// funnelCatalogue is a catalogue's page under its head (the funnel's states, 2026-11-23): invented books, or none
// with the facets in force (noMatch).
func funnelCatalogue(hv CatalogueHeadView, noMatch bool, f *blitz.Fonts, w, h int) rendered {
	books := []CatalogueBook{
		{Title: "The Lighthouse Keeper", Author: "An Author"},
		{Title: "Letters from the Coast", Author: "Another Author"},
		{Title: "A Small Town in Winter", Author: "A Patient Author"},
		{Title: "Notes on the Northern Sea", Author: "Someone"},
	}
	v := CatalogueView{Name: hv.Name, Books: books, More: true}
	if noMatch {
		v = CatalogueView{Name: hv.Name, NoMatch: true}
	}
	c := NewCatalogueTiles(v, CatalogueHead(libraryTopBar(), hv, f, w), f, w, h)
	defer c.Close()
	return rendered{img: screenOf(w, h, c.Draw), boxes: c.Boxes(), placement: "screen"}
}

// landingCatalogue is a catalogue entered on its books (planned, 2026-11-23): invented books under the head hv, or, choose,
// none found and Browse in their place.
func landingCatalogue(hv CatalogueHeadView, choose bool, f *blitz.Fonts, w, h int) rendered {
	v := CatalogueView{Name: hv.Name, More: true, Books: []CatalogueBook{
		{Title: "Le Phare du Nord", Author: "Un Auteur"},
		{Title: "Lettres de la côte", Author: "Une Autrice"},
		{Title: "Une petite ville en hiver", Author: "Un Auteur Patient"},
		{Title: "Notes sur la mer", Author: "Quelqu'un"},
	}}
	if choose {
		v = CatalogueView{Name: hv.Name, Choose: true}
	}
	c := NewCatalogueTiles(v, CatalogueHead(libraryTopBar(), hv, f, w), f, w, h)
	defer c.Close()
	return rendered{img: screenOf(w, h, c.Draw), boxes: c.Boxes(), placement: "screen"}
}

// filtersScreen is Browse and filter under the bar, its page page.
func filtersScreen(v FiltersView, page int, f *blitz.Fonts, w, h int) rendered {
	l := DrawCatalogueFilters(libraryTopBar(), v, f, w, h)
	defer l.Close()
	l.SetPage(min(page, l.Pages()-1))
	boxes := l.Boxes()
	for id := range boxes { // the bar over it is the catalogue's, as under any panel
		if strings.HasPrefix(id, "topbar-") || strings.HasPrefix(id, "shelf-") {
			delete(boxes, id)
		}
	}
	return rendered{img: screenOf(w, h, l.Draw), boxes: boxes, placement: "screen"}
}

// testCatalogueBook is the test catalogue's Farsi book (devtest catalogue-serve) as its dialog shows it: here (its
// narrated copy, or the plain one) or not.
func testCatalogueBook(here, narrated bool) CatalogueBookDetails {
	return CatalogueBookDetails{Title: "fa-basics", Author: "ShamsaInk", RTL: true, Lang: "fa", Share: -1, Size: 20000,
		Narration: "2 min", NarrationSize: 20000, Here: here, NarratedHere: narrated}
}

// An invented catalogue's sections and facets, as a feed would give them.
var designBrowse = FilterGroup{Choices: []FilterChoice{{Label: "All books"}, {Label: "Poetry", On: true},
	{Label: "Drama"}, {Label: "New releases"}, {Label: "By author"}, {Label: "By subject"}}}

func designFacets() []FilterGroup {
	return []FilterGroup{
		{Name: "Sort by", Choices: []FilterChoice{{Label: "Popular"}, {Label: "Newest", On: true}, {Label: "Title"}, {Label: "Author"}}},
		{Name: "Language", Choices: []FilterChoice{{Label: "All"}, {Label: "English", Count: 6412}, {Label: "French", Count: 214, On: true},
			{Label: "German", Count: 388}, {Label: "Spanish", Count: 156}, {Label: "Italian", Count: 97}, {Label: "Portuguese", Count: 61},
			{Label: "Dutch", Count: 40}}, Folded: 23},
		{Name: "Subject", Choices: []FilterChoice{{Label: "All", On: true}, {Label: "Fiction"}, {Label: "Poetry"}, {Label: "Drama"}, {Label: "History"},
			{Label: "Philosophy"}, {Label: "Children's"}, {Label: "Travel"}}, Folded: 41},
	}
}

// More groups than a screen holds, as a big catalogue gives them.
func designMore() []FilterGroup {
	return []FilterGroup{
		{Name: "Era", Choices: []FilterChoice{{Label: "All", On: true}, {Label: "Ancient"}, {Label: "Medieval"}, {Label: "1600s"}, {Label: "1700s"}, {Label: "1800s"}, {Label: "1900s"}}},
		{Name: "Length", Choices: []FilterChoice{{Label: "Any", On: true}, {Label: "Short"}, {Label: "Novella"}, {Label: "Novel"}, {Label: "Long"}}},
		{Name: "Collection", Choices: []FilterChoice{{Label: "All", On: true}, {Label: "Classics"}, {Label: "Prize winners"}, {Label: "Translations"}, {Label: "Letters and diaries"}}, Folded: 12},
	}
}

func designLanguages() []FilterChoice {
	var cs []FilterChoice
	for i, l := range []string{"All", "English", "French", "German", "Spanish", "Italian", "Portuguese", "Dutch", "Latin", "Greek", "Russian", "Swedish", "Danish", "Finnish"} {
		cs = append(cs, FilterChoice{Label: l, Count: max(0, 900-i*60) * min(i, 1), On: l == "French"})
	}
	return cs
}

func designAuthors() []FilterChoice {
	var cs []FilterChoice
	for i, n := range []string{"Austen, Jane", "Balzac, Honoré de", "Brontë, Charlotte", "Cervantes, Miguel de", "Chekhov, Anton",
		"Dickens, Charles", "Dostoevsky, Fyodor", "Dumas, Alexandre", "Eliot, George", "Flaubert, Gustave", "Gogol, Nikolai", "Hugo, Victor",
		"James, Henry", "Kafka, Franz", "Melville, Herman", "Poe, Edgar Allan"} {
		cs = append(cs, FilterChoice{Label: n, Count: 3 + i*2})
	}
	return cs
}

// pageText is a page of a book of our own, in the interface's language, for the renders over a page.
var pageText = map[string]string{
	"en": `<html lang="en"><head><style>body { margin: 0; } p { margin: 0; text-indent: 1.5em; text-align: justify; }</style></head><body><p>The rain had fallen since morning and the lanes were empty. The old man sat by the window and
listened to the gutters, counting the drops as they ran from the roof into the yard below. His tea had gone cold in its
glass, but he was still waiting for the letter that was meant to come today, the one his daughter had promised in the
spring.</p><p>At noon the postman came round the corner, his bag held over his head against the rain.</p></body></html>`,
	"fa": `<html lang="fa" dir="rtl"><head><style>body { margin: 0; } p { margin: 0; text-indent: 1.5em; text-align: justify; }</style></head><body><p>باران از صبح می‌بارید و کوچه‌ها خالی بود. پیرمرد کنار پنجره نشسته بود و به صدای
ناودان‌ها گوش می‌داد و قطره‌هایی را که از بام به حیاط می‌ریخت می‌شمرد. چایش در استکان سرد شده بود، اما هنوز منتظر نامه‌ای
بود که قرار بود امروز برسد، همان نامه‌ای که دخترش در بهار قولش را داده بود.</p><p>ظهر نامه‌رسان از سر کوچه پیدا شد، کیفش را
روی سرش گرفته بود تا باران خیسش نکند.</p></body></html>`,
}

// pageSelection is a page with words selected: a highlight tapped (made: its grey bands) or words just chosen (their
// underline), a bracket at each end, and the highlight's menu hung under them (Remove highlight or Highlight, and Listen
// from here), as the reader draws them (bookhighlights.go).
func pageSelection(f *blitz.Fonts, w, h int, made bool) rendered {
	lang := Language()
	b := blitz.New([]string{"page.html"}, readFor(pageText[lang]), blitz.Options{Width: w, Height: h, Margin: 60, FontSize: 50}, f)
	defer b.Close()
	b.Layout(0)
	img := image.NewGray(image.Rect(0, 0, w, h))
	b.Draw(0, img)
	words := b.Words(0)
	// the words in the text's order: the highlight from a fifth of the way to three fifths
	order := slices.Clone(words)
	slices.SortFunc(order, func(a, b blitz.Word) int {
		if a.Block != b.Block {
			return a.Block - b.Block
		}
		return a.Start - b.Start
	})
	first, last := order[len(order)/5], order[len(order)*3/5]
	in := func(x blitz.Word) bool {
		after := func(a, b blitz.Word) bool { return a.Block > b.Block || a.Block == b.Block && a.Start >= b.Start }
		return after(x, first) && after(last, x)
	}
	bands := Bands(words, in)
	if made {
		Darken(img, bands)
	} else {
		Fill(img, Underlines(bands))
	}
	marks, _, _ := Brackets(first.Box, last.Box, lang == "fa")
	Fill(img, marks)
	m := DrawHighlightMenu(made, true, nil, f, w)
	box := union(bands)
	m.Hang(box, 0, h)
	m.Centre(box, w)
	m.Over(img)
	return rendered{img: img, boxes: m.Boxes(), placement: "screen"}
}

// meaningCase is a word on pageText's page and what invented dictionaries say of it.
type meaningCase struct {
	word  string // as the page has it
	form  string // as the dictionaries have it
	entry MeaningEntry
	first string
}

// meaningSample is a word on pageText's page and what invented dictionaries say of it (our own words, not a
// dictionary's): English "letter"; Farsi «نامه‌ای», found as نامه (its ending taken off).
var meaningSample = map[string]meaningCase{
	"en": {"letter", "letter", MeaningEntry{Dict: "Open English WordNet", Dir: "ltr", Lang: "en", Article: `<p class="pos">noun</p><ol class="senses"><li>a written message sent to someone, usually by post <span class="example">“she waited all spring for his letter”</span></li><li>a sign in writing that stands for a sound</li></ol><p class="pos">verb</p><ol class="senses"><li>to write or print letters on something</li></ol>`},
		"a written message sent to someone, usually by post"},
	"fa": {"نامه‌ای", "نامه", MeaningEntry{Dict: "فرهنگ فارسی", Dir: "rtl", Lang: "fa", Article: `<div dir="rtl"><p class="pos">اسم</p><ol class="senses"><li>نوشته‌ای که برای کسی می‌فرستند تا خبری یا سخنی به او برسد. <span class="example">«نامه‌ات دیروز رسید.»</span></li><li>هر نوشتهٔ رسمی که از جایی به جای دیگر فرستاده می‌شود.</li></ol><p class="source">ویکی‌واژه</p></div>`},
		"نوشته‌ای که برای کسی می‌فرستند تا خبری یا سخنی به او برسد."},
}

// pageMeaning is a page with one word chosen (underlined, a bracket at each end) and, by it, the highlight menu with
// the word's first meaning, or (card) the whole meaning in its place.
func pageMeaning(f *blitz.Fonts, w, h int, card bool) rendered {
	return pageMeaningOf(meaningSample, f, w, h, card)
}

// longMeaning is a word with many meanings on pageText's page, in invented dictionaries (our own words): English
// "spring", Farsi «سر».
var longMeaning = map[string]meaningCase{
	"en": {"spring", "spring", MeaningEntry{Dict: "Open English WordNet", Dir: "ltr", Lang: "en", Article: `<p class="pos">noun</p><ol class="senses">` +
		`<li>the season after winter and before summer, when plants begin to grow again <span class="example">“the garden came back to life in spring”</span></li>` +
		`<li>a coil of metal that goes back to its shape after being pressed or pulled</li>` +
		`<li>a place where water comes up out of the ground by itself <span class="example">“they drank from a spring in the hills”</span></li>` +
		`<li>a quick jump upward or forward</li>` +
		`<li>the power of going back to a shape after being bent or squeezed</li>` +
		`<li>a lively, light way of walking <span class="example">“there was a spring in her step”</span></li>` +
		`<li>the source or beginning of something</li>` +
		`<li>the early part of a time of life or growth</li></ol>` +
		`<p class="pos">verb</p><ol class="senses">` +
		`<li>to jump suddenly</li>` +
		`<li>to move up or forward quickly and suddenly <span class="example">“the door sprang open”</span></li>` +
		`<li>to come into being or appear quickly <span class="example">“new shops sprang up along the road”</span></li>` +
		`<li>to come from something, to have it as a source</li>` +
		`<li>to make something happen or known suddenly <span class="example">“she sprang the news on them at dinner”</span></li>` +
		`<li>to free someone from prison</li>` +
		`<li>to set off a trap</li>` +
		`<li>to split or crack, of wood</li>` +
		`<li>to pay for something for someone else <span class="example">“he sprang for the tickets”</span></li></ol>`},
		"the season after winter and before summer, when plants begin to grow again"},
	"fa": {"سر", "سر", MeaningEntry{Dict: "فرهنگ فارسی", Dir: "rtl", Lang: "fa", Article: `<div dir="rtl"><p class="pos">اسم</p><ol class="senses">` +
		`<li>بالاترین بخش تن که چشم و گوش و دهان در آن است. <span class="example">«سرش را از پنجره بیرون آورد.»</span></li>` +
		`<li>آغاز یا ابتدای چیزی. <span class="example">«از سر کوچه پیدا شد.»</span></li>` +
		`<li>بالا یا روی چیزی. <span class="example">«کتاب سر میز است.»</span></li>` +
		`<li>انتها یا لبهٔ چیزی. <span class="example">«سر دیگر طناب را گرفت.»</span></li>` +
		`<li>اندیشه و قصد.</li>` +
		`<li>سرپرست و رئیس گروهی.</li>` +
		`<li>هر یک از جانوران در شمارش. <span class="example">«ده سر گوسفند.»</span></li>` +
		`<li>هنگام کاری. <span class="example">«سر شام رسید.»</span></li>` +
		`<li>مایهٔ گفت‌وگو یا دعوا. <span class="example">«سر پول با هم دعوا کردند.»</span></li>` +
		`<li>موی سر. <span class="example">«سرش را شانه کرد.»</span></li>` +
		`<li>نوک و بخش تیز چیزی. <span class="example">«سر مداد شکست.»</span></li>` +
		`<li>برتری و پیشی. <span class="example">«یک سر و گردن از همه بالاتر است.»</span></li></ol>` +
		`<p class="pos">حرف اضافه</p><ol class="senses">` +
		`<li>بر، روی؛ در گفتار. <span class="example">«سر راه نان خرید.»</span></li>` +
		`<li>دربارهٔ، از بابت. <span class="example">«سر این کار حرف نزن.»</span></li></ol>` +
		`<p class="source">ویکی‌واژه</p></div>`},
		"بالاترین بخش تن که چشم و گوش و دهان در آن است."},
}

// dictionaries is the Dictionaries screen with SoheilDict 0.1.0's same-language dictionaries: Farsi's share and
// English's (-1: not downloading), English here (here), SoheilDict out of reach (off: the ones here alone).
func dictionaries(faShare, enShare int, here, off bool, f *blitz.Fonts, w, h int) rendered {
	all := []Dictionary{
		{Lang: "en", Source: "Open English WordNet, Wikidata", License: "CC BY 4.0", Size: 8700827, Here: here, Share: enShare},
		{Lang: "fa", Source: "Persian Wiktionary, Wikidata", License: "CC BY-SA 4.0", Size: 3718572, Share: faShare},
	}
	if off {
		all = all[:1]
	}
	return pr(DrawDictionaries(TopBar{Time: "20:48", Battery: 82}, DictionariesView{Dicts: all, Unreachable: off, Version: "0.1.0"}, f, w, h))
}

// meaningPage is longMeaning's whole article on its own page (NewMeaningPage), its page page.
func meaningPage(page int, f *blitz.Fonts, w, h int) rendered {
	return meaningPageOf(longMeaning, page, f, w, h)
}

// meaningPageOf is meaningPage with the word and its dictionaries of samples.
func meaningPageOf(samples map[string]meaningCase, page int, f *blitz.Fonts, w, h int) rendered {
	lang := Language()
	s := samples[lang]
	dir := map[string]string{"en": "ltr", "fa": "rtl"}[lang]
	l := NewMeaningPage(Meaning{Word: s.form, WordDir: dir, WordLang: lang, Entry: s.entry}, TopBar{Time: "03:04", Battery: 80, Close: true}, f, w, h)
	defer l.Close()
	l.SetPage(page)
	return rendered{img: screenOf(w, h, l.Draw), boxes: l.Boxes(), placement: "screen"}
}

// pageNoMeaning is pageMeaning with no meaning found: a grey line alone at the menu's top, the dictionary's not
// having it or (noDict) no dictionary for the book's language.
func pageNoMeaning(f *blitz.Fonts, w, h int, noDict bool) rendered {
	none := NoneMissing
	if noDict {
		none = NoneNoDictionary
	}
	return pageMeaningWith(meaningSample, f, w, h, false, none, false)
}

// pageMeaningOf is pageMeaning with the word and its dictionaries of samples.
func pageMeaningOf(samples map[string]meaningCase, f *blitz.Fonts, w, h int, card bool) rendered {
	return pageMeaningWith(samples, f, w, h, card, "", false)
}

// pageMeaningWith is pageMeaningOf; with none (WordSense.None), the menu says why there is no meaning; with say, the
// word has its own sound, a speaker by it (WordSense.Say).
func pageMeaningWith(samples map[string]meaningCase, f *blitz.Fonts, w, h int, card bool, none string, say bool) rendered {
	lang := Language()
	b := blitz.New([]string{"page.html"}, readFor(pageText[lang]), blitz.Options{Width: w, Height: h, Margin: 60, FontSize: 50}, f)
	defer b.Close()
	b.Layout(0)
	img := image.NewGray(image.Rect(0, 0, w, h))
	b.Draw(0, img)
	s := samples[lang]
	var word blitz.Word
	for _, x := range b.Words(0) {
		if strings.Trim(b.Text(0, x.Block, x.Start, x.Block, x.End), " ،,.") == s.word {
			word = x
			break
		}
	}
	Fill(img, Underlines([]image.Rectangle{word.Box}))
	marks, start, end := Brackets(word.Box, word.Box, lang == "fa")
	Fill(img, marks)
	dir := "ltr"
	if lang == "fa" {
		dir = "rtl"
	}
	var p *Panel
	if card {
		p = DrawMeaning(Meaning{Word: s.form, WordDir: dir, WordLang: lang, Entry: s.entry}, f, w, h/2)
	} else {
		e := s.entry
		ws := &WordSense{Word: s.form, WordDir: dir, WordLang: lang, Sense: s.first, Dir: e.Dir, Lang: e.Lang}
		if none != "" {
			ws = &WordSense{Word: s.word, WordDir: dir, WordLang: lang, None: none}
		}
		ws.Say = say
		p = DrawHighlightMenu(false, true, ws, f, w)
	}
	box := word.Box.Union(start).Union(end)
	p.Hang(box, 0, h)
	p.Centre(box, w)
	p.Over(img)
	return rendered{img: img, boxes: p.Boxes(), placement: "screen"}
}

// noteSample is a note as a lesson has one, by the interface's language: an answer checked (our own words).
var noteSample = map[string]Note{
	"en": {HTML: `<p>Right! <i>âb</i>, water: <span lang="fa" dir="rtl">آ</span> then <span lang="fa" dir="rtl">ب</span>.</p>`, Dir: "ltr", Lang: "en"},
	"fa": {HTML: `<p>درست است! <b>آب</b>: اول «آ»، بعد «ب».</p>`, Dir: "rtl", Lang: "fa"},
}
