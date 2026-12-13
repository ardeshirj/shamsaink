package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	blitz "shamsainkengine"
	"shamsainkreader/device"
	"shamsainkreader/files"
	"shamsainkreader/ui"
)

// A highlight: a span of one spine document's text, from the start of one word to the end of another, each as the
// engine gives it (its inline block in document order, its byte in that block's text), so it stays when the book is
// laid out again for other settings; its text, and when it was made.
type highlight struct {
	Doc  int       `json:"doc"`
	From [2]int    `json:"from"` // block, byte
	To   [2]int    `json:"to"`   // block, byte (the end of the last word)
	Text string    `json:"text"`
	Made time.Time `json:"made"`
}

// highlights are a book's, kept in DIR/highlights/KEY.json in the order made.
type highlights struct {
	path string
	list []highlight
}

func loadHighlights(dir, key string) *highlights {
	h := &highlights{path: filepath.Join(dir, "highlights", key+".json")}
	if b, err := os.ReadFile(h.path); err == nil {
		if err := json.Unmarshal(b, &h.list); err != nil {
			// kept for a person to look at; the next save would write over it
			h.list = nil
			os.Rename(h.path, h.path+".bad")
			fmt.Printf("highlights: %s does not parse (%v); kept as %s.bad\n", h.path, err, filepath.Base(h.path))
		}
	}
	return h
}

func (h *highlights) save() {
	b, _ := json.MarshalIndent(h.list, "", "  ")
	files.Write(h.path, append(b, '\n'))
}

// add keeps hl, taking in the highlights it overlaps (one span over them all), so no text is under two; its text is
// read by text when it has none or took any in. It returns hl as kept.
func (h *highlights) add(hl highlight, text func(doc int, from, to [2]int) string) highlight {
	took := false
	// again until none is left: a span made longer can reach one passed over
	for more := true; more; {
		more = false
		h.list = slices.DeleteFunc(h.list, func(o highlight) bool {
			if o.Doc != hl.Doc || !before(o.From, hl.To) || !before(hl.From, o.To) {
				return false
			}
			if before(o.From, hl.From) {
				hl.From = o.From
			}
			if before(hl.To, o.To) {
				hl.To = o.To
			}
			more, took = true, true
			return true
		})
	}
	if took || hl.Text == "" {
		hl.Text = text(hl.Doc, hl.From, hl.To)
	}
	h.list = append(h.list, hl)
	return hl
}

// unplace sets aside the highlights whose text is no longer where they were (kept for another edition of the book):
// added to DIR/highlights/ID.unplaced.json, not drawn (to be found again by their text: later). How many.
func (h *highlights) unplace(text func(doc int, from, to [2]int) string) int {
	var gone []highlight
	h.list = slices.DeleteFunc(h.list, func(hl highlight) bool {
		if text(hl.Doc, hl.From, hl.To) == hl.Text {
			return false
		}
		gone = append(gone, hl)
		return true
	})
	if len(gone) == 0 {
		return 0
	}
	p := strings.TrimSuffix(h.path, ".json") + ".unplaced.json"
	var kept []highlight
	if b, err := os.ReadFile(p); err == nil {
		json.Unmarshal(b, &kept)
	}
	b, _ := json.MarshalIndent(append(kept, gone...), "", "  ")
	files.Write(p, append(b, '\n'))
	h.save()
	return len(gone)
}

// tidy takes in the highlights kept overlapping before add did; true if any were.
func (h *highlights) tidy(text func(doc int, from, to [2]int) string) bool {
	old := h.list
	h.list = nil
	for _, hl := range old {
		h.add(hl, text)
	}
	return len(h.list) < len(old)
}

// before says whether (block, byte) a comes before b in the text.
func before(a, b [2]int) bool { return a[0] < b[0] || a[0] == b[0] && a[1] < b[1] }

