package main

import (
	"errors"
	"testing"
)

// A panic in a step is its error; an error or nil passes through.
func TestSafely(t *testing.T) {
	if err := safely("a step", func() error { panic("a bad picture") }); !errors.Is(err, errPanicked) {
		t.Errorf("a panic: %v", err)
	}
	cut := errors.New("cut")
	if err := safely("a step", func() error { return cut }); err != cut {
		t.Errorf("an error: %v", err)
	}
	if err := safely("a step", func() error { return nil }); err != nil {
		t.Errorf("none: %v", err)
	}
}
