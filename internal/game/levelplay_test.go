package game

import (
	"testing"

	"jumpman/internal/cartridge"
	"jumpman/internal/data"
	"jumpman/internal/hazard"
	"jumpman/internal/input"
	"jumpman/internal/psg"
)

// startLevel starts a level play, or fails the test.
func startLevel(t *testing.T, cart *cartridge.Cartridge, in *[2]input.Controller, p LevelPlay) *Runner {
	t.Helper()
	r, err := StartLevel(cart, psg.NewPSG(), in, p)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Stop)
	return r
}

// frames runs n frames, or fails the test.
func frames(t *testing.T, r *Runner, n int) {
	t.Helper()
	for range n {
		if err := r.Frame(); err != nil {
			t.Fatal(err)
		}
	}
}

// TestLevelPlayCompleted: a level play opens the level, with no title
// or menu, and is completed when the last bomb is taken (quickLevel's is
// by the player's start). It stays over, the level on screen.
func TestLevelPlayCompleted(t *testing.T) {
	cart := &cartridge.Cartridge{Title: "QUICK", Levels: cartridge.Levels([]data.Level{quickLevel("A"), quickLevel("B")})}
	r := startLevel(t, cart, new([2]input.Controller), LevelPlay{Level: 2, Speed: 3, Lives: 4})
	frames(t, r, 600)
	g := r.Game
	if got := r.Outcome(); got != Completed {
		t.Fatalf("outcome %v, want completed", got)
	}
	if g.Level != 2 || g.Players.Count != 1 || g.Players.Cur().Speed != 3 {
		t.Fatalf("level %d, %d players, speed %d: want level 2, 1 player, speed 3", g.Level, g.Players.Count, g.Players.Cur().Speed)
	}
	if g.Players.Cur().Score != 100 {
		t.Fatalf("score %d, want 100 for the bomb (and no bonus: the level wasn't completed as in a game)", g.Players.Cur().Score)
	}
	frames(t, r, 600)
	if got := r.Outcome(); got != Completed || g.Level != 2 {
		t.Fatalf("later: outcome %v on level %d, want completed on level 2", got, g.Level)
	}
}

// TestBombsNeeded: a level with bombs_needed ends when that many bombs
// are taken, with others left; without it, it goes on. quickLevel's
// bomb is by the player's start, the other out of reach.
func TestBombsNeeded(t *testing.T) {
	for _, needed := range []int{0, 1} {
		l := quickLevel("A")
		l.Bombs = append(l.Bombs, data.Bomb{Row: 2, Col: 2})
		cl := cartridge.Levels([]data.Level{l})
		cl[0].BombsNeeded = needed
		r := startLevel(t, &cartridge.Cartridge{Title: "QUICK", Levels: cl}, new([2]input.Controller), LevelPlay{Level: 1, Speed: 3, Lives: 4})
		frames(t, r, 600)
		want := needed == 1
		if got := r.Outcome() == Completed; got != want {
			t.Errorf("bombs_needed %d: completed %v, want %v (%d bombs left)", needed, got, want, r.Game.BombsLeft)
		}
	}
}

// TestLevelPlayOutOfLives: the trap kills the player; with 2 lives the
// play is over after the second death, without the high scores. Then *
// plays the level again, with the lives back.
func TestLevelPlayOutOfLives(t *testing.T) {
	c, _, err := hazard.Parse([]byte(`{"kind": "test-trap"}`), hazard.Level{})
	if err != nil {
		t.Fatal(err)
	}
	l := cartridge.Level{Level: standingLevel(), Hazards: []hazard.Config{c}}
	l.Sprites = data.SpriteRange{First: cartridge.FirstHazardSprite, Count: 1}
	var in [2]input.Controller
	r := startLevel(t, &cartridge.Cartridge{Title: "TRAP", Levels: []cartridge.Level{l}}, &in, LevelPlay{Level: 1, Speed: 1, Lives: 2})
	g := r.Game
	deaths := 0
	r.At = func(c Checkpoint) {
		if c == PlayerAppears {
			deaths++
		}
	}
	for i := 0; r.Outcome() == Playing; i++ {
		if i == 5000 {
			t.Fatal("still playing after 5000 frames")
		}
		frames(t, r, 1)
	}
	if r.Outcome() != OutOfLives || deaths != 2 || g.Players.Cur().Lives != 0 {
		t.Fatalf("outcome %v after %d appearances, %d lives: want out of lives after 2, 0 lives", r.Outcome(), deaths, g.Players.Cur().Lives)
	}
	frames(t, r, 300)
	if g.Screen.UseTextNames {
		t.Fatal("a text screen is showing: the high scores?")
	}

	in[0].Keys[input.KeyStar] = true
	frames(t, r, 10)
	in[0].Keys[input.KeyStar] = false
	frames(t, r, 300)
	if r.Outcome() != Playing || g.Players.Cur().Lives != 2 {
		t.Fatalf("after *: outcome %v, %d lives, want playing with 2", r.Outcome(), g.Players.Cur().Lives)
	}
}

// TestLevelPlayOriginal: a level play of the original's level 7 plays
// it with its own routines, and GoToLevel moves the play to another.
func TestLevelPlayOriginal(t *testing.T) {
	r := startLevel(t, nil, new([2]input.Controller), LevelPlay{Level: 7, Speed: 2, Lives: 4})
	frames(t, r, 600)
	if r.Game.Level != 7 || r.Outcome() != Playing || r.Game.BombsLeft == 0 {
		t.Fatalf("level %d, outcome %v, %d bombs left: want playing level 7", r.Game.Level, r.Outcome(), r.Game.BombsLeft)
	}
	if _, ok := r.Game.rules.(originalRules); !ok {
		t.Fatalf("rules %T, want the original's", r.Game.rules)
	}
	r.GoToLevel(3)
	frames(t, r, 600)
	if r.Game.Level != 3 || r.Game.Players.Count != 1 || r.Game.DebugLevel != 0 {
		t.Fatalf("level %d, %d players, debug level %d: want level 3, still a level play", r.Game.Level, r.Game.Players.Count, r.Game.DebugLevel)
	}
}

// TestStartLevelChecks: StartLevel refuses what it can't play.
func TestStartLevelChecks(t *testing.T) {
	for _, p := range []LevelPlay{
		{Level: 0, Speed: 1, Lives: 1},
		{Level: 13, Speed: 1, Lives: 1},
		{Level: 1, Speed: 0, Lives: 1},
		{Level: 1, Speed: 9, Lives: 1},
		{Level: 1, Speed: 1, Lives: 0},
		{Level: 1, Speed: 1, Lives: 10},
	} {
		if _, err := StartLevel(nil, psg.NewPSG(), new([2]input.Controller), p); err == nil {
			t.Errorf("%+v: no error", p)
		}
	}
}
