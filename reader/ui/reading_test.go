//go:build blitz

package ui

import (
	"image"
	"image/png"
	"os"
	"testing"

	blitz "shamsainkengine"
)

// Every button of the Text sheet is found, on the panel, apart from the others, on both its tabs. FONTS: a fallback
// fonts folder (as on the device); MENU_PNG: where to write the sheet's Page tab, the buttons framed, to look at.
func TestText(t *testing.T) {
	var fonts *blitz.Fonts
	if d := os.Getenv("FONTS"); d != "" {
		fonts = blitz.LoadFonts(d)
	}
	const w, h = 1236, 1648
	var m *Panel
	for tab, want := range map[string][]string{"text": textIDs, "page": pageIDs} {
		m = DrawText(Text{Tab: tab, FontSize: 50, LineHeight: 1.35, Lines: 1.16, Margin: 60, Dir: "rtl"}, fonts, w, h)
		if r := m.Rect(); r.Max.Y != h || r.Min.Y <= h/3 {
			t.Errorf("%s: sheet at %v, want at the bottom of %d", tab, r, h)
		}
		for _, id := range want {
			r, ok := m.buttons[id]
			if !ok || r.Empty() || !r.In(m.img.Bounds()) {
				t.Errorf("%s: %s: %v (found %v)", tab, id, r, ok)
			}
			for other, q := range m.buttons {
				// a bar's segments share their border, no more
				if o := r.Intersect(q); other != id && !o.Empty() && min(o.Dx(), o.Dy()) > 3 {
					t.Errorf("%s: %s overlaps %s", tab, id, other)
				}
			}
		}
	}
	m = DrawText(Text{Tab: "page", FontSize: 50, Lines: 1.16, Margin: 60, Dir: "rtl"}, fonts, w, h)
	// a tap goes to the button under it, or the nearest: on either side of a shared border, near a button, not far
	rtl, ltr := m.buttons["dir-rtl"], m.buttons["dir-ltr"]
	mid := (rtl.Min.Y+rtl.Max.Y)/2 + m.y0
	for _, c := range []struct {
		x, y int
		id   string
	}{{(rtl.Min.X + rtl.Max.X) / 2, mid, "dir-rtl"}, {ltr.Min.X - 3, mid, "dir-rtl"}, {rtl.Max.X + 2, mid, "dir-ltr"},
		{ltr.Max.X + 10, mid, "dir-ltr"}, {ltr.Max.X + 40, mid, ""}} {
		if got := m.At(c.x, c.y); got != c.id {
			t.Errorf("tap at (%d, %d): %q, want %q", c.x, c.y, got, c.id)
		}
	}
	if p := os.Getenv("MENU_PNG"); p != "" {
		img := image.NewGray(m.img.Bounds())
		copy(img.Pix, m.img.Pix)
		for _, r := range m.buttons {
			for x := r.Min.X; x < r.Max.X; x++ {
				img.Pix[r.Min.Y*img.Stride+x], img.Pix[(r.Max.Y-1)*img.Stride+x] = 128, 128
			}
		}
		f, _ := os.Create(p)
		defer f.Close()
		png.Encode(f, img)
	}
}

// The buttons the sheet's two tabs and the dock are expected to have.
var textIDs = []string{"tab-text", "tab-page", "size-dec", "size-inc", "lines-dec", "lines-inc", "margin-dec", "margin-inc",
	"reset"}
var pageIDs = []string{"tab-text", "tab-page", "dir-", "dir-rtl", "dir-ltr", "reset"}
var dockIDs = []string{"chapter-prev", "progress", "chapter-next", "back"}

// The dock's Navigation tab has its buttons, found on it, at the bottom of the screen; the way back only after a jump.
func TestDock(t *testing.T) {
	var fonts *blitz.Fonts
	if d := os.Getenv("FONTS"); d != "" {
		fonts = blitz.LoadFonts(d)
	}
	const w, h = 1236, 1648
	p := Progress{Chapter: "a chapter's title", At: 3, Of: 12, Page: 40, Total: 160, Share: 0.25, Back: 7, Ticks: []float64{0.5}}
	dock := DrawDock(p, fonts, w, h)
	for _, id := range dockIDs {
		if b, ok := dock.buttons[id]; !ok || b.Empty() {
			t.Errorf("button %s not on the dock", id)
		}
	}
	if r := dock.Rect(); r.Max.Y != h {
		t.Errorf("dock at %v, want at the bottom of %d", r, h)
	}
	// in a right-to-left book the previous chapter's arrow is at the right
	p.RTL, p.Back = true, 0
	dock = DrawDock(p, fonts, w, h)
	if prev, next := dock.buttons["chapter-prev"], dock.buttons["chapter-next"]; prev.Min.X <= next.Min.X {
		t.Errorf("rtl: previous at %v, next at %v", prev, next)
	}
	if _, ok := dock.buttons["back"]; ok {
		t.Error("back on the dock without a jump")
	}
}

