package hazard

import (
	"fmt"
	"strings"
	"testing"

	"jumpman/internal/screen"
)

const aRoost = `{"kind": "roost", "y": 162, "birds": [{"x": 62}], "colours": [13, 4], "every": 8}`

func TestRoostSettings(t *testing.T) {
	for _, tt := range []struct{ old, new, want string }{
		{`[{"x": 62}]`, `[]`, `"birds" has 0`},
		{`{"x": 62}`, `{"x": 240}`, `bird 1: x is 240: it should be 8-236`},
		{`162`, `169`, `"y" is 169: it should be 0-168`},
		{`[13, 4]`, `[13, 1]`, `"colours" has 1`},
		{`"every": 8`, `"every": 0`, `"every" is 0`},
	} {
		if _, _, err := Parse([]byte(strings.Replace(aRoost, tt.old, tt.new, 1)), Level{}); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: error %v, want %q", tt.new, err, tt.want)
		}
	}
}

// TestRoost: a bird rises 2 lines a tick, drifting to the player, a line only
// where something's drawn; level with the player it flies straight at them;
// out at the top it starts again a tick later; and dead they stand it still.
func TestRoost(t *testing.T) {
	h := mustNew(t, aRoost).(*roost)
	w := &fakeWorld{x: 200, y: 150, speed: 4}
	h.Start(w)
	s := make([]screen.Sprite, 1)
	if h.Draw(s); s[0].Y != hiddenY {
		t.Error("it's there before play")
	}
	step := func() string {
		for range 4 {
			h.Frame(w)
		}
		h.Draw(s)
		b := h.birds[0]
		if !b.on {
			return "gone"
		}
		return fmt.Sprintf("%d,%d,%d", s[0].X, int(int8(s[0].Y+1-128))+128, b.picture)
	}
	is := func(what, want string) {
		t.Helper()
		if got := step(); got != want {
			t.Errorf("%s: %s, want %s", what, got, want)
		}
	}
	h.wait = 4 // a tick at each step's end
	is("it starts", "62,162,0")
	is("rising to the right", "65,160,5")
	w.field = func(_, y int) bool { return y == 158 }
	is("rising", "68,158,6")
	is("held", "68,157,0")
	w.field = nil
	is("rising", "71,155,6")
	is("rising", "74,153,5")
	w.sounds = nil
	is("level with the player", "77,153,2")
	is("level with the player", "80,153,1")
	if len(w.sounds) != 1 {
		t.Errorf("2 ticks flying at the player have %d sounds, want 1", len(w.sounds))
	}
	w.x = 20
	is("the player on its other side", "77,153,4")
	w.y = 61
	is("rising to the left", "74,151,7")
	for h.birds[0].y > -26 {
		step()
	}
	is("a line from the top", "gone")
	is("again from the bottom", "62,162,0")

	h.birds[0].clock, h.birds[0].y, h.birds[0].picture = 30, 100, 5
	was := h.birds[0]
	for range 20 {
		h.DeadFrame(w, Lying)
	}
	if h.birds[0] != was {
		t.Errorf("past a dead player it went from %+v to %+v", was, h.birds[0])
	}
	w.x, w.y = byte(clockPixel(30+3)), 103 // on its body
	if h.Frame(w); !h.Touches(0, 0) {
		t.Error("it doesn't kill")
	}
	if h.Restart(w); h.Touches(0, 0) {
		t.Error("it still does in the next life")
	}
}

// TestRoostColours: the next colour every 8 frames, but past a dead player.
func TestRoostColours(t *testing.T) {
	h := mustNew(t, aRoost).(*roost)
	w := &fakeWorld{x: 200, y: 20, speed: 4}
	h.Start(w)
	s := make([]screen.Sprite, 1)
	for f := range 40 {
		h.Frame(w)
		if h.Draw(s); s[0].Colour != [2]byte{13, 4}[(f+1)/8%2] {
			t.Fatalf("frame %d: colour %d", f, s[0].Colour)
		}
	}
	was := s[0].Colour
	for range 8 {
		h.DeadFrame(w, Lying)
	}
	if h.Draw(s); s[0].Colour != was {
		t.Error("its colour changes past a dead player")
	}
}
