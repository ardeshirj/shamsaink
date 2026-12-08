package main

import (
	"fmt"
	"html/template"
	"strings"
	"time"
	"unicode"

	"shamsainkreader/device"
	"shamsainkreader/dict"
	"shamsainkreader/ui"
)

// A word's meaning (2026-12-07): one word chosen (a finger held on it and lifted, not dragged) that a dictionary for
// the book's language has (reader/dict; same language only, for now) puts the word and its first meaning at the top of
// the highlight menu, and Meaning, which puts the whole of it in the menu's place (ui.DrawMeaning). The word's language
// is the book's for now; an element's own lang later (docs/ROADMAP.md).

// lookUp looks the selection up when it is one word: what the dictionaries have, and the menu's line; nil, nil for
// words. A word not found, or with no dictionary for its language, has no Meaning and a line saying why (2026-12-07,
// the maintainer: the menu as for words said nothing of it).
func (s *session) lookUp() (*ui.Meaning, *ui.WordSense) {
	r, sel := s.r, s.sel
	text := strings.TrimSpace(r.text(sel.doc, sel.from, sel.to))
	if text == "" || strings.ContainsFunc(text, unicode.IsSpace) {
		return nil, nil
	}
	wordDir := "ltr"
	if writtenRTL(r.lang) {
		wordDir = "rtl"
	}
	none := func(why string) *ui.WordSense {
		shown := strings.TrimFunc(text, func(c rune) bool { return unicode.IsPunct(c) || unicode.IsSymbol(c) })
		if shown == "" {
			shown = text
		}
		return &ui.WordSense{Word: shown, WordDir: wordDir, WordLang: r.lang, None: why}
	}
	if !s.rd.dicts.Has(r.lang) {
		fmt.Printf("meaning: no dictionary for %s\n", r.lang)
		return nil, none(ui.NoneNoDictionary)
	}
	t := time.Now()
	found := s.rd.dicts.Look(text, r.lang)
	if len(found) == 0 {
		fmt.Printf("meaning: none for a word of %d bytes (%.0f ms)\n", len(text), ms(t))
		return nil, none(ui.NoneMissing)
	}
	d := found[0] // one dictionary a language (dict.Shelf.Look)
	dir := "ltr"
	if writtenRTL(d.To) {
		dir = "rtl"
	}
	e := ui.MeaningEntry{Dict: d.Dict, Dir: dir, Lang: d.To, Article: template.HTML(strings.Join(d.Articles, "\n"))}
	m := &ui.Meaning{Word: d.Form, WordDir: wordDir, WordLang: r.lang, Entry: e}
	ws := &ui.WordSense{Word: m.Word, WordDir: wordDir, WordLang: r.lang,
		Sense: dict.FirstSense(string(e.Article), 120), Dir: e.Dir, Lang: e.Lang}
	fmt.Printf("meaning: found %s in %s (%.0f ms)\n", d.Level, d.Dict, ms(t))
	return m, ws
}

// showMeaning puts the word's meaning in the menu's place, by the word as the menu was: at most half the screen.
func (s *session) showMeaning() {
	sel := s.sel
	old := s.mn.Rect()
	box := sel.area().Union(sel.start).Union(sel.end)
	s.mn = ui.DrawMeaning(*s.meaning, s.rd.fonts, s.scr.W, s.scr.H/2)
	s.mn.Hang(box, 0, s.scr.H)
	s.mn.Centre(box, s.scr.W)
	s.refresh(old.Union(s.mn.Rect()), device.WfREAGL)
	r := s.mn.Rect()
	fmt.Printf("meaning: shown at %d,%d\n", r.Min.X, r.Min.Y)
}

// openMeaningPage opens the word's whole meaning on a page of its own, from the Card's More: under the book's bar, the
// word its title, × closing it back to the book's page.
func (s *session) openMeaningPage() {
	t := time.Now()
	s.mn = nil
	s.drawMeaningPage(0)
	s.showPage(device.WfREAGL, false)
	fmt.Printf("meaning: the whole article, %d pages, in %.0f ms\n", s.mp.Pages(), ms(t))
}

// drawMeaningPage lays the meaning's page out, at its page n.
func (s *session) drawMeaningPage(n int) {
	if s.mp != nil {
		s.mp.Close()
	}
	bar := ui.TopBar{Time: shownNow().Format("03:04"), TimeLang: s.dockLang(), Battery: s.dev.Battery(), Charging: s.dev.Charging(), Full: s.dev.Full()}
	s.mp = ui.NewMeaningPage(*s.meaning, bar, s.rd.fonts, s.scr.W, s.scr.H)
	s.mp.SetPage(min(n, s.mp.Pages()-1))
}

// inMeaningPage handles a touch on the meaning's page: × closes it back to the book's page (the word no longer chosen);
// a swipe, or a tap elsewhere (back by the article's start edge, forward on the
// rest, as a book's page), turns its pages. The bar's light and battery do nothing here yet.
func (s *session) inMeaningPage(g device.Gesture) {
	mp := s.mp
	rtl := s.meaning.Entry.Dir == "rtl"
	if g.Hold != device.NotHeld {
		return
	}
	if !g.Swipe {
		switch id := mp.HeadAt(g.X, g.Y); {
		case id == "topbar-close":
			s.closeMeaningPage()
			return
		case id != "":
			return
		}
	}
	var forward bool
	switch {
	case g.Swipe && abs(g.DY) > abs(g.DX):
		forward = g.DY < 0
	case g.Swipe:
		forward = (g.DX < 0) != rtl
	case rtl:
		forward = g.X < s.scr.W-s.scr.W/4
	default:
		forward = g.X >= s.scr.W/4
	}
	if n := mp.Page() + map[bool]int{true: 1, false: -1}[forward]; n >= 0 && n < mp.Pages() {
		mp.SetPage(n)
		s.showPage(device.WfREAGL, false)
		fmt.Printf("meaning: page %d of %d\n", n+1, mp.Pages())
	}
}

// closeMeaningPage closes the meaning's page, back to the book's page as it was, the word no longer chosen.
func (s *session) closeMeaningPage() {
	s.mp.Close()
	s.mp, s.mn, s.sel, s.meaning = nil, nil, nil, nil
	s.showPage(device.WfREAGL, false)
	fmt.Println("meaning: closed, back to the page")
}
