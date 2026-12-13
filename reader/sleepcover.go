package main

import (
	"fmt"
	"image"
	"sync"
	"time"

	"shamsainkreader/library"
	"shamsainkreader/ui"
)

// The sleep screen of a book's cover (2026-12-02; principles.yaml, "The cover sleeps whole"): with Settings' Sleep
// screen on Cover, the device sleeps behind the open book's cover, in the library the last book read's. Its cover
// picture is made to the screen's size once, in the background when the book opens (library.MakeSleepCover, kept in
// DIR/cache), so going to sleep only reads it (or waits for it, while it is being made). A book with no cover picture,
// its cover set to Words, or one that could not be made: its cover of words, as the library shows it
// (ui.DrawSleepWords, 2026-12-03), drawn at sleep. On Custom: the sleep screens of the sleep folder, as before.

// sleepBook is the book whose cover is the sleep screen: its hash (its cover picture, kept by it), whether it shows
// its cover of words (no cover picture, or its cover set to Words), and its words as the library shows them.
type sleepBook struct {
	hash  string
	words bool
	book  ui.SleepBook
}

// sleepOf is the sleep screen's book for b, nil when the sleep screen is on Custom (the sleep folder's screens).
func sleepOf(set *settings, b library.Book) *sleepBook {
	if !set.SleepCover {
		return nil
	}
	return &sleepBook{hash: b.Hash, words: b.Cover == "" || set.Cover[b.ID] == "words", book: shownBook(b)}
}

// shownBook is b's cover of words as the library's tile has it: its title and author, in its own direction.
func shownBook(b library.Book) ui.SleepBook {
	dir := "ltr"
	if writtenRTL(library.Lang(b)) {
		dir = "rtl"
	}
	return ui.SleepBook{Title: b.Title, Author: b.Author, Dir: dir}
}

// lastRead is the book read last of items (the latest place kept), nil when none was opened.
func lastRead(items []library.Item) *library.Item {
	var last *library.Item
	for i, it := range items {
		if it.Opened && (last == nil || it.When.After(last.When)) {
			last = &items[i]
		}
	}
	return last
}

// coverMaking is the sleep screen's cover picture being made, by its book's hash: done is closed once it is made, or
// failed (2026-12-03: made in 2.4 s on the Kindle, 0.8 s on the Kobo, a sleep that soon waits for it rather than
// showing the cover of words).
type coverMaking struct {
	mu   sync.Mutex
	hash string
	done chan struct{}
}

// waitFor waits until the cover of hash being made is done, and says how long it waited (0: none being made).
func (m *coverMaking) waitFor(hash string) time.Duration {
	m.mu.Lock()
	done := m.done
	if m.hash != hash {
		done = nil
	}
	m.mu.Unlock()
	if done == nil {
		return 0
	}
	select {
	case <-done: // made already
		return 0
	default:
	}
	t := time.Now()
	select {
	case <-done:
	case <-time.After(10 * time.Second): // never longer than this, whatever happens to the making
	}
	return max(time.Since(t), time.Nanosecond)
}

// makeSleepCover makes the sleep screen's cover picture of the EPUB file for the screen, in the background (the book is
// shown already), unless it is kept or the book shows its cover of words.
func (rd *reader) makeSleepCover(file string, sb *sleepBook) {
	if sb == nil || sb.words {
		return
	}
	done := make(chan struct{})
	rd.making.mu.Lock()
	rd.making.hash, rd.making.done = sb.hash, done
	rd.making.mu.Unlock()
	go func() {
		defer close(done)
		t := time.Now()
		var made bool
		err := safely("sleep cover", func() (err error) {
			made, err = library.MakeSleepCover(rd.dir, file, sb.hash, rd.dev.Screen.W, rd.dev.Screen.H)
			return err
		})
		switch {
		case err != nil:
			fmt.Println("sleep cover:", err)
		case made:
			fmt.Printf("sleep cover: made in %.0f ms\n", ms(t))
		}
	}()
}

// sleepCover is the sleep screen of sb's cover: its picture as kept, on the page's colour, waited for while it is being
// made (the page stays on the screen meanwhile); its cover of words when it has none, or none could be made (grey: dark
// mode inverts it, as a page). nil on Custom.
func (rd *reader) sleepCover(sb *sleepBook) image.Image {
	if sb == nil {
		return nil
	}
	t := time.Now()
	W, H := rd.dev.Screen.W, rd.dev.Screen.H
	if !sb.words {
		if w := rd.making.waitFor(sb.hash); w > 0 {
			fmt.Printf("sleep cover: waited %.0f ms for it to be made\n", float64(w)/float64(time.Millisecond))
		}
		if c, err := library.ReadCover(library.SleepCoverFile(rd.dir, sb.hash)); err == nil {
			img := ui.SleepCover(c.RGBA(), W, H, rd.dev.Screen.Inverted())
			fmt.Printf("sleep cover: read and drawn in %.0f ms\n", ms(t))
			return img
		}
		fmt.Println("sleep cover: none could be made, its cover of words")
	}
	img := ui.DrawSleepWords(sb.book, rd.fonts, W, H)
	fmt.Printf("sleep cover: its words drawn in %.0f ms\n", ms(t))
	return img
}
