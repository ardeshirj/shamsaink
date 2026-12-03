package main

import (
	"testing"
	"time"

	"shamsainkreader/library"
)

// Whose cover is the sleep screen (2026-12-02): none on Custom; on Cover the book's, its picture unless it has none or
// its cover is set to Words (then its cover of words, 2026-12-03, in its own direction); in the library the book read
// last, none when no book was opened.
func TestSleepOf(t *testing.T) {
	set := &settings{}
	pic := library.Book{ID: "id", Hash: "h", Title: "A Title", Author: "An Author", Cover: "cover.jpg"}
	if sb := sleepOf(set, pic); sb != nil {
		t.Errorf("Custom: %+v, want none", sb)
	}
	set.SleepCover = true
	if sb := sleepOf(set, pic); sb == nil || sb.hash != "h" || sb.words || sb.book.Dir != "ltr" {
		t.Errorf("Cover: %+v, want the book's picture", sb)
	}
	if sb := sleepOf(set, library.Book{ID: "n", Hash: "n", Title: "سفر به ماه"}); sb == nil || !sb.words || sb.book.Dir != "rtl" {
		t.Errorf("Cover, a Farsi book with no picture: %+v, want its words, right to left", sb)
	}
	set.Cover = map[string]string{"id": "words"}
	if sb := sleepOf(set, pic); sb == nil || !sb.words || sb.book.Title != "A Title" {
		t.Errorf("Cover, the book's cover set to Words: %+v, want its words", sb)
	}
	now := time.Now()
	items := []library.Item{
		{Book: library.Book{ID: "a"}, Opened: true, When: now.Add(-time.Hour)},
		{Book: library.Book{ID: "b"}, Opened: true, When: now},
		{Book: library.Book{ID: "c"}},
	}
	if last := lastRead(items); last == nil || last.ID != "b" {
		t.Errorf("last read %v, want b", last)
	}
	if last := lastRead(items[2:]); last != nil {
		t.Errorf("none opened: %v, want none", last.ID)
	}
}

// A sleep while the book's cover picture is being made waits for it (2026-12-03: 2.4 s on the Kindle), not for another
// book's, and not once it is made.
func TestCoverMakingWait(t *testing.T) {
	var m coverMaking
	if w := m.waitFor("h"); w != 0 {
		t.Errorf("none being made: waited %v", w)
	}
	done := make(chan struct{})
	m.hash, m.done = "h", done
	if w := m.waitFor("other"); w != 0 {
		t.Errorf("another book's being made: waited %v", w)
	}
	go func() { time.Sleep(50 * time.Millisecond); close(done) }()
	if w := m.waitFor("h"); w < 40*time.Millisecond {
		t.Errorf("its own being made: waited %v, want until it is made", w)
	}
	if w := m.waitFor("h"); w != 0 {
		t.Errorf("made already: waited %v", w)
	}
}
