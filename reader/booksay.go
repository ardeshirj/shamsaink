package main

import (
	"fmt"
	"image"
	"net/url"
	"strings"
	"time"

	"shamsainkreader/device"

	blitz "shamsainkengine"
)

// A book's own sounds by the text, played one at a time: a speaker (an <audio> on the page, drawn by its fallback
// content, its icon, as Blitz draws no player) tapped plays its clip once, through Listen's path (one player for the
// session, the headphones' own volume, the player's settling wait) as a narration of one cue, and a tap while it plays
// stops it, as it stops any narration. For a book that teaches words: a learner hears one word, as often as wanted
// (docs/ROADMAP.md, "Learn to read Persian").

// sayReach is how far from a speaker's middle a tap still takes it: 48 dp at 300 ppi, the brackets' (principles.yaml),
// as a speaker drawn at the text's size is smaller (lesson 1: 55 px at 34 px text).
const sayReach = 45

// spoken plays the speaker under a tap on the page shown, if there is one (true).
func (s *session) spoken(g device.Gesture) bool {
	file, box := s.speakerAt(g)
	if file == "" {
		return false
	}
	s.say(file, box)
	return true
}

// speakerAt is the sound of the speaker under a tap on the page shown, as a path in the book ("" for none), and its
// box: the one whose box, grown to the reach, holds the tap; of two, the nearer.
func (s *session) speakerAt(g device.Gesture) (string, image.Rectangle) {
	r := s.r
	best, box, dist := "", image.Rectangle{}, -1
	p := image.Pt(g.X, g.Y)
	for _, h := range r.book.Hits(r.page()) {
		if h.Kind != "audio" {
			continue
		}
		if !p.In(reach(h.Box)) {
			continue
		}
		if d := away(p, h.Box); dist < 0 || d < dist {
			best, box, dist = resolve(r.spine[r.doc], h.URL), h.Box, d
		}
	}
	return best, box
}

// reach is a box grown to at least sayReach on each side of its middle.
func reach(b image.Rectangle) image.Rectangle {
	c := b.Min.Add(b.Max).Div(2)
	return b.Union(image.Rect(c.X-sayReach, c.Y-sayReach, c.X+sayReach, c.Y+sayReach))
}

// away is how far p is from box b, squared: 0 inside it, else to its nearest edge, so a tap inside one link of a line of
// them (lesson 1's answer choices, short and long side by side) takes that link, never a nearer neighbour's middle.
func away(p image.Point, b image.Rectangle) int {
	dx := max(b.Min.X-p.X, 0, p.X-(b.Max.X-1))
	dy := max(b.Min.Y-p.Y, 0, p.Y-(b.Max.Y-1))
	return dx*dx + dy*dy
}

// resolve is ref, as a page's document has it, as a path in the book: against the document's own path, without a
// fragment; "" if it points outside the book.
func resolve(doc, ref string) string {
	b, err1 := url.Parse(doc)
	u, err2 := url.Parse(ref)
	if err1 != nil || err2 != nil || u.Scheme != "" || u.Host != "" {
		return ""
	}
	u = b.ResolveReference(u)
	u.Fragment, u.RawFragment, u.RawQuery = "", "", ""
	return strings.TrimPrefix(u.String(), "/")
}

// say plays file, a sound in the book, once: or, where it cannot be played, says why as Listen does (the Kindle's
// notice; the Listen tab with Connect, no headphones connected). box, if not empty, is underlined while it plays (the
// speaker tapped: what is heard, and that the tap was taken while the player wakes).
func (s *session) say(file string, box image.Rectangle) {
	t := time.Now()
	if !s.canSay() {
		return
	}
	secs, err := clipLength(s.r.read, file)
	if err != nil {
		fmt.Println("say:", err)
		return
	}
	fmt.Printf("say %s: %.2f s, its length found in %.0f ms\n", file, secs, ms(t))
	s.playCues([]cue{{doc: s.r.doc, file: file, end: secs, box: box, page: s.r.page()}}, -1, "a speaker's "+file)
}

// clipLength is a sound file's length in seconds, decoded whole (a word or a sentence: milliseconds).
func clipLength(read blitz.ReadFunc, file string) (float64, error) {
	data, err := read(file)
	if err != nil {
		return 0, err
	}
	a := blitz.OpenAudio(data)
	if a == nil {
		return 0, fmt.Errorf("%s: not decodable", file)
	}
	defer a.Close()
	rate, ch := a.Rate(), a.Channels()
	if rate <= 0 || ch <= 0 {
		return 0, fmt.Errorf("%s: no sound", file)
	}
	buf := make([]int16, 1<<16)
	n := 0
	for k := a.Read(buf); k > 0; k = a.Read(buf) {
		n += k
	}
	if n == 0 {
		return 0, fmt.Errorf("%s: no sound", file)
	}
	return float64(n) / float64(rate*ch), nil
}

// canSay says whether a sound can be played now; where it cannot, it says why as Listen does: the Kindle's notice, or,
// with no headphones connected, the bar and the dock at the Listen tab with Connect.
func (s *session) canSay() bool {
	if !s.dev.CanPlay() {
		s.notice("listen-not-here")
		return false
	}
	if s.dev.Headphones() == "" { // asked now (the state last seen lags: a speaker tapped just after they went plays into nothing)
		if s.sp.openSound() { // the bar and the dock at its Listen tab, as the page's top and Listen open them
			s.list, s.sheet, s.dockTab, s.alone = nil, nil, "listen", false
			s.drawMenu()
			s.showPage(device.WfREAGL, false)
			fmt.Println("dock: listen")
		}
		return false
	}
	return true
}

// wordCue is the narration's cue for word w of the page shown alone, its index in s.narration (-1 for none): the
// highlight menu's speaker (hl-say) plays it. A cue for w alone: one box, holding w's middle, and beside w in it
// nothing as wide as w (a ruby's reading, drawn beside its word while Blitz has no ruby, is narrower: lesson 1's
// "âb" by its word); a sentence or a paragraph has other words as wide. None while the narration is still being read.
func (s *session) wordCue(w blitz.Word) int {
	r := s.r
	if s.cued != nil {
		select {
		case cs := <-s.cued:
			s.narration, s.cued = cs, nil
		default:
			return -1
		}
	}
	mid := w.Box.Min.Add(w.Box.Max).Div(2)
	page := r.page()
	for i, c := range s.narration {
		if c.doc < r.doc {
			continue
		}
		if c.doc > r.doc {
			break
		}
		p, boxes := r.book.Find(c.doc, c.id)
		if p > page {
			break
		}
		if p < page || len(boxes) != 1 || !mid.In(boxes[0]) {
			continue
		}
		others := 0
		for _, x := range r.book.Words(page) {
			if m := x.Box.Min.Add(x.Box.Max).Div(2); m.In(boxes[0]) && x.Box != w.Box {
				others += x.Box.Dx()
			}
		}
		if others < w.Box.Dx() {
			return i
		}
	}
	return -1
}

// sayWord plays the narration's cue i, a word alone, once, the word underlined (the highlight menu's speaker).
func (s *session) sayWord(i int) {
	if i < 0 || i >= len(s.narration) || !s.canSay() {
		return
	}
	c := s.narration[i]
	s.playCues([]cue{c}, -1, fmt.Sprintf("the word %d", i))
}
