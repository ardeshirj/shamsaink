package ui

import blitz "shamsainkengine"

// DrawLight draws the Light panel directly under the bar (under px from the top): the light's level (per cent) and its
// warmth (0 to warmMax) as sliders, their tracks alone showing them (no numbers), and the button to clean the screen.
// Its buttons: light-dec, light, light-inc, warmth-dec, warmth, warmth-inc, dark (the Dark mode switch; dark says
// whether it is on) and clean.
func DrawLight(level, warmth, warmMax int, dark bool, under int, fonts *blitz.Fonts, w int) *Panel {
	return DrawLightCleaning(level, warmth, warmMax, dark, nil, under, fonts, w)
}

// DrawLightCleaning is DrawLight with, when clean is not nil, the screen's automatic cleaning under the button that
// cleans it now: page turns between cleanings in light mode and in dark, each a stepper (clean-light-dec and -inc,
// clean-dark-dec and -inc). Planned (2026-12-06, not used by the reader yet): in place of Reading settings behind a
// book's menu.
func DrawLightCleaning(level, warmth, warmMax int, dark bool, clean *ReadingSettings, under int, fonts *blitz.Fonts, w int) *Panel {
	html, ids := render("light.html", struct {
		LevelShare, WarmthShare float64
		Dark, Clean             bool
		CleanLight, CleanDark   string
	}{float64(level) / 100, float64(warmth) / float64(max(warmMax, 1)), dark, clean != nil, cleanEvery(clean, false), cleanEvery(clean, true)})
	h := 900
	if clean != nil {
		h = 1300 // the cleaning's rows below
	}
	return drawPanel(html, ids, fonts, w, h).SetY(under) // at most (Farsi's lines are taller): cut to its buttons
}
