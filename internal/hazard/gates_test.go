package hazard

import (
	"slices"
	"strings"
	"testing"

	"jumpman/internal/pixel"
)

const gatesJSON = `{"kind": "gates", "shape": "bar",
	"gates": [{"x": 110, "y": 20, "open": 4, "shut": 8, "from": 8, "goes": "open"},
	          {"x": 140, "y": 20, "open": 4, "shut": 8, "from": 4, "goes": "shut", "swings": true},
	          {"x": 140, "y": 100, "open": 4, "shut": 8, "from": 8, "guards": true}],
	"guard": {"left": 80, "right": 168, "y": 100},
	"bombs": [{"shape": "own", "x": 122, "y": 40, "shuts": [1]}, {"shape": "own", "x": 122, "y": 80, "seen": true}],
	"actions": [{"bomb": {"x": 14, "y": 6}, "fades": true}, {"bomb": {"x": 200, "y": 6}, "opens": [1]}]}`

func gatesLevel() Level {
	return Level{Pixels: &pixel.Level{
		Shapes: []*pixel.Shape{{Name: "bar", Rows: [][]byte{slices.Repeat([]byte{13}, 6)}}, {Name: "own", Rows: [][]byte{slices.Repeat([]byte{10}, 6)}},
			{Name: "red", Rows: [][]byte{{8}}}, {Name: "tall", Rows: [][]byte{{13}, {13}}}},
		Bombs: []pixel.Bomb{{X: 14, Y: 6}, {X: 200, Y: 6}},
	}, Bombs: []Cell{{Row: 0, Col: 1}, {Row: 0, Col: 25}}}
}

func TestGatesSettings(t *testing.T) {
	lv := gatesLevel()
	for _, c := range []struct{ old, new, want string }{
		{`"shape": "bar"`, `"shape": "no"`, `"shape" is "no": the level has no such shape`},
		{`"shape": "bar"`, `"shape": "red"`, `has colour 8`},
		{`"shape": "bar"`, `"shape": "tall"`, `is 2 lines high`},
		{`"open": 4`, `"open": 8`, `gate 1 is 8 lines "open" and 8 "shut"`},
		{`"from": 8`, `"from": 9`, `gate 1 is 9 lines "from" the start: it should be 4-8`},
		{`"goes": "open"`, `"goes": "up"`, `gate 1's "goes" is "up"`},
		{`"x": 110`, `"x": 251`, `gate 1 at x 251, y 20 goes outside`},
		{`"guard": {"left": 80, "right": 168, "y": 100},`, ``, `gate 3 guards, but "guard" is missing`},
		{`"shuts": [1]`, `"shuts": [4]`, `bomb 1 moves gate 4: there are 3`},
		{`"opens": [1]`, `"opens": [0]`, `action 2 moves gate 0`},
		{`"bomb": {"x": 14`, `"bomb": {"x": 15`, `action 1: there's no bomb at x 15, y 6`},
		{`"bomb": {"x": 14`, `"bomb": {"x": 200`, `action 2: the bomb at x 200, y 6 has one already`},
		{`"bombs": [{"shape": "own"`, `"points": 50, "bombs": [{"shape": "own"`, `"points" is 50`},
	} {
		s := strings.Replace(gatesJSON, c.old, c.new, 1)
		if _, _, err := Parse([]byte(s), lv); s == gatesJSON || err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", c.new, err, c.want)
		}
	}
	if _, _, err := Parse([]byte(gatesJSON), Level{}); err == nil || !strings.Contains(err.Error(), "a level drawn in pixels") {
		t.Errorf("on a map: %v, want refused", err)
	}
	if _, n, err := Parse([]byte(gatesJSON), lv); err != nil || n != 4 {
		t.Errorf("%v, %d sprites, want 4", err, n)
	}
}

type gatesPlay struct {
	*gates
	w *fakeWorld
	t *testing.T
}

func playGates(t *testing.T) gatesPlay {
	t.Helper()
	c, _, err := Parse([]byte(gatesJSON), gatesLevel())
	if err != nil {
		t.Fatal(err)
	}
	h, err := c.New(gatesLevel())
	if err != nil {
		t.Fatal(err)
	}
	p := gatesPlay{h.(*gates), &fakeWorld{x: 10, y: 60, speed: 4}, t}
	p.Start(p.w)
	return p
}

func (p gatesPlay) frames(n int) {
	for range n {
		p.Frame(p.w)
		p.LateFrame(p.w)
	}
}

func (p gatesPlay) long(want ...int) {
	p.t.Helper()
	var got []int
	for _, g := range p.g {
		got = append(got, g.long)
	}
	if !slices.Equal(got, want) {
		p.t.Errorf("the gates are %v lines long, want %v", got, want)
	}
}

