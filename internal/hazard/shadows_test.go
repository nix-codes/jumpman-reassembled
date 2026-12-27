package hazard

import (
	"strings"
	"testing"

	"jumpman/internal/screen"
)

func TestShadowsSettings(t *testing.T) {
	const some = `{"kind": "shadows", "count": 2, "colour": 7}`
	for _, tt := range []struct{ old, new, want string }{
		{`"count": 2`, `"count": 5`, `"count" is 5`},
		{`"colour": 7`, `"colour": 1`, `"colour" is 1`},
	} {
		if _, _, err := Parse([]byte(strings.Replace(some, tt.old, tt.new, 1)), Level{}); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: error %v, want %q", tt.new, err, tt.want)
		}
	}
	if h := mustNew(t, `{"kind": "shadows"}`).(*shadows); len(h.shadows) != 3 || h.colour != 14 {
		t.Errorf("left out, its settings are %+v", h)
	}
}

// TestShadows: a bomb lets out a shadow, which goes the player's way from
// where their life began, with their pictures; it doesn't wait for one who
// stands still, and kills them; it stands still through the fall, and is gone
// once they're dead, the next life's trail a new one.
func TestShadows(t *testing.T) {
	h := mustNew(t, `{"kind": "shadows", "count": 2}`).(*shadows)
	w := &fakeWorld{x: 40, y: 100, speed: 1}
	at := func(i int) [3]int {
		s := make([]screen.Sprite, 2)
		if h.Draw(s); s[i].Y == hiddenY {
			return [3]int{}
		}
		return [3]int{int(s[i].X), int(s[i].Y), int(s[i].Pattern-shadowPattern)/4 + 1}
	}
	h.Start(w)
	step := func() {
		h.Frame(w)
		h.Tick(w)
	}
	walk := func(n int) {
		for range n {
			w.x += 3
			w.picture = 8 + int(w.x/3)%4
			step()
		}
	}
	step()
	walk(20)
	if at(0) != [3]int{} {
		t.Fatal("a shadow's out before a bomb is taken")
	}
	h.BombTaken(w, 0, 0)
	first := at(0)
	walk(1)
	if first = at(0); first[1] != 100 || first[2] != 1 || first[0] < 38 || first[0] > 41 {
		t.Fatalf("the shadow comes out as %v, want where the player started", first)
	}
	walk(5)
	if got := at(0); got[0] != first[0]+15 || got[2] < 8 {
		t.Errorf("5 steps on, it's at %v, want 15 pixels on from %v, walking", got, first)
	}
	h.BombTaken(w, 0, 0)
	walk(1)
	if at(1) != first {
		t.Errorf("the second comes out at %v, want %v", at(1), first)
	}
	h.BombTaken(w, 0, 0) // a third there isn't
	walk(1)

	there := h.trail[h.head]
	n := 0
	for ; h.shadows[0].at != there; n++ {
		if n == 30 {
			t.Fatal("standing still, the player isn't caught up with")
		}
		step()
	}
	if n < 15 {
		t.Errorf("it has caught up after %d ticks, want about 20", n)
	}
	w.x, w.y = w.x+6, w.y+6 // fakeWorld's player is a point: into its body
	if h.Frame(w); !h.Touches(0, 0) {
		t.Error("it doesn't kill the player")
	}
	w.falling = true
	was := at(0)
	for range 10 {
		step()
	}
	if at(0) != was {
		t.Errorf("it moves from %v to %v while the player falls", was, at(0))
	}
	w.falling, w.x = false, 200
	h.DeadFrame(w, Lying)
	if at(0) != [3]int{} || at(1) != [3]int{} {
		t.Error("they're there though the player is dead")
	}
	h.Restart(w)
	walk(3)
	h.BombTaken(w, 0, 0)
	walk(1)
	if got := at(0); got[0] < 200 {
		t.Errorf("in the next life one comes out at %v, want where that began", got)
	}
}
