package modern

import (
	"math"
	"testing"

	"jumpman/internal/game"
	"jumpman/internal/input"
)

// Level 11's bombs sit until they run; what's shown as taken is what the game
// counts, sitting or running.
func TestRunaways(t *testing.T) {
	ran, taken, left, sat := false, 0, byte(12), 0
	playTaking(t, 11, 2600, 0, func(f int, g *game.Game, k *Look) {
		if f < 450 {
			return
		}
		running := 0
		for _, o := range k.foes {
			if o.Shown {
				ran = true
				running++
			}
		}
		if f == 450 {
			sat = len(k.level.Bombs) + running
		}
		if k.power == 1 && k.bombAt != (point{}) {
			k.bombAt = point{}
			taken++
		}
		left = min(left, g.BombsLeft)
		if len(k.level.Bombs) > 0 && f%40 == 0 && g.Jumpman.Fall.Falling == false { // beside a sitting one
			b := k.level.Bombs[f/40%len(k.level.Bombs)]
			put(g, int(b.X)-5, int(b.Y)-5)
		}
	})
	if !ran || sat < 11 || taken != 12-int(left) || taken < 4 {
		t.Errorf("one ran: %v; %d at first; %d shown taken, the game says %d", ran, sat, taken, 12-left)
	}
}

// Level 12's robots go on and turn at the forks, on wheels and up ladders.
func TestHunters(t *testing.T) {
	turned, climbed := false, false
	playTaking(t, 12, 900, 0, func(f int, g *game.Game, k *Look) {
		if len(k.foes) == 0 {
			return
		}
		if len(k.foes) != 3 {
			t.Fatalf("frame %d: %d robots, want 3", f, len(k.foes))
		}
		for _, o := range k.foes {
			turned = turned || o.Heat == 1
			climbed = climbed || o.Shown && o.heading.Y != 0
		}
	})
	if !turned || !climbed {
		t.Errorf("one turned: %v, climbed: %v", turned, climbed)
	}
}

// Level 13's hailstones bounce.
func TestHail(t *testing.T) {
	bounces, apart := 0, false
	playTaking(t, 13, 800, 0, func(f int, g *game.Game, k *Look) {
		for _, o := range k.foes {
			if o.Shown && o.Heat == 1 {
				bounces++
			}
		}
		apart = apart || len(k.foes) == 4 && k.foes[0].Shown && k.foes[3].Shown && k.foes[0].target.sub(k.foes[3].target).len() > 8
	})
	if bounces < 5 || !apart {
		t.Errorf("%d bounces; the stones part: %v", bounces, apart)
	}
}

// Level 14's sword flies, and a dragon it hits goes in a flash.
func TestDragons(t *testing.T) {
	in := new([2]input.Controller)
	swords, hit := false, false
	flashed := false
	playWith(t, 14, 1500, 0, in, func(f int, g *game.Game, k *Look) {
		in[0] = input.Controller{}
		if f < 700 || len(k.foes) < 3 {
			return
		}
		hit = hit || g.Players.Cur().Score > 0
		if hit {
			flashed = flashed || len(k.fx.waves) > 0
			return
		}
		swords = swords || k.foes[2].Shown && k.foes[2].kind == foeKinds["dragons"][1]
		if d := k.foes[0]; d.Shown && d.target.X > 40 && f%20 < 3 {
			if f%20 == 0 {
				put(g, int(d.target.X)-22, int(d.target.Y)+2)
			}
			in[0].Right, in[0].FireLeft = true, true
		}
	})
	if !swords || !hit || !flashed {
		t.Errorf("a sword flew: %v, hit: %v, shown: %v", swords, hit, flashed)
	}
}

// Level 15's gates are as long as the game's, and its bomb by the right-hand
// ladder makes the player fade out.
func TestGates(t *testing.T) {
	least, most, dim := math.Inf(1), 0.0, 1.0
	playTaking(t, 15, 720, 0, func(f int, g *game.Game, k *Look) {
		switch f {
		case 575:
			put(g, 228, 42)
		case 583:
			put(g, 90, 159)
		}
		if f < 470 {
			return
		}
		if len(k.gates) != 8 {
			t.Fatalf("frame %d: %d gates, want 8", f, len(k.gates))
		}
		if len(k.relics) < 3 {
			t.Fatalf("frame %d: %d things worth 500, want 4, or 3 as he goes by one", f, len(k.relics))
		}
		for _, o := range k.gates {
			least, most = min(least, o.bottom-o.Top), max(most, o.bottom-o.Top)
			if math.Abs(o.Bottom-o.bottom) > 3 {
				t.Errorf("frame %d: a gate drawn to %v, which ends at %v", f, o.Bottom, o.bottom)
			}
		}
		if f < 575 && k.figure.Seen != 1 {
			t.Fatalf("frame %d: the player fades already", f)
		}
		dim = min(dim, k.figure.Seen)
	})
	if least != 10 || most != 28 || dim != 0 {
		t.Errorf("gates %v to %v long, want 10 to 28; the player %v there, want 0", least, most, dim)
	}
}
