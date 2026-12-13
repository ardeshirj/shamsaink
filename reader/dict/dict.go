// Package dict looks up a word held in a book: in the StarDict dictionaries in the reader's dictionaries/ folder
// (SoheilDict's, or a reader's own), the one for the word's language picked by the .ifo's lang line, a Farsi word
// taken apart first (SoheilDict's farsi package, the rules its dictionaries' headwords were made by).
//
// A dictionary's .idx and .syn are read into memory when it is first needed (Warm, when a book opens; 13–58 ms and
// 6–9 MB on the Kobo, experiment 20), its articles from the .dict.dz when looked up (1–2 ms).
package dict

import (
	"bufio"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"unicode"

	"github.com/ardeshirj/soheildict/farsi"
	"github.com/ardeshirj/soheildict/stardict"
	xhtml "golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Shelf is the dictionaries in a folder, each opened when first needed.
type Shelf struct {
	dicts []*entry
}

type entry struct {
	ifo      string
	name     string
	from, to string // the words' language and the articles', from the .ifo's lang line (fa-en: from fa, to en)
	mu       sync.Mutex
	d        *stardict.Dict
	err      error
	opened   bool
}

// Load finds the dictionaries in dir and in its folders one level down (a dictionary unzipped into its own folder),
// reading only their .ifo. A dictionary whose .ifo has no lang line is left out for now (a reader's own file: its
// language to be asked once, docs/ROADMAP.md).
func Load(dir string) *Shelf {
	s := &Shelf{}
	a, _ := filepath.Glob(filepath.Join(dir, "*.ifo"))
	b, _ := filepath.Glob(filepath.Join(dir, "*", "*.ifo"))
	for _, ifo := range append(a, b...) {
		if strings.HasPrefix(filepath.Base(ifo), "._") { // a Mac's AppleDouble file, left beside each file it copies
			continue
		}
		if rel, _ := filepath.Rel(dir, ifo); strings.HasPrefix(rel, ".") { // a dictionary being unpacked (Get), or the one it replaces
			continue
		}
		name, lang := readIfo(ifo)
		from, to, _ := strings.Cut(lang, "-")
		if from == "" {
			fmt.Printf("dictionary %s: no lang line, left out\n", ifo)
			continue
		}
		if to == "" {
			to = from
		}
		s.dicts = append(s.dicts, &entry{ifo: ifo, name: name, from: code(from), to: code(to)})
	}
	return s
}

// readIfo reads a .ifo's bookname and lang lines, nothing else (the whole dictionary is read by stardict.Open).
func readIfo(path string) (name, lang string) {
	f, err := os.Open(path)
	if err != nil {
		return "", ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		k, v, _ := strings.Cut(strings.TrimRight(sc.Text(), "\r"), "=")
		switch k {
		case "bookname":
			name = v
		case "lang":
			lang = v
		}
	}
	return name, lang
}

// code is a language tag's primary subtag, lower case, Farsi's three-letter codes as fa.
func code(tag string) string {
	c := strings.ToLower(strings.TrimSpace(strings.SplitN(tag, "-", 2)[0]))
	if c == "per" || c == "fas" {
		return "fa"
	}
	return c
}

// Len is the number of dictionaries found.
func (s *Shelf) Len() int { return len(s.dicts) }

// forLang is the dictionary for words in lang, none or one: for now only one written in the same language (fa→fa,
// en→en), and one a language (2026-12-07, the maintainer): SoheilDict's when it is there (its folder soheildict-*, as
// the Dictionaries screen puts it), else the first in file order. Across languages (fa→en) later; the .ifo's lang
// line already tells them apart.
func (s *Shelf) forLang(lang string) []*entry {
	lang = code(lang)
	var first *entry
	for _, e := range s.dicts {
		if e.from != lang || e.to != lang {
			continue
		}
		if strings.HasPrefix(filepath.Base(e.ifo), "soheildict-") {
			return []*entry{e}
		}
		if first == nil {
			first = e
		}
	}
	if first == nil {
		return nil
	}
	return []*entry{first}
}

// soheil says whether the dictionary is SoheilDict's (its folder soheildict-*, as the Dictionaries screen puts it):
// its articles are shown as they are; any other's are cleaned first (clean).
func (e *entry) soheil() bool { return strings.HasPrefix(filepath.Base(e.ifo), "soheildict-") }

// clean is an article of a dictionary other than SoheilDict's as the panel shows it (review R22, the maintainer's
// choice, 2026-12-12: any StarDict dictionary copied over USB is shown, and nothing vouches for its HTML), by an
// allow-list as a book's note is cleaned (booknote.go): its text escaped; the inline marks and the blocks and lists of
// keepTags, with only their lang, dir and class; whatever acts, shows something else or ends the page's parsing
// (dropTags: <script>, <style>, <plaintext>, <iframe>, a picture...) left out with its content; any other element
// unwrapped, its text kept. Written back well-formed, so a tag it leaves open cannot take the panel's buttons into it,
// and no id of its own can stand for one of the panel's (meaning-more, panel-end; review G1).
func clean(article string) string {
	ctx := &xhtml.Node{Type: xhtml.ElementNode, Data: "div", DataAtom: atom.Div}
	nodes, err := xhtml.ParseFragment(strings.NewReader(article), ctx)
	if err != nil {
		return html.EscapeString(article)
	}
	var b strings.Builder
	for _, n := range nodes {
		writeClean(&b, n)
	}
	return b.String()
}

var (
	// keepTags are the elements an article keeps: a note's marks (booknote.go's noteInline) and a dictionary's
	// blocks, lists and definitions
	keepTags = []string{"i", "em", "b", "strong", "span", "bdi", "sub", "sup", "small", "br", "ruby", "rt", "rp", "q",
		"cite", "code", "abbr", "p", "div", "ol", "ul", "li", "dl", "dt", "dd", "blockquote", "h1", "h2", "h3", "h4", "h5", "h6"}
	// dropTags are left out with all they hold
	dropTags = []string{"script", "style", "link", "noscript", "plaintext", "xmp", "base", "meta", "title", "head",
		"iframe", "object", "embed", "template", "img", "svg", "math", "audio", "video", "picture", "canvas", "form",
		"input", "textarea", "select", "button"}
	keepAttrs = []string{"lang", "dir", "class"}
)

// writeClean writes n as clean keeps it.
func writeClean(b *strings.Builder, n *xhtml.Node) {
	switch n.Type {
	case xhtml.TextNode:
		b.WriteString(html.EscapeString(n.Data))
		return
	case xhtml.ElementNode:
	default:
		return
	}
	tag := strings.ToLower(n.Data)
	switch {
	case slices.Contains(dropTags, tag):
		return
	case slices.Contains(keepTags, tag):
		b.WriteString("<" + tag)
		for _, a := range n.Attr {
			if k := strings.ToLower(a.Key); a.Namespace == "" && slices.Contains(keepAttrs, k) {
				b.WriteString(" " + k + `="` + html.EscapeString(a.Val) + `"`)
			}
		}
		b.WriteString(">")
		if tag == "br" {
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			writeClean(b, c)
		}
		b.WriteString("</" + tag + ">")
	default: // unwrapped: a link's text, an unknown element's
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			writeClean(b, c)
		}
	}
}

