package main

import (
	"testing"

	"github.com/readium/go-toolkit/pkg/manifest"
)

func TestBookLanguage(t *testing.T) {
	for _, c := range []struct {
		langs []string
		title string
		want  string
	}{
		{[]string{"fa"}, "x", "fa"}, {[]string{"fa-IR"}, "x", "fa"}, {[]string{"per"}, "x", "fa"}, {[]string{"en", "fa"}, "x", "fa"},
		{[]string{"en-GB"}, "x", "en"}, {[]string{"de"}, "x", "de"}, {nil, "x", ""}, {nil, "رود کم‌آب", "fa"},
		{[]string{"en"}, "رود کم‌آب", "en"},
	} {
		if got := bookLanguage(c.langs, c.title); got != c.want {
			t.Errorf("bookLanguage(%v, %q) = %q, want %q", c.langs, c.title, got, c.want)
		}
	}
}

// The sleep timeout's stepper goes through the choices and stops at both ends; 60 is the longest (no never since 2026-11-07).
func TestNextSleep(t *testing.T) {
	for _, c := range []struct {
		cur    int
		longer bool
		want   int
	}{{10, true, 15}, {10, false, 5}, {5, false, 5}, {60, true, 60}, {60, false, 30}, {0, true, 15}, {7, true, 15}} {
		if got := nextSleep(c.cur, c.longer); got != c.want {
			t.Errorf("nextSleep(%d, %v) = %d, want %d", c.cur, c.longer, got, c.want)
		}
	}
}

// The line spacing steps by 0.1 from wherever it is, so a step back undoes a step.
func TestNextLines(t *testing.T) {
	for _, c := range []struct {
		set, book float32
		wider     bool
		want      float32
	}{
		{0, 1.9, true, 2}, {2, 1.9, false, 1.9}, {0, 1.16, true, 1.26}, {1.26, 1.16, false, 1.16},
		{1.75, 1.75, true, 1.85}, {1.85, 1.85, false, 1.75}, {3, 1.9, true, 3}, {0.8, 1.9, false, 0.8}, {0, 0, true, 1.3},
	} {
		if got := nextLines(c.set, c.book, c.wider); got != c.want {
			t.Errorf("nextLines(%g, %g, %v) = %g, want %g", c.set, c.book, c.wider, got, c.want)
		}
	}
}

// A book's direction: stated, else from its one language, Urdu and Yiddish included (Readium's rule has only ar, fa, he).
// A book's row in the library and the catalogues: right to left for every language written so, not only Farsi.
func TestWrittenRTL(t *testing.T) {
	for _, c := range []struct {
		lang string
		want bool
	}{
		{"fa", true}, {"fa-IR", true}, {"ar", true}, {"ur", true}, {"he", true}, {"HE-il", true}, {"yi", true},
		{"en", false}, {"en-GB", false}, {"de", false}, {"", false},
	} {
		if got := writtenRTL(c.lang); got != c.want {
			t.Errorf("writtenRTL(%q) = %v, want %v", c.lang, got, c.want)
		}
	}
}

func TestReadsRTL(t *testing.T) {
	for _, c := range []struct {
		prog  manifest.ReadingProgression
		langs []string
		want  bool
	}{
		{manifest.None, []string{"fa"}, true}, {manifest.None, []string{"ur"}, true}, {manifest.None, []string{"yi"}, true},
		{manifest.None, []string{"ps-AF"}, true}, {manifest.None, []string{"he"}, true}, {manifest.None, []string{"en"}, false},
		{manifest.None, nil, false}, {manifest.None, []string{"ur", "en"}, false},
		{manifest.LTR, []string{"ur"}, false}, {manifest.RTL, []string{"en"}, true},
	} {
		if got := readsRTL(manifest.Metadata{ReadingProgression: c.prog, Languages: c.langs}); got != c.want {
			t.Errorf("readsRTL(%q, %v) = %v, want %v", c.prog, c.langs, got, c.want)
		}
	}
}

// A book's text takes its direction from its one language, never from its page order (an English manga).
func TestWritesRTL(t *testing.T) {
	for _, c := range []struct {
		prog  manifest.ReadingProgression
		langs []string
		want  bool
	}{
		{manifest.None, []string{"ur"}, true},
		{manifest.LTR, []string{"he-IL"}, true},
		{manifest.RTL, []string{"en"}, false},
		{manifest.None, []string{"ar", "en"}, false},
		{manifest.None, nil, false},
	} {
		if got := writesRTL(manifest.Metadata{ReadingProgression: c.prog, Languages: c.langs}); got != c.want {
			t.Errorf("writesRTL(%q, %v) = %v, want %v", c.prog, c.langs, got, c.want)
		}
	}
}
