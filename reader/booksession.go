package main

import (
	"context"
	"fmt"
	"image"
	"path/filepath"
	"time"

	blitz "shamsainkengine"
	"shamsainkreader/device"
	"shamsainkreader/library"
	"shamsainkreader/ui"
)

// A session: one book open, from its first page shown until it is left. One loop runs it (run): the device's events
// (touches, sleep) come in one channel, the narration's next word is a timer, and the work
// between them (the next page drawn ahead, the next document laid out) is done while nothing is waiting. Each event
// goes to one handler.
type session struct {
	turns int // pages turned since the screen was last cleaned (a flash: "Clean every N pages", or the Light panel's button)
	rd    *reader
	dev   *device.Device
	scr   *device.Screen
	r     *reading
	set   *settings
	o     blitz.Options
	t     time.Time // when the book was asked for

	events  <-chan device.Event // the reader's (rd.inputs)
	pending *device.Event       // an event taken from the channel and not handled yet

	word *time.Timer // the narration's next word due

	shown *drawn     // the page shown
	lay   pageLayers // what goes over it (booklayers.go)
	ahead bool       // the next page may still need drawing
	rest  bool       // documents still to paginate

	mn                        *ui.Panel    // the highlight's menu by the words, while open
	nav, sheet                *ui.Panel    // the dock's Navigation tab, or its Text or Listen tab, each over the tabs, while open
	tabs                      *ui.Panel    // the dock's tabs, at the bottom while the dock is open
	dockTab                   string       // the dock's tab shown: "progress", "contents", "text" or "listen"
	tab                       string       // the Text tab's view: "text" or "page"
	topBar, list              *ui.Panel    // with them the top bar, and its ≡ list (or the battery's level) while open
	barShown                  string       // the bar's battery and clock as last drawn (barState)
	kind                      string       // what the list is: "level" (the battery's), "light" or "notice"
	alone                     bool         // the list is a notice over the page alone, no bar or dock (tellSkipped)
	told                      map[int]bool // the skipped documents said (tellSkipped)
	sp                        sliderPanel  // the Light panel's state while the list is it, or the Listen tab's
	cv                        *ui.Contents // the table of contents, the dock's Contents tab, while shown
	toc                       []entry
	backDoc, backAt, backPage int // the place before the last jump, and its page then

	narrated   bool        // the book has a narration
	narration  []cue       // its words, once read
	resumeAt   int         // the word of narration to play on from, where it was last stopped; -1 for none (booklisten.go)
	stopAfter  stopAfter   // Stop after, while set (booklisten.go)
	stopChoice int         // Stop after as chosen in the Listen tab: 0 off, minutes, -1 the chapter's end
	ls         *listenView // the Listening screen, shown in the page's place while the narration plays on (booklisten.go); nil when not
	replaying  bool        // the narration being started again from another word (playOn): its stop not shown
	cued       chan []cue  // its words, read after the first page is shown (nil once taken)
	uncue      func()      // stops their reading
	nar        *narrator   // the narration, while it plays
	snd        *sink       // the player, opened by the first reading aloud and kept until the book is left

	sel     *selection  // words chosen or a highlight tapped: while a finger drags, then while the highlight's menu is open
	meaning *ui.Meaning // one word chosen: what the dictionaries have for it (nil: none), while its menu or meaning is open
	mp      *ui.List    // its whole meaning on a page of its own (the Card's More), while open
	from    blitz.Word  // the first word chosen on the page, or the word a highlight was tapped on: where Listen from here starts

	left bool // the book left

	langCode string // the book's language (lang.go), for the interface's
}

// read opens a book (m: "book", see main) at its place and turns its pages until it is left; the touch screen is let
// go of and the book closed before it returns.
func (rd *reader) read(m map[string]string, t time.Time) error {
	s, err := rd.open(m["book"], t)
	if err != nil {
		return err
	}
	defer s.close()
	s.run()
	return nil
}

