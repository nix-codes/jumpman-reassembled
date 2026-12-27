package hazard

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"jumpman/internal/screen"
)

const aHunter = `{"kind": "hunters", "middle": {"x": 100, "y": 80}, "hunters": [{"x": 40, "y": 40, "path": "a"}],
	"paths": {"a": [[3, 0, 2], {"when": "bottom right", "go": "b"}, [-3, 0, 2], {"go": "a"}], "b": [[0, 2, 1], [0, -2, 1], [-3, 0, 2], {"go": "a"}]}}`

func TestHunterSettings(t *testing.T) {
	for _, tt := range []struct{ old, new, want string }{
		{`"middle": {"x": 100, "y": 80}, `, ``, `"middle" is missing`},
		{`[{"x": 40, "y": 40, "path": "a"}]`, `[]`, `"hunters" has 0`},
		{`"path": "a"`, `"path": "z"`, `"path" is "z"`},
		{`"path": "a"`, `"path": "a", "colour": 1`, `"colour" is 1`},
		{`"x": 40, "y": 40`, `"x": 243, "y": 40`, `on path "a" it goes to x 249, y 40`},
		{`"bottom right"`, `"right"`, `path "a", step 2: "when" is "right"`},
		{`"go": "b"`, `"go": "c"`, `"go" is "c"`},
		{`[3, 0, 2]`, `[3, 0]`, `a move is [dx, dy, steps]`},
		{`[3, 0, 2]`, `[0, 0, 2]`, `not both 0`},
		{`[3, 0, 2]`, `[5, 0, 2]`, `it moves 5, 0`},
		{`[3, 0, 2]`, `[3, 0, 0]`, `0 steps`},
		{`[-3, 0, 2], {"go": "a"}], "b"`, `[-3, 0, 2]], "b"`, `path "a" should end with a {"go": path}`},
		{`[3, 0, 2], {"when": "bottom right", "go": "b"}, [-3, 0, 2], {"go": "a"}`, `{"go": "a"}`, `go round without a move`},
		// A loop that drifts off the screen is found however long it takes.
		{`[-3, 0, 2], {"go": "a"}], "b"`, `[-3, 0, 1], {"go": "a"}], "b"`, `it goes to x`},
	} {
		object := strings.Replace(aHunter, tt.old, tt.new, 1)
		if object == aHunter {
			t.Fatalf("%s isn't in the settings", tt.old)
		}
		if _, _, err := Parse([]byte(object), Level{}); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: error %v, want %q", tt.new, err, tt.want)
		}
	}
}

// TestHunters: a step every 4 frames, a move's reading taking one too; the
// fork taken, with its whistle, only while the player is in its quarter.
func TestHunters(t *testing.T) {
	for _, tt := range []struct {
		x, y   byte
		want   string
		sounds int
	}{
		{100, 80, "43,40 46,40 46,42 46,40 43,40 40,40", 1},
		{99, 80, "43,40 46,40 43,40 40,40 43,40 46,40", 0},
		{100, 79, "43,40 46,40 43,40 40,40 43,40 46,40", 0},
	} {
		h := mustNew(t, aHunter).(*hunters)
		w := &fakeWorld{x: tt.x, y: tt.y}
		h.Start(w)
		s := make([]screen.Sprite, h.Sprites())
		if h.Draw(s); s[0].Y != hiddenY {
			t.Errorf("shown at Y %d before play", s[0].Y)
		}
		var places []string
		var at []int
		x, y := h.h[0].x, h.h[0].y
		for f := 1; len(places) < 6; f++ {
			if f > 200 {
				t.Fatalf("it stops after %v", places)
			}
			h.Frame(w)
			if h.h[0].x != x || h.h[0].y != y {
				x, y = h.h[0].x, h.h[0].y
				places, at = append(places, fmt.Sprintf("%d,%d", x, y)), append(at, f)
			}
			if h.Draw(s); int(s[0].X) != x || int(s[0].Y) != y-1 {
				t.Fatalf("frame %d: drawn at %d, %d, it's at %d, %d", f, s[0].X, s[0].Y, x, y)
			}
		}
		if got := strings.Join(places, " "); got != tt.want {
			t.Errorf("player at %d, %d: it goes %s, want %s", tt.x, tt.y, got, tt.want)
		}
		if want := []int{5, 9, 17}; !slices.Equal(at[:3], want) {
			t.Errorf("it moves in frames %v, want %v", at[:3], want)
		}
		if n := len(w.sounds); n < tt.sounds || tt.sounds == 0 && n > 0 {
			t.Errorf("player at %d, %d: %d whistles", tt.x, tt.y, n)
		}
	}
}

// TestHunterTouch: a touch lasts until the tick that finds it; dead, they
// stand still unless they touch the player, and a step due as the next life
// begins is taken.
func TestHunterTouch(t *testing.T) {
	const on, off = 40 + 4, 200 // x of its picture's pixels (line 7), and none
	start := func(x byte) (*hunters, *fakeWorld) {
		h, w := mustNew(t, aHunter).(*hunters), &fakeWorld{x: off, y: 47}
		h.Start(w)
		h.Frame(w)
		w.x = x
		return h, w
	}
	h, w := start(on)
	h.Frame(w)
	w.x = off
	if h.Frame(w); !h.Touches(0, 0) {
		t.Error("a touch between two ticks is lost")
	}
	if h.Tick(w); h.Touches(0, 0) {
		t.Error("a touch goes on after its tick")
	}
	h.Tick(w)
	w.x = on
	h.Frame(w)
	if h.Restart(w); h.Touches(0, 0) {
		t.Error("what killed the player kills them again")
	}

	moves := func(x byte, phases ...DeadPhase) (n int) {
		h, w := start(x)
		for _, p := range phases {
			was := h.h[0].pathWalker
			if h.DeadFrame(w, p); h.h[0].pathWalker != was {
				n++
			}
			w.x = off // a touch is for the first frame only
		}
		return n
	}
	many := func(n int, p DeadPhase) []DeadPhase { return slices.Repeat([]DeadPhase{p}, n) }
	for _, tt := range []struct {
		name   string
		x      byte
		phases []DeadPhase
		want   int
	}{
		{"lying", off, many(20, Lying), 0},
		{"appearing", off, many(20, Appearing), 0},
		{"lying, touched before the step", on, many(20, Lying), 0},
		{"appearing, touched", on, many(20, Appearing), 5},
		{"the life begins on a step", off, append(many(3, Appearing), Alive), 1},
		{"the life begins between steps", off, append(many(2, Appearing), Alive), 0},
	} {
		if got := moves(tt.x, tt.phases...); got != tt.want {
			t.Errorf("%s: %d steps, want %d", tt.name, got, tt.want)
		}
	}
}
