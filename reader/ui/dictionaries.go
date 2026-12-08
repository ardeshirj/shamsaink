package ui

import (
	"fmt"
	"strings"

	blitz "shamsainkengine"
)

// Dictionary is one of SoheilDict's dictionaries as the Dictionaries screen lists it (planned, 2026-12-07): its
// language (the code of the books it serves: "en", "fa"), where its meanings come from (the part of its title in
// brackets: "Open English WordNet, Wikidata"), its licence's short name, its zip's size in bytes, and its state: here,
// or downloading (Share, per cent; -1 when not).
type Dictionary struct {
	Lang, Source, License string
	Size                  int64
	Here                  bool
	Share                 int
}

// DictionariesView is the Dictionaries screen: the dictionaries offered (or, SoheilDict out of reach, Unreachable and
// those here only), and the release they come from ("0.1.0"; "" while none was read yet: Loading, nothing else).
type DictionariesView struct {
	Dicts       []Dictionary
	Unreachable bool
	Loading     bool // the list being read
	Version     string
}

// DrawDictionaries lays out the Dictionaries screen (templates/dictionaries.html) under the bar, its title
// Dictionaries in the middle and × (topbar-close) at the end: a row a dictionary, Download (dictionary-get-N),
// its per cent while it downloads, or Remove (dictionary-remove-N); out of reach, Try again (dictionaries-retry). It
// fits one page (two dictionaries now): drawn as a panel the size of the screen, put over the library.
func DrawDictionaries(bar TopBar, v DictionariesView, fonts *blitz.Fonts, w, h int) *Panel {
	bar.Title, bar.Start, bar.Close, bar.Menu, bar.Shelf = word("dictionaries"), "", true, false, ""
	type row struct{ ID, Name, About, Label, Percent string }
	d := struct {
		Rows                       []row
		Unreachable, From, Loading string
	}{}
	if v.Version != "" {
		d.From = word("dictionaries-from", v.Version)
	}
	if v.Loading {
		d.Loading = word("catalogue-loading")
	}
	for i, x := range v.Dicts {
		about := []string{x.Source, x.License}
		if m := mbOf(x.Size); m != "" {
			about = append(about, m)
		}
		r := row{Name: langName(x.Lang), About: strings.Join(about, " · ")}
		switch {
		case x.Share >= 0:
			r.Percent = word("percent", num(x.Share))
		case x.Here:
			r.ID, r.Label = fmt.Sprint("dictionary-remove-", i), word("remove")
		default:
			r.ID, r.Label = fmt.Sprint("dictionary-get-", i), word("catalogue-download")
		}
		d.Rows = append(d.Rows, r)
	}
	if v.Unreachable {
		d.Unreachable = word("catalogue-unreachable", "SoheilDict")
	}
	html, ids := render("dictionaries.html", d)
	l := NewList(DrawTopBar(bar, fonts, w), html, 0, -1, false, false, fonts, w, h)
	defer l.Close()
	l.Track(ids...)
	return l.Screen()
}