// Has says whether a word in lang can be looked up: a dictionary for it is here (forLang).
func (s *Shelf) Has(lang string) bool { return len(s.forLang(lang)) > 0 }

// Warm opens lang's dictionaries in the background, so the first word held does not wait for them (a book's, when
// it opens).
func (s *Shelf) Warm(lang string) {
	for _, e := range s.forLang(lang) {
		go e.open()
	}
}

// open opens the dictionary once; an error is kept and given again.
func (e *entry) open() (*stardict.Dict, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.opened {
		e.opened = true
		e.d, e.err = stardict.Open(e.ifo)
		if e.err != nil {
			fmt.Printf("dictionary %s: %v\n", e.ifo, e.err)
		}
	}
	return e.d, e.err
}

// Meaning is what one dictionary has for a word: the form it was found by, how far the word was taken apart to give
// it, and the articles (HTML: SoheilDict's classes pos, senses, example, source; or a reader's own dictionary's).
type Meaning struct {
	Dict     string // the dictionary's name (its .ifo's bookname)
	From, To string // the words' language and the articles'
	Form     string
	Level    farsi.Level
	Articles []string
}

// Look looks word up in lang's dictionary (forLang's): the first of the word's forms (Forms) it has.
func (s *Shelf) Look(word, lang string) []Meaning {
	forms := Forms(word, lang)
	var out []Meaning
	for _, e := range s.forLang(lang) {
		d, err := e.open()
		if err != nil {
			continue
		}
		for _, c := range forms {
			arts, err := d.Lookup(c.Word)
			if err != nil {
				fmt.Printf("dictionary %s, %q: %v\n", e.ifo, c.Word, err)
				break
			}
			if len(arts) == 0 {
				continue
			}
			m := Meaning{Dict: e.name, From: e.from, To: e.to, Form: c.Word, Level: c.Level}
			for _, a := range arts {
				if e.soheil() {
					m.Articles = append(m.Articles, string(a))
				} else {
					m.Articles = append(m.Articles, clean(string(a)))
				}
			}
			out = append(out, m)
			break
		}
	}
	return out
}

// Forms are the forms to look a word up by, in order: the word without the punctuation around it; a Farsi word
// normalised and taken apart (farsi.Candidates); another language's as written, then in lower case (StarDict's
// order ignores ASCII case, its lookup does not).
func Forms(word, lang string) []farsi.Candidate {
	w := strings.TrimFunc(word, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) && !unicode.IsMark(r) })
	if w == "" {
		return nil
	}
	if code(lang) == "fa" {
		return farsi.Candidates(farsi.Normalize(w))
	}
	out := []farsi.Candidate{{Word: w, Level: farsi.Exact}}
	if l := strings.ToLower(w); l != w {
		out = append(out, farsi.Candidate{Word: l, Level: farsi.Exact})
	}
	return slices.Clip(out)
}

// FirstSense is an article's first meaning as plain text, for a line by the word: its first list item (SoheilDict's
// first sense, in <ol class="senses">; any dictionary's first <li>) without SoheilDict's example, else the article's
// text; at most about max letters, cut at a space with "…".
func FirstSense(article string, max int) string {
	a := article
	if i := strings.Index(a, "<li"); i >= 0 {
		a = a[i:]
		if j := strings.Index(a, ">"); j >= 0 {
			a = a[j+1:]
		}
		if k := strings.Index(a, "</li>"); k >= 0 {
			a = a[:k]
		}
		if k := strings.Index(a, `<span class="example">`); k >= 0 {
			a = a[:k]
		}
	}
	t := strings.Join(strings.Fields(html.UnescapeString(stripTags(a))), " ")
	if r := []rune(t); len(r) > max {
		t = string(r[:max])
		if i := strings.LastIndex(t, " "); i > len(t)/2 {
			t = t[:i]
		}
		t += "…"
	}
	return t
}

// stripTags is s without its HTML tags, a tag a space.
func stripTags(s string) string {
	var b strings.Builder
	in := false
	for _, r := range s {
		switch {
		case r == '<':
			in = true
			b.WriteByte(' ')
		case r == '>':
			in = false
		case !in:
			b.WriteRune(r)
		}
	}
	return b.String()
}
