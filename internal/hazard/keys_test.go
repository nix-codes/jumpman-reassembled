package hazard

import (
	"strings"
	"testing"

	"jumpman/internal/screen"
)

const aKey = `{"kind": "keys", "after": 2, "caught_colour": 11, "keys": [{"x": 74, "y": 94, "colour": 13, "path": "a"}],
	"paths": {"a": [[0, 1, 2], [2, 0, 1], [-2, -2, 1], {"go": "a"}]}}`

func TestKeySettings(t *testing.T) {
	for _, tt := range []struct{ old, new, want string }{
		{`"after": 2`, `"after": 0`, `"after" is 0: it should be 1-255`},
		{`"caught_colour": 11`, `"caught_colour": 1`, `"caught_colour" is 1: it should be 2-15`},
		{`[{"x": 74, "y": 94, "colour": 13, "path": "a"}]`, `[]`, `"keys" has 0`},
		{`"colour": 13`, `"colour": 1`, `key 1: "colour" is 1`},
	} {
		object := strings.Replace(aKey, tt.old, tt.new, 1)
		if _, _, err := Parse([]byte(object), Level{}); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: error %v, want %q", tt.new, err, tt.want)
		}
	}
}

// TestKeys: a key goes round, there before play, kills until enough bombs are
// taken, and then, in its other colour, opens the second screen; it stands still
// past a dead player.
func TestKeys(t *testing.T) {
	h := mustNew(t, aKey)
	k := h.(*keys)
	s := make([]screen.Sprite, k.Sprites())
	look := func() screen.Sprite { k.Draw(s); return s[0] }
	w := &fakeWorld{speed: 4}
	k.Start(w)
	if got := look(); got != (screen.Sprite{X: 74, Y: 93, Pattern: keyPattern, Colour: 13}) {
		t.Errorf("before play it's %+v", got)
	}
	touch := func() { w.x, w.y = look().X, look().Y+1 }
	step := func() {
		for range 4 {
			k.Frame(w)
		}
		k.Tick(w)
	}
	step()
	if got := look(); got.X != 74 || got.Y != 94 {
		t.Errorf("a step on it's at %+v", got)
	}
	k.BombTaken(w, 0, 0)
	touch()
	k.Frame(w)
	if !k.Touches(0, 0) || k.Opened() {
		t.Error("after a bomb of 2 its touch doesn't kill, or opens")
	}
	k.Tick(w)
	w.x, w.y = 0, 0
	still := look()
	for range 40 {
		k.DeadFrame(w, Lying)
	}
	if look() != still {
		t.Error("it moves while the player is dead")
	}
	k.Restart(w)
	k.BombTaken(w, 0, 0)
	if look().Colour != 11 || k.Opened() || k.OpensAfter() != 2 {
		t.Error("after 2 bombs it isn't gold, or is open already")
	}
	touch()
	if k.Frame(w); !k.Opened() || k.Touches(0, 0) {
		t.Error("its touch then doesn't open the second screen, or kills")
	}
	if k.Start(w); k.Opened() || look().Colour != 13 {
		t.Error("the next player's is caught already")
	}
}

// TestFines: 400 points taken are 144 when the score's last 256 have as many,
// as in JM; other bombs take none.
func TestFines(t *testing.T) {
	lv := rungLevel()
	for _, c := range []struct{ json, want string }{
		{`{"kind": "fines", "points": 400, "bombs": []}`, `"bombs" is empty`},
		{`{"kind": "fines", "bombs": [{"x": 14, "y": 76}]}`, `"points" is 0: it should be 1-9999`},
		{`{"kind": "fines", "points": 400, "bombs": [{"x": 1, "y": 2}]}`, `there's no bomb at x 1, y 2`},
	} {
		if _, _, err := Parse([]byte(c.json), lv); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", c.json, err, c.want)
		}
	}
	const aFine = `{"kind": "fines", "points": 400, "bombs": [{"x": 14, "y": 76}]}`
	if _, _, err := Parse([]byte(aFine), Level{}); err == nil {
		t.Error("fines on a map: not refused")
	}
	c, n, err := Parse([]byte(aFine), lv)
	if err != nil || n != 0 {
		t.Fatalf("%v, %d sprites", err, n)
	}
	h, _ := c.New(lv)
	for score, want := range map[int]int{500: 356, 1300: 900, 1400: 1000, 1500: 1356} {
		w := &fakeWorld{score: score}
		h.(BombTaker).BombTaken(w, lv.Bombs[1].Row, lv.Bombs[1].Col)
		if w.score != score {
			t.Errorf("another bomb takes %d", score-w.score)
		}
		if h.(BombTaker).BombTaken(w, lv.Bombs[0].Row, lv.Bombs[0].Col); w.score != want {
			t.Errorf("%d becomes %d, want %d", score, w.score, want)
		}
	}
}
