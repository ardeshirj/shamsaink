package main

import (
	"math"
	"testing"
)

// The stretch keeps the clock (exactly len/speed long) and the pitch (a tone's zero crossings a second unchanged).
func TestStretch(t *testing.T) {
	const rate, ch, secs, hz = 22050, 2, 3, 220.0
	in := make([]int16, rate*secs*ch)
	for f := 0; f < rate*secs; f++ {
		v := int16(8000 * math.Sin(2*math.Pi*hz*float64(f)/rate))
		in[f*ch], in[f*ch+1] = v, v
	}
	crossings := func(s []int16) float64 { // a second, on the left channel, the ends left out
		n, frames := 0, len(s)/ch
		from, to := frames/10, frames*9/10
		for f := from + 1; f < to; f++ {
			if (s[(f-1)*ch] < 0) != (s[f*ch] < 0) {
				n++
			}
		}
		return float64(n) / (float64(to-from) / rate)
	}
	want := crossings(in)
	for _, sp := range speedChoices {
		out := stretch(in, ch, rate, sp)
		if got, n := len(out)/ch, int(math.Round(float64(rate*secs)/sp)); got != n {
			t.Errorf("%g×: %d frames, want %d", sp, got, n)
		}
		if got := crossings(out); math.Abs(got-want)/want > 0.03 {
			t.Errorf("%g×: %.0f crossings a second, want %.0f (the pitch kept)", sp, got, want)
		}
	}
	if out := stretch(nil, ch, rate, 1.5); len(out) != 0 {
		t.Errorf("nothing stretched: %d samples", len(out))
	}
}
