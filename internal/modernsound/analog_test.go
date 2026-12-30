package modernsound

import (
	"math"
	"testing"
)

// The analog synth sounds, on both sides, and stops when the tune does.
func TestAnalog(t *testing.T) {
	t.Parallel()
	b := newBand()
	loud := func(frames int, parts func(f int) [analogVoices]part, synth []patch) (left, right float64) {
		for f := range frames {
			b.cue(cue{Synth: synth, At: f, Parts: parts(f)})
			for range frameSamples {
				l, r := b.next()
				if math.IsNaN(l) || math.IsNaN(r) {
					t.Fatalf("frame %d isn't a sound", f)
				}
				left, right = left+l*l, right+r*r
			}
		}
		n := float64(frames * frameSamples)
		return math.Sqrt(left / n), math.Sqrt(right / n)
	}
	notes := func(f int) [analogVoices]part { return [analogVoices]part{{440, f%16 == 0}, {330, f%32 == 0}} }
	none := func(int) [analogVoices]part { return [analogVoices]part{} }
	if l, r := loud(60, notes, bouncy); l < 0.04 || r < 0.04 || l > 0.3 || r > 0.3 {
		t.Errorf("it's %.3f loud on the left, %.3f on the right", l, r)
	}
	loud(60, none, nil)
	if l, r := loud(10, none, nil); l > 0.001 || r > 0.001 {
		t.Errorf("a second after the tune it's still %.4f, %.4f loud", l, r)
	}
}
