package main

import (
	"crypto/sha256"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// A scenario is a file of steps, one a line (# starts a comment), after its header (script.go), played on the device by
// name where it can be. Before the first step the reader's own files are saved and the fixture's laid over them; after
// the last, put back (knownStart). A snapshot waits for the screen to settle, not for a time; the reader's crash ends the
// run at the step it happened in; a failure leaves its step, log, screen and difference in out/failure/.
//
//	open [PATH]               the reader launched and the library's first row opened: the book read last; with a path
//	                          under the device's folder (books/idpf/moby-dick-mo.epub) the launcher opens that book
//	                          at once, with no library
//	close                     the book left by the bar's back arrow, then the reader left from the library's menu
//	tap SCREEN CONTROL        a control of a screen of the spec, by its kept render: tap dock contents, tap contents e7
//	                          (a list's row n is the first row's box moved down by n rows), tap topbar topbar-light;
//	                          tap library eN waits for the row's book and holds the screens after against its direction;
//	                          tap library eN FILE fails unless the book opened is FILE (holmes.epub): a library of many
//	                          books never has another taken for it
//	tap SCREEN:CASE CONTROL   the same by that one kept render of it (SCREEN-CASE-LANG), for a screen whose controls
//	                          move with what it shows: tap catalogue-filters:test-books filter-3
//	tap page-top              the top tenth of the page: the bar and the dock
//	turn forward|back         a tap on the page that turns it, by the book's own direction
//	press forward|back|power  a page button pressed and let go: the lower (forward) or the upper (back), as the reader
//	                          has them unless reversed; or the power button (to sleep, or to wake)
//	tap-menu CONTROL          an entry of the highlight's menu, found where the reader says it put it: tap-menu hl-make;
//	                          hl-say, the speaker by a word, where the reader's "word sound:" line says
//	tap X Y [for MS]          a tap at the screen's pixels (for what is the book's: a word); for MS: the finger down that
//	                          long, still (a long tap: under the hold's 1 s, over the press's 0.6 s on a book's page)
//	swipe X Y X2 Y2, hold X Y [to X2 Y2] [rest MS]  (rest: still that long where it was moved to, before it is lifted)
//	drag-bracket start|end by DX DY [rest MS]  a selection's bracket held where the reader last said it was (expect
//	                          brackets:), moved by (DX, DY) within the screen, as hold's: the same step on every screen
//	expect REGEX              waits (10 s at most) for a line of the reader's log after the last one expected
//	expect-in SECONDS REGEX   the same, with that long to wait (a narration plays in real time)
//	snap NAME                 the screen copied: e2e/out/SCENARIO/NAME.pgm, compared byte for byte with refs/NAME.pgm
//	                          (--save keeps it as the reference), the clock's strip aside
//	wait SECONDS
//	env KEY=VALUE...          settings the reader is started with, before open: the heartbeat and the watcher on a faster
//	                          clock, HEARTBEAT_EVERY=1s WATCH_EVERY=4 (a freeze caught in 8 to 12 s, not 20 to 30)
//	fetch URL PATH SHA256     the file at PATH on the device, downloaded from URL (checked against the SHA256) if it is
//	                          not there: a public sample book for a scenario, never committed
//	book NAME                 our own test book e2e/books/NAME, built (books.go), on the device as books/test/NAME.epub,
//	                          copied unless the same file is there: then open books/test/NAME.epub
//	forget PATH               the book's saved place removed on the device (its ID: library.Hash when first seen, a shell
//	                          recipe, for books over 128 KB), so the book opens at its start
//	freeze                    the reader stopped (SIGSTOP), as a hang that answers nothing
//	expect-none REGEX SECONDS waits that long and fails if the log has a line like it
//	walk [word X Y X2 Y2]     the reader launched, and every screen the design spec reaches walked from the library and
//	                          from the first book's page (walk.go): opened, held against its kept render, closed; the
//	                          book left open. word: where a word is on that page, for the highlight's menu
//	caption TITLE | LINE...   for a video of the simulator (e2e/video/): a card of its own (an act of the tour; "end":
//	                          the end card, its lines "TITLE — WORDS"), in the recording's log (env SHAMSAINK_RECORD=DIR);
//	                          nothing when not recording. While recording, each tap, hold and turn is logged too
//	title TITLE               the same: the words beside the screen from here on, with no card
//	resume                    the same: the video goes on from here after the last card, what came between left out
//	library                   the reader launched on its library
//	leave                     the reader left from the library's menu
//	catalogue-serve BOOK...   a catalogue of the test books named, served from this computer (catalogue.go)
//	dictionaries-serve        SoheilDict's list and a test dictionary, served from this computer (dictionaries.go)
//	sim-wifi STATE            the simulated device's Wi-Fi from here on (device/wifi.go, simWiFi): off, "off no-network",
//	                          "off no-address" (a connection asked for fails so), or on
//	sim-headphones on|off     the simulated pair connected or not (device/headphones.go, askPhones): Listen's Play is
//	                          there only when connected; on a device nothing (its own headphones, as they are)
//	media-key play|next|previous  a press of the headphones' own button (device/mediakeys.go), into the input device
//	                          BlueZ makes for a connected pair (the simulated one's while sim-headphones is on)
//	update-serve latest|broken, tap-dialog SCREEN CONTROL: updates over Wi-Fi (update.go); tap-dialog also taps a
//	                          book's dialog in the library, where the reader placed it: tap-dialog library-book-details book-finish
//	expect-nickel SECONDS     waits (SSH may drop and come back) for Kobo's interface, the reader gone: the reader closed
//	expect-nickel-stays SECONDS  the same, then Kobo's interface still up SECONDS on: the same Nickel, the Kobo not
//	                          restarted (Nickel aborts as it starts without bluetoothd, and Kobo restarts: 2026-12-23)
//	bluetooth-kill            Bluetooth's daemon (bluetoothd) killed, gone as it can be: the reader and the launcher
//	                          start it again (device/headphones.go, kobo/launch.sh)
//	time NAME STEP..., mem NAME, cold PATH, place PATH DOC PAGE: timing a step from the tap to the ink, memory, a first
//	                          open, a place (timing.go); on the devices only
//	expect-online SECONDS     the Kobo on its network (SSH, wlan0's address) 10 s or more on, SECONDS at most, its
//	                          Wi-Fi/Bluetooth chip without errors since the scenario began: after a sleep, a close
//
// The references are drawn from a book: never committed (e2e/out/ is ignored); their hashes are, in e2e/refs.sum (refs.go).
// Those of a scenario on our own books (refs: images) are committed as pictures too, e2e/refs/LANG/HASH.png (refImage).

// topRows are the rows of the clock's strip, left out of a comparison.
const topRows = 60

type player struct {
	d          *dev
	b          *book
	out, refs  string
	target     string // refs.sum's TARGET: sim, kobo or kindle
	scenario   string // and its SCENARIO
	failure    string // out/failure: what a failed step left (explain)
	save       bool
	images     string // refs: images LANG: the references as pictures too, committed in e2e/refs/LANG (refImage)
	hlX, hlY   int    // where the highlight's menu was put, from the reader's log
	hlSeen     bool
	say        *image.Point    // where the highlight menu's speaker (hl-say) was put, from the reader's log
	brackets   [2]*image.Point // where the selection's start and end brackets are, from the reader's log (nil: another page)
	stop       func()
	closedBook bool
	chipBefore int           // the Wi-Fi/Bluetooth chip's errors in the kernel's log when the scenario began (expect-online)
	upd        *updateServer // the update served (update-serve, update.go)
	cleanups   []func()      // undone at the end, before the reader's files are put back
	tm         *timer        // time and mem's (timing.go)
}

var reMenuAt = regexp.MustCompile(`highlight menu: .* at (\d+),(\d+)`)

// reSayAt is where the reader put the highlight menu's speaker (hl-say), whose place in the menu depends on the word
var reSayAt = regexp.MustCompile(`word sound: .*, its speaker at (\d+),(\d+)`)

var reBrackets = regexp.MustCompile(`brackets: the start at (another page|(\d+),(\d+)), the end at (another page|(\d+),(\d+))`)

func scenario(name, path string, save bool) bool {
	d, err := load(name)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return false
	}
	s, err := parseScenario(path)
	if err == nil {
		err = s.check(d)
	}
	if err != nil {
		fmt.Println("FAIL the scenario does not check:\n" + err.Error())
		return false
	}
	place := d.place()
	if !s.runsOn(place) {
		fmt.Printf("skip %s: on %s only\n", path, strings.Join(s.on, " "))
		return true
	}
	base := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	// the simulator's and the Kindle's snapshots and references apart from the Kobo's (docs/TESTING.md, section 4); perf's
	// scenarios in perf/out
	p := &player{d: d, out: outDir(path, place, d.name, base), save: save, target: place, scenario: base, images: s.images}
	// the simulator with its battery set otherwise (CI's low-battery group): references of their own, the bar's battery
	// drawn over Contents and the dock (2026-12-06)
	if b := os.Getenv("SIM_BATTERY"); place == "sim" && b != "" && b != "80" {
		p.target = "sim-battery" + b
	}
	p.refs = filepath.Join(p.out, "refs")
	// what this run sees as it fails goes in failure.new, which replaces failure/ only if it does fail: a run that passes
	// leaves the last failure's folder alone (a rare failure was lost to the reruns that chased it, 2026-11-13)
	p.failure = filepath.Join(p.out, "failure.new")
	os.RemoveAll(p.failure)
	defer os.RemoveAll(p.failure)
	os.MkdirAll(p.refs, 0o755)

	for _, b := range s.books {
		if out, _ := d.sh("test -f "+d.a.Dir+"/"+b+" && echo yes", nil); strings.TrimSpace(string(out)) != "yes" {
			fmt.Printf("FAIL the scenario's book %s is not on the device (e2e/README.md, Books)\n", b)
			return false
		}
	}
	if out, _ := d.sh("pidof shamsaink || echo none", nil); strings.TrimSpace(string(out)) != "none" {
		fmt.Println("FAIL the reader is already running on the device: leave it first")
		return false
	}
	said, err := d.knownStart(s.fixture)
	if err != nil {
		fmt.Println("FAIL the known start:", err)
		return false
	}
	fmt.Printf("ok       %-50.50s %7s  %s\n", "fixture: "+s.fixture, "", truncate(said, 70))
	if place == "kobo" && d.a.Local == "" {
		p.chipBefore = d.chipErrors()
	}
	defer func() {
		if p.stop != nil {
			p.stop()
		}
		for _, c := range p.cleanups {
			c()
		}
		if said, err := d.putBack(); err != nil {
			fmt.Println("FAIL the reader's own files put back:", err)
		} else {
			fmt.Println("ok   " + said)
		}
	}()
	for _, l := range s.steps {
		t := time.Now()
		said, err := p.step(l.words)
		if err == nil && !d.crashOK {
			err = d.crashed()
		}
		if err != nil {
			fmt.Printf("FAIL %3d %s\n         %v\n", l.n, l.text, err)
			p.explain(l, err)
			kept := filepath.Join(p.out, "failure")
			os.RemoveAll(kept)
			os.Rename(p.failure, kept)
			fmt.Println("stopped at the first failure; what was seen is in " + kept)
			return false
		}
		fmt.Printf("ok   %3d %-50.50s %5.1f s  %s\n", l.n, l.text, time.Since(t).Seconds(), truncate(said, 70))
	}
	return true
}

