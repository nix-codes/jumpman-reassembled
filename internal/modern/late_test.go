package modern

import (
	"math"
	"testing"

	"jumpman/internal/data"
	"jumpman/internal/input"
	"jumpman/internal/session"
)

// Level 10's marker is where the game has it, one at a time; it closes where
// it was, and a bomb takes the player to it, in a streak of light.
func TestPortal(t *testing.T) {
	s, err := session.Parse("560-590:left\n2000:none") // a bomb
	if err != nil {
		t.Fatal(err)
	}
	var in [2]input.Controller
	r := startLevel(t, nil, 10, &in)
	var k Look
	spots, closing, went, taken := map[point]bool{}, 0, 0, 0
	for f := range 1500 {
		in[0] = s.At(f)
		bombs := r.Game.BombsLeft
		waves := len(k.fx.waves)
		play(t, r, &k, 1)
		if !Shows(r.Game) {
			continue
		}
		var lit []point
		for _, p := range k.portals {
			if p.Lit {
				lit = append(lit, p.At)
			} else {
				closing++
			}
		}
		var want []point
		for _, a := range spritesOf(&r.Game.Screen, firstPortalPattern, lastPortalPattern) {
			at, _ := spriteAt(a)
			want = append(want, at.add(point{5, 5}))
		}
		if len(lit) != len(want) || len(lit) > 1 || len(lit) == 1 && lit[0] != want[0] {
			t.Fatalf("frame %d: the marker is at %v, the screen's at %v", f, lit, want)
		}
		for _, p := range lit {
			spots[p] = true
		}
		if r.Game.BombsLeft < bombs && bombs > 0 {
			taken = f
		}
		if taken > 0 && f == taken+1 { // the sprites are a frame behind
			went++
			if !k.figure.Moved || k.figure.At != lit[0].add(point{0, 5}) || k.portals[len(k.portals)-1].Surge < 0.9 {
				t.Errorf("frame %d: the player is at %v after a bomb, the marker at %v", f, k.figure.At, lit)
			}
			if len(k.fx.waves) != waves+1 {
				t.Errorf("frame %d: %d waves after a teleport, want %d", f, len(k.fx.waves), waves+1)
			}
		} else if k.figure.Moved && len(k.fx.waves) > waves {
			t.Errorf("frame %d: a teleport, but no bomb was taken", f)
		}
	}
	if len(spots) != len(data.L10MarkerSpots) || closing == 0 || went != 1 {
		t.Errorf("the marker was in %d places, closing for %d frames, and took the player %d times, want %d, some and 1",
			len(spots), closing, went, len(data.L10MarkerSpots))
	}
}

// Level 11's egg opens where the bomb was, and lets out a chaser that's drawn
// a step behind the game's at most, glides, and goes with the next bomb.
func TestHatchling(t *testing.T) {
	r := startLevel(t, nil, 11, new([2]input.Controller))
	var k Look
	play(t, r, &k, 600)
	if k.egg.Shown || k.chaser.Shown {
		t.Fatal("an egg or a chaser before any bomb is taken")
	}
	put := func(bomb int) {
		b := data.Levels[10].Bombs[bomb]
		r.Game.Jumpman.X, r.Game.Jumpman.Y = byte(b.Col*8), byte(b.Row*8-3)
	}
	const first, second = 12, 0 // at the bottom, and the top left
	put(first)
	hatched, last, moved := 0, 0.0, 0.0
	for f := range 150 {
		if f == 4 { // on the next girder: it has some way to go
			r.Game.Jumpman.X, r.Game.Jumpman.Y = 128, 157
		}
		was := k.chaser
		play(t, r, &k, 1)
		if !k.egg.Shown {
			if f > 5 {
				t.Fatalf("frame %d: no egg", f)
			}
			continue
		}
		if want := (point{11*8 + 4, 21 * 8}); k.egg.Foot.sub(want).len() > 1.5 {
			t.Fatalf("the egg stands at %v, want %v", k.egg.Foot, want)
		}
		if k.egg.Open < last {
			t.Fatalf("frame %d: the egg closes", f)
		}
		last = k.egg.Open
		if !k.chaser.Shown {
			continue
		}
		if hatched++; hatched == 1 {
			if k.egg.step != 3 {
				t.Errorf("the chaser comes out at step %d, want 3", k.egg.step)
			}
			continue
		}
		if d := k.chaser.At.sub(k.chaser.target).len(); d > 1.5 {
			t.Fatalf("frame %d: the chaser is drawn %.1f pixels from the game's", f, d)
		}
		d := k.chaser.At.sub(was.At).len()
		if moved += d; d > 1.5 {
			t.Fatalf("frame %d: the chaser jumps %.1f pixels", f, d)
		}
	}
	if hatched < 60 || last < 0.95 || moved < 10 {
		t.Errorf("the chaser was out for %d frames and went %.1f pixels, the egg opened to %.2f", hatched, moved, last)
	}
	put(second)
	play(t, r, &k, 4)
	if k.chaser.Shown || !k.egg.Shown || k.egg.Foot.Y > 30 || k.egg.Open > 0.5 {
		t.Errorf("after the next bomb: chaser %v, egg %+v, want a new egg only", k.chaser.Shown, k.egg)
	}
}

