package modern

import (
	"testing"

	"jumpman/internal/game"
	"jumpman/internal/input"
)

// Level 26's gunmen walk and climb, and fire as they're level with the player.
func TestGunmen(t *testing.T) {
	poses, fired := map[pose]bool{}, 0
	in := new([2]input.Controller)
	playWith(t, 26, 1200, 0, in, func(f int, g *game.Game, k *Look) {
		if f < 400 {
			return
		}
		if len(k.foes) != 2 {
			t.Fatalf("frame %d: %d gunmen", f, len(k.foes))
		}
		for _, o := range k.foes {
			if o.Shown {
				p, _ := gunmanPose(o.Pattern)
				poses[p] = true
				if o.Heat == 1 {
					fired++
				}
			}
		}
	})
	if !poses[running] || !poses[climbing] || fired == 0 {
		t.Errorf("poses %v, fired %d times", poses, fired)
	}
}

// Level 27's robots make for the player, faster at heart the nearer they are.
func TestSeekers(t *testing.T) {
	near, moved := 0.0, false
	playTaking(t, 27, 1200, 0, func(f int, g *game.Game, k *Look) {
		if f > 400 && len(k.foes) != 3 {
			t.Fatalf("frame %d: %d robots", f, len(k.foes))
		}
		for _, o := range k.foes {
			near = max(near, o.Awake)
			moved = moved || o.Heat == 1
		}
	})
	if near < 0.5 || !moved {
		t.Errorf("the nearest at %v, one set out: %v", near, moved)
	}
}

// Level 28's first bomb hides the bombs, the next the girders instead. Those
// are still there.
func TestHiding(t *testing.T) {
	bombs := jumpman(t).Levels[27].Shapes.Bombs
	playTaking(t, 28, 560, 0, func(f int, g *game.Game, k *Look) {
		for i, b := range []int{0, 3} { // both on a girder
			switch f - 450 - 50*i {
			case 0:
				put(g, bombs[b].X-2, bombs[b].Y-2)
			case 6:
				put(g, 123, 135)
			}
		}
		h := k.theme.Hidden
		switch {
		case f == 440 && (h.Bomb != 0 || h.Girder != 0),
			f == 480 && (h.Bomb != 1 || h.Girder != 0),
			f == 540 && (h.Bomb != 0 || h.Girder != 1),
			h.Ladder != 0:
			t.Errorf("frame %d: hidden: %+v", f, h)
		}
		if f == 540 && (k.theme.Girder != lights[12] || !k.level.solid(point{128, 148})) {
			t.Error("the girders aren't there, or have lost their colour")
		}
	})
}

// Level 29's elevator goes down and starts again at the top.
func TestElevator(t *testing.T) {
	down, again := 0, false
	was := point{}
	playTaking(t, 29, 1400, 0, func(f int, g *game.Game, k *Look) {
		if len(k.foes) == 0 || !k.foes[0].Shown {
			return
		}
		at := k.foes[0].target
		if d := at.Y - was.Y; was != (point{}) && d == 1 {
			down++
		} else if d < 0 {
			again = true
		}
		was = at
	})
	if down < 100 || !again {
		t.Errorf("down %d lines, from the top again: %v", down, again)
	}
}

// Level 30's key turns golden after 8 bombs; then it opens the second screen,
// which is read anew, with the bombs taken still counting.
func TestKey(t *testing.T) {
	golden, second := 0, 0
	playTaking(t, 30, 1700, 30, func(f int, g *game.Game, k *Look) {
		if f > 700 && second == 0 {
			put(g, 147, 80) // it comes by
		}
		if g.ShownLevel() != &g.Cartridge.Levels[29] {
			if second++; second == 1 && (k.theme.Hidden.Girder != 1 || k.theme.Hidden.Ladder != 1) {
				t.Errorf("frame %d: the second screen isn't black at first", f)
			}
			if len(k.fx.chunks) > 0 {
				t.Fatalf("frame %d: the first screen falls in pieces", f)
			}
			if second == 60 && (k.power == 0 || k.theme.Hidden.Girder != 0 || k.bombs != 12 || len(k.level.Ladders) == 0) {
				t.Errorf("the second screen: power %v, hidden %+v, %d bombs", k.power, k.theme.Hidden, k.bombs)
			}
			return
		}
		if len(k.foes) == 1 && k.keyGolden(0) {
			if golden++; golden == 1 && 12-int(g.BombsLeft) != 8 {
				t.Errorf("golden after %d bombs", 12-g.BombsLeft)
			}
		}
	})
	if golden == 0 || second < 60 {
		t.Errorf("golden for %d frames, on the second screen for %d", golden, second)
	}
}
