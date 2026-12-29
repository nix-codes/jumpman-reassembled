package modernsound

import "math"

// chip plays everything the way the Commodore 64's SID does: sawtooths,
// pulses and noise, each through an envelope and a filter that rings,
// changing 60 times a second. It plays the original's own notes, the
// effects' too, and adds no harmony, no drone and no hall. Unlike a SID it
// has as many voices as it needs, so no sound cuts off another.
type chip struct {
	style *style
	tune  [2]chipVoice // the tune's parts
	fall  chipVoice
	wind  chipVoice
	shots []*chipVoice
	foot  bool
	claw  bool
	echo  [2]delayLine
}

// style is what the kinds of chip differ in.
type style struct {
	Lead, Bass       instrument
	HopBass          instrument // under the level's start, hopping in octaves
	DeadLead         instrument // the funeral march
	Effect           instrument // what effects start from
	Echo             float64    // how much of the lead comes back from the sides
	Level, EffectVol float64
}

// wave is what a voice's oscillators give.
type wave int

const (
	saw wave = iota
	pulse
	triangle
	hiss // noise, its rate 16 times the pitch, as a SID's
)

// copyOf is one of a voice's oscillators: its pitch as a multiple of the
// note's, its level, and how far to the side it is.
type copyOf struct{ Mul, Level, Side float64 }

// instrument is how a voice sounds.
type instrument struct {
	Wave   wave
	Copies []copyOf

	Attack, Decay, Sustain, Release float64 // in seconds, but for Sustain, a level

	Width, WidthMove float64 // a pulse's, 0 to 1, and how far it moves to and fro

	Cut, Key float64 // the filter's cutoff in Hz, and with the note's pitch
	Env      float64 // how far a note opens it, in octaves, and for how long
	EnvDecay float64
	Q        float64

	// Sync is how many times faster than the note the sawtooth runs that the
	// note's pitch keeps restarting, and SyncEnv how much more as it starts.
	// 0 for none.
	Sync, SyncEnv float64

	Kick    float64 // the pitch of a note's first moment, as a multiple; 0 for none
	Vibrato float64 // how deep, once a note has been held a while
	Hop     int     // plays the note again every so many frames, every other one an octave up
	Level   float64
}

var single = []copyOf{{1, 1, 0}}

