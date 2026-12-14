package main

import (
	"cmp"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"shamsainkreader/device"
	"shamsainkreader/files"
	"shamsainkreader/ui"

	blitz "shamsainkengine"
)

// The settings, in DIR/settings.json: text size, line spacing and margins for every book, the page direction by book.
type settings struct {
	FontSize   float32           `json:"font_size"`           // px
	LineHeight float32           `json:"line_height"`         // as CSS's unitless line-height over the book's own; 0: the book's
	Margin     int               `json:"margin"`              // px
	LeadMs     int               `json:"lead_ms"`             // read-along: the words underlined this much after the sound starts, for the headphones' own delay
	Direction  map[string]string `json:"direction,omitempty"` // by book (its ID in the library): "rtl" or "ltr"
	Cover      map[string]string `json:"cover,omitempty"`     // by book (its ID): "words" for its cover of words in place of its picture (its dialog, 2026-11-23)
	// Minutes untouched before the device is put to sleep (device.SleepMinutes; one not among them, such as the 0 that
	// was never until 2026-11-07, read as the default).
	SleepMin int `json:"sleep_min"`
	// Dark mode as chosen in the Light panel; none until it is chosen there, and then the device's own mode is followed
	// at each start (startDark), so the reader opens as the device looks: the Kindle's Dark Mode; the Kobo has none
	// outside its books, so light (2026-11-21). Under the key "dark", as before: a file from before, with "dark": true,
	// keeps its dark; one without it follows the device.
	DarkChoice *bool `json:"dark,omitempty"`
	// The sleep screen (Settings' Sleep screen): the book's cover (Cover: the open book's, in the library the last read;
	// sleepcover.go), else the sleep folder's screens (Custom, the default).
	SleepCover bool `json:"sleep_cover,omitempty"`
	// The page buttons swapped (the lower goes back): off by default, the lower button forward.
	ReverseButtons bool `json:"reverse_buttons,omitempty"`
	// Clean the screen (a full refresh with its flash) every this many page turns, one count for light mode (none at first)
	// and one for dark, where ghosting shows most (0: never). A choice of cleanSteps, set in Settings.
	CleanLight int `json:"clean_light"`
	CleanDark  int `json:"clean_dark"`
	// The front light (panellight.go), as last set in the reader's Light panel: its level (0 to 100) and warmth (0 to 10);
	// none until it is set there, and then the light is left as Kobo's interface had it.
	Light  *int `json:"light,omitempty"`
	Warmth *int `json:"warmth,omitempty"`
	// The narration's volume (panelsound.go), per cent (minVolume to 100), by the headphones' Bluetooth address, as set in the
	// Sound panel; 100 for a pair never set.
	Volume map[string]int `json:"volume,omitempty"`
	// The headphones connected last (their Bluetooth address): the pair the Sound panel's Connect connects.
	LastPhones string `json:"last_headphones,omitempty"`
	// The narration's speed by book (its ID), as set in the Listen tab (one of speedChoices); none: as recorded.
	Speed map[string]float64 `json:"speed,omitempty"`
}

// defaults are the settings before any is set (the environment's, else the reader's own).
func defaults() *settings {
	f := func(s string) float32 { v, _ := strconv.ParseFloat(s, 32); return float32(v) }
	return &settings{FontSize: f(fontSize), LineHeight: f(lineHeight), Margin: atoi(margin), LeadMs: atoi(leadMs), SleepMin: int(device.DefaultSleepAfter / time.Minute), CleanDark: 5}
}

func loadSettings(dir string) *settings {
	s := defaults()
	if b, err := os.ReadFile(filepath.Join(dir, "settings.json")); err == nil {
		json.Unmarshal(b, s)
	}
	if !slices.Contains(device.SleepMinutes, s.SleepMin) {
		s.SleepMin = int(device.DefaultSleepAfter / time.Minute)
	}
	return s
}

func (s *settings) save(dir string) {
	b, _ := json.MarshalIndent(s, "", "  ")
	files.Write(filepath.Join(dir, "settings.json"), append(b, '\n'))
}

// softenColour is how much a fixed-layout book's pictures are blurred once scaled on a colour screen, in pixels (a
// Gaussian's sigma): its colour filter shows fine grey detail (a manga's screentone) as a rainbow, and 0.8 px all but
// takes it away on the Kobo Libra Colour, less of it than Kobo's own reader shows (experiment 22). A grey screen has no
// filter, so nothing to soften.
const softenColour = 0.8

// options are the engine's page settings for a w × h screen, colour or not.
func (s *settings) options(w, h int, colour bool) blitz.Options {
	o := blitz.Options{Width: w, Height: h, Margin: s.Margin, FontSize: s.FontSize, LineHeight: s.LineHeight}
	if colour {
		o.Soften = softenColour
	}
	return o
}

