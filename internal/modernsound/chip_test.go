package modernsound

import (
	"encoding/binary"
	"math"
	"testing"

	"jumpman/internal/game"
	"jumpman/internal/psg"
)

// heard plays cues and gives the left and right samples.
func heard(p player, frames int, c func(f int) cue) (left, right []float64) {
	for f := range frames {
		p.cue(c(f))
		for range frameSamples {
			l, r := p.next()
			left, right = append(left, l), append(right, r)
		}
	}
	return left, right
}

func rms(v []float64) float64 {
	sum := 0.0
	for _, x := range v {
		sum += x * x
	}
	return math.Sqrt(sum / float64(len(v)))
}

// at is how much of freq is in v.
func at(v []float64, freq float64) float64 {
	var a, b float64
	for i, x := range v {
		s, c := math.Sincos(2 * math.Pi * freq * float64(i) * dt)
		a, b = a+x*s, b+x*c
	}
	return 2 * math.Hypot(a, b) / float64(len(v))
}

// The chips play the tunes' notes in tune, the bass an octave down, are
// about as loud as the ensemble's synth, and stop when the tune does.
func TestChips(t *testing.T) {
	for _, k := range []Kind{SID, Saws, Sync} {
		t.Run(k.String(), func(t *testing.T) {
			t.Parallel()
			p := newPlayer(k)
			for i, freq := range []float64{440, 330} {
				p := newPlayer(k)
				l, _ := heard(p, 60, func(f int) cue {
					c := cue{}
					c.Parts[i] = part{Freq: freq, Start: f == 0}
					return c
				})
				if i == 1 {
					freq /= 2
				}
				in := at(l, freq)
				if off := max(at(l, freq*1.06), at(l, freq/1.06)); in < 0.03 || in < off*4 {
					t.Errorf("part %d: %.3f of its note, %.3f of one a semitone off", i, in, off)
				}
			}
			notes := func(f int) cue {
				return cue{Synth: bouncy, At: f, Parts: [2]part{{440, f%16 == 0}, {330, f%32 == 0}}}
			}
			l, r := heard(p, 60, notes)
			t.Logf("%.3f, %.3f loud", rms(l), rms(r))
			if a, b := rms(l), rms(r); a < 0.06 || b < 0.06 || a > 0.25 || b > 0.25 || a/b > 1.4 || b/a > 1.4 {
				t.Errorf("it's %.3f loud on the left, %.3f on the right", a, b)
			}
			none := func(int) cue { return cue{} }
			heard(p, 90, none)
			if l, _ := heard(p, 10, none); rms(l) > 0.0005 {
				t.Errorf("a second and a half after the tune it's still %.4f loud", rms(l))
			}
		})
	}
}

// Every sound known ends by itself, and none is left over.
func TestChipEffectsEnd(t *testing.T) {
	for _, k := range []Kind{SID, Saws, Sync} {
		for n := landing; n < 40; n++ {
			if n != landing && (!known(n) || n == songFall || n == songWind || n == songWind+1 || n == songBullet+1) {
				continue
			}
			if _, _, tune := tuneOf(n); tune && n != songDeath {
				continue
			}
			c := newPlayer(k).(*chip)
			l, r := heard(c, 120, func(f int) cue {
				if f > 0 {
					return cue{}
				}
				return cue{Hits: []hit{{Kind: n, Pan: 0.3, From: -0.3}}}
			})
			if rms(l) == 0 || rms(r) == 0 {
				t.Errorf("%v: effect %d isn't heard", k, n)
			}
			if len(c.shots) != 0 {
				t.Errorf("%v: effect %d goes on", k, n)
			}
			for _, x := range l {
				if math.IsNaN(x) {
					t.Fatalf("%v: effect %d isn't a sound", k, n)
				}
			}
		}
	}
}

