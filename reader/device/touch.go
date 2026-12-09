package device

import (
	"encoding/binary"
	"fmt"
	"image"
	"io"
	"os"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

// The touch screen, read directly (multi-touch type B; experiment 11, step 1): its coordinates are the screen's
// pixels on the Kindle PW5, and turned on the Kobo Libra Colour (13's probe: screen x = touch y, screen y = 1680 −
// touch x). KOReader lets go of it before starting us; we grab it so nothing else sees our touches.
const (
	eviocgrab       = 0x40044590
	evSyn, evAbs    = 0, 3
	synReport       = 0
	absMTSlot       = 0x2f
	absMTPositionX  = 0x35
	absMTPositionY  = 0x36
	absMTToolType   = 0x37
	absMTTrackingID = 0x39
	absMTPressure   = 0x3a
	mtToolPen       = 1                       // ABS_MT_TOOL_TYPE's value for a stylus (MT_TOOL_PEN)
	swipeMin        = 80                      // px a finger moves for a swipe, not a tap
	holdTime        = 1000 * time.Millisecond // a finger held this long is a hold (500 ms made holds by accident, 800 still some while turning pages)
	pressTime       = 600 * time.Millisecond  // a finger still this long is pressed, where the reader asks for it (QuickHold): a drag may start from it

	longTap   = 500 // ms: a tap this long is logged, to see how near holds come by accident
	holdStill = 30  // px it may move meanwhile and still be held
)

// A gesture: a tap at (x, y), or a swipe by (dx, dy); or a finger held still (hold), then moved while held (drag,
// x and y where it is) and lifted (drop, where it was lifted). Where the reader asks for it (QuickHold), a finger still
// for pressTime is pressed first: moved from there it is dragged (and dropped when lifted); lifted still before
// holdTime it is a tap after all (the reader may take it as the press's end: a word it underlined); still on, held.
type Gesture struct {
	X, Y, DX, DY int
	Swipe        bool
	Hold         Holding
}

type Holding int

const (
	NotHeld Holding = iota
	Held
	Dragged
	Dropped
	Pressed
)

// grabs are where a finger is held as soon as it is down, not after holdTime: a selection's brackets, which a finger
// drags at once (Grab).
var grabs atomic.Pointer[[]image.Rectangle]

// Grab sets the places on the screen a finger is held in as soon as it is down (none: nil); the reader sets them while
// a selection's brackets are shown.
func Grab(rs []image.Rectangle) { grabs.Store(&rs) }

// quick says whether a finger is pressed after pressTime (QuickHold).
var quick atomic.Bool

// QuickHold sets whether a finger still for pressTime is pressed (a drag may start from it, and a tap still follows if
// it is lifted before holdTime without moving): on while a book's page is shown with nothing over it, where a press
// starts choosing words 0.4 s sooner (the maintainer, 2026-12-03); off elsewhere (the library's holds stay at holdTime).
func QuickHold(on bool) { quick.Store(on) }

// grabbed says whether (x, y) is in one of the grabs.
func grabbed(x, y int) bool {
	if p := grabs.Load(); p != nil {
		for _, r := range *p {
			if image.Pt(x, y).In(r) {
				return true
			}
		}
	}
	return false
}

// touches grabs the touch screen and sends a gesture to out each time the first finger down is lifted (other fingers
// are ignored), or is held still (within holdStill) for holdTime and then moved and lifted, until the file is closed
// (which lets go of it). Moves while held are dropped when out is full. turn takes the touch's coordinates to the screen's.
func touches(path string, turn func(x, y int) (int, int), out chan<- Event) (*os.File, error) {
	f, err := openInput(path)
	if err != nil {
		return nil, err
	}
	if Sim() { // a named pipe: nothing to grab
		go readTouches(f, turn, out, 0, 0)
		return f, nil
	}
	// the grab through the file's raw fd, not Fd(): Fd() would make reads blocking, and Close could not end the read
	// in progress, so the fd and its grab would stay until the next touch (and the next grab fail as busy)
	c, err := f.SyscallConn()
	if err != nil {
		f.Close()
		return nil, err
	}
	var e syscall.Errno
	c.Control(func(fd uintptr) { _, _, e = syscall.Syscall(syscall.SYS_IOCTL, fd, eviocgrab, 1) })
	if e != 0 {
		f.Close()
		return nil, e
	}
	// where the last finger was: the kernel sends a coordinate only when it changes, so a tap at the same x or y as the
	// last one before this open (the book's back arrow, then the library's menu in the same place) would have none
	tx, ty := lastAt(c, absMTPositionX), lastAt(c, absMTPositionY)
	go readTouches(f, turn, out, tx, ty)
	return f, nil
}

// lastAt is the touch screen's last value of an axis in the first slot (EVIOCGMTSLOTS), 0 if it cannot say.
func lastAt(c syscall.RawConn, code uint32) int {
	var buf [1 + 16]int32 // the code, then a value for each of up to 16 slots
	buf[0] = int32(code)
	req := uintptr(2<<30 | uint32(len(buf)*4)<<16 | 'E'<<8 | 0x0a) // _IOC(_IOC_READ, 'E', 0x0a, size)
	var e syscall.Errno
	c.Control(func(fd uintptr) {
		_, _, e = syscall.Syscall(syscall.SYS_IOCTL, fd, req, uintptr(unsafe.Pointer(&buf[0])))
	})
	if e != 0 {
		return 0
	}
	return int(buf[1])
}

// readTouches is touches' reading, until f is closed, the finger last at (tx, ty) in the touch's coordinates.
func readTouches(f *os.File, turn func(x, y int) (int, int), out chan<- Event, tx, ty int) {
	var ev [16]byte // struct input_event on 32-bit ARM: timeval (8), type, code (2 each), value (4)
	slot := int32(0)
	x, y := turn(tx, ty)
	var down, started bool
	var id int32 // the finger's tracking id: the Kobo repeats it in every report while the finger is down
	var x0, y0 int
	var lx, ly int            // where the finger was at the last complete report: the lift's own report may jump (the Kobo's goes back to where the finger came down)
	var t0 time.Duration      // the kernel's time of the finger's first report: how long it was down, read on lifting
	var mu sync.Mutex         // the timer's goroutine sends the hold
	var holding, pressed bool // pressed: a Pressed sent (QuickHold), not yet a hold or a drag
	// A stylus over the glass, not on it (the pen's tool type, pressure 0), is not a touch. The Kobo Libra Colour's
	// screen reports one by itself while a whole page's ink moves, and marks it as touching (measured 2026-12-08, every
	// input event and refresh logged over five runs of e2e's fixed-layout, nobody touching it: 5 in ~55 whole-screen
	// refreshes, each 116-385 ms after the refresh was sent, under REAGL and GC16 alike; always tool type 1, pressure 0,
	// distance 15, 16 reports over 223-226 ms, at the touch's x 1499, y 296-323). Taken as a tap it turned a page too
	// many. The tool type and the pressure follow the tracking id in each report, so they are judged at its sync
	// (its last report gives the id again and lifts it before the sync: no gesture from a touch that never started); a
	// stylus that comes down (pressure above 0) is a touch from then, and lifted once it is over the glass again (not
	// seen on a device: no stylus here).
	var pen bool
	pressure := int32(-1) // -1: not said (a finger's, a test's tap)
	var timer, press *time.Timer
	stop := func() { // the timers of the finger down
		if timer != nil {
			timer.Stop()
		}
		if press != nil {
			press.Stop()
		}
	}
	lift := func(at time.Duration) { // the finger down is lifted: its tap, swipe or drop
		mu.Lock()
		down = false
		stop()
		h := holding
		holding, pressed = false, false
		mu.Unlock()
		// how long the finger was down (the kernel's times, not when we read them), for holds and the taps near
		// one: to tell holds made by accident (a grip, a slow press) from those meant
		if ms := (at - t0).Milliseconds(); h || ms >= longTap {
			fmt.Printf("touch: %s at %d,%d, %d ms down\n", map[bool]string{true: "hold", false: "long tap"}[h], x0, y0, ms)
		}
		if h {
			out <- Event{Gesture: Gesture{X: lx, Y: ly, Hold: Dropped}}
			return
		}
		g := Gesture{X: x0, Y: y0, DX: lx - x0, DY: ly - y0}
		g.Swipe = g.DX*g.DX+g.DY*g.DY > swipeMin*swipeMin
		out <- Event{Gesture: g}
	}
	for {
		if _, err := io.ReadFull(f, ev[:]); err != nil {
			return
		}
		typ, code := binary.LittleEndian.Uint16(ev[8:]), binary.LittleEndian.Uint16(ev[10:])
		at := time.Duration(binary.LittleEndian.Uint32(ev[0:]))*time.Second + time.Duration(binary.LittleEndian.Uint32(ev[4:]))*time.Microsecond
		val := int32(binary.LittleEndian.Uint32(ev[12:]))
		switch {
		case typ == evAbs && code == absMTSlot:
			slot = val
		case typ == evAbs && slot != 0:
		case typ == evAbs && code == absMTPositionX:
			tx = int(val)
			x, y = turn(tx, ty)
		case typ == evAbs && code == absMTPositionY:
			ty = int(val)
			x, y = turn(tx, ty)
		case typ == evAbs && code == absMTTrackingID:
			// a new finger only when its id is new: the Kobo Libra Colour repeats the id in each report (about 70 a
			// second; captured 2026-11-20), and taking each as a new touch moved the touch's start along with the
			// finger (a swipe measured from its last report looked like a tap), and started a hold's timer each time
			// without stopping the last (a swipe longer than holdTime became a hold, choosing a word by accident)
			if val >= 0 {
				if !down || val != id {
					mu.Lock()
					stop()
					holding, pressed = false, false
					mu.Unlock()
					down, started, id = true, false, val
					pen, pressure = false, -1 // said again after the id, when they are
				}
			} else if down && started {
				lift(at)
			} else if down { // lifted before a report of it was complete, or a stylus never on the glass: no gesture
				mu.Lock()
				down = false
				mu.Unlock()
			}
		case typ == evAbs && code == absMTToolType:
			pen = val == mtToolPen
		case typ == evAbs && code == absMTPressure:
			pressure = val
		case typ == evSyn && code == synReport:
			if down && pen && pressure == 0 { // a stylus over the glass: no touch, or the end of its touch
				if started {
					lift(at)
				} else {
					mu.Lock()
					down = false
					mu.Unlock()
				}
				continue
			}
			mu.Lock()
			if down {
				lx, ly = x, y
			}
			switch {
			case down && !started:
				started, x0, y0, t0 = true, x, y, at
				if grabbed(x0, y0) { // a bracket: held now, to be dragged
					holding = true
					out <- Event{Gesture: Gesture{X: x0, Y: y0, Hold: Held}}
					break
				}
				// still until pressTime, pressed (where the reader asks for it)
				if quick.Load() {
					press = time.AfterFunc(pressTime, func() {
						mu.Lock()
						defer mu.Unlock()
						if down && !holding {
							pressed = true
							out <- Event{Gesture: Gesture{X: x0, Y: y0, Hold: Pressed}}
						}
					})
				}
				// held still until then: a hold (a finger that moved first is a swipe, and stops it)
				timer = time.AfterFunc(holdTime, func() {
					mu.Lock()
					defer mu.Unlock()
					if down && !holding {
						holding = true
						out <- Event{Gesture: Gesture{X: x0, Y: y0, Hold: Held}}
					}
				})
			case down && holding:
				select {
				case out <- Event{Gesture: Gesture{X: x, Y: y, Hold: Dragged}}:
				default:
				}
			case down && (x-x0)*(x-x0)+(y-y0)*(y-y0) > holdStill*holdStill:
				stop()
				if pressed { // moved once pressed: dragged from here, dropped when lifted
					holding, pressed = true, false
					out <- Event{Gesture: Gesture{X: x, Y: y, Hold: Dragged}}
				} // else moved: a tap or a swipe, not a hold
			}
			mu.Unlock()
		}
	}
}
