package main

import (
	"context"
	"fmt"
	"time"

	"shamsainkreader/library"
	"shamsainkreader/opds"
	"shamsainkreader/update"
)

// A catalogue's covers (2026-12-07, the maintainer: the feed's cover when it has one, each picture capped): the page
// shown's, downloaded and made small in the background (library.MakePictureCover), the page drawn again once none is
// still to come; a cover of words until then, and for good when there is none, it fails or it is over the cap
// (library.MaxPictureBytes, MaxPicturePixels). Only the page shown's: Wikisource's single page has 711 books.

// catPics are the catalogue covers' state, kept with the catalogues from one visit of the library to the next.
type catPics struct {
	made   map[string]bool // the files kept (library.PictureCoverFile), read again with each page
	failed map[string]bool // the addresses that failed this time the reader runs: not tried again
	key    string          // the page whose covers are under way: its covers' addresses
	cancel context.CancelFunc
}

// A catPicMsg is a cover come or failed: its address.
type catPicMsg struct {
	addr string
	err  error
}

// stop stops the covers under way, if any.
func (p *catPics) stop() {
	if p.cancel != nil {
		p.cancel()
		p.cancel = nil
	}
	p.key = ""
}

// catCoverOf is book i's cover file when it is kept, else "".
func (rd *reader) catCoverOf(c *catalogues, i int) string {
	addr := opds.Cover(&c.books[i])
	if addr == "" {
		return ""
	}
	if f := library.PictureCoverFile(rd.dir, addr); c.pics.made[f] {
		return f
	}
	return ""
}

// catCovers starts the covers of the catalogue's page shown that are not kept, unless they are under way; the Catalogues
// side not shown, or Browse and filter over it, stops them.
func (s *libraryScreen) catCovers() {
	p := &s.cat.pics
	if s.shelf != "catalogues" || s.catFilters || s.v == nil {
		p.stop()
		return
	}
	page, key := s.v.Page(), ""
	var addrs []string
	for i := range s.cat.books {
		if a := opds.Cover(&s.cat.books[i]); a != "" && s.v.PageOf(i) == page {
			addrs, key = append(addrs, a), key+a+" "
		}
	}
	if key == p.key {
		return
	}
	p.stop()
	p.key = key
	p.made = library.PictureCoversMade(s.rd.dir)
	var todo []string
	for _, a := range addrs {
		switch f := library.PictureCoverFile(s.rd.dir, a); {
		case p.made[f]:
			library.UsePictureCover(f) // shown again: kept the longest
		case !p.failed[a]:
			todo = append(todo, a)
		}
	}
	if len(todo) == 0 {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	p.cancel = cancel
	go fetchCovers(ctx, s.rd.dir, todo, s.scr.W, s.cat.picsOut)
}

// fetchCovers downloads the pictures at addrs in turn and makes their small covers for a screen w wide (makeCovers'
// size), each sent on out once kept or failed, until done or ctx is cancelled.
func fetchCovers(ctx context.Context, dir string, addrs []string, w int, out chan<- catPicMsg) {
	tw := coverTileW(w)
	for _, a := range addrs {
		t := time.Now()
		var b []byte
		err := safely("catalogue: cover "+a, func() (err error) {
			if b, err = opds.GetPicture(ctx, update.Client, a, library.MaxPictureBytes); err != nil {
				return err
			}
			return library.MakePictureCover(library.PictureCoverFile(dir, a), b, tw, tw*3/2)
		})
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			fmt.Printf("catalogue: cover %s: %v\n", a, err)
		} else {
			fmt.Printf("catalogue: cover %s made in %.0f ms (%d KB)\n", a, ms(t), len(b)>>10)
		}
		select {
		case out <- catPicMsg{addr: a, err: err}:
		case <-ctx.Done():
			return
		}
	}
}

// catCoverMade follows a cover come or failed: the page shown drawn again once none of its covers is still to come
// (a failed one keeps its cover of words), while nothing is open over it.
func (s *libraryScreen) catCoverMade(m catPicMsg) {
	p, dir := &s.cat.pics, s.rd.dir
	if m.err != nil {
		p.failed[m.addr] = true // its words kept (logged: fetchCovers)
	} else {
		p.made[library.PictureCoverFile(dir, m.addr)] = true
	}
	if s.shelf != "catalogues" || s.catFilters || s.panel != nil || s.v == nil {
		return
	}
	page, here, waiting := s.v.Page(), false, false
	for i := range s.cat.books {
		if a := opds.Cover(&s.cat.books[i]); a != "" && s.v.PageOf(i) == page {
			here = here || a == m.addr
			waiting = waiting || !p.made[library.PictureCoverFile(dir, a)] && !p.failed[a]
		}
	}
	if here && !waiting && s.catPicsOn(page) { // all failed: nothing to draw
		s.catRedraw()
		fmt.Printf("library: catalogue page %d drawn again with its covers\n", page+1)
	}
}

// catPicsOn says whether any book on page has its cover kept.
func (s *libraryScreen) catPicsOn(page int) bool {
	for i := range s.cat.books {
		if s.v.PageOf(i) == page && s.rd.catCoverOf(s.cat, i) != "" {
			return true
		}
	}
	return false
}
