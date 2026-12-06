// Package ui draws the reader's panels: the bar, the dock and the Text sheet at the bottom, the panel for removing a highlight, the table of
// contents and the opening screen. Each is HTML (templates/) drawn by the engine; the reader (package main) hands
// this package plain data and gets pictures and the places of buttons back.
package ui

import (
	"embed"
	"fmt"
	"html/template"
	"image"
	"path"
	"strings"
	"time"
	"unicode"
)

// The panels' HTML is in templates/: the shared rules (ui.css), the pieces (components.html) and a template for each
// panel. brand/ has the logos, icons/ the icon fonts and the names of their glyphs.
//
//go:embed templates icons words
var files embed.FS

// The icon fonts by the file name the style sheet asks for, and where each is in files.
var iconFonts = map[string]string{"Phosphor.ttf": "icons/Phosphor.ttf", "Phosphor-Bold.ttf": "icons/Phosphor-Bold.ttf",
	"Phosphor-Fill.ttf": "icons/Phosphor-Fill.ttf"}

// readFor is the engine's read function for a panel: an icon font for a path ending in its name (the style sheet's
// @font-face), html for every other path.
func readFor(html string) func(string) ([]byte, error) {
	return func(p string) ([]byte, error) {
		if f, ok := iconFonts[path.Base(p)]; ok {
			return files.ReadFile(f)
		}
		return []byte(html), nil
	}
}

// glyphs are the icons' code points by name, from icons/codepoints.txt.
var glyphs = func() map[string]rune {
	b, err := files.ReadFile("icons/codepoints.txt")
	if err != nil {
		panic(err)
	}
	m := map[string]rune{}
	for _, l := range strings.Split(string(b), "\n") {
		var name string
		var cp rune
		if n, _ := fmt.Sscanf(l, "%s %x", &name, &cp); n == 2 {
			m[name] = cp
		}
	}
	return m
}()

// glyph is the HTML of the icon name's character; an unknown name panics, so a typo is found by the tests.
func glyph(name string) template.HTML {
	cp, ok := glyphs[name]
	if !ok {
		panic(fmt.Sprintf("ui: no icon %q", name))
	}
	return template.HTML(fmt.Sprintf("&#x%x;", cp))
}

// pointing says whether an icon is an arrow that points: it is mirrored in right to left.
func pointing(name string) bool {
	switch name {
	case "arrow-left", "caret-left", "caret-right", "sign-out":
		return true
	}
	return false
}

// An icon button, as the templates draw it; On: drawn filled; Flip: mirrored in right to left (an arrow that points).
// A dropdown (components.html "dropdown", from dd): the value chosen, its own direction ("" the page's), open, and its
// label ("" none).
// A chip: one choice of a group (components.html, "chip").
type chip struct {
	ID, Label, Count string
	On, More, X      bool
}

type dropdown struct {
	ID, Value, Dir, Label string
	On                    bool
}

// A menu's row (components.html "menuitem", from mi or mit): an action with its icon, or a choice with a tick (Tick)
// shown when it is the one chosen (On); Apart: an ink line over it.
type menuItem struct {
	ID, Label, Icon string
	Tick, On, Apart bool
}

// A progress bar (components.html "progress", from pbar): filled to Share per cent from Side, Ticks where parts start.
type progressBar struct {
	ID, Share, Side string
	Ticks           []string
}

// A long list's row (components.html "listrow", from lrow): its words, its indent in em, current.
type listRow struct {
	ID, Title, Pad string
	Cur            bool
}

type iconButton struct {
	ID       string
	Glyph    template.HTML
	On, Flip bool // filled (its panel open), mirrored in right to left
}

var uiTemplates = template.Must(template.New("ui").Funcs(uiFuncs(nil)).ParseFS(files, "templates/*.html", "templates/*.css"))