// covers says whether word w of document doc is in the highlight.
func (hl highlight) covers(doc int, w blitz.Word) bool {
	return hl.Doc == doc && !before([2]int{w.Block, w.End}, hl.From) && before([2]int{w.Block, w.Start}, hl.To)
}

// at is the highlight word w of document doc is in, -1 if none.
func (h *highlights) at(doc int, w blitz.Word) int {
	return slices.IndexFunc(h.list, func(hl highlight) bool { return hl.covers(doc, w) })
}

func (h *highlights) in(doc int) bool {
	return slices.ContainsFunc(h.list, func(hl highlight) bool { return hl.Doc == doc })
}

// text is document doc's text from one (block, byte) to another.
func (r *reading) text(doc int, from, to [2]int) string {
	return r.book.Text(doc, from[0], from[1], to[0], to[1])
}

// wordAt is the word at (x, y) among words: the one under it, else the nearest on its line within reach of a
// finger; -1 if none.
func wordAt(words []blitz.Word, x, y int) int {
	const reach = 40 // px
	best, dist := -1, reach+1
	for i, w := range words {
		if y < w.Box.Min.Y || y >= w.Box.Max.Y {
			continue
		}
		d := max(w.Box.Min.X-x, x-w.Box.Max.X+1, 0)
		if d < dist {
			best, dist = i, d
		}
	}
	return best
}

// A selection: words chosen (a finger held on a word and dragged), or a highlight tapped. Its ends are places in its
// document's text, as a highlight's (from: its first word's start; to: its last word's end), so it can run on over the
// pages a dragged end turns to; a bracket marks each end on the page it is on, and a finger drags either.
type selection struct {
	doc      int
	from, to [2]int
	hl       int          // the highlight it is (-1: words chosen, not highlighted yet)
	words    []blitz.Word // the page shown's

	// while an end is dragged: the word the other end is at (its start and end), and the finger resting past the
	// page's text, above or below it (edge, the way: -1 back, 1 on), to turn the page after edgeRest
	dragged    bool
	byBracket  bool // the end dragged was taken by its bracket (not words being chosen by a first hold)
	byPress    bool // begun by a press (device.Pressed), not yet a hold or a drag: lifted, its word is chosen
	aStart     [2]int
	aEnd       [2]int
	edge       *time.Timer
	edgeDir    int
	turned     bool   // the page turned in this drag: the end stays where the turn put it until the finger is lifted
	turnedFrom [2]int // the page before the first page turned (doc, at), to log how far the selection ran

	bars       []image.Rectangle // drawn over the page: the underline (words chosen, or an end being dragged)
	marks      []image.Rectangle // drawn over the page: the brackets, while no end is dragged
	start, end image.Rectangle   // where a finger takes each bracket (empty: its end is on another page)
}

// edgeRest is how long a finger dragging an end rests past the page's text, above or below it, or on its first or last
// word, for the page to turn (Kindle's and Apple Books' way, 2026-12-03); edgeMin is how far from the screen's edge counts even on a page with
// no margin.
const (
	edgeRest = 600 * time.Millisecond
	edgeMin  = 40 // px
)

// pos is a word's start and end as places in the text.
func pos(w blitz.Word) (start, end [2]int) { return [2]int{w.Block, w.Start}, [2]int{w.Block, w.End} }

// in says whether word w of the page shown is selected.
func (sel *selection) in(w blitz.Word) bool {
	return !before([2]int{w.Block, w.End}, sel.from) && before([2]int{w.Block, w.Start}, sel.to)
}

// reach moves the dragged end to word w, the other end staying where it is: past it, the two change places.
func (sel *selection) reach(w blitz.Word) {
	ws, we := pos(w)
	if before(ws, sel.aStart) {
		sel.from, sel.to = ws, sel.aEnd
	} else {
		sel.from, sel.to = sel.aStart, we
	}
}

