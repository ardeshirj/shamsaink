package main

import (
	"errors"
	"fmt"
	"runtime/debug"
)

// errPanicked is a step of background work that panicked (safely).
var errPanicked = errors.New("panicked")

// safely runs one step of background work (a cover made, a book opened, its narration read), a panic in it caught:
// logged with its stack and returned as errPanicked, so one bad book or picture is one failed step, as an error would
// be, not the reader ended (a panic in any goroutine ends a Go program; review R4, 2026-12-12). The event loop's own
// work is not wrapped: a panic there is a bug to see.
func safely(what string, f func() error) (err error) {
	defer func() {
		if p := recover(); p != nil {
			fmt.Printf("%s: panicked: %v\n%s", what, p, debug.Stack())
			err = fmt.Errorf("%s: %w: %v", what, errPanicked, p)
		}
	}()
	return f()
}
