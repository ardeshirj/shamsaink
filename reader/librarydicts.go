package main

import (
	"context"
	"errors"
	"fmt"
	"image"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"shamsainkreader/device"
	"shamsainkreader/dict"
	"shamsainkreader/ui"
)

// The Dictionaries screen (2026-12-07), from Settings' Dictionaries row (Manage): SoheilDict's dictionaries that a
// book can use now (one language to the same), downloaded, checked and unpacked into dictionaries/, or removed
// (reader/dict, get.go). A screen over the library drawn as a panel the size of the screen (kind "dictionaries"), × back
// to Settings. The release's list is the one last read, kept in dictionaries/ and shown at once; it is read again when
// the screen opens with Wi-Fi on, and Wi-Fi is asked for only when it is needed: no list read yet, a download, Try
// again. Wi-Fi turned on for it is turned off again once the screen is left and no download goes on. A download goes
// on when the screen is left, its end taken by the library's loop (a book opened meanwhile: when the library is back).

// What a dictionary's list or download sent back to the library's loop.
type dictMsg struct {
	kind  string       // "listed", "progress", "got", "failed"
	rel   dict.Release // listed: the release read
	name  string       // progress, got, failed (a download's): the dictionary
	share int          // progress: per cent come
	err   error        // listed (not read) or failed
}

// dictGetter is SoheilDict's list and the downloads under way, kept for the reader's run (a download goes on when the
// screen or the library is left).
type dictGetter struct {
	out      chan dictMsg
	rel      dict.Release // the release last read (or kept from an earlier run)
	read     bool         // read this run
	loading  bool         // being read
	failed   bool         // not read when last tried
	shares   map[string]int
	cancels  map[string]context.CancelFunc
	shownAt  time.Time    // when a share was last drawn
	rows     []dict.Offer // the rows shown, by their buttons' numbers
	viaWiFi  bool         // Wi-Fi was turned on for it: off again once the screen is left and nothing comes
	fetching bool
}

// dictionaries is the reader's getter, made at its first use with the list kept from an earlier run.
func (rd *reader) dictionaries() *dictGetter {
	if rd.dl == nil {
		rd.dl = &dictGetter{out: make(chan dictMsg, 16), shares: map[string]int{}, cancels: map[string]context.CancelFunc{}}
		rd.dl.rel, _ = dict.Cached(rd.dictDir())
	}
	return rd.dl
}

// dictDir is where the dictionaries are: dictionaries/ beside the books.
func (rd *reader) dictDir() string { return filepath.Join(rd.dir, "dictionaries") }

// dictLangs are the languages a word can be looked up in now, for Settings' row.
func (rd *reader) dictLangs() []string { return rd.dicts.Langs() }

// openDicts opens the Dictionaries screen from Settings: the list last read at once; read again now if Wi-Fi is on,
// or, none read yet, once Wi-Fi is on (asked for first).
func (s *libraryScreen) openDicts() {
	dl := s.rd.dictionaries()
	fmt.Printf("dictionaries: opened, %d here, list %q\n", s.rd.dicts.Len(), dl.rel.Version)
	s.setKind("dictionaries")
	dl.failed = false
	s.drawDicts()
	switch {
	case s.rd.dev.WiFiState() == device.WiFiOn && !s.rd.dev.WiFiBusy():
		s.dictFetch()
	case dl.rel.Version == "":
		s.dictListNet()
	}
}

// drawDicts draws the screen as it now is, over everything.
func (s *libraryScreen) drawDicts() {
	s.panel, s.back = s.dictPanel(), nil
	s.showOver(image.Rect(0, 0, s.scr.W, s.scr.H), device.WfREAGL)
}

