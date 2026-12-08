package main

import (
	"bytes"
	"fmt"
	"html"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"

	"github.com/readium/go-toolkit/pkg/manifest"
)

// A picture straight in the spine (a comic's pages as JPEGs, EPUB 3 allows it with an HTML fallback in the manifest,
// which readers skip) is given to the engine as a page of our own holding it: the engine reads only HTML. Its path
// is the picture's with pictureSuffix, so the engine's spine and the book's differ only there (contents, places and
// links keep the book's own paths), and the picture itself is still read under its own.
const pictureSuffix = ".page.xhtml"

// enginePath is the path the engine is given for a spine item.
func enginePath(l manifest.Link) string {
	if l.MediaType != nil && l.MediaType.IsImage() {
		return l.Href.String() + pictureSuffix
	}
	return l.Href.String()
}

// picturePage is the page standing for the picture at path (its bytes given): the picture's own size as the page's
// viewport, the picture across its width. An SVG is put in the page itself, not as an <img>: an SVG shown as a
// picture loads no files of its own (as in browsers), and a comic's SVG page is often a JPEG placed by an <image>.
func picturePage(picture string, data []byte) []byte {
	w, h := 0, 0
	svg := false
	if c, _, err := image.DecodeConfig(bytes.NewReader(data)); err == nil {
		w, h = c.Width, c.Height
	} else {
		w, h = svgSize(data)
		svg = svgRoot.Match(data)
	}
	head, size := "", ""
	if w > 0 && h > 0 {
		head = fmt.Sprintf(`<meta name="viewport" content="width=%d, height=%d"/>`, w, h)
		size = fmt.Sprintf("width: %dpx; height: %dpx", w, h)
	}
	var body string
	if svg {
		root := svgRoot.FindIndex(data)
		body = string(data[root[0]:])
		head += `<style>body > svg { display: block; ` + size + ` }</style>`
	} else {
		src := html.EscapeString((&url.URL{Path: path.Base(picture)}).String())
		body = `<img src="` + src + `" alt="" style="display: block; width: 100%"/>`
	}
	return []byte(`<?xml version="1.0" encoding="utf-8"?>
<html xmlns="http://www.w3.org/1999/xhtml"><head><title></title>` + head + `</head>
<body style="margin: 0">` + body + `</body></html>`)
}

// readPictures wraps read so that a spine picture's engine path gives its page.
func readPictures(read func(string) ([]byte, error)) func(string) ([]byte, error) {
	return func(p string) ([]byte, error) {
		picture, ok := strings.CutSuffix(p, pictureSuffix)
		if !ok {
			return read(p)
		}
		data, err := read(picture)
		if err != nil {
			return nil, err
		}
		return picturePage(picture, data), nil
	}
}

var (
	svgRoot    = regexp.MustCompile(`(?s)<svg\b[^>]*>`)
	svgAttr    = regexp.MustCompile(`\b(width|height|viewBox)\s*=\s*["']([^"']*)["']`)
	svgNumbers = regexp.MustCompile(`[-+]?[0-9]*\.?[0-9]+`)
)

// svgSize is an SVG's size: its width and height when given in pixels (or without a unit), else its viewBox's; 0, 0
// when it says neither.
func svgSize(data []byte) (w, h int) {
	root := svgRoot.Find(data)
	attrs := map[string]string{}
	for _, m := range svgAttr.FindAllSubmatch(root, -1) {
		attrs[string(m[1])] = strings.TrimSpace(string(m[2]))
	}
	px := func(v string) int {
		n, err := strconv.ParseFloat(strings.TrimSuffix(v, "px"), 64)
		if err != nil || n <= 0 {
			return 0
		}
		return int(n + 0.5)
	}
	if w, h = px(attrs["width"]), px(attrs["height"]); w > 0 && h > 0 {
		return w, h
	}
	if box := svgNumbers.FindAllString(attrs["viewBox"], -1); len(box) == 4 {
		if w, h = px(box[2]), px(box[3]); w > 0 && h > 0 {
			return w, h
		}
	}
	return 0, 0
}
