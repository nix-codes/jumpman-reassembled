package hazard

import (
	"slices"
	"strings"
	"testing"

	"jumpman/internal/pixel"
)

// A row of three places with a fourth under the middle one, its way opened by a
// bomb: clocks 12, 32 and 52, lines 32 and 64.
const seekersJSON = `{"kind": "seekers", "seekers": [{"x": 56, "y": 32, "colour": 10}],
	"places": [{"x": 26, "y": 32}, {"x": 56, "y": 32}, {"x": 86, "y": 32}, {"x": 56, "y": 64}],
	"ways": [[1, 2], [2, 3]], "opened": [{"way": [2, 4], "bombs": [{"x": 104, "y": 68}, {"x": 200, "y": 68}]}]}`

func seekersLevel() Level {
	bomb := &pixel.Shape{Name: "bomb", Rows: slices.Repeat([][]byte{slices.Repeat([]byte{8}, 6)}, 6)}
	l := Level{Pixels: &pixel.Level{Shapes: []*pixel.Shape{bomb}, Bomb: bomb}, Bombs: []Cell{{Row: 8, Col: 13}, {Row: 8, Col: 25}}}
	for _, x := range []int{104, 200} {
		l.Pixels.Bombs = append(l.Pixels.Bombs, pixel.Bomb{X: x, Y: 68})
	}
	return l
}

// sureWorld is a fakeWorld whose random numbers are all random: odd, a seeker
// looks across; a whole number of 8s, one touching something bleeps.
type sureWorld struct {
	fakeWorld
	random byte
}

func (w *sureWorld) Random() byte { return w.random }

func newTestSeekers(t *testing.T) *seekers {
	t.Helper()
	c, _, err := Parse([]byte(seekersJSON), seekersLevel())
	if err != nil {
		t.Fatal(err)
	}
	h, err := c.New(seekersLevel())
	if err != nil {
		t.Fatal(err)
	}
	return h.(*seekers)
}

func TestSeekersSettings(t *testing.T) {
	for _, tt := range []struct{ old, new, want string }{
		{`{"x": 56, "y": 32, "colour": 10}`, ``, `"seekers" has 0`},
		{`"colour": 10`, `"colour": 1`, `seeker 1: "colour" is 1`},
		{`"seekers": [{"x": 56`, `"seekers": [{"x": 59`, `seeker 1 starts at x 59, y 32`},
		{`{"x": 26, "y": 32}`, `{"x": 26, "y": 170}`, `place 1 is at x 26, y 170`},
		{`"ways": [[1, 2], [2, 3]], `, ``, `"ways" is missing`},
		{`[2, 3]`, `[2, 5]`, `"ways" 2: it joins place 5`},
		{`[2, 3]`, `[3, 4]`, `"ways" 2: it goes -20 clocks across and 32 lines down`},
		{`[2, 3]`, `[1, 3]`, `"ways" 2: place 1 or 3 has a way there already`},
		{`{"x": 200, "y": 68}`, `{"x": 200, "y": 100}`, `"opened" 1: the level has no bomb at x 200, y 100`},
		{`{"x": 104, "y": 68}, {"x": 200, "y": 68}`, ``, `"opened" 1: "bombs" is missing`},
	} {
		s := strings.Replace(seekersJSON, tt.old, tt.new, 1)
		if _, _, err := Parse([]byte(s), seekersLevel()); s == seekersJSON || err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: error %v, want %q", tt.new, err, tt.want)
		}
	}
}

