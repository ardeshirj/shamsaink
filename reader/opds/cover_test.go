package opds

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// A book's cover: its thumbnail first, then its image, resolved against the feed; a link not a picture is not one. The
// test feed's book is in its group (its collection link).
func TestCover(t *testing.T) {
	base, _ := url.Parse("https://example.org/opds/root.xml")
	f, err := ParseOPDS1(strings.NewReader(feed), base)
	if err != nil {
		t.Fatal(err)
	}
	if got := Cover(&f.Groups[0].Publications[0]); got != "https://example.org/covers/1.jpg" {
		t.Errorf("Cover = %q, want the thumbnail", got)
	}
	both := strings.Replace(feed, `<link rel="http://opds-spec.org/image/thumbnail" href="/covers/1.jpg" type="image/jpeg"/>`,
		`<link rel="http://opds-spec.org/image" href="/covers/big.png" type="image/png"/>
    <link rel="http://opds-spec.org/image/thumbnail" href="/covers/small.png" type="image/png"/>`, 1)
	f, _ = ParseOPDS1(strings.NewReader(both), base)
	if got := Cover(&f.Groups[0].Publications[0]); got != "https://example.org/covers/small.png" {
		t.Errorf("Cover = %q, want the thumbnail before the image", got)
	}
	image := strings.Replace(feed, `rel="http://opds-spec.org/image/thumbnail" href="/covers/1.jpg" type="image/jpeg"`,
		`rel="http://opds-spec.org/image" href="/covers/1.png"`, 1)
	f, _ = ParseOPDS1(strings.NewReader(image), base)
	if got := Cover(&f.Groups[0].Publications[0]); got != "https://example.org/covers/1.png" {
		t.Errorf("Cover = %q, want the image, no type given", got)
	}
	page := strings.Replace(feed, `type="image/jpeg"`, `type="text/html"`, 1)
	f, _ = ParseOPDS1(strings.NewReader(page), base)
	if got := Cover(&f.Groups[0].Publications[0]); got != "" {
		t.Errorf("Cover = %q, want none: a page, not a picture", got)
	}
}

// GetPicture refuses a picture over its most, said in its length or not.
func TestGetPicture(t *testing.T) {
	body := strings.Repeat("x", 1000)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/chunked" {
			w.(http.Flusher).Flush() // no length said
		}
		w.Write([]byte(body))
	}))
	defer s.Close()
	if b, err := GetPicture(context.Background(), s.Client(), s.URL+"/p", 1000); err != nil || len(b) != 1000 {
		t.Errorf("at the most: %d bytes, %v", len(b), err)
	}
	for _, p := range []string{"/p", "/chunked"} {
		if _, err := GetPicture(context.Background(), s.Client(), s.URL+p, 999); !errors.Is(err, ErrPictureTooLarge) {
			t.Errorf("%s over the most: %v, want ErrPictureTooLarge", p, err)
		}
	}
}

// A plain Atom feed's cover, Media RSS's thumbnail (Standard Ebooks' free feed): read as a thumbnail, after an OPDS one.
func TestCoverMediaThumbnail(t *testing.T) {
	const atom = `<?xml version="1.0" encoding="utf-8"?>
<feed xmlns="http://www.w3.org/2005/Atom" xmlns:media="http://search.yahoo.com/mrss/">
  <id>urn:se</id><title>New releases</title>
  <entry><id>urn:se:1</id><title>A Book</title>
    <link href="/ebooks/a/downloads/a.epub" rel="enclosure" type="application/epub+zip"/>
    <media:thumbnail url="/ebooks/a/downloads/cover-thumbnail.jpg" width="350" height="525"/>
  </entry>
</feed>`
	base, _ := url.Parse("https://example.org/feeds/atom/new-releases")
	f, err := ParseOPDS1(strings.NewReader(atom), base)
	if err != nil || len(f.Publications) != 1 {
		t.Fatalf("%v, %d books", err, len(f.Publications))
	}
	if got := Cover(&f.Publications[0]); got != "https://example.org/ebooks/a/downloads/cover-thumbnail.jpg" {
		t.Errorf("Cover = %q, want the media:thumbnail", got)
	}
	both := strings.Replace(atom, `<media:thumbnail`, `<link rel="http://opds-spec.org/image/thumbnail" href="/opds.png" type="image/png"/>
    <media:thumbnail`, 1)
	f, _ = ParseOPDS1(strings.NewReader(both), base)
	if got := Cover(&f.Publications[0]); got != "https://example.org/opds.png" {
		t.Errorf("Cover = %q, want the OPDS thumbnail first", got)
	}
}