// A button, as the templates draw it; On: ticked (for a choice).
// dialog is the dialog component's (components.html): a question or a notice, an optional title and note, its buttons.
type dialog struct {
	ID, Text, Title, Dir, Note string
	Icon                       string // drawn before the sentence, for a notice that says something failed (dicon)
	Bar                        string // a progress bar under the sentence, filled to this per cent ("" none; dbar)
	Lang                       template.HTMLAttr
	Buttons                    []button
}

type button struct {
	ID, Label string
	Icon      string // drawn before the label: on a dialog's main action only (btni)
	On        bool
	Count     string // shown after the label, smaller (segments)
	Dir       string // the label's own direction, "" for the page's (segments)
	Sub       string // a grey line under the label: what a setting does (switch)
	Off       bool   // drawn light: there, but what it does is not in this book (a tab's Listen with no narration)
}

// A slider: its name and value, its track (the id a tap on it gives, filled to Share per cent) between the buttons for
// less and more (id-dec and id-inc), each an icon (Less, More: their names).
type slider struct {
	Name, Value, Track, Share string
	Dec, Inc                  button
	Less, More                string
	Sized                     bool
}

// A row with a minus, a value and a plus: the buttons are name-dec and name-inc.
type stepper struct {
	Name, Value string
	Sub         string // a grey line under the name: what the setting does
	Dec, Inc    button
}

// uiFuncs are what the templates draw buttons with; each registers its button's id in ids.
func uiFuncs(ids *[]string) template.FuncMap {
	add := func(id string) string {
		if ids != nil {
			*ids = append(*ids, id)
		}
		return id
	}
	return template.FuncMap{
		"id":  add,
		"t":   word,
		"num": num,
		"icon": func(name string) template.HTML {
			if pointing(name) {
				return `<span class="i flip">` + glyph(name) + `</span>`
			}
			return `<span class="i">` + glyph(name) + `</span>`
		},
		"iconfill": func(name string) template.HTML { // the icon in the fill weight: a solid shape, as when an icon is on
			return `<span class="i on">` + glyph(name) + `</span>`
		},
		"uilang": func() string { // the interface's language for a page's lang, "" for English (the default)
			if lang == "en" {
				return ""
			}
			return lang
		},
		"rtlui":    RTL,
		"textlang": textLang,
		"textdir":  textDir,
		"ibtn": func(id, name string, on bool) iconButton {
			return iconButton{ID: add(id), Glyph: glyph(name), On: on,
				Flip: pointing(name)}
		},
		"btn": func(id, label string) button { return button{ID: add(id), Label: label} },
		"pbar": func(id, share, side string, ticks []string) progressBar {
			return progressBar{ID: add(id), Share: share, Side: side, Ticks: ticks}
		},
		"lrow": func(id, title, pad string, cur bool) listRow {
			return listRow{ID: id, Title: title, Pad: pad, Cur: cur}
		},
		"mi": func(id, icon, label string) menuItem { return menuItem{ID: add(id), Icon: icon, Label: label} },
		"mit": func(id, label string, on bool) menuItem {
			return menuItem{ID: add(id), Label: label, Tick: true, On: on}
		},
		"apart": func(m menuItem) menuItem { m.Apart = true; return m }, // an ink line over it
		"mis": func(bs []button) []menuItem { // buttons made by the program as choices, registered
			var ms []menuItem
			for _, b := range bs {
				ms = append(ms, menuItem{ID: add(b.ID), Label: b.Label, Tick: true, On: b.On})
			}
			return ms
		},
		"chip": func(id, label, count, state string) chip { // state: "" plain, "on" chosen, "more" More…, "x" removable
			return chip{ID: add(id), Label: label, Count: count, On: state == "on", More: state == "more", X: state == "x"}
		},
		"dd": func(id, value string, on bool, label ...string) dropdown { // label: what is chosen, before it
			d := dropdown{ID: add(id), Value: value, On: on}
			if len(label) > 0 {
				d.Label = label[0]
			}
			return d
		},
		"btni": func(id, icon, label string) button { // a dialog's main action: its icon, then its label
			glyph(icon) // an unknown name found here, by the tests
			return button{ID: add(id), Label: label, Icon: icon}
		},
		"dlg": func(id, text, title, dir, note string, buttons ...button) dialog { // the box's id is not a button's
			return dialog{ID: id, Text: text, Title: title, Dir: dir, Lang: textLang(title), Note: note, Buttons: buttons}
		},
		"dicon": func(icon string, d dialog) dialog { // a notice's icon, before its sentence ("": none)
			if icon != "" {
				glyph(icon)
			}
			d.Icon = icon
			return d
		},
		"dbar": func(share int, d dialog) dialog { // a progress bar, filled to share per cent (below 0: none)
			if share >= 0 {
				d.Bar = fmt.Sprint(min(share, 100))
			}
			return d
		},
		"pick": func(id, label string, on bool, about ...string) button { // about: a grey line under the label (a setting's)
			b := button{ID: add(id), Label: label, On: on}
			if len(about) > 0 {
				b.Sub = about[0]
			}
			return b
		},
		"list": func(bs ...button) []button { return bs },
		"tab": func(id, icon, label string, on, off bool) button { // a tab: its icon over its name
			return button{ID: add(id), Icon: icon, Label: label, On: on, Off: off}
		},
		"reg": func(bs []button) []button { // buttons made by the program: their ids registered
			for _, b := range bs {
				add(b.ID)
			}
			return bs
		},
		"slide": func(name, id, value string, share float64, less, more string, sized bool) slider {
			return slider{name, value, add(id), fmt.Sprintf("%.1f", 100*min(max(share, 0), 1)),
				button{ID: add(id + "-dec")}, button{ID: add(id + "-inc")}, less, more, sized}
		},
		"step": func(name, id, value string, about ...string) stepper { // about: a grey line under the name
			s := stepper{Name: name, Value: value, Dec: button{ID: add(id + "-dec"), Label: "−"}, Inc: button{ID: add(id + "-inc"), Label: "+"}}
			if len(about) > 0 {
				s.Sub = about[0]
			}
			return s
		},
	}
}

