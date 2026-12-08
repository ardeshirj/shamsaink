package ui

import "testing"

// TestCutSenses: an article cut after its k-th sense keeps its source and closes the lists and blocks it opened, so
// the Card's More after it stays outside the article.
func TestCutSenses(t *testing.T) {
	art := `<div dir="rtl"><p class="pos">noun</p><ol><li>one</li><li>two</li></ol><p class="pos">verb</p><ol><li>three</li></ol><p class="source">Somewhere</p></div>`
	if n := senseCount(art); n != 3 {
		t.Errorf("senses: %d, want 3", n)
	}
	for k, want := range map[int]string{
		1: `<div dir="rtl"><p class="pos">noun</p><ol><li>one</li></ol><p class="source">Somewhere</p></div>`,
		2: `<div dir="rtl"><p class="pos">noun</p><ol><li>one</li><li>two</li></ol><p class="source">Somewhere</p></div>`,
		3: `<div dir="rtl"><p class="pos">noun</p><ol><li>one</li><li>two</li></ol><p class="pos">verb</p><ol><li>three</li></ol><p class="source">Somewhere</p></div>`,
	} {
		if got := cutSenses(art, k); got != want {
			t.Errorf("cut after %d:\n got %s\nwant %s", k, got, want)
		}
	}
	if got := cutSenses(art, 9); got != art {
		t.Errorf("cut after more senses than it has: %s, want it whole", got)
	}
}
