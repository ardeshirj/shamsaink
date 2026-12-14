package ui

import (
	"fmt"
	"strconv"
	"strings"

	blitz "shamsainkengine"
)

// Sound is what the Listen sheet shows.
type Sound struct {
	Connected bool    // headphones connected: Play, the volume and Disconnect; else Connect
	Volume    int     // the narration's volume, per cent
	Paired    bool    // a pair to connect (the one used last); none: a line saying to pair one
	State     string  // while not connected: "" (Connect alone), "connecting" or "failed"
	StopRow   bool    // Stop after's row and Speed's (2026-12-12), while connected
	Stop      int     // Stop after: 0 off, -1 the chapter's end, else minutes
	Speed     float64 // the narration's speed (1: as recorded), drawn as 1.25×
	Note      string  // planned (2026-12-12): the word of a grey line under Play (play-asleep, play-by-chapter); "" none
}

// speedWord is a speed as Speed shows it: 1.25×, in the interface's digits and decimal separator (Farsi: ٫).
func speedWord(v float64) string {
	if v == 0 {
		v = 1
	}
	s := strconv.FormatFloat(v, 'f', -1, 64)
	if lang != "en" {
		s = strings.ReplaceAll(s, ".", "٫")
	}
	return digits(s) + "×"
}

// DrawSound draws the Listen sheet, opened by the dock's Listen in its place at the bottom of a screen h px high
// (2026-12-06: the bar's headphones gone). Connected: play, which starts the narration, then the narration's volume as a
// slider, its track alone showing it (no number; volume-dec, volume and volume-inc), and disconnect. Not connected: a
// line saying so over the button connect for the pair used last (no name: most have one pair), and a line while it
// connects or once it failed; once connected, Play.
func DrawSound(s Sound, fonts *blitz.Fonts, w, h int) *Panel {
	timer := ""
	if s.StopRow {
		switch {
		case s.Stop == 0:
			timer = word("listening-timer-off")
		case s.Stop < 0:
			timer = word("listening-timer-end")
		default:
			timer = fmt.Sprintf(word("min"), num(s.Stop))
		}
	}
	html, ids := render("sound.html", struct {
		Sound
		VolumeShare float64
		Timer       string
		Speed       string
	}{s, float64(s.Volume) / 100, timer, speedWord(s.Speed)})
	return atBottom(drawPanel(html, ids, fonts, w, 600), h) // at most: cut to its buttons
}