// The three styles. The leads are bright: the filter opens far above the
// note and closes to where a sawtooth is still one.
var (
	sidStyle = style{
		Lead: instrument{Wave: saw, Copies: single, Attack: 0.002, Decay: 0.16, Sustain: 0.55, Release: 0.035,
			Cut: 1700, Key: 3, Env: 1.6, EnvDecay: 0.08, Q: 1.8, Vibrato: 0.006, Level: 0.26},
		Bass: instrument{Wave: pulse, Copies: []copyOf{{0.5, 1, 0}}, Width: 0.32, WidthMove: 0.16, Attack: 0.002, Decay: 0.20, Sustain: 0.6, Release: 0.04,
			Cut: 500, Key: 3, Env: 2.2, EnvDecay: 0.07, Q: 2.2, Kick: 4, Level: 0.26},
		HopBass: instrument{Wave: saw, Copies: []copyOf{{0.5, 1, 0}}, Attack: 0.001, Decay: 0.07, Sustain: 0.35, Release: 0.02,
			Cut: 600, Key: 3, Env: 2.6, EnvDecay: 0.05, Q: 2.4, Kick: 4, Hop: 8, Level: 0.34},
		DeadLead: instrument{Wave: pulse, Copies: single, Width: 0.25, WidthMove: 0.18, Attack: 0.004, Decay: 0.3, Sustain: 0.6, Release: 0.08,
			Cut: 1200, Key: 2, Env: 1, EnvDecay: 0.15, Q: 1.4, Vibrato: 0.009, Level: 0.21},
		Effect: instrument{Copies: single, Attack: 0.001, Decay: 0.10, Sustain: 0.45, Release: 0.02, Width: 0.35,
			Cut: 2500, Key: 3, Env: 1.2, EnvDecay: 0.05, Q: 1.5, Level: 1},
		Level: 1, EffectVol: 1,
	}

	sawsStyle = style{
		Lead: instrument{Wave: saw, Copies: []copyOf{{1, 0.8, 0}, {1.0065, 0.33, -0.7}, {0.9935, 0.33, 0.7}, {2.003, 0.22, 0}}, Attack: 0.002, Decay: 0.20, Sustain: 0.6, Release: 0.05,
			Cut: 3200, Key: 4, Env: 1.5, EnvDecay: 0.10, Q: 1.0, Vibrato: 0.004, Level: 0.25},
		Bass: instrument{Wave: saw, Copies: []copyOf{{0.5, 0.7, 0}, {0.503, 0.45, 0.5}, {0.497, 0.45, -0.5}}, Attack: 0.002, Decay: 0.2, Sustain: 0.6, Release: 0.04,
			Cut: 900, Key: 4, Env: 2.0, EnvDecay: 0.08, Q: 1.3, Kick: 4, Level: 0.27},
		HopBass: instrument{Wave: saw, Copies: []copyOf{{0.5, 0.7, 0}, {0.503, 0.45, 0.5}, {0.497, 0.45, -0.5}}, Attack: 0.001, Decay: 0.08, Sustain: 0.35, Release: 0.02,
			Cut: 1000, Key: 4, Env: 2.2, EnvDecay: 0.05, Q: 1.5, Kick: 4, Hop: 8, Level: 0.33},
		DeadLead: instrument{Wave: saw, Copies: []copyOf{{1, 0.8, 0}, {1.005, 0.33, -0.7}, {0.995, 0.33, 0.7}, {0.5, 0.35, 0}}, Attack: 0.006, Decay: 0.35, Sustain: 0.65, Release: 0.10,
			Cut: 1500, Key: 2, Env: 1, EnvDecay: 0.2, Q: 1.0, Vibrato: 0.006, Level: 0.23},
		Effect: instrument{Copies: []copyOf{{1, 0.7, 0}, {1.008, 0.4, -0.5}, {0.992, 0.4, 0.5}}, Attack: 0.001, Decay: 0.12, Sustain: 0.45, Release: 0.03, Width: 0.4,
			Cut: 3500, Key: 4, Env: 1.2, EnvDecay: 0.05, Q: 1.0, Level: 1},
		Echo: 0.26, Level: 1, EffectVol: 1,
	}

	syncStyle = style{
		Lead: instrument{Wave: saw, Copies: []copyOf{{1, 0.8, 0}, {1.004, 0.35, 0.6}}, Attack: 0.002, Decay: 0.18, Sustain: 0.55, Release: 0.04,
			Cut: 4500, Key: 3, Env: 0.8, EnvDecay: 0.10, Q: 0.9, Sync: 1.5, SyncEnv: 2.6, Vibrato: 0.004, Level: 0.26},
		Bass: instrument{Wave: saw, Copies: []copyOf{{0.5, 1, 0}}, Attack: 0.002, Decay: 0.2, Sustain: 0.6, Release: 0.04,
			Cut: 1000, Key: 4, Env: 1.8, EnvDecay: 0.08, Q: 1.6, Sync: 1.0, SyncEnv: 2.0, Level: 0.30},
		HopBass: instrument{Wave: saw, Copies: []copyOf{{0.5, 1, 0}}, Attack: 0.001, Decay: 0.08, Sustain: 0.35, Release: 0.02,
			Cut: 1100, Key: 4, Env: 2.0, EnvDecay: 0.05, Q: 1.8, Sync: 1.0, SyncEnv: 2.4, Hop: 8, Level: 0.36},
		DeadLead: instrument{Wave: saw, Copies: []copyOf{{1, 0.8, 0}, {0.5, 0.4, 0}}, Attack: 0.004, Decay: 0.3, Sustain: 0.6, Release: 0.08,
			Cut: 2200, Key: 2, Env: 0.8, EnvDecay: 0.2, Q: 1.0, Sync: 1.25, SyncEnv: 0.9, Vibrato: 0.007, Level: 0.24},
		Effect: instrument{Copies: single, Attack: 0.001, Decay: 0.11, Sustain: 0.45, Release: 0.02, Width: 0.3,
			Cut: 4000, Key: 3, Env: 1, EnvDecay: 0.05, Q: 1.0, Sync: 1.5, SyncEnv: 2.0, Level: 1},
		Echo: 0.16, Level: 1, EffectVol: 1,
	}
)

func newChip(s *style) *chip {
	c := &chip{style: s, echo: [2]delayLine{newDelay(Rate * 16 / 100), newDelay(Rate * 16 / 100)}}
	c.fall.ins = s.Effect
	c.fall.ins.Vibrato, c.fall.ins.Sustain, c.fall.ins.Release = 0.012, 0.8, 0.08
	c.wind.ins = instrument{Wave: hiss, Copies: single, Attack: 0.05, Decay: 0.1, Sustain: 1, Release: 0.3, Key: 5, Q: 3.5}
	return c
}

