package main

import (
	"fmt"
	"testing"
)

// Wi-Fi in the usage lines (2026-11-20): read from wifi=, and an awake stretch's Wi-Fi from both its ends.
func TestUsageWiFi(t *testing.T) {
	ss := stretches(parseUsage(`usage: start at=2026-11-20T08:00:00Z battery=90 plugged=false wifi=on
usage: sleep at=2026-11-20T09:00:00Z battery=88 plugged=false wifi=on
usage: wake at=2026-11-20T17:00:00Z battery=87 plugged=false asleep=28800 wifi=on
usage: stop at=2026-11-20T18:00:00Z battery=85 plugged=false wifi=off
usage: start at=2026-11-20T19:00:00Z battery=85 plugged=false
usage: stop at=2026-11-20T19:30:00Z battery=84 plugged=false`))
	want := []string{"on", "", "on→off", ""}
	if len(ss) != len(want) {
		t.Fatalf("%d stretches, want %d", len(ss), len(want))
	}
	for i, s := range ss {
		if s.wifi() != want[i] {
			t.Errorf("stretch %d (%s): wi-fi %q, want %q", i, s.what, s.wifi(), want[i])
		}
	}
}

// Listening's stretches (2026-12-12): from a listen-start to its listen-stop, or to the sleep or stop that ends it, the
// awake stretches around them as before.
func TestUsageListening(t *testing.T) {
	ss := stretches(parseUsage(`usage: start at=2026-12-12T08:00:00Z battery=90 plugged=false
usage: listen-start at=2026-12-12T08:10:00Z battery=90 plugged=false
usage: listen-stop at=2026-12-12T09:10:00Z battery=86 plugged=false
usage: listen-start at=2026-12-12T09:20:00Z battery=86 plugged=false
usage: sleep at=2026-12-12T09:50:00Z battery=84 plugged=false
usage: wake at=2026-12-12T10:00:00Z battery=84 plugged=false asleep=600
usage: stop at=2026-12-12T10:30:00Z battery=83 plugged=false`))
	want := []string{"listening 1h00m 4", "listening 0h30m 2", "awake 1h50m 6", "asleep 0h10m 0", "awake 0h30m 1"}
	if len(ss) != len(want) {
		t.Fatalf("%d stretches, want %d", len(ss), len(want))
	}
	for i, s := range ss {
		if got := fmt.Sprintf("%s %s %d", s.what, dur(s.hours()), s.used()); got != want[i] {
			t.Errorf("stretch %d: %q, want %q", i, got, want[i])
		}
	}
}
