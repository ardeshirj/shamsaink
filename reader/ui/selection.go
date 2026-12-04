package ui

import (
	"image"
	"slices"

	blitz "shamsainkengine"
)

// How words chosen and highlights are drawn over a book's page: a highlight's grey bands, the underline of words
// being chosen (refreshed with A2, which shows black and white only), and the handles at a selection's ends.

// Bands are the boxes to mark for the words in, one per line (the words' boxes joined, the spaces between them
// with them).
func Bands(words []blitz.Word, in func(blitz.Word) bool) []image.Rectangle {
	var out []image.Rectangle
	for _, w := range words {
		if !in(w) {
			continue
		}
		// words of one line share its top and bottom
		if i := slices.IndexFunc(out, func(r image.Rectangle) bool { return r.Min.Y == w.Box.Min.Y && r.Max.Y == w.Box.Max.Y }); i >= 0 {
			out[i] = out[i].Union(w.Box)
		} else {
			out = append(out, w.Box)
		}
	}
	return out
}

// Darken greys the boxes on the page as a highlighter would: white to light grey, black stays black.
func Darken(img *image.Gray, rs []image.Rectangle) {
	for _, r := range rs {
		r = r.Intersect(img.Rect)
		for y := r.Min.Y; y < r.Max.Y; y++ {
			row := img.Pix[y*img.Stride:]
			for x := r.Min.X; x < r.Max.X; x++ {
				row[x] = uint8(uint32(row[x]) * 13 / 16)
			}
		}
	}
}

// Underlines are the bars under bands, as words being chosen show.
func Underlines(bands []image.Rectangle) []image.Rectangle {
	out := make([]image.Rectangle, len(bands))
	for i, b := range bands {
		out[i] = image.Rect(b.Min.X, b.Max.Y-8, b.Max.X, b.Max.Y-2)
	}
	return out
}

// Fill paints the boxes black.
func Fill(img *image.Gray, rs []image.Rectangle) {
	for _, r := range rs {
		r = r.Intersect(img.Rect)
		for y := r.Min.Y; y < r.Max.Y; y++ {
			row := img.Pix[y*img.Stride:]
			for x := r.Min.X; x < r.Max.X; x++ {
				row[x] = 0
			}
		}
	}
}

// handleReach is how far around a bracket's middle a finger takes it: 90 px each way is 48 dp at 300 ppi (Material's
// touch target; WCAG 2.5.8's minimum is 24 CSS px).
const handleReach = 45

// Brackets are the marks at a selection's ends, a thick bracket the line's height at each (chosen 2026-12-03 over a disc
// above or below the line, which touched the letters of the lines next to it): at the start edge of its first word's
// box and the end edge of its last (left and right in a left-to-right book, right and left in a right-to-left one),
// their feet turned in towards the words. start and end are the areas a finger takes each by.
func Brackets(first, last image.Rectangle, rtl bool) (marks []image.Rectangle, start, end image.Rectangle) {
	ms, start := Bracket(first, rtl, true)
	me, end := Bracket(last, rtl, false)
	return append(ms, me...), start, end
}

// Bracket is one of Brackets: the start's by the word's box if start, else the end's.
func Bracket(word image.Rectangle, rtl, start bool) (marks []image.Rectangle, grab image.Rectangle) {
	x, in := word.Min.X, 1 // in: the way from the bracket into the words
	if rtl == start {      // the start's on the right of a right-to-left line, the end's on the right of a left-to-right one
		x = word.Max.X
	}
	if x == word.Max.X {
		in = -1
	}
	const thick, foot = 6, 16 // px
	top, bottom := word.Min.Y, word.Max.Y
	marks = []image.Rectangle{
		image.Rect(x-thick/2, top, x+thick/2, bottom),
		image.Rect(x, top, x+in*foot, top+thick).Canon(),
		image.Rect(x, bottom-thick, x+in*foot, bottom).Canon(),
	}
	y := (top + bottom) / 2
	return marks, image.Rect(x-handleReach, y-handleReach, x+handleReach, y+handleReach)
}
