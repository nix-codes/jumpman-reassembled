package game

import (
	"testing"

	"jumpman/internal/cartridge"
	"jumpman/internal/input"
	"jumpman/internal/psg"
)

// TestNoLifeBonus: a level's end in the faithful cartridge gives its bonus and
// nothing for the lives left, as in Jumpman, on levels 1-10 too, which have
// Jumpman Junior's player; and its tune is over as the next level opens. The
// other cartridges give 25 x the level's number for each life.
func TestNoLifeBonus(t *testing.T) {
	found := false
	for _, c := range append(cartridge.Included(), cartridge.JumpmanJunior) {
		faithful := c.Title == "JM LEVELS FAITHFUL"
		found = found || faithful
		if c.Rules.NoLifeBonus != faithful {
			t.Errorf("%s: NoLifeBonus is %v", c.Title, c.Rules.NoLifeBonus)
		}
		for level := 1; level <= min(10, len(c.Levels)-1); level++ {
			// A few frames apart, for the tunes picked at random.
			for wait := 100; wait < 106; wait++ {
				r, err := StartLevel(c, psg.NewPSG(), new([2]input.Controller), LevelPlay{Level: byte(level), Speed: 4, Lives: 3, Game: true})
				if err != nil {
					t.Fatal(err)
				}
				untilAppeared(t, r)
				frames(t, r, wait)
				g := r.Game
				opened, playing := false, false
				r.At = func(p Checkpoint) {
					if p == LevelOpens {
						opened, playing = true, g.Sound.Playing()
					}
				}
				before := g.Players.Cur().Score
				g.BombsLeft = 0
				for n := 0; !opened; n++ {
					if n == 2000 {
						t.Fatalf("%s: level %d doesn't end", c.Title, level)
					}
					frames(t, r, 1)
				}
				want := g.Players.Cur().TotalBonus
				if !faithful {
					want += 3 * 25 * level
				}
				got := g.Players.Cur().Score - before
				if faithful && (got != want || playing) {
					t.Errorf("%s: level %d gives %d points, want %d; a tune cut: %v", c.Title, level, got, want, playing)
				}
				if !faithful && got < want { // a spelling level's letters come on top
					t.Errorf("%s: level %d gives %d points, want %d", c.Title, level, got, want)
				}
			}
		}
	}
	if !found {
		t.Error("the faithful cartridge isn't included")
	}
}
