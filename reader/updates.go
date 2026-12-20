package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"shamsainkreader/device"
	"shamsainkreader/ui"
	"shamsainkreader/update"
)

// Updates over Wi-Fi from Settings' Updates row (roadmap step 2; the package update): Check asks before turning Wi-Fi
// on when it is off, reads latest.json, and offers a newer version; Update downloads it, verifies it, installs it and
// ends the reader with update.RestartCode, so the launcher starts the new version (and undoes it if it does not reach
// the library). Wi-Fi turned on for it is turned off again after. Also once a week by itself, riding a connection
// made for something else (autoCheck, below): never turning Wi-Fi on for it.

// errRestart ends the library once an update is installed: main exits with update.RestartCode.
var errRestart = errors.New("an update was installed: restarting")

// What an update's check or download sent back to the library's loop.
type updMsg struct {
	kind   string        // "checked", "progress", "installed" or "failed"
	latest update.Latest // checked: the newer release (Version "" when there is none)
	err    error         // checked or failed: what went wrong
	share  int           // progress: per cent downloaded
}

// updater is the update under way in the library: at most one check or download.
type updater struct {
	out     chan updMsg
	cancel  context.CancelFunc
	latest  update.Latest // the newer release offered
	busy    bool          // a check or download under way
	auto    bool          // the check under way is the weekly one (autoCheck): nothing shown unless it finds one
	rode    bool          // the version offered was found by the weekly one: Wi-Fi isn't the update's own
	shown   int           // the share last drawn, and when
	shownAt time.Time
}

func newUpdater() *updater { return &updater{out: make(chan updMsg, 1)} }

// updateDevice is the package's device name for this device ("" when it has no updates over Wi-Fi yet).
func (rd *reader) updateDevice() string {
	switch rd.dev.Kind {
	case device.Kobo:
		return "kobo"
	case device.Kindle:
		return "kindle"
	}
	return ""
}

// The weekly check (2026-12-20, the maintainer): once a week at most, and only while Wi-Fi is on because the reader
// turned it on for something else (a catalogue, a dictionary). A reader who never taps Check still hears of a new
// version, and FarsiEPUB's count of checks a week is near the number of readers, with no ID sent or kept. Never in the
// simulator (CI) or with Wi-Fi already on (a test run's SSH, the Developer panel): those are not readers.
const autoEvery = 7 * 24 * time.Hour

// checkedFile keeps when latest.json was last read (either check): an RFC 3339 time, beside settings.json.
func checkedFile(dir string) string { return filepath.Join(dir, "update-checked") }

// checkDue says whether the weekly check is due at now: a week since the last check, or none kept, or one kept in
// the future (the clock set back).
func checkDue(dir string, now time.Time) bool {
	b, err := os.ReadFile(checkedFile(dir))
	if err != nil {
		return true
	}
	t, err := time.Parse(time.RFC3339, strings.TrimSpace(string(b)))
	return err != nil || t.After(now) || now.Sub(t) >= autoEvery
}

// check reads latest.json in the background; a release with no package for this device is no newer one. A check
// that reached it is kept as the last (checkedFile).
func (rd *reader) updateCheck(u *updater) {
	ctx, cancel := context.WithCancel(context.Background())
	u.cancel, u.busy = cancel, true
	url := update.URL(rd.dir, ui.DevMode)
	go func() {
		t := time.Now()
		l, err := update.Check(ctx, url)
		m := updMsg{kind: "checked", err: err}
		if err == nil {
			os.WriteFile(checkedFile(rd.dir), []byte(time.Now().UTC().Format(time.RFC3339)+"\n"), 0o644)
		}
		switch {
		case err != nil:
			fmt.Printf("update: %s: %v\n", url, err)
		case !update.Newer(l.Version, version):
			fmt.Printf("update: %s is the latest (%s says %s, in %.0f ms)\n", version, url, l.Version, ms(t))
		case l.Packages[rd.updateDevice()].URL == "":
			fmt.Printf("update: %s has no package for %s\n", l.Version, rd.updateDevice())
		default:
			fmt.Printf("update: %s is newer than %s (in %.0f ms)\n", l.Version, version, ms(t))
			m.latest = l
		}
		u.out <- m
	}()
}

// download fetches, verifies and installs u.latest in the background, its share sent as it comes (a share is dropped
// when the loop has not taken the last one: only the newest matters).
func (rd *reader) updateDownload(u *updater) {
	ctx, cancel := context.WithCancel(context.Background())
	u.cancel, u.busy = cancel, true
	l, dev := u.latest, rd.updateDevice()
	keys := update.Keys(rd.dir, ui.DevMode)
	launcher := update.LauncherPath // the Kobo's (Install ignores it for the Kindle)
	if device.Sim() {
		launcher = ""
	}
	go func() {
		t := time.Now()
		fail := func(err error) { u.out <- updMsg{kind: "failed", err: err} }
		if err := update.Prepare(rd.dir); err != nil {
			fail(err)
			return
		}
		pkg := update.PackagePath(rd.dir)
		last := -1
		err := update.Download(ctx, l.Packages[dev], dev, l.Version, keys, pkg, func(done, total int64) {
			if s := int(done * 100 / total); s != last {
				last = s
				select {
				case u.out <- updMsg{kind: "progress", share: s}:
				default:
				}
			}
		})
		if err != nil {
			fmt.Printf("update: %s: %v\n", l.Version, err)
			fail(err)
			return
		}
		fmt.Printf("update: %s downloaded and verified in %.1f s (%d bytes)\n", l.Version, time.Since(t).Seconds(), l.Packages[dev].Size)
		if err := update.Install(pkg, rd.dir, dev, l.Version, launcher); err != nil {
			fmt.Printf("update: %s not installed: %v\n", l.Version, err)
			fail(err)
			return
		}
		u.out <- updMsg{kind: "installed"}
	}()
}

// updateNotice is the notice for what went wrong: its words, icon and note.
func updateNotice(err error) (key, icon string) {
	switch {
	case errors.Is(err, update.ErrCut):
		return "update-cut", "warning-circle"
	case errors.Is(err, update.ErrUnverified):
		return "update-unverified", "warning-circle"
	case errors.Is(err, update.ErrUnreachable):
		return "update-unreachable", "warning-circle"
	}
	return "update-cut", "warning-circle" // the storage (full, failing): nothing was changed either
}

// autoCheck starts the weekly check when it is due (checkDue), on a connection the reader made for something else
// that has just come up: nothing asked, nothing shown unless a newer version is found (updMessage).
func (s *libraryScreen) autoCheck() {
	rd := s.rd
	switch {
	case device.Sim(), rd.updateDevice() == "", s.upd.busy, !rd.dev.WiFiTurnedOn(), !checkDue(rd.dir, time.Now()):
		return
	}
	fmt.Println("update: the weekly check")
	s.upd.auto = true
	rd.updateCheck(s.upd)
}