// render fills in the template name (a file of templates/) with data: the HTML, and the ids of the buttons it drew,
// which drawPanel looks for.
func render(name string, data any) (html string, ids []string) {
	t, err := uiTemplates.Clone()
	if err == nil {
		var b strings.Builder
		if err = t.Funcs(uiFuncs(&ids)).ExecuteTemplate(&b, name, data); err == nil {
			return b.String(), ids
		}
	}
	panic(fmt.Sprintf("ui/templates/%s: %v", name, err))
}

// textLang is the lang attribute for a piece of text that is not the interface's (a book's title, a chapter's): " lang=\"fa\""
// when it is in the Arabic script, so it is marked as Farsi (its direction and line breaking; the face is the interface's,
// Vazirmatn, since 2026-11-04), else nothing.
func textLang(s string) template.HTMLAttr {
	for _, r := range s {
		if unicode.Is(unicode.Arabic, r) {
			return ` lang="fa"`
		}
	}
	return ""
}

// dirOf is the HTML direction for rtl: "rtl" or "ltr".
func dirOf(rtl bool) string {
	if rtl {
		return "rtl"
	}
	return "ltr"
}

// textDir is the direction of a piece of text with no language of its own (a chapter's name): its first strong letter's,
// "rtl" in a right-to-left script (Hebrew, Arabic and their neighbours), else "ltr"; with no letter (a number alone), ""
// for none, the list's then. As HTML's dir="auto", given to the engine as a direction so the row's logical properties
// (its indent) follow it too.
func textDir(s string) string {
	for _, r := range s {
		switch {
		case r >= 0x0590 && r <= 0x08FF || r >= 0xFB1D && r <= 0xFEFF:
			return "rtl"
		case unicode.IsLetter(r):
			return "ltr"
		}
	}
	return ""
}

func union(rs []image.Rectangle) image.Rectangle {
	var u image.Rectangle
	for _, r := range rs {
		u = u.Union(r)
	}
	return u
}

func ms(t time.Time) float64 { return float64(time.Since(t).Microseconds()) / 1000 }
