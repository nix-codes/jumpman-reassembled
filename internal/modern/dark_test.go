package modern

import (
	"testing"

	"jumpman/internal/input"
	"jumpman/internal/session"
)

// darkBombs are on level 9's map; the game says 16 until the first is touched.
const darkBombs = 8

// On level 9 the level comes out of the dark where the player goes, and is
// neither built nor broken up by it; a bomb goes out only when it's taken.
func TestBlackout(t *testing.T) {
	s, err := session.Parse("560-640:right\n641-748:left\n2000:none")
	if err != nil {
		t.Fatal(err)
	}
	var in [2]input.Controller
	r := startLevel(t, nil, 9, &in)
	var k Look
	play(t, r, &k, 540)
	came, tiles := 0, func() (n int) {
		for _, c := range k.names {
			if c > ' ' {
				n++
			}
		}
		return n
	}
	before, left, taken := tiles(), r.Game.BombsLeft, 0
	check := func(f int) {
		t.Helper()
		if k.power < 0.9 || len(k.built) != 0 || len(k.fx.chunks) != 0 {
			t.Fatalf("frame %d: power %v, %d parts built, %d pieces falling, want 1, 0 and 0",
				f, k.power, len(k.built), len(k.fx.chunks))
		}
	}
	for f := 540; f < 800; f++ {
		in[0] = s.At(f)
		was, waves := len(k.revealed), len(k.fx.waves)
		play(t, r, &k, 1)
		check(f)
		came += max(0, len(k.revealed)-was)
		took := r.Game.BombsLeft < left
		left = r.Game.BombsLeft
		if took {
			taken++
		}
		if went := len(k.fx.waves) > waves; went != took {
			t.Fatalf("frame %d: a bomb went out: %v, but one was taken: %v", f, went, took)
		}
	}
	if taken != 1 || left != darkBombs-1 {
		t.Fatalf("%d bombs taken, %d left, want 1 and %d", taken, left, darkBombs-1)
	}
	if after := tiles(); came == 0 || after <= before {
		t.Errorf("%d tiles came out of the dark, from %d to %d", came, before, after)
	}
	if len(k.revealed) != 0 {
		t.Errorf("tiles still coming out of the dark: %v", k.revealed)
	}

	in[0] = input.Controller{}
	for range 300 {
		play(t, r, &k, 1)
	}
	if want := 1.0 / darkBombs; k.calm < want-0.01 || k.calm > want+0.01 {
		t.Errorf("%.3f of the bombs are taken, want %.3f", k.calm, want)
	}
}
