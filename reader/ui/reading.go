package ui

import (
	"fmt"
	"image"
	"math"
	"strconv"
	"strings"

	blitz "shamsainkengine"
)

// The panels over a book's page: the Text sheet, the dock, the question before a highlight is removed.
const sheetHeight = 900 // px, at most

// What the Text sheet shows: the reader builds it from its settings and the book.
type Text struct {
	Tab        string  // the tab shown: "text" (size, spacing, margins) or "page" (the page turns)
	FontSize   float32 // px
	LineHeight float32 // the one set; 0: the book's own
	Lines      float32 // the line spacing as laid out now (shown when LineHeight is 0)
	Margin     int     // px
	Dir        string  // the direction set for this book: "", "rtl" or "ltr"
}

// The sheet's numbers and choices, for templates/text.html.
type textData struct {
	Tab                            string
	Size, LinesName, Lines, Margin string
	Dir                            string
}

// DrawText draws the Text sheet for x at the bottom of a screen h px high, a line on its top edge. Its buttons:
// tab-text and tab-page, then the tab's (size-, lines- and margin-dec and -inc; or dir-, dir-rtl and dir-ltr), and
// reset.
func DrawText(x Text, fonts *blitz.Fonts, w, h int) *Panel {
	// the line spacing as it is, and whether it is the book's own
	lines, linesName := x.Lines, word("line-spacing-book")
	if x.LineHeight > 0 {
		lines, linesName = x.LineHeight, word("line-spacing")
	}
	// opened for the first time, the Text view, its segment chosen (2026-12-06, the maintainer: neither was)
	tab := x.Tab
	if tab != "page" {
		tab = "text"
	}
	html, ids := render("text.html", textData{Tab: tab,
		Size: word("px", decimal(fmt.Sprintf("%g", x.FontSize))), LinesName: linesName, Lines: word("times", decimal(spacing(lines))),
		Margin: word("px", num(x.Margin)), Dir: x.Dir,
	})
	return atBottom(drawPanel(html, ids, fonts, w, sheetHeight), h)
}

// spacing is a line spacing as the Text sheet shows it: to two decimals, at least one (1.9, 2.0, 1.75).
func spacing(v float32) string {
	f := strconv.FormatFloat(math.Round(float64(v)*100)/100, 'f', -1, 64)
	if !strings.Contains(f, ".") {
		f += ".0"
	}
	return f
}

// atBottom puts a panel drawn by drawPanel at the bottom of a screen h px high, its line moved to its top edge.
// DrawHighlightMenu draws the menu by words chosen on the page (templates/highlight-menu.html): Highlight (hl-make),
// or Remove highlight (hl-remove) when made is a highlight held; Listen from here (hl-listen) when the book is
// narrated; with word (one word chosen), the word and its first meaning at the top, and Meaning (hl-meaning), or, when
// no meaning was found (WordSense.None), a grey line saying why. Hang puts it by the words.
func DrawHighlightMenu(made, narrated bool, word *WordSense, fonts *blitz.Fonts, w int) *Panel {
	note := ""
	if word != nil {
		note = word.note()
	}
	html, ids := render("highlight-menu.html", struct {
		Made, Narrated bool
		Word           *WordSense
		Note           string
	}{made, narrated, word, note})
	h := 400 // at most: cut to the list
	if word != nil {
		h = 900 // the word and its meaning (at most three lines, dict.FirstSense) over the entries
	}
	return drawPanelIn(html, ids, "highlight-menu", fonts, w, h)
}

// drawPanel draws a panel over the top of the page from html, as high as its buttons need (at most h px; the last
// thing on a panel is a button), a line under it, its buttons by ids.
// Where the reader is, for the dock: the chapter's title, the page in its document, the page in the book (Total 0
// until every document is paginated) and the share of the book read; Back is the page to go back to after a jump (0:
// none); Ticks the shares of the book where its chapters start.
type Progress struct {
	Chapter     string
	At, Of      int
	Page, Total int
	Share       float64
	Back        int
	Ticks       []float64
	RTL         bool
}

const dockHeight = 700 // px, at most

// The dock's words and numbers, for templates/dock.html.
type dockData struct {
	Chapter, Page, Back, Left string // Back: the way back's label, "" for none
	Dir, Side, Width          string // the book's direction and the side it starts from (left, right), its filled share in per cent
	Ticks                     []string
}

