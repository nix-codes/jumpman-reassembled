package modern

import (
	"testing"

	"jumpman/internal/game"
	"jumpman/internal/input"
	"jumpman/internal/psg"
	"jumpman/internal/screen"
)

// Level 22's heap of girders is as high as it's drawn, behind its bomb too,
// and stands on the bottom.
func TestHeap(t *testing.T) {
	l := readPixels(jumpman(t).Levels[21].Shapes.Build())
	for _, c := range []struct{ x, high int }{{94, 6}, {100, 8}, {110, 10}, {128, 10}, {150, 10}, {155, 8}, {160, 6}} {
		high := 0
		for y := screen.PlayHeight - 1; l.Solid[y][c.x]; y-- {
			high++
		}
		if high != c.high {
			t.Errorf("at %d the heap is %d high, want %d", c.x, high, c.high)
		}
	}
}

// Level 22's flakes freeze the player, who is in ice for as long as his
// colours are theirs, and thaws.
func TestFreeze(t *testing.T) {
	frozen, thawed := 0, false
	playTaking(t, 22, 2000, 0, func(f int, g *game.Game, k *Look) {
		a, b, _ := playerColours(&g.Screen)
		if a == 0 {
			return // he isn't there yet
		}
		if k.ice.On != (a == b) {
			t.Fatalf("frame %d: in ice: %v, in colours %d and %d", f, k.ice.On, a, b)
		}
		if k.ice.On {
			frozen++
			if k.figure.Seen != 1 {
				t.Fatalf("frame %d: frozen, he fades", f)
			}
		}
		thawed = thawed || frozen > 0 && !k.ice.On && k.ice.Thick == 0
	})
	if frozen < 20 || !thawed {
		t.Errorf("frozen for %d frames, thawed: %v", frozen, thawed)
	}
}

// Level 23's bombs let the shadows out one by one, each as the player was.
func TestShadows(t *testing.T) {
	out, posed := 0, map[pose]bool{}
	in := new([2]input.Controller)
	bombs := jumpman(t).Levels[22].Shapes.Bombs
	playWith(t, 23, 700, 0, in, func(f int, g *game.Game, k *Look) {
		if f == 450 || f == 500 { // from one bomb on a girder to another
			b := bombs[1+(f-450)/50*3]
			put(g, b.X-2, b.Y-2)
		}
		n := 0
		for i := range k.foes {
			o := &k.foes[i]
			if !o.Shown {
				continue
			}
			n++
			p, _ := shadowPose(o.Pattern)
			posed[p] = true
			if feet := o.puppet(p).At; feet.sub(o.At) != (point{6, 10}) {
				t.Fatalf("frame %d: a shadow's feet at %v, its picture at %v", f, feet, o.At)
			}
		}
		out = max(out, n)
	})
	if out == 0 || len(posed) == 0 {
		t.Errorf("%d shadows out, in poses %v", out, posed)
	}
}

// Every picture of the Atari's player has a pose: a shadow's is that of the
// player whose picture it was.
func TestShadowPose(t *testing.T) {
	want := []struct {
		pose pose
		face float64
	}{{standing, 0}, {riding, 0}, {riding, 0}, {climbing, 0}, {climbing, 0}, {climbing, 0}, {climbing, 0},
		{running, 1}, {running, 1}, {running, 1}, {running, 1}, {running, -1}, {running, -1}, {running, -1}, {running, -1},
		{leaping, 1}, {leaping, -1}, {tumbling, 0}, {tumbling, 0}, {tumbling, 0}, {tumbling, 0}, {lying, 0}, {lying, 0}}
	for i, w := range want {
		if p, face := shadowPose(0xA4 + 4*byte(i)); p != w.pose || face != w.face {
			t.Errorf("picture %d: %v facing %v, want %v facing %v", i+1, p, face, w.pose, w.face)
		}
	}
}

