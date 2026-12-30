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
