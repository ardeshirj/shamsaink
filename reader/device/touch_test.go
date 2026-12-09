package device

import (
	"encoding/binary"
	"os"
	"testing"
	"time"
)

// The touch screen as the Kobo Libra Colour reports it (captured 2026-11-20): the finger's tracking id again in every
// report, about 70 a second, and the lift's report with a position of its own (back where the finger came down).

// A finger's reports, as the kernel writes them: each point a report (the id, x, y, then a sync) 14 ms apart, then the
// lift (lift: its x and y, which may differ from the last point's, then id -1).
type kobo struct {
	w  *os.File
	at time.Duration
}

func (k *kobo) ev(typ, code uint16, val int32) {
	var b [16]byte
	binary.LittleEndian.PutUint32(b[0:], uint32(k.at/time.Second))
	binary.LittleEndian.PutUint32(b[4:], uint32(k.at%time.Second/time.Microsecond))
	binary.LittleEndian.PutUint16(b[8:], typ)
	binary.LittleEndian.PutUint16(b[10:], code)
	binary.LittleEndian.PutUint32(b[12:], uint32(val))
	k.w.Write(b[:])
}

func (k *kobo) report(id int32, x, y int) {
	k.ev(evAbs, absMTTrackingID, id)
	k.ev(evAbs, absMTPositionX, int32(x))
	k.ev(evAbs, absMTPositionY, int32(y))
	k.ev(evSyn, synReport, 0)
	k.at += 14 * time.Millisecond
}

func (k *kobo) lift(x, y int) {
	k.ev(evAbs, absMTPositionX, int32(x))
	k.ev(evAbs, absMTPositionY, int32(y))
	k.ev(evAbs, absMTTrackingID, -1)
	k.ev(evSyn, synReport, 0)
	k.at += 14 * time.Millisecond
}

func koboTouch(t *testing.T) (*kobo, <-chan Event) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { w.Close(); r.Close() })
	out := make(chan Event, 8)
	go readTouches(r, func(x, y int) (int, int) { return x, y }, out, 0, 0)
	return &kobo{w: w, at: 1000 * time.Second}, out
}

func next(t *testing.T, out <-chan Event) Event {
	select {
	case e := <-out:
		return e
	case <-time.After(3 * time.Second):
		t.Fatal("no gesture")
	}
	return Event{}
}

// A tap: the same id in each report is one finger, and its place is where it came down.
func TestTouchRepeatedIDTap(t *testing.T) {
	k, out := koboTouch(t)
	for i := 0; i < 10; i++ {
		k.report(650, 1020-i/3, 1041)
	}
	k.lift(1020, 1041)
	e := next(t, out)
	if e.Swipe || e.Hold != NotHeld || e.X != 1020 || e.Y != 1041 {
		t.Errorf("tap: %+v, want a tap at 1020,1041", e.Gesture)
	}
}

// A swipe: measured from where the finger came down to where it last was, not from its last report (which made a
// swipe look like a tap), nor to the lift's own position (which jumps back to the start).
func TestTouchRepeatedIDSwipe(t *testing.T) {
	k, out := koboTouch(t)
	for i := 0; i <= 30; i++ {
		k.report(652, 1152-23*i, 1013)
	}
	k.lift(1152, 1013) // the lift's report back at the start, as the Kobo's first touch did
	e := next(t, out)
	if !e.Swipe || e.DX != -690 || e.X != 1152 {
		t.Errorf("swipe: %+v, want a swipe from 1152 by -690", e.Gesture)
	}
}

// A finger that moves early and stays down past holdTime is a slow swipe, not a hold: each report used to start a hold's
// timer of its own, and the first, never stopped, made it a hold (a word chosen by accident).
func TestTouchRepeatedIDSlowSwipeNoHold(t *testing.T) {
	k, out := koboTouch(t)
	for i := 0; i < 10; i++ {
		k.report(653, 597+40*i, 924) // moved well past holdStill in the first reports
	}
	time.Sleep(holdTime + 300*time.Millisecond)
	k.report(653, 1000, 924)
	k.lift(1000, 924)
	e := next(t, out)
	if e.Hold != NotHeld || !e.Swipe {
		t.Errorf("slow swipe: %+v, want a swipe, no hold", e.Gesture)
	}
}

