package main

import (
	"strings"
	"testing"

	"jumpman/internal/cartridge"
	"jumpman/internal/game"
	"jumpman/internal/hazard"
	"jumpman/internal/screen"
)

func TestOverlayKeys(t *testing.T) {
	var o overlay
	orig := cartridge.JumpmanJunior
	o.show(12, orig)
	if got := o.press(keyRight); got != 0 || o.level != 1 {
		t.Fatalf("right from 12: level %d, goTo %d", o.level, got)
	}
	o.press(keyLeft)
	o.press(keyLeft)
	if o.level != 11 {
		t.Fatalf("left twice from 1: level %d, want 11", o.level)
	}
	if got := o.press(keyOK); got != 11 || o.open {
		t.Fatalf("OK on the level: goTo %d, open %v", got, o.open)
	}

	o.show(3, orig)
	o.press(keyDown)
	o.press(keyDown)
	o.press(keyLeft) // only changes the level on its own line
	if got := o.press(keyOK); got != 0 || o.open || o.level != 3 {
		t.Fatalf("OK on resume: goTo %d, open %v, level %d", got, o.open, o.level)
	}

	o.press(keyUp) // closed: only the item moves
	o.show(3, orig)
	o.press(keyDown)
	for _, on := range []bool{true, false, true} {
		if got := o.press(keyOK); got != 0 || !o.open || o.infinite != on {
			t.Fatalf("OK on infinite lives: goTo %d, open %v, on %v, want %v", got, o.open, o.infinite, on)
		}
	}

	o.show(0, orig)
	if !o.infinite {
		t.Fatal("infinite lives forgotten as the menu opens again")
	}
	if o.level != 1 {
		t.Fatalf("shown on the title (level 0): level %d, want 1", o.level)
	}
	o.press(keyClose)
	if o.open {
		t.Fatal("still open after close")
	}

	// A cartridge of 2 levels: the level wraps at 2.
	two := &cartridge.Cartridge{Levels: orig.Levels[:2]}
	o.show(2, two)
	if o.press(keyRight); o.level != 1 {
		t.Fatalf("right from 2 of 2: level %d", o.level)
	}
	if o.press(keyLeft); o.level != 2 {
		t.Fatalf("left from 1 of 2: level %d", o.level)
	}
}

func TestLevelText(t *testing.T) {
	for n, want := range map[byte]string{1: " 1", 12: "12", 25: "25", 99: "99"} {
		if got := levelText(n); got != want {
			t.Errorf("levelText(%d) = %q, want %q", n, got, want)
		}
	}
}

// TestGameErrorOpensMenu: a cartridge whose hazard panics stops the
// game, and the cartridge menu opens and says why, rather than the
// program ending.
func TestGameErrorOpensMenu(t *testing.T) {
	c, _, err := hazard.Parse([]byte(`{"kind": "test-panic"}`), hazard.Level{})
	if err != nil {
		t.Fatal(err)
	}
	l := cartridge.Level{Level: cartridge.JumpmanJunior.Levels[0].Level, Hazards: []hazard.Config{c}}
	l.Bullets = 0
	cart := &cartridge.Cartridge{Title: "BROKEN", Levels: []cartridge.Level{l}}
	m := newMachine()
	m.pick.carts = []*cartridge.Cartridge{cart}
	m.levelPlay = &game.LevelPlay{Level: 1, Speed: 1, Lives: 1}
	if err := m.start(cart); err != nil {
		t.Fatal(err)
	}
	for i := 0; !m.picking; i++ {
		if i == 2000 {
			t.Fatal("still playing after 2000 frames: the hazard never panicked?")
		}
		m.play(nil)
	}
	if m.game != nil || !strings.Contains(m.pick.problem, "a test hazard's tick") {
		t.Fatalf("game %v, problem %q: want no game, and the panic's message", m.game, m.pick.problem)
	}
	lines := problemLines(m.pick.problem)
	if got := strings.Join(lines, " "); got != "THE GAME STOPPED: A TEST HAZARD'S TICK" {
		t.Fatalf("menu shows %q", lines)
	}
	long := "the game stopped: runtime error: index out of range [5] with length 3\nstack"
	want := []string{"THE GAME STOPPED: RUNTIME ERROR:", "INDEX OUT OF RANGE [5] WITH", "LENGTH 3"}
	if got := problemLines(long); strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("problemLines = %q, want %q", got, want)
	}
	if m.pick.press(keyOK) != cart || m.pick.problem != "" {
		t.Fatalf("picking a cartridge kept the problem %q", m.pick.problem)
	}
}

// panicky is a hazard that panics on its first tick.
type panicky struct{}

func init() {
	hazard.Register(hazard.Kind{Name: "test-panic", New: func([]byte, hazard.Level) (hazard.Hazard, error) {
		return panicky{}, nil
	}})
}

func (panicky) Sprites() int           { return 0 }
func (panicky) Start(hazard.World)     {}
func (panicky) Tick(hazard.World)      { panic("a test hazard's tick") }
func (panicky) Draw([]screen.Sprite)   {}
func (panicky) Touches(x, y byte) bool { return false }
