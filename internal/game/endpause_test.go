package game

import (
	"testing"

	"jumpman/internal/cartridge"
	"jumpman/internal/input"
	"jumpman/internal/psg"
)

// TestNoEndPause: in the faithful cartridge levels 1-10, with Jumpman Junior's
// player, go on 2 frames after the end tune's last, as Jumpman; the other
// cartridges take 390 frames from its start at least. The lengths are those
// measured in Jumpman for its six tunes.
func TestNoEndPause(t *testing.T) {
	tunes := map[int]bool{205: true, 353: true, 293: true, 401: true, 289: true, 365: true}
	heard := map[int]bool{}
	for _, c := range cartridge.Included() {
		faithful := c.Title == "JM LEVELS FAITHFUL"
		if c.Rules.NoEndPause != faithful {
			t.Errorf("%s: NoEndPause is %v", c.Title, c.Rules.NoEndPause)
		}
		for level := 1; level <= min(10, len(c.Levels)-1); level++ {
			for wait := 100; wait < 106; wait++ { // for the tunes picked at random
				r, err := StartLevel(c, psg.NewPSG(), new([2]input.Controller), LevelPlay{Level: byte(level), Speed: 4, Lives: 3, Game: true})
				if err != nil {
					t.Fatal(err)
				}
				untilAppeared(t, r)
				frames(t, r, wait)
				g := r.Game
				opened := false
				r.At = func(p Checkpoint) { opened = opened || p == LevelOpens }
				before := g.Players.Cur().Score
				g.BombsLeft, g.Bonus = 0, 1000                     // level 6 has none
				for i := 0; g.Players.Cur().Score == before; i++ { // the bonus, then the tune at once
					if i == 200 {
						t.Fatalf("%s: level %d gives no bonus", c.Title, level)
					}
					frames(t, r, 1)
				}
				n := 0
				for ; !opened && n < 2000; n++ {
					frames(t, r, 1)
				}
				if !faithful {
					if n < 390 {
						t.Errorf("%s: level %d goes on after %d frames", c.Title, level, n)
					}
					continue
				}
				if !tunes[n-atariNextFrames] {
					t.Errorf("%s: level %d goes on after %d frames, no tune's length and 2", c.Title, level, n)
				}
				heard[n] = true
			}
		}
	}
	if len(heard) < len(tunes) {
		t.Errorf("only %d of the %d tunes heard", len(heard), len(tunes))
	}
}
