package ui

import (
	"bytes"
	"fmt"
	"html/template"
	"image"
	"image/color"
	"image/png"
	"math"
	"regexp"
	"strings"
	"unicode/utf8"

	blitz "shamsainkengine"

	"golang.org/x/image/draw"
	"gopkg.in/yaml.v3"
)

// A sleep screen is a small file (YAML), drawn from templates/sleep.html at the screen's own size, so the type is the same
// everywhere and the text is fitted to its length. Layouts: "couplet" (FarsiEPUB's sleep screens: verses, poet, gloss,
// signature), "title" (the opening screen's logo, a text under it, its author below), and "picture": a picture beside the file
// (Image), shown fitted to the screen (the device loads it: device.sleepScreen).
type Sleep struct {
	Layout string   `yaml:"layout"`
	Image  string   `yaml:"image"`  // picture: the picture's file, beside the YAML file
	Verses []string `yaml:"verses"` // couplet: the two verses
	Poet   string   `yaml:"poet"`
	Gloss  string   `yaml:"gloss"`
	Text   string   `yaml:"text"` // title
	Credit string   `yaml:"credit"`
}

// sleepSep is the line between two screens in one file: YAML's document separator, "---" alone on its line.
var sleepSep = regexp.MustCompile(`(?m)^---[ \t]*(#.*)?\r?$\n?`)

// ParseSleeps reads a sleep screens' file: one screen, or several separated by lines of "---" (a set, as FarsiEPUB serves
// them). A screen that does not load is left out and its error returned, so a mistake costs that screen, not the set.
// Parts with nothing in them (before a first "---", comments only) are not screens.
func ParseSleeps(b []byte) (screens []Sleep, errs []error) {
	text := string(b)
	at := 0
	parts := append(sleepSep.FindAllStringIndex(text, -1), []int{len(text), len(text)})
	for _, sep := range parts {
		part := text[at:sep[0]]
		line := strings.Count(text[:at], "\n") + 1
		at = sep[1]
		s, err := ParseSleep([]byte(part))
		switch {
		case err != nil:
			errs = append(errs, fmt.Errorf("the screen from line %d: %w", line, err))
		case len(s.Verses) > 0 || s.Text != "" || s.Poet != "" || s.Gloss != "" || s.Credit != "" || s.Image != "":
			screens = append(screens, s)
		}
	}
	return screens, errs
}

// ParseSleep reads one sleep screen.
func ParseSleep(b []byte) (Sleep, error) {
	var s Sleep
	err := yaml.Unmarshal(b, &s)
	if s.Layout == "" {
		switch {
		case len(s.Verses) > 0:
			s.Layout = "couplet"
		case s.Image != "":
			s.Layout = "picture"
		default:
			s.Layout = "title"
		}
	}
	return s, err
}

type sleepData struct {
	Sleep
	Lines                                                     []template.HTML // the verses, each on two lines
	Dir                                                       string
	Size, Top, Side, H, LogoW, LogoH                          int
	Poem, Gap, PoetSize, PoetGap, RuleW, RuleH, RuleGap       int
	GlossSize, PadTop, PadSide, PadBottom, SigGap, SigW, SigH int
	TextLang, CreditLang, PoetLang, GlossLang                 template.HTMLAttr
}

// sleepSize is the type's size for a text of n letters (title): large for a few words, smaller as it grows, never
// under 40 px (the reading text's size is 50). A couplet's sizes are its own (drawSleepFit).
func sleepSize(n int) int {
	switch {
	case n <= 30:
		return 64
	case n <= 90:
		return 54
	case n <= 200:
		return 46
	}
	return 40
}

// twoLines is a verse on two lines, broken at the word nearest its middle (as FarsiEPUB's old renders broke them).
func twoLines(verse string) template.HTML {
	words := strings.Split(verse, " ")
	if len(words) < 2 {
		return template.HTML(template.HTMLEscapeString(verse))
	}
	half := float64(utf8.RuneCountInString(verse)) / 2
	best, run, bestRun := 1, 0, utf8.RuneCountInString(words[0])+1
	for i, w := range words[:len(words)-1] {
		run += utf8.RuneCountInString(w) + 1
		if math.Abs(float64(run)-half) < math.Abs(float64(bestRun)-half) {
			best, bestRun = i+1, run
		}
	}
	return template.HTML(template.HTMLEscapeString(strings.Join(words[:best], " ")) + "<br>" +
		template.HTMLEscapeString(strings.Join(words[best:], " ")))
}

// DrawSleep is the sleep screen s for a screen w × h, grey.
func DrawSleep(s Sleep, fonts *blitz.Fonts, w, h int) *image.Gray {
	img, _ := drawSleepFit(s, fonts, w, h)
	return img
}

// sigBy is the sleep screens' signature's by-line ("by FarsiEPUB") in px at a width of 1236: 18, the least that reads
// well on 300 ppi e-ink (the maintainer, 2026-11-15; one golden step smaller, 11, was tried on 2026-11-16 and judged
// too small). The signature is then about 131 px high, and none of FarsiEPUB's 30 couplets reaches the bottom margin.
const sigBy = 18.0

