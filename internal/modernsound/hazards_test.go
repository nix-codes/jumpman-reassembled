package modernsound

import (
	"math"
	"testing"

	"jumpman/internal/game"
	"jumpman/internal/input"
	"jumpman/internal/psg"
	"jumpman/internal/session"
)

// onBomb puts the player on one of level 10's or 11's bombs, as they've
// just appeared.
func onBomb(f int, g *game.Game) {
	if f == 320 {
		g.Jumpman.X, g.Jumpman.Y = 0x18, 0x04
	}
}

// Every level has modern sound, all through: from the walk in, past
// deaths, to the last life.
func TestCovers(t *testing.T) {
	t.Parallel()
	for level := byte(1); level <= 12; level++ {
		var w watcher
		run(t, level, 3000, psg.NewPSG(), func(f int, g *game.Game) {
			if (level == 10 || level == 11) && f < 330 {
				onBomb(f, g)
			}
			if c := w.watch(g); !c.Covered {
				t.Fatalf("frame %d of level %d has no modern sound: %v", f, level, areas(g))
			}
		})
	}
}

// The title, the menu and the high scores have the original's sound, after
// a game too.
func TestOtherScreens(t *testing.T) {
	t.Parallel()
	s, err := session.Parse("907-917:key1, 998-1004:key3, 1700-1710:keyhash")
	if err != nil {
		t.Fatal(err)
	}
	var in [2]input.Controller
	chip := psg.NewPSG()
	r := game.Start(nil, chip, &in)
	defer r.Stop()
	var w watcher
	covered := 0
	for f := range 2400 {
		in[0] = s.At(f)
		if err := r.Frame(); err != nil {
			t.Fatal(err)
		}
		c := w.watch(r.Game)
		if c.Covered {
			covered++
		}
		if c.Covered && (f < 1000 || f > 1715) {
			t.Fatalf("frame %d has modern sound", f)
		}
	}
	if covered < 600 {
		t.Errorf("only %d frames of the game have modern sound", covered)
	}
}

// Each time a hellstone lands it's heard, where it lands.
func TestStoneLands(t *testing.T) {
	t.Parallel()
	var w watcher
	heard, sounds := 0, 0
	type landing struct {
		pan float64
		y   [stoneCount]byte
		x   [stoneCount]byte
	}
	var last *landing
	run(t, 4, 760, psg.NewPSG(), func(f int, g *game.Game) {
		moved := false
		if last != nil {
			for i := range last.x {
				a := g.SpriteAttrs[firstStoneSprite+i]
				// It goes up from where it was heard.
				if a.Y < last.y[i] && pan(float64(last.x[i])+5) == last.pan {
					moved = true
				}
			}
			if moved {
				last = nil
			}
		}
		for _, p := range areas(g) {
			if p.song == songStone {
				sounds++
			}
		}
		for _, h := range w.watch(g).Hits {
			if h.Kind != songStone {
				continue
			}
			if last != nil {
				t.Errorf("frame %d: no stone bounced where the one before was heard", f)
			}
			heard++
			last = &landing{pan: h.Pan}
			for i := range last.x {
				a := g.SpriteAttrs[firstStoneSprite+i]
				last.x[i], last.y[i] = a.X, a.Y
			}
		}
	})
	if heard != sounds || heard < 20 {
		t.Errorf("%d bounces heard, of %d", heard, sounds)
	}
}

// A teleport is heard from where he was to where he comes out, and takes
// the bomb's place.
func TestTeleport(t *testing.T) {
	t.Parallel()
	var w watcher
	n, was := 0, 0.0
	run(t, 10, 440, psg.NewPSG(), func(f int, g *game.Game) {
		if f == 380 { // the marker is on the other side
			g.Jumpman.X, g.Jumpman.Y = 0x18, 0x04
		}
		before := was
		was = pan(float64(g.Jumpman.X) + 5)
		c := w.watch(g)
		for _, h := range c.Hits {
			if h.Kind != songTeleport {
				continue
			}
			n++
			if want := before; h.From != want {
				t.Errorf("he's heard leaving from %.2f, want %.2f", h.From, want)
			}
			if h.Pan != c.PlayerPan || math.Abs(h.Pan-h.From) < 0.2 {
				t.Errorf("he's heard arriving at %.2f, but he's at %.2f", h.Pan, c.PlayerPan)
			}
		}
	})
	if n != 1 {
		t.Errorf("%d teleports, want 1", n)
	}
}

// Each of the chaser's steps is heard, where it is.
func TestChaser(t *testing.T) {
	t.Parallel()
	var w watcher
	was, n := 0, 0
	run(t, 11, 700, psg.NewPSG(), func(f int, g *game.Game) {
		onBomb(f, g)
		for _, h := range w.watch(g).Hits {
			if h.Kind != songChaser {
				continue
			}
			if n > 0 && f-was < 15 { // more if he has died in between
				t.Errorf("a step on frame %d, after one on %d", f, was)
			}
			was = f
			n++
			if a := g.SpriteAttrs[chaserSprite]; h.Pan != pan(float64(a.X)+5) || a.Y > 0xC0 {
				t.Errorf("frame %d: it's heard at %.2f, but it's at %d,%d", f, h.Pan, a.X, a.Y)
			}
		}
	})
	if n < 4 {
		t.Errorf("%d steps, want some", n)
	}
}

