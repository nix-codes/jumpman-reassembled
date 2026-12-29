package modernsound

import (
	"math"
	"testing"

	"jumpman/internal/game"
	"jumpman/internal/input"
	"jumpman/internal/psg"
	"jumpman/internal/screen"
)

// playTaking plays a level of Jumpman's with a bomb taken every so many
// frames, by putting him on it and back: all but the last.
func playTaking(t *testing.T, level byte, frames, every int, each func(f int, g *game.Game)) {
	t.Helper()
	cart := jumpman(t)
	var in [2]input.Controller
	r, err := game.StartLevel(cart, psg.NewPSG(), &in, game.LevelPlay{Level: level, Speed: 3, Lives: 4})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Stop()
	bombs := cart.Levels[level-1].Shapes.Bombs
	var x, y byte
	for f := range frames {
		if since := f - 500; since >= 0 && since/every < len(bombs)-1 {
			j := &r.Game.Jumpman
			switch b := bombs[since/every]; since % every {
			case 0:
				x, y = j.X, j.Y
				j.X, j.Y = byte(b.X-2), byte(b.Y-2)
			case 4:
				j.X, j.Y = x, y
			}
		}
		if err := r.Frame(); err != nil {
			t.Fatal(err)
		}
		each(f, r.Game)
	}
}

// Jumpman's levels with modern sound have it all through: walking in, past
// deaths, with their bombs taken, to the last life.
func TestJumpmanCovers(t *testing.T) {
	t.Parallel()
	for level := byte(1); level <= jumpmanLevels; level++ {
		var idle, taking watcher
		playJumpman(t, level, 4000, func(f int, g *game.Game) {
			if !idle.watch(g).Covered && g.Screen.On && g.Screen.Mode == screen.Play && g.Level == level {
				t.Fatalf("frame %d of level %d has no modern sound: %v", f, level, areas(g))
			}
		})
		playTaking(t, level, 1400, 60, func(f int, g *game.Game) {
			if !taking.watch(g).Covered {
				t.Fatalf("frame %d of level %d has no modern sound: %v", f, level, areas(g))
			}
		})
	}
}

// A bomb sets off level 2's robots that wait, heard between them.
func TestJumpmanRobots(t *testing.T) {
	t.Parallel()
	var w watcher
	n := 0
	playTaking(t, 2, 560, 200, func(f int, g *game.Game) {
		for _, h := range w.watch(g).Hits {
			if h.Kind != jmRobot {
				continue
			}
			n++
			foes, sum := w.jumpman.foes, 0.0
			for _, r := range foes {
				sum += r.pan()
			}
			if want := sum / float64(len(foes)); len(foes) == 0 || math.Abs(h.Pan-want) > 0.05 {
				t.Errorf("frame %d: %d robots are set off at %.2f, want %.2f", f, len(foes), h.Pan, want)
			}
		}
	})
	if n != 1 {
		t.Errorf("the robots are set off %d times by the first bomb, want 1", n)
	}
}

// Level 3's bombs whistle, lower and lower, where they fall, and explode
// there, each once.
func TestJumpmanBombsAway(t *testing.T) {
	t.Parallel()
	var w watcher
	explosions, blasts, falls := 0, 0, 0
	was := map[int]bool{}
	freq, at := 0.0, 0.0
	playJumpman(t, 3, 2500, func(f int, g *game.Game) {
		c := w.watch(g)
		for i, b := range w.jumpman.foes {
			on := b.shown && b.pattern >= jmBombExplodes
			if on && !was[i] {
				explosions++
			}
			was[i] = on
		}
		for _, h := range c.Hits {
			if h.Kind == jmExplode {
				blasts++
				found := false
				for _, b := range w.jumpman.foes {
					found = found || b.shown && b.y > 155 && math.Abs(pan(float64(b.x)+6)-h.Pan) < 0.02
				}
				if !found {
					t.Errorf("frame %d: nothing explodes at %.2f: %+v", f, h.Pan, w.jumpman.foes)
				}
			}
		}
		if c.Bomb > 0 {
			if c.Bomb > freq*1.5 {
				falls++
			} else if c.Bomb > freq && c.BombPan == at {
				t.Errorf("frame %d: the whistle goes up from %.0f to %.0f", f, freq, c.Bomb)
			}
			if i := w.jumpman.whistling(); i >= 0 && w.jumpman.foePan(i) != c.BombPan {
				t.Errorf("frame %d: the whistle isn't where its bomb is", f)
			}
		}
		freq, at = c.Bomb, c.BombPan
	})
	if blasts != explosions || blasts < 5 || falls < 5 {
		t.Errorf("%d explosions, %d heard, %d whistles", explosions, blasts, falls)
	}
}