// dictPanel is the screen as it now is: the release's same-language dictionaries, each here or not, downloading or
// not.
func (s *libraryScreen) dictPanel() *ui.Panel {
	rd, dl := s.rd, s.rd.dictionaries()
	v := ui.DictionariesView{Version: dl.rel.Version, Loading: dl.loading && dl.rel.Version == "", Unreachable: dl.failed}
	dl.rows = nil
	for _, o := range dl.rel.Dictionaries {
		if !o.Same() {
			continue
		}
		share, ok := dl.shares[o.Name]
		if !ok {
			share = -1
		}
		dl.rows = append(dl.rows, o)
		v.Dicts = append(v.Dicts, ui.Dictionary{Lang: o.Code(), Source: o.Source(), License: o.ShortLicense(), Size: o.Size,
			Here: dict.Here(rd.dictDir(), o), Share: share})
	}
	return ui.DrawDictionaries(s.topBar, v, rd.fonts, s.scr.W, s.scr.H)
}

// dictNet runs f once Wi-Fi is up, asking first when it is off; fail when it is not (no Wi-Fi of ours, no network,
// the question cancelled), then the screen drawn again.
func (s *libraryScreen) dictNet(f, fail func()) {
	dl := s.rd.dictionaries()
	failed := func() {
		fail()
		if s.kind == "dictionaries" && s.dialog == "" {
			s.drawDicts()
		}
	}
	if s.wifiOff() {
		dl.viaWiFi = true
	}
	ok := s.needNet(&netWait{owner: "dictionaries",
		yes:  s.drawDicts,
		no:   failed,
		then: f,
		failed: func(r int) {
			fmt.Println("dictionaries: no Wi-Fi:", map[bool]string{true: "no network saved", false: "no address"}[r == device.WiFiNoNetwork])
			failed()
		}}, "wifi-off-dictionaries")
	if !ok {
		failed()
	}
}

// dictListNet reads SoheilDict's list once Wi-Fi is up: Loading… until then, SoheilDict not reached when it is not.
func (s *libraryScreen) dictListNet() {
	dl := s.rd.dictionaries()
	dl.loading, dl.failed = true, false
	s.dictNet(s.dictFetch, func() { dl.loading, dl.failed = false, true })
}

// dictFetch reads SoheilDict's list in the background.
func (s *libraryScreen) dictFetch() {
	dl, rd := s.rd.dictionaries(), s.rd
	if dl.fetching {
		return
	}
	dl.fetching, dl.loading, dl.failed = true, true, false
	base := dict.Base(rd.dir, ui.DevMode)
	go func() {
		t := time.Now()
		r, err := dict.Fetch(context.Background(), base, rd.dictDir())
		if err == nil {
			fmt.Printf("dictionaries: %s read in %.0f ms, %d dictionaries\n", r.Version, ms(t), len(r.Dictionaries))
		}
		dl.out <- dictMsg{kind: "listed", rel: r, err: err}
	}()
}

// dictTap answers a tap on the screen (id: its button, "" none): × back to Settings, Download, Remove, Try again.
func (s *libraryScreen) dictTap(id string) {
	rd, dl := s.rd, s.rd.dictionaries()
	n := -1
	if i := strings.LastIndex(id, "-"); i >= 0 {
		if v, err := strconv.Atoi(id[i+1:]); err == nil && v < len(dl.rows) {
			n = v
		}
	}
	switch {
	case id == "topbar-close":
		fmt.Println("dictionaries: closed")
		s.dictRelease()
		s.setKind("settings")
		s.openLang()
	case id == "dictionaries-retry":
		s.dictListNet()
		if s.dialog == "" {
			s.drawDicts() // Loading… in Try again's place until it is read
		}
	case strings.HasPrefix(id, "dictionary-get-") && n >= 0:
		o := dl.rows[n]
		if _, busy := dl.shares[o.Name]; busy {
			return
		}
		dl.shares[o.Name] = 0
		rd.dictsGetting.Add(1)
		s.dictNet(func() { s.dictGet(o) }, func() {
			delete(dl.shares, o.Name)
			rd.dictsGetting.Add(-1)
		})
		if _, still := dl.shares[o.Name]; still && s.dialog == "" { // its 0% at once (Wi-Fi's question shown instead when off)
			s.drawDicts()
		}
	case strings.HasPrefix(id, "dictionary-remove-") && n >= 0:
		o := dl.rows[n]
		if err := dict.Remove(rd.dictDir(), o); err != nil {
			fmt.Printf("dictionaries: %s not removed: %v\n", o.Name, err)
		} else {
			fmt.Printf("dictionaries: %s removed\n", o.Name)
		}
		rd.dicts = dict.Load(rd.dictDir())
		s.drawDicts()
	}
}

