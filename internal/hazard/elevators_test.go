package hazard

import (
	"strings"
	"testing"

	"jumpman/internal/screen"
)

const anElevator = `{"kind": "elevators", "elevators": [{"x": 116, "top": -32, "bottom": 169, "colour": 5}]}`

func TestElevatorSettings(t *testing.T) {
	for _, tt := range []struct{ old, new, want string }{
		{`[{"x": 116, "top": -32, "bottom": 169, "colour": 5}]`, `[]`, `"elevators" has 0`},
		{`"x": 116`, `"x": 240`, `"x" is 240: it should be 8-224`},
		{`"top": -32`, `"top": -33`, `"top" is -33`},
		{`"bottom": 169`, `"bottom": 171`, `"bottom" 171: they should be -32-170`},
		{`"bottom": 169`, `"bottom": -32`, `the top first`},
		{`"colour": 5`, `"colour": 1`, `"colour" is 1`},
	} {
		object := strings.Replace(anElevator, tt.old, tt.new, 1)
		if _, _, err := Parse([]byte(object), Level{}); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: error %v, want %q", tt.new, err, tt.want)
		}
	}
}

// TestElevators: a line down every tick and from the bottom to the top again;
// it holds the player up where the last frame showed it, one a bullet touches
// too; and stands still past a dead player, unless a bullet touches them.
func TestElevators(t *testing.T) {
	h := mustNew(t, anElevator).(*elevators)
	w := &fakeWorld{speed: 4}
	h.Start(w)
	s := make([]screen.Sprite, h.Sprites())
	if h.Draw(s); s[0].Y != hiddenY || len(h.Floor()) != 0 {
		t.Error("it's there before play")
	}
	was := 0
	for step := 1; step <= 210; step++ {
		want := -32 + step%202
		h.Frame(w)
		if f := h.Floor(); step == 1 && len(f) != 0 || step > 1 && (len(f) != 1 || f[0].X != 116 || f[0].Y != was) {
			t.Fatalf("step %d: the player stands on %v, want line %d", step, f, was)
		}
		h.Draw(s)
		if s[0].Y != byte(want-1) || s[1].Y != s[0].Y || s[0].X != 116 || s[1].X != 132 || s[0].Pattern != 0xA4 || s[1].Pattern != 0xA8 || s[0].Colour != 5 {
			t.Fatalf("step %d: drawn as %+v, want at line %d", step, s, want)
		}
		was = want
		for range 3 {
			h.Frame(w)
		}
	}
	w.shot = true
	if h.Frame(w); len(h.Floor()) != 1 {
		t.Error("it doesn't hold up a player a bullet touches")
	}
	at := func() byte { h.Draw(s); return s[0].Y }
	w.shot = false
	still := at()
	for range 40 {
		h.DeadFrame(w, Lying)
	}
	if at() != still {
		t.Error("it moves while the player is dead")
	}
	h.Restart(w)
	if at() != still {
		t.Error("the next life moves it")
	}
	w.shot = true
	for range 4 {
		h.DeadFrame(w, Lying)
	}
	if at() == still {
		t.Error("a bullet over the dead player doesn't set it going")
	}
}
