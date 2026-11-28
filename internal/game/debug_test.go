package game

import (
	"testing"

	"jumpman/internal/os7"
	"jumpman/internal/psg"
	"jumpman/internal/vdp"
)

// TestGoToLevel sends the game to level 7 from the title screen, and
// then to level 2 in the middle of play.
func TestGoToLevel(t *testing.T) {
	var v vdp.VDP
	r := Start(&os7.BIOS{VDP: &v, PSG: psg.NewPSG()})
	run := func(n int) {
		for range n {
			if err := r.Frame(); err != nil {
				t.Fatal(err)
			}
		}
	}
	run(100) // the title
	for _, level := range []byte{7, 2} {
		r.GoToLevel(level)
		run(600) // past the level's opening, into play
		if r.Game.Level != level {
			t.Fatalf("on level %d, want %d", r.Game.Level, level)
		}
		if r.Game.Players.All[0].Lives != 4 || r.Game.BombsLeft == 0 {
			t.Fatalf("not playing a new game: %d lives, %d bombs left", r.Game.Players.All[0].Lives, r.Game.BombsLeft)
		}
	}
}
