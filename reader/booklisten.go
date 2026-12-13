package main

import (
	"fmt"
	"time"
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
	if s.nar != nil {
		s.silence()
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