// hold sets the end that stays while the other is dragged: the first word's if the end is dragged, else the last's;
// its other edge found among the page's words (if not on this page, the end alone: it is reached again by turning
// back to it, where it is).
func (sel *selection) hold(endDragged bool) {
	if endDragged {
		sel.aStart, sel.aEnd = sel.from, sel.from
		for _, w := range sel.words {
			if ws, we := pos(w); ws == sel.from {
				sel.aEnd = we
			}
		}
	} else {
		sel.aStart, sel.aEnd = sel.to, sel.to
		for _, w := range sel.words {
			if ws, we := pos(w); we == sel.to {
				sel.aStart = ws
			}
		}
	}
}

// first is the selection's first word on the page shown, in the text's order (false if none).
func (sel *selection) first() (blitz.Word, bool) {
	var f blitz.Word
	ok := false
	for _, w := range sel.words {
		if sel.in(w) && (!ok || before([2]int{w.Block, w.Start}, [2]int{f.Block, f.Start})) {
			f, ok = w, true
		}
	}
	return f, ok
}

// draw works out what the selection puts over the page shown: the underline while words are chosen or an end
// dragged, else (a highlight) none; the brackets of the ends on this page while none is dragged.
func (sel *selection) draw(rtl bool) {
	bands := ui.Bands(sel.words, sel.in)
	sel.bars, sel.marks, sel.start, sel.end = nil, nil, image.Rectangle{}, image.Rectangle{}
	if sel.hl < 0 || sel.dragged {
		sel.bars = ui.Underlines(bands)
	}
	if sel.dragged {
		return
	}
	for _, w := range sel.words {
		ws, we := pos(w)
		if ws == sel.from {
			var ms []image.Rectangle
			ms, sel.start = ui.Bracket(w.Box, rtl, true)
			sel.marks = append(sel.marks, ms...)
		}
		if we == sel.to {
			var ms []image.Rectangle
			ms, sel.end = ui.Bracket(w.Box, rtl, false)
			sel.marks = append(sel.marks, ms...)
		}
	}
}

// area is what the selection covers on the page shown: its words, bars and brackets.
func (sel *selection) area() image.Rectangle {
	return union(ui.Bands(sel.words, sel.in)).Union(union(sel.bars)).Union(union(sel.marks))
}

func union(rs []image.Rectangle) image.Rectangle {
	var u image.Rectangle
	for _, r := range rs {
		u = u.Union(r)
	}
	return u
}

// tapped selects the highlight under a tap, if any (true): its brackets and its menu.
func (s *session) tapped(g device.Gesture) bool {
	r := s.r
	if !r.marks.in(r.doc) {
		return false
	}
	words := r.book.Words(r.page())
	i := wordAt(words, g.X, g.Y)
	if i < 0 {
		return false
	}
	h := r.marks.at(r.doc, words[i])
	if h < 0 {
		return false
	}
	fmt.Printf("tapped at %d,%d: highlight %d\n", g.X, g.Y, h+1)
	s.pick(h, words, words[i])
	return true
}

// pick selects highlight h, held or tapped on word w of the page's words.
func (s *session) pick(h int, words []blitz.Word, w blitz.Word) {
	hl := s.r.marks.list[h]
	s.sel = &selection{doc: hl.Doc, from: hl.From, to: hl.To, hl: h, words: words}
	s.from = w
	s.still(false)
}

