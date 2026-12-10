package ui

import (
	"fmt"
	"html/template"
	"strings"

	blitz "shamsainkengine"
)

// WordSense is the top of the highlight menu for one word chosen: the word as the dictionary has it, in the book's
// direction and language, and its first meaning in the dictionary's; or, with None, only a grey line saying why there
// is no meaning (the word, underlined just above, not repeated) (2026-12-07, the maintainer): NoneMissing, the language's dictionary hasn't
// it; NoneNoDictionary, there is no dictionary for its language.
type WordSense struct {
	Word, WordDir, WordLang string
	Sense, Dir, Lang        string
	None                    string
	Say                     bool // the word has its own sound (a SMIL cue for it alone): a speaker by it, a tap plays it (hl-say)
}

// WordSense.None's reasons.
const (
	NoneMissing      = "missing"
	NoneNoDictionary = "no-dictionary"
)

// note is the grey line of a WordSense with None, in the interface's words.
func (w *WordSense) note() string {
	switch w.None {
	case NoneMissing:
		return word("meaning-none")
	case NoneNoDictionary:
		return word("meaning-no-dictionary", langName(w.WordLang))
	}
	return ""
}

// A dictionary's article for the word chosen (reader/dict): the dictionary's name, the direction and language of its
// articles, the article's HTML as the dictionary wrote it.
type MeaningEntry struct {
	Dict      string
	Dir, Lang string
	Article   template.HTML
}

// Meaning is what DrawMeaning shows: the word as the dictionary has it, its direction and language (the book's), and
// what the language's dictionary has (one a language, 2026-12-07, the maintainer: SoheilDict's when it is there).
type Meaning struct {
	Word, WordDir, WordLang string
	Entry                   MeaningEntry
	More                    string // the Card's last row when the article is cut: "41 more meanings" (meaning-more)
	Page                    bool   // the whole article on a page of its own (NewMeaningPage), not the Card
}

// DrawMeaning draws a word's meaning (templates/meaning.html) w px wide, at most h px high: the Card. An article longer than h is cut after the last meaning that fits, and a button
// meaning-more under it says how many more there are and opens the whole article (NewMeaningPage).
func DrawMeaning(m Meaning, fonts *blitz.Fonts, w, h int) *Panel {
	m = m.prepared()
	art := m.Entry.Article
	n := senseCount(string(art))
	var ids []string
	for i := range n {
		ids = append(ids, fmt.Sprint("s", i+1))
	}
	// laid out on a page twice the Card's height, so its box is never split across pages (the engine finds an element
	// on its first page only, and a box split there looks whole), then measured against h
	html, _ := render("meaning.html", m)
	p := drawPanelIn(html, ids, "meaning", fonts, w, 2*h)
	fits := func(p *Panel) bool { return p.img.Rect.Dy() > 0 && p.img.Rect.Dy() <= h }
	if fits(p) || n < 2 {
		return p.without(n)
	}
	// cut: the meanings whose next starts above the room left for the More row (a line and its button's frame, about
	// three of the panel's lines), then one fewer until the Card with its More fits
	k := 1
	for i := 2; i <= n; i++ {
		if r, ok := p.buttons[fmt.Sprint("s", i)]; ok && r.Max.Y < h-3*panelFontPx {
			k = i - 1
		}
	}
	for ; ; k-- {
		c := m
		c.Entry.Article = template.HTML(cutSenses(string(art), k))
		c.More = word("meaning-more", num(n-k))
		html, _ := render("meaning.html", c)
		p = drawPanelIn(html, []string{"meaning-more"}, "meaning", fonts, w, 2*h)
		if fits(p) || k == 1 {
			return p.without(n)
		}
	}
}

// NewMeaningPage lays out a word's whole meaning as a list of its own under bar, the book's own: the time at the
// start, the word as its title in the middle, and × at the end closing this page back to the book (as the book's ×
// closes the book: × closes what is open; 2026-12-07, the maintainer: the title in the middle, as every bar's), then the dictionary's name and the article, paged when it is longer than the screen:
// turned as a book's page is (a tap at its side, a swipe), no pager (2026-12-07, the maintainer).
func NewMeaningPage(m Meaning, bar TopBar, fonts *blitz.Fonts, w, h int) *List {
	m = m.prepared()
	m.Page = true
	bar.Title, bar.Start, bar.Close, bar.Menu = m.Word, "", true, false
	html, _ := render("meaning.html", m)
	return NewList(DrawTopBar(bar, fonts, w), html, 0, -1, false, m.Entry.Dir == "rtl", fonts, w, h)
}

// prepared is m with its article's meanings numbered.
func (m Meaning) prepared() Meaning {
	m.Entry.Article = template.HTML(numbered(string(m.Entry.Article), m.Entry.Dir == "rtl"))
	return m
}

// without is p without the n meanings' places (s1 ...), found only to cut the Card: not buttons.
func (p *Panel) without(n int) *Panel {
	for i := range n {
		delete(p.buttons, fmt.Sprint("s", i+1))
	}
	return p
}

// senseCount is how many meanings (list items) a numbered article has.
func senseCount(html string) int { return strings.Count(html, "</li>") }

// cutSenses is a numbered article up to the end of its k-th meaning, its list closed, then its source if it names one
// (a dictionary's credit stays with what it wrote), its blocks closed.
func cutSenses(html string, k int) string {
	at := 0
	for range k {
		i := strings.Index(html[at:], "</li>")
		if i < 0 {
			return html
		}
		at += i + len("</li>")
	}
	cut := html[:at] + "</ol>"
	if i := strings.Index(html[at:], `<p class="source">`); i >= 0 {
		src := html[at+i:]
		if j := strings.Index(src, "</p>"); j >= 0 {
			cut += src[:j+len("</p>")]
		}
	}
	// the blocks the article opened before the cut closed (a right-to-left article's <div dir="rtl">): left open they
	// would take in what follows it, the Card's More, and its box would run to the page's end
	return cut + strings.Repeat("</div>", max(strings.Count(cut, "<div")-strings.Count(cut, "</div>"), 0))
}

// numbered writes each list item's number into an article's numbered lists (SoheilDict's senses, <ol class="senses">;
// any dictionary's <ol>), in Persian digits in a right-to-left article, each number with an id across the lists (s1,
// s2, ...): Blitz draws a persian list marker as boxes and
// has no counter(); meaning.html takes the lists' own markers off.
func numbered(html string, persian bool) string {
	var b strings.Builder
	total := 0 // every list's items, for their ids: s1, s2, ... (DrawMeaning's cut)
	for {
		i := strings.Index(html, "<ol")
		if i < 0 {
			b.WriteString(html)
			return b.String()
		}
		j := strings.Index(html[i:], "</ol>")
		if j < 0 {
			j = len(html) - i
		}
		b.WriteString(html[:i])
		list := html[i : i+j]
		n := 0
		for {
			k := strings.Index(list, "<li")
			if k < 0 {
				break
			}
			e := strings.Index(list[k:], ">")
			if e < 0 {
				break
			}
			n++
			total++
			b.WriteString(list[:k+e+1] + `<span class="n" id="s` + fmt.Sprint(total) + `">` + senseNumber(n, persian) + ".</span> ")
			list = list[k+e+1:]
		}
		b.WriteString(list)
		html = html[i+j:]
	}
}

// senseNumber is n in Latin or Persian digits.
func senseNumber(n int, persian bool) string {
	s := fmt.Sprint(n)
	if !persian {
		return s
	}
	return strings.Map(func(r rune) rune { return r - '0' + '۰' }, s)
}
