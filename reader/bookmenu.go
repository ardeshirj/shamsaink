package main

import (
	"fmt"
	"image"
	"slices"
	"strings"
	"time"

	blitz "shamsainkengine"
	"shamsainkreader/device"
	"shamsainkreader/ui"
)

// The menu over a book: the bar, the dock with its four tabs (Navigation, Contents, Text, Listen), and the panels the bar
// opens.

// where says where the reader is, for the dock.
func (s *session) where() ui.Progress {
	r := s.r
	p := ui.Progress{RTL: r.rtl, Page: r.page() + 1, Back: s.backPage, Ticks: s.ticks()}
	if c := r.chapter(s.toc); c >= 0 {
		p.Chapter = s.toc[c].title
	}
	first, last := r.book.Layout(r.doc)
	p.At, p.Of = r.at+1, last-first
	if !s.rest {
		p.Total = r.book.Pages()
	}
	p.Share = r.share(s.rest)
	if s.backDoc < 0 {
		p.Back = 0
	}
	return p
}

// ticks are the shares of the book where its chapters (the table of contents' top entries) start, for the dock's
// bar: by page once every document is paginated, else by document.
func (s *session) ticks() []float64 {
	r := s.r
	var pages []blitz.PageInfo
	start := map[int]int{} // a document's first page
	if !s.rest {
		pages = r.book.PageLines()
		for i := len(pages) - 1; i >= 0; i-- {
			start[pages[i].Spine] = i
		}
	}
	var ts []float64
	seen := map[int]bool{}
	for _, e := range s.toc {
		if e.depth > 0 || seen[e.doc] {
			continue
		}
		seen[e.doc] = true
		if pages == nil {
			ts = append(ts, float64(e.doc)/float64(len(r.spine)))
		} else if p, ok := start[e.doc]; ok {
			ts = append(ts, float64(p)/float64(max(len(pages)-1, 1)))
		}
	}
	return ts
}

// showMenu puts the bar and the dock, at its Navigation tab, over the page shown.
func (s *session) showMenu() {
	t := time.Now()
	s.list, s.sheet, s.dockTab, s.alone = nil, nil, "progress", false
	s.drawMenu()
	s.showPage(device.WfREAGL, false)
	fmt.Printf("  menu drawn in %.0f ms (the bar, in %s; the dock, in %s)\n", ms(t), ui.Language(), s.dockLang()) // the languages they are in
}

// drawMenu draws the bar and the dock at its tab over the page: the bar in the interface's language, the dock (its tabs
// and the tab shown over them, or the contents between the bar and the tabs) in the book's (dockLang).
func (s *session) drawMenu() {
	s.drawTopBar()
	s.nav, s.sheet = nil, nil
	if s.cv != nil {
		s.cv.Close()
		s.cv = nil
	}
	ui.InLanguage(s.dockLang(), s.drawDock)
}

// drawDock draws the dock at its tab, in the language set (drawMenu's).
func (s *session) drawDock() {
	s.tabs = ui.DrawTabs(s.dockTab, s.narrated, s.rd.fonts, s.scr.W, s.scr.H)
	switch s.dockTab {
	case "contents":
		t := time.Now()
		s.cv = ui.NewContents(uiEntries(s.toc), s.r.chapter(s.toc), s.r.rtl, s.topBar, s.tabs, s.rd.fonts, s.scr.W, s.scr.H)
		fmt.Printf("  contents: %d entries, %d pages, laid out in %.0f ms\n", len(s.toc), s.cv.Pages(), ms(t))
	case "text":
		s.drawSheet()
	case "listen":
		s.sp.bottom = s.tabs.Rect().Min.Y
		s.sheet = ui.Stack(s.sp.draw(0), s.tabs)
	default:
		s.nav = ui.Stack(ui.DrawDock(s.where(), s.rd.fonts, s.scr.W, s.tabs.Rect().Min.Y), s.tabs)
	}
}

// drawSheet draws the Text tab at its view, from the settings and the book, over the tabs, in the book's language.
func (s *session) drawSheet() {
	set, r := s.set, s.r
	ui.InLanguage(s.dockLang(), func() {
		s.sheet = ui.Stack(ui.DrawText(ui.Text{Tab: s.tab, FontSize: set.FontSize, LineHeight: set.LineHeight, Lines: r.book.LineSpacing(r.doc),
			Margin: set.Margin, Dir: set.Direction[r.key]}, s.rd.fonts, s.scr.W, s.tabs.Rect().Min.Y), s.tabs)
	})
}

