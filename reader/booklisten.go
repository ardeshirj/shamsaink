package main

import (
	"fmt"
	"image"
	"slices"
	"time"

	"shamsainkreader/device"
	"shamsainkreader/library"
	"shamsainkreader/ui"
)

// Listening (planned 2026-12-12, "Narration through sleep": reader/design/spec/screens/listening.yaml): the narration
// paused and played on from the word it stopped on, moved 15 s back or on, and the time left in its chapter. All of it
// on the book's own timings (cues, from its Media Overlays through Readium), counted in the words' clips: a narration's
// time is the sum of its clips, the silence between two files not counted.

// clipLen is how long word c is heard, in seconds.
func clipLen(c cue) float64 { return max(c.end-c.begin, 0) }

// cueBy is the word heard d seconds of narration from the start of word i (d < 0: back), within cues: the first
// word, or the last, when d goes past them. A word is reached once the time has come to its start.
func cueBy(cues []cue, i int, d float64) int {
	if len(cues) == 0 {
		return 0
	}
	i = min(max(i, 0), len(cues)-1)
	if d >= 0 {
		for i < len(cues)-1 && d >= clipLen(cues[i]) {
			d -= clipLen(cues[i])
			i++
		}
		return i
	}
	for i > 0 && d < 0 {
		i--
		d += clipLen(cues[i])
	}
	return i
}

// cueAtShare is the word at share (0 to 1) of word i's document's narration.
func cueAtShare(cues []cue, i int, share float64) int {
	if i < 0 || i >= len(cues) {
		return i
	}
	start := i
	for start > 0 && cues[start-1].doc == cues[i].doc {
		start--
	}
	last := i
	for last+1 < len(cues) && cues[last+1].doc == cues[i].doc {
		last++
	}
	return min(cueBy(cues, start, min(max(share, 0), 1)*leftInDoc(cues, start)), last) // the chapter's end: its last word
}

// chapterFrom is the word to go to from word i for the next chapter (forward: the first word of a later document; i
// itself at the last) or the previous: the start of word i's own chapter, or the one before when its first 3 s are
// not past, as a player's back button.
func chapterFrom(cues []cue, i int, forward bool) int {
	if i < 0 || i >= len(cues) {
		return i
	}
	if forward {
		for j := i + 1; j < len(cues); j++ {
			if cues[j].doc != cues[i].doc {
				return j
			}
		}
		return i
	}
	start := i
	for start > 0 && cues[start-1].doc == cues[i].doc {
		start--
	}
	heard := 0.0
	for j := start; j < i; j++ {
		heard += clipLen(cues[j])
	}
	if heard >= 3 || start == 0 {
		return start
	}
	return chapterFrom(cues, start-1, false)
}

// leftInDoc is the narration left in word i's document (its chapter), from the start of word i, in seconds.
func leftInDoc(cues []cue, i int) float64 {
	if i < 0 || i >= len(cues) {
		return 0
	}
	left := 0.0
	for _, c := range cues[i:] {
		if c.doc != cues[i].doc {
			break
		}
		left += clipLen(c)
	}
	return left
}

// shareOfDoc is how much of word i's document has been heard before word i, 0 to 1.
func shareOfDoc(cues []cue, i int) float64 {
	if i < 0 || i >= len(cues) {
		return 0
	}
	heard := 0.0
	for j := i - 1; j >= 0 && cues[j].doc == cues[i].doc; j-- {
		heard += clipLen(cues[j])
	}
	if all := heard + leftInDoc(cues, i); all > 0 {
		return heard / all
	}
	return 0
}

// playingAt is the word of the book's narration being said now, -1 when the narration playing is not the book's (or
// none plays).
func (s *session) playingAt() int {
	if s.nar == nil || s.nar.base < 0 || len(s.nar.cues) == 0 {
		return -1
	}
	return s.nar.base + min(max(s.nar.next-1, 0), len(s.nar.cues)-1)
}

// playOn plays the book's narration on from word i, as Play does from a page.
func (s *session) playOn(i int) {
	if i < 0 || i >= len(s.narration) {
		return
	}
	s.replaying = true // one stop and start: the Listening screen drawn once, by the caller
	defer func() { s.replaying = false }()
	if s.nar != nil {
		s.silence()
	}
	if s.ls != nil { // the place moved at once, so the screen says the right chapter the first time
		c := s.narration[i]
		if p, _ := s.r.book.Find(c.doc, c.id); p >= 0 {
			s.nar = &narrator{base: -1} // narratedPage's quiet path wants one; replaced at once
			s.narratedPage(c.doc, p)
			s.nar = nil
		}
	}
	s.playCues(s.narration[i:], i, fmt.Sprintf("on from word %d", i))
}

