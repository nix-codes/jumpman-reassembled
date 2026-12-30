package game

import (
	"testing"

	"jumpman/internal/cartridge"
	"jumpman/internal/input"
	"jumpman/internal/psg"
	"jumpman/internal/soundset"
)

// TestNoEndPause: in the faithful cartridge levels 1-10, with Jumpman Junior's
// player, start the end tune in the frame that finds no bomb left and go on 2
// frames after its last and the time of Jumpman's disk; the other cartridges wait 30 frames before
// it, and take 390 from its start at least. The lengths are those
// measured in Jumpman for its six tunes.
func TestNoEndPause(t *testing.T) {
	tunes := map[int]bool{205: true, 353: true, 293: true, 401: true, 289: true, 365: true}
	heard := map[int]bool{}
	for _, c := range append(cartridge.Included(), cartridge.JumpmanJunior) {
		faithful := c.Title == "JUMPMAN"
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
				g.BombsLeft, g.Bonus = 0, 1000 // level 6 has none
				i := 0
				for ; g.Players.Cur().Score == before; i++ { // the bonus, then the tune at once
					if i == 200 {
						t.Fatalf("%s: level %d gives no bonus", c.Title, level)
					}
					frames(t, r, 1)
				}
				if early := i <= 2; early != faithful {
					t.Errorf("%s: level %d's tune starts after %d frames", c.Title, level, i)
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
				if !tunes[n-atariNextFrames-atariDiskFrames] {
					t.Errorf("%s: level %d goes on after %d frames, no tune's length and %d", c.Title, level, n, atariNextFrames+atariDiskFrames)
				}
				heard[n] = true
			}
		}
	}
	if len(heard) < len(tunes) {
		t.Errorf("only %d of the %d tunes heard", len(heard), len(tunes))
	}
}

// TestEndWhistles: a whistle held as the last bomb is taken, a hazard's (levels
// 3 and 6) or the player's fall, stops for the end tune, as in Jumpman: the
// level goes on when the tune is over.
func TestEndWhistles(t *testing.T) {
	var c *cartridge.Cartridge
	for _, c = range cartridge.Included() {
		if c.Rules.NoEndPause {
			break
		}
	}
	for level, whistle := range map[byte]string{1: soundset.FallStep.Name, 3: "bombs/whistle", 6: "saucers/whistle"} {
		r, err := StartLevel(c, psg.NewPSG(), new([2]input.Controller), LevelPlay{Level: level, Speed: 4, Lives: 3, Game: true})
		if err != nil {
			t.Fatal(err)
		}
		untilAppeared(t, r)
		g := r.Game
		opened := false
		r.At = func(p Checkpoint) { opened = opened || p == LevelOpens }
		g.playAt(soundset.Event{Name: whistle}, 100)
		if !g.Sound.Playing() {
			t.Fatalf("level %d: no %s", level, whistle)
		}
		g.BombsLeft = 0
		n := 0
		for ; !opened && n < 500; n++ {
			frames(t, r, 1)
		}
		if !opened {
			t.Errorf("level %d: %s keeps it from going on", level, whistle)
		}
	}
}

// TestLastTurn: only a new level is read from the disk, not the same one for
// the next player with lives left.
func TestLastTurn(t *testing.T) {
	var g Game
	g.Players.Count = 3
	for _, c := range []struct {
		current byte
		lives   [3]byte
		want    bool
	}{
		{0, [3]byte{1, 1, 1}, false},
		{0, [3]byte{1, 0, 1}, false},
		{0, [3]byte{1, 0, 0}, true},
		{1, [3]byte{1, 1, 0}, true},
		{2, [3]byte{1, 1, 1}, true},
	} {
		g.Players.Current = c.current
		for i, n := range c.lives {
			g.Players.All[i].Lives = n
		}
		if got := g.lastTurn(); got != c.want {
			t.Errorf("player %d of lives %v: %v", c.current, c.lives, got)
		}
	}
}