// The wind blows from when the player appears on level 12, through deaths,
// coming and going as the original's does, from left to right.
func TestWind(t *testing.T) {
	t.Parallel()
	var w watcher
	var winds []gust
	run(t, 12, 900, psg.NewPSG(), func(f int, g *game.Game) {
		c := w.watch(g)
		if c.Wind.Level > 0 {
			winds = append(winds, c.Wind)
			if c.Wind.Freq < 1000 || math.Abs(c.Wind.Pan) > 0.75 {
				t.Errorf("frame %d: the wind is %+v", f, c.Wind)
			}
		} else if len(winds) > 0 {
			t.Fatalf("frame %d: the wind has dropped", f)
		}
	})
	if len(winds) < 600 {
		t.Fatalf("it blows for %d frames", len(winds))
	}
	strongest := 0
	for i, g := range winds[:windFrames] {
		if g.Level > winds[strongest].Level {
			strongest = i
		}
		if i > 0 && g.Pan < winds[i-1].Pan-0.02 {
			t.Errorf("%d frames in, it goes back from %.2f to %.2f", i, winds[i-1].Pan, g.Pan)
		}
	}
	if strongest < 20 || strongest > 45 || winds[0].Level > 0.4 {
		t.Errorf("a gust starts at %.2f, and is strongest after %d frames", winds[0].Level, strongest)
	}
}

// A level's bombs are counted from its own, and on level 9 from the 8 that
// are there.
func TestCountBombs(t *testing.T) {
	t.Parallel()
	var w watcher
	for _, tt := range []struct{ left, bombs int }{
		{12, 12}, {11, 12}, {0, 12 - 10}, {16, 16}, {7, 8}, {6, 8}, {14, 14}, {13, 14},
	} {
		if w.countBombs(tt.left); w.bombs != tt.bombs {
			t.Errorf("with %d left, the level has %d bombs, want %d", tt.left, w.bombs, tt.bombs)
		}
	}
}

// loudness is the loudest 50 ms of what a kind of sound plays, and its
// highest sample.
func loudness(k Kind, frames int, c func(f int) cue) (loud, peak float64) {
	b := newPlayer(k)
	const window = 3
	var sums []float64
	for f := range frames {
		b.cue(c(f))
		sum := 0.0
		for range frameSamples {
			l, r := b.next()
			sum += l*l + r*r
			peak = max(peak, math.Abs(l), math.Abs(r))
		}
		sums = append(sums, sum)
	}
	for f := range len(sums) - window {
		sum := 0.0
		for _, s := range sums[f : f+window] {
			sum += s
		}
		loud = max(loud, math.Sqrt(sum/(window*frameSamples*2)))
	}
	return loud, peak
}

// The hazards' sounds are about as loud as the player's: louder than a
// step, no louder than a bomb, which matters more. None is distorted.
func TestLoudness(t *testing.T) {
	for k := range kinds {
		t.Run(k.String(), func(t *testing.T) { testLoudness(t, k) })
	}
}

func testLoudness(t *testing.T, k Kind) {
	t.Parallel()
	one := func(kind int) (float64, float64) {
		return loudness(k, 60, func(f int) cue {
			if f > 0 {
				return cue{}
			}
			return cue{Hits: []hit{{Kind: kind, Pan: 0.5, From: -0.5}}}
		})
	}
	all := map[string]int{"step": songWalk, "climb": songClimb, "jump": songJump, "bounce": songBounce, "bomb": songBomb,
		"bullet": songBullet, "appear": songAppear, "stone": songStone, "teleport": songTeleport, "chaser": songChaser}
	louds := map[string]float64{}
	for name, kind := range all {
		loud, peak := one(kind)
		louds[name] = loud
		t.Logf("%-9s %.3f loud, peak %.2f", name, loud, peak)
		if !(peak <= 0.95) { // nor NaN
			t.Errorf("%s: the loudest sample is %.2f", name, peak)
		}
	}
	loud, peak := loudness(k, 300, func(f int) cue {
		at := float64(f%windFrames) / windFrames
		return cue{Wind: gust{Level: min(1, 0.25+at*3), Freq: 3000, Pan: at - 0.5}}
	})
	louds["wind"] = loud
	t.Logf("%-9s %.3f loud, peak %.2f", "wind", loud, peak)
	for _, name := range []string{"stone", "teleport", "chaser", "wind"} {
		if l := louds[name]; l < louds["climb"] || l > louds["bomb"] {
			t.Errorf("%s is %.3f loud, not between a climb's %.3f and a bomb's %.3f", name, l, louds["climb"], louds["bomb"])
		}
	}
}