// explain keeps what a failure needs to be understood without the device: the step and its error, the log's last lines and
// the screen (a failed snap has also put its reference and their difference there).
func (p *player) explain(l line, err error) {
	os.MkdirAll(p.failure, 0o755)
	os.WriteFile(filepath.Join(p.failure, "step.txt"), []byte(fmt.Sprintf("line %d: %s\n%v\n%s\n", l.n, l.text, err,
		time.Now().Format(time.RFC3339))), 0o644)
	if out, e := p.d.sh("tail -n 80 "+p.d.a.Log, nil); e == nil {
		os.WriteFile(filepath.Join(p.failure, "log.txt"), out, 0o644)
	}
	if _, e := os.Stat(filepath.Join(p.failure, "screen.pgm")); e == nil {
		return // the snap's own
	}
	if s, e := p.d.screen(); e == nil {
		os.WriteFile(filepath.Join(p.failure, "screen.pgm"), pgm(s.w, s.h, s.pix), 0o644)
	}
}

func truncate(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) > n {
		return s[:n]
	}
	return s
}

// lib and menu are the kept boxes of the library and its menu, in the interface's language (nil if none kept).
func (p *player) lib() *boxes {
	b, _ := p.d.boxes("library-reading-" + p.d.uiLang())
	return b
}

