package modernsound

import (
	"encoding/binary"
	"math"
	"testing"

	"jumpman/internal/game"
	"jumpman/internal/psg"
)

// heard plays cues and gives the left and right samples.
func heard(p *band, frames int, c func(f int) cue) (left, right []float64) {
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

// A level's start is never silent or clipped.
func TestStartHeard(t *testing.T) {
	t.Parallel()
	chip := psg.NewPSG()
	s := New(psg.Stream{PSG: chip, Rate: Rate})
	run(t, 1, 240, chip, func(f int, g *game.Game) {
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
			t.Errorf("frame %d is silent", f)
		}
	})
}

// The chaser sounds an alarm: each step holds the original's note,
// climbs as it does, and is still loud when the next is due, 15 frames on.
func TestChaserAlarm(t *testing.T) {
	t.Parallel()
	l, _ := heard(newBand(), 60, func(f int) cue {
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

// The effects keep the original's notes where it's them that tell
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
		l, r := heard(newBand(), 60, func(f int) cue {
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