// Another kind can be picked in the middle of a tune: it goes on in that
// one, never silent or clipped.
func TestChoose(t *testing.T) {
	t.Parallel()
	for k := range kinds {
		if named, ok := KindNamed(k.String()); !ok || named != k {
			t.Errorf("%q names %v, %v", k, named, ok)
		}
	}
	chip := psg.NewPSG()
	s := New(psg.Stream{PSG: chip, Rate: Rate})
	run(t, 1, 240, chip, func(f int, g *game.Game) {
		if f%30 == 0 {
			s.Choose(Kind(f / 30 % int(kinds)))
		}
		s.Update(g, true)
		buf := make([]byte, frameSamples*4)
		s.Read(buf)
		if f < 10 {
			return
		}
		sum := 0.0
		for i := 0; i < len(buf); i += 2 {
			v := float64(int16(binary.LittleEndian.Uint16(buf[i:]))) / 32768
			sum += v * v
			if math.Abs(v) > 0.99 {
				t.Fatalf("frame %d is clipped", f)
			}
		}
		if loud := math.Sqrt(sum / float64(len(buf)/2)); loud < 0.01 {
			t.Errorf("frame %d, in %v, is silent", f, s.playing)
		}
	})
}

// The ensemble's chaser sounds an alarm: each step holds the original's note,
// climbs as it does, and is still loud when the next is due, 15 frames on.
func TestChaserAlarm(t *testing.T) {
	t.Parallel()
	l, _ := heard(newPlayer(Ensemble), 60, func(f int) cue {
		if f%15 > 0 {
			return cue{}
		}
		return cue{Hits: []hit{{Kind: songChaser}}}
	})
	frame := func(n int) []float64 { return l[n*frameSamples : (n+1)*frameSamples] }
	for step := 0; step < 60; step += 15 {
		if hold, off := at(l[step*frameSamples:(step+4)*frameSamples], 508), at(l[step*frameSamples:(step+4)*frameSamples], 427); hold < 0.05 || hold < off*4 {
			t.Errorf("the step on frame %d starts with %.3f of its note, %.3f of the one below", step, hold, off)
		}
		if up := at(frame(step+12), 830); up < 0.04 || up < at(frame(step+12), 508)*2 {
			t.Errorf("the step on frame %d hasn't climbed: %.3f of the top", step, up)
		}
		if first, last := rms(frame(step+1)), rms(frame(step+12)); last < first/2 {
			t.Errorf("the step on frame %d falls from %.3f loud to %.3f", step, first, last)
		}
	}
}

// The ensemble's effects keep the original's notes where it's them that tell
// what happens: the bounce's zigzag, the extra life's fall, the life bonus's
// climb and the bonus's tick.
func TestEffectNotes(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name  string
		kind  int
		each  int // frames a note
		notes []float64
	}{
		{"bounce", songBounce, 2, []float64{1775, 880, 1491, 261, 1256, 311, 1055, 370, 880, 440}},
		{"extra life", songExtraLife, 4, []float64{3608, 1775, 880, 440, 220, 110}},
		{"life bonus", songLifeBonus, 3, []float64{440, 880, 1775}},
		{"bonus tick", songBonusTick, 4, []float64{1331}},
	} {
		l, r := heard(newPlayer(Ensemble), 60, func(f int) cue {
			if f > 0 {
				return cue{}
			}
			return cue{Hits: []hit{{Kind: c.kind}}}
		})
		size := c.each * frameSamples
		// On the side it's louder: between them they can cancel out.
		note := func(i int, hz float64) float64 {
			return max(at(l[i*size:(i+1)*size], hz), at(r[i*size:(i+1)*size], hz))
		}
		for i, hz := range c.notes {
			// Each is louder in its own time than in the one before.
			in := note(i, hz)
			if in < 0.02 {
				t.Errorf("%s: note %d, %.0f Hz, is %.3f loud", c.name, i, hz, in)
			}
			if i > 0 && note(i-1, hz) > in/2 {
				t.Errorf("%s: note %d, %.0f Hz, is heard before its time", c.name, i, hz)
			}
		}
	}
}