// phi is the golden ratio: FarsiEPUB's logos (brand/make.py) and the couplet's sizes are steps down by it.
var phi = (1 + math.Sqrt(5)) / 2

// The logos' proportions, read from their PNGs (brand/), so a new logo from FarsiEPUB needs no number changed here.
var (
	stackW, stackH = pngSize("shamsaink-stack.png")
	sigW, sigH     = pngSize("shamsaink-by.png")
)

// pngSize is the width and height of a picture in brand/, from its PNG's header.
func pngSize(name string) (float64, float64) {
	b, _ := files.ReadFile("templates/brand/" + name)
	c, err := png.DecodeConfig(bytes.NewReader(b))
	if err != nil {
		panic("brand/" + name + ": " + err.Error())
	}
	return float64(c.Width), float64(c.Height)
}

// noWidow joins the last two words of each line of t (its paragraphs: a title's lines are kept, white-space: pre-line)
// with a no-break space, so the last line of a wrapped paragraph never holds one word alone: the word before it comes
// down with it (FarsiEPUB, 2026-11-16: a gloss ended on one word). A line of one word is left as it is.
func noWidow(t string) string {
	lines := strings.Split(t, "\n")
	for i, l := range lines {
		l = strings.TrimRight(l, " ")
		if j := strings.LastIndex(l, " "); j > 0 && strings.TrimSpace(l[:j]) != "" {
			l = l[:j] + "\u00a0" + l[j+1:]
		}
		lines[i] = l
	}
	return strings.Join(lines, "\n")
}

// drawSleepFit is DrawSleep, and says whether a verse is still on more than two lines at the smallest size.
func drawSleepFit(s Sleep, fonts *blitz.Fonts, w, h int) (*image.Gray, bool) {
	u := float64(w) / 1236
	px := func(v float64) int { return int(v*u + 0.5) }
	s.Text, s.Gloss = noWidow(s.Text), noWidow(s.Gloss)
	d := sleepData{Sleep: s, Size: px(float64(sleepSize(utf8.RuneCountInString(s.Text)))), Top: h * 3 / 10, Side: w / 10, H: h,
		LogoW: px(289), LogoH: px(289 * stackH / stackW)}
	all := strings.Join(append([]string{s.Text, s.Credit, s.Poet, s.Gloss}, s.Verses...), " ")
	if textLang(all) != "" {
		d.Dir = "rtl"
	}
	d.TextLang, d.CreditLang, d.PoetLang, d.GlossLang = textLang(s.Text), textLang(s.Credit), textLang(s.Poet), textLang(s.Gloss)
	if s.Layout == "couplet" {
		d.TextLang = textLang(strings.Join(s.Verses, " "))
		for _, v := range s.Verses {
			d.Lines = append(d.Lines, twoLines(v))
		}
		// the golden ratio, as FarsiEPUB's logos (2026-11-16): each size a step down from the poem's 96, ÷ φ a step:
		// between the verses 96/φ (59.3; 70 before), the poet and the gloss 96/φ² (36.7, at Parastoo's 1.15 like the
		// poem; 40 and 42), above the poet and round the rule 96/φ² (40 and 50), above the signature 96/φ³ (22.7; 30)
		d.Poem = px(96 * 1.15)
		d.Gap, d.PoetSize, d.PoetGap = px(96/phi), px(96/phi/phi*1.15), px(96/phi/phi)
		d.RuleW, d.RuleH, d.RuleGap = px(120), max(px(2), 2), px(96/phi/phi)
		d.GlossSize = px(96 / phi / phi * 1.15)
		d.PadTop, d.PadSide, d.PadBottom = px(105), px(140), px(90)
		// the signature's by-line ("by FarsiEPUB") is 64/φ⁴ (9.34) of logo-by.svg's 68 units high (the star 64, the
		// name 64/φ³), so a by-line of sigBy px makes it sigBy × 68 / 9.34 high
		d.SigGap, d.SigH = px(96/phi/phi/phi), px(sigBy*68/(64/math.Pow(phi, 4)))
		d.SigW = int(float64(d.SigH)*sigW/sigH + 0.5) // logo-by's proportions, from its PNG
		d.Size = d.GlossSize
	}
	if s.Layout != "couplet" {
		return drawSleepOnce(d, fonts, w, h)
	}
	// The poem's 96 at Parastoo's scale 1.15 is FarsiEPUB's (its old renders), the rest steps down from it (above), all
	// for a 1236 px wide page, scaled with the width. The couplet starts at its full size and shrinks only when a verse
	// is measured on a third line, 2 px at a width of 1236 a step, down to 50% rather than show a third line
	// (FarsiEPUB's old renders stopped at 70% and rejected the poem; they are gone, so the fit is ours). No estimate from the letters: it counted the
	// vowel marks and shrank couplets that fit at full size (Hafez's 71 px of 112).
	floor := int(0.5 * 96 * 1.15 * u)
	for {
		img, tall := drawSleepOnce(d, fonts, w, h)
		if !tall || d.Poem <= floor {
			return img, tall
		}
		d.Poem = max(d.Poem-px(2), floor)
	}
}