// change applies a menu button's change (lines: the line spacing as laid out now); layout says whether the book must
// be laid out again.
func (s *settings) change(id, key string, lines float32) (layout bool) {
	step := func(v, by, lo, hi float32) float32 { return min(max(v+by, lo), hi) }
	switch id {
	case "size-dec", "size-inc":
		s.FontSize = step(s.FontSize, map[bool]float32{true: 2, false: -2}[id == "size-inc"], 30, 90)
	case "margin-dec", "margin-inc":
		s.Margin = int(step(float32(s.Margin), map[bool]float32{true: 10, false: -10}[id == "margin-inc"], 0, 200))
	case "lines-dec", "lines-inc":
		s.LineHeight = nextLines(s.LineHeight, lines, id == "lines-inc")
	case "reset":
		// every setting back to its default (the book's line spacing), the direction too for this book
		d := defaults()
		s.FontSize, s.LineHeight, s.Margin = d.FontSize, d.LineHeight, d.Margin
		delete(s.Direction, key)
	case "dir-", "dir-rtl", "dir-ltr":
		if s.Direction == nil {
			s.Direction = map[string]string{}
		}
		if d := strings.TrimPrefix(id, "dir-"); d != "" {
			s.Direction[key] = d
		} else {
			delete(s.Direction, key)
		}
		return false
	default:
		return false
	}
	return true
}

// startDark is dark mode at a start: as chosen in the Light panel, else the device's own (device: its Dark Mode is on).
func startDark(choice *bool, device bool) bool {
	if choice != nil {
		return *choice
	}
	return device
}

// nextLines is the line spacing a step wider or narrower than set (0: the book's own, book, measured as laid out):
// 0.1 more or less, between 0.8 and 3, kept to two decimals and not snapped to tenths, so a step back undoes a step
// from wherever it started (2026-11-07: snapped, 1.75 went to 1.8 and back to 1.7).
func nextLines(set, book float32, wider bool) float32 {
	cur := float64(cmp.Or(set, book, 1.2))
	by := map[bool]float64{true: 0.1, false: -0.1}[wider]
	return float32(math.Round(min(max(cur+by, 0.8), 3)*100) / 100)
}

// nextSleep is the sleep timeout after cur minutes, a step longer or shorter in device.SleepMinutes (it stops at both
// ends).
func nextSleep(cur int, longer bool) int {
	i := slices.Index(device.SleepMinutes, cur)
	if i < 0 {
		i = slices.Index(device.SleepMinutes, int(device.DefaultSleepAfter/time.Minute))
	}
	if longer {
		i++
	} else {
		i--
	}
	return device.SleepMinutes[max(0, min(i, len(device.SleepMinutes)-1))]
}

// cleanSteps are the page counts "Clean every" steps through (0: off).
var cleanSteps = []int{0, 3, 5, 10, 20}

// cleanEvery is how many page turns come between cleanings in the screen's mode, dark or light (0: never). Dark mode
// now is the screen's own (device.Screen.Inverted), never a copy here: each part of the reader loads its own settings.
func (s *settings) cleanEvery(dark bool) int {
	if dark {
		return s.CleanDark
	}
	return s.CleanLight
}

// stepClean applies a Settings cleaning stepper's button (clean-light-dec, clean-light-inc, clean-dark-dec, clean-dark-inc):
// that mode's count to the next or the previous of cleanSteps; false for any other id.
func (s *settings) stepClean(id string) bool {
	var p *int
	switch {
	case strings.HasPrefix(id, "clean-light-"):
		p = &s.CleanLight
	case strings.HasPrefix(id, "clean-dark-"):
		p = &s.CleanDark
	default:
		return false
	}
	if !strings.HasSuffix(id, "-dec") && !strings.HasSuffix(id, "-inc") {
		return false
	}
	i := slices.Index(cleanSteps, *p)
	if i < 0 {
		i = 0
	}
	if strings.HasSuffix(id, "-inc") {
		i++
	} else {
		i--
	}
	*p = cleanSteps[max(0, min(i, len(cleanSteps)-1))]
	return true
}

// settingsView is what the settings panel shows for set on dev.
func settingsView(set *settings, rd *reader) ui.LibrarySettings {
	return ui.LibrarySettings{SleepMin: set.SleepMin, CleanLight: set.CleanLight, CleanDark: set.CleanDark, SleepCover: set.SleepCover, HasButtons: rd.dev.HasButtons(), ReverseButtons: set.ReverseButtons, Version: version,
		Dictionaries: rd.dictLangs()}
}