func (p *player) menu() *boxes {
	b, _ := p.d.boxes("menu-library-" + p.d.uiLang())
	return b
}

// render is the kept render of a screen in the interface's language (Settings', the same in the library and a book),
// or, for the dock's tabs and what they open, the open book's (renderLang), with the boxes of its controls.
func (p *player) render(screen string) (*boxes, string, error) {
	ui, dock := p.d.uiLang(), p.d.uiLang()
	if p.b != nil {
		dock = p.b.dockLang
	}
	if screen == "contents" && dock != ui { // the bar in the interface's language, the rest in the book's
		name := "contents-book-language-" + ui
		if r, err := p.d.boxes(name); err == nil {
			return r, name, nil
		}
	}
	lang := renderLang(screen, ui, dock)
	name, r := p.d.bestRenderIn(screen, lang)
	if r == nil {
		return nil, "", fmt.Errorf("no kept render of %s in %s", screen, lang)
	}
	return r, name, nil
}

// dockScreens are the screens drawn in the open book's language: the dock's tabs and what they open (2026-12-06, the
// maintainer: the bar and the library the same in every book, the dock the book's). The contents: its own case.
var dockScreens = map[string]bool{"dock": true, "text": true, "sound": true, "tabs": true}

// renderLang is the language a screen's renders are kept in: the dock's (the book's) for its screens, else the interface's.
func renderLang(screen, ui, dock string) string {
	if sc, _, _ := strings.Cut(screen, ":"); dockScreens[sc] {
		return dock
	}
	return ui
}