// dictGet downloads o in the background, its share sent as it comes (one dropped when the loop has not taken the last).
func (s *libraryScreen) dictGet(o dict.Offer) {
	rd, dl := s.rd, s.rd.dictionaries()
	ctx, cancel := context.WithCancel(context.Background())
	dl.cancels[o.Name] = cancel
	base := dict.Base(rd.dir, ui.DevMode)
	fmt.Printf("dictionaries: %s asked for (%d bytes)\n", o.Name, o.Size)
	go func() {
		t := time.Now()
		last := -1
		err := dict.Get(ctx, base, rd.dictDir(), o, func(done, total int64) {
			if v := int(done * 100 / total); v != last {
				last = v
				select {
				case dl.out <- dictMsg{kind: "progress", name: o.Name, share: v}:
				default:
				}
			}
		})
		if err != nil {
			fmt.Printf("dictionaries: %s: %v\n", o.Name, err)
			dl.out <- dictMsg{kind: "failed", name: o.Name, err: err}
			return
		}
		fmt.Printf("dictionaries: %s downloaded, checked and unpacked in %.1f s\n", o.Name, time.Since(t).Seconds())
		dl.out <- dictMsg{kind: "got", name: o.Name}
	}()
}

// dictMessage follows what the list or a download says: the screen drawn again while it is open.
func (s *libraryScreen) dictMessage(m dictMsg) {
	rd, dl := s.rd, s.rd.dictionaries()
	open := s.kind == "dictionaries" && s.dialog == ""
	switch m.kind {
	case "listed":
		dl.fetching, dl.loading = false, false
		if m.err != nil {
			fmt.Println("dictionaries: list not read:", m.err)
			dl.failed = true
		} else {
			dl.rel, dl.read, dl.failed = m.rel, true, false
		}
	case "progress": // drawn half a second apart at most
		if _, ok := dl.shares[m.name]; !ok {
			return
		}
		dl.shares[m.name] = m.share
		if !open || time.Since(dl.shownAt) < 500*time.Millisecond {
			return
		}
		dl.shownAt = time.Now()
	case "got", "failed":
		delete(dl.shares, m.name)
		delete(dl.cancels, m.name)
		rd.dictsGetting.Add(-1)
		if m.kind == "got" {
			rd.dicts = dict.Load(rd.dictDir())
		}
		if s.kind != "dictionaries" {
			s.dictRelease()
			return
		}
		if m.kind == "failed" && !errors.Is(m.err, dict.ErrCancelled) && s.dialog == "" {
			key := "dictionary-failed"
			if errors.Is(m.err, dict.ErrUnverified) {
				key = "dictionary-unverified"
			}
			s.showUpdate(ui.DrawNotice(key, "warning-circle", rd.fonts, s.scr.W), "notice")
			return
		}
	}
	if s.kind == "dictionaries" && s.dialog == "" {
		s.drawDicts()
	}
}

// dictRelease turns Wi-Fi off again when it was turned on for the dictionaries and nothing more comes (the catalogues'
// side turns it off itself when left).
func (s *libraryScreen) dictRelease() {
	dl := s.rd.dictionaries()
	if !dl.viaWiFi || len(dl.shares) > 0 || dl.fetching || s.shelf == "catalogues" {
		return
	}
	dl.viaWiFi = false
	if s.rd.dev.ReleaseWiFi() {
		fmt.Println("dictionaries: left: Wi-Fi off again")
	}
}