// The dock's tabs: at the bottom of the screen, in the same places left to right in every language, Listen there but
// not a tab (no-narration) in a book with no narration; stacked under a tab, their buttons found where they are.
func TestTabs(t *testing.T) {
	var fonts *blitz.Fonts
	if d := os.Getenv("FONTS"); d != "" {
		fonts = blitz.LoadFonts(d)
	}
	const w, h = 1236, 1648
	defer SetLanguage("en")
	for _, code := range []string{"en", "fa"} {
		SetLanguage(code)
		tabs := DrawTabs("progress", true, fonts, w, h)
		if r := tabs.Rect(); r.Max.Y != h {
			t.Errorf("%s: tabs at %v, want at the bottom of %d", code, r, h)
		}
		x := -1
		for _, id := range []string{"dock-progress", "contents", "text", "read-aloud"} {
			b, ok := tabs.buttons[id]
			if !ok || b.Empty() {
				t.Fatalf("%s: tab %s not drawn", code, id)
			}
			if b.Min.X <= x {
				t.Errorf("%s: tab %s at %v, not right of the one before", code, id, b)
			}
			x = b.Min.X
		}
		if _, ok := DrawTabs("progress", false, fonts, w, h).buttons["no-narration"]; !ok {
			t.Errorf("%s: no no-narration tab in a book with no narration", code)
		}
	}
	tabs := DrawTabs("text", true, fonts, w, h)
	m := Stack(DrawText(Text{Tab: "text", FontSize: 50, Lines: 1.16, Margin: 60}, fonts, w, tabs.Rect().Min.Y), tabs)
	if r := m.Rect(); r.Max.Y != h {
		t.Errorf("stacked at %v, want at the bottom of %d", r, h)
	}
	if got, want := m.Box("read-aloud"), tabs.Box("read-aloud"); got != want {
		t.Errorf("Listen stacked at %v, want %v", got, want)
	}
	if b := m.Box("size-inc"); b.Max.Y > tabs.Rect().Min.Y {
		t.Errorf("Text's size-inc at %v, under the tabs' top %d", b, tabs.Rect().Min.Y)
	}
}

// The Light panel has its buttons, and a tap along a slider's track gives its share, from the start side.
func TestLight(t *testing.T) {
	var fonts *blitz.Fonts
	if d := os.Getenv("FONTS"); d != "" {
		fonts = blitz.LoadFonts(d)
	}
	m := DrawLight(Light{Level: 40, Warmth: 3, WarmMax: 10}, 160, fonts, 1236)
	for _, id := range []string{"light-dec", "light", "light-inc", "warmth-dec", "warmth", "warmth-inc", "clean"} {
		if b, ok := m.buttons[id]; !ok || b.Empty() {
			t.Errorf("button %s not on the Light panel", id)
		}
	}
	r := m.Box("light")
	if s := m.ShareAt("light", r.Min.X+r.Dx()/4, false); s < 0.2 || s > 0.3 {
		t.Errorf("a quarter along the track: %.2f", s)
	}
	if s := m.ShareAt("light", r.Min.X+r.Dx()/4, true); s < 0.7 || s > 0.8 {
		t.Errorf("a quarter along the track, right to left: %.2f", s)
	}
	if r.Min.Y < 160 {
		t.Errorf("the panel's track at %v, over the bar", r)
	}
}

// The highlight's menu has the entries asked for, apart, on it: Highlight or Remove highlight, and Listen from here
// for a narrated book.
func TestHighlightMenu(t *testing.T) {
	var fonts *blitz.Fonts
	if d := os.Getenv("FONTS"); d != "" {
		fonts = blitz.LoadFonts(d)
	}
	for _, c := range []struct {
		made, narrated bool
		want           []string
	}{{false, false, []string{"hl-make"}}, {false, true, []string{"hl-make", "hl-listen"}},
		{true, false, []string{"hl-remove"}}, {true, true, []string{"hl-remove", "hl-listen"}}} {
		m := DrawHighlightMenu(c.made, c.narrated, nil, fonts, 1236)
		if len(m.buttons) != len(c.want) {
			t.Errorf("%+v: buttons %v", c, m.buttons)
		}
		for i, id := range c.want {
			r := m.buttons[id]
			if r.Empty() || !r.In(m.img.Bounds()) || i > 0 && r.Overlaps(m.buttons[c.want[0]]) {
				t.Errorf("%+v: %s at %v (panel %v)", c, id, r, m.img.Bounds())
			}
		}
	}
}

// The Text tab opened for the first time (no view chosen yet) shows the Text view with its segment chosen, the same
// pixels as when Text was tapped (2026-12-06: neither segment was filled).
func TestTextFirstOpened(t *testing.T) {
	const w, h = 1236, 1648
	first := DrawText(Text{FontSize: 50, Lines: 1.16, Margin: 60}, nil, w, h)
	text := DrawText(Text{Tab: "text", FontSize: 50, Lines: 1.16, Margin: 60}, nil, w, h)
	if string(first.img.Pix) != string(text.img.Pix) {
		t.Error("the Text tab first opened is not drawn as its Text view chosen")
	}
}
