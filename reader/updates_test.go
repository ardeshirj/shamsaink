package main

import (
	"os"
	"testing"
	"time"
)

// The weekly check is due a week after the last check, with none kept, with one unreadable, or one in the future.
func TestCheckDue(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	if !checkDue(dir, now) {
		t.Error("no check kept: not due")
	}
	keep := func(s string) { os.WriteFile(checkedFile(dir), []byte(s+"\n"), 0o644) }
	for _, c := range []struct {
		kept string
		due  bool
	}{
		{now.Add(-6 * 24 * time.Hour).Format(time.RFC3339), false},
		{now.Add(-autoEvery).Format(time.RFC3339), true},
		{now.Add(-30 * 24 * time.Hour).Format(time.RFC3339), true},
		{now.Add(24 * time.Hour).Format(time.RFC3339), true}, // the clock set back
		{"garbled", true},
	} {
		keep(c.kept)
		if got := checkDue(dir, now); got != c.due {
			t.Errorf("kept %q: due %v, want %v", c.kept, got, c.due)
		}
	}
}
