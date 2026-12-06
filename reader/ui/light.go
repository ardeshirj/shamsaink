package ui

import blitz "shamsainkengine"

// Light is what the Light panel shows: the light's level (per cent) and its warmth (0 to WarmMax), dark mode, and the
// page turns between automatic cleanings of the screen in light mode and in dark (0: never).
type Light struct {
	Level, Warmth, WarmMax int
	Dark                   bool
	CleanLight, CleanDark  int
}

// DrawLight draws the Light panel directly under the bar (under px from the top): the light's level and its warmth as
// sliders, their tracks alone showing them (no numbers), Dark mode and the button to clean the screen, and under them
// the cleaning done on its own (2026-12-06, from Reading settings), light mode and dark apart. Its buttons: light-dec,
// light, light-inc, warmth-dec, warmth, warmth-inc, dark, clean, clean-light-dec and -inc, clean-dark-dec and -inc.
func DrawLight(l Light, under int, fonts *blitz.Fonts, w int) *Panel {
	html, ids := render("light.html", struct {
		LevelShare, WarmthShare float64
		Dark                    bool
		CleanLight, CleanDark   string
	}{float64(l.Level) / 100, float64(l.Warmth) / float64(max(l.WarmMax, 1)), l.Dark, cleanEvery(l.CleanLight), cleanEvery(l.CleanDark)})
	return drawPanel(html, ids, fonts, w, 1300).SetY(under) // at most (Farsi's lines are taller): cut to its buttons
}