func (p *player) step(a []string) (string, error) {
	d := p.d
	need := func(n int) error {
		if len(a)-1 < n {
			return fmt.Errorf("%s needs %d argument(s)", a[0], n)
		}
		return nil
	}
	ints := func(from int, n int) ([]int, error) {
		var out []int
		for i := from; i < from+n; i++ {
			v, err := strconv.Atoi(a[i])
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		return out, nil
	}
	switch a[0] {
	case "open":
		d.book = ""
		if len(a) > 1 {
			d.book = a[1]
		}
		stop, _, err := d.start()
		p.stop = stop
		if err != nil {
			return "", err
		}
		b, err := d.openFirst(p.lib())
		if err != nil {
			return "", err
		}
		b.report = func(good bool, what, detail string) {
			if !good {
				fmt.Printf("     %s: %s\n", what, detail)
			}
		}
		p.b = b
		return fmt.Sprintf("document %d page %d, reads %s", b.doc, b.page, map[bool]string{true: "right to left", false: "left to right"}[b.rtl]), nil
	case "close":
		if p.b == nil {
			return "", fmt.Errorf("no book is open")
		}
		if !p.b.open() {
			return "", fmt.Errorf("the bar and the dock did not come")
		}
		if err := d.tap(p.b.bar, "topbar-close"); err != nil {
			return "", err
		}
		if d.book != "" { // a book opened by name has no library to go back to: the reader ends
			if _, err := d.expect(`left at document`, 20*time.Second); err != nil {
				return "", err
			}
			p.b, p.stop = nil, nil
			return p.expectNickel(60)
		}
		if _, err := d.expect(`library: \d+ books.*shown in`, 20*time.Second); err != nil {
			return "", err
		}
		if err := d.settle(""); err != nil {
			return "", err
		}
		p.b = nil
		if err := d.leave(p.lib(), p.menu()); err != nil {
			return "", err
		}
		p.stop = nil
		return d.home(), nil
	case "tap":
		if err := need(1); err != nil {
			return "", err
		}
		if a[1] == "page-top" {
			return "", d.tapAt(d.prof.Screen.Width/2, 80)
		}
		if v, err := strconv.Atoi(a[1]); err == nil { // pixels
			xy, err := ints(1, 2)
			if err != nil || len(xy) != 2 {
				return "", fmt.Errorf("tap X Y")
			}
			_ = v
			if len(a) == 5 && a[3] == "for" { // a long tap: down that long, still, then lifted
				ms, err := strconv.Atoi(a[4])
				if err != nil {
					return "", err
				}
				return "", d.longTapAt(xy[0], xy[1], time.Duration(ms)*time.Millisecond)
			}
			return "", d.tapAt(xy[0], xy[1])
		}
		if err := need(2); err != nil {
			return "", err
		}
		r, name, err := p.render(a[1])
		if err != nil {
			return "", err
		}
		if err := p.tapNamed(r, a[2]); err != nil {
			return name, err
		}
		if a[1] == "library" && regexp.MustCompile(`^e\d+$`).MatchString(a[2]) { // a row: its book opened, held as open's
			b, err := d.openedRow(p.lib())
			if err != nil {
				return name, err
			}
			if len(a) > 3 && b.file != a[3] {
				return name, fmt.Errorf("the row opened %s, not %s", b.file, a[3])
			}
			b.report = func(bool, string, string) {}
			if p.b != nil {
				b.report = p.b.report
			}
			p.b = b
			return fmt.Sprintf("%s: document %d page %d, reads %s", name, b.doc, b.page, map[bool]string{true: "right to left", false: "left to right"}[b.rtl]), nil
		}
		return name, nil
	case "turn":
		if err := need(1); err != nil || p.b == nil {
			return "", fmt.Errorf("turn forward|back, with a book open")
		}
		w := d.prof.Screen.Width
		x := w / 2 // forward: not the start quarter
		if a[1] == "back" {
			x = w / 10
			if p.b.rtl {
				x = w * 9 / 10
			}
		}
		return "", d.tapAt(x, 900)
	case "press":
		if err := need(1); err != nil || a[1] != "forward" && a[1] != "back" && a[1] != "power" {
			return "", fmt.Errorf("press forward|back|power")
		}
		if a[1] == "power" {
			return "", d.power()
		}
		return "", d.press(a[1] == "forward")
	case "tap-menu":
		if err := need(1); err != nil || !p.hlSeen {
			return "", fmt.Errorf("tap-menu CONTROL, after the highlight's menu opened")
		}
		if a[1] == "hl-say" { // by the word, where the reader said it put it
			if p.say == nil {
				return "", fmt.Errorf("tap-menu hl-say: the reader has not said where the speaker is (expect word sound: first)")
			}
			return "", d.tapAt(p.say.X, p.say.Y)
		}
		r, err := d.boxes("highlight-menu-new-" + p.b.lang)
		if err != nil {
			return "", err
		}
		if _, ok := box(r, a[1]); !ok { // the menu for a highlight held has Remove
			if r, err = d.boxes("highlight-menu-made-" + p.b.lang); err != nil {
				return "", err
			}
		}
		bx, ok := box(r, a[1])
		if !ok {
			return "", fmt.Errorf("no control %q in the highlight's menu", a[1])
		}
		return "", d.tapAt(p.hlX+(bx[0]+bx[2])/2, p.hlY+(bx[1]+bx[3])/2)
	case "drag-bracket":
		// drag-bracket start|end by DX DY [rest MS]: from the bracket where the reader last said it was, moved by
		// (DX, DY), kept within the screen, so the same step drags it on every screen size
		if len(a) != 5 && len(a) != 7 || a[2] != "by" {
			return "", fmt.Errorf("drag-bracket start|end by DX DY [rest MS]")
		}
		i := map[string]int{"start": 0, "end": 1}[a[1]]
		at := p.brackets[i]
		if at == nil {
			return "", fmt.Errorf("the reader has not said where the %s's bracket is on this page (expect brackets: first)", a[1])
		}
		dxy, err := ints(3, 2)
		if err != nil {
			return "", err
		}
		rest := 0
		if len(a) == 7 {
			if rest, err = strconv.Atoi(a[6]); err != nil {
				return "", err
			}
		}
		x2 := min(max(at.X+dxy[0], 0), d.prof.Screen.Width-1)
		y2 := min(max(at.Y+dxy[1], 0), d.prof.Screen.Height-1)
		return fmt.Sprintf("from %d,%d to %d,%d", at.X, at.Y, x2, y2), d.holdAt(at.X, at.Y, x2, y2, time.Duration(rest)*time.Millisecond)
	case "swipe":
		return "", fmt.Errorf("swipe is not in this tool yet")
	case "hold":
		if err := need(2); err != nil {
			return "", err
		}
		xy, err := ints(1, 2)
		if err != nil {
			return "", err
		}
		x2, y2, rest := xy[0], xy[1], 0
		if n := len(a); n >= 5 && a[n-2] == "rest" {
			if rest, err = strconv.Atoi(a[n-1]); err != nil {
				return "", err
			}
			a = a[:n-2]
		}
		if len(a) == 6 && a[3] == "to" {
			t, err := ints(4, 2)
			if err != nil {
				return "", err
			}
			x2, y2 = t[0], t[1]
		}
		return "", d.holdAt(xy[0], xy[1], x2, y2, time.Duration(rest)*time.Millisecond)
	case "expect":
		if err := need(1); err != nil {
			return "", err
		}
		line, err := d.expect(strings.Join(a[1:], " "), 10*time.Second)
		if err != nil {
			return "", err
		}
		if m := reMenuAt.FindStringSubmatch(line); m != nil {
			p.hlX, _ = strconv.Atoi(m[1])
			p.hlY, _ = strconv.Atoi(m[2])
			p.hlSeen = true
		}
		if m := reSayAt.FindStringSubmatch(line); m != nil {
			x, _ := strconv.Atoi(m[1])
			y, _ := strconv.Atoi(m[2])
			p.say = &image.Point{x, y}
		}
		if m := reBrackets.FindStringSubmatch(line); m != nil {
			for i, at := range [][]string{m[2:4], m[5:7]} {
				p.brackets[i] = nil
				if at[0] != "" {
					x, _ := strconv.Atoi(at[0])
					y, _ := strconv.Atoi(at[1])
					p.brackets[i] = &image.Point{x, y}
				}
			}
		}
		return line, nil
	case "fetch":
		if err := need(3); err != nil {
			return "", err
		}
		return d.fetch(a[1], a[2], a[3])
	case "book":
		if err := need(1); err != nil {
			return "", err
		}
		return d.testBook(a[1])
	case "forget":
		if err := need(1); err != nil {
			return "", err
		}
		out, err := d.sh("cd "+d.a.Dir+" && f="+a[1]+" && s=$(stat -c %s $f) && k=$({ echo $s; head -c 65536 $f; tail -c 65536 $f; } | sha256sum | cut -c1-12) && rm -f places/$k.place places/$k.mark && echo $k", nil)
		if err != nil {
			return "", err
		}
		return "place of " + strings.TrimSpace(string(out)) + " removed", nil
	case "env":
		d.env = strings.Join(a[1:], " ")
		return "", nil
	case "freeze":
		out, err := d.sh("P=$(pidof shamsaink) && kill -STOP $P && echo $P", nil)
		if err != nil {
			return "", err
		}
		d.crashOK = true // the watchdog ends the reader from here on: its exit is what is tested
		return "reader " + strings.TrimSpace(string(out)) + " stopped", nil
	case "expect-none":
		if err := need(2); err != nil {
			return "", err
		}
		s, _ := strconv.ParseFloat(a[len(a)-1], 64)
		re := regexp.MustCompile(strings.Join(a[1:len(a)-1], " "))
		time.Sleep(time.Duration(s * float64(time.Second)))
		out, err := d.sh(fmt.Sprintf("tail -n +%d %s", d.mark+1, d.a.Log), nil)
		if err != nil {
			return "", err
		}
		for _, l := range strings.Split(string(out), "\n") {
			if re.MatchString(l) {
				return "", fmt.Errorf("a line like %q is in the log: %s", re, l)
			}
		}
		return "none in " + a[len(a)-1] + " s", nil
	case "expect-nickel":
		if err := need(1); err != nil {
			return "", err
		}
		s, _ := strconv.ParseFloat(a[1], 64)
		return p.expectNickel(s)
	case "expect-nickel-stays":
		if err := need(1); err != nil {
			return "", err
		}
		s, _ := strconv.ParseFloat(a[1], 64)
		return p.expectNickelStays(s)
	case "bluetooth-kill":
		if _, err := d.sh("kill -9 $(pidof bluetoothd) && sleep 1 && ! pidof bluetoothd", nil); err != nil {
			return "", fmt.Errorf("bluetoothd not running, or not killed: %v", err)
		}
		return "bluetoothd killed", nil
	case "expect-online":
		if err := need(1); err != nil {
			return "", err
		}
		sec, _ := strconv.ParseFloat(a[1], 64)
		return p.expectOnline(sec)
	case "expect-in":
		if err := need(2); err != nil {
			return "", err
		}
		secs, _ := strconv.ParseFloat(a[1], 64)
		line, err := d.expect(strings.Join(a[2:], " "), time.Duration(secs*float64(time.Second)))
		if err != nil {
			return "", err
		}
		return line, nil
	case "wait":
		if err := need(1); err != nil {
			return "", err
		}
		s, _ := strconv.ParseFloat(a[1], 64)
		time.Sleep(time.Duration(s * float64(time.Second)))
		return "", nil
	case "snap":
		if err := need(1); err != nil {
			return "", err
		}
		return p.snap(a[1])
	case "caption", "title", "resume":
		if !d.record(strings.TrimSpace(a[0] + " " + strings.Join(a[1:], " "))) {
			return "not recording", nil
		}
		return "", nil
	case "walk":
		return p.walk(a[1:])
	case "library":
		d.book = ""
		stop, line, err := d.start()
		p.stop = stop
		return line, err
	case "leave":
		menu := p.menu()
		if strings.Contains(" "+d.env+" ", " SHAMSAINK_DEV=1 ") {
			// dev mode's menu has Developer under Settings: Leave a row lower than the kept render has it
			s, ok1 := box(menu, "settings")
			l, ok2 := box(menu, "leave")
			if !ok1 || !ok2 {
				return "", fmt.Errorf("no settings or leave in the menu's kept render")
			}
			row := s[3] - s[1]
			menu = &boxes{Placement: menu.Placement, Boxes: map[string][]int{"leave": {l[0], l[1] + row, l[2], l[3] + row}}}
		}
		if err := d.leave(p.lib(), menu); err != nil {
			return "", err
		}
		p.stop = nil
		return d.home(), nil
	case "time":
		return p.timeStep(a)
	case "mem":
		if err := need(1); err != nil {
			return "", err
		}
		return p.memStep(a[1])
	case "cold":
		if err := need(1); err != nil {
			return "", err
		}
		return p.coldStep(a[1])
	case "place":
		if err := need(3); err != nil {
			return "", err
		}
		return p.placeStep(a[1], a[2], a[3])
	case "update-serve":
		return p.updateServe(a[1])
	case "dictionaries-serve":
		return p.dictionariesServe()
	case "catalogue-serve":
		if err := need(1); err != nil {
			return "", err
		}
		return p.catalogueServe(a[1:])
	case "tap-dialog":
		return p.tapDialog(a[1], a[2])
	case "sim-wifi":
		if err := need(1); err != nil {
			return "", err
		}
		if d.a.Local == "" {
			return "", fmt.Errorf("sim-wifi: on the simulated device only")
		}
		st := strings.Join(a[1:], " ")
		_, err := d.sh("mkdir -p "+d.a.Local+"/sim && echo '"+st+"' > "+d.a.Local+"/sim/wifi", nil)
		return st, err
	case "media-key":
		if err := need(1); err != nil {
			return "", err
		}
		return "", d.mediaKey(a[1])
	case "sim-headphones": // on or off: the simulated pair connected or not (device.askPhones); on a device its own
		if err := need(1); err != nil {
			return "", err
		}
		if d.a.Local == "" {
			return "on a device: its own headphones, as they are", nil
		}
		// connected, its buttons' input device there too, as BlueZ makes it (device/mediakeys.go): a named pipe, event4
		list := d.a.Local + "/proc/bus/input/devices"
		cmd := "rm -f " + d.a.Local + "/sim/headphones && sed -i.bak '/AVRCP/,/^$/d' " + list + " && rm -f " + list + ".bak"
		if a[1] == "on" {
			cmd = "mkdir -p " + d.a.Local + "/sim && touch " + d.a.Local + "/sim/headphones && " +
				"{ [ -p " + d.a.Local + "/dev/input/event4 ] || mkfifo " + d.a.Local + "/dev/input/event4; } && " +
				"{ grep -q AVRCP " + list + " || printf 'N: Name=\"Sim (AVRCP)\"\\nH: Handlers=event4\\n\\n' >> " + list + "; }"
		}
		_, err := d.sh(cmd, nil)
		return "headphones " + a[1], err
	}
	return "", fmt.Errorf("unknown step %q", a[0])
}

// tapNamed taps a control of a kept render; a list's row beyond those the render has (e7 of e0 to e3) is the first row's box
// moved down by the rows' pitch.
func (p *player) tapNamed(r *boxes, id string) error {
	if _, ok := box(r, id); ok {
		return p.d.tap(r, id)
	}
	if n, err := strconv.Atoi(strings.TrimPrefix(id, "e")); err == nil && strings.HasPrefix(id, "e") {
		e0, ok0 := box(r, "e0")
		e1, ok1 := box(r, "e1")
		if ok0 && ok1 {
			pitch := e1[1] - e0[1]
			return p.d.tapAt((e0[0]+e0[2])/2, (e0[1]+e0[3])/2+n*pitch)
		}
	}
	return fmt.Errorf("no control %q in the kept render", id)
}

// pgm is a grey picture as the P5 file.
func pgm(w, h int, pix []byte) []byte {
	return append([]byte(fmt.Sprintf("P5 %d %d 255\n", w, h)), pix...)
}

func (p *player) snap(name string) (string, error) {
	if err := p.d.settle(""); err != nil {
		return "", err
	}
	s, err := p.d.screen()
	if err != nil {
		return "", err
	}
	said, err := p.snapGrey(s, name)
	if err != nil {
		return "", err
	}
	colour, err := p.snapColour(s, name)
	if err != nil {
		return "", err
	}
	if colour != "" {
		said += "; " + colour
	}
	return said, nil
}

// snapColour checks a snapshot's colours against refs.sum's KEY.colour, or keeps them (a colour screen: a cover, a colour
// page; colour pages, experiment 24). A screen of greys has no colour line; one with colours and no line yet only says
// so, as references from before colour were kept.
func (p *player) snapColour(s *screen, name string) (string, error) {
	key := p.target + "/" + p.scenario + "/" + name + ".colour"
	refs, err := readRefs()
	if err != nil {
		return "", err
	}
	want, kept := refs[key]
	if s.rgb == nil {
		if kept {
			return "", fmt.Errorf("the page has no colour, its reference had (%s)", key)
		}
		return "", nil
	}
	hash := colourHash(s.w, s.h, s.rgb)
	if p.save {
		if p.images != "" && strings.HasPrefix(p.target, "sim") {
			if err := writeColourImage(refImage(p.images, hash), s.w, s.h, s.rgb); err != nil {
				return "", err
			}
			if err := keepRef(key, hash); err != nil {
				return "", err
			}
			return "its colours kept (" + refImage(p.images, hash) + ")", pruneRefImages()
		}
		return "its colours kept", keepRef(key, hash)
	}
	switch {
	case !kept:
		return "in colour, no colour reference (run with --save)", nil
	case hash == want:
		return "its colours identical", nil
	}
	os.MkdirAll(p.failure, 0o755)
	writeColourImage(filepath.Join(p.failure, "colours.png"), s.w, s.h, s.rgb)
	return "", fmt.Errorf("the page's colours differ from their reference (failure/colours.png: the page now)")
}

// snapGrey checks a snapshot's greys against refs.sum, or keeps them.
func (p *player) snapGrey(s *screen, name string) (string, error) {
	data := pgm(s.w, s.h, s.pix)
	if err := os.WriteFile(filepath.Join(p.out, name+".pgm"), data, 0o644); err != nil {
		return "", err
	}
	ref := filepath.Join(p.refs, name+".pgm")
	key := p.target + "/" + p.scenario + "/" + name
	hash := pageHash(s.w, s.h, s.pix)
	if p.save {
		if err := os.WriteFile(ref, data, 0o644); err != nil {
			return "", err
		}
		if p.images != "" && strings.HasPrefix(p.target, "sim") {
			if err := writeRefImage(refImage(p.images, hash), s.w, s.h, s.pix); err != nil {
				return "", err
			}
			if err := keepRef(key, hash); err != nil {
				return "", err
			}
			return "kept as the reference (" + refsSum + ", " + refImage(p.images, hash) + ")", pruneRefImages()
		}
		return "kept as the reference (" + refsSum + ")", keepRef(key, hash)
	}
	refs, err := readRefs()
	if err != nil {
		return "", err
	}
	want, ok := refs[key]
	switch {
	case !ok:
		return "no reference in " + refsSum + " (run with --save)", nil
	case hash == want:
		return "identical to the reference", nil
	}
	// different: the local copy of the reference, if it is the one refs.sum names, shows where
	os.MkdirAll(p.failure, 0o755)
	os.WriteFile(filepath.Join(p.failure, "screen.pgm"), data, 0o644)
	old, err := os.ReadFile(ref)
	if err != nil && p.images != "" { // no local copy: the committed picture is the reference (CI)
		old, err = readRefImage(refImage(p.images, want), s.w, s.h)
	}
	if err != nil || len(old) != len(data) || pageHash(s.w, s.h, old[len(data)-len(s.pix):]) != want {
		return "", fmt.Errorf("the page differs from its reference in %s (no local copy of that reference to compare with: "+
			"failure/screen.pgm is the page now)", refsSum)
	}
	head := len(data) - len(s.pix)
	refPix := old[head:]
	diff, box := 0, image.Rectangle{}
	for i := topRows * s.w; i < len(s.pix); i++ {
		if s.pix[i] != refPix[i] {
			diff++
			box = box.Union(image.Rect(i%s.w, i/s.w, i%s.w+1, i/s.w+1))
		}
	}
	if diff > 0 {
		os.WriteFile(filepath.Join(p.failure, "reference.pgm"), old, 0o644)
		if f, err := os.Create(filepath.Join(p.failure, "difference.png")); err == nil {
			png.Encode(f, difference(s, refPix))
			f.Close()
		}
		return "", fmt.Errorf("%d pixels differ from the reference, below the clock's strip, within %d,%d–%d,%d (failure/difference.png)",
			diff, box.Min.X, box.Min.Y, box.Max.X, box.Max.Y)
	}
	return "", fmt.Errorf("the page differs from its reference in %s", refsSum) // not reached: the local copy has that hash
}

// difference is the screen faded, with each pixel that differs from the reference in red: where to look.
func difference(s *screen, ref []byte) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, s.w, s.h))
	for i, g := range s.pix {
		c := color.RGBA{255 - (255-g)/4, 255 - (255-g)/4, 255 - (255-g)/4, 255}
		if g != ref[i] && i >= topRows*s.w {
			c = color.RGBA{220, 30, 30, 255}
		}
		img.SetRGBA(i%s.w, i/s.w, c)
	}
	return img
}

