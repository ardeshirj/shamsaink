// Which scripts the reader draws out of the box (experiment 25): each sample laid out and drawn by the reader's own
// engine with the reader's own fonts (reader/fonts), one book a sample with its language, at the Kobo Libra Colour's
// size; and each sample's characters looked up in those fonts, so a missing glyph is counted, not only seen.
//
//	docker run --rm -v "$PWD":/r -v eink-gomod:/go/pkg/mod -v eink-gocache:/root/.cache/go-build eink-rust \
//	  sh -c 'cd /r/experiments/25-scripts && go run -tags blitz . /r/reader/fonts out'
//
// Writes out/NAME-N.png, out/coverage.tsv and out/index.html (the pages beside the browser's own drawing of the text).
package main

import (
	"fmt"
	"html"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"

	"golang.org/x/image/font/sfnt"
	blitz "shamsainkengine"
)

type sample struct {
	name, lang, dir, body string
}

// Our own text: a short sentence a script (books are good friends), with what each script needs shown: its marks,
// its joins, its line breaks.
var samples = []sample{
	{"vietnamese", "vi", "ltr", `<p>Sách là người bạn tốt. Tiếng Việt có nhiều dấu: ă â ê ô ơ ư đ, và năm dấu thanh: à á ả ã ạ, ằ ắ ẳ ẵ ặ, ồ ố ổ ỗ ộ, ừ ứ ử ữ ự.</p><p>Mỗi ngày tôi đọc một chương sách trước khi ngủ.</p>`},
	{"greek", "el", "ltr", `<p>Τα βιβλία είναι καλοί φίλοι. Κάθε βράδυ διαβάζω ένα κεφάλαιο.</p>`},
	{"russian", "ru", "ltr", `<p>Книги — хорошие друзья. Каждый вечер я читаю одну главу.</p>`},
	{"armenian", "hy", "ltr", `<p>Գրքերը լավ ընկերներ են։</p>`},
	{"georgian", "ka", "ltr", `<p>წიგნები კარგი მეგობრები არიან.</p>`},
	{"hebrew", "he", "rtl", `<p>סְפָרִים הֵם חֲבֵרִים טוֹבִים.</p><p>ספרים הם חברים טובים.</p>`},
	{"arabic", "ar", "rtl", `<p>الْكُتُبُ أَصْدِقَاءُ جَيِّدُونَ.</p><p>الكتب أصدقاء جيدون.</p>`},
	{"farsi-marks", "fa", "rtl", `<p>کِتاب دوستِ خوبی است.</p><p>اَوَّل، فوراً، مُعَلِّم، خُرشید، دَرْس</p><p style="font-size:3em">ب&#x200D; &#x200D;ب&#x200D; &#x200D;ب ب</p><p style="font-size:3em">ش&#x200D; &#x200D;ش&#x200D; &#x200D;ش ش</p>`},
	{"ruby", "fa", "rtl", `<p style="font-size:1.5em"><ruby>کِتاب<rt>ketâb</rt></ruby> <ruby>دوست<rt>dust</rt></ruby> <ruby>خوب<rt>khub</rt></ruby> <ruby>آب<rt>âb</rt></ruby> <ruby>بابا<rt>bâbâ</rt></ruby></p><p>A line under it, to see whether the readings push the lines apart.</p>`},
	{"urdu", "ur", "rtl", `<p>کتابیں اچھی دوست ہیں۔</p>`},
	{"hindi", "hi", "ltr", `<p>किताबें अच्छी दोस्त होती हैं।</p>`},
	{"bengali", "bn", "ltr", `<p>বই ভালো বন্ধু।</p>`},
	{"tamil", "ta", "ltr", `<p>புத்தகங்கள் நல்ல நண்பர்கள்.</p>`},
	{"thai", "th", "ltr", `<p>` + strings.Repeat("หนังสือเป็นเพื่อนที่ดีฉันอ่านหนังสือทุกวัน", 6) + `</p>`},
	{"khmer", "km", "ltr", `<p>សៀវភៅគឺជាមិត្តល្អ</p>`},
	{"burmese", "my", "ltr", `<p>စာအုပ်တွေဟာ မိတ်ဆွေကောင်းတွေပါ။</p>`},
	{"amharic", "am", "ltr", `<p>መጻሕፍት ጥሩ ጓደኞች ናቸው።</p>`},
	{"chinese", "zh", "ltr", `<p>` + strings.Repeat("书是好朋友。我每天晚上读一章。", 4) + `</p>`},
	{"japanese", "ja", "ltr", `<p><ruby>本<rt>ほん</rt></ruby>は<ruby>良<rt>よ</rt></ruby>い<ruby>友達<rt>ともだち</rt></ruby>です。毎晩一章を読みます。</p>`},
	{"japanese-vertical", "ja", "rtl", `<p style="writing-mode: vertical-rl; height: 20em">本は良い友達です。毎晩一章を読みます。</p>`},
	{"hindi-sans", "hi", "ltr", `<p style="font-family:sans-serif">किताबें अच्छी दोस्त होती हैं।</p>`},
	{"thai-sans", "th", "ltr", `<p style="font-family:sans-serif">` + strings.Repeat("หนังสือเป็นเพื่อนที่ดีฉันอ่านหนังสือทุกวัน", 6) + `</p>`},
	{"japanese-sans", "ja", "ltr", `<p style="font-family:sans-serif"><ruby>本<rt>ほん</rt></ruby>は<ruby>良<rt>よ</rt></ruby>い<ruby>友達<rt>ともだち</rt></ruby>です。` + strings.Repeat("毎晩一章を読みます。", 8) + `</p>`},
	{"korean", "ko", "ltr", `<p>책은 좋은 친구입니다. 저는 매일 밤 한 장을 읽습니다.</p>`},
}