// Level 12's birds are where the screen shows them, a step behind at most,
// and glide; the wind blows as they go, right and never up. No other level
// has either.
func TestHurricane(t *testing.T) {
	for n := byte(1); n < stormLevel; n++ {
		var k Look
		play(t, startLevel(t, nil, n, new([2]input.Controller)), &k, 700)
		if len(k.birds) != 0 || k.wind != (point{}) {
			t.Errorf("level %d has birds %v, wind %v", n, k.birds, k.wind)
		}
	}
	s, err := session.Parse("300-372:left\n385-9000:up") // onto the ladder
	if err != nil {
		t.Fatal(err)
	}
	var in [2]input.Controller
	r := startLevel(t, nil, stormLevel, &in)
	var k Look
	gusts, came, up, down := map[point]bool{}, 0, false, false
	for f := range 2500 {
		in[0] = s.At(f)
		was := map[point]bird{}
		for _, b := range k.birds {
			was[b.target] = b
		}
		play(t, r, &k, 1)
		if !Shows(r.Game) {
			continue
		}
		game := map[point]int{}
		shown := spritesOf(&r.Game.Screen, firstBirdPattern, lastBirdPattern)
		for _, a := range shown {
			at, _ := spriteAt(a)
			game[at]++
		}
		if len(k.birds) != len(shown) {
			t.Fatalf("frame %d: %d birds, the screen has %d", f, len(k.birds), len(shown))
		}
		for _, b := range k.birds {
			if game[b.target]--; game[b.target] < 0 {
				t.Fatalf("frame %d: a bird at %v, where the screen has none", f, b.target)
			}
			if d := b.At.sub(b.target).len(); d > 2.9 {
				t.Fatalf("frame %d: a bird is drawn %.1f pixels from the game's", f, d)
			}
			up, down = up || b.Wing < 0.2, down || b.Wing > 0.8
			if b.Age == 1 {
				came++
			}
			if old, had := was[b.target]; had && len(was) == 3 && old.Age+1 == b.Age && b.At.sub(old.At).len() > 2.9 {
				t.Fatalf("frame %d: a bird jumps", f)
			}
		}
		if k.gust != (point{}) {
			gusts[k.gust] = true
			if k.wind.X < 0 || k.wind.Y < 0 || math.Hypot(k.wind.X, k.wind.Y) > 2.9 {
				t.Fatalf("frame %d: the wind is %v", f, k.wind)
			}
		}
	}
	for g := range gusts {
		known := false
		for _, w := range data.L12Gusts {
			known = known || g == (point{float64(w.DX), float64(w.DY)})
		}
		if !known {
			t.Errorf("the wind goes %v, none of the game's", g)
		}
	}
	if len(gusts) < 2 || came < 5 || !up || !down {
		t.Errorf("%d winds, %d birds came, wings up %v and down %v, want 2, 5, true and true", len(gusts), came, up, down)
	}
}