// cue takes in a frame.
func (c *chip) cue(q cue) {
	for i := range c.tune {
		ins := &c.style.Lead
		switch {
		case i == 1 && q.Synth != nil:
			ins = &c.style.HopBass
		case i == 1:
			ins = &c.style.Bass
		case q.Mood == grave:
			ins = &c.style.DeadLead
		}
		c.tune[i].note(ins, q.Parts[i])
		c.tune[i].pan.at, c.tune[i].pan.to = 0.12*float64(2*i-1), 0.12*float64(2*i-1)
	}
	for _, s := range c.shots {
		if s.follow {
			s.pan.to = q.BulletPan
		}
	}
	for _, h := range q.Hits {
		c.hit(h)
	}
	c.fall.ins.Level = 0.13 * c.style.EffectVol
	c.fall.hold(q.Fall, q.PlayerPan)
	if q.Wind.Level > 0 {
		c.wind.ins.Level = 0.27 * q.Wind.Level * c.style.EffectVol
	}
	hz := 0.0
	if q.Wind.Level > 0 {
		hz = q.Wind.Freq / 5
	}
	c.wind.hold(hz, q.Wind.Pan)
}

// next is its next sample.
func (c *chip) next() (left, right float64) {
	var echo float64
	for i := range c.tune {
		l, r := c.tune[i].next()
		left, right = left+l, right+r
		if i == 0 {
			echo = (l + r) * 0.5 * c.style.Echo
		}
	}
	for _, v := range [...]*chipVoice{&c.fall, &c.wind} {
		l, r := v.next()
		left, right = left+l, right+r
	}
	kept := c.shots[:0]
	for _, s := range c.shots {
		l, r := s.next()
		left, right = left+l, right+r
		if !s.done() {
			kept = append(kept, s)
		}
	}
	clear(c.shots[len(kept):])
	c.shots = kept

	// The echo goes from side to side.
	el, er := c.echo[0].read(), c.echo[1].read()
	c.echo[0].write(echo + er*0.35)
	c.echo[1].write(el * 0.8)
	return (left + el) * c.style.Level, (right + er) * c.style.Level
}

// tick is some frames of an effect: what it gives, and how loud. Pan is
// how far it is from where the effect is.
type tick struct {
	Wave   wave
	Hz     float64
	Frames int
	Vol    float64
	Pan    float64
}

// chipVoice is an oscillator, or a few in unison, with their envelope and
// filter.
type chipVoice struct {
	ins    instrument
	score  []tick // an effect's, or nil for notes held from outside
	kind   int    // the effect
	left   int    // samples left of the score's tick
	follow bool   // it goes where the bullet does
	hz     float64
	wave   wave
	vol    glide
	home   float64 // where the effect is
	pan    glide

	gate   bool
	rising bool
	level  float64 // the envelope's
	age    float64 // seconds into the note
	frames int
	held   float64 // the note, when it hops

	master [4]float64 // the oscillators' phases, and those they restart
	slave  [4]float64
	bits   uint32 // the noise's shift register
	step   int
	value  float64
	slow   osc
	filter [2]filter
}

// strike starts a note at the start of its envelope.
func (v *chipVoice) strike() { v.gate, v.rising, v.age = true, true, 0 }

// note takes in a frame of a tune's part.
func (v *chipVoice) note(ins *instrument, p part) {
	v.vol = glide{at: 1, to: 1}
	if p.Freq == 0 {
		v.gate = false
		return
	}
	start := p.Start || !v.gate
	v.ins, v.wave, v.hz = *ins, ins.Wave, p.Freq
	v.frames++
	if start {
		v.frames = 0
	}
	if v.ins.Hop > 0 {
		if v.frames/v.ins.Hop%2 == 1 {
			v.hz *= 2
		}
		start = start || v.frames%v.ins.Hop == 0
	}
	if start {
		v.strike()
	}
}

// hold plays hz for as long as it isn't 0.
func (v *chipVoice) hold(hz, pan float64) {
	v.vol = glide{at: 1, to: 1}
	v.pan.k, v.pan.to = over(0.03), pan
	if hz == 0 {
		v.gate = false
		return
	}
	v.wave, v.hz = v.ins.Wave, hz
	if !v.gate {
		if v.level < 0.01 {
			v.pan.at = pan
		}
		v.strike()
	}
}

// read takes the score's next tick.
func (v *chipVoice) read() {
	if len(v.score) == 0 {
		v.gate = false
		return
	}
	t := v.score[0]
	v.score = v.score[1:]
	v.left = t.Frames * frameSamples
	v.wave, v.hz, v.vol.to = t.Wave, t.Hz, t.Vol
	if !v.follow {
		v.pan.to = v.home + t.Pan
	}
}

func (v *chipVoice) done() bool { return !v.gate && v.level == 0 }

