package modern

import (
	"testing"

	"jumpman/internal/game"
)

// Level 16's platforms are two sprites each, drawn as one, whose halves stay
// together.
func TestPlatforms(t *testing.T) {
	drawn, moved := 0, 0.0
	var from point
	playTaking(t, 16, 800, 0, func(f int, g *game.Game, k *Look) {
		if f < 480 {
			return
		}
		if len(k.foes) != 4 {
			t.Fatalf("frame %d: %d sprites, want 4", f, len(k.foes))
		}
		if f == 480 {
			from = k.foes[0].At
		}
		moved = max(moved, k.foes[0].At.sub(from).len())
		for i := 0; i < 4; i += 2 {
			l, r := &k.foes[i], &k.foes[i+1]
			if !l.Shown || !r.Shown {
				continue
			}
			if !leftPlatform(l) || leftPlatform(r) || r.target.X-l.target.X != 16 || r.target.Y != l.target.Y {
				t.Fatalf("frame %d: halves %x at %v and %x at %v", f, l.Pattern, l.target, r.Pattern, r.target)
			}
			drawn++
		}
	})
	if drawn == 0 || moved < 20 {
		t.Errorf("platforms seen %d times, moved %v", drawn, moved)
	}
}

// Level 17's birds are held at the bottom, then rise to the player and fly at
// them.
func TestRoost(t *testing.T) {
	held, rose, flew := false, false, false
	colours := map[rgb]bool{}
	playTaking(t, 17, 1200, 0, func(f int, g *game.Game, k *Look) {
		if f >= 455 && f%60 == 0 {
			put(g, 123, 41)
		}
		for _, o := range k.foes {
			if !o.Shown {
				continue
			}
			colours[o.Colour] = true
			switch {
			case o.Pattern == heldBird:
				held = true
			case o.Pattern >= firstRising:
				rose = true
			default:
				flew = flew || o.Heat == 1
			}
		}
	})
	if !held || !rose || !flew || len(colours) < 4 {
		t.Errorf("held: %v, rose: %v, flew at the player: %v, in %d colours", held, rose, flew, len(colours))
	}
}

// Level 18's balls light up where they turn.
func TestBalls(t *testing.T) {
	turns, rolled := 0, false
	playTaking(t, 18, 800, 0, func(f int, g *game.Game, k *Look) {
		for _, o := range k.foes {
			if o.Shown && o.Heat == 1 {
				turns++
			}
			rolled = rolled || o.Turn != 0
		}
	})
	if turns < 4 || !rolled {
		t.Errorf("%d turns; one rolled: %v", turns, rolled)
	}
}

// Level 19's ladder is one, whatever the sprites, and turns round; its marks
// stay where they are.
func TestSlidingLadder(t *testing.T) {
	turned, seen := false, 0
	least, most := 256.0, 0.0
	marks := map[point]bool{}
	playTaking(t, 19, 900, 0, func(f int, g *game.Game, k *Look) {
		if f < 480 {
			return
		}
		ladders := 0
		for i := range k.foes {
			o := &k.foes[i]
			if !o.Shown {
				continue
			}
			if o.kind == foeKinds["slideladder"][1] {
				marks[o.At] = true
				continue
			}
			if d, ok := k.slidingLadder(o); ok {
				ladders++
				seen++
				turned = turned || o.Heat == 1
				least, most = min(least, d.Left), max(most, d.Left)
				if d.Bottom-d.Top != 104 {
					t.Fatalf("frame %d: the ladder is %v lines high, want 104", f, d.Bottom-d.Top)
				}
			}
		}
		if ladders > 1 {
			t.Fatalf("frame %d: %d ladders", f, ladders)
		}
	})
	if seen == 0 || !turned || most-least < 30 || len(marks) != 3 {
		t.Errorf("seen %d times, turned: %v, from %v to %v; %d marks, want 3", seen, turned, least, most, len(marks))
	}
}

// Level 20 has nobody in it: its bombs take the girders away and put others
// there, and what comes is hot.
func TestChanging(t *testing.T) {
	added, first, changed := 0, 0, false
	playTaking(t, 20, 1000, 40, func(f int, g *game.Game, k *Look) {
		if len(k.foes) != 0 {
			t.Fatalf("frame %d: %d foes", f, len(k.foes))
		}
		if f == 449 {
			first = len(k.level.Girders)
		}
		added = max(added, len(k.added))
		changed = changed || f > 449 && len(k.level.Girders) != first
	})
	if added == 0 || !changed {
		t.Errorf("%d parts added; the girders changed: %v", added, changed)
	}
}
