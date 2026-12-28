package hazard

import (
	"strings"
	"testing"

	"jumpman/internal/screen"
)

const gunmenJSON = `{"kind": "gunmen", "points": 100, "shot_colour": 5, "right_y": 80,
	"middles": [{"x": 120, "y": 80}, {"x": 60, "y": 40}],
	"gunmen": [{"x": 110, "y": 60, "colour": 14, "path": "a"}],
	"back": {"x": -49, "y": 160, "path": "back"},
	"paths": {"a": [[3, 0, 2], {"when": "top right", "go": "b"}, [-3, 0, 2], {"go": "a"}],
		"b": [[0, 2, 1], [0, -2, 1], [-3, 0, 2], {"go": "a"}], "back": [[3, 0, 37], {"go": "back2"}], "back2": [[-3, 0, 37], {"go": "back"}]}}`

func TestGunmenSettings(t *testing.T) {
	for _, tt := range []struct{ old, new, want string }{
		{`{"x": 120, "y": 80}, {"x": 60, "y": 40}`, ``, `"middles" is missing`},
		{`"points": 100`, `"points": -1`, `"points" is -1`},
		{`"shot_colour": 5`, `"shot_colour": 1`, `"shot_colour" is 1`},
		{`"colour": 14`, `"colour": 16`, `gunman 1: "colour" is 16`},
		{`"path": "a"`, `"path": "c"`, `gunman 1: "path" is "c"`},
		{`"x": -49`, `"x": -65`, `"back": it starts at x -65`},
		{`"back": {"x": -49, "y": 160, "path": "back"},`, ``, `"back" is missing`},
		{`"when": "top right"`, `"when": "low"`, `"when" is "low"`},
	} {
		s := strings.Replace(gunmenJSON, tt.old, tt.new, 1)
		if _, _, err := Parse([]byte(s), Level{}); s == gunmenJSON || err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: error %v, want %q", tt.new, err, tt.want)
		}
	}
}

// TestGunmen: a gunman walks its path, turning by the player's quarter, whose
// bottom on the right doesn't move with the middle.
func TestGunmen(t *testing.T) {
	for _, tt := range []struct {
		middle int
		x, y   byte
		want   int // the Y the fork's step takes it to
	}{
		{0, 200, 20, 62}, {0, 30, 20, 60}, {0, 200, 100, 60},
		{1, 200, 70, 62}, // above right_y, though below the middle
	} {
		g := mustNew(t, gunmenJSON).(*gunmen)
		w := &fakeWorld{x: tt.x, y: tt.y, speed: 4}
		g.Start(w)
		g.middle = tt.middle
		for range 1 + 4*4 {
			g.Frame(w)
		}
		if o := g.g[0]; o.y != tt.want {
			t.Errorf("middle %d, player at %d, %d: it's at y %d after the fork, want %d", tt.middle, tt.x, tt.y, o.y, tt.want)
		}
	}
}

// TestGunmenFire: level with the player a gunman fires at them, one shot at a
// time, 3 clocks or lines a tick, which kills and flies on until it's off the
// screen, past a dead player too.
func TestGunmenFire(t *testing.T) {
	for _, tt := range []struct {
		x, y   byte
		dx, dy int8
	}{{200, 59, 3, 0}, {20, 59, -3, 0}, {111, 120, 0, 3}, {111, 10, 0, -3}} {
		g := mustNew(t, gunmenJSON).(*gunmen)
		w := &fakeWorld{x: tt.x, y: tt.y, speed: 1}
		g.Start(w)
		g.Frame(w)
		s := g.shots[0]
		// From the gunman's clock 68 and line 60, a step on.
		if s.state != bulletFired || s.dx != tt.dx || s.dy != tt.dy || int(s.x) != 68+48+3+int(tt.dx) || int(s.y) != 60+32+4+int(tt.dy) {
			t.Fatalf("player at %d, %d: the shot is %+v", tt.x, tt.y, s)
		}
		if d := g.Dots(); len(d) != 1 || d[0].Colour != 5 {
			t.Errorf("the dots are %+v, want one in colour 5", d)
		}
		g.Frame(w)
		if int8(g.shots[0].x-s.x) != tt.dx || int8(g.shots[0].y-s.y) != tt.dy {
			t.Errorf("a tick on, %+v is %+v", s, g.shots[0])
		}
		w.x, w.y = byte(g.shots[0].left()), byte(g.shots[0].top())
		if g.Frame(w); !g.Touches(0, 0) {
			t.Error("its shot on the player doesn't kill")
		}
		w.x, w.y = 1, 1 // out of its way
		at := g.g[0]
		for range 100 {
			g.DeadFrame(w, Lying)
		}
		if g.shots[0].state != bulletOut {
			t.Errorf("past a dead player it's still there: %+v", g.shots[0])
		}
		if g.g[0] != at {
			t.Error("the gunman walks past a dead player")
		}
	}
}

// TestGunmenShot: fire with a direction shoots that way, diagonally too, and
// one at a time; a gunman hit goes back, for points, and the quarters meet at
// the next place, and round.
func TestGunmenShot(t *testing.T) {
	g := mustNew(t, gunmenJSON).(*gunmen)
	if _, ok := Hazard(g).(Shooter); !ok {
		t.Error("fire jumps")
	}
	w := &fakeWorld{x: 21, y: 120, speed: 1}
	g.Start(w)
	mine := &g.shots[1]
	for _, s := range []struct {
		dx, dy int
		fire   bool
	}{{0, 0, true}, {1, 0, false}} {
		w.dx, w.dy, w.fire = s.dx, s.dy, s.fire
		if g.Frame(w); mine.state != bulletOut {
			t.Fatalf("a shot with %+v", s)
		}
	}
	w.dx, w.dy, w.fire = 1, -1, true
	g.Frame(w)
	if want := (atariBullet{state: bulletFired, x: 8 + 48 + 3 + 3, y: 121 + 32 + 4 - 3, dx: 3, dy: -3}); *mine != want {
		t.Fatalf("the shot is %+v, want %+v", *mine, want)
	}
	w.dx = -1
	if g.Frame(w); mine.dx != 3 {
		t.Error("another shot with one out")
	}
	w.fire = false
	for n, middle := range []int{1, 0} {
		o := &g.g[0]
		o.x, o.y, o.picture = 110, 60, 0
		*mine = atariBullet{state: bulletFired, x: 68 + 48 + 3, y: 60 + 32 + 4, dx: 3}
		g.Frame(w)
		if o.x != -49 || o.y != 160 || mine.state != bulletOut || w.score != 100*(n+1) || g.middle != middle || g.hit {
			t.Fatalf("hit %d: it's at %d, %d, the shot %+v, score %d, middle %d", n+1, o.x, o.y, *mine, w.score, g.middle)
		}
	}
	s := make([]screen.Sprite, 1)
	for range 30 {
		g.Frame(w)
	}
	if g.Draw(s); s[0].Y != 159 || s[0].X != byte(g.g[0].x) || g.g[0].x < 0 || s[0].Colour != 14 {
		t.Errorf("walking in again it's %+v, at %d", s[0], g.g[0].x)
	}
}
