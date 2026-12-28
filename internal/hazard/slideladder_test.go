package hazard

import (
	"fmt"
	"strings"
	"testing"

	"jumpman/internal/screen"
)

const aSlideladder = `{"kind": "slideladder", "x": 122, "y": 34, "rungs": 13, "left": 116, "right": 125, "colour": 4,
	"marks": [{"x": 134, "y": 40}], "colours": [13, 4], "every": 8}`

func TestSlideladderSettings(t *testing.T) {
	for _, tt := range []struct{ old, new, want string }{
		{`"rungs": 13`, `"rungs": 0`, `"rungs" is 0`},
		{`"y": 34`, `"y": 90`, `"y" is 90`},
		{`"left": 116`, `"left": 117`, `3 pixels a step`},
		{`"right": 125`, `"right": 122`, `they should go up`},
		{`"colour": 4`, `"colour": 1`, `"colour" is 1`},
		{`"x": 134`, `"x": 250`, `mark 1: x 250`},
		{`[13, 4]`, `[13, 1]`, `"colours" has 1`},
		{`"every": 8`, `"every": 0`, `"every" is 0`},
	} {
		object := strings.Replace(aSlideladder, tt.old, tt.new, 1)
		if _, _, err := Parse([]byte(object), Level{}); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: error %v, want %q", tt.new, err, tt.want)
		}
	}
}

// TestSlideladder: it shows on the first tick, then slides to and fro; what the
// player does on it; and it stands still past a dead player, unless a mark or a
// bullet touches them.
func TestSlideladder(t *testing.T) {
	h := mustNew(t, aSlideladder).(*slideladder)
	w := &fakeWorld{speed: 1}
	h.Start(w)
	s := make([]screen.Sprite, h.Sprites())
	if h.Draw(s); len(s) != 8 || s[0].Y != hiddenY {
		t.Errorf("%d sprites before play, the first at %+v: want 8, none there", len(s), s[0])
	}
	for i, want := range strings.Fields("122,false 125,true 122,true 119,true 116,true 119,true") {
		h.Frame(w)
		h.Draw(s)
		_, ok := h.Column()
		if got := fmt.Sprintf("%d,%v", s[1].X, ok); got != want {
			t.Errorf("tick %d: at x, to climb: %s, want %s", i+1, got, want)
		}
	}
	if s[2].Y != s[1].Y+16 || s[7].Pattern != slidePattern+4 || s[0].Colour != markColour {
		t.Errorf("drawn as %+v", s)
	}
	still := h.x
	for range 9 {
		h.DeadFrame(w, Lying)
	}
	if h.x != still {
		t.Error("it moves while the player is dead")
	}
	w.shot = true
	for range 4 {
		h.DeadFrame(w, Lying)
	}
	if h.x == still {
		t.Error("a bullet over the dead player doesn't set it going")
	}
}

// TestSlideladderCarry: a player it touches is on it, and goes with its last
// step on their own ticks; not in a frame a bullet touches them.
func TestSlideladderCarry(t *testing.T) {
	object := strings.Replace(aSlideladder, `{"x": 134, "y": 40}`, "", 1)
	h := mustNew(t, object).(*slideladder)
	w := &fakeWorld{speed: 1, x: 128, y: 38} // on a rung
	h.Start(w)
	h.Frame(w)
	if on, _ := h.Carry(); on {
		t.Error("the player is on it before it's shown")
	}
	if h.Frame(w); h.shown == markColour {
		t.Error("the marks don't flash")
	}
	if on, clocks := h.Carry(); !on || clocks != 2 {
		t.Errorf("on it %v, taken %d clocks: want 2", on, clocks)
	}
	w.still = true
	h.Frame(w)
	if on, clocks := h.Carry(); !on || clocks != 0 {
		t.Errorf("between the player's ticks: on it %v, taken %d clocks: want 0", on, clocks)
	}
	w.still, w.shot = false, true
	h.Frame(w)
	if on, clocks := h.Carry(); on || clocks != 0 {
		t.Errorf("with a bullet: on it %v, taken %d clocks", on, clocks)
	}
	if h.Touches(0, 0) {
		t.Error("the ladder kills")
	}
}
