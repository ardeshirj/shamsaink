package ui

import blitz "shamsainkengine"

// Light is what the Light panel shows: the light's level (per cent) and its warmth (0 to WarmMax), and dark mode.
type Light struct {
	Level, Warmth, WarmMax int
	Dark                   bool
}

// DrawLight draws the Light panel directly under the bar (under px from the top): the light's level and its warmth as
// sliders, their tracks alone showing them (no numbers), Dark mode and the button to clean the screen (the cleaning done
// on its own is in Settings). Its buttons: light-dec, light, light-inc, warmth-dec, warmth, warmth-inc, dark, clean.
func DrawLight(l Light, under int, fonts *blitz.Fonts, w int) *Panel {
	html, ids := render("light.html", struct {
		LevelShare, WarmthShare float64
		Dark                    bool
	}{float64(l.Level) / 100, float64(l.Warmth) / float64(max(l.WarmMax, 1)), l.Dark})
	return drawPanel(html, ids, fonts, w, 1300).SetY(under) // at most (Farsi's lines are taller): cut to its buttons
}