// DrawDock draws the dock's Navigation tab ending h px from the top of the screen (over the tabs, DrawTabs), opened
// with the bar: where the reader is, a bar to tap to go anywhere in the book between the chapters before and after, and
// the way back after a jump. Its buttons: chapter-prev, progress, chapter-next, back (after a jump).
func DrawDock(p Progress, fonts *blitz.Fonts, w, h int) *Panel {
	pct := func(f float64) string { return fmt.Sprintf("%.1f", 100*min(max(f, 0), 1)) }
	d := dockData{Chapter: p.Chapter, Page: word("dock-page", p.Page),
		Dir: "ltr", Side: "left", Width: pct(p.Share)}
	if p.Total > 0 {
		d.Page = word("dock-page-of", p.Page, p.Total)
	}
	if p.RTL {
		d.Dir, d.Side = "rtl", "right"
	}
	for _, t := range p.Ticks {
		if t > 0 && t < 1 {
			d.Ticks = append(d.Ticks, pct(t))
		}
	}
	switch left := p.Of - p.At; {
	case p.Back > 0:
		d.Back = word("back-to-page", p.Back)
	case left <= 0:
		d.Left = word("last-page")
	case left == 1:
		d.Left = word("page-left", left)
	default:
		d.Left = word("pages-left", left)
	}
	draw := func() *Panel {
		html, ids := render("dock.html", d)
		return drawPanel(html, ids, fonts, w, dockHeight)
	}
	m := draw()
	// the engine does not clip text: a chapter title wider than its room is cut to the most letters that fit, then "…"
	fits := func() bool { return m.buttons["where-title-text"].Dx() <= m.buttons["where-title"].Dx() }
	if !fits() {
		title := []rune(p.Chapter)
		lo, hi := 0, len(title) // the most letters kept: lo fits, hi does not
		for hi-lo > 1 {
			mid := (lo + hi) / 2
			d.Chapter = strings.TrimSpace(string(title[:mid])) + "…"
			if m = draw(); fits() {
				lo = mid
			} else {
				hi = mid
			}
		}
		d.Chapter = strings.TrimSpace(string(title[:lo])) + "…"
		m = draw()
	}
	delete(m.buttons, "where-title")
	delete(m.buttons, "where-title-text")
	return atBottom(m, h)
}

// The dock's tabs, in their places left to right in every language: the id each is tapped by, its icon and its
// name's word. Listen's id is no-narration in a book with no narration.
var dockTabs = []struct{ Tab, ID, Icon, Word string }{
	{"progress", "dock-progress", "book-open", "navigation-tab"},
	{"contents", "contents", "list-bullets", "contents"},
	{"text", "text", "text-aa", "text"},
	{"listen", "read-aloud", "play", "listen"},
}

// DrawTabs draws the dock's tabs at the bottom of a screen h px high (templates/dock-tabs.html), tab (progress,
// contents, text or listen) shown inverted; Listen light, with the id no-narration, unless the book is narrated. Its
// buttons: dock-progress, contents, text, and read-aloud or no-narration.
func DrawTabs(tab string, narrated bool, fonts *blitz.Fonts, w, h int) *Panel {
	var ts []button
	for _, t := range dockTabs {
		b := button{ID: t.ID, Icon: t.Icon, Label: word(t.Word), On: t.Tab == tab}
		if t.Tab == "listen" && !narrated {
			b.ID, b.Off = "no-narration", true
		}
		ts = append(ts, b)
	}
	html, ids := render("dock-tabs.html", ts)
	m := drawPanel(html, ids, fonts, w, 400)
	// no line of drawPanel's: its own hairline, where the page's margin ends, is its top edge
	top := panelMarginPx - 8
	nh := m.img.Rect.Dy() - 4 - top
	img := image.NewGray(image.Rect(0, 0, w, nh))
	copy(img.Pix, m.img.Pix[top*m.img.Stride:])
	m.img = img
	for id, r := range m.buttons {
		m.buttons[id] = r.Sub(image.Pt(0, top))
	}
	m.y0 = h - nh
	return m
}

// Stack is the panel top over the panel bottom as one (a dock's tab over the tabs), where top is on the screen; their
// buttons together.
func Stack(top, bottom *Panel) *Panel {
	w, th := top.img.Rect.Dx(), top.img.Rect.Dy()
	img := image.NewGray(image.Rect(0, 0, w, th+bottom.img.Rect.Dy()))
	copy(img.Pix, top.img.Pix)
	copy(img.Pix[th*img.Stride:], bottom.img.Pix)
	m := &Panel{img: img, buttons: map[string]image.Rectangle{}, y0: top.y0}
	for id, r := range top.buttons {
		m.buttons[id] = r
	}
	for id, r := range bottom.buttons {
		m.buttons[id] = r.Add(image.Pt(0, th))
	}
	return m
}

// cleanEvery is how often the screen is cleaned (a full refresh with its flash) every n page turns, as the Light
// panel's steppers show it (0: never).
func cleanEvery(n int) string {
	if n <= 0 {
		return word("never")
	}
	if n == 1 {
		return word("every-page")
	}
	return word("every-pages", num(n))
}