// expectNickel waits for the device's own interface, the reader gone (SSH may drop and come back meanwhile): Kobo's
// Nickel; on the Kindle Amazon's framework resumed, and on the simulator its launcher's line, which stand for it.
func (p *player) expectNickel(seconds float64) (string, error) {
	if p.d.a.Local != "" || p.d.place() == "kindle" {
		if _, err := p.d.expect(p.d.home(), time.Duration(seconds*float64(time.Second))); err != nil {
			return "", err
		}
		p.stop, p.b = nil, nil
		return "the launcher ended (" + p.d.home() + "), the reader gone", nil
	}
	end := time.Now().Add(time.Duration(seconds * float64(time.Second)))
	for time.Now().Before(end) {
		out, err := p.d.sh("pidof nickel >/dev/null && ! pidof shamsaink >/dev/null && echo yes", nil)
		if err == nil && strings.TrimSpace(string(out)) == "yes" {
			p.stop, p.b = nil, nil
			return "Kobo's interface is back, the reader gone", nil
		}
		time.Sleep(2 * time.Second)
	}
	return "", fmt.Errorf("Kobo's interface did not come back in %.0f s", seconds)
}

// expectNickelStays wants Kobo's interface back (expectNickel), then the same Nickel still running SECONDS later and
// the Kobo not restarted (its uptime still counting from before). Nickel up is not enough: without bluetoothd it starts,
// aborts a few seconds in, and Kobo's crash handler restarts the Kobo (2026-12-23).
func (p *player) expectNickelStays(seconds float64) (string, error) {
	back, err := p.expectNickel(60)
	if err != nil {
		return "", err
	}
	// Nickel's processes (one it forks as it starts comes and goes) and the uptime
	ask := func() (pids []string, up float64, err error) {
		out, err := p.d.sh("echo $(cut -d' ' -f1 /proc/uptime) $(pidof nickel)", nil)
		if err != nil {
			return nil, 0, err
		}
		f := strings.Fields(string(out))
		if len(f) < 2 {
			return nil, 0, fmt.Errorf("no Nickel")
		}
		up, _ = strconv.ParseFloat(f[0], 64)
		return f[1:], up, nil
	}
	pids, up, err := ask()
	if err != nil {
		return "", err
	}
	pid := pids[0] // the first started, its main process
	for _, q := range pids {
		if a, _ := strconv.Atoi(q); a > 0 {
			if b, _ := strconv.Atoi(pid); a < b {
				pid = q
			}
		}
	}
	end := time.Now().Add(time.Duration(seconds * float64(time.Second)))
	for {
		now, up2, err := ask()
		switch {
		case err == nil && up2 < up:
			return "", fmt.Errorf("the Kobo restarted (up %.0f s, %.0f s before)", up2, up)
		case err == nil && !slices.Contains(now, pid):
			return "", fmt.Errorf("Nickel %s gone (now %v)", pid, now)
		case err == nil:
			up = up2
		case time.Now().After(end):
			return "", fmt.Errorf("Kobo's interface gone at the end: %v", err)
		}
		if time.Now().After(end) {
			break
		}
		time.Sleep(2 * time.Second)
	}
	return fmt.Sprintf("%s; Nickel %s still up %.0f s on, the Kobo not restarted", back, pid, seconds), nil
}

