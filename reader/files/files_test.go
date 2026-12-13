package files

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sub", "f.txt")
	for _, s := range []string{"one", "two"} {
		if err := Write(p, []byte(s)); err != nil {
			t.Fatal(err)
		}
		if b, _ := os.ReadFile(p); string(b) != s {
			t.Errorf("got %q; want %q", b, s)
		}
	}
	if _, err := os.Stat(p + ".new"); err == nil {
		t.Error(".new left behind")
	}
}

// Copy copies to the end, counting as it goes; a failed write is werr, a failed read rerr, each with the bytes so far.
func TestCopy(t *testing.T) {
	src := strings.Repeat("x", 150<<10) // three reads of 64 KB
	var got bytes.Buffer
	var seen []int64
	done, rerr, werr := Copy(strings.NewReader(src), &got, func(n int64) { seen = append(seen, n) })
	if done != int64(len(src)) || rerr != nil || werr != nil || got.String() != src {
		t.Errorf("copied %d, %v, %v", done, rerr, werr)
	}
	if len(seen) != 3 || seen[2] != int64(len(src)) {
		t.Errorf("progress %v", seen)
	}
	cut := errors.New("cut")
	done, rerr, werr = Copy(io.MultiReader(strings.NewReader("abc"), errReader{cut}), io.Discard, nil)
	if done != 3 || !errors.Is(rerr, cut) || werr != nil {
		t.Errorf("a read failing: %d, %v, %v", done, rerr, werr)
	}
	full := errors.New("full")
	done, rerr, werr = Copy(strings.NewReader("abc"), errWriter{full}, nil)
	if done != 0 || rerr != nil || !errors.Is(werr, full) {
		t.Errorf("a write failing: %d, %v, %v", done, rerr, werr)
	}
}

type errReader struct{ err error }

func (e errReader) Read([]byte) (int, error) { return 0, e.err }

type errWriter struct{ err error }

func (e errWriter) Write([]byte) (int, error) { return 0, e.err }