// dockRect is where the dock is on the screen: its tab over the tabs, or the whole screen for the contents.
func (s *session) dockRect() image.Rectangle {
	if s.cv != nil {
		return s.rd.over.Rect
	}
	rect := image.Rectangle{}
	for _, p := range []*ui.Panel{s.nav, s.sheet} {
		if p != nil {
			rect = rect.Union(p.Rect())
		}
	}
	return rect
}

// showTab shows the dock's tab, in one refresh of what it and the tab before it cover.
func (s *session) showTab(tab string) {
	old := s.dockRect()
	s.dockTab = tab
	s.drawMenu()
	s.refresh(old.Union(s.dockRect()), device.WfREAGL)
	fmt.Println("dock:", tab)
}

// listening says whether the Listen tab is shown, its Play, volume or Connect answering a touch.
func (s *session) listening() bool {
	return s.dockTab == "listen" && s.sheet != nil && s.list == nil && s.sp.kind == "sound"
}

// drawListen draws the Listen tab again, as the headphones and the volume are now, and refreshes it with waveform.
func (s *session) drawListen(waveform uint32) {
	old := s.sheet.Rect()
	ui.InLanguage(s.dockLang(), func() { s.sheet = ui.Stack(s.sp.draw(0), s.tabs) })
	s.refresh(old.Union(s.sheet.Rect()), waveform)
}

// dockLang is the language the dock is drawn in: the book's, when the interface has words in it, else English
// (2026-12-06, the maintainer: the bar and the library the same in every book, the dock the book's; its tabs in the
// same order whatever the language, only their words translated).
func (s *session) dockLang() string {
	if slices.Contains(ui.Languages(), s.langCode) {
		return s.langCode
	}
	return "en"
}

// drawTopBar draws the bar over the dock (docs/design/system.html): the book's title, the time, the light and the
// battery, filled while their panel is open, and Close (×), back to the library, where the library has its menu.
func (s *session) drawTopBar() {
	s.topBar = ui.DrawTopBar(withBattery(ui.TopBar{Title: s.r.pub.Manifest.Metadata.Title(), Time: shownNow().Format("03:04"),
		TimeLang: s.dockLang(), Close: true, LightOn: s.list != nil && s.kind == "light",
		BatteryOn: s.list != nil && s.kind == "level"}, s.dev), s.rd.fonts, s.scr.W)
	s.barShown = barState(s.dev)
	if s.cv != nil { // the contents' header is the bar
		s.cv.SetHead(s.topBar)
	}
}

// barChanged answers what may have changed what the bar shows (a charger plugged or unplugged, a new minute, a wake):
// with the bar on the page, it is drawn again when its battery or clock would change, and only it is refreshed. While
// reading, nothing.
func (s *session) barChanged() {
	if s.nav == nil && s.sheet == nil && s.list == nil && s.cv == nil {
		return
	}
	if now := barState(s.dev); now != s.barShown {
		s.drawTopBar()
		s.refresh(s.topBar.Rect(), device.WfREAGL)
	}
}

// barState is what the bar's battery and clock show: they are drawn again when it changes.
func barState(d *device.Device) string {
	b, charging, full := shownBattery(d)
	return fmt.Sprint(b, charging, full, shownNow().Format("03:04"))
}

// closeMenu takes the bar, the dock and any panel off the page.
func (s *session) closeMenu() {
	s.closeContents()
	s.mn, s.sel, s.nav, s.sheet, s.list, s.tabs = nil, nil, nil, nil, nil, nil
	s.alone = false
	s.showPage(device.WfREAGL, false)
}

// closeContents lets the contents go, if shown.
func (s *session) closeContents() {
	if s.cv != nil {
		s.cv.Close()
		s.cv = nil
	}
}

// jump goes to page at of document doc from the dock or the table of contents, the place before it kept for "Back to
// page".
func (s *session) jump(doc, at int) {
	d, a, n := s.r.doc, s.r.at, s.r.page()+1
	if !s.r.seek(doc, at) {
		return
	}
	s.backDoc, s.backAt, s.backPage = d, a, n
	s.closeContents()
	s.mn, s.sel, s.nav, s.sheet, s.list, s.tabs = nil, nil, nil, nil, nil, nil
	s.alone = false
	s.show()
	fmt.Printf("went to document %d page %d (from document %d page %d)\n", s.r.doc, s.r.at, d, a)
}

