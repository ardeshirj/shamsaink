//go:build blitz

package main

import (
	"encoding/json"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"slices"
	"testing"

	blitz "shamsainkengine"
	"shamsainkreader/device"
	"shamsainkreader/ui"
)

// Two lines of words, the second right to left (its words' boxes from the right), two blocks.
var testWords = []blitz.Word{
	{Block: 0, Start: 0, End: 4, Box: image.Rect(60, 60, 160, 120)},
	{Block: 0, Start: 5, End: 9, Box: image.Rect(180, 60, 300, 120)},
	{Block: 1, Start: 0, End: 6, Box: image.Rect(900, 120, 1000, 180)},
	{Block: 1, Start: 7, End: 10, Box: image.Rect(700, 120, 880, 180)},
}

// A selection dragged backwards across both blocks, from the last word to the second, is one highlight from the second
// word to the last, one band a line; the end dragged past the one that stays, the two change places.
func TestSelection(t *testing.T) {
	ws, we := pos(testWords[3])
	s := &selection{doc: 2, from: ws, to: we, hl: -1, words: testWords, dragged: true, aStart: ws, aEnd: we}
	s.reach(testWords[1])
	if s.from != [2]int{0, 5} || s.to != [2]int{1, 10} {
		t.Fatalf("from %v to %v", s.from, s.to)
	}
	hl := highlight{Doc: 2, From: s.from, To: s.to}
	var in []int
	for i, w := range testWords {
		if hl.covers(2, w) != s.in(w) {
			t.Errorf("word %d: highlight %v, selection %v", i, hl.covers(2, w), s.in(w))
		}
		if hl.covers(2, w) {
			in = append(in, i)
		}
	}
	if len(in) != 3 || in[0] != 1 {
		t.Errorf("covered %v", in)
	}
	if hl.covers(1, testWords[2]) {
		t.Error("covers another document")
	}
	bs := ui.Bands(testWords, func(w blitz.Word) bool { return hl.covers(2, w) })
	if len(bs) != 2 || bs[0] != image.Rect(180, 60, 300, 120) || bs[1] != image.Rect(700, 120, 1000, 180) {
		t.Errorf("bands %v", bs)
	}
	// back past where it started: the word held first is now the last
	s.reach(testWords[0])
	if s.from != [2]int{0, 0} || s.to != [2]int{1, 10} {
		t.Errorf("past the start: from %v to %v", s.from, s.to)
	}
	if f, ok := s.first(); !ok || f != testWords[0] {
		t.Errorf("first %v %v", f, ok)
	}
}

// A highlight's end dragged: the start stays, its word's end found on the page; the start dragged past the end, the
// end's word is the one that stays. Brackets mark only the ends on the page shown, none while dragged.
func TestSelectionEnds(t *testing.T) {
	s := &selection{doc: 2, from: [2]int{0, 5}, to: [2]int{1, 6}, hl: 0, words: testWords}
	s.hold(true)
	if s.aStart != [2]int{0, 5} || s.aEnd != [2]int{0, 9} {
		t.Errorf("end dragged: stays %v-%v", s.aStart, s.aEnd)
	}
	s.hold(false)
	if s.aStart != [2]int{1, 0} || s.aEnd != [2]int{1, 6} {
		t.Errorf("start dragged: stays %v-%v", s.aStart, s.aEnd)
	}
	s.reach(testWords[3]) // the start dragged past the end
	if s.from != [2]int{1, 0} || s.to != [2]int{1, 10} {
		t.Errorf("start past the end: from %v to %v", s.from, s.to)
	}
	s.draw(false)
	if s.start.Empty() || s.end.Empty() || len(s.marks) != 6 || len(s.bars) != 0 {
		t.Errorf("still: start %v end %v, %d marks, %d bars", s.start, s.end, len(s.marks), len(s.bars))
	}
	// begun on the page before: no start bracket here
	s.from = [2]int{0, 0}
	s.words = testWords[2:]
	s.draw(false)
	if !s.start.Empty() || s.end.Empty() || len(s.marks) != 3 {
		t.Errorf("begun before: start %v end %v, %d marks", s.start, s.end, len(s.marks))
	}
	s.dragged = true
	s.draw(false)
	if len(s.marks) != 0 || len(s.bars) == 0 {
		t.Errorf("dragged: %d marks, %d bars", len(s.marks), len(s.bars))
	}
}

func TestWordAt(t *testing.T) {
	for _, c := range []struct{ x, y, want int }{
		{100, 90, 0}, {165, 90, 0}, {175, 90, 1}, {350, 90, -1}, {890, 150, 2}, {100, 150, -1}, {100, 300, -1},
	} {
		if got := wordAt(testWords, c.x, c.y); got != c.want {
			t.Errorf("(%d, %d): %d, want %d", c.x, c.y, got, c.want)
		}
	}
}