// resume plays the narration on from where it was stopped; false if there is nowhere to resume from.
func (s *session) resume() bool {
	if s.resumeAt < 0 || s.resumeAt >= len(s.narration) {
		return false
	}
	s.playOn(s.resumeAt)
	return true
}

// mediaKey answers the headphones' buttons on a book's page (2026-12-23): play/pause pauses the narration playing,
// plays on from where it was stopped, or, nothing played yet in the book, starts it from the page shown, as the Listen
// tab's Play (anything open over the page closed first); next and previous move it 15 s, as on the Listening screen.
// Nothing in a book without narration.
func (s *session) mediaKey(m int) {
	if !s.narrated {
		return
	}
	switch {
	case m == device.MediaToggle && s.nar != nil:
		fmt.Println("headphones' button: pause")
		s.silence()
	case m == device.MediaToggle && s.resumeAt >= 0 && s.resumeAt < len(s.narration):
		fmt.Println("headphones' button: play on")
		s.resume()
	case m == device.MediaToggle:
		fmt.Println("headphones' button: play from the page")
		if s.mn != nil || s.sheet != nil || s.tabs != nil {
			s.closeMenu()
		}
		s.readAloud(nil)
	case m == device.MediaNext || m == device.MediaPrevious:
		fmt.Println("headphones' button:", map[bool]string{true: "15 s on", false: "15 s back"}[m == device.MediaNext])
		s.skip(map[bool]float64{true: 15, false: -15}[m == device.MediaNext])
	}
}

// skip moves the narration d seconds (d < 0: back) from the word being said, or from where it was stopped: playing,
// it plays on from there; stopped, it will resume from there.
func (s *session) skip(d float64) {
	if i := s.playingAt(); i >= 0 {
		s.playOn(cueBy(s.narration, i, d))
		return
	}
	if s.resumeAt >= 0 {
		s.resumeAt = cueBy(s.narration, s.resumeAt, d)
	}
}

// stopAfter is Stop after (the Listen tab): the narration paused at a time, or at the end of a chapter. One time: off
// at first, off again once it has run out, never kept (2026-12-12, as Apple's and Audible's timers).
type stopAfter struct {
	at    time.Time // when, for a time; zero for none
	end   bool      // End of chapter: at the end of document inDoc
	inDoc int
}

// stopIn is Stop after set to d from now.
func stopIn(now time.Time, d time.Duration) stopAfter { return stopAfter{at: now.Add(d)} }

// stopAtChapterEnd is Stop after set to the end of word i's chapter.
func stopAtChapterEnd(cues []cue, i int) stopAfter {
	if i < 0 || i >= len(cues) {
		return stopAfter{}
	}
	return stopAfter{inDoc: cues[i].doc, end: true}
}

// on says whether Stop after is set.
func (a stopAfter) on() bool { return !a.at.IsZero() || a.end }

// due says whether Stop after has run out at now, with word i of cues being said: its time come, or a word of a later
// chapter reached.
func (a stopAfter) due(now time.Time, cues []cue, i int) bool {
	switch {
	case !a.at.IsZero():
		return !now.Before(a.at)
	case a.end:
		return i >= 0 && i < len(cues) && cues[i].doc != a.inDoc
	}
	return false
}

// minutesLeft is the whole minutes until Stop after runs out by its time, rounded up; 0 when it is off or set to a
// chapter's end.
func (a stopAfter) minutesLeft(now time.Time) int {
	if a.at.IsZero() || !now.Before(a.at) {
		return 0
	}
	return int((a.at.Sub(now) + time.Minute - 1) / time.Minute)
}

// The Listening screen (planned, listening.yaml): the page's place while the narration plays on, from the power button.
// The voice goes on, the page is not drawn (the place followed quietly: narratedPage, markLines), and Back to book, or
// the power button again, shows the page where the voice is, read-along going on.
type listenView struct {
	boxes map[string]image.Rectangle
	shown string      // what its changing lines said when drawn (the chapter, minutes left, Stop after, playing): drawn again when it changes
	img   *image.RGBA // the screen as last drawn: only what changed is refreshed
	lit   int         // the light's level before the screen was shown, put back with the page (0: it was off)
}

