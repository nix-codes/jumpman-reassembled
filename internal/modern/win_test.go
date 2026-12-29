package modern

import (
	"testing"

	"jumpman/internal/cartridge"
	"jumpman/internal/game"
	"jumpman/internal/input"
	"jumpman/internal/psg"
)

// winGame plays game n of Jumpman's menu, cut to a level, until it's won.
func winGame(t *testing.T, n int, k *Look) *game.Runner {
	t.Helper()
	c := *jumpman(t)
	menu := *c.Menu
	menu.Games = append([]cartridge.MenuGame(nil), menu.Games...)
	menu.Games[n].First, menu.Games[n].Last = 1, 1
	c.Menu = &menu
	in := new([2]input.Controller)
	r := game.Start(&c, psg.NewPSG(), in)
	t.Cleanup(r.Stop)
	played := 0
	for f := range 6000 {
		in[0] = input.Controller{}
		if r.Game.BombsLeft == 0 && f%40 >= 20 { // out of the title, the game, 1 player
			switch {
			case f < 400:
				in[0].Keys[9] = true
			case f < 440:
				in[0].Keys[n+1] = true
			default:
				in[0].Keys[1] = true
			}
		}
		if r.Game.BombsLeft != 0 {
			if played++; played > 500 {
				r.Game.BombsLeft = 0
			}
		}
		play(t, r, k, 1)
		if r.Game.Winning() != nil {
			return r
		}
	}
	t.Fatal("the game isn't won")
	return nil
}

// The winning screen has the towers of the game that was won, their power
// comes back from the ground up, and each of the game's fireworks goes off.
func TestWin(t *testing.T) {
	t.Parallel()
	for n, lit := range [][3]bool{{true, false, false}, {false, true, false}, {false, false, true}, {true, true, true}} {
		var k Look
		r := winGame(t, n, &k)
		if !Shows(r.Game) || k.win == nil || len(k.win.Towers) != 3 {
			t.Fatalf("game %d: the winning screen isn't shown: %+v", n, k.win)
		}
		if k.win.lit(k.win.Towers[n%3], 0) != 0 {
			t.Errorf("game %d: the power is on at once", n)
		}
		for f := 0; f < 30; f++ {
			play(t, r, &k, 1)
		}
		for i, tower := range k.win.Towers {
			if low, high := k.win.lit(tower, 0), k.win.lit(tower, tower.Floors-1); low > 0 != lit[i] || high != 0 {
				t.Errorf("game %d, tower %d: after 30 frames power %v below, %v above", n, i, low, high)
			}
		}
		bursts := 0
		for f := 0; f < 170; f++ {
			was := len(k.fx.flashes)
			play(t, r, &k, 1)
			if b := len(r.Game.Winning().Bursts); b > 0 {
				bursts += b
				if len(k.fx.flashes) == 0 || k.fx.flashes[len(k.fx.flashes)-1].Life < 28 {
					t.Errorf("game %d: %d bursts, but no flash (%d before)", n, b, was)
				}
			}
		}
		if bursts < 4 {
			t.Errorf("game %d: %d bursts in 170 frames", n, bursts)
		}
		for i, tower := range k.win.Towers {
			if top := k.win.lit(tower, tower.Floors-1); (top == 1) != lit[i] {
				t.Errorf("game %d, tower %d: power %v at the top, want it on: %v", n, i, top, lit[i])
			}
		}
		for f := 0; r.Game.Winning() != nil; f++ {
			if f > 3000 {
				t.Fatalf("game %d: the winning screen stays", n)
			}
			play(t, r, &k, 1)
		}
		if k.win != nil || k.over == nil || k.over.Tops == nil { // the high scores come next
			t.Errorf("game %d: it's still shown after its end", n)
		}
	}
}
