package game

import (
	"testing"

	"jumpman/internal/cartridge"
	"jumpman/internal/input"
	"jumpman/internal/psg"
)

// TestCartridgeLives: a game of the faithful cartridge starts with Jumpman's 7
// lives and gives one every 10,000 points; the others, Jumpman Junior's 4 and
// 7,500.
func TestCartridgeLives(t *testing.T) {
	found := false
	for _, c := range cartridge.Included() {
		start, every := byte(4), 7500
		if c.Title == "JM LEVELS FAITHFUL" {
			start, every, found = 7, 10000, true
		} else if c.Lives != nil {
			t.Errorf("%s has lives of its own: %+v", c.Title, *c.Lives)
		}
		r, err := StartLevel(c, psg.NewPSG(), new([2]input.Controller), LevelPlay{Level: 1, Speed: 4, Lives: 1})
		if err != nil {
			t.Fatal(err)
		}
		g := r.Game
		g.newGame()
		p := g.Players.Cur()
		if p.Lives != start || g.variantLives != start {
			t.Errorf("%s: %d lives, %d for the variants, want %d", c.Title, p.Lives, g.variantLives, start)
		}
		for i := 1; i <= 3; i++ {
			if g.addScore(every - 1); p.Lives != start+byte(i-1) {
				t.Errorf("%s: %d lives at %d points", c.Title, p.Lives, p.Score)
			}
			if g.addScore(1); p.Lives != start+byte(i) {
				t.Errorf("%s: %d lives at %d points", c.Title, p.Lives, p.Score)
			}
		}
	}
	if !found {
		t.Error("the faithful cartridge isn't included")
	}
}