// held handles a finger held: on a bracket, that end dragged; on a highlight, it selected (as a tap does); else the
// words from that one to the one under the finger are chosen, underlined. Moved while held, the end follows it, and
// rested past the page's text the page turns; lifted, the brackets and the menu by the words.
func (s *session) held(g device.Gesture) {
	r, sel := s.r, s.sel
	switch {
	case g.Hold == device.Held && sel != nil && !sel.dragged && s.mn != nil:
		// a bracket (the touch screen holds a finger at once on one: device.Grab), else nothing
		p := image.Pt(g.X, g.Y)
		endDragged := p.In(sel.end)
		if !endDragged && !p.In(sel.start) {
			break
		}
		old := s.mn.Rect().Union(sel.area())
		s.mn = nil
		sel.hold(endDragged)
		sel.dragged, sel.byBracket = true, true
		sel.draw(r.rtl)
		if sel.hl >= 0 { // its grey band off while dragged: A2 shows black and white only
			s.relayer()
		}
		s.refresh(old.Union(sel.area()), device.WfA2)
		fmt.Printf("bracket held: the %s of %s\n", map[bool]string{true: "end", false: "start"}[endDragged], sel.name())
	case s.mn != nil || s.nav != nil || s.sheet != nil:
	case g.Hold == device.Pressed:
		// a press (0.6 s, device.QuickHold): words begin to be chosen, underlined, so a drag can start; a highlight or
		// the margins wait for the hold (a tap on a highlight selects it in any case)
		words := r.book.Words(r.page())
		i := wordAt(words, g.X, g.Y)
		if i < 0 || r.marks.at(r.doc, words[i]) >= 0 {
			break
		}
		fmt.Printf("pressed at %d,%d: word %d\n", g.X, g.Y, i)
		ws, we := pos(words[i])
		s.sel = &selection{doc: r.doc, from: ws, to: we, hl: -1, words: words, dragged: true, aStart: ws, aEnd: we, byPress: true}
		s.sel.draw(r.rtl)
		s.refresh(s.sel.area(), device.WfA2)
	case g.Hold == device.Held && sel != nil && sel.dragged: // held still after a press: the words chosen go on
		sel.byPress = false
	case g.Hold == device.Held:
		words := r.book.Words(r.page())
		i := wordAt(words, g.X, g.Y)
		if i < 0 {
			fmt.Printf("held at %d,%d: no word\n", g.X, g.Y)
			break
		}
		// on the word, or reached from beside it (wordAt's reach): to tell holds in the margins from those on the text
		b := words[i].Box
		fmt.Printf("held at %d,%d: word %d at %d,%d-%d,%d, %d px from it\n", g.X, g.Y, i, b.Min.X, b.Min.Y, b.Max.X, b.Max.Y,
			max(b.Min.X-g.X, g.X-b.Max.X+1, 0))
		if h := r.marks.at(r.doc, words[i]); h >= 0 {
			s.pick(h, words, words[i])
			break
		}
		ws, we := pos(words[i])
		s.sel = &selection{doc: r.doc, from: ws, to: we, hl: -1, words: words, dragged: true, aStart: ws, aEnd: we}
		s.sel.draw(r.rtl)
		s.refresh(s.sel.area(), device.WfA2)
	case sel != nil && sel.dragged && sel.turned:
		// once the page has turned, the end stays at the sentence the turn took it to (the finger, still down, is
		// somewhere else on the new page); lifted, its bracket drags it on (2026-12-06, the maintainer)
		if g.Hold != device.Dragged {
			s.drop()
		}
	case sel != nil && sel.dragged:
		sel.byPress = false
		j := wordAt(sel.words, g.X, g.Y)
		if j >= 0 {
			from, to := sel.from, sel.to
			sel.reach(sel.words[j])
			if sel.from != from || sel.to != to {
				s.showSel()
			}
		}
		if g.Hold == device.Dragged {
			s.nearEdge(g, j)
			break
		}
		s.drop()
	}
}

// name is how the log names the selection.
func (sel *selection) name() string {
	if sel.hl >= 0 {
		return fmt.Sprintf("highlight %d", sel.hl+1)
	}
	return "the words chosen"
}

