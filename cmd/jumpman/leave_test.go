package main

import (
	"testing"

	"jumpman/internal/cartridge"
	"jumpman/internal/game"
	"jumpman/internal/input"
)

// While a game is on, Escape, * and # ask before they end it, wherever it is,
// and the game goes on as it was unless the answer is to leave.
func TestLeaveAsks(t *testing.T) {
	var faithful *cartridge.Cartridge
	for _, c := range cartridge.Included() {
		if c.Menu != nil {
			faithful = c
		}
	}
	if faithful == nil {
		t.Fatal("no cartridge with a menu")
	}
	for _, cart := range []*cartridge.Cartridge{nil, faithful} {
		for _, at := range []int{10, 500} { // the level's opening, and play
			for _, to := range []ending{toCartridges, toMenu, toStart} {
				m := newMachine()
				if err := m.start(cart); err != nil {
					t.Fatal(err)
				}
				g := m.game.Game
				var held input.Controller
				frames := func(n int) {
					t.Helper()
					for range n {
						if err := m.frame(func() input.Controller { return m.withoutEnd(held) }); err != nil {
							t.Fatal(err)
						}
					}
				}
				frames(100)
				if g.InGame() || m.pressEnd(toMenu) || m.pressEnd(toStart) || m.leave.open {
					t.Fatal("asks at the title")
				}
				m.game.PlayAgain()
				frames(at)
				p := g.Players.Cur()
				p.Lives, p.Score = 2, 700

				// Not to leave: OK on KEEP PLAYING, or Escape on either.
				for _, keys := range [][]menuKey{{keyOK}, {keyClose}, {keyDown, keyClose}, {keyDown, keyUp, keyOK}} {
					if !m.pressEnd(to) || !m.leave.open || m.leave.yes || !m.muted.Load() {
						t.Fatalf("to %d at %d: doesn't ask", to, at)
					}
					for _, k := range keys {
						m.answerLeave(k)
					}
					held.Keys[input.KeyStar], held.Keys[input.KeyHash] = true, true // still down
					frames(5)
					held = input.Controller{}
					if m.picking || m.leave.open || m.muted.Load() || !g.InGame() || p.Lives != 2 || p.Score < 700 {
						t.Fatalf("to %d at %d: %v ended the game", to, at, keys)
					}
				}

				m.pressEnd(to)
				m.answerLeave(keyDown)
				m.answerLeave(keyOK)
				if to == toCartridges {
					if !m.picking || m.game != nil || m.leave.open {
						t.Fatal("Escape doesn't open the cartridge menu")
					}
					continue
				}
				frames(5)
				if m.leave.open || m.muted.Load() {
					t.Fatal("the box is still open")
				}
				if to == toStart {
					if !g.InGame() || p.Score != 0 || p.Lives == 2 {
						t.Fatalf("* doesn't start again: %+v", p)
					}
				} else if pg := g.Page(); g.InGame() || pg == nil || pg.Kind != game.MenuPage && pg.Kind != game.GameMenuPage {
					t.Fatal("# doesn't open the menu")
				}
				m.game.Stop()
			}
		}
	}
}

// Once a game is over there's nothing to lose, and Escape doesn't ask.
func TestLeaveOver(t *testing.T) {
	m := newMachine()
	if err := m.start(nil); err != nil {
		t.Fatal(err)
	}
	g := m.game.Game
	m.game.PlayAgain()
	for f := 0; g.Page() == nil || !g.Page().Over; f++ {
		if f > 8000 {
			t.Fatal("never over")
		}
		c := input.Controller{Left: g.Page() == nil, FireLeft: g.Page() != nil && f%40 < 8}
		if err := m.frame(func() input.Controller { return c }); err != nil {
			t.Fatal(err)
		}
		if f == 400 {
			g.Players.All[0].Lives, g.Players.All[0].Score = 1, 4200
		}
		if f > 400 && !g.InGame() && !g.Page().Over {
			t.Fatal("not asked before the game is over")
		}
	}
	if g.InGame() || m.pressEnd(toMenu) || !m.pressEnd(toCartridges) || !m.picking {
		t.Fatal("asks once the game is over")
	}
}

// The box's text fits it, on the original's picture.
func TestLeaveBoxFits(t *testing.T) {
	for _, to := range []ending{toCartridges, toMenu, toStart} {
		b := (&leaveBox{to: to}).box()
		for _, s := range append(append([]string{b.Title}, b.Items...), b.Help...) {
			if len(s) > boxCols-2 {
				t.Errorf("%q is too long", s)
			}
		}
	}
}
