package hazard

import (
	"slices"
	"strings"
	"testing"

	"jumpman/internal/pixel"
)

const aDragon = `{"kind": "dragons", "sword_colour": 13, "points": 50,
	"dragons": [{"x": -58, "y": 80, "colour": 4, "path": "a"}, {"x": 104, "y": 40, "path": "b"}],
	"heights": {"low": 100, "middle": 60},
	"paths": {"a": [[3, 0, 2], {"when": "low", "go": "b"}, {"when": "middle", "go": "c"}, [0, 2, 1], {"go": "c"}],
		"b": [[-3, 0, 1], [3, 0, 1], {"go": "b"}],
		"c": [[0, -2, 1], [0, 2, 1], {"go": "c"}]},
	"hits": 2, "walls": [{"x": 188, "y": 42, "width": 6, "height": 6, "by": 2}]}`

var dragonLevel = Level{Pixels: &pixel.Level{}}

func TestDragonSettings(t *testing.T) {
	for _, tt := range []struct{ old, new, want string }{
		{`[{"x": -58, "y": 80, "colour": 4, "path": "a"}, {"x": 104, "y": 40, "path": "b"}]`, `[]`, `"dragons" has 0`},
		{`"colour": 4`, `"colour": 1`, `"colour" is 1`},
		{`"sword_colour": 13`, `"sword_colour": 16`, `"sword_colour" is 16`},
		{`"points": 50`, `"points": -1`, `"points" is -1`},
		{`"path": "a"`, `"path": "z"`, `"path" is "z"`},
		{`"x": -58`, `"x": -70`, `x -70, y 80: x should be -64-`},
		{`"when": "low"`, `"when": "high"`, `"when" is "high"`},
		{`"hits": 2`, `"hits": 0`, `"hits" is 0`},
		{`"by": 2`, `"by": 0`, `wall 1: `},
		{`"y": 42`, `"y": 170`, `wall 1: `},
	} {
		object := strings.Replace(aDragon, tt.old, tt.new, 1)
		if object == aDragon {
			t.Fatalf("%s isn't in the settings", tt.old)
		}
		if _, _, err := Parse([]byte(object), dragonLevel); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: error %v, want %q", tt.new, err, tt.want)
		}
	}
	if _, _, err := Parse([]byte(aDragon), Level{}); err == nil || !strings.Contains(err.Error(), "drawn in pixels") {
		t.Errorf("walls on a level of tiles: error %v", err)
	}
}

// someDragons are aDragon's at speed 4, the player far off, at height y.
func someDragons(t *testing.T, y byte) (*dragons, *fakeWorld) {
	t.Helper()
	h, err := Config{Kind: "dragons", JSON: []byte(strings.Replace(aDragon, `"kind": "dragons", `, "", 1))}.New(dragonLevel)
	if err != nil {
		t.Fatal(err)
	}
	w := &fakeWorld{x: 200, y: y, speed: 4, still: true}
	d := h.(*dragons)
	d.Start(w)
	return d, w
}

// TestDragons: a step every tick, a move's reading taking one too; at the
// forks the first whose height the player is as low as.
func TestDragons(t *testing.T) {
	for _, tt := range []struct {
		y    byte
		want [][3]int // x, y, picture after each step
	}{
		{99, [][3]int{{-58, 80, 0}, {-55, 80, 0}, {-52, 80, 1}, {-52, 80, 1}, {-52, 78, 5}, {-52, 78, 5}, {-52, 80, 5}}},
		{100, [][3]int{{-58, 80, 0}, {-55, 80, 0}, {-52, 80, 1}, {-52, 80, 1}, {-55, 80, 3}, {-55, 80, 3}, {-52, 80, 1}}},
		{59, [][3]int{{-58, 80, 0}, {-55, 80, 0}, {-52, 80, 1}, {-52, 80, 1}, {-52, 82, 5}, {-52, 82, 5}, {-52, 80, 5}}},
	} {
		d, w := someDragons(t, tt.y)
		d.Frame(w)
		for i, want := range tt.want {
			if o := d.d[0]; [3]int{o.x, o.y, o.picture} != want {
				t.Errorf("player at %d, step %d: %d, %d picture %d, want %v", tt.y, i, o.x, o.y, o.picture, want)
			}
			for f := range 4 {
				was := d.d[0]
				if d.Frame(w); f < 3 && d.d[0] != was {
					t.Fatalf("a step on frame %d of 4", f+1)
				}
			}
		}
	}
}

