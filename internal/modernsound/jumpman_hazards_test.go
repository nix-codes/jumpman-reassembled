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
			if i := w.jumpman.whistling(3); i >= 0 && w.jumpman.foePan(i) != c.BombPan {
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

// playSteering plays a level of Jumpman's with the joystick as steer has it.
func playSteering(t *testing.T, level byte, frames int, steer func(f int, g *game.Game) input.Controller, each func(f int, g *game.Game)) {
	t.Helper()
	var in [2]input.Controller
	r, err := game.StartLevel(jumpman(t), psg.NewPSG(), &in, game.LevelPlay{Level: level, Speed: 3, Lives: 7})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Stop()
	for f := range frames {
		if f >= 440 {
			in[0] = steer(f, r.Game)
		}
		if err := r.Frame(); err != nil {
			t.Fatal(err)
		}
		each(f, r.Game)
	}
}

// Level 6's shots go from him, and are heard as they go; a saucer that's hit
// is heard where it is, and whistles down from there, lower and lower.
func TestJumpmanInvasion(t *testing.T) {
	t.Parallel()
	var w watcher
	shots, moved, downs, whistles, last, freq := 0, false, 0, 0, 0.0, 0.0
	playSteering(t, 6, 9000, func(f int, g *game.Game) (c input.Controller) {
		if w.jumpman == nil {
			return
		}
		for _, s := range w.jumpman.foes[:2] { // towards the first that flies
			dx, dy := s.x-int(g.Jumpman.X), s.y-int(g.Jumpman.Y)
			if s.shown && s.pattern < jmSaucerFalls {
				c.Left, c.Right = dx < -12, dx > 12
				c.Up, c.Down, c.FireLeft = dy < -12, dy > 12, true
				return
			}
		}
		return
	}, func(f int, g *game.Game) {
		c := w.watch(g)
		moved = moved || shots > 0 && c.BulletPan != last
		last = c.BulletPan
		for _, h := range c.Hits {
			switch h.Kind {
			case jmBullet:
				shots++
				if s := w.jumpman.foes[w.jumpman.bullet]; s.pattern != jmSaucerShot || h.Pan != s.pan() || math.Abs(h.Pan-c.PlayerPan) > 0.15 {
					t.Errorf("frame %d: a shot at %.2f, he's at %.2f: %+v", f, h.Pan, c.PlayerPan, s)
				}
			case jmSaucer:
				downs++
				found := false
				for _, s := range w.jumpman.foes[:2] {
					found = found || s.shown && s.pattern >= jmSaucerFalls && s.pan() == h.Pan
				}
				if !found {
					t.Errorf("frame %d: no saucer is hit at %.2f: %+v", f, h.Pan, w.jumpman.foes)
				}
			}
		}
		if c.Bomb > 0 {
			if !c.BombSpins {
				t.Fatalf("frame %d: a saucer whistles as a bomb", f)
			}
			if c.Bomb > freq*1.5 {
				whistles++
			}
		}
		freq = c.Bomb
	})
	if shots < 5 || !moved || downs < 2 || whistles < 2 {
		t.Errorf("%d shots, moved %v, %d saucers down, %d whistles", shots, moved, downs, whistles)
	}
}

// Level 7's rung is heard as it's put in its place.
func TestJumpmanRung(t *testing.T) {
	t.Parallel()
	var w watcher
	var heard []int
	playSteering(t, 7, 700, func(f int, g *game.Game) (c input.Controller) {
		j := &g.Jumpman
		switch f {
		case 500: // on a bomb that gives one
			j.X, j.Y = 14-2, 76-2
		case 520: // and where the first goes
			j.X, j.Y = 122+4-1, 71
		}
		if f > 520 && len(heard) == 0 { // the ladder's column is near
			j.Y = 71
			j.X = byte(118 + f%12)
		}
		return
	}, func(f int, g *game.Game) {
		for _, h := range w.watch(g).Hits {
			if h.Kind == jmRung {
				heard = append(heard, f)
			}
		}
	})
	if len(heard) != 1 {
		t.Errorf("a rung was heard on frames %v, want once", heard)
	}
}

// Level 9's pieces of girder clunk where they fall, under the bombs taken and
// not where he is.
func TestJumpmanGirders(t *testing.T) {
	t.Parallel()
	var w watcher
	clunks := 0
	where := map[float64]bool{}
	playTaking(t, 9, 1500, 60, func(f int, g *game.Game) {
		for _, h := range w.watch(g).Hits {
			if h.Kind == jmGirder {
				clunks++
				where[h.Pan] = true
				if p := w.jumpman.foes[0]; h.Pan != p.pan() || !p.shown {
					t.Errorf("frame %d: a clunk at %.2f, the piece is at %.2f, shown %v", f, h.Pan, p.pan(), p.shown)
				}
			}
		}
	})
	if clunks < 5 || len(where) < 3 {
		t.Errorf("%d clunks in %d places", clunks, len(where))
	}
}

// Level 10's jumps each start a fire, and only they do.
func TestJumpmanFlames(t *testing.T) {
	t.Parallel()
	var w watcher
	jumps, fires, saucers := 0, 0, 0
	playSteering(t, 10, 1000, func(f int, g *game.Game) (c input.Controller) {
		if s := (f - 440) % 100; f < 800 && s >= 60 && s < 64 {
			c.Up, c.FireLeft = true, true
		}
		return
	}, func(f int, g *game.Game) {
		for _, h := range w.watch(g).Hits {
			switch h.Kind {
			case jmJump:
				jumps++
			case jmFlame:
				fires++
			case jmSaucer, jmExplode:
				saucers++
			}
		}
	})
	if jumps == 0 || fires != jumps || saucers > 0 {
		t.Errorf("%d jumps, %d fires, %d of the others with the same notes", jumps, fires, saucers)
	}
}

// Level 11's bombs squawk as they take fright, where they run from, close to
// him; and its bullets, the Atari's, are heard where they are.
func TestJumpmanRunaways(t *testing.T) {
	t.Parallel()
	var w watcher
	scares, shots, moved, last := 0, 0, false, 0.0
	stand := func(f int, g *game.Game) (c input.Controller) {
		if s := f % 200; f > 450 && s < 3 { // in the squares of some bombs, not on them
			at := [][2]byte{{30, 20}, {212, 20}, {30, 152}, {212, 152}}[f/200%4]
			g.Jumpman.X, g.Jumpman.Y = at[0], at[1]
		}
		return
	}
	playSteering(t, 11, 6000, stand, func(f int, g *game.Game) {
		c := w.watch(g)
		moved = moved || shots > 0 && c.BulletPan != last
		last = c.BulletPan
		for _, h := range c.Hits {
			switch h.Kind {
			case jmScare:
				scares++
				if math.Abs(h.Pan-c.PlayerPan) > 0.35 {
					t.Errorf("frame %d: a bomb takes fright at %.2f, he's at %.2f", f, h.Pan, c.PlayerPan)
				}
			case jmBullet:
				shots++
				if d := w.jumpman.dot; d == nil || h.Pan != d.pan() {
					t.Fatalf("frame %d: a shot at %.2f from no bullet", f, h.Pan)
				} else if dx, dy := d.x-int(g.Jumpman.X)-4, d.y-playerY(g)-5; min(max(dx, -dx), max(dy, -dy)) > 4 {
					t.Errorf("frame %d: a shot from a bullet %d, %d from him", f, dx, dy)
				}
			}
		}
	})
	if scares < 2 || shots < 2 || !moved {
		t.Errorf("%d scares, %d shots, moved %v", scares, shots, moved)
	}
}

// Level 12's robots are heard as they turn, each where it stands, and level
// 13's hailstones where they bounce.
func TestJumpmanRobotsTurnHailBounces(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		level byte
		kind  int
		least int
		is    func(jmFoe) bool
	}{
		{12, jmFork, 2, func(f jmFoe) bool { return f.still >= 4 }},
		{13, jmHail, 30, func(f jmFoe) bool { return f.turned }},
	} {
		var w watcher
		n := 0
		playTaking(t, c.level, 2500, 60, func(f int, g *game.Game) {
			for _, h := range w.watch(g).Hits {
				if h.Kind != c.kind {
					continue
				}
				n++
				low, high := 1.0, -1.0
				for _, o := range w.jumpman.foes {
					if c.is(o) {
						low, high = min(low, o.pan()), max(high, o.pan())
					}
				}
				if low > high || h.Pan < low-1e-9 || h.Pan > high+1e-9 {
					t.Errorf("level %d, frame %d: one is heard at %.2f: %+v", c.level, f, h.Pan, w.jumpman.foes)
				}
			}
		})
		if n < c.least {
			t.Errorf("level %d's were heard %d times, want %d or more", c.level, n, c.least)
		}
	}
}