// TestGates: a line every 4 frames at speed 4; one swings, one guards; a
// death stops them but where one touches the player.
func TestGates(t *testing.T) {
	p := playGates(t)
	p.frames(4)
	was := p.g[0].long
	p.frames(4)
	if p.g[0].long != was-1 {
		t.Errorf("4 frames took gate 1 from %d to %d lines", was, p.g[0].long)
	}
	p.frames(3 * 4)
	p.long(4, p.g[1].long, 4) // nobody near: the guard opens
	p.frames(6 * 4)
	if p.g[1].long >= 8 {
		t.Error("the one that swings stays shut")
	}
	p.w.x, p.w.y = 90, 110
	if p.frames(1); p.g[2].goes != gateShuts {
		t.Error("the player near: the guard doesn't shut")
	}
	p.shade = 0
	p.fading = true
	if p.frames(1); p.g[2].goes != gateOpens {
		t.Error("the player near but out of sight: the guard doesn't open")
	}

	// A touch, a death, and the next life.
	p = playGates(t)
	p.frames(1)
	p.w.x, p.w.y = 112, 22
	if p.Frame(p.w); !p.Touches(0, 0) {
		t.Fatal("no touch")
	}
	p.w.x, p.w.y = 10, 60
	p.Tick(p.w)
	if p.Touches(0, 0) {
		t.Error("the touch stays after a tick")
	}
	was = p.g[0].long
	for f := range 40 {
		p.DeadFrame(p.w, []DeadPhase{Lying, Appearing}[f/20])
	}
	if p.g[0].long != was {
		t.Errorf("in a death gate 1 went from %d to %d lines", was, p.g[0].long)
	}
	p.w.x, p.w.y = 112, 22
	for range 8 {
		p.DeadFrame(p.w, Appearing)
	}
	if p.g[0].long != was-2 {
		t.Errorf("touching the player as they appear gate 1 went from %d to %d lines in 8 frames, want 2 fewer", was, p.g[0].long)
	}
	p.Restart(p.w)
	for range 20 {
		p.DeadFrame(p.w, Ended)
	}
	if p.g[0].long != was-2 {
		t.Errorf("the level's end, them touching, or the next life moves gate 1: %d lines, want %d", p.g[0].long, was-2)
	}
}

// TestGatesBombs: its own bombs, their "500", and what bombs do.
func TestGatesBombs(t *testing.T) {
	p := playGates(t)
	p.frames(30)
	p.long(4, p.g[1].long, 4)
	p.w.x, p.w.y = 124, 40
	p.w.falling = true
	if p.frames(1); p.bombs[0].taken {
		t.Error("a falling player takes a bomb")
	}
	p.w.falling = false
	p.frames(1)
	if !p.bombs[0].taken || p.w.defused != 1 || p.w.score != 400 || p.g[0].goes != gateShuts {
		t.Errorf("taken: %+v, %d bombs, %d points besides the bomb's, gate 1 %v", p.bombs[0], p.w.defused, p.w.score, p.g[0].goes)
	}
	if d := p.w.drawn[len(p.w.drawn)-1]; !d.erase && !slices.Contains(p.w.drawn, drawnShape{name: "own", x: 122, y: 40, erase: true}) {
		t.Error("the bomb isn't erased")
	}
	y := p.prize.y
	p.w.x = 10
	was := p.g[0].long
	p.frames(4)
	if p.g[0].long != was+1 {
		t.Errorf("4 frames took gate 1, shutting, from %d to %d lines", was, p.g[0].long)
	}
	if p.frames(91); !p.prize.on {
		t.Error("the 500 goes before 96 frames")
	}
	if p.frames(1); p.prize.on || p.left.on {
		t.Error("the 500 is there after 96 frames")
	}
	p.frames(20)
	if p.g[0].long != 8 {
		t.Errorf("gate 1 is %d lines, not shut", p.g[0].long)
	}

	// Two soon after each other: the first 500 stays.
	p = playGates(t)
	p.frames(5)
	p.w.x, p.w.y = 124, 40
	p.frames(10)
	p.w.y = 80
	p.frames(1)
	p.w.x = 10
	if p.frames(300); p.prize.on || !p.left.on || p.left.y != y {
		t.Errorf("after two the 500s are %+v and %+v; want the first left at %d", p.prize, p.left, y)
	}

	// The fading: 15 ticks, until a bomb without it, one of the hazard's
	// with "seen", or a fall.
	for name, end := range map[string]func(gatesPlay){
		"a bomb": func(p gatesPlay) { p.BombTaken(p.w, 0, 25) },
		"seen":   func(p gatesPlay) { p.w.x, p.w.y = 124, 80 },
		"a fall": func(p gatesPlay) { p.w.falling = true },
	} {
		p = playGates(t)
		p.frames(5)
		p.BombTaken(p.w, 0, 1)
		if p.w.shown != -1 {
			t.Errorf("%s: shown as %d at first", name, p.w.shown)
		}
		if p.frames(14 * 4); p.shade != 1 || p.w.shown != 1 {
			t.Errorf("%s: %d bright after 14 ticks, shown as %d; want 1", name, p.shade, p.w.shown)
		}
		if p.frames(40); p.w.shown != 0 {
			t.Errorf("%s: shown as %d at last, want 0", name, p.w.shown)
		}
		end(p)
		if p.frames(1); p.w.shown != -1 || p.shade != gateShade {
			t.Errorf("after %s: shown as %d, %d bright", name, p.w.shown, p.shade)
		}
	}
}
