package hazard

import (
	"fmt"
	"strings"
	"testing"

	"jumpman/internal/screen"
)

const aBall = `{"kind": "balls", "balls": [{"x": 74, "y": 94, "colour": 9, "path": "a"}],
	"paths": {"a": [[0, 1, 2], {"rest": 2}, [2, -1, 1], [-2, -1, 1], {"go": "a"}]}}`

func TestBallSettings(t *testing.T) {
	for _, tt := range []struct{ old, new, want string }{
		{`[{"x": 74, "y": 94, "colour": 9, "path": "a"}]`, `[]`, `"balls" has 0`},
		{`"colour": 9`, `"colour": 1`, `ball 1: "colour" is 1`},
		{`{"rest": 2}`, `{"rest": 0}`, `"rest" is 0 steps`},
		{`{"rest": 2}`, `{"rest": 2, "go": "a"}`, `a step of its own`},
		{`"x": 74`, `"x": 236`, `on path "a" it goes to x 239, y 95: x should be 8-236`},
	} {
		object := strings.Replace(aBall, tt.old, tt.new, 1)
		if _, _, err := Parse([]byte(object), Level{}); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: error %v, want %q", tt.new, err, tt.want)
		}
	}
}

// TestBalls: a step every tick, each step of its path starting with a click
// and a white frame; they stand still past a dead player, unless a bullet or a
// ball touches them; and they don't hold the player up.
func TestBalls(t *testing.T) {
	h := mustNew(t, aBall)
	if _, ok := h.(Floor); ok {
		t.Error("a ball is something to stand on")
	}
	b := h.(*balls)
	w := &fakeWorld{speed: 4}
	b.Start(w)
	s := make([]screen.Sprite, b.Sprites())
	if b.Draw(s); s[0].Y != hiddenY {
		t.Error("it's there before play")
	}
	for i, want := range strings.Fields("74,95,15 74,96,9 74,96,15 74,96,9 77,95,15 74,94,15 74,95,15") {
		clicks := len(w.sounds)
		b.Frame(w)
		b.Draw(s)
		if got := fmt.Sprintf("%d,%d,%d", s[0].X, s[0].Y+1, s[0].Colour); got != want || s[0].Pattern != 0xA4+4*byte((i+3)&3) {
			t.Errorf("step %d: drawn as %+v, want at %s", i+1, s, want)
		}
		if white := s[0].Colour == ballWhite; white != (len(w.sounds) == clicks+1) {
			t.Errorf("step %d: white %v, %d clicks", i+1, white, len(w.sounds)-clicks)
		}
		for range 3 {
			b.Frame(w)
			if b.Draw(s); s[0].Colour != 9 {
				t.Errorf("step %d: still colour %d a frame later", i+1, s[0].Colour)
			}
		}
	}
	at := func() string { b.Draw(s); return fmt.Sprint(s[0].X, s[0].Y) }
	still := at()
	for range 40 {
		b.DeadFrame(w, Lying)
	}
	if at() != still {
		t.Error("it moves while the player is dead")
	}
	w.shot = true
	for range 4 {
		b.DeadFrame(w, Lying)
	}
	if at() == still {
		t.Error("a bullet over the dead player doesn't set it going")
	}
}
