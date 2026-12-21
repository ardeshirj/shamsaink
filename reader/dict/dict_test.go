package dict

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/farsiepub/soheildict/farsi"
	"github.com/farsiepub/soheildict/stardict"
)

// write makes a dictionary of our own words in dir/name (its own folder, as one unzipped), lang its .ifo's lang
// line, words headword → article.
func write(t *testing.T, dir, name, lang string, words map[string]string) {
	t.Helper()
	b := stardict.NewBuilder(stardict.Info{Name: name, Type: "h", Lang: lang})
	for w, a := range words {
		b.Add(w, []byte(a))
	}
	if err := os.MkdirAll(filepath.Join(dir, name), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Write(filepath.Join(dir, name), name); err != nil {
		t.Fatal(err)
	}
}

func shelf(t *testing.T) *Shelf {
	dir := t.TempDir()
	write(t, dir, "fa-en", "fa-en", map[string]string{"کتاب": "book", "رفتن": "to go"})
	write(t, dir, "fa-fa", "fa-fa", map[string]string{"کتاب": "نوشته‌ای صحافی‌شده", "رفتن": "از جایی به جایی شدن"})
	write(t, dir, "en-en", "en-en", map[string]string{"light": "what makes things visible"})
	write(t, dir, "nolang", "", map[string]string{"light": "never shown"})
	os.WriteFile(filepath.Join(dir, "en-en", "._en-en.ifo"), []byte("Mac\x00"), 0o644) // a Mac's AppleDouble file
	return Load(dir)
}

func TestLoad(t *testing.T) {
	if n := shelf(t).Len(); n != 3 {
		t.Errorf("found %d dictionaries, want 3 (the one with no lang line left out)", n)
	}
}

// Same language only, for now: a Farsi word in fa→fa, not fa→en (2026-12-07).
func TestSameLanguageOnly(t *testing.T) {
	ms := shelf(t).Look("کتاب", "fa-IR")
	if len(ms) != 1 || ms[0].Dict != "fa-fa" || ms[0].Level != farsi.Exact {
		t.Fatalf("got %+v, want fa-fa alone", ms)
	}
	if s := shelf(t); !s.Has("fa-IR") || s.Has("de") {
		t.Errorf("Has: fa-IR %v, de %v; want true, false", s.Has("fa-IR"), s.Has("de"))
	}
}

func TestTakenApart(t *testing.T) {
	s := shelf(t)
	for word, want := range map[string]string{
		"«کتاب‌ها،»": "نوشته‌ای صحافی‌شده",  // punctuation around it, the plural after a ZWNJ
		"كتاب":       "نوشته‌ای صحافی‌شده",  // Arabic kaf
		"می‌رفتند":   "از جایی به جایی شدن", // a verb: prefix and person off, the infinitive
	} {
		ms := s.Look(word, "fa")
		if len(ms) != 1 || len(ms[0].Articles) != 1 || ms[0].Articles[0] != want {
			t.Errorf("%q: got %+v", word, ms)
		}
	}
}

func TestEnglishCase(t *testing.T) {
	ms := shelf(t).Look("Light.", "en")
	if len(ms) != 1 || !strings.Contains(ms[0].Articles[0], "visible") || ms[0].Form != "light" {
		t.Errorf("got %+v", ms)
	}
	if ms := shelf(t).Look("light", "de"); len(ms) != 0 {
		t.Errorf("a German word found %+v", ms)
	}
}

func TestNotFound(t *testing.T) {
	if ms := shelf(t).Look("…", "fa"); len(ms) != 0 {
		t.Errorf("punctuation found %+v", ms)
	}
	if ms := shelf(t).Look("ناموجود", "fa"); len(ms) != 0 {
		t.Errorf("got %+v", ms)
	}
}

func TestFirstSense(t *testing.T) {
	a := `<p class="pos">noun</p><ol class="senses"><li>a written message &amp; more <span class="example">“an example”</span></li><li>second</li></ol>`
	if got := FirstSense(a, 100); got != "a written message & more" {
		t.Errorf("got %q", got)
	}
	if got := FirstSense("<b>plain</b> article text here", 16); got != "plain article…" {
		t.Errorf("cut: got %q", got)
	}
}

// A dictionary other than SoheilDict's is shown without its scripts and styles, its HTML written back whole; one of
// SoheilDict's as it is (review R22).
func TestForeignArticlesCleaned(t *testing.T) {
	article := `<style>li { display: none }</style><script>x()</script><div style="position:absolute" onclick="x()" class="sense"><b>bright</b><ol><li>what makes things <i>visible</li></ol>`
	for name, want := range map[string]string{
		"en-other":         `<div class="sense"><b>bright</b><ol><li>what makes things <i>visible</i></li></ol></div>`,
		"soheildict-en-en": article,
	} {
		dir := t.TempDir()
		write(t, dir, name, "en-en", map[string]string{"light": article})
		ms := Load(dir).Look("light", "en")
		if len(ms) != 1 || len(ms[0].Articles) != 1 {
			t.Fatalf("%s: %+v", name, ms)
		}
		if got := ms[0].Articles[0]; got != want {
			t.Errorf("%s:\n got %s\nwant %s", name, got, want)
		}
	}
}

// An element that would end the panel's parsing (<plaintext>, unclosed) or an id that stands for one of the panel's
// own is not kept; a link's text is (review G1).
func TestForeignArticlesCleanedWhole(t *testing.T) {
	for in, want := range map[string]string{
		`<p id="meaning-more">light</p><plaintext>the rest`:                 `<p>light</p>`,
		`<span id="panel-end" lang="en" dir="ltr">a</span>`:                 `<span lang="en" dir="ltr">a</span>`,
		`see <a href="x">dark</a><iframe src="y">z</iframe><base href="/">`: `see dark`,
		`a &lt; b<br>c`: `a &lt; b<br>c`,
	} {
		if got := clean(in); got != want {
			t.Errorf("clean(%q):\n got %s\nwant %s", in, got, want)
		}
	}
}