// inContents handles a touch on the dock's Contents tab: a swipe turns its pages (in the book's direction, or up for
// the next), a tap on an entry goes there; the bar, the tabs and a panel the bar opened answer as over any tab.
func (s *session) inContents(g device.Gesture) {
	cv := s.cv
	switch {
	case g.Hold != device.NotHeld:
	case s.list != nil || !g.Swipe && (cv.HeadAt(g.X, g.Y) != "" || cv.FootAt(g.X, g.Y) != ""):
		s.inMenu(g)
	case g.Swipe:
		forward := (g.DX < 0) != s.r.rtl
		if abs(g.DY) > abs(g.DX) {
			forward = g.DY < 0
		}
		if n := cv.Page() + map[bool]int{true: 1, false: -1}[forward]; n >= 0 && n < cv.Pages() {
			cv.SetPage(n)
			s.showPage(device.WfREAGL, false)
		}
	default:
		if i := cv.EntryAt(g.X, g.Y); i >= 0 {
			s.jump(s.toc[i].doc, s.r.entryAt(s.toc[i]))
		}
	}
}

// inMenu handles a tap with the dock, the sheet or a panel open: a button tapped is applied (the page laid out again
// if need be), a tap off them all closes them (docs/design/system.html: panels close to the page).
func (s *session) inMenu(g device.Gesture) {
	r := s.r
	if s.list != nil && s.alone && s.kind == "notice" { // a notice over the page alone (tellSkipped): any tap closes it, to the page
		rect := s.list.Rect()
		s.list, s.alone = nil, false
		s.refresh(rect, device.WfREAGL)
		return
	}
	if s.list != nil { // a panel the bar opened: its buttons, else a tap anywhere closes it
		id := ""
		if !g.Swipe || s.kind == "light" { // a slider's knob dragged: the value where the finger was lifted
			id = s.list.At(g.X, g.Y)
		}
		if s.kind == "light" && id != "" { // the light; the panel stays open
			redraw, clean := s.sp.tap(s.list, id, g)
			switch {
			case clean:
				if redraw { // dark mode's switch drawn as it is now
					s.list = s.sp.draw(s.topBar.Rect().Dy())
				}
				s.turns = 0
				s.showPage(device.WfGC16, true)
			case redraw:
				old := s.list.Rect()
				s.list = s.sp.draw(s.topBar.Rect().Dy())
				s.refresh(old.Union(s.list.Rect()), device.WfREAGL)
			}
			return
		}
		rect := s.list.Rect().Union(s.topBar.Rect())
		s.list, s.alone = nil, false
		s.drawTopBar()
		s.refresh(rect, device.WfREAGL)
		return
	}
	if s.listening() && g.Y >= s.sheet.Rect().Min.Y && g.Y < s.tabs.Rect().Min.Y { // the Listen tab's own buttons
		switch id := s.sheet.At(g.X, g.Y); id {
		case "":
		case "play": // the narration from the page shown
			s.closeMenu()
			s.readAloud(nil)
		default: // the volume, Connect or Disconnect; the tab stays
			if redraw, _ := s.sp.tap(s.sheet, id, g); redraw {
				s.drawListen(device.WfREAGL)
			}
		}
		return
	}
	// the button tapped: on the highlight's panel, else the dock, else the bar over it
	id := ""
	panels := []*ui.Panel{s.mn}
	if s.mn == nil {
		panels = []*ui.Panel{s.sheet, s.nav, s.tabs, s.topBar}
	}
	for _, p := range panels {
		if p != nil && id == "" && !g.Swipe {
			id = p.At(g.X, g.Y)
		}
	}
	switch {
	case g.Swipe:
	case id == "topbar-close": // back to the library
		s.leave()
	case id == "topbar-battery": // its level in a box under it, closed by the next tap
		b, charging, full := shownBattery(s.dev)
		box := s.topBar.Box("topbar-battery")
		s.list, s.kind = ui.DrawBattery(b, ui.BatteryState(b, charging, full), s.topBar.Rect().Dy(), box, s.rd.fonts, s.scr.W), "level"
		s.drawTopBar() // the battery inverted while its level is open
		s.refresh(s.list.Rect().Union(s.topBar.Rect()), device.WfREAGL)
	case id == "topbar-light": // the Light panel under the bar, the sun filled
		if s.sp.openLight() {
			s.list, s.kind = s.sp.draw(s.topBar.Rect().Dy()), "light"
			s.drawTopBar()
			s.refresh(s.list.Rect().Union(s.topBar.Rect()), device.WfREAGL)
		}
	case strings.HasPrefix(id, "topbar-"): // the title: nothing
	case id == "dock-progress":
		s.showTab("progress")
	case id == "contents":
		s.showTab("contents")
	case id == "chapter-prev" || id == "chapter-next":
		s.chapter(id == "chapter-next")
	case id == "progress":
		share := s.nav.Share(g.X, r.rtl)
		doc, at := int(share*float64(len(r.spine))), 0
		if !s.rest {
			n := int(share * float64(r.book.Pages()-1))
			doc = r.book.PageLines()[n].Spine
			first, _ := r.book.Layout(doc)
			at = n - first
		}
		s.jump(min(doc, len(r.spine)-1), at)
	case id == "back":
		s.jump(s.backDoc, s.backAt)
	case id == "read-aloud" && !s.dev.CanPlay(): // no player of ours on this device yet: a notice, the dock under it
		s.notice("listen-not-here")
	case id == "no-narration": // Listen, faint, in a book with no narration: a tap says why rather than doing nothing
		s.notice("listen-no-narration")
	case id == "read-aloud": // the Listen tab: Play with headphones, else Connect first
		if s.sp.openSound() {
			s.showTab("listen")
		}
	case id == "text":
		s.showTab("text")
	case id == "tab-text" || id == "tab-page": // the Text tab's other view
		old := s.sheet.Rect()
		s.tab = map[bool]string{true: "page", false: "text"}[id == "tab-page"]
		s.drawSheet()
		s.refresh(old.Union(s.sheet.Rect()), device.WfREAGL)
	case id == "hl-make" && s.sel != nil:
		s.mark()
	case id == "hl-remove" && s.sel != nil && s.sel.hl >= 0:
		i := s.sel.hl
		r.marks.list = append(r.marks.list[:i], r.marks.list[i+1:]...)
		r.marks.save()
		s.mn, s.sel = nil, nil
		s.relayer()
		s.showPage(device.WfREAGL, false)
		fmt.Printf("highlight %d removed\n", i+1)
	case id == "hl-meaning" && s.meaning != nil && s.sel != nil:
		s.showMeaning()
	case id == "meaning-more" && s.meaning != nil:
		s.openMeaningPage()
	case id == "hl-say": // the word's own sound, the menu closed first so its underline shows
		i := s.sayCue
		s.closeMark()
		s.sayWord(i)
	case id == "hl-listen":
		from := s.from
		s.closeMark()
		s.readAloud(&from)
	case id != "": // a setting on the sheet
		t := time.Now()
		old := s.sheet.Rect()
		relayout := s.set.change(id, r.key, r.book.LineSpacing(r.doc))
		s.set.save(s.rd.dir)
		r.direct(s.set.Direction[r.key])
		if !relayout { // the page as it was: the sheet alone drawn again
			s.drawSheet()
			s.refresh(old.Union(s.sheet.Rect()), device.WfREAGL)
			break
		}
		s.o = s.set.options(s.scr.W, s.scr.H, s.dev.Colour())
		r.relayout(s.o)
		s.forget()
		s.shown = s.rd.pages.get(r, r.doc, r.at, r.page())
		s.ahead, s.rest = true, !r.restored
		fmt.Printf("%s: text %g px, lines %g, margin %d: document %d page %d in %.0f ms (cache %v)\n", id,
			s.o.FontSize, s.o.LineHeight, s.o.Margin, r.doc, r.at, ms(t), r.restored)
		s.drawMenu()
		s.showPage(device.WfREAGL, false)
	case s.mn != nil:
		if !image.Pt(g.X, g.Y).In(s.mn.Rect()) { // off the menu: closed, the words left as they were
			s.closeMark()
		}
	default: // off the bar, the dock and the sheet: back to the page
		if !s.over(g.X, g.Y) {
			s.closeMenu()
		}
	}
}

// over says whether (x, y) is on the bar or the dock.
func (s *session) over(x, y int) bool {
	if s.cv != nil {
		return true
	}
	for _, p := range []*ui.Panel{s.topBar, s.nav, s.sheet} {
		if p != nil && image.Pt(x, y).In(p.Rect()) {
			return true
		}
	}
	return false
}

// notice shows the notice of words key in the middle of the screen, over the dock. Its notices answer the dock's
// Listen, so they are in the dock's language (the book's, dockLang), as the tab tapped.
func (s *session) notice(key string) {
	fmt.Println("notice:", key)
	ui.InLanguage(s.dockLang(), func() { s.list = ui.DrawNotice(key, "", s.rd.fonts, s.scr.W) })
	s.kind, s.alone = "notice", false               // over the dock; tellSkipped's over the page alone
	s.list.SetY((s.scr.H - s.list.Rect().Dy()) / 2) // in the middle of the screen, as every dialog
	s.refresh(s.list.Rect(), device.WfREAGL)
}