// blep rounds off a sawtooth's jump at phase p, with d of phase a step.
func blep(p, d float64) float64 {
	switch {
	case p < d:
		x := p / d
		return x + x - x*x - 1
	case p > 1-d:
		x := (p - 1) / d
		return x*x + x + x + 1
	}
	return 0
}

func sawAt(p, d float64) float64 { return 2*p - 1 - blep(p, d) }

// oversampling is how many steps the oscillators take a sample.
const oversampling = 4

// tone is a sample of oscillator i at freq, synced ratio times faster if
// ratio isn't 0.
func (v *chipVoice) tone(i int, freq, ratio, width float64) float64 {
	d := freq * dt / oversampling
	sum := 0.0
	for range oversampling {
		v.master[i] += d
		wrapped := v.master[i] >= 1
		v.master[i] -= math.Floor(v.master[i])
		p := v.master[i]
		switch {
		case v.wave == pulse:
			q := p + 1 - width
			q -= math.Floor(q)
			sum += (sawAt(p, d) - sawAt(q, d) + 1 - 2*width) * -0.6
		case v.wave == triangle:
			sum += 1 - 4*math.Abs(p-0.5)
		case ratio > 0:
			v.slave[i] += d * ratio
			v.slave[i] -= math.Floor(v.slave[i])
			if wrapped {
				v.slave[i] = p * ratio
				v.slave[i] -= math.Floor(v.slave[i])
			}
			sum += sawAt(v.slave[i], d*ratio)
		default:
			sum += sawAt(p, d)
		}
	}
	return sum / oversampling
}

// noise is a sample of the shift register's noise, as a SID makes it.
func (v *chipVoice) noise(freq float64) float64 {
	if v.bits == 0 {
		v.bits = 0x7FFFF8
	}
	v.master[0] += freq * dt * 16
	for ; v.master[0] >= 1; v.master[0]-- {
		v.bits = (v.bits<<1 | (v.bits>>22^v.bits>>17)&1) & 0x7FFFFF
		b := v.bits
		n := b>>20&1<<7 | b>>18&1<<6 | b>>14&1<<5 | b>>11&1<<4 | b>>9&1<<3 | b>>5&1<<2 | b>>2&1<<1 | b&1
		v.value = float64(n)/127.5 - 1
	}
	return v.value
}

func (v *chipVoice) next() (left, right float64) {
	if v.done() {
		return 0, 0
	}
	if v.score != nil && v.gate {
		if v.left == 0 {
			v.read()
		}
		v.left--
	}
	in := &v.ins
	switch {
	case !v.gate:
		if v.level *= 1 - dt/in.Release; v.level < 0.0003 {
			v.level = 0
			return 0, 0
		}
	case v.rising:
		if v.level += dt / in.Attack; v.level >= 1 {
			v.level, v.rising = 1, false
		}
	default:
		v.level += (in.Sustain - v.level) * dt / in.Decay
	}
	v.age += dt
	f := v.hz
	if in.Kick > 0 && v.age < 0.006 {
		f *= in.Kick
	}
	slow := v.slow.sine(5.6)
	f *= 1 + in.Vibrato*slow*min(1, max(0, v.age-0.2)*5)
	if v.wave == hiss {
		x := v.noise(f)
		left, right = x, x
	} else {
		ratio := 0.0
		if in.Sync > 0 {
			ratio = in.Sync + in.SyncEnv*math.Exp(-v.age/0.12)
		}
		width := in.Width + in.WidthMove*math.Sin(v.age*4)
		for i, c := range in.Copies {
			x := v.tone(i, f*c.Mul, ratio, width) * c.Level
			left += x * (1 - c.Side)
			right += x * (1 + c.Side)
		}
	}
	level := v.level * v.vol.next() * in.Level
	a := (max(-1, min(1, v.pan.next())) + 1) * math.Pi / 4
	if in.Key > 0 {
		cut := min(16000, (in.Cut+in.Key*f)*math.Exp2(in.Env*math.Exp(-v.age/max(in.EnvDecay, 0.001))))
		if v.wave == hiss && in.Cut == 0 { // the wind: air at a pitch
			left, right = v.filter[0].bandpass(left, cut, in.Q)*2, v.filter[1].bandpass(right, cut, in.Q)*2
		} else if v.wave != hiss {
			left, right = v.filter[0].lowpass(left, cut, in.Q), v.filter[1].lowpass(right, cut, in.Q)
		}
	}
	// A little overdriven, as the chip's filter is.
	left, right = math.Tanh(left*1.2)/1.2, math.Tanh(right*1.2)/1.2
	return left * level * math.Cos(a) * math.Sqrt2, right * level * math.Sin(a) * math.Sqrt2
}