// TestSeekers: at a place a seeker looks across or up and down at random, goes
// the way towards the player to the next place, and stands with none there.
func TestSeekers(t *testing.T) {
	for _, tt := range []struct {
		name   string
		x, y   byte
		across bool
		dx, dy int // where a tick takes it
	}{
		{"right of it", 200, 100, true, 2, 0},
		{"left of it", 20, 100, true, -2, 0},
		{"below, no way yet", 200, 100, false, 0, 0},
		{"above, no way", 200, 10, false, 0, 0},
	} {
		h := newTestSeekers(t)
		w := &sureWorld{fakeWorld{x: tt.x, y: tt.y, speed: 1}, 2}
		if tt.across {
			w.random = 1
		}
		h.Start(w)
		h.Frame(w) // shows it
		c := &h.c[0]
		if !h.out || c.x != 32 || c.y != 32 {
			t.Fatalf("%s: it starts at %d, %d, shown %v", tt.name, c.x, c.y, h.out)
		}
		h.Frame(w)
		if c.x-32 != tt.dx || c.y-32 != tt.dy {
			t.Errorf("%s: it goes %d, %d; want %d, %d", tt.name, c.x-32, c.y-32, tt.dx, tt.dy)
		}
		if h.picture != 1 {
			t.Errorf("%s: picture %d, want 1, standing too", tt.name, h.picture)
		}
		if tt.dx > 0 { // on to the next place, whatever the player does, and there it stops
			w.x = 20
			for range 9 {
				h.Frame(w)
			}
			w.x = 200
			h.Frame(w)
			if c.x != 52 || c.at != 2 {
				t.Errorf("it's at clock %d, place %d; want 52 and 3", c.x, c.at+1)
			}
		}
	}
}

// TestSeekersOpened: either bomb opens the way, both directions, for the rest
// of the level, but not for the next time it starts.
func TestSeekersOpened(t *testing.T) {
	for _, b := range []pixel.Bomb{{X: 104, Y: 68}, {X: 200, Y: 68}} {
		h := newTestSeekers(t)
		w := &sureWorld{fakeWorld{x: 57, y: 63, speed: 1}, 2}
		h.Start(w)
		cell, _ := seekersLevel().PixelBomb(b.X, b.Y)
		h.BombTaken(w, cell.Row, cell.Col)
		h.BombTaken(w, cell.Row, cell.Col)
		h.Restart(w)
		for range 17 {
			h.Frame(w)
		}
		if h.c[0].y != 64 {
			t.Errorf("the bomb at %d taken, it goes to line %d, want 64", b.X, h.c[0].y)
		}
		w.y = 10
		for range 16 {
			h.Frame(w)
		}
		if h.c[0].y != 32 {
			t.Errorf("and back to line %d, want 32", h.c[0].y)
		}
		h.Start(w)
		if h.places[1].to[seekerDown] >= 0 {
			t.Error("the way's open as the level starts again")
		}
	}
}

// TestSeekersDeath: they walk through the player's fall, stand still past a
// dead one, touching them or not, and stay where they are for the next life.
func TestSeekersDeath(t *testing.T) {
	h := newTestSeekers(t)
	w := &sureWorld{fakeWorld{x: 200, y: 100, speed: 1}, 1}
	h.Start(w)
	h.Frame(w)
	h.Frame(w)
	c := &h.c[0]
	if h.Touches(0, 0) {
		t.Error("it kills from afar")
	}
	w.x, w.y = byte(clockPixel(c.x)+1), 32
	h.Frame(w)
	if !h.Touches(0, 0) {
		t.Fatal("it doesn't kill")
	}
	h.Tick(w)
	at := c.x
	for _, p := range []DeadPhase{Lying, Lying, Lying, Appearing, Appearing} {
		h.DeadFrame(w, p)
	}
	if c.x != at {
		t.Error("it walks past a dead player")
	}
	h.Restart(w)
	if h.DeadFrame(w, Alive); c.x == at || h.Touches(0, 0) {
		t.Errorf("as the life starts it's at clock %d, from %d, touched %v", c.x, at, h.Touches(0, 0))
	}
}

// TestSeekersBleep: one touching the player, or another, bleeps, 1 frame in 8.
func TestSeekersBleep(t *testing.T) {
	for _, tt := range []struct {
		name  string
		x     byte
		r     byte
		apart int // two of them, so many clocks apart, 0 for one
		want  bool
	}{
		{"the player", 58, 8, 0, true}, {"not this frame", 58, 1, 0, false}, {"none near", 200, 8, 0, false},
		{"another", 200, 8, 5, true}, {"another, past it", 200, 8, 8, false},
	} {
		h := newTestSeekers(t)
		w := &sureWorld{fakeWorld{x: tt.x, y: 33, speed: 200}, tt.r}
		h.Start(w)
		h.out = true
		if tt.apart > 0 {
			c := h.c[0]
			c.x += tt.apart
			h.c = append(h.c, c)
		}
		if h.Frame(w); len(w.sounds) > 0 != tt.want {
			t.Errorf("%s: %d sounds, want any %v", tt.name, len(w.sounds), tt.want)
		}
	}
}
