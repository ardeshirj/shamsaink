package main

import "math"

// The narration's speed (the Listen tab's Speed, 2026-12-13): each part's sound stretched in time once it is decoded,
// its pitch kept, by WSOLA (overlap-add of 20 ms windows, each placed where it best continues the one before, searched
// ±8 ms on a quarter-rate mono copy). Our own: Kobo's GStreamer has scaletempo, but it takes the speed from a playback
// rate gst-launch cannot set. On the Kobo, 26 to 73 ms a second of sound (2× to 0.75×, 2026-12-13): a few per cent of
// one core, ahead of playing. 2× was found hard to follow (the maintainer, 2026-12-13): 1.5× at most.

// speedChoices are Speed's choices, slowest first.
var speedChoices = []float64{0.75, 1, 1.25, 1.5}

// stretch returns in (interleaved 16-bit samples, ch channels, rate a second) as heard at speed, its pitch kept: exactly
// len(in)/speed long (frames rounded), so the narration's clock holds across parts.
func stretch(in []int16, ch, rate int, speed float64) []int16 {
	frames := len(in) / ch
	if speed == 1 || frames == 0 || ch == 0 {
		return in
	}
	win := max(rate*20/1000, 8)
	hs := win / 2
	ha := float64(hs) * speed
	delta := rate * 8 / 1000
	const dec = 4 // the search compares a decimated mono copy
	// the input padded with silence, so the last windows reach its end
	padded := frames + win + 2*delta + int(ha) + dec
	mono := make([]float32, padded/dec+1)
	for f := 0; f < frames; f += dec {
		var s int32
		for c := 0; c < ch; c++ {
			s += int32(in[f*ch+c])
		}
		mono[f/dec] = float32(s)
	}
	sample := func(f, c int) float32 {
		if f < frames {
			return float32(in[f*ch+c])
		}
		return 0
	}
	w := make([]float32, win)
	for i := range w { // Hann: two at half overlap sum to 1
		w[i] = float32(0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/float64(win)))
	}
	outFrames := int(math.Round(float64(frames) / speed))
	acc := make([]float32, (outFrames+win)*ch)
	prev := 0
	for k := 0; k*hs < outFrames; k++ {
		ideal := int(float64(k) * ha)
		pos := ideal
		if k > 0 { // where the window best continues the last one's natural continuation
			nat := prev + hs
			best, bestScore := ideal, float32(math.Inf(-1))
			for q := max(ideal-delta, 0); q <= ideal+delta; q += dec {
				var score float32
				a, b := q/dec, nat/dec
				for j := 0; j < win/dec && a+j < len(mono) && b+j < len(mono); j++ {
					score += mono[a+j] * mono[b+j]
				}
				if score > bestScore {
					best, bestScore = q, score
				}
			}
			pos = best
		}
		o := k * hs
		for j := 0; j < win; j++ {
			wj := w[j]
			if k == 0 && j < hs { // the start whole, not faded in
				wj = 1
			}
			for c := 0; c < ch; c++ {
				acc[(o+j)*ch+c] += sample(pos+j, c) * wj
			}
		}
		prev = pos
	}
	out := make([]int16, outFrames*ch)
	for i := range out {
		out[i] = int16(max(min(acc[i], 32767), -32768))
	}
	return out
}
