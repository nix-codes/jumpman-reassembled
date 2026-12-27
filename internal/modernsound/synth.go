package modernsound

import (
	"math"
	"math/rand/v2"
)

// The parts sounds are made of. Each gives a sample at a time.

const dt = 1.0 / Rate

// smooth is a value that moves in a line to where it's to be, rate a
// sample at most.
type smooth struct{ at, to, rate float64 }

func (s *smooth) next() float64 {
	if s.at < s.to {
		s.at = min(s.to, s.at+s.rate)
	} else if s.at > s.to {
		s.at = max(s.to, s.at-s.rate)
	}
	return s.at
}

// glide is a value that moves to where it's to be, fast at first, by k of
// what's left a sample.
type glide struct{ at, to, k float64 }

func (g *glide) next() float64 {
	g.at += (g.to - g.at) * g.k
	return g.at
}

// over is a glide's k for getting most of the way in t seconds.
func over(t float64) float64 { return 1 - math.Exp(-dt/t) }

// osc is an oscillator, at a phase from 0 to 1.
type osc struct{ phase float64 }

func (o *osc) step(freq float64) float64 {
	p := o.phase
	o.phase += freq * dt
	o.phase -= math.Floor(o.phase)
	return p
}

func (o *osc) sine(freq float64) float64 { return math.Sin(2 * math.Pi * o.step(freq)) }

// saw is a sawtooth, its jump rounded off (PolyBLEP) so that it doesn't
// alias.
func (o *osc) saw(freq float64) float64 {
	p, d := o.step(freq), freq*dt
	v := 2*p - 1
	switch {
	case p < d:
		x := p / d
		v -= x + x - x*x - 1
	case p > 1-d:
		x := (p - 1) / d
		v -= x*x + x + x + 1
	}
	return v
}

// noise is white noise. It's the same on every run.
type noise struct{ r *rand.Rand }

func (n noise) next() float64 { return n.r.Float64()*2 - 1 }

// filter is a state variable filter, 12 dB an octave: q is how much it
// rings at its cutoff, from 0.5.
type filter struct {
	cut, q   float64
	g, k, a  float64
	ic1, ic2 float64
	low, mid float64
	high     float64
}

func (f *filter) step(v, cut, q float64) {
	if math.Abs(cut-f.cut) > 0.003*cut || q != f.q {
		f.cut, f.q = cut, q
		f.g = math.Tan(math.Pi * min(cut, Rate*0.45) * dt)
		f.k = 1 / q
		f.a = 1 / (1 + f.g*(f.g+f.k))
	}
	v3 := v - f.ic2
	f.mid = f.a * (f.ic1 + f.g*v3)
	f.low = f.ic2 + f.g*f.mid
	f.ic1 = 2*f.mid - f.ic1
	f.ic2 = 2*f.low - f.ic2
	f.high = v - f.k*f.mid - f.low
}

func (f *filter) lowpass(v, cut, q float64) float64  { f.step(v, cut, q); return f.low }
func (f *filter) highpass(v, cut, q float64) float64 { f.step(v, cut, q); return f.high }

// bandpass is 1 at its middle, whatever q is.
func (f *filter) bandpass(v, cut, q float64) float64 { f.step(v, cut, q); return f.mid * f.k }

// strike is an envelope that comes up in attack seconds and dies away, to
// a third every decay seconds.
func strike(t, attack, decay float64) float64 {
	if t < attack {
		return t / attack
	}
	return math.Exp(-(t - attack) / decay)
}

// swell is an envelope that rises and falls over length seconds.
func swell(t, length float64) float64 {
	if t < 0 || t > length {
		return 0
	}
	s := math.Sin(math.Pi * t / length)
	return s * s
}

// midi is a MIDI note number's pitch in Hz.
func midi(n int) float64 { return 440 * math.Pow(2, float64(n-69)/12) }

// delayLine gives back what went into it, later.
type delayLine struct {
	buf []float64
	at  int
}

func newDelay(samples int) delayLine { return delayLine{buf: make([]float64, samples)} }

func (d *delayLine) read() float64 { return d.buf[d.at] }
func (d *delayLine) write(v float64) {
	d.buf[d.at] = v
	if d.at++; d.at == len(d.buf) {
		d.at = 0
	}
}

// reverb is a large, dark hall: eight delays feeding each other, each
// losing its top as it goes round.
type reverb struct {
	pre    delayLine
	spread [3]delayLine // smears what comes in
	lines  [8]delayLine
	gain   [8]float64
	damp   [8]float64
	low    float64 // what's too low for the hall
}

// hallTime is how long the hall takes to go quiet (by 60 dB), in seconds.
const hallTime = 2.6

// newReverb is a hall, or something smaller: size is 1 for the hall, and
// time how long it takes to go quiet.
func newReverb(size, time float64) *reverb {
	r := &reverb{pre: newDelay(int(Rate * 0.022 * size))}
	for i, n := range []int{241, 557, 1103} {
		r.spread[i] = newDelay(int(float64(n) * size))
	}
	for i, n := range []int{1613, 1949, 2311, 2707, 3181, 3617, 4099, 4591} {
		n := int(float64(n) * size)
		r.lines[i] = newDelay(n)
		r.gain[i] = math.Pow(10, -3*float64(n)/Rate/time)
	}
	return r
}

func (r *reverb) next(in float64) (left, right float64) {
	v := r.pre.read()
	r.pre.write(in)
	r.low += (v - r.low) * 0.014 // about 110 Hz
	v -= r.low
	for i := range r.spread {
		d := &r.spread[i]
		was := d.read()
		into := v + 0.6*was
		d.write(into)
		v = was - 0.6*into
	}
	var out [8]float64
	sum := 0.0
	for i := range r.lines {
		r.damp[i] += (r.lines[i].read() - r.damp[i]) * 0.42
		out[i] = r.damp[i] * r.gain[i]
		sum += out[i]
	}
	for i := range r.lines {
		r.lines[i].write(v + out[i] - sum/4)
	}
	return (out[0] - out[2] + out[4] - out[6]) * 0.5, (out[1] - out[3] + out[5] - out[7]) * 0.5
}
