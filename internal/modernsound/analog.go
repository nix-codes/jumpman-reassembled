package modernsound

import "math"

// An analog synth of around 1980, for the level-start tune and others: sawtooths that
// drift out of tune, into an overdriven four-pole filter that snaps open on
// every note, no two notes quite alike. It plays the original's voices
// and nothing else, dry and quick, as the tune is.

// patch is how a voice of the synth is set.
type patch struct {
	Saws    []float64 // each sawtooth's pitch, as a multiple of the note's
	Levels  []float64
	Cut     float64 // the filter's cutoff in Hz, and with the note's pitch
	Key     float64
	Env     float64 // how far each note opens it, in octaves, and for how long
	Decay   float64
	Res     float64 // 0 to 4, where it whistles by itself
	Drive   float64
	Sustain float64 // the level a note falls to, and how fast
	Fall    float64
	Level   float64
	// Bounce plays the note again every so many frames, every other one an
	// octave up.
	Bounce int
}

// bouncy are the level-start tune's two voices: bright, brassy and short,
// over one that hops in octaves.
var bouncy = []patch{
	{Saws: []float64{1, 1.007, 2.003}, Levels: []float64{0.55, 0.5, 0.35}, Cut: 1100, Key: 2.4, Env: 2.0, Decay: 0.09, Res: 0.9, Drive: 1.3,
		Sustain: 0.38, Fall: 0.075, Level: 0.35},
	{Saws: []float64{0.5, 0.5025, 1}, Levels: []float64{0.6, 0.5, 0.25}, Cut: 350, Key: 1.6, Env: 2.8, Decay: 0.06, Res: 1.7, Drive: 1.6,
		Sustain: 0.3, Fall: 0.07, Level: 0.42, Bounce: 8},
}

// ladderFilter is four one-pole filters in a row, fed back through what
// overdrives (after Huovilainen's model of the Moog's), run at twice the
// sample rate.
type ladderFilter struct{ s, y [4]float64 }

func (f *ladderFilter) next(v, cut, res float64) float64 {
	g := 1 - math.Exp(-2*math.Pi*min(cut, 16000)/(2*Rate))
	for range 2 {
		in := math.Tanh(v - res*(f.s[3]+f.y[3])*0.5)
		f.y[3] = f.s[3]
		for i := range f.s {
			f.s[i] += g * (in - math.Tanh(f.s[i]))
			in = math.Tanh(f.s[i])
		}
	}
	return f.s[3]
}

// analogVoice is one voice of it.
type analogVoice struct {
	patch  *patch
	freq   glide
	gate   smooth
	env    float64 // the filter's envelope
	amp    float64
	accent float64
	saws   [4]osc // a patch has up to four
	drift  [4]osc
	frames int // since the tune's note started
	filter ladderFilter
}

// note takes in a frame of the tune, at frames into it.
func (v *analogVoice) note(p *patch, n part, at int, r noise) {
	v.gate.rate, v.gate.to = dt/0.012, 0
	if n.Freq == 0 {
		return
	}
	if v.patch != p {
		*v = analogVoice{patch: p, freq: glide{at: n.Freq, k: over(0.0005)}}
		for i := range v.saws { // they run free
			v.saws[i].phase, v.drift[i].phase = 0.5+0.5*r.next(), 0.5+0.5*r.next()
		}
	}
	v.gate.rate, v.gate.to = dt/0.0025, 1
	v.frames++
	if n.Start {
		v.frames = 0
	}
	v.freq.to = n.Freq
	up := p.Bounce > 0 && v.frames/p.Bounce%2 == 1
	if up {
		v.freq.to *= 2
	}
	if n.Start || p.Bounce > 0 && v.frames%p.Bounce == 0 {
		v.env, v.amp = 1, 1
		v.accent = 1 + 0.10*r.next()
		if at%32 < 2 { // on the beat
			v.accent += 0.22
		} else if up {
			v.accent -= 0.18
		}
	}
}

func (v *analogVoice) next() float64 {
	gate := v.gate.next()
	if gate == 0 {
		return 0
	}
	p := v.patch
	v.env *= 1 - dt/p.Decay
	v.amp += (p.Sustain - v.amp) * dt / p.Fall
	f := v.freq.next()
	x := 0.0
	for i, m := range p.Saws {
		x += v.saws[i].saw(f*m*(1+0.0016*v.drift[i].sine(0.31+0.17*float64(i)))) * p.Levels[i]
	}
	cut := (p.Cut + p.Key*f) * math.Exp2(p.Env*v.env*v.accent)
	return v.filter.next(x*p.Drive, cut, p.Res) * gate * v.amp * (0.6 + 0.4*v.accent) * p.Level
}

// chorus is a string synth's: two short delays, their lengths going up
// and down against each other, one to each side.
type chorus struct {
	buf  [2048]float64
	at   int
	slow osc
}

func (c *chorus) next(v float64) (left, right float64) {
	c.buf[c.at&2047] = v
	c.at++
	w := c.slow.sine(0.7)
	tap := func(ms float64) float64 {
		d := ms * Rate / 1000
		n := math.Floor(d)
		a, b := c.buf[(c.at-1-int(n))&2047], c.buf[(c.at-2-int(n))&2047]
		return a + (b-a)*(d-n)
	}
	return tap(9 + 1.8*w), tap(11 - 1.8*w)
}

// analogVoices is how many it has: a tune has a patch for each it uses.
const analogVoices = 3

// analog is its voices, through a chorus, in a small room.
type analog struct {
	voices [analogVoices]analogVoice
	chorus chorus
	room   *reverb
}

func (a *analog) next() (left, right float64) {
	one, two, three := a.voices[0].next(), a.voices[1].next(), a.voices[2].next()
	sum := one + two*0.6 + three
	cl, cr := a.chorus.next(sum)
	rl, rr := a.room.next(sum * 0.3)
	return one*0.72 + two*0.60 + cl*0.6 + rl*0.8 + three*0.52, one*0.60 + two*0.72 + cr*0.6 + rr*0.8 + three*0.85
}
