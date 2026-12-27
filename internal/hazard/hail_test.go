package hazard

import (
	"slices"
	"strings"
	"testing"

	"jumpman/internal/pixel"
)

func TestHailSettings(t *testing.T) {
	for object, want := range map[string]string{
		`{"kind": "hail", "count": 0}`:          `hail: "count" is 0: it should be 1-4`,
		`{"kind": "hail", "count": 5}`:          `"count" is 5`,
		`{"kind": "hail", "colours": [14, 1]}`:  `"colours" has 1: they should be 2-15`,
		`{"kind": "hail", "colours": [16]}`:     `"colours" has 16`,
		`{"kind": "hail", "colour": 3}`:         `unknown field "colour"`,
		`{"kind": "hail", "colours": "yellow"}`: `cannot unmarshal string`,
	} {
		if _, _, err := Parse([]byte(object), Level{}); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: error %v, want %q", object, err, want)
		}
	}
}

// aHail is one stone at speed 4, its first step taken: it's above the player,
// who is at pixel 100.
func aHail(t *testing.T) (*hail, *fakeWorld, func(int) []hailstone) {
	t.Helper()
	w := &fakeWorld{x: 100, y: 150, speed: 4}
	h := mustNew(t, `{"kind": "hail", "count": 1}`).(*hail)
	h.Start(w)
	h.Frame(w)
	if s := h.stones[0]; !s.on || s.clock != pixel.Clock(99)+3 || s.y != -30 {
		t.Fatalf("it starts as %+v", s)
	}
	return h, w, func(n int) (steps []hailstone) {
		for range n {
			was := h.stones[0]
			for f := range 4 {
				h.Frame(w)
				if f < 3 && h.stones[0] != was {
					t.Fatalf("a step on frame %d of 4", f+1)
				}
			}
			steps = append(steps, h.stones[0])
		}
		return steps
	}
}

// TestHail: 2 lines a step, a bounce where something's drawn, to the way
// chance has it, by nothing stopped until it's over; out at the bottom and
// from the top again, above where the player is by then.
func TestHail(t *testing.T) {
	// The original's places from a bounce's first step to its last, from the
	// place of the touch (level13.py's falls).
	want := [][][2]int{
		{{0, -2}, {0, -4}, {0, -4}, {0, -2}, {0, 0}, {0, 2}, {0, 4}, {0, 6}, {0, 8}},
		{{2, -2}, {4, -4}, {6, -4}, {8, -2}, {10, 0}, {10, 2}, {10, 4}, {10, 6}, {10, 8}},
		{{-2, -2}, {-4, -4}, {-6, -4}, {-8, -2}, {-10, 0}, {-10, 2}, {-10, 4}, {-10, 6}, {-10, 8}},
	}
	var ways [3]int
	for r := range byte(12) {
		_, w, step := aHail(t)
		w.r = r * 37
		w.field = func(_, y int) bool { return y >= 21 && y < 24 }
		at := step(25)[24]
		if at.y != 20 || at.step != 0 || len(w.sounds) != 0 {
			t.Fatalf("25 steps on it's at %+v, sounds %d", at, w.sounds)
		}
		var got [][2]int
		for _, s := range step(9) {
			got = append(got, [2]int{s.clock - at.clock, s.y - at.y})
		}
		way := slices.IndexFunc(want, func(p [][2]int) bool { return slices.Equal(p, got) })
		if way < 0 {
			t.Fatalf("a bounce goes %v", got)
		}
		ways[way]++
		if len(w.sounds) != 1 {
			t.Errorf("%d sounds in a bounce, want 1", len(w.sounds))
		}
		w.x = 160
		if s := step(70)[69]; !s.on || s.y != 168 {
			t.Errorf("70 steps after the bounce it's at %+v, want line 168", s)
		}
		if s := step(1)[0]; s.on {
			t.Errorf("it's still there: %+v", s)
		}
		if s := step(1)[0]; !s.on || s.clock != pixel.Clock(159)+3 || s.y != -30 {
			t.Errorf("again it starts as %+v", s)
		}
	}
	if slices.Contains(ways[:], 0) {
		t.Errorf("bounces down, right and left: %v", ways)
	}
}

// TestHailDeath: a stone on the player kills; it stands still while they're
// dead, but where it touches them; the ticks go on at their pace.
func TestHailDeath(t *testing.T) {
	h, w, step := aHail(t)
	step(30)
	if h.Tick(w); h.Touches(0, 0) {
		t.Fatal("a touch out of reach")
	}
	s := h.stones[0]
	w.x, w.y = byte(s.x()), byte(s.y)
	h.Frame(w)
	if !h.Touches(0, 0) {
		t.Fatal("no touch")
	}
	if h.Tick(w); h.Touches(0, 0) {
		t.Error("the touch stays after a tick")
	}
	w.y = 150
	for _, p := range []DeadPhase{Lying, Appearing} {
		for range 40 {
			h.DeadFrame(w, p)
		}
		if h.stones[0] != s {
			t.Errorf("it moved from %+v to %+v in a death", s, h.stones[0])
		}
	}
	// Touching the player as they appear, it falls until the life starts.
	w.y = byte(s.y)
	for range 8 {
		h.DeadFrame(w, Appearing)
	}
	if got := h.stones[0].y - s.y; got != 4 {
		t.Errorf("set falling it fell %d lines in 8 frames, want 4", got)
	}
	s = h.stones[0]
	h.Restart(w)
	for range 4 {
		h.Frame(w)
	}
	if got := h.stones[0].y - s.y; got != 2 {
		t.Errorf("in the next life it fell %d lines in 4 frames, want 2", got)
	}
}

// TestHailLying: a touch on a player lying dead sets the hail falling until
// the player's next tick, every other frame: at speed 1 that can be a step
// after the one that ended the touch, at no other.
func TestHailLying(t *testing.T) {
	for _, tt := range []struct {
		speed, before int // before: frames lying before the touch
		want          int // steps
	}{{1, 1, 1}, {1, 2, 2}, {2, 1, 1}, {2, 2, 1}} {
		h, w, step := aHail(t)
		step(30)
		w.speed = tt.speed
		w.x, w.y = 200, 150
		for range tt.before {
			h.DeadFrame(w, Lying)
		}
		h.wait = 1
		was := h.stones[0]
		w.x, w.y = byte(was.x()), byte(was.y)
		h.DeadFrame(w, Lying)
		w.x, w.y = 200, 150
		for range 9 {
			h.DeadFrame(w, Lying)
		}
		if got := (h.stones[0].y - was.y) / hailFall; got != tt.want {
			t.Errorf("speed %d, touched after %d frames: %d steps, want %d", tt.speed, tt.before, got, tt.want)
		}
	}
}