// A highlight made over others takes them in, a chain of them too (one reached only once the span grew); one beside
// it, in another document, or apart is kept; the text is read again only for the one that took others in.
func TestAddHighlight(t *testing.T) {
	h := &highlights{list: []highlight{
		{Doc: 1, From: [2]int{11, 0}, To: [2]int{11, 10}, Text: "a"},  // reached once the span takes in the next
		{Doc: 1, From: [2]int{11, 8}, To: [2]int{11, 25}, Text: "b"},  // overlaps the new one
		{Doc: 1, From: [2]int{12, 8}, To: [2]int{12, 12}, Text: "c"},  // after it, a space apart
		{Doc: 2, From: [2]int{11, 22}, To: [2]int{11, 26}, Text: "d"}, // another document
		{Doc: 1, From: [2]int{12, 0}, To: [2]int{12, 4}, Text: "e"},   // inside it, in its next block
	}}
	read := 0
	text := func(doc int, from, to [2]int) string { read++; return "new" }
	hl := h.add(highlight{Doc: 1, From: [2]int{11, 20}, To: [2]int{12, 6}}, text)
	if hl.From != [2]int{11, 0} || hl.To != [2]int{12, 6} || hl.Text != "new" || read != 1 {
		t.Errorf("kept %+v, text read %d times", hl, read)
	}
	var left []string
	for _, o := range h.list {
		left = append(left, o.Text)
	}
	if fmt.Sprint(left) != "[c d new]" {
		t.Errorf("left %v", left)
	}
	// saved overlapping before: tidied into one, the others' text not read
	h = &highlights{list: []highlight{{Doc: 1, From: [2]int{0, 0}, To: [2]int{0, 9}, Text: "x"},
		{Doc: 1, From: [2]int{0, 20}, To: [2]int{0, 29}, Text: "y"}, {Doc: 1, From: [2]int{0, 5}, To: [2]int{0, 7}, Text: "z"}}}
	read = 0
	if !h.tidy(text) || len(h.list) != 2 || h.list[1].From != [2]int{0, 0} || h.list[1].To != [2]int{0, 9} || read != 1 {
		t.Errorf("tidied %+v, text read %d times", h.list, read)
	}
}

func TestBadHighlights(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "highlights", "k.json")
	os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p, []byte("[{broken"), 0o644)
	h := loadHighlights(dir, "k")
	if len(h.list) != 0 {
		t.Errorf("list %v", h.list)
	}
	if b, err := os.ReadFile(p + ".bad"); err != nil || string(b) != "[{broken" {
		t.Errorf(".bad: %q, %v", b, err)
	}
	if _, err := os.Stat(p); err == nil {
		t.Error("bad file still in place")
	}
}

// A new edition: the highlights whose text is no longer where they were are set aside, added to those set aside
// before; the others stay.
func TestUnplace(t *testing.T) {
	dir := t.TempDir()
	h := loadHighlights(dir, "k")
	h.list = []highlight{{Doc: 0, From: [2]int{1, 0}, To: [2]int{1, 5}, Text: "still"},
		{Doc: 0, From: [2]int{2, 0}, To: [2]int{2, 4}, Text: "gone"}, {Doc: 9, Text: "no such document"}}
	text := func(doc int, from, to [2]int) string {
		if doc == 0 && from[0] == 1 {
			return "still"
		}
		return ""
	}
	os.MkdirAll(filepath.Join(dir, "highlights"), 0o755)
	os.WriteFile(filepath.Join(dir, "highlights", "k.unplaced.json"), []byte(`[{"text":"earlier"}]`), 0o644)
	if n := h.unplace(text); n != 2 || len(h.list) != 1 || h.list[0].Text != "still" {
		t.Fatalf("%d set aside, left %+v", n, h.list)
	}
	var aside []highlight
	b, _ := os.ReadFile(filepath.Join(dir, "highlights", "k.unplaced.json"))
	if json.Unmarshal(b, &aside); len(aside) != 3 || aside[0].Text != "earlier" || aside[2].Text != "no such document" {
		t.Errorf("set aside: %s", b)
	}
	if kept := loadHighlights(dir, "k"); len(kept.list) != 1 {
		t.Errorf("saved: %+v", kept.list)
	}
	if n := h.unplace(text); n != 0 {
		t.Errorf("again: %d", n)
	}
}

