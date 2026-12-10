package ui

import (
	"html/template"

	blitz "shamsainkengine"
)

// Note is a book's note shown in place (DrawNote): its HTML, cleaned (only text and simple inline marks, reader's
// booknote.go), and its direction ("auto" when the book says none) and language ("" when the book says none).
type Note struct {
	HTML      template.HTML
	Dir, Lang string
}

// DrawNote draws a note (templates/note.html) in a card w px wide, at most h px high (a longer note is cut there).
func DrawNote(n Note, fonts *blitz.Fonts, w, h int) *Panel {
	if n.Dir == "" {
		n.Dir = "auto"
	}
	html, ids := render("note.html", n)
	return drawPanelIn(html, ids, "note", fonts, w, h)
}
