package main

import (
	"cmp"
	"fmt"
	"math"

	"shamsainkreader/device"
	"shamsainkreader/ui"
)

// The Listen sheet (ui.DrawSound), opened by the dock's Listen in a book, in the dock's place (2026-12-06: before, the
// Sound panel, opened by the bar's headphones in the library and in a book). Connected: Play (the narration from the
// page shown), the narration's volume by 10, or where its track
// is tapped or its knob dragged to; kept per pair of headphones (settings' volume, by Bluetooth address) and applied as
// a gain on our own sound (sink.setVolume), as the headphones' own volume cannot be set from the Kobo. Not connected:
// Connect, for the pair used last (settings' last_headphones; else a paired pair), in the background
// (device.ConnectHeadphones, Kobo's stuck Bluetooth service restarted if need be), the panel saying so meanwhile and
// showing the volume, or that it failed, when it ends (an Event{Sound}).

// minVolume is the lowest volume: never silent, so a narration started is always heard.
const minVolume = 10

// volumeFor is the volume (per cent) kept for the headphones at addr: 100, the sound as recorded, for a pair never set.
func (s *settings) volumeFor(addr string) int {
	if v, ok := s.Volume[addr]; ok {
		return v
	}
	return 100
}

// phonesNow is the headphones as last seen (device.Phones: never waiting), the pair connected remembered as the one to
// connect next time.
func (rd *reader) phonesNow(set *settings) device.Phones {
	p := rd.dev.Phones()
	if p.Addr != "" && p.Addr != set.LastPhones {
		set.LastPhones = p.Addr
		set.save(rd.dir)
	}
	return p
}

// drawSound draws the Listen sheet (with Stop after's and Speed's rows when stopRow: a book's, Stop after on stop, at speed) ending h px from the top of the screen (over the dock's tabs) for the headphones at addr (connected: the volume kept for
// them), or, with none, Connect in state ("", "connecting", "failed").
func (rd *reader) drawSound(set *settings, addr, state string, h int, stopRow bool, stop int, speed float64) *ui.Panel {
	s := ui.Sound{Connected: addr != "", Volume: set.volumeFor(addr), State: state, StopRow: stopRow && addr != "", Stop: stop, Speed: speed}
	if !s.Connected {
		s.Paired = rd.pairToConnect(set) != ""
		if rd.dev.Connecting() {
			s.State = "connecting"
		}
	}
	return ui.DrawSound(s, rd.fonts, rd.dev.Screen.W, h)
}

// pairToConnect is the pair Connect connects: the one connected last, else a paired pair seen, "" for none.
func (rd *reader) pairToConnect(set *settings) string {
	return cmp.Or(set.LastPhones, rd.dev.Phones().Pair)
}

// connectTap starts connecting the pair to connect (Connect): whether it started. Logs "headphones connecting".
func (rd *reader) connectTap(set *settings) bool {
	addr := rd.pairToConnect(set)
	if addr == "" || rd.dev.Connecting() {
		return false
	}
	rd.dev.ConnectHeadphones(addr)
	fmt.Println("headphones connecting")
	return true
}

// disconnectTap disconnects the headphones at addr (Disconnect): the panel turns to Connect when they are gone (an
// Event{Sound}). Logs "headphones disconnecting".
func (rd *reader) disconnectTap(addr string) {
	if addr == "" || rd.dev.Connecting() {
		return
	}
	rd.dev.DisconnectHeadphones(addr)
	fmt.Println("headphones disconnecting")
}

// soundEnded is the Sound panel's state after an Event{Sound} e: "failed" when the connection asked for failed, else
// "" (connected, or as it was); logs the end of a connection asked for.
func soundEnded(e device.Event) string {
	switch e.Connect {
	case 1:
		fmt.Println("headphones connected")
	case -1:
		fmt.Println("headphones not connected")
		return "failed"
	}
	return ""
}

// soundTap applies a tap on the Sound panel p for the headphones at addr, on its button id at x: whether the volume
// changed (the panel to draw again, and the volume set on the sound playing). Logs "volume N".
func (rd *reader) soundTap(set *settings, p *ui.Panel, addr, id string, x int) bool {
	old := set.volumeFor(addr)
	v := old
	switch id {
	case "volume-dec":
		v = (old - 1) / 10 * 10 // down to the step below
	case "volume-inc":
		v = old/10*10 + 10
	case "volume":
		v = int(math.Round(p.ShareAt("volume", x, ui.RTL())*10)) * 10
	default:
		return false
	}
	v = min(max(v, minVolume), 100)
	if v == old {
		return false
	}
	if set.Volume == nil {
		set.Volume = map[string]int{}
	}
	set.Volume[addr] = v
	set.save(rd.dir)
	fmt.Printf("volume %d\n", v)
	return true
}
