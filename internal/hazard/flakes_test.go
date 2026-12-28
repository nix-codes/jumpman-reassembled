package hazard

import (
	"fmt"
	"strings"
	"testing"

	"jumpman/internal/screen"
)

const someFlakes = `{"kind": "flakes", "count": 1, "frames": 20, "colours": [13, 4], "every": 8}`

func TestFlakesSettings(t *testing.T) {
	for _, tt := range []struct{ old, new, want string }{
		{`"count": 1`, `"count": 5`, `"count" is 5`},
		{`"frames": 20`, `"frames": 0`, `"frames" is 0`},
		{`[13, 4]`, `[13, 1]`, `"colours" has 1`},
		{`"every": 8`, `"every": 0`, `"every" is 0`},
	} {
		if _, _, err := Parse([]byte(strings.Replace(someFlakes, tt.old, tt.new, 1)), Level{}); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: error %v, want %q", tt.new, err, tt.want)
		}
	}
	h := mustNew(t, `{"kind": "flakes"}`).(*flakes)
	if len(h.flakes) != 2 || h.frames != 246 || h.every != 8 || len(h.colours) != 1 {
		t.Errorf("left out, its settings are %+v", h)
	}
}

// TestFlakes: a flake moves every 4th frame, straight across until it's on
// the player's column or line, then straight at them; out at the top, it
// comes in again.
func TestFlakes(t *testing.T) {
	h := mustNew(t, someFlakes).(*flakes)
	w := &fakeWorld{x: byte(clockPixel(50) + 1), y: 99, speed: 8}
	h.Start(w)
	s := make([]screen.Sprite, 1)
	if h.Draw(s); s[0].Y != hiddenY {
		t.Error("it's there before play")
	}
	f := &h.flakes[0]
	step := func() string {
		for range 4 {
			h.Frame(w)
		}
		return fmt.Sprintf("%d,%d", f.clock(), f.line())
	}
	step()
	if f.state != flakeHoming || f.clock() != -38 && f.clock() != 198 || f.y&1 != 0 {
		t.Fatalf("it comes in as %+v", *f)
	}
	for _, tt := range []struct {
		what          string
		x, y, dx, dy  int
		first, second string
	}{
		{"above them, not on their column", 40, 60, 2, 0, "42,60", "44,60"},
		{"on their column, above", 50, 60, 2, 0, "50,62", "50,64"},
		{"on their column, below", 50, 140, 2, 0, "50,138", "50,136"},
		{"on their line, left", 20, 100, 0, 2, "22,100", "24,100"},
		{"on their line, right", 90, 100, 0, 2, "88,100", "86,100"},
	} {
		*f = flake{state: flakeHoming, x: byte(tt.x + flakeOffX), y: byte(tt.y + flakeOffY), dx: int8(tt.dx), dy: int8(tt.dy)}
		if a, b := step(), step(); a != tt.first || b != tt.second {
			t.Errorf("%s: it goes to %s and %s, want %s and %s", tt.what, a, b, tt.first, tt.second)
		}
	}
	*f = flake{state: flakeFliesOff, x: 100, y: flakeTop + 1}
	if step(); f.state != flakeOut {
		t.Error("it isn't out at the top")
	}
	if step(); f.state != flakeHoming {
		t.Error("it doesn't come in again")
	}
	was := *f
	for range 20 {
		h.DeadFrame(w, Lying)
	}
	if *f != was {
		t.Errorf("past a dead player it went from %+v to %+v", was, *f)
	}
}

// TestFlakesFreeze: a flake's touch freezes the player for its frames and
// until their next move, and sends it off; it doesn't kill; and a player
// falling it thaws.
func TestFlakesFreeze(t *testing.T) {
	h := mustNew(t, someFlakes).(*flakes)
	w := &fakeWorld{x: 100, y: 100, speed: 4, shown: -1}
	touch := func() {
		h.flakes[0] = flake{state: flakeHoming, x: byte(int(w.x-8)*2/3 - 3 + flakeOffX), y: w.y - 3 + flakeOffY}
	}
	h.Start(w)
	touch()
	h.Frame(w)
	if !h.Frozen() || h.flakes[0].state != flakeFliesOff || w.shown != 13 || h.Touches(0, 0) {
		t.Fatalf("touched: frozen %v, colour %d, the flake %+v", h.Frozen(), w.shown, h.flakes[0])
	}
	w.sounds = nil
	h.flakes[0] = flake{}
	w.x = 250 // out of its way
	for range 18 {
		h.Frame(w)
	}
	w.still = true
	for range 5 {
		if h.Frame(w); !h.Frozen() {
			t.Fatal("thawed before the player's move")
		}
	}
	w.still = false
	if h.Frame(w); h.Frozen() || w.shown != -1 {
		t.Errorf("after its time: frozen %v, colour %d", h.Frozen(), w.shown)
	}

	w.x = 100
	touch()
	h.Frame(w)
	w.falling = true
	if h.Frame(w); h.Frozen() {
		t.Error("touched falling, still frozen")
	}
	w.falling, w.shot = false, true
	touch()
	if h.Frame(w); h.Frozen() || h.flakes[0].state != flakeFliesOff {
		t.Error("frozen though a bullet hit them")
	}
}
