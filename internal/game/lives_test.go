package game

import (
	"strings"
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
	for _, c := range append(cartridge.Included(), cartridge.JumpmanJunior) {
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

// TestLifeIcons: the faithful cartridge's status panel shows up to 6 spare
// lives and a "+" for more, as Jumpman's; the others' up to 12.
func TestLifeIcons(t *testing.T) {
	for _, c := range append(cartridge.Included(), cartridge.JumpmanJunior) {
		most, more := 12, ""
		if c.Title == "JM LEVELS FAITHFUL" {
			most, more = 6, "+"
		}
		r, err := StartLevel(c, psg.NewPSG(), new([2]input.Controller), LevelPlay{Level: 1, Speed: 4, Lives: 1})
		if err != nil {
			t.Fatal(err)
		}
		g := r.Game
		for lives := 20; lives >= 1; lives-- { // down, so that what's gone must be cleared
			g.Players.Cur().Lives = byte(lives)
			g.drawLives()
			want := strings.Repeat("`", min(lives-1, most)) // lifeTile
			if lives-1 > most {
				want += more
			}
			want += strings.Repeat(" ", 12-len(want))
			if got := string(g.names()[livesPos : livesPos+12]); got != want {
				t.Errorf("%s, %d lives: %q, want %q", c.Title, lives, got, want)
			}
		}
	}
}
