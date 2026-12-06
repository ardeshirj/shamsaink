package ui

import (
	"fmt"

	blitz "shamsainkengine"
)

// An entry of the table of contents as shown: its title and how deep it is.
type Entry struct {
	Title string
	Depth int
}

// The table of contents as shown, the dock's Contents tab (2026-12-06; before, a screen of its own with a way back):
// the bar over it, the dock's tabs under it, and the list between them (a List: laid out and paginated by
// the engine, right to left for a right-to-left book, each entry's page and box on it), without a pager.
type Contents struct{ *List }

// The list's entries as the template draws them: Pad is the indent in em.
type contentsEntry struct {
	ID, Pad, Title string
	Cur            bool
}

type contentsData struct {
	Dir     string
	Entries []contentsEntry
}

// NewContents lays out the table of contents es between the bar head and the dock's tabs foot (DrawTabs), entry cur
// (-1: none) marked and its page shown first.
func NewContents(es []Entry, cur int, rtl bool, head, foot *Panel, fonts *blitz.Fonts, w, h int) *Contents {
	d := contentsData{Dir: dirOf(rtl)}
	for i, e := range es {
		title := e.Title
		if title == "" {
			title = "…"
		}
		d.Entries = append(d.Entries, contentsEntry{ID: fmt.Sprint("e", i), Cur: i == cur,
			Pad: fmt.Sprintf("%.1f", 0.3+1.5*float64(e.Depth)), Title: title})
	}
	html, _ := render("contents.html", d)
	return &Contents{newList(head, foot, html, len(es), cur, false, rtl, fonts, w, h)}
}
