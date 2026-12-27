package modern

import (
	"math"
	"testing"

	"jumpman/internal/input"
	"jumpman/internal/session"
)

// Level 6's bars are where the screen shows them, a step behind at most, and
// glide, but for going round from one edge to the other. All six come out,
// and flare up when they shove the player. The other levels have none.
func TestBars(t *testing.T) {
	for _, n := range []byte{1, 2, 3, 4, 5} {
		var k Look
		play(t, startLevel(t, nil, n, new([2]input.Controller)), &k, 700)
		if len(k.bars) != 0 {
			t.Errorf("level %d has bars: %v", n, k.bars)
		}
	}

	s, err := session.Parse(barsRun)
	if err != nil {
		t.Fatal(err)
	}
	var in [2]input.Controller
	r := startLevel(t, nil, 6, &in)
	var k Look
	most, rounds, shoves := 0, 0, 0
	for f := range 1500 {
		in[0] = s.At(f)
		was := map[float64]bar{}
		for _, b := range k.bars {
			was[b.target.Y] = b
		}
		x := r.Game.Jumpman.X
		power := k.power
		play(t, r, &k, 1)
		if !Shows(r.Game) {
			continue
		}
		if f > 560 && k.power < power {
			t.Fatalf("frame %d: the neon starts again as the climb changes", f)
		}
		game := spriteBars(&r.Game.Screen)
		if len(k.bars) != len(game) {
			t.Fatalf("frame %d: %d bars, the screen has %d", f, len(k.bars), len(game))
		}
		most = max(most, len(k.bars))
		for _, b := range k.bars {
			if _, ok := game[b.target]; !ok {
				t.Fatalf("frame %d: a bar at %v, where the screen has none", f, b.target)
			}
			if d := b.At.sub(b.target).len(); d > 2.01 {
				t.Fatalf("frame %d: a bar is drawn %.1f pixels from the game's", f, d)
			}
			old, had := was[b.target.Y]
			if !had {
				continue
			}
			if d := math.Abs(b.At.X - old.At.X); d > 200 {
				rounds++
				if old.Way != 0 && b.Way != old.Way {
					t.Errorf("frame %d: a bar turns round at the edge", f)
				}
			} else if d > 2.01 {
				t.Fatalf("frame %d: a bar jumps %.1f pixels", f, d)
			}
			if b.Pushing && b.Surge < 0.7 {
				t.Errorf("frame %d: a bar at the player doesn't flare up", f)
			}
			// Standing, only a bar moves the player.
			if f > 1300 && b.Pushing && r.Game.Jumpman.X != x {
				shoves++
			}
		}
	}
	if most != 6 || rounds == 0 || shoves == 0 {
		t.Errorf("%d bars at most, %d times round, %d shoves; want 6, and some of both", most, rounds, shoves)
	}
}

// barsRun is a run through level 6 that takes 8 bombs, then stands on a
// girder in the first bar's way.
const barsRun = `560-613:right
614-666:right
614-666:fire
667-722:down
723-775:left
723-775:fire
776-835:right
776-835:fire
836-858:left
836-858:fire
859-889:none
890-913:right
890-913:fire
914-976:up
914-976:fire
977-983:right
984-989:left
984-989:fire
990-1025:none
1026-1053:right
1026-1053:fire
1054-1096:right
1054-1096:fire
1097-1143:left
1097-1143:fire
1144-1151:left
1144-1151:fire
1152-1187:left
1152-1187:fire
1188-1231:left
1188-1231:fire
1232-1236:left
1232-1236:fire
4000:none`