// Level 25's curtain covers all but what the player has been near: that is
// read as it is without the curtain, and nothing else is.
func TestCurtain(t *testing.T) {
	r, err := game.StartLevel(jumpman(t), psg.NewPSG(), new([2]input.Controller), game.LevelPlay{Level: 25, Speed: 3, Lives: 7})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Stop)
	var k Look
	play(t, r, &k, 450)
	level := r.Game.ShownLevel()
	if !k.curtain.hangs() || len(k.level.Bombs) != 1 || len(k.guards) != 2 {
		t.Fatalf("curtain: %v, %d bombs seen, %d guards; want true, 1, 2", k.curtain.hangs(), len(k.level.Bombs), len(k.guards))
	}
	for _, g := range k.guards {
		if g.Seen != 0 || !k.guardsBehind {
			t.Errorf("the guard at %v shows", g.At)
		}
	}
	whole := readPixels(level.Shapes.Build())
	check := func(when string) (open int) {
		for y := range screen.PlayHeight {
			for x := range screen.Width {
				covered := k.curtain.covers(x, y)
				if covered && k.level.Solid[y][x] {
					t.Fatalf("%s: girder at %d, %d behind the curtain", when, x, y)
				}
				if k.level.Solid[y][x] && !whole.Solid[y][x] {
					t.Fatalf("%s: girder at %d, %d, where there's none", when, x, y)
				}
				if !covered && x >= curtainLeft && x < curtainLeft+curtainCells*cellWide {
					open++
				}
			}
		}
		for _, d := range k.level.Ladders {
			found := false
			for _, w := range whole.Ladders {
				found = found || w.Left == d.Left
			}
			if !found {
				t.Fatalf("%s: a ladder at %v, where there's none", when, d.Left)
			}
		}
		return open
	}
	before := check("at first")
	// To the guard at the bottom, and to the ladders at both sides.
	for _, at := range [][2]int{{92, 150}, {80, 150}, {27, 150}, {27, 100}, {219, 150}} {
		put(r.Game, at[0], at[1])
		play(t, r, &k, 6)
	}
	if after := check("then"); after <= before {
		t.Errorf("%d pixels open, then %d", before, after)
	}
	if g := k.guards[1]; g.Seen < 0.5 {
		t.Errorf("the guard that was found shows %v", g.Seen)
	}
	if len(k.fx.chunks) > 0 || len(k.added) > 0 {
		t.Error("what's uncovered is shown as new")
	}
}

// The curtain goes with its level: nothing of it is left on the next one,
// whether the level is won or left from the debug menu.
func TestCurtainGoes(t *testing.T) {
	for _, won := range []bool{true, false} {
		r := game.Start(jumpman(t), psg.NewPSG(), new([2]input.Controller))
		t.Cleanup(r.Stop)
		g := r.Game
		var k Look
		play(t, r, &k, 100)
		r.GoToLevel(25)
		for f := 0; g.Level != 25 || !k.curtain.hangs() || k.power < 1; f++ {
			if f > 3000 {
				t.Fatal("level 25 doesn't start")
			}
			play(t, r, &k, 1)
		}
		play(t, r, &k, 300)
		if won {
			g.BombsLeft = 0
			for f := 0; g.Level == 25; f++ {
				if f > 6000 {
					t.Fatal("level 25 doesn't end")
				}
				play(t, r, &k, 1)
			}
		} else {
			r.MoveLevel(1)
		}
		play(t, r, &k, 900)
		if g.Level != 26 || !showsJumpman(g) {
			t.Fatalf("won %v: on level %d, want 26 in play", won, g.Level)
		}
		if k.curtain.hangs() || k.curtain.there != ([curtainRows][curtainCells]float64{}) {
			t.Errorf("won %v: level 25's curtain hangs on level 26", won)
		}
		if g.Screen.Overlay != nil || g.Screen.OverlayBehind || len(k.guards) > 0 {
			t.Errorf("won %v: level 25's guards are left on level 26", won)
		}
	}
}