// TestSword: thrown by fire with a side, once at a time, on the player's
// ticks; its flight is the original's; a dragon hit is gone home, for points, and
// every second takes a wall down.
func TestSword(t *testing.T) {
	d, w := someDragons(t, 150)
	d.Frame(w)
	fly := func() { w.still = false; d.Frame(w); w.still = true }
	for _, s := range []struct {
		dx, dy int
		fire   bool
	}{{0, 0, true}, {0, -1, true}, {1, 0, false}} {
		w.dx, w.dy, w.fire = s.dx, s.dy, s.fire
		if fly(); d.sword.step != 0 {
			t.Fatalf("a throw with %+v", s)
		}
	}
	// The original's places, a step each, from the player's (level14.py).
	want := [][2]int{{3, -2}, {6, -4}, {9, -6}, {12, -6}, {15, -8}, {18, -8}, {21, -10}, {24, -10}, {27, -10}, {30, -10}, {33, -8},
		{36, -8}, {39, -6}, {42, -6}, {45, -4}, {48, -4}, {51, -2}, {54, 0}, {57, 2}, {57, 4}, {60, 6}, {60, 8}}
	for _, way := range []int{1, -1} {
		w.dx, w.fire = way, true
		d.Frame(w)
		if d.sword.step != 0 {
			t.Fatal("a throw between the player's ticks")
		}
		for i, at := range want {
			fly()
			if x, y := (d.sword.clock-pixel.Clock(199))*way, d.sword.y-151; x != at[0] || y != at[1] {
				t.Fatalf("way %d, step %d: at %d, %d, want %v", way, i+1, x, y, at)
			}
			w.dx = -way // steers nothing
		}
		w.fire = false
		if fly(); d.sword.step != 0 {
			t.Fatal("it flies on")
		}
	}

	hit := func() {
		o := &d.d[1]
		d.sword = sword{clock: pixel.Clock(o.x), y: o.y, way: 1, step: 5}
		d.Frame(w)
		if o.x != 104 || o.y != 40 || d.sword.step != 0 {
			t.Fatalf("after a hit the dragon is at %d, %d, the sword %+v", o.x, o.y, d.sword)
		}
	}
	w.score = 0
	for n, want := range []int{0, 1, 1, 1} {
		d.d[1].x, d.d[1].y = 90, 60
		if hit(); w.score != 50*(n+1) || len(w.lowered) != want {
			t.Errorf("%d hits: %d points, %d walls down, want %d", n+1, w.score, len(w.lowered), want)
		}
	}
	if w.lowered[0] != [5]int{188, 42, 6, 6, 2} {
		t.Errorf("lowered %v", w.lowered[0])
	}
	// Both at once: only the first.
	d.d[0].x, d.d[0].y, d.d[1].x, d.d[1].y = 90, 60, 90, 60
	d.sword = sword{clock: pixel.Clock(90), y: 60, way: 1, step: 5}
	if d.Frame(w); d.d[0].x != -58 || d.d[1].x != 90 {
		t.Errorf("both hit: at %d and %d", d.d[0].x, d.d[1].x)
	}
	// Off the chip's sight, none.
	d.d[0].x = -58
	d.sword = sword{clock: pixel.Clock(-58), y: d.d[0].y, way: 1, step: 5}
	if d.Frame(w); d.sword.step == 0 {
		t.Error("a hit out of sight")
	}
}

// TestDragonsDead: past a dead player all stand still, but a touch moves
// them until the player's next tick.
func TestDragonsDead(t *testing.T) {
	d, w := someDragons(t, 150)
	d.Frame(w)
	was := slices.Clone(d.d)
	d.sword = sword{clock: 50, y: 20, way: 1, step: 5}
	for range 40 {
		d.DeadFrame(w, Lying)
	}
	if !slices.Equal(was, d.d) || d.sword.step != 5 {
		t.Errorf("moved past a dead player: %+v, %+v", d.d, d.sword)
	}
	w.x, w.y = byte(d.d[1].x+6), byte(d.d[1].y+1) // on its head
	for range 8 {
		d.DeadFrame(w, Lying)
	}
	if slices.Equal(was, d.d) || d.sword.step == 5 {
		t.Errorf("stood still, touching: %+v, %+v", d.d, d.sword)
	}
	w.x = 200 // away: until the next tick, every other frame
	d.DeadFrame(w, Lying)
	d.DeadFrame(w, Lying)
	was = slices.Clone(d.d)
	for range 40 {
		d.DeadFrame(w, Lying)
	}
	if !slices.Equal(was, d.d) {
		t.Error("they walk on, touching no more")
	}
	// Alive again and dead again, nothing's left of it.
	d.Restart(w)
	d.DeadFrame(w, Alive)
	d.Frame(w)
	d.sword = sword{clock: 50, y: 20, way: 1, step: 5}
	was = slices.Clone(d.d)
	for range 40 {
		d.DeadFrame(w, Lying)
	}
	if !slices.Equal(was, d.d) || d.sword.step != 5 {
		t.Error("the next death began with them walking")
	}
}
