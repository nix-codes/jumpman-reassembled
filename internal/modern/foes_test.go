package modern

import (
	"math"
	"testing"

	"jumpman/internal/cartridge"
	"jumpman/internal/game"
	"jumpman/internal/input"
	"jumpman/internal/screen"
)

// playTaking plays level n of Jumpman's for some frames, checking that its
// foes are where the game has them, and calls each after every frame. Every
// takeEvery frames from the 450th it takes a bomb, if that isn't 0.
func playTaking(t *testing.T, n byte, frames, takeEvery int, each func(f int, g *game.Game, k *Look)) {
	t.Helper()
	playWith(t, n, frames, takeEvery, new([2]input.Controller), each)
}

// playWith is playTaking with a joystick, which each can move.
func playWith(t *testing.T, n byte, frames, takeEvery int, in *[2]input.Controller, each func(f int, g *game.Game, k *Look)) {
	t.Helper()
	cart := jumpman(t)
	r := startLevel(t, cart, n, in)
	bombs := cart.Levels[n-1].Shapes.Bombs
	k := &Look{}
	var x, y byte
	for f := range frames {
		since := f - 450
		if takeEvery > 0 && since >= 0 && since/takeEvery < len(bombs)-1 {
			j := &r.Game.Jumpman
			switch b := bombs[since/takeEvery]; since % takeEvery {
			case 0:
				x, y = j.X, j.Y
				j.X, j.Y = byte(b.X-2), byte(b.Y-2)
			case 8:
				j.X, j.Y = x, y
			}
		}
		play(t, r, k, 1)
		if !Shows(r.Game) {
			continue
		}
		var shown []screen.Sprite
		for _, a := range spritesOf(&r.Game.Screen, 0, 0xFF) {
			if k.kindOf(a.Pattern) != nil && a.Colour&0x0F != 0 { // else a mask, as the player appears
				shown = append(shown, a)
			}
		}
		on := 0
		for _, foe := range k.foes {
			if !foe.Shown {
				continue
			}
			on++
			found := false
			for _, a := range shown {
				at, _ := spriteAt(a)
				found = found || at == foe.target && a.Pattern == foe.Pattern
			}
			if !found || foe.At.sub(foe.target).len() > 5 {
				t.Fatalf("level %d, frame %d: a foe at %v, for %v, isn't where the screen has it: %v", n, f, foe.At, foe.target, shown)
			}
		}
		if on != len(shown) {
			t.Fatalf("level %d, frame %d: %d foes for the screen's %d", n, f, on, len(shown))
		}
		each(f, r.Game, k)
	}
}

// Level 2's robots wait where the game has them until a bomb is taken.
func TestRobots(t *testing.T) {
	waited, walked, climbed := false, false, false
	playTaking(t, 2, 700, 200, func(f int, g *game.Game, k *Look) {
		if len(k.foes) == 0 {
			return
		}
		if len(k.foes) != 2 || k.foes[0].Colour != lights[9] || k.foes[1].Colour != lights[2] {
			t.Fatalf("frame %d: the robots are %+v", f, k.foes)
		}
		r := &k.foes[0]
		if f < 450 && r.Awake != 0 {
			t.Fatalf("frame %d: a robot walks before a bomb is taken", f)
		}
		waited = waited || f < 450
		walked = walked || r.Awake > 0.5
		climbed = climbed || r.climbing()
	})
	if !waited || !walked || !climbed {
		t.Errorf("a robot waited: %v, walked: %v, climbed: %v; want all", waited, walked, climbed)
	}
}

// Each of level 3's bombs that reaches the bottom is one blast, over where it
// fell.
func TestBombsAway(t *testing.T) {
	explosions, blasts, was := 0, 0, [2]bool{}
	playTaking(t, 3, 2500, 0, func(f int, g *game.Game, k *Look) {
		for i := range k.foes {
			now := k.foes[i].Shown && k.foes[i].Pattern >= firstBlastPattern
			if now && !was[i] {
				explosions++
			}
			was[i] = now
		}
		for _, b := range k.blasts {
			if b.Age == 0 {
				blasts++
				if math.Abs(b.At.Y-172) > 3 {
					t.Errorf("frame %d: a blast at %v", f, b.At)
				}
			}
		}
	})
	if explosions < 3 || blasts != explosions {
		t.Errorf("%d blasts for %d explosions", blasts, explosions)
	}
}

// Level 4's blocks flash and fire as the game's do.
func TestBlocks(t *testing.T) {
	colours, fired := map[byte]bool{}, false
	playTaking(t, 4, 1200, 0, func(f int, g *game.Game, k *Look) {
		for i, b := range k.foes {
			if b.Shown {
				colours[k.foeSprites[i].Colour&0x0F] = true
				fired = fired || b.Awake > 0.9
			}
		}
	})
	if len(colours) != 8 || !fired {
		t.Errorf("%d colours, want 8; fired: %v", len(colours), fired)
	}
}

// Level 5's vampires wake after 3, 6 and 9 bombs.
func TestVampires(t *testing.T) {
	most := 0
	playTaking(t, 5, 1000, 45, func(f int, g *game.Game, k *Look) {
		awake := 0
		for _, v := range k.foes {
			if v.Awake > 0 {
				awake++
			}
		}
		taken := 14 - int(g.BombsLeft)
		if awake > min(3, taken/3) {
			t.Fatalf("frame %d: %d awake after %d bombs", f, awake, taken)
		}
		most = max(most, awake)
	})
	if most < 2 {
		t.Errorf("only %d woke", most)
	}
}

// A block that bumps the player, or a foe that kills them, is one that's
// there: elsewhere there's none.
func TestFoeAt(t *testing.T) {
	playTaking(t, 2, 460, 0, func(f int, g *game.Game, k *Look) {
		if len(k.foes) == 0 {
			return
		}
		m := k.foeMiddle(&k.foes[0])
		if k.foeAt(m.add(point{0, 5})) != &k.foes[0] || k.foeAt(m.add(point{40, 5})) != nil {
			t.Fatalf("frame %d: the robot at %v isn't found, or one where there's none", f, m)
		}
	})
}

// The hazards of every level that has the look are ones it can show.
func TestFoeKinds(t *testing.T) {
	// The guards aren't sprites (curtain.go), and fines show nothing.
	others := map[string]bool{"guards": true, "fines": true}
	jumpman(t).EachLevel(func(where string, l *cartridge.Level) {
		for _, h := range l.Hazards {
			if foeKinds[h.Kind] == nil && !others[h.Kind] {
				t.Errorf("%s has %s, which the look doesn't show", where, h.Kind)
			}
		}
	})
}