// A finger held still past holdTime is a hold, and its drop where it last was.
func TestTouchRepeatedIDHold(t *testing.T) {
	k, out := koboTouch(t)
	for i := 0; i < 10; i++ {
		k.report(651, 900, 1117)
	}
	if e := next(t, out); e.Hold != Held || e.X != 900 || e.Y != 1117 {
		t.Fatalf("hold: %+v, want held at 900,1117", e.Gesture)
	}
	k.report(651, 900, 1117) // a report while held: a drag, where the finger is
	k.lift(1020, 1041)
	e := next(t, out)
	for e.Hold == Dragged {
		e = next(t, out)
	}
	if e.Hold != Dropped || e.X != 900 || e.Y != 1117 {
		t.Errorf("drop: %+v, want dropped at 900,1117", e.Gesture)
	}
}

// A stylus's report, as the Kobo Libra Colour's screen writes one (captured 2026-12-08): the id, the pen's tool type, its
// pressure and its distance from the glass, the driver's "touching" key, then x and y.
func (k *kobo) pen(id, pressure int32, x, y int) {
	k.ev(evAbs, absMTTrackingID, id)
	k.ev(evAbs, absMTToolType, mtToolPen)
	k.ev(evAbs, absMTPressure, pressure)
	k.ev(evAbs, 0x3b, 15) // ABS_MT_DISTANCE
	k.ev(1, 0x14a, 1)     // BTN_TOUCH
	k.ev(evAbs, absMTPositionX, int32(x))
	k.ev(evAbs, absMTPositionY, int32(y))
	k.ev(evSyn, synReport, 0)
	k.at += 14 * time.Millisecond
}

// A stylus over the glass is no touch: the one the screen reports by itself while a page's ink moves (16 reports, pressure
// 0) gives no gesture, and the finger's tap after it is the first.
func TestTouchHoveringPenIsNoTouch(t *testing.T) {
	k, out := koboTouch(t)
	k.report(7, 780, 900) // a tap before it: where a gesture from the pen's lift would wrongly be
	k.lift(780, 900)
	next(t, out)
	for i := 0; i < 15; i++ {
		k.pen(369, 0, 1499, 323)
	}
	k.penAway(369, 1499, 323)
	k.report(7, 780, 632) // a test's tap: no tool type, no pressure
	k.lift(780, 632)
	e := next(t, out)
	if e.Swipe || e.Hold != NotHeld || e.X != 780 || e.Y != 632 {
		t.Errorf("after a hovering pen: %+v, want the tap at 780,632 alone", e.Gesture)
	}
	select {
	case e := <-out:
		t.Errorf("a second gesture: %+v", e.Gesture)
	case <-time.After(100 * time.Millisecond):
	}
}

// The stylus's last report, as captured: the id and the rest once more, then the lift, in one report.
func (k *kobo) penAway(id int32, x, y int) {
	k.ev(evAbs, absMTTrackingID, id)
	k.ev(evAbs, absMTToolType, mtToolPen)
	k.ev(evAbs, absMTPressure, 0)
	k.ev(evAbs, 0x3b, 15)
	k.ev(evAbs, absMTPositionX, int32(x))
	k.ev(evAbs, absMTPositionY, int32(y))
	k.ev(evAbs, absMTTrackingID, -1)
	k.ev(1, 0x14a, 0)
	k.ev(evSyn, synReport, 0)
	k.at += 14 * time.Millisecond
}

// A stylus that comes down is a touch from there, lifted once it is over the glass again.
func TestTouchPenDownIsATap(t *testing.T) {
	k, out := koboTouch(t)
	k.pen(400, 0, 500, 600) // coming near
	for i := 0; i < 5; i++ {
		k.pen(400, 900, 510, 610)
	}
	k.pen(400, 0, 520, 620) // off the glass, still near
	e := next(t, out)
	if e.Swipe || e.Hold != NotHeld || e.X != 510 || e.Y != 610 {
		t.Errorf("pen down: %+v, want a tap at 510,610", e.Gesture)
	}
	k.pen(400, 0, 520, 620)
	k.penAway(400, 520, 620)
	select {
	case e := <-out:
		t.Errorf("a gesture from the pen going away: %+v", e.Gesture)
	case <-time.After(100 * time.Millisecond):
	}
}
