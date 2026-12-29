package modern

import (
	"testing"

	"jumpman/internal/game"
	"jumpman/internal/input"
	"jumpman/internal/psg"
)

// loseGame plays the first game of Jumpman's menu until it's lost, the player
// falling to his death again and again, to the first frame of the melt.
func loseGame(t *testing.T, k *Look, in *[2]input.Controller) *game.Runner {
	t.Helper()
	r := game.Start(jumpman(t), psg.NewPSG(), in)
	t.Cleanup(r.Stop)
	for f := range 20000 {
		in[0] = input.Controller{}
		switch {
		case r.Game.BombsLeft == 0 && f%40 >= 20: // out of the title, the game, 1 player
			in[0].Keys[1] = true
		case r.Game.BombsLeft != 0:
			if p := r.Game.Players.Cur(); p.Lives > 1 {
				p.Lives = 1
			}
			in[0].Right, in[0].FireLeft = f/200%2 == 0, f%30 < 15
			in[0].Left = !in[0].Right
		}
		play(t, r, k, 1)
		if o := r.Game.Over(); o != nil && o.Melt != nil {
			in[0] = input.Controller{}
			return r
		}
	}
	t.Fatal("the game isn't lost")
	return nil
}

// A lost game's level melts, its columns as far as the game's, then the final
// scores and the high scores show, with a man at each new line, the initials
// as they're entered; and none of it is left in the menu.
func TestOver(t *testing.T) {
	t.Parallel()
	var k Look
	in := new([2]input.Controller)
	r := loseGame(t, &k, in)
	g := r.Game
	if !Shows(g) || k.over == nil || len(k.level.Girders) == 0 || k.figure.Shown {
		t.Fatalf("the level doesn't melt: %+v", k.over)
	}
	p := g.Players.Cur()
	p.Score, p.TotalBonus = 23450, 5000
	frames, last := 0, k.over
	for ; g.Over() != nil && g.Over().Melt != nil; frames++ {
		last = k.over
		play(t, r, &k, 1)
	}
	if frames < 200 || frames > 600 {
		t.Errorf("it melts for %d frames", frames)
	}
	for i, d := range last.Down {
		if want := float64(last.Melt.Down[i]); d < want-40 || d > want || want < 100 {
			t.Errorf("column %d is down %v, the game's %v", i, d, want)
		}
	}

	if k.over == nil || k.over.Final == nil || k.over.Final.Score != 23450 || k.over.Final.Bonus != 5000 || len(k.level.Girders) != 0 {
		t.Fatalf("no final scores: %+v", k.over)
	}
	for g.Over() != nil && g.Over().Final != nil {
		play(t, r, &k, 1)
	}

	if k.over == nil || k.over.Tops == nil {
		t.Fatalf("no high scores: %+v", k.over)
	}
	for i, l := range k.over.Tops.Lists {
		if l.Added < 0 || l.Lines[l.Added].Points != []int{23450, 5000}[i] || !k.over.Man[i].Shown {
			t.Errorf("list %d: %+v, man %v", i, l, k.over.Man[i].Shown)
		}
	}
	if k.over.Tops.Entering != 0 {
		t.Errorf("initial %d is entered first", k.over.Tops.Entering)
	}
	entered := map[int]bool{}
	for f := 0; g.Over() != nil; f++ {
		if f > 2000 {
			t.Fatal("the high scores stay")
		}
		entered[g.Over().Tops.Entering] = true
		in[0].FireLeft = f%40 > 30
		play(t, r, &k, 1)
	}
	if len(entered) != 4 || !entered[-1] || !entered[2] {
		t.Errorf("initials entered: %v", entered)
	}
	if k.over != nil || k.page == nil {
		t.Error("the menu doesn't take its place")
	}
}

// The high scores that show with the title are modern too, with no new line.
func TestTitleTops(t *testing.T) {
	t.Parallel()
	var k Look
	r := game.Start(jumpman(t), psg.NewPSG(), new([2]input.Controller))
	t.Cleanup(r.Stop)
	for f := 0; r.Game.Over() == nil; f++ {
		if f > 6000 {
			t.Fatal("no high scores")
		}
		play(t, r, &k, 1)
	}
	if !Shows(r.Game) || k.over == nil || k.over.Tops == nil || k.over.Man[0].Shown || k.over.Man[1].Shown {
		t.Errorf("shown: %+v", k.over)
	}
	for f := 0; r.Game.Over() != nil; f++ {
		if f > 2000 {
			t.Fatal("they stay")
		}
		play(t, r, &k, 1)
	}
	if k.over != nil {
		t.Error("they're still shown after their end")
	}
}