// expectOnline wants the Kobo on its network after a sleep and a close: SSH answering, wlan0 with an address, and no
// error of the Wi-Fi/Bluetooth chip in the kernel's log since the scenario began. Asked every 2 s (SSH may drop while
// Kobo's interface starts): a chip error fails at once, the network passes once seen 10 s or more into the step
// (Nickel's start, where Wi-Fi broke), SECONDS at most. On firmware 6 every failure seen showed within seconds of the
// wake: the chip's link timing out in the sleep, "wake up failed" on waking, wlan0 gone (2026-11-12).
func (p *player) expectOnline(seconds float64) (string, error) {
	start := time.Now()
	end := start.Add(time.Duration(seconds * float64(time.Second)))
	for ; ; time.Sleep(2 * time.Second) {
		if n := p.d.chipErrors(); n > p.chipBefore {
			return "", fmt.Errorf("the Wi-Fi/Bluetooth chip failed (%d new errors in the kernel's log: firmware assert, "+
				"chip reset, its link timing out or a failed wake)", n-p.chipBefore)
		}
		out, err := p.d.sh("ifconfig wlan0 2>/dev/null | sed -n 's/.*inet addr:\\([0-9.]*\\).*/\\1/p'", nil)
		if ip := strings.TrimSpace(string(out)); err == nil && ip != "" && time.Since(start) >= 10*time.Second {
			return fmt.Sprintf("on its network (%s) after %.0f s, the chip without errors", ip, time.Since(start).Seconds()), nil
		}
		if time.Now().After(end) {
			return "", fmt.Errorf("the Kobo is not on its network after %.0f s (no SSH, or wlan0 without an address)", seconds)
		}
	}
}

