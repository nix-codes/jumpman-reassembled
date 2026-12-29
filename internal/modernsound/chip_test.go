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