// open opens the book at path and shows its page: the book opened, its narration and contents read and its page drawn
// meanwhile, and the opening screen shown if that takes longer than ui.SplashAfter, or the library's own loading screen (its picture first, so the engine
// never draws it and opens the book at once).
func (rd *reader) open(path string, t time.Time) (*session, error) {
	s := &session{rd: rd, dev: rd.dev, scr: rd.dev.Screen, set: loadSettings(rd.dir), t: t, backDoc: -1, resumeAt: -1}
	s.o = s.set.options(s.scr.W, s.scr.H, s.dev.Colour())
	s.sp = sliderPanel{rd: rd, set: s.set, volume: func(v int) {
		if s.snd != nil {
			s.snd.setVolume(v)
		}
	}, stop: s.stepStop, speed: s.stepSpeed}
	var err error
	if s.events, err = rd.inputs(); err != nil {
		return nil, err
	}
	done := make(chan error, 1)
	go func() {
		done <- safely("open "+filepath.Base(path), func() error { // a panic: the book not opened, as an error
			t0 := time.Now()
			r, err := openBook(context.Background(), path, rd.dir, s.o, rd.fonts, func(id string) string { return s.set.Direction[id] })
			if err != nil {
				return err
			}
			s.r = r
			rd.dicts.Warm(r.lang) // the book's dictionaries read in now, so the first word held does not wait
			t1 := time.Now()
			s.narrated = narrated(r.pub)
			s.toc = contents(r.pub.Manifest.TableOfContents, r.spine)
			t2 := time.Now()
			s.forget()
			// three pages drawn, each with its place: between touches the next page is drawn into the one shown longest
			// ago, so a turn forward is only its ink, and a turn back finds the page it came from
			s.shown = rd.pages.get(r, r.doc, r.at, r.page())
			fmt.Printf("  opened %.0f ms, narration and contents %.0f ms, page drawn %.0f ms\n",
				ms(t0)-ms(t1), ms(t1)-ms(t2), ms(t2))
			return nil
		})
	}()
	select {
	case err = <-done:
	case <-time.After(ui.SplashAfter - time.Since(t)): // from when the book was asked for
		screen := rd.opening()
		if rd.lib { // from the library: its own screen, the opening one is for starting
			screen = ui.Loading(rd.dir, rd.fonts, s.scr.W, s.scr.H, s.dev.Colour())
		}
		// no flash of its own: the page's, when it comes, cleans what is left of this screen and the one before it
		showOpening(s.scr, screen, device.WfGL16, false)
		fmt.Printf("  opening screen shown after %.0f ms\n", ms(t))
		err = <-done
	}
	if err != nil {
		return nil, err
	}
	s.word = time.NewTimer(time.Hour)
	s.word.Stop()
	s.langCode = bookLanguage(s.r.pub.Manifest.Metadata.Languages, s.r.pub.Manifest.Metadata.Title())
	// The first page replaces a whole other screen (the library's covers and panels, the loading screen, KOReader's): a
	// flash, or they stay behind the text (tried 2026-11-01 and dropped; back 2026-12-24, the maintainer seeing the
	// library behind the page, its covers in colour since). The page turns after it stay smooth.
	s.showPage(device.WfGC16, true)
	fmt.Printf("%s: document %d page %d shown in %.0f ms (cache %v, right to left %v; text %g px, lines %g, margin %d; interface %s, dock %s)\n",
		filepath.Base(path), s.r.doc, s.r.at, ms(t), s.r.restored, s.r.rtl, s.o.FontSize, s.o.LineHeight, s.o.Margin, ui.Interface(), s.dockLang())
	s.ahead, s.rest = true, !s.r.restored
	s.readCues()
	rd.makeSleepCover(path, s.sleepBook())
	return s, nil
}