// chipErrors counts the Wi-Fi/Bluetooth chip's failures in the kernel's log (MediaTek's WMT and STP).
func (d *dev) chipErrors() int {
	out, _ := d.sh("dmesg | grep -cE 'firmware assert|Whole chip reset|stp_do_tx_timeout|wake up failed'", nil)
	n, _ := strconv.Atoi(strings.TrimSpace(string(out)))
	return n
}

// fetch puts the file at url on the device at path (under the device's folder), checked by its SHA-256 either way: a
// copy already there is hashed on the device and used only if it is that file (one left from before a book was
// republished, or a reader's own copy, is not used and not overwritten); else it is taken from this computer's cache, or
// downloaded here and kept in it, checked, and copied.
// A different file says so: the scenario's references, fixture and word places were made from the one it names.
func (d *dev) fetch(url, path, sum string) (string, error) {
	full := d.a.Dir + "/" + path
	changed := func(where, got string) error {
		return fmt.Errorf("%s is not the file the scenario was made from (SHA-256 %s, want %s): if the book was "+
			"republished on purpose, look at its pages, keep its references again (SAVE=1), and put the new SHA-256 in the "+
			"scenario's fetch line and its fixture's place (e2e/fixtures/README.md)", where, got[:16], sum[:16])
	}
	if out, _ := d.sh("test -f "+full+" && sha256sum "+full+" | cut -c1-64", nil); len(strings.TrimSpace(string(out))) == 64 {
		if got := strings.TrimSpace(string(out)); got != sum {
			return "", changed(path+" on the device", got)
		}
		return path + " is there, the file expected", nil
	}
	// kept here by its SHA-256 (e2e/out/cache, not committed: the book stays out of the repository), so a run on a fresh
	// simulated device does not download it again
	cached := filepath.Join("e2e", "out", "cache", sum)
	data, err := os.ReadFile(cached)
	from := "the cache"
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != sum {
		resp, err := http.Get(url)
		if err != nil {
			return "", err
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			return "", fmt.Errorf("%s: %s", url, resp.Status)
		}
		if data, err = io.ReadAll(resp.Body); err != nil {
			return "", err
		}
		if got := fmt.Sprintf("%x", sha256.Sum256(data)); got != sum {
			return "", changed(url, got)
		}
		os.MkdirAll(filepath.Dir(cached), 0o755)
		os.WriteFile(cached, data, 0o644)
		from = url
	}
	if _, err := d.sh("mkdir -p $(dirname "+full+") && cat > "+full, data); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s copied (%d bytes, from %s)", path, len(data), from), nil
}