// nearEdge starts the wait to turn the page while the finger dragging an end rests past the page's text (below it: on;
// above it: back) or on the page's last or first word in the text's order (the end of its last sentence, the start of
// its first; 2026-12-06, the maintainer: where a reader reaching the page's end puts the finger), and stops it once
// the finger leaves. j is the word under the finger (-1: none); the word the other end holds to is no edge, so a
// first or last word alone can still be chosen.
func (s *session) nearEdge(g device.Gesture, j int) {
	sel := s.sel
	top, bottom := s.scr.H, 0
	for _, w := range sel.words {
		top, bottom = min(top, w.Box.Min.Y), max(bottom, w.Box.Max.Y)
	}
	first, last := textEnds(sel.words)
	on := func(i int) bool {
		if j < 0 || i < 0 || sel.words[j].Block != sel.words[i].Block || sel.words[j].Start != sel.words[i].Start {
			return false
		}
		ws, _ := pos(sel.words[i])
		return ws != sel.aStart
	}
	dir := 0
	switch {
	case g.Y < max(top, edgeMin) || on(first):
		dir = -1
	case g.Y >= min(bottom, s.scr.H-edgeMin) || on(last):
		dir = 1
	}
	if dir == sel.edgeDir {
		return
	}
	sel.edgeDir = dir
	if sel.edge != nil {
		sel.edge.Stop()
		sel.edge = nil
	}
	if dir != 0 {
		sel.edge = time.NewTimer(edgeRest)
	}
}

// textEnds are the indexes of the page's first and last words in the text's order (a line's words are in visual
// order), -1 if it has none.
func textEnds(words []blitz.Word) (first, last int) {
	first, last = -1, -1
	for i, w := range words {
		p := [2]int{w.Block, w.Start}
		if first < 0 || before(p, [2]int{words[first].Block, words[first].Start}) {
			first = i
		}
		if last < 0 || before([2]int{words[last].Block, words[last].Start}, p) {
			last = i
		}
	}
	return first, last
}

// edgeTurn turns the page the finger dragging an end rested by, the end taken to the end of the sentence running onto
// it going on, to the start of its last sentence going back (sentenceEdge; 2026-12-06, the maintainer: not the whole
// page); a selection stays in its document: at its first or last page nothing turns. One page a drag: the end then
// stays there until the finger is lifted, and its bracket drags it on (a finger left at the edge turned page after
// page, each shown half a second; 2026-12-06 on the Kindle).
func (s *session) edgeTurn() {
	r, sel := s.r, s.sel
	sel.edge = nil
	d, a := r.doc, r.at
	turned := false
	if sel.edgeDir > 0 {
		turned = r.next()
	} else {
		turned = r.prev()
	}
	if !turned || r.doc != sel.doc {
		r.doc, r.at = d, a
		fmt.Printf("selection: no page to turn to in document %d\n", sel.doc)
		return
	}
	t := time.Now()
	sel.words = r.book.Words(r.page())
	if len(sel.words) > 0 {
		sel.reach(sentenceEdge(sel.words, func(w blitz.Word) string {
			return r.text(sel.doc, [2]int{w.Block, w.Start}, [2]int{w.Block, w.End})
		}, sel.edgeDir > 0))
	}
	sel.turned = true
	sel.draw(r.rtl)
	s.show()
	fmt.Printf("selection: turned to document %d page %d, %.0f ms\n", r.doc, r.at, ms(t))
}

// sentenceEnds are what ends a sentence, Farsi's and Latin scripts', once the quotes and brackets closing it are set
// aside.
const (
	sentenceEnds = ".!?؟…"
	sentenceTail = "»\"'”’)]）"
)

// endsSentence says whether a word's text ends a sentence.
func endsSentence(text string) bool {
	t := strings.TrimRight(strings.TrimSpace(text), sentenceTail)
	r, _ := utf8.DecodeLastRuneInString(t)
	return t != "" && strings.ContainsRune(sentenceEnds, r)
}