// Level 14's sword is heard as he throws it and goes off with its sound, and
// a dragon it hits roars, and not he, who has the same sound as he falls.
func TestJumpmanDragons(t *testing.T) {
	t.Parallel()
	var w watcher
	throws, roars, falls, fell, moved, last := 0, 0, 0, 0, false, 0.0
	was, score := false, 0
	playSteering(t, 14, 9000, func(f int, g *game.Game) (c input.Controller) {
		if w.jumpman == nil || f%4 < 2 {
			return
		}
		for _, d := range w.jumpman.foes[:2] {
			dx, dy := d.x-int(g.Jumpman.X), d.y-int(g.Jumpman.Y)
			if d.shown && max(dy, -dy) < 14 && max(dx, -dx) < 90 {
				c.Left, c.Right, c.FireLeft = dx < 0, dx > 0, true
				return
			}
		}
		return
	}, func(f int, g *game.Game) {
		c := w.watch(g)
		moved = moved || throws > 0 && c.BulletPan != last
		last = c.BulletPan
		if c.Fall > 0 && !was {
			fell++
		}
		was = c.Fall > 0
		for _, h := range c.Hits {
			switch h.Kind {
			case jmSword:
				throws++
				if h.Pan != c.PlayerPan {
					t.Errorf("frame %d: a sword at %.2f, he's at %.2f", f, h.Pan, c.PlayerPan)
				}
			case jmDragon:
				roars++
				if now := g.Players.Cur().Score; now == score {
					t.Errorf("frame %d: a dragon roars, and he has no points for it", f)
				}
			case jmFall:
				falls++
			}
		}
		score = g.Players.Cur().Score
	})
	if throws < 3 || !moved || roars < 1 || falls != fell || falls == 0 {
		t.Errorf("%d throws, moved %v, %d roars, %d falls heard of %d", throws, moved, roars, falls, fell)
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