// sleepLaidOut, when set (by a test), is given each sleep page once laid out, to look at its lines.
var sleepLaidOut func(b interface {
	FindLines(spine int, id string) (int, []image.Rectangle)
})

// drawSleepOnce draws d, and says whether a verse is on more than two lines.
func drawSleepOnce(d sleepData, fonts *blitz.Fonts, w, h int) (img *image.Gray, tall bool) {
	html, _ := render("sleep.html", d)
	read := func(p string) ([]byte, error) {
		switch p {
		case "brand/shamsaink-stack.png", "brand/shamsaink-by.png":
			return files.ReadFile("templates/" + p)
		}
		return readFor(html)(p)
	}
	b := blitz.New([]string{"sleep.html"}, read, blitz.Options{Width: w, Height: h, FontSize: float32(d.Size)}, fonts)
	defer b.Close()
	b.Layout(0)
	if sleepLaidOut != nil {
		sleepLaidOut(b)
	}
	for i := range d.Lines {
		pg, rs := b.Find(0, fmt.Sprintf("v%d", i))
		if pg == 0 && float64(union(rs).Dy()) > 2.1*1.4*float64(d.Poem) {
			tall = true
		}
	}
	img = image.NewGray(image.Rect(0, 0, w, h))
	b.Draw(0, img)
	return img, tall
}

// SleepCover is the sleep screen of a book's cover (Settings' Sleep screen on Cover; principles.yaml, "The cover sleeps
// whole"), w by h: the cover whole, as large as fits and centred, on the page's colour (white; black in dark mode).
// In colour (*image.RGBA), so the screen shows it as it is: never inverted by dark mode, in colour on a colour screen,
// its grey on a grey one. A cover already fitted to the screen (as the reader keeps it) is copied, not scaled.
func SleepCover(cover image.Image, w, h int, dark bool) *image.RGBA {
	r, b := image.Rect(0, 0, w, h), cover.Bounds()
	img := image.NewRGBA(r)
	bg := color.RGBA{255, 255, 255, 255}
	if dark {
		bg = color.RGBA{0, 0, 0, 255}
	}
	draw.Draw(img, r, image.NewUniform(bg), image.Point{}, draw.Src)
	cw, ch := w, b.Dy()*w/b.Dx() // as wide as the screen, or as tall when that is the smaller
	if ch > h {
		cw, ch = b.Dx()*h/b.Dy(), h
	}
	if (b.Dx() == w || b.Dy() == h) && b.Dx() <= w && b.Dy() <= h { // fitted already
		cw, ch = b.Dx(), b.Dy()
	}
	at := image.Rect((w-cw)/2, (h-ch)/2, (w-cw)/2+cw, (h-ch)/2+ch)
	if cw == b.Dx() && ch == b.Dy() {
		draw.Draw(img, at, cover, b.Min, draw.Src)
	} else {
		draw.ApproxBiLinear.Scale(img, at, cover, b, draw.Src, nil)
	}
	return img
}

// SleepBook is a book as its cover of words shows it at sleep (DrawSleepWords): its title, author and direction ("rtl",
// "ltr"), as the library has them.
type SleepBook struct{ Title, Author, Dir string }

// DrawSleepWords is the sleep screen of a book with no cover picture, or its cover set to Words (2026-12-03;
// principles.yaml, "The cover sleeps whole"): the library's cover of words (tiles.go) as a cover the shape of a book (2
// by 3), as large as fits and centred, where a cover picture would be (SleepCover), w by h, grey, so it follows dark
// mode as a page does. Its type and lines are the library tile's, scaled with the cover's width (coverFont, on a tile
// 354 px wide). The screen as the cover (no outer edge, the frame near the screen's) was drawn and not chosen.
func DrawSleepWords(b SleepBook, fonts *blitz.Fonts, w, h int) *image.Gray {
	cw, ch := w, w*3/2
	if ch > h {
		cw, ch = h*2/3, h
	}
	k := float64(cw) / 354 // the tile's sizes scaled
	px := func(v float64) int { return max(1, int(v*k+0.5)) }
	d := struct {
		SleepBook
		W, H, X, Y, CW, CH                  int
		Font, Who, Edge, Radius, Rule, Thin int
		Inset, FrameRadius                  int
		Size                                string
	}{b, w, h, (w - cw) / 2, (h - ch) / 2, cw, ch,
		coverFont(cw), whoFont(cw), px(2), px(8), px(3), px(1.5), px(12), px(3), titleSize(b.Title)}
	if d.Dir == "" {
		d.Dir = "ltr"
	}
	html, _ := render("sleep-words.html", d)
	bk := blitz.New([]string{"sleep.html"}, readFor(html), blitz.Options{Width: w, Height: h, FontSize: float32(d.Font)}, fonts)
	defer bk.Close()
	bk.Layout(0)
	img := image.NewGray(image.Rect(0, 0, w, h))
	bk.Draw(0, img)
	return img
}
