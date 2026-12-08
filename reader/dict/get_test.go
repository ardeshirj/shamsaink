package dict

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// zipOf is a release's zip: name/ with an .ifo (lang line), and a file outside the folder that must not be taken.
func zipOf(t *testing.T, name, lang string) []byte {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for path, text := range map[string]string{
		name + "/" + name + ".ifo": "StarDict's dict ifo file\nversion=3.0.0\nbookname=Test\nlang=" + lang + "\n",
		name + "/README.txt":       "a test",
		"elsewhere.txt":            "outside the folder",
		name + "/../escape.txt":    "outside dictionaries/",
	} {
		w, err := z.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(text))
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// A release served over HTTP: dictionaries.json read and kept, a dictionary downloaded, checked and unpacked where
// Load finds it, a wrong sha256 refused with nothing changed, and Remove.
func TestGet(t *testing.T) {
	good := zipOf(t, "soheildict-en-en", "en-en")
	sum := sha256.Sum256(good)
	rel := Release{Version: "0.1.0", Dictionaries: []Offer{
		{Name: "soheildict-en-en", Title: "SoheilDict English (Open English WordNet, Wikidata)", Lang: "en-en", License: "CC BY 4.0, and more", File: "soheildict-en-en.zip", Size: int64(len(good)), SHA256: hex.EncodeToString(sum[:])},
		{Name: "soheildict-fa-en", Lang: "fa-en"},
	}}
	js, _ := json.Marshal(rel)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/dictionaries.json":
			w.Write(js)
		case "/soheildict-en-en.zip":
			w.Write(good)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	dir := filepath.Join(t.TempDir(), "dictionaries")
	ctx := context.Background()

	got, err := Fetch(ctx, srv.URL+"/", dir)
	if err != nil || got.Version != "0.1.0" || len(got.Dictionaries) != 2 {
		t.Fatalf("Fetch: %+v, %v", got, err)
	}
	if c, ok := Cached(dir); !ok || c.Version != "0.1.0" {
		t.Errorf("Cached: %+v, %v", c, ok)
	}
	en := got.Dictionaries[0]
	if !en.Same() || got.Dictionaries[1].Same() || en.Code() != "en" || en.Source() != "Open English WordNet, Wikidata" || en.ShortLicense() != "CC BY 4.0" {
		t.Errorf("offer: same %v/%v, code %q, source %q, licence %q", en.Same(), got.Dictionaries[1].Same(), en.Code(), en.Source(), en.ShortLicense())
	}

	bad := en
	bad.SHA256 = hex.EncodeToString(make([]byte, 32))
	if err := Get(ctx, srv.URL+"/", dir, bad, nil); !errors.Is(err, ErrUnverified) {
		t.Errorf("a wrong sha256: %v, want ErrUnverified", err)
	}
	if Here(dir, en) {
		t.Error("a wrong sha256: the dictionary is there")
	}

	var last int64
	if err := Get(ctx, srv.URL+"/", dir, en, func(done, total int64) { last = done }); err != nil {
		t.Fatal(err)
	}
	if last != en.Size || !Here(dir, en) {
		t.Errorf("Get: progress ended at %d of %d, here %v", last, en.Size, Here(dir, en))
	}
	for _, f := range []string{"elsewhere.txt", "escape.txt", filepath.Join("..", "escape.txt")} {
		if _, err := os.Stat(filepath.Join(dir, f)); err == nil {
			t.Errorf("%s taken from the zip", f)
		}
	}
	left, _ := filepath.Glob(filepath.Join(dir, ".soheildict-en-en*"))
	if len(left) > 0 {
		t.Errorf("left behind: %v", left)
	}
	if s := Load(dir); s.Len() != 1 || len(s.Langs()) != 1 || s.Langs()[0] != "en" {
		t.Errorf("Load: %d dictionaries, langs %v", s.Len(), s.Langs())
	}
	if err := Get(ctx, srv.URL+"/", dir, en, nil); err != nil || !Here(dir, en) { // again: in place of the one there
		t.Errorf("Get again: %v, here %v", err, Here(dir, en))
	}

	if err := Remove(dir, en); err != nil || Here(dir, en) {
		t.Errorf("Remove: %v, here %v", err, Here(dir, en))
	}
	if Load(dir).Len() != 0 {
		t.Error("Remove: still loaded")
	}
}