// A selection dragged onto the next page ends at the end of the sentence running onto it (or its paragraph), and one
// dragged back starts at the page's last sentence (2026-12-06), whatever order the line gives its words in; a page
// with no end in it is taken whole.
func TestSentenceEdge(t *testing.T) {
	// two blocks; block 0: «end of one. Then a second sentence? yes» block 1: «A new paragraph without end»
	words := [][3]any{{0, 0, "end"}, {0, 4, "of"}, {0, 7, "one."}, {0, 12, "Then"}, {0, 17, "a"}, {0, 19, "second"},
		{0, 26, "sentence?»"}, {0, 37, "yes"}, {1, 0, "A"}, {1, 2, "new"}, {1, 6, "paragraph"}, {1, 16, "without"}, {1, 24, "end"}}
	var page []blitz.Word
	text := map[[2]int]string{}
	for _, w := range words {
		b, s, x := w[0].(int), w[1].(int), w[2].(string)
		page = append(page, blitz.Word{Block: b, Start: s, End: s + len(x)})
		text[[2]int{b, s}] = x
	}
	slices.Reverse(page[3:8]) // a right-to-left line: its words in visual order
	of := func(w blitz.Word) string { return text[[2]int{w.Block, w.Start}] }
	if w := sentenceEdge(page, of, true); of(w) != "one." {
		t.Errorf("going on: %q, want one.", of(w))
	}
	if w := sentenceEdge(page, of, false); w.Block != 1 || w.Start != 0 {
		t.Errorf("going back: %q, want A (the last paragraph's start)", of(w))
	}
	// the sentence's end past the page's last word: none on the page, taken whole
	long := page[8:]
	if w := sentenceEdge(long, of, true); w.Start != 24 {
		t.Errorf("no end, going on: %q, want the page's last word", of(w))
	}
	if w := sentenceEdge(long, of, false); w.Start != 0 {
		t.Errorf("no end, going back: %q, want the page's first word", of(w))
	}
	// the page's first and last words in the text's order, the right-to-left line reversed: the edges a resting
	// finger turns the page from
	if f, l := textEnds(page); of(page[f]) != "end" || of(page[l]) != "end" || page[l].Block != 1 {
		t.Errorf("textEnds: %q, %q", of(page[f]), of(page[l]))
	}
	rtl := slices.Clone(page[3:8])
	if f, l := textEnds(rtl); of(rtl[f]) != "Then" || of(rtl[l]) != "yes" {
		t.Errorf("textEnds of a line: %q, %q", of(rtl[f]), of(rtl[l]))
	}
	for s, want := range map[string]bool{"one.": true, "چرا؟": true, "گفت.»": true, "so…": true, "(this)": false, "word": false, "a,": false} {
		if endsSentence(s) != want {
			t.Errorf("endsSentence(%q) = %v", s, !want)
		}
	}
}

// A drag step shows again only the bars that changed: a line's bar made longer (its old and new), a line added.
func TestChangedBars(t *testing.T) {
	a, b, c := image.Rect(0, 50, 100, 56), image.Rect(0, 110, 300, 116), image.Rect(0, 170, 80, 176)
	b2 := image.Rect(0, 110, 400, 116)
	got := changedBars([]image.Rectangle{a, b}, []image.Rectangle{a, b2, c})
	if len(got) != 3 || !slices.Contains(got, b) || !slices.Contains(got, b2) || !slices.Contains(got, c) {
		t.Errorf("changed %v", got)
	}
	if got := changedBars([]image.Rectangle{a, b}, []image.Rectangle{a, b}); len(got) != 0 {
		t.Errorf("nothing moved: %v", got)
	}
}

// While an end is dragged, the moves queued behind one are passed over to the newest; the lift after them is kept for
// next, never skipped. With nothing dragged, a move is handled as it comes.
func TestLatestMove(t *testing.T) {
	move := func(x int) device.Event {
		return device.Event{Gesture: device.Gesture{X: x, Y: 10, Hold: device.Dragged}}
	}
	lift := device.Event{Gesture: device.Gesture{X: 40, Y: 10}}
	ch := make(chan device.Event, 8)
	for _, e := range []device.Event{move(20), move(30), lift, move(50)} {
		ch <- e
	}
	s := &session{events: ch, sel: &selection{dragged: true}}
	if e := s.latest(move(10)); e != move(30) {
		t.Errorf("got %+v, want the move to 30", e)
	}
	if s.pending == nil || *s.pending != lift || len(ch) != 1 {
		t.Errorf("the lift should wait in pending, the move after it in the channel: %v, %d left", s.pending, len(ch))
	}
	s = &session{events: ch, sel: &selection{}}
	if e := s.latest(move(10)); e != move(10) || len(ch) != 1 {
		t.Errorf("nothing dragged: got %+v, %d left", e, len(ch))
	}
}