func doc(s sample) string {
	return `<?xml version="1.0" encoding="UTF-8"?><html xmlns="http://www.w3.org/1999/xhtml" lang="` + s.lang +
		`" xml:lang="` + s.lang + `" dir="` + s.dir + `"><head><title>` + s.name + `</title></head><body>` + s.body +
		`</body></html>`
}

type face struct {
	name string
	f    *sfnt.Font
}

func loadFaces(dir string) []face {
	var out []face
	names, _ := filepath.Glob(filepath.Join(dir, "*.ttf"))
	sort.Strings(names)
	for _, n := range names {
		data, err := os.ReadFile(n)
		if err != nil {
			panic(err)
		}
		f, err := sfnt.Parse(data)
		if err != nil {
			panic(err)
		}
		out = append(out, face{filepath.Base(n), f})
	}
	return out
}

// missing is the sample's distinct characters (letters, marks, digits, punctuation) no font of ours has.
func missing(text string, faces []face) (all int, miss []rune) {
	var buf sfnt.Buffer
	seen := map[rune]bool{}
	for _, r := range text {
		if seen[r] || unicode.IsSpace(r) || r == 0x200D || r < 0x80 {
			continue
		}
		seen[r] = true
		all++
		found := false
		for _, f := range faces {
			if g, err := f.f.GlyphIndex(&buf, r); err == nil && g != 0 {
				found = true
				break
			}
		}
		if !found {
			miss = append(miss, r)
		}
	}
	return
}

func text(body string) string {
	var b strings.Builder
	in := false
	for _, r := range body {
		switch {
		case r == '<':
			in = true
		case r == '>':
			in = false
		case !in:
			b.WriteRune(r)
		}
	}
	return html.UnescapeString(b.String())
}

func main() {
	fontsDir, out := os.Args[1], os.Args[2]
	os.MkdirAll(out, 0o755)
	faces := loadFaces(fontsDir)
	fonts := blitz.LoadFonts(fontsDir)
	tsv := []string{"sample\tlang\tcharacters\tmissing\tmissing characters"}
	page := []string{`<!DOCTYPE html><meta charset="utf-8"><title>Experiment 25: scripts</title><style>body{font-family:system-ui;margin:2em}
section{display:flex;gap:2em;align-items:flex-start;margin-bottom:3em}img{width:421px;border:1px solid #ccc}
.browser{width:421px;font-size:11px;border:1px solid #ccc;padding:20px;box-sizing:border-box}h2{margin:0 0 .5em}</style>
<h1>Scripts drawn by ShamsaInk's engine and fonts, against the browser</h1><p>Left: the reader (Blitz with reader/fonts, the Kobo Libra Colour's page at a third). Right: this browser, with your computer's fonts.</p>`}
	for _, s := range samples {
		body := doc(s)
		read := func(path string) ([]byte, error) { return []byte(body), nil }
		b := blitz.New([]string{"s.xhtml"}, read, blitz.Options{Width: 1264, Height: 1680, Margin: 60, FontSize: 34,
			Lang: s.lang}, fonts)
		b.Layout(0)
		n := b.Pages()
		var imgs []string
		for p := 0; p < n && p < 2; p++ {
			img := image.NewGray(image.Rect(0, 0, 1264, 1680))
			b.Draw(p, img)
			name := fmt.Sprintf("%s-%d.png", s.name, p+1)
			f, _ := os.Create(filepath.Join(out, name))
			png.Encode(f, img)
			f.Close()
			imgs = append(imgs, `<img src="`+name+`">`)
		}
		b.Close()
		all, miss := missing(text(s.body), faces)
		tsv = append(tsv, fmt.Sprintf("%s\t%s\t%d\t%d\t%s", s.name, s.lang, all, len(miss), string(miss)))
		fmt.Printf("%-18s %-3s pages %d  characters %3d  missing %3d\n", s.name, s.lang, n, all, len(miss))
		page = append(page, fmt.Sprintf(`<section><div><h2>%s (%s)</h2>%s<p>%d of %d characters missing from our fonts</p></div><div class="browser" lang="%s" dir="%s">%s</div></section>`,
			s.name, s.lang, strings.Join(imgs, ""), len(miss), all, s.lang, s.dir, s.body))
	}
	os.WriteFile(filepath.Join(out, "coverage.tsv"), []byte(strings.Join(tsv, "\n")+"\n"), 0o644)
	os.WriteFile(filepath.Join(out, "index.html"), []byte(strings.Join(page, "\n")), 0o644)
}
