package main

import (
	"bytes"
	"testing"
)

// A book is in Farsi by its stated language; with none, by its direction.
func TestPersian(t *testing.T) {
	for _, c := range []struct {
		langs    []string
		rtl, out bool
	}{{[]string{"fa"}, false, true}, {[]string{"fa-IR"}, false, true}, {[]string{"per"}, false, true},
		{[]string{"en"}, true, false}, {[]string{"ar"}, true, false}, {[]string{"en", "fa"}, false, true},
		{nil, true, true}, {nil, false, false}} {
		if got := persian(c.langs, c.rtl); got != c.out {
			t.Errorf("persian(%v, %v) = %v", c.langs, c.rtl, got)
		}
	}
}

// A book's cache is used only by the version of the reader that wrote it: after an update, each book is laid out once
// more (cacheHead).
func TestCacheKeptByVersion(t *testing.T) {
	data := []byte("INDM\x06\x00\x00\x00 the engine's cache")
	file := cacheFile(data, "v0.19.0")
	if got, ok := cacheData(file, "v0.19.0"); !ok || !bytes.Equal(got, data) {
		t.Errorf("the same version: %q %v", got, ok)
	}
	for _, v := range []string{"v0.18.0", "v0.19.0-1-gabc1234", "v0.19"} {
		if _, ok := cacheData(file, v); ok {
			t.Errorf("written by v0.19.0, used by %s", v)
		}
	}
	if _, ok := cacheData(data, "v0.19.0"); ok {
		t.Error("a cache from before the header used")
	}
}