// listeningNow is what the Listening screen shows now.
func (s *session) listeningNow() ui.Listening {
	r, t := s.r, s.r.pub.Manifest.Metadata.Title()
	l := ui.Listening{Title: t, Dir: map[bool]string{true: "rtl", false: "ltr"}[r.rtl], Lang: s.langCode, Playing: s.nar != nil}
	if c := r.chapter(s.toc); c >= 0 {
		l.Chapter = s.toc[c].title
	}
	i := s.playingAt()
	if i < 0 {
		i = s.resumeAt
	}
	if i >= 0 {
		l.Share, l.MinutesLeft = shareOfDoc(s.narration, i), int(leftInDoc(s.narration, i)/s.speed()/60+0.5)
	}
	l.StopsIn = s.stopAfter.minutesLeft(time.Now())
	return l
}

// showListening puts the Listening screen in the page's place: anything open over the page closed, the underline let go.
func (s *session) showListening() {
	s.closeContents()
	s.mn, s.sel, s.nav, s.sheet, s.list, s.tabs, s.alone = nil, nil, nil, nil, nil, nil, false
	if s.nar != nil {
		s.nar.bars, s.nar.turn = nil, nil
	}
	s.ls = &listenView{}
	fmt.Println("listening: shown")
	s.drawListening(true)
	// the light off once the screen is drawn (2026-12-13, the maintainer), back on with the page; a sleep in between finds
	// it off and leaves it off
	if level, _, ok := s.rd.dev.Light(); ok && level > 0 {
		s.ls.lit = level
		s.rd.dev.Screen.Wait()
		s.rd.dev.SetLight(0)
		fmt.Println("listening: light off")
	}
}

// drawListening draws the Listening screen: whole (a flash: from the page, or back from sleep), else only when what it
// says has changed (a minute gone, played or paused).
func (s *session) drawListening(whole bool) {
	if s.ls == nil {
		return
	}
	l := s.listeningNow()
	now := fmt.Sprint(l.Chapter, l.MinutesLeft, l.StopsIn, l.Playing, l.Share > 0)
	if !whole && now == s.ls.shown {
		return
	}
	s.ls.shown = now
	// the cover as the library's tile has it (whatever Settings' Sleep screen says): the sleep screen's, made at the
	// screen's size, when there is one; else the tile's picture; else its words
	b := s.rd.chosen
	if b.Hash != s.r.hash {
		b = library.Book{Hash: s.r.hash, Title: l.Title, Lang: s.langCode}
	}
	var cover image.Image
	for _, f := range []string{library.SleepCoverFile(s.rd.dir, b.Hash), library.CoverFile(s.rd.dir, b.Hash)} {
		if c, err := library.ReadCover(f); err == nil && s.set.Cover[b.ID] != "words" {
			cover = c.RGBA()
			break
		}
	}
	book := shownBook(b)
	W, H := s.scr.W, s.scr.H
	img, boxes := ui.DrawListening(cover, book, l, s.scr.Inverted(), s.rd.fonts, W, H)
	s.ls.boxes = boxes
	if whole || s.ls.img == nil {
		s.scr.ShowRGBA(img, img.Rect, device.WfGC16, true)
	} else if r := changed(s.ls.img, img); !r.Empty() { // only the lines that changed (a minute, Play's icon, the chapter)
		s.scr.ShowRGBA(img, r, device.WfREAGL, false)
	}
	s.ls.img = img
}