// readCues reads the narration's words in the background (seconds for a long book), for readAloud to take.
func (s *session) readCues() {
	s.uncue = func() {}
	if !s.narrated {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.cued = make(chan []cue, 1)
	s.uncue = func() {
		cancel()
		if s.cued != nil {
			<-s.cued
			s.cued = nil
		}
	}
	go func() {
		t := time.Now()
		var cs []cue // a panic: no narration's words, the book read as one without
		safely("narration", func() error { cs = cues(ctx, s.r.pub); return nil })
		fmt.Printf("  narration read: %d words in %.0f ms\n", len(cs), ms(t))
		s.cued <- cs
	}()
}

// close closes the book (done already when it was left: twice does no harm).
func (s *session) close() {
	device.Grab(nil)
	device.QuickHold(false)
	s.word.Stop()
	s.uncue()
	if s.snd != nil {
		s.snd.close()
		s.snd = nil
	}
	if s.mp != nil {
		s.mp.Close()
	}
	s.r.close()
}

// run handles events until the book is left: the one waiting, else the work between them, else the next to come.
func (s *session) run() {
	s.grabs() // a press on the page chooses words from the start
	for !s.left {
		if e := s.pending; e != nil {
			s.pending = nil
			s.input(*e)
			continue
		}
		if !s.next(false) && !s.idle() {
			s.next(true)
		}
	}
}

// next handles the next event, waiting for one if block; false if none was waiting.
func (s *session) next(block bool) bool {
	var word <-chan time.Time
	if s.nar != nil {
		word = s.word.C
	}
	if block {
		select {
		case e := <-s.events:
			s.input(s.latest(e))
		case <-word:
			s.speak()
		case <-s.edgeC():
			s.edgeTurn()
		case <-s.dev.Beats():
			s.dev.Beat()
		}
		return true
	}
	select {
	case e := <-s.events:
		s.input(s.latest(e))
	case <-word:
		s.speak()
	case <-s.edgeC():
		s.edgeTurn()
	case <-s.dev.Beats():
		s.dev.Beat()
	default:
		return false
	}
	return true
}

// latest is the finger's newest place while a selection's end is dragged: the moves waiting behind e passed over, so
// the underline goes to where the finger is now, over every line between, in one update, not one waiting update a
// move behind it (each A2 update waits ~110 ms for the one before: the moves queued and the underline crept after the
// finger a line at a time; 2026-12-12 on the Kindle). Another event found waits in s.pending.
func (s *session) latest(e device.Event) device.Event {
	if s.sel == nil || !s.sel.dragged || !isMove(e) {
		return e
	}
	for len(s.events) > 0 {
		n := <-s.events
		if !isMove(n) {
			s.pending = &n
			break
		}
		e = n
	}
	return e
}

// isMove says whether e is a finger moved while held, and nothing else.
func isMove(e device.Event) bool {
	return e.Hold == device.Dragged && e == device.Event{Gesture: e.Gesture}
}

// idle does one piece of the work between events: the next page drawn, else one more document laid out; false if
// none is left (or the narration plays, which nothing is to hold back).
func (s *session) idle() bool {
	switch {
	case s.nar != nil:
		return false
	case s.ahead:
		s.ahead = false
		if d, a, n, ok := s.r.peek(); ok && s.rd.pages.find(d, a) == nil {
			t := time.Now()
			s.rd.pages.get(s.r, d, a, n)
			fmt.Printf("  document %d page %d drawn ahead: %.0f ms\n", d, a, ms(t))
		}
		return true
	case s.rest:
		if s.rest = s.r.book.LayoutNext(); !s.rest {
			s.r.keep(s.rest)
			fmt.Printf("every document paginated after %.0f ms, %d pages\n", ms(s.t), s.r.book.Pages())
		}
		return true
	}
	return false
}

// input handles an event from the device: sleep, else a touch, by what is shown.
func (s *session) input(e device.Event) {
	defer s.grabs() // the brackets shown, if any, for the touch screen
	if e.Hold == device.NotHeld && e.Button == 0 && !e.Sleep && !e.Leave && !e.Swipe && !e.Power && !e.Clock && !e.Sound && e.Media == 0 {
		if s.liftPress() { // lifted once its word was underlined: the word chosen, not a tap
			return
		}
	}
	switch {
	case e.Leave: // the reader ends: the book left as × leaves it, and no library after
		s.leave()
		s.rd.quit = true
	case e.Sleep && s.ls == nil && s.playingAt() >= 0: // the power button while the book is read aloud: it plays on, the page put away
		s.showListening()
	case e.Sleep && s.ls != nil && s.nar != nil: // the power button again: back to the page where the voice is
		s.backToBook()
	case e.Sleep:
		s.sleep()
	case e.Power || e.Clock || e.Sound:
		s.barChanged()
		if e.Sound && s.sp.soundEvent(e, s.listening()) { // the Listen tab, if shown, as the headphones are now
			s.drawListen(device.WfREAGL)
		}
	case e.Media != 0 && s.ls != nil: // the headphones' buttons on the Listening screen: as its own
		s.listenAct(map[int]string{device.MediaToggle: "listening-play", device.MediaNext: "listening-on",
			device.MediaPrevious: "listening-back"}[e.Media], false, 0)
	case e.Media != 0:
		s.mediaKey(e.Media)
	case s.ls != nil && e.Button != 0:
		s.listenButton(e.Button, e.Held)
	case s.ls != nil:
		s.inListening(e.Gesture)
	case s.nar != nil:
		// reading aloud: a touch stops it
		s.silence()
		s.drain()
	case e.Button != 0:
		s.button(e.Button, e.Held)
	case e.Hold != device.NotHeld && s.list != nil && s.kind == "light": // a slider's knob held and moved
		if refresh, wf := s.sp.hold(s.list, e.Gesture); refresh {
			old := s.list.Rect()
			s.list = s.sp.draw(s.topBar.Rect().Dy())
			s.refresh(old.Union(s.list.Rect()), wf)
		}
	case s.mp != nil:
		s.inMeaningPage(e.Gesture)
	case s.cv != nil:
		s.inContents(e.Gesture)
	case s.alone && s.list != nil: // a notice over the page alone: a press or a hold only closes it, starts nothing under it
		s.inMenu(e.Gesture)
	case e.Hold != device.NotHeld && s.listening(): // the volume's knob held and moved
		if refresh, wf := s.sp.hold(s.sheet, e.Gesture); refresh {
			s.drawListen(wf)
		}
	case e.Hold != device.NotHeld:
		s.held(e.Gesture)
	case s.mn != nil || s.nav != nil || s.sheet != nil || s.list != nil:
		s.inMenu(e.Gesture)
	case !e.Swipe && s.tapped(e.Gesture): // a highlight tapped: selected
	case !e.Swipe && s.spoken(e.Gesture): // a speaker tapped: its sound (booksay.go)
	case !e.Swipe && s.noted(e.Gesture): // a note link tapped: its note in place (booknote.go)
	default:
		s.turn(e.Gesture)
	}
}

// button answers a page button: forward (1) or back (-1) turns the page by the same code a tap does (the book's direction
// kept: a tap on the start edge goes back, anywhere else forward), the contents' pages when they are shown. With the bar,
// the dock, the sheet or a panel open, a press closes them and turns the page, in the one refresh the page needs anyway
// (daily use, 2026-11-06: a reader pressing Next wants to read on); with the highlight's menu open it does nothing.
func (s *session) button(b int, held bool) {
	if held { // a hold on the page: the next or the previous chapter, with the way back the dock offers
		if s.cv == nil && s.mn == nil && s.nav == nil && s.sheet == nil && s.list == nil && s.nar == nil {
			s.chapter(b > 0)
		}
		return
	}
	switch {
	case s.mp != nil: // the meaning's pages, as a tap at the page's side turns them
		s.inMeaningPage(s.buttonTap(b))
	case s.cv != nil: // the contents' pages, as a swipe turns them
		dx := -100
		if s.r.rtl == (b > 0) {
			dx = 100
		}
		s.inContents(device.Gesture{Swipe: true, DX: dx})
	case s.mn != nil && s.sel == nil: // a note shown in place: closed, and the page turned, in the page's one refresh
		s.mn = nil
		d, at := s.r.doc, s.r.at
		s.turn(s.buttonTap(b))
		if s.r.doc == d && s.r.at == at { // no page to turn to (the book's first or last): the card closed alone
			s.showPage(device.WfREAGL, false)
		}
	case s.mn != nil:
	default:
		closing := s.nav != nil || s.sheet != nil || s.list != nil
		s.nav, s.sheet, s.list, s.tabs, s.alone = nil, nil, nil, nil, false
		d, a := s.r.doc, s.r.at
		s.turn(s.buttonTap(b))
		if closing && s.r.doc == d && s.r.at == a { // no page to turn to (the book's first or last): the panels closed alone
			s.showPage(device.WfREAGL, false)
		}
	}
}

// buttonTap is the tap a page button stands for: forward the middle of the page, back the quarter by the book's start
// edge.
func (s *session) buttonTap(b int) device.Gesture {
	g := device.Gesture{X: s.scr.W / 2, Y: s.scr.H / 2}
	if b < 0 {
		g.X = s.scr.W / 8
		if s.r.rtl {
			g.X = s.scr.W - s.scr.W/8
		}
	}
	return g
}

// drain drops the touches queued (made while asleep, or while the narration was stopped); a sleep or a leave among
// them is kept.
func (s *session) drain() {
	for len(s.events) > 0 {
		if e := <-s.events; e.Sleep || e.Leave {
			s.pending = &e
			return
		}
	}
}

// sleep answers the device wanting to sleep, the narration stopped. The device sleeps here behind the sleep screen,
// until woken (the Kobo: the power button pressed again; the Kindle: powerd out of the screensaver).
func (s *session) sleep() {
	if s.nar != nil {
		s.silence()
	}
	// the opening screen is the Kobo's sleep screen when sleep/ has no picture
	s.dev.Doze(s.rd.dir, s.rd.opening().Gray, s.rd.sleepText(s.sleepBook()))
	s.drain()
	s.barChanged() // the screen put back as it was: the bar's time, if it shows, from before the sleep
	// asleep paused on the Listening screen: woken to the book, its light back on (2026-12-23, the maintainer: woken to
	// the Listening screen, its light off, the Kobo looked still asleep)
	if s.ls != nil {
		s.backToBook()
	}
}

// sleepBook is the sleep screen's book while this one is open (sleepOf): the library's entry for it when it was opened
// from there, else its own title and language (a book opened by path), its cover picture looked for when it is made.
func (s *session) sleepBook() *sleepBook {
	b := s.rd.chosen
	if b.Hash != s.r.hash {
		b = library.Book{ID: s.r.key, Hash: s.r.hash, Title: s.r.pub.Manifest.Metadata.Title(), Lang: s.langCode, Cover: "unknown"}
	}
	return sleepOf(s.set, b)
}

// sleepText draws the sleep screens of a YAML file (one or a set: ui.ParseSleeps; a couplet or a title:
// ui.DrawSleep) at the screen's size, and names the picture of a picture screen; with cover (sleepOf: on Cover) that
// book's cover is the sleep screen instead (sleepcover.go).
func (rd *reader) sleepText(cover *sleepBook) device.SleepText {
	return device.SleepText{
		Cover: func() image.Image { return rd.sleepCover(cover) },
		Count: func(yml []byte) (int, []error) {
			screens, errs := ui.ParseSleeps(yml)
			return len(screens), errs
		},
		Draw: func(yml []byte, i int) (*image.Gray, error) {
			screens, _ := ui.ParseSleeps(yml)
			if i >= len(screens) {
				return nil, fmt.Errorf("no screen %d of %d", i+1, len(screens))
			}
			return ui.DrawSleep(screens[i], rd.fonts, rd.dev.Screen.W, rd.dev.Screen.H), nil
		},
		Picture: func(yml []byte, i int) string {
			if screens, _ := ui.ParseSleeps(yml); i < len(screens) && screens[i].Layout == "picture" {
				return screens[i].Image
			}
			return ""
		},
	}
}

// leave keeps the place, waits for the ink and closes the book.
func (s *session) leave() {
	if s.nar != nil {
		s.silence()
	}
	t := time.Now()
	s.r.keep(s.rest)
	k := ms(t)
	s.scr.Wait()
	w := ms(t) - k
	s.uncue()
	s.r.close()
	fmt.Printf("left at document %d page %d: kept %.0f ms, ink %.0f ms, closed %.0f ms\n", s.r.doc, s.r.at, k, w, ms(t)-k-w)
	s.left = true
}

// forget drops the pages drawn, to be drawn again.
func (s *session) forget() {
	for _, p := range s.rd.pages {
		p.doc, p.at, p.last = -1, 0, 0
	}
	s.relayer()
}

// show shows the page the reading is at, drawn already or now, the place kept and the next page to draw ahead.
func (s *session) show() { s.showAs(false) }

// showAs is show, the page drawn with a flash (a cleaning, GC16) when clean.
func (s *session) showAs(clean bool) {
	s.shown = s.rd.pages.get(s.r, s.r.doc, s.r.at, s.r.page())
	s.rd.pages.touch(s.shown)
	if clean {
		s.turns = 0
		s.showPage(device.WfGC16, true)
	} else {
		s.showPage(device.WfREAGL, false)
	}
	s.r.keep(s.rest)
	s.ahead = true
}

// turn turns a page for a tap or a swipe, or opens the dock. Taps queued while the last page's ink moved are applied
// together: one page drawn for all of them.
func (s *session) turn(g device.Gesture) {
	turned, open := apply(s.r, g, s.scr.W, s.scr.H)
	for len(s.events) > 0 && !open {
		e := <-s.events
		if e.Sleep || e.Leave {
			s.pending = &e
			break
		}
		if e.Power || e.Clock { // no touch: the bar is not open while pages turn
			continue
		}
		g := e.Gesture
		switch {
		case e.Button != 0 && !e.Held: // a page button pressed again while the page was drawn: its tap, not one at (0, 0)
			g = s.buttonTap(e.Button)
		case e.Button != 0 || e.Sound || e.Media != 0 || e.WiFi != 0: // not a touch (a hold, the headphones, Wi-Fi): handled after
			s.pending = &e
		}
		if s.pending == &e {
			break
		}
		tn, m := apply(s.r, g, s.scr.W, s.scr.H)
		turned, open = turned || tn, m
	}
	if open {
		if turned { // pages turned before the menu was asked for
			s.shown = s.rd.pages.get(s.r, s.r.doc, s.r.at, s.r.page())
			s.rd.pages.touch(s.shown)
			s.r.keep(s.rest)
			s.ahead = true
		}
		s.showMenu()
		return
	}
	if turned {
		t := time.Now()
		how := "drawn"
		if s.rd.pages.find(s.r.doc, s.r.at) != nil {
			how = "drawn before"
		}
		// every Nth page turned is drawn with a flash, N the Light panel's "Clean every" for the screen's mode
		s.turns++
		every := s.set.cleanEvery(s.scr.Inverted())
		clean := every > 0 && s.turns >= every
		s.showAs(clean)
		if clean {
			how += ", cleaned"
		}
		fmt.Printf("document %d page %d: %s, %.0f ms\n", s.r.doc, s.r.at, how, ms(t))
		s.tellSkipped()
	}
}

// tellSkipped says, over the page just turned to, that the book has a chapter the engine could not lay out (its layout
// panicked: skipped, no pages, the rest readable; Book.Failed, review R4): once for all those found so far, again only
// for one found later. Not while anything else is shown.
func (s *session) tellSkipped() {
	if s.list != nil || s.mn != nil || s.nav != nil || s.sheet != nil || s.cv != nil {
		return
	}
	var skipped []int
	for d := range s.r.spine {
		if !s.told[d] && s.r.book.Failed(d) {
			skipped = append(skipped, d)
		}
	}
	if len(skipped) == 0 {
		return
	}
	if s.told == nil {
		s.told = map[int]bool{}
	}
	for _, d := range skipped {
		s.told[d] = true
	}
	fmt.Printf("documents %v skipped: their layout panicked\n", skipped)
	s.notice("chapter-skipped")
	s.alone = true
}
