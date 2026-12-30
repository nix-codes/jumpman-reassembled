package game

import (
	"hash/fnv"
	"testing"

	"jumpman/internal/cartridge"
	"jumpman/internal/input"
	"jumpman/internal/screen"
)

// picture is a sum of what the screen shows.
func (m menuGame) picture() uint32 {
	pix := make([]byte, screen.Width*screen.Height*4)
	m.Game.Screen.Render(pix)
	h := fnv.New32a()
	h.Write(pix)
	return h.Sum32()
}

const (
	titleTops  = 3001 // the high scores come on the screen, as in Jumpman
	titleRound = 3368 // and the title starts again: 3367 there in the first round, 3368 in the later
)

// TestTitleRound: the title goes on to the high scores and starts again, on
// Jumpman's frames, each round as the first, picture for picture; a press ends it
// in the second round too, in the high scores as well.
func TestTitleRound(t *testing.T) {
	m := startMenuGame(t, faithful(t))
	defer m.Stop()
	var first []uint32
	for n := range titleRound {
		m.run(1)
		first = append(first, m.picture())
		if tops := n >= titleTops && n < titleRound-1; m.inTops() != tops {
			t.Fatalf("frame %d: high scores %v", n, !tops)
		}
	}
	for n := range titleRound + 200 {
		m.run(1)
		if m.picture() != first[n%titleRound] {
			t.Fatalf("frame %d of the second round isn't as the first's", n)
		}
	}
	m.run(titleTops)
	if !m.inTops() {
		t.Fatal("no high scores in the third round")
	}
	m.press(func(c *input.Controller) { c.FireLeft = true })
	if !m.inMenu() {
		t.Error("fire doesn't go from the high scores to the menu")
	}
}

// still is the frames from now until the title starts, seen by its count
// stopping.
func (m menuGame) still() int {
	m.t.Helper()
	for n := 1; n < 10000; n++ {
		m.run(1)
		if m.Game.stillOff {
			return n
		}
	}
	m.t.Fatal("no title")
	return 0
}

// TestIdleTitle: with the joystick still the title comes back, in the menu, in
// play and as initials are entered, when it does in Jumpman (measured there:
// 7,937-8,192 frames after the joystick, or after the menu has come by itself,
// 6,657-6,912 after SELECT and 6,401-6,656 after START). Fire and digits don't keep it away. It's
// the title of the start, and the menu follows it.
func TestIdleTitle(t *testing.T) {
	fresh := startMenuGame(t, faithful(t))
	defer fresh.Stop()
	var want []uint32
	for range 2100 { // into the demo level
		fresh.run(1)
		want = append(want, fresh.picture())
	}
	right := func(c *input.Controller) { c.Right = true }
	fire := func(c *input.Controller) { c.FireLeft = true }
	menu := func(t *testing.T) menuGame {
		m := startMenuGame(t, faithful(t))
		m.run(30)
		m.press(fire)
		return m
	}
	for _, tt := range []struct {
		name     string
		start    func(t *testing.T) menuGame
		min, max int
	}{
		{"menu", menu, 6656, 6912},
		{"menu, up", func(t *testing.T) menuGame {
			m := menu(t)
			m.press(func(c *input.Controller) { c.Up = true })
			return m
		}, 7937, 8192},
		{"players", func(t *testing.T) menuGame { m := menu(t); m.key(1); return m }, 6400, 6656},
		{"play", func(t *testing.T) menuGame { // some 750 frames after its START
			return faithfulGame(t, 1, 1)
		}, 6401 - 800, 6656},
		{"play, moved, then fire and a speed", func(t *testing.T) menuGame {
			m := faithfulGame(t, 1, 1)
			m.Game.InfiniteLives = true // or the menu comes first
			m.run(1000)
			m.press(right)
			m.press(fire)
			m.key(5)
			return m
		}, 7937 - 50, 8192},
		{"play, #", func(t *testing.T) menuGame {
			m := faithfulGame(t, 1, 1)
			m.press(func(c *input.Controller) { c.Keys[input.KeyHash] = true })
			return m
		}, 6656 - 20, 6912},
		{"menu after a game", func(t *testing.T) menuGame {
			m := toTops(t, 1, false, 0, 0)
			m.until("menu", m.inMenu)
			return m
		}, 7937, 8192},
		{"initials", func(t *testing.T) menuGame {
			m := toTops(t, 1, false, 14025, 5000)
			m.press(func(c *input.Controller) { c.Up = true })
			m.Game.SaveTops = func(*cartridge.HighScores) { t.Error("saved") }
			return m
		}, 7937, 8192},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			m := tt.start(t)
			defer m.Stop()
			if n := m.still(); n < tt.min || n > tt.max {
				t.Errorf("the title comes after %d frames, want %d-%d", n, tt.min, tt.max)
			}
			for n := range want {
				m.run(1)
				if m.picture() != want[n] {
					t.Fatalf("frame %d isn't as after the start", n)
				}
			}
			m.press(fire)
			if !m.inMenu() {
				t.Error("fire doesn't go to the menu")
			}
			if n := m.still(); n > stillFrames {
				t.Errorf("the title comes again after %d frames", n)
			}
		})
	}
}

