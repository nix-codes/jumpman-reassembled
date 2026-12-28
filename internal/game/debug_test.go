package game

import (
	"testing"

	"jumpman/internal/input"
	"jumpman/internal/psg"
)

// TestGoToLevel sends the game to level 7 from the title screen, and
// then to level 2 in the middle of play.
func TestGoToLevel(t *testing.T) {
	r := Start(nil, psg.NewPSG(), new([2]input.Controller))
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

// TestMoveLevel moves on and back in play: lives and score stay, and the
// levels go round. With none left, and in a level play, it starts afresh.
func TestMoveLevel(t *testing.T) {
	run := func(r *Runner, n int) {
		for range n {
			if err := r.Frame(); err != nil {
				t.Fatal(err)
			}
		}
	}
	r := Start(nil, psg.NewPSG(), new([2]input.Controller))
	run(r, 100)
	r.MoveLevel(1) // on the title: a game
	run(r, 600)
	p := r.Game.Players.Cur()
	p.Lives, p.Score = 2, 700
	for _, m := range []struct {
		by   int
		want byte
	}{{1, 3}, {-1, 2}, {-2, 12}, {1, 1}} {
		r.MoveLevel(m.by)
		run(r, 600)
		if g := r.Game; g.Level != m.want || p.Lives != 2 || p.Score < 700 || g.BombsLeft == 0 {
			t.Fatalf("by %d: level %d, want %d; %d lives, score %d, %d bombs", m.by, g.Level, m.want, p.Lives, p.Score, g.BombsLeft)
		}
	}
	p.Lives = 0
	r.MoveLevel(1)
	run(r, 600)
	if r.Game.Level != 2 || p.Lives != 4 || p.Score != 0 {
		t.Fatalf("with no lives: level %d, %d lives, score %d, want a new game on 2", r.Game.Level, p.Lives, p.Score)
	}
	r, err := StartLevel(nil, psg.NewPSG(), new([2]input.Controller), LevelPlay{Level: 12, Speed: 3, Lives: 1})
	if err != nil {
		t.Fatal(err)
	}
	run(r, 10)
	r.MoveLevel(1)
	run(r, 10)
	if r.Game.Level != 1 {
		t.Fatalf("a level play on from 12: level %d, want 1", r.Game.Level)
	}
}

// TestInfiniteLives: a death takes no life, not the last either.
func TestInfiniteLives(t *testing.T) {
	r, err := StartLevel(nil, psg.NewPSG(), new([2]input.Controller), LevelPlay{Level: 1, Speed: 1, Lives: 1})
	if err != nil {
		t.Fatal(err)
	}
	r.Game.InfiniteLives = true
	run := func(n int) {
		for range n {
			if err := r.Frame(); err != nil {
				t.Fatal(err)
			}
		}
	}
	die := func() { run(600); r.Game.startFall(); run(600) }
	die()
	if g := r.Game; r.Outcome() != Playing || g.Players.Cur().Lives != 1 {
		t.Fatalf("%v, %d lives, want playing on with 1", r.Outcome(), g.Players.Cur().Lives)
	}
	r.Game.InfiniteLives = false
	die()
	if r.Outcome() != OutOfLives {
		t.Fatalf("%v with it off, want out of lives", r.Outcome())
	}
}
