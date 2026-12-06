package ui

import blitz "shamsainkengine"

// Sound is what the Sound panel shows.
type Sound struct {
	Connected bool   // headphones connected: the volume and Disconnect; else Connect
	Volume    int    // the narration's volume, per cent
	Paired    bool   // a pair to connect (the one used last); none: a line saying to pair one
	State     string // while not connected: "" (Connect alone), "connecting" or "failed"
	Listen    bool   // planned (2026-12-06): opened by the dock's Listen with no headphones, a line saying why over Connect
}

// DrawSound draws the Sound panel directly under the bar (under px from the top): connected, the narration's volume as
// a slider, its track alone showing it (no number), its buttons volume-dec, volume and volume-inc; not connected, the
// button connect for the pair used last (no name: most have one pair), and a line while it connects or once it failed.
func DrawSound(s Sound, under int, fonts *blitz.Fonts, w int) *Panel {
	html, ids := render("sound.html", struct {
		Sound
		VolumeShare float64
	}{s, float64(s.Volume) / 100})
	return drawPanel(html, ids, fonts, w, 600).SetY(under) // at most: cut to its buttons
}

// DrawListenSound draws the Sound panel as Listen opens it (planned, 2026-12-06: the bar's headphones gone), at the
// bottom of a screen h px high in the dock's place: with no headphones connected, a line saying so over Connect; the
// narration starts once they are.
func DrawListenSound(s Sound, fonts *blitz.Fonts, w, h int) *Panel {
	s.Listen = true
	html, ids := render("sound.html", struct {
		Sound
		VolumeShare float64
	}{s, float64(s.Volume) / 100})
	return atBottom(drawPanel(html, ids, fonts, w, 600), h)
}
