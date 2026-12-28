package hazard

import (
	"slices"
	"strings"
	"testing"

	"jumpman/internal/pixel"
)

const guardsJSON = `{"kind": "guards", "right": "r", "left": "l", "guards": [{"x": 74, "y": 12}, {"x": 74, "y": 160}]}`

func guardsLevel() Level {
	art := func(name string) *pixel.Shape {
		return &pixel.Shape{Name: name, Rows: slices.Repeat([][]byte{slices.Repeat([]byte{13}, 6)}, 9)}
	}
	return Level{Pixels: &pixel.Level{Shapes: []*pixel.Shape{art("r"), art("l"), {Name: "red", Rows: [][]byte{{8}}}}}}
}

func TestGuardsSettings(t *testing.T) {
	for _, tt := range []struct{ old, new, want string }{
		{`"right": "r"`, `"right": "no"`, `"right" is "no": the level has no such shape`},
		{`"left": "l"`, `"left": "red"`, `has colour 8`},
		{`{"x": 74, "y": 12}, {"x": 74, "y": 160}`, ``, `"guards" has 0`},
		{`"y": 160`, `"y": 170`, `guard 2 at x 74, y 170 goes outside`},
		{`{"x": 74, "y": 12}`, `{"x": 75, "y": 12}`, `guard 1's "x" is 75`},
	} {
		s := strings.Replace(guardsJSON, tt.old, tt.new, 1)
		if _, _, err := Parse([]byte(s), guardsLevel()); s == guardsJSON || err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: error %v, want %q", tt.new, err, tt.want)
		}
	}
	if _, _, err := Parse([]byte(guardsJSON), Level{}); err == nil || !strings.Contains(err.Error(), "needs shapes") {
		t.Errorf("on a level of tiles: error %v", err)
	}
}

// TestGuards: the guards turn to face the player, kill on touch, and are behind
// the playfield but while the player appears after a death.
func TestGuards(t *testing.T) {
	c, _, err := Parse([]byte(guardsJSON), guardsLevel())
	if err != nil {
		t.Fatal(err)
	}
	h, err := c.New(guardsLevel())
	if err != nil {
		t.Fatal(err)
	}
	g := h.(*guards)
	w := &fakeWorld{x: 150, y: 100, speed: 1}
	g.Start(w)
	g.Frame(w)
	if g.shown != 0 || !w.behind || len(w.drawn) != 2 {
		t.Fatalf("they start on side %d, behind %v, with %d drawings: want 0, true, 2", g.shown, w.behind, len(w.drawn))
	}
	w.x = 40
	g.Frame(w)
	if g.shown != 1 || g.Touches(0, 0) {
		t.Errorf("the player on their left: side %d, touched %v", g.shown, g.Touches(0, 0))
	}
	w.x, w.y = 76, 163
	g.Frame(w)
	if !g.Touches(0, 0) {
		t.Error("the second guard doesn't kill")
	}
	g.Restart(w)
	if g.Touches(0, 0) {
		t.Error("still touched in the next life")
	}
	g.DeadFrame(w, Appearing)
	if w.behind {
		t.Error("behind the playfield while the player appears")
	}
	if g.DeadFrame(w, Alive); !w.behind {
		t.Error("before the playfield in play")
	}
}
