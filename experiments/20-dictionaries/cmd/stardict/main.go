// Command stardict times a StarDict dictionary as the reader would use it: open (the .ifo, the .idx and .syn read into
// memory with a table of where each word starts), then every query in a file looked up by binary search in StarDict's
// own order and its article read from the .dict.dz (github.com/ianlewis/go-dictzip, Apache-2.0, reads it from the
// middle).
//
// Our own lookup, not github.com/ianlewis/go-stardict: its Search reads the query as a glob pattern and tests each
// letter for a wildcard by its lowest byte only (syntax.Special(byte(r))), so a Farsi letter such as ت (U+062A, low
// byte '*') breaks the search; its default folding also drops the zero-width non-joiner.
//
//	stardict DICT.ifo QUERIES.txt
package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/ianlewis/go-dictzip"
)

// Dict is one StarDict dictionary open.
type Dict struct {
	Name     string
	idx, syn []byte   // the files as they are
	words    []uint32 // where each .idx entry starts
	syns     []uint32 // where each .syn entry starts
	dz       *dictzip.Reader
}

func Open(ifo string) (*Dict, error) {
	base := strings.TrimSuffix(ifo, ".ifo")
	info, err := os.ReadFile(ifo)
	if err != nil {
		return nil, err
	}
	d := &Dict{}
	for _, l := range strings.Split(string(info), "\n") {
		if v, ok := strings.CutPrefix(l, "bookname="); ok {
			d.Name = v
		}
		if l == "idxoffsetbits=64" {
			return nil, fmt.Errorf("%s: 64-bit offsets not handled", ifo)
		}
	}
	if d.idx, err = os.ReadFile(base + ".idx"); err != nil {
		return nil, err
	}
	d.words = starts(d.idx, 8) // word\0, offset u32, size u32
	if d.syn, err = os.ReadFile(base + ".syn"); err == nil {
		d.syns = starts(d.syn, 4) // word\0, index u32
	}
	f, err := os.Open(base + ".dict.dz")
	if err != nil {
		return nil, err
	}
	d.dz, err = dictzip.NewReader(f)
	return d, err
}

func starts(b []byte, tail int) []uint32 {
	var s []uint32
	for i := 0; i < len(b); {
		s = append(s, uint32(i))
		i += bytes.IndexByte(b[i:], 0) + 1 + tail
	}
	return s
}

func word(b []byte, at uint32) []byte { return b[at : at+uint32(bytes.IndexByte(b[at:], 0))] }

// cmp is StarDict's order (stardict_strcmp): ASCII letters' case ignored, then bytes.
func cmp(a, b []byte) int {
	for i := 0; i < len(a) && i < len(b); i++ {
		x, y := lower(a[i]), lower(b[i])
		if x != y {
			return int(x) - int(y)
		}
	}
	if len(a) != len(b) {
		return len(a) - len(b)
	}
	return bytes.Compare(a, b)
}

func lower(c byte) byte {
	if 'A' <= c && c <= 'Z' {
		return c + 32
	}
	return c
}

// Lookup returns the articles of a word, the word itself or one of its .syn forms, exactly as written.
func (d *Dict) Lookup(w string) ([][]byte, error) {
	q := []byte(w)
	var hits []int
	i, _ := slices.BinarySearchFunc(d.words, q, func(at uint32, q []byte) int { return cmp(word(d.idx, at), q) })
	for ; i < len(d.words) && bytes.Equal(word(d.idx, d.words[i]), q); i++ {
		hits = append(hits, i)
	}
	j, _ := slices.BinarySearchFunc(d.syns, q, func(at uint32, q []byte) int { return cmp(word(d.syn, at), q) })
	for ; j < len(d.syns) && bytes.Equal(word(d.syn, d.syns[j]), q); j++ {
		at := d.syns[j] + uint32(len(q)) + 1
		hits = append(hits, int(binary.BigEndian.Uint32(d.syn[at:])))
	}
	var out [][]byte
	for _, h := range hits {
		at := d.words[h]
		at += uint32(bytes.IndexByte(d.idx[at:], 0)) + 1
		off, size := binary.BigEndian.Uint32(d.idx[at:]), binary.BigEndian.Uint32(d.idx[at+4:])
		b := make([]byte, size)
		if _, err := d.dz.ReadAt(b, int64(off)); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, nil
}

func rss() string {
	b, _ := os.ReadFile("/proc/self/status")
	var out []string
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, "VmRSS") || strings.HasPrefix(l, "VmHWM") {
			out = append(out, strings.Join(strings.Fields(l), " "))
		}
	}
	return strings.Join(out, ", ")
}

func main() {
	t := time.Now()
	d, err := Open(os.Args[1])
	if err != nil {
		panic(err)
	}
	open := time.Since(t)
	fmt.Printf("%s: %d words, %d other forms; open %.1f ms; %s\n", d.Name, len(d.words), len(d.syns), ms(open), rss())

	f, _ := os.Open(os.Args[2])
	sc := bufio.NewScanner(f)
	var hit, miss []time.Duration
	n := 0
	for sc.Scan() {
		t := time.Now()
		as, err := d.Lookup(sc.Text())
		if err != nil {
			panic(err)
		}
		for _, a := range as {
			n += len(a)
		}
		if len(as) > 0 {
			hit = append(hit, time.Since(t))
		} else {
			miss = append(miss, time.Since(t))
		}
	}
	fmt.Printf("  found %d: %s\n  not found %d: %s\n  articles %d KB; %s\n", len(hit), stats(hit), len(miss),
		stats(miss), n/1024, rss())
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

func stats(ds []time.Duration) string {
	if len(ds) == 0 {
		return "-"
	}
	slices.Sort(ds)
	var sum time.Duration
	for _, d := range ds {
		sum += d
	}
	return fmt.Sprintf("mean %.2f ms, p95 %.2f, max %.2f", ms(sum/time.Duration(len(ds))), ms(ds[len(ds)*95/100]),
		ms(ds[len(ds)-1]))
}
