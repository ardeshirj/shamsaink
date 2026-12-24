package device

import (
	"encoding/binary"
	"io"
	"os"
	"strings"
	"sync/atomic"
	"time"
)

// The headphones' own buttons (the Kobo, firmware 6): BlueZ makes an input device for a connected pair, named after it
// with " (AVRCP)" ("Bozy (AVRCP)"), and turns what the pair sends into keys on it; the device goes when the pair does.
// Measured 2026-12-23 (the maintainer's pair): a single press of play/pause sends Play (KEY_PLAYCD) every time, never
// Pause, as nothing tells the pair that we play; pressed twice or three times quickly, Next or Previous. So each of
// play, pause and play/pause is a toggle; next and previous are 15 s on and back.

// Media keys, in Event.Media.
const (
	MediaToggle   = 1 // play, pause or play/pause: playing, a pause; else play on
	MediaNext     = 2 // next track: 15 s on
	MediaPrevious = 3 // previous track: 15 s back
)

// Linux's key codes for them.
const (
	keyNextSong     = 163
	keyPlayPause    = 164
	keyPreviousSong = 165
	keyPlayCD       = 200
	keyPauseCD      = 201
)

// mediaOf is the media key a key code is, 0 for none.
func mediaOf(code uint16) int {
	switch code {
	case keyPlayPause, keyPlayCD, keyPauseCD:
		return MediaToggle
	case keyNextSong:
		return MediaNext
	case keyPreviousSong:
		return MediaPrevious
	}
	return 0
}

// mediaNodeIn is the input node of the headphones' buttons in the text of /proc/bus/input/devices, "" if none.
func mediaNodeIn(list string) string {
	for _, block := range strings.Split(list, "\n\n") {
		if !strings.Contains(block, ` (AVRCP)"`) {
			continue
		}
		for _, f := range strings.Fields(block) {
			if _, node, ok := strings.Cut(f, "Handlers="); ok && strings.HasPrefix(node, "event") {
				return "/dev/input/" + node
			}
			if strings.HasPrefix(f, "event") {
				return "/dev/input/" + f
			}
		}
	}
	return ""
}

// mediaKeys sends an Event{Media} for each press of the headphones' buttons until done is closed: their input device
// looked for every 2 s while there is none, read while it is there. A press counts as the reader being used (the idle
// sleep), and does nothing while the device dozes. The Kobo and the simulated one only.
func (d *Device) mediaKeys(out chan<- Event, done <-chan struct{}) {
	if d.Kind != Kobo && !Sim() {
		return
	}
	var f atomic.Pointer[os.File] // the device's file while it is read
	stopped := make(chan struct{})
	go func() { // the device's file closed on done, ending a read
		<-done
		close(stopped)
		if g := f.Load(); g != nil {
			g.Close()
		}
	}()
	go func() {
		for {
			select {
			case <-stopped:
				return
			default:
			}
			b, _ := os.ReadFile(hw("/proc/bus/input/devices"))
			node := mediaNodeIn(string(b))
			if node == "" {
				select {
				case <-stopped:
					return
				case <-time.After(2 * time.Second):
				}
				continue
			}
			g, err := openInput(hw(node))
			if err != nil {
				time.Sleep(2 * time.Second)
				continue
			}
			f.Store(g)
			select { // done while it was opened
			case <-stopped:
				g.Close()
				return
			default:
			}
			var ev [16]byte
			for {
				if _, err := io.ReadFull(g, ev[:]); err != nil {
					break // the pair gone (or done)
				}
				typ, code, val := binary.LittleEndian.Uint16(ev[8:]), binary.LittleEndian.Uint16(ev[10:]), binary.LittleEndian.Uint32(ev[12:])
				m := mediaOf(code)
				if typ != evKey || val != 1 || m == 0 || d.dozing.Load() {
					continue
				}
				d.active.Store(time.Now().UnixNano())
				d.busy()
				select {
				case out <- Event{Media: m}:
				default:
				}
			}
			f.Store(nil)
			g.Close()
		}
	}()
}