// Level 4's blocks fire with the bullets' sound, and it goes with them.
func TestJumpmanBlocks(t *testing.T) {
	t.Parallel()
	var w watcher
	shots, moved := 0, false
	last := 0.0
	playJumpman(t, 4, 5000, func(f int, g *game.Game) {
		c := w.watch(g)
		moved = moved || shots > 0 && c.BulletPan != last
		last = c.BulletPan
		for _, h := range c.Hits {
			if h.Kind == jmBullet {
				shots++
				b := w.jumpman.foes[w.jumpman.bullet]
				dx, dy := b.x-int(g.Jumpman.X), b.y-int(g.Jumpman.Y)
				if h.Pan != b.pan() || min(max(dx, -dx), max(dy, -dy)) > 4 {
					t.Errorf("frame %d: a shot at %.2f from a block %d, %d from him", f, h.Pan, dx, dy)
				}
			}
		}
	})
	if shots < 3 || !moved {
		t.Errorf("%d shots, moved %v", shots, moved)
	}
}

// Level 5's vampires cry as they turn on him, once they're awake.
func TestJumpmanVampires(t *testing.T) {
	t.Parallel()
	var w watcher
	cries := 0
	playTaking(t, 5, 1500, 45, func(f int, g *game.Game) {
		for _, h := range w.watch(g).Hits {
			if h.Kind != jmSqueak {
				continue
			}
			cries++
			if f < 590 {
				t.Errorf("frame %d: a vampire cries, and none is awake", f)
			}
			b := w.jumpman.foes[w.jumpman.facing(g)]
			dx, dy := b.x-int(g.Jumpman.X), b.y-int(g.Jumpman.Y)
			if h.Pan != b.pan() || min(max(dx, -dx), max(dy, -dy)) > 6 {
				t.Errorf("frame %d: a cry at %.2f from a vampire %d, %d from him", f, h.Pan, dx, dy)
			}
		}
	})
	if cries == 0 {
		t.Error("no vampire was heard")
	}
}

// The falling bomb's whistle is about as loud from top to bottom, under
// everything else, and ends.
func TestBombWhistle(t *testing.T) {
	t.Parallel()
	level := func(freq float64) float64 {
		l, _ := loudness(Ensemble, 40, func(int) cue { return cue{Bomb: freq, BombPan: 0.3} })
		return l
	}
	high, middle, low := level(5000), level(1000), level(170)
	step, _ := loudness(Ensemble, 60, func(f int) cue {
		if f > 0 {
			return cue{}
		}
		return cue{Hits: []hit{{Kind: jmExplode}}}
	})
	for _, l := range []float64{high, middle, low} {
		if !(l > 0.004) || l > step/3 {
			t.Errorf("the whistle is %.3f, %.3f and %.3f loud, an explosion %.3f", high, middle, low, step)
			break
		}
	}
	b := newBand()
	b.cue(cue{Bomb: 1000})
	for range Rate / 4 {
		b.next()
	}
	b.cue(cue{})
	for range Rate / 4 {
		b.next()
	}
	if b.bombs.level.at != 0 {
		t.Error("the whistle goes on")
	}
}
