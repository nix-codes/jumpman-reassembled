package modern

import (
	"testing"

	"jumpman/internal/game"
	"jumpman/internal/input"
)

// put puts the player at a place.
func put(g *game.Game, x, y int) { g.Jumpman.X, g.Jumpman.Y = byte(x), byte(y) }

// Level 6's saucers fly; one that's shot falls, and blows up at the bottom.
func TestSaucers(t *testing.T) {
	in := new([2]input.Controller)
	flew, shots, fell, blew := false, false, false, false
	playWith(t, 6, 2500, 0, in, func(f int, g *game.Game, k *Look) {
		in[0] = input.Controller{}
		if f < 500 || len(k.foes) == 0 {
			return
		}
		for i, o := range k.foes {
			switch {
			case !o.Shown:
			case o.kind == foeKinds["saucers"][1]:
				shots = true
			case o.Pattern >= firstFallingSaucer:
				fell = true
				if o.Awake == 0 {
					t.Errorf("frame %d: saucer %d falls and doesn't burn", f, i)
				}
			default:
				flew = true
			}
		}
		if s := k.foes[0]; !fell && s.Shown && s.target.X > 24 && f%25 < 4 { // beside it, firing
			if f%25 == 0 {
				put(g, int(s.target.X)-24, int(s.target.Y)+2)
			}
			in[0].Right, in[0].FireLeft = true, true
		}
		blew = blew || fell && len(k.blasts) > 0
	})
	if !flew || !shots || !fell || !blew {
		t.Errorf("a saucer flew: %v, shots: %v, it fell: %v, blew up: %v; want all", flew, shots, fell, blew)
	}
}

// On level 7 a bomb gives a piece of ladder to carry, which is hot where it's
// put; one at the top shows "500".
func TestPuzzle(t *testing.T) {
	carried, added, prize, top := false, 0, 0, 0.0
	playTaking(t, 7, 700, 0, func(f int, g *game.Game, k *Look) {
		switch f {
		case 500:
			put(g, 12, 74)
		case 510:
			put(g, 123, 71)
		case 560: // the first bomb
			put(g, 60, 4)
		case 570:
			put(g, 123, 159)
		}
		for i, o := range k.foes {
			if o.Shown && o.kind == foeKinds["rungs"][0] {
				carried = true
				if f > 520 {
					t.Fatalf("frame %d: foe %d is still carried", f, i)
				}
			}
			if o.Shown && o.kind == foeKinds["prizes"][0] && k.foeAt(o.At) == nil {
				prize++
			}
		}
		added = max(added, len(k.added))
		if f == 450 || f == 540 {
			for _, d := range k.level.Ladders {
				if d.Left == 124 {
					top = d.Top - top
				}
			}
		}
	})
	if !carried || added != 1 || top != -8 || prize < 60 {
		t.Errorf("carried: %v, %d parts added, the ladder %v lines longer, the prize shown %d times", carried, added, -top, prize)
	}
}

// What level 8's bombs add is hot, and a rope drawn over a bomb leaves it
// one bomb where it was.
func TestBuilder(t *testing.T) {
	added := 0
	var where map[point]bool
	playTaking(t, 8, 1400, 60, func(f int, g *game.Game, k *Look) {
		if f == 449 {
			where = map[point]bool{}
			if n := len(k.level.Bombs); n != 12 {
				t.Errorf("%d bombs, want 12: 4 are hidden", n)
			}
			for _, b := range jumpman(t).Levels[7].Shapes.Bombs {
				where[point{float64(b.X) + 3, float64(b.Y) + 3}] = true
			}
		}
		added = max(added, len(k.added))
		if f > 450 && len(k.level.Bombs) > int(g.BombsLeft) {
			t.Fatalf("frame %d: %d bombs, and %d are left", f, len(k.level.Bombs), g.BombsLeft)
		}
		for _, b := range k.level.Bombs {
			if f > 450 && !where[b] {
				t.Fatalf("frame %d: a bomb at %v, where there was none", f, b)
			}
		}
	})
	if added < 5 {
		t.Errorf("only %d parts added", added)
	}
}

// Level 9's pieces fall as bombs are taken, and the girders they go through
// are moved, not broken.
func TestPieces(t *testing.T) {
	fell, moved := false, false
	playTaking(t, 9, 1300, 150, func(f int, g *game.Game, k *Look) {
		if f < 450 || len(k.foes) == 0 {
			return
		}
		if o := k.foes[0]; o.Shown {
			fell = true
			moved = moved || o.Heat == 1
			if o.Heat == 1 && len(k.added) > 0 {
				t.Errorf("frame %d: the girder it went through is built anew", f)
			}
		}
	})
	if !fell || !moved {
		t.Errorf("a piece fell: %v, and through a girder: %v", fell, moved)
	}
}

// Level 10's jumps leave a flame that burns a hole, and the girder round it
// stays whole.
func TestFlames(t *testing.T) {
	in := new([2]input.Controller)
	burnt, whole, left := false, 0, 0
	count := func(k *Look) (n int) {
		for _, g := range k.level.Girders {
			if g.Thick == pieceHeight {
				n += int(g.Top[len(g.Top)-1].X - g.Top[0].X)
			}
		}
		return n
	}
	playWith(t, 10, 600, 0, in, func(f int, g *game.Game, k *Look) {
		in[0].Right, in[0].FireLeft = f >= 480 && f < 495, f >= 480 && f < 495
		if len(k.foes) > 0 && k.foes[0].Shown && leftFlame(&k.foes[0]) && k.foes[0].Awake > 0.6 {
			burnt = true
		}
		if f == 470 {
			whole = count(k)
		}
		left = count(k)
	})
	if gone := whole - left; !burnt || gone < 9 || gone > 16 {
		t.Errorf("a flame: %v; it burnt %d pixels of girder, want its hole's 9 or so", burnt, gone)
	}
}