// TestIdlePause: a paused game stays, and goes on counting after it.
func TestIdlePause(t *testing.T) {
	m := faithfulGame(t, 1, 1)
	defer m.Stop()
	m.key(0)
	still := m.Game.still
	m.run(2 * stillFrames)
	if !m.Game.stillOff || m.Game.still != still || m.Game.Level != 1 {
		t.Fatal("the paused game is gone")
	}
	m.key(9)
	if m.Game.stillOff || m.Game.still <= still || m.Game.still > still+30 {
		t.Errorf("after the pause the count is %d, before it %d", m.Game.still, still)
	}
	m.key(0)
	m.press(func(c *input.Controller) { c.Keys[input.KeyHash] = true })
	if m.Game.stillOff {
		t.Error("# in a pause stops the count for good")
	}
}

// TestPauseKey: the Pause key pauses and resumes, waits for the walk-in's end,
// and does nothing outside a turn.
func TestPauseKey(t *testing.T) {
	m := faithfulGame(t, 1, 1)
	defer m.Stop()
	paused := func(want bool, when string) {
		t.Helper()
		m.run(20)
		if m.Game.stillOff != want {
			t.Fatalf("%s: paused is %v", when, m.Game.stillOff)
		}
	}
	m.Game.PauseKey()
	paused(true, "Pause")
	m.Game.PauseKey()
	paused(false, "Pause again")
	m.key(0)
	paused(true, "0")
	m.Game.PauseKey()
	paused(false, "Pause after 0")
	m.Game.PauseKey()
	paused(true, "Pause")
	m.key(0)
	paused(true, "Pause, then 0")
	m.key(8)
	paused(false, "8 after Pause")

	m.Game.PauseKey()
	paused(true, "Pause")
	m.press(func(c *input.Controller) { c.Keys[input.KeyHash] = true })
	m.Game.PauseKey()
	paused(false, "Pause in the menu")
	m.key(1)
	m.key(1)
	m.until("the level", func() bool { return m.Game.inTurn })
	if m.Game.pauseAsked {
		t.Error("Pause in the menu pauses the game")
	}
	m.Game.PauseKey()
	m.until("the pause", func() bool { return m.Game.stillOff })
	if !m.Game.panelShown {
		t.Error("paused before the turn")
	}
	m.Game.PauseKey()
	paused(false, "Pause again")
}

// TestTitleHash: # in the title gives the player the joystick back.
func TestTitleHash(t *testing.T) {
	m := startMenuGame(t, faithful(t))
	defer m.Stop()
	m.run(600) // he's on the title
	if m.Game.forced == nil {
		t.Fatal("the title doesn't move him")
	}
	m.press(func(c *input.Controller) { c.Keys[input.KeyHash] = true })
	if !m.inMenu() || m.Game.forced != nil || m.Game.Screen.SpritesBehind || m.Game.stillOff {
		t.Error("the menu after # still has the title's player")
	}
}

// TestOnlyFaithfulIdles: no other included cartridge goes back to its title, or
// has one that starts again.
func TestOnlyFaithfulIdles(t *testing.T) {
	for _, c := range append(cartridge.Included(), cartridge.JumpmanJunior) {
		again := len(c.TitleScreen) > 0 && c.TitleScreen[len(c.TitleScreen)-1].Again
		if is := c.Title == "JM LEVELS FAITHFUL"; c.IdleTitle != is || again != is || c.TitleScreen.HasTops() != is {
			t.Errorf("%s: idle %v, again %v", c.Title, c.IdleTitle, again)
		}
	}
}
