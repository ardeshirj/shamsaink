package main

import (
	"image"
	"math"
	"testing"
	"time"
)

// listenCues are ten words of one second each, the first six in document 0, the rest in document 1.
func listenCues() []cue {
	cs := make([]cue, 10)
	for i := range cs {
		cs[i] = cue{doc: i / 6, begin: float64(i), end: float64(i + 1)}
	}
	return cs
}

func TestCueBy(t *testing.T) {
	cs := listenCues()
	for _, c := range []struct {
		i    int
		d    float64
		want int
	}{
		{3, 0, 3},
		{3, 2, 5},    // two words on
		{3, 2.5, 5},  // half way through the word after: still that word
		{3, -2, 1},   // two words back
		{3, -0.5, 2}, // back into the word before
		{3, -15, 0},  // past the start: the first word
		{3, 15, 9},   // past the end: the last word
		{8, 1, 9},    // across a chapter's end: it goes on into the next
		{-4, 1, 1},   // a word before the first counts from the first
		{40, -1, 8},  // a word past the last counts from the last
	} {
		if got := cueBy(cs, c.i, c.d); got != c.want {
			t.Errorf("cueBy(%d, %g) = %d, want %d", c.i, c.d, got, c.want)
		}
	}
	if got := cueBy(nil, 3, 5); got != 0 {
		t.Errorf("cueBy with no words = %d, want 0", got)
	}
}

func TestLeftAndShareOfDoc(t *testing.T) {
	cs := listenCues()
	for _, c := range []struct {
		i           int
		left, share float64
	}{
		{0, 6, 0},
		{3, 3, 0.5},
		{5, 1, 5.0 / 6},
		{6, 4, 0}, // the next chapter's first word
		{9, 1, 0.75},
		{10, 0, 0}, // past the last word
	} {
		if got := leftInDoc(cs, c.i); got != c.left {
			t.Errorf("leftInDoc(%d) = %g, want %g", c.i, got, c.left)
		}
		if got := shareOfDoc(cs, c.i); math.Abs(got-c.share) > 1e-9 {
			t.Errorf("shareOfDoc(%d) = %g, want %g", c.i, got, c.share)
		}
	}
}

func TestStopAfter(t *testing.T) {
	now := time.Date(2026, 12, 12, 22, 0, 0, 0, time.UTC)
	cs := listenCues()
	var off stopAfter
	if off.on() || off.due(now, cs, 3) {
		t.Error("Stop after off: on, or due")
	}
	a := stopIn(now, 30*time.Minute)
	if !a.on() || a.due(now.Add(29*time.Minute), cs, 3) || !a.due(now.Add(30*time.Minute), cs, 3) {
		t.Error("30 min: not due at 29 min, due at 30")
	}
	if m := a.minutesLeft(now.Add(5*time.Minute + time.Second)); m != 25 {
		t.Errorf("minutes left after 5 min 1 s: %d, want 25 (rounded up)", m)
	}
	e := stopAtChapterEnd(cs, 3) // document 0: words 0-5
	if !e.on() || e.due(now, cs, 5) || !e.due(now, cs, 6) {
		t.Error("End of chapter: not due in the chapter's last word, due at the next chapter's first")
	}
	if e.minutesLeft(now) != 0 {
		t.Error("End of chapter: minutes left, want none")
	}
}

func TestCueAtShare(t *testing.T) {
	cs := listenCues() // document 0: words 0-5, 6 s
	for _, c := range []struct {
		i     int
		share float64
		want  int
	}{{3, 0, 0}, {3, 0.5, 3}, {3, 0.99, 5}, {3, 1, 5}, {7, 0.5, 8}, {3, -1, 0}} {
		if got := cueAtShare(cs, c.i, c.share); got != c.want {
			t.Errorf("cueAtShare(%d, %g) = %d, want %d", c.i, c.share, got, c.want)
		}
	}
}

func TestChapterFrom(t *testing.T) {
	cs := listenCues() // document 0: words 0-5; document 1: words 6-9; a second each
	for _, c := range []struct {
		i       int
		forward bool
		want    int
	}{
		{2, true, 6},  // the next chapter's first word
		{8, true, 8},  // the last chapter: stays
		{4, false, 0}, // 4 s into the chapter: its start
		{7, false, 0}, // 1 s into the chapter: the one before
		{9, false, 6}, // 3 s in: its own start
		{1, false, 0}, // the first chapter: its start
	} {
		if got := chapterFrom(cs, c.i, c.forward); got != c.want {
			t.Errorf("chapterFrom(%d, %v) = %d, want %d", c.i, c.forward, got, c.want)
		}
	}
}

func TestChanged(t *testing.T) {
	a, b := image.NewRGBA(image.Rect(0, 0, 10, 10)), image.NewRGBA(image.Rect(0, 0, 10, 10))
	if r := changed(a, b); !r.Empty() {
		t.Errorf("the same: %v, want empty", r)
	}
	b.Pix[(3*10+2)*4] = 9   // (2, 3)
	b.Pix[(5*10+6)*4+1] = 9 // (6, 5)
	if r := changed(a, b); r != image.Rect(2, 3, 7, 6) {
		t.Errorf("changed = %v, want (2,3)-(7,6)", r)
	}
}