// changed is the smallest rectangle holding every pixel that differs between a and b (the same size); empty if none.
func changed(a, b *image.RGBA) image.Rectangle {
	if a.Rect != b.Rect {
		return b.Rect
	}
	r := image.Rectangle{}
	w := b.Rect.Dx()
	for y := 0; y < b.Rect.Dy(); y++ {
		row := y * b.Stride
		for x := 0; x < w; x++ {
			i := row + x*4
			if a.Pix[i] != b.Pix[i] || a.Pix[i+1] != b.Pix[i+1] || a.Pix[i+2] != b.Pix[i+2] {
				r = r.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return r
}

// inListening answers a tap on the Listening screen, or a hold: on 15 s back or on, the previous or next chapter.
func (s *session) inListening(g device.Gesture) {
	if g.Swipe || g.Hold != device.NotHeld && g.Hold != device.Held {
		return
	}
	s.listenAct(ui.ButtonAt(s.ls.boxes, g.X, g.Y), g.Hold == device.Held, g.X)
}

// listenButton answers a page button on the Listening screen as its 15 s buttons: forward 15 s on, back 15 s back;
// held, the next or previous chapter, as a held page button turns chapters on a page.
func (s *session) listenButton(b int, held bool) {
	id := "listening-back"
	if b > 0 {
		id = "listening-on"
	}
	s.listenAct(id, held, 0)
}

// listenAct does what the Listening screen's control id does: held (15 s back or on), a chapter; x is where its
// progress was tapped.
func (s *session) listenAct(id string, held bool, x int) {
	if id == "" || held && id != "listening-back" && id != "listening-on" {
		return
	}
	if s.nar == nil && id != "listening-page" && s.dev.Headphones() == "" {
		// to play with no headphones (gone while asleep, or switched off): the page and its Listen tab, to connect
		// them, as a speaker tapped without them (canSay)
		fmt.Println("listening: no headphones, the Listen tab")
		s.backToBook()
		s.canSay()
		return
	}
	switch id {
	case "listening-play":
		if s.nar != nil {
			s.silence()
		} else if !s.resume() {
			return
		}
	case "listening-back", "listening-on":
		forward := id == "listening-on"
		if !held {
			s.skip(map[bool]float64{true: 15, false: -15}[forward])
			break
		}
		switch i := s.playingAt(); {
		case i >= 0:
			s.playOn(chapterFrom(s.narration, i, forward))
		case s.resumeAt >= 0:
			s.resumeAt = chapterFrom(s.narration, s.resumeAt, forward)
		}
		fmt.Println("listening: chapter", map[bool]string{true: "next", false: "back"}[forward])
	case "listening-page":
		s.backToBook()
		return
	case "listening-progress": // the share of the chapter tapped
		b := s.ls.boxes[id]
		share := float64(x-b.Min.X) / float64(max(b.Dx(), 1))
		switch i := s.playingAt(); {
		case i >= 0:
			s.playOn(cueAtShare(s.narration, i, share))
		case s.resumeAt >= 0:
			s.resumeAt = cueAtShare(s.narration, s.resumeAt, share)
		}
	default:
		return
	}
	fmt.Println("listening:", map[bool]string{true: "playing", false: "paused"}[s.nar != nil])
	s.drawListening(false)
}

// backToBook takes the Listening screen away: the page where the voice is (or was) shown whole, read-along going on.
func (s *session) backToBook() {
	if s.ls.lit > 0 {
		s.rd.dev.SetLight(s.ls.lit)
		fmt.Println("listening: light back on")
	}
	s.ls = nil
	fmt.Println("listening: back to the book")
	r := s.r
	first, _ := r.book.Layout(r.doc)
	s.shown = s.rd.pages.get(r, r.doc, r.at, first+r.at)
	s.rd.pages.touch(s.shown)
	s.turns = 0
	s.showPage(device.WfGC16, true)
}

// speed is the book's narration speed (Speed in the Listen tab): 1 until it is set.
func (s *session) speed() float64 {
	if v, ok := s.set.Speed[s.r.key]; ok && slices.Contains(speedChoices, v) {
		return v
	}
	return 1
}

// stepSpeed moves the book's speed step choices along speedChoices (0: as it is), kept for the book; its choice now, as
// Speed shows it. Set before Play (the Listen tab closes as the narration starts): the next narration plays at it.
func (s *session) stepSpeed(step int) float64 {
	v := s.speed()
	if step == 0 {
		return v
	}
	i := slices.Index(speedChoices, v)
	i = min(max(i+step, 0), len(speedChoices)-1)
	if speedChoices[i] == v {
		return v
	}
	v = speedChoices[i]
	if s.set.Speed == nil {
		s.set.Speed = map[string]float64{}
	}
	if v == 1 {
		delete(s.set.Speed, s.r.key)
	} else {
		s.set.Speed[s.r.key] = v
	}
	s.set.save(s.rd.dir)
	fmt.Printf("speed: %g\n", v)
	return v
}

// stopChoices are Stop after's choices, as ui.Sound.Stop has them: off, minutes, the chapter's end (-1).
var stopChoices = []int{0, 15, 30, 60, -1}

// stepStop moves Stop after step choices along stopChoices (0: as it is), set from now (minutes) or at the end of the
// chapter of the word being said, or where it was stopped; its choice now (ui.Sound.Stop).
func (s *session) stepStop(step int) int {
	if step == 0 {
		return s.stopChoice
	}
	i := max(0, slices.Index(stopChoices, s.stopChoice))
	i = min(max(i+step, 0), len(stopChoices)-1)
	s.stopChoice = stopChoices[i]
	switch w := s.playingAt(); {
	case s.stopChoice == 0:
		s.stopAfter = stopAfter{}
	case s.stopChoice > 0:
		s.stopAfter = stopIn(time.Now(), time.Duration(s.stopChoice)*time.Minute)
	case w >= 0:
		s.stopAfter = stopAtChapterEnd(s.narration, w)
	default:
		s.stopAfter = stopAtChapterEnd(s.narration, max(s.resumeAt, 0))
	}
	fmt.Println("stop after:", s.stopChoice)
	return s.stopChoice
}