// sentenceEdge is where a selection's end goes on a page just turned to (edgeTurn): going on (forward), the first
// word that ends a sentence or its paragraph (the last of its block on the page); going back, the first word of the
// page's last sentence or paragraph. A page with none: its last word going on, its first going back (a sentence
// longer than the page). text is a word's text.
func sentenceEdge(page []blitz.Word, text func(blitz.Word) string, forward bool) blitz.Word {
	ws := slices.Clone(page) // a line's words are in visual order: in the text's order here
	slices.SortFunc(ws, func(a, b blitz.Word) int {
		return cmp.Or(cmp.Compare(a.Block, b.Block), cmp.Compare(a.Start, b.Start))
	})
	ends := func(i int) bool { // word i ends a sentence or its paragraph (a word after it on the page in another block)
		return i+1 < len(ws) && ws[i+1].Block != ws[i].Block || endsSentence(text(ws[i]))
	}
	if forward {
		for i := range ws {
			if ends(i) {
				return ws[i]
			}
		}
		return ws[len(ws)-1]
	}
	for i := len(ws) - 1; i > 0; i-- {
		if ends(i - 1) {
			return ws[i]
		}
	}
	return ws[0]
}

// edgeC is the channel of the wait to turn the page while an end is dragged, nil if none.
func (s *session) edgeC() <-chan time.Time {
	if s.sel == nil || s.sel.edge == nil {
		return nil
	}
	return s.sel.edge.C
}

// drop ends a drag where the finger was lifted: a highlight changed is kept as it now is; the brackets and the menu by
// the words.
func (s *session) drop() {
	r, sel := s.r, s.sel
	if sel.edge != nil {
		sel.edge.Stop()
		sel.edge = nil
	}
	sel.edgeDir, sel.turned = 0, false
	if sel.hl >= 0 {
		old := r.marks.list[sel.hl]
		if old.From != sel.from || old.To != sel.to {
			r.marks.list = slices.Delete(r.marks.list, sel.hl, sel.hl+1)
			hl := r.marks.add(highlight{Doc: sel.doc, From: sel.from, To: sel.to, Made: old.Made}, r.text)
			r.marks.save()
			sel.hl, sel.from, sel.to = len(r.marks.list)-1, hl.From, hl.To
			fmt.Printf("highlight %d changed: %d bytes\n", sel.hl+1, len(hl.Text))
		}
	}
	if f, ok := sel.first(); ok {
		s.from = f
	}
	s.still(sel.byBracket)
	sel.byBracket = false
}

// still shows the selection with no end dragged: its brackets, a highlight's band, and the menu by its words; clean
// after a drag, the whole screen drawn again with a flash (GC16), as a cleaning page turn: the underline moved word by
// word with A2, which leaves ghosts behind (the maintainer, 2026-12-03, on the Kobo).
func (s *session) still(clean bool) {
	sel := s.sel
	old := sel.area()
	sel.dragged = false
	sel.draw(s.r.rtl)
	s.relayer()
	// the menu under the words and the brackets' reach, so a tap on it is never taken for a bracket
	box := sel.area().Union(sel.start).Union(sel.end)
	s.meaning = nil
	var ws *ui.WordSense
	if sel.hl < 0 {
		s.meaning, ws = s.lookUp()
	}
	s.sayCue = -1
	if ws != nil && s.narrated { // one word chosen in a narrated book: a speaker by it when it has a cue of its own
		if s.sayCue = s.wordCue(s.from); s.sayCue >= 0 {
			ws.Say = true
		}
	}
	s.mn = ui.DrawHighlightMenu(sel.hl >= 0, s.narrated, ws, s.rd.fonts, s.scr.W)
	s.mn.Hang(box, 0, s.scr.H)
	s.mn.Centre(box, s.scr.W)
	if clean {
		s.turns = 0 // the screen is clean: "Clean every" counts again from here
		s.showPage(device.WfGC16, true)
		fmt.Println("selection: the screen cleaned after the drag")
	} else {
		s.refresh(old.Union(sel.area()).Union(s.mn.Rect()), device.WfREAGL)
	}
	if s.sayCue >= 0 && ws != nil && ws.Say { // the speaker's place, for a test that taps it (devtest's tap-menu hl-say)
		b := s.mn.Box("hl-say")
		c := b.Min.Add(b.Max).Div(2)
		fmt.Printf("word sound: %s, its speaker at %d,%d\n", s.narration[s.sayCue].id, c.X, c.Y)
	}
	r := s.mn.Rect() // where it is, for a test that taps its entries by name (devtest scenario)
	fmt.Printf("highlight menu: %s at %d,%d\n", map[bool]string{true: "a highlight", false: "words chosen"}[sel.hl >= 0], r.Min.X, r.Min.Y)
	at := func(g image.Rectangle) string {
		if g.Empty() {
			return "another page"
		}
		c := g.Min.Add(g.Max).Div(2)
		return fmt.Sprintf("%d,%d", c.X, c.Y)
	}
	fmt.Printf("brackets: the start at %s, the end at %s\n", at(sel.start), at(sel.end))
}

