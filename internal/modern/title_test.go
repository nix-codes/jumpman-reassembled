package modern

import (
	"math"
	"testing"

	"jumpman/internal/game"
	"jumpman/internal/input"
	"jumpman/internal/psg"
)

// Jumpman's title: its lettering, its sign coming down as far as the game's
// with him on it, his dance, the text running by; then the demo, its level
// read as a level is and what moves in it, all of it known; the high scores;
// and the title again.
func TestTitle(t *testing.T) {
	t.Parallel()
	var k Look
	r := game.Start(jumpman(t), psg.NewPSG(), new([2]input.Controller))
	t.Cleanup(r.Stop)
	g := r.Game
	first := map[*foeKind]int{}
	dances, tickers, shook := 0, 0, false
	left, landed, demo := 0, 0, 0
	f := 1
	for ; g.Over() == nil; f++ {
		if f > 6000 {
			t.Fatal("no high scores")
		}
		play(t, r, &k, 1)
		if g.Over() != nil {
			break
		}
		if f < 3 {
			continue
		}
		if !Shows(g) || k.title == nil {
			t.Fatalf("frame %d isn't shown", f)
		}
		p := k.title
		if k.figure.Coming {
			t.Fatalf("frame %d: he's teleported in", f)
		}
		if k.figure.Pose == dancing {
			dances++
		}
		if p.Ticker != nil {
			tickers++
		}
		shook = shook || p.Jolted
		if y := p.signTop(); y >= 0 {
			if d := float64(y) - p.At; d < 0 || d > 2 {
				t.Fatalf("frame %d: the sign is at %v, the game's at %d", f, p.At, y)
			}
			if p.Moved && left == 0 {
				left = f
			}
			if p.Down && landed == 0 {
				landed = f
				if y != 136 || p.At != 136 {
					t.Errorf("it lands at %v, the game's at %d", p.At, y)
				}
			}
		} else if len(k.level.Bombs) > 0 && demo == 0 {
			demo = f
			if n := len(k.level.Ladders); n != 5 {
				t.Errorf("the demo has %d ladders", n)
			}
			if n := len(k.level.Ropes); n != 4 {
				t.Errorf("the demo has %d ropes", n)
			}
			if len(k.level.Bombs) != 1 || k.level.Bombs[0] != (point{80, 17}) {
				t.Errorf("the demo's bombs: %v", k.level.Bombs)
			}
		}
		for i := range k.foes {
			o := &k.foes[i]
			if a := k.foeSprites[i]; a.Colour&0x0F != 0 && k.kindOf(a.Pattern) == nil {
				t.Fatalf("frame %d: sprite pattern %#x isn't known", f, a.Pattern)
			}
			if o.Shown && first[o.kind] == 0 && o.At.X > 20 {
				first[o.kind] = f
				t.Logf("kind %#x from frame %d, at %v", o.kind.first, f, o.At)
			}
		}
		if s := k.figure; s.Shown && math.Abs(s.At.X-float64(g.Jumpman.X)-5) > 12 && g.Jumpman.X < 200 {
			t.Fatalf("frame %d: he's at %v, the game has him at %d", f, s.At, g.Jumpman.X)
		}
	}
	if len(first) != len(titleKinds) {
		t.Errorf("%d kinds of %d were seen", len(first), len(titleKinds))
	}
	if left == 0 || landed < left+100 || landed > left+120 || demo < landed || !shook || dances < 300 || tickers < 800 {
		t.Errorf("the sign leaves at %d and lands at %d, the demo is at %d, he dances %d frames, the text runs %d, shook: %v",
			left, landed, demo, dances, tickers, shook)
	}
	if k.title != nil || k.over == nil {
		t.Error("the high scores don't take the title's place")
	}
	for ; g.Over() != nil; f++ {
		play(t, r, &k, 1)
	}
	play(t, r, &k, 200)
	if k.title == nil || k.over != nil || k.title.signTop() != 92 || k.title.Moved {
		t.Errorf("the title doesn't start again: %+v", k.title)
	}
}

// A press on the title goes to the menu, and nothing of the title stays.
func TestTitleLeft(t *testing.T) {
	t.Parallel()
	for _, frame := range []int{100, 600, 1100, 2300} {
		var k Look
		in := new([2]input.Controller)
		r := game.Start(jumpman(t), psg.NewPSG(), in)
		t.Cleanup(r.Stop)
		play(t, r, &k, frame)
		in[0].FireLeft = true
		play(t, r, &k, 10)
		if r.Game.Scene() != nil || k.title != nil || k.page == nil {
			t.Errorf("after frame %d the title is still there", frame)
		}
	}
}
