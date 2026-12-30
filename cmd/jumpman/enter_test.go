package main

import (
	"testing"

	"jumpman/internal/cartridge"
	"jumpman/internal/game"
	"jumpman/internal/input"
)

// A press of Enter at the title, whenever it comes, goes to the selection menu,
// on the original and the remade; without one the title stays. In the menu Enter
// does nothing.
func TestEnterStarts(t *testing.T) {
	carts := map[string]*cartridge.Cartridge{"original": nil}
	for _, c := range cartridge.Included() {
		if c.Modern == cartridge.ModernJunior {
			carts[c.Title] = c
		}
	}
	if len(carts) != 2 {
		t.Fatalf("%d cartridges", len(carts))
	}
	for name, cart := range carts {
		for _, at := range []int{5, 100, 101, 300, 301} {
			m := newMachine()
			if err := m.start(cart); err != nil {
				t.Fatal(err)
			}
			kind := func() game.PageKind {
				if p := m.game.Game.Page(); p != nil {
					return p.Kind
				}
				return 0
			}
			frame := func(enter bool) {
				t.Helper()
				if err := m.frame(func() input.Controller { return m.enterStarts(input.Controller{}, enter) }); err != nil {
					t.Fatal(err)
				}
			}
			for range at {
				frame(false)
			}
			if kind() != game.TitlePage {
				t.Fatalf("%s: the title is gone after %d frames", name, at)
			}
			frame(true) // for one frame only
			n := 1
			for ; kind() == game.TitlePage && n < 400; n++ {
				frame(false)
			}
			if kind() != game.MenuPage || n > 10 {
				t.Errorf("%s: pressed at %d, page %d after %d frames", name, at, kind(), n)
			}
			for f := range 60 {
				frame(f == 30)
			}
			if kind() != game.MenuPage || m.input[0].Keys[input.KeyHash] {
				t.Errorf("%s: Enter does something in the menu", name)
			}
			m.game.Stop()
		}
	}
}

// Once a game is over Enter plays again, whenever it comes, with the same player;
// in play, and while a high score's letters are entered, it does nothing.
func TestEnterPlaysAgain(t *testing.T) {
	for at := range 7 {
		m := newMachine()
		if err := m.start(nil); err != nil {
			t.Fatal(err)
		}
		g := m.game.Game
		frame := func(c input.Controller, enter bool) {
			t.Helper()
			if err := m.frame(func() input.Controller { return m.enterStarts(c, enter) }); err != nil {
				t.Fatal(err)
			}
		}
		until := func(what string, c input.Controller, enter bool, done func() bool) {
			t.Helper()
			for f := 0; !done(); f++ {
				if f > 4000 {
					t.Fatalf("never %s", what)
				}
				frame(c, enter && f%20 == 0)
			}
		}
		onPage := func(kind game.PageKind) func() bool {
			return func() bool { p := g.Page(); return p != nil && p.Kind == kind }
		}
		key := func(n int) {
			var c input.Controller
			c.Keys[n] = true
			for f := range 60 {
				if f < 20 || f >= 30 { // it wants the keypad let go first
					frame(input.Controller{}, false)
				} else {
					frame(c, false)
				}
			}
		}
		frame(input.Controller{}, true)
		until("the menu", input.Controller{}, false, onPage(game.MenuPage))
		key(1)
		key(3)
		until("a level", input.Controller{}, false, func() bool { return g.Level == 1 && g.Page() == nil })
		for range 400 {
			frame(input.Controller{}, false)
		}
		g.Players.All[0].Lives, g.Players.All[0].Score = 1, 4200
		until("the high scores", input.Controller{Left: true}, true, onPage(game.HighScoresPage)) // Enter all through
		for range 60 {
			frame(input.Controller{}, true)
		}
		if g.Page() == nil || g.Page().Over {
			t.Fatal("Enter ends the letters")
		}
		n := 0
		until("over", input.Controller{}, false, func() bool { // a letter each time
			if n++; n%40 < 8 {
				frame(input.Controller{FireLeft: true}, false)
			}
			return g.Page() != nil && g.Page().Over
		})
		for range 30 + at {
			frame(input.Controller{}, false)
		}
		frame(input.Controller{}, true)
		n = 0
		until("a new game", input.Controller{}, false, func() bool { n++; return g.Page() == nil && g.Level == 1 })
		if p := g.Players.All[0]; n > 400 || p.Lives != 4 || p.Score != 0 || p.Speed != 3 {
			t.Errorf("after %d frames: %+v", n, p)
		}
		m.game.Stop()
	}
}