// liftPress chooses the word a press underlined, the finger lifted still before the hold: the underline says the word
// is taken, so lifting keeps it, the menu by it, as after a hold (2026-12-07, the maintainer: the page turned instead,
// a tap). Only a press on a word underlines it; one in the margins or on a highlight is still a tap. False if no press
// was lifted.
func (s *session) liftPress() bool {
	if s.sel == nil || !s.sel.byPress {
		return false
	}
	s.sel.byPress = false
	fmt.Println("pressed, then lifted: the word chosen")
	s.drop()
	return true
}

// grabs tells the touch screen where the brackets shown are, so a finger on one is held at once to drag it; and whether
// a press starts choosing words (device.QuickHold): only on the page with nothing over it.
func (s *session) grabs() {
	device.QuickHold(s.sel == nil && s.mn == nil && s.nav == nil && s.sheet == nil && s.cv == nil && s.mp == nil && s.list == nil && s.nar == nil)
	var rs []image.Rectangle
	if sel := s.sel; sel != nil && !sel.dragged && s.mn != nil {
		for _, g := range []image.Rectangle{sel.start, sel.end} {
			if !g.Empty() {
				rs = append(rs, g)
			}
		}
	}
	device.Grab(rs)
}

// closeMark closes the highlight's menu and the selection (its bars and brackets rubbed out).
func (s *session) closeMark() {
	rect := s.mn.Rect()
	if s.sel != nil {
		rect = rect.Union(s.sel.area())
	}
	if s.sel == nil { // a book's note in place (booknote.go)
		fmt.Println("note: closed")
	}
	s.mn, s.sel, s.meaning = nil, nil, nil
	s.refresh(rect, device.WfREAGL)
}

// mark makes a highlight of the words chosen.
func (s *session) mark() {
	r, sel := s.r, s.sel
	t := time.Now()
	hl := r.marks.add(highlight{Doc: sel.doc, From: sel.from, To: sel.to, Made: time.Now()}, r.text)
	r.marks.save()
	// its bands (and any it took in) over the page, the bars, brackets and menu gone
	rect := s.mn.Rect().Union(sel.area())
	s.mn, s.sel = nil, nil
	s.relayer()
	bs := ui.Bands(sel.words, func(w blitz.Word) bool { return hl.covers(r.doc, w) })
	s.refresh(rect.Union(union(bs)), device.WfREAGL)
	fmt.Printf("highlight %d made: %d lines, %d bytes, %.0f ms\n", len(r.marks.list), len(bs), len(hl.Text), ms(t))
}

// showSel underlines the selection's words (with A2, as the narration's), only the bars that changed shown again: a
// drag step changes a line's bar or a few, and showing the whole selection again made a long one slow to follow.
func (s *session) showSel() {
	sel := s.sel
	old := sel.bars
	sel.draw(s.r.rtl)
	s.refresh(union(changedBars(old, sel.bars)), device.WfA2)
}

// changedBars are the underline's bars that differ between two drawings of it, a line's old and new bar both: what a
// drag step has to show again.
func changedBars(old, cur []image.Rectangle) []image.Rectangle {
	var out []image.Rectangle
	for _, b := range old {
		if !slices.Contains(cur, b) {
			out = append(out, b)
		}
	}
	for _, b := range cur {
		if !slices.Contains(old, b) {
			out = append(out, b)
		}
	}
	return out
}
