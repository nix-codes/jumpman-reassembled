package modernsound

import (
	"math"
	"math/rand/v2"
)

// band is everything that plays, and the hall it plays in.
type band struct {
	noise  noise
	shots  []*shot
	soon   []soon
	foot   bool
	lead   voice
	low    voice
	chords []*pads
	fall   whistle
	bombs  bombWhistle
	draw   scramble
	hum    hum
	melt   melting
	wind   wind
	drone  drone
	analog analog
	ducked glide // what the drone's turned down to
	bullet glide // where the bullet is
	hall   *reverb
	echo   [2]delayLine
	soft   [2]filter // takes the edge off the echo
}

// soon is something to do in left samples.
type soon struct {
	left int
	do   func()
}

func newBand() *band {
	return &band{
		noise:  noise{rand.New(rand.NewPCG(1, 2))},
		ducked: glide{at: 1, to: 1, k: over(0.9)},
		bullet: glide{k: over(0.03)},
		hall:   newReverb(1, hallTime),
		analog: analog{room: newReverb(0.31, 0.5)},
		echo:   [2]delayLine{newDelay(Rate * 32 / 100), newDelay(Rate * 32 / 100)},
	}
}

// later does something in t seconds.
func (b *band) later(t float64, do func()) {
	b.soon = append(b.soon, soon{int(t * Rate), do})
}

// duck turns the drone down to level for a moment, so that what matters
// is heard over it.
func (b *band) duck(level float64) { b.ducked.at = min(b.ducked.at, level) }

// cue takes in a frame.
func (b *band) cue(c cue) {
	b.bullet.to = c.BulletPan
	for _, h := range c.Hits {
		if h.Kind == songBullet {
			b.bullet.at = h.Pan
		}
		b.hit(h)
	}
	for i := range b.analog.voices {
		v := &b.analog.voices[i]
		if i >= len(c.Synth) {
			v.note(nil, part{}, 0, b.noise)
			continue
		}
		v.note(&c.Synth[i], c.Parts[i], c.At, b.noise)
		c.Parts[i] = part{} // not the ensemble's
	}
	b.lead.note(c.Parts[0], c.Mood)
	b.low.note(c.Parts[1], c.Mood)
	if c.Chord != nil {
		for _, p := range b.chords {
			p.let = true
		}
		if len(c.Chord.Notes) > 0 {
			b.chords = append(b.chords, newPads(c.Chord))
		}
		if c.Chord.Drum > 0 {
			b.drum(c.Chord.Drum, midi(c.Chord.Root))
		}
		b.duck(0.45)
	} else if c.Synth == nil && c.Parts == ([analogVoices]part{}) {
		for _, p := range b.chords { // no tune, or it was cut short
			p.let = true
		}
	}
	b.fall.freq.to, b.fall.on = c.Fall, c.Fall > 0
	b.fall.pan = c.PlayerPan
	b.bombs.at(c.Bomb, c.BombPan)
	if c.Bomb > 0 {
		b.bombs.spins = c.BombSpins
	}
	b.draw.at(c.Draw)
	b.hum.on = c.Hum
	b.melt.at(c.Melt.Freq, c.Melt.Level)
	b.wind.gust(c.Wind)
	b.drone.level.to = 0
	if c.Drone {
		b.drone.level.to = 1
	}
	b.drone.calm.to = c.Calm
	b.drone.key = math.Exp2(c.Key / 12)
}

// drum is a big drum, tuned to the chord.
func (b *band) drum(level, freq float64) {
	var skin osc
	var stick filter
	b.play(0.34*level, 0, 0.35, 1.6, func(t float64) float64 {
		return math.Tanh(1.4*skin.sine(freq*(1+0.9*math.Exp(-t/0.03))))*strike(t, 0.002, 0.26) +
			stick.lowpass(b.noise.next(), 700, 0.7)*strike(t, 0.001, 0.02)*0.8
	})
}

// next is the band's next sample.
func (b *band) next() (left, right float64) {
	for i := 0; i < len(b.soon); i++ {
		if b.soon[i].left--; b.soon[i].left <= 0 {
			do := b.soon[i].do
			b.soon = append(b.soon[:i], b.soon[i+1:]...)
			i--
			do()
		}
	}

	var hall, echo float64
	bullet := b.bullet.next()
	kept := b.shots[:0]
	for _, s := range b.shots {
		t := float64(s.at) * dt
		if t >= s.length {
			continue
		}
		kept = append(kept, s)
		if s.follow && s.at%32 == 0 {
			s.place(math.Hypot(s.left, s.right), bullet)
		}
		s.at++
		v := s.wave(t) * min(1, (s.length-t)*200) // no click at the end
		left += v * s.left
		right += v * s.right
		hall += v * s.wet * (s.left + s.right) * 0.7
	}
	clear(b.shots[len(kept):])
	b.shots = kept

	lead := b.lead.next(false) * 0.17
	low := b.low.next(true) * 0.19
	left += lead*0.75 + low*0.66
	right += lead*0.66 + low*0.75
	hall += lead*0.5 + low*0.18
	echo += lead * 0.32

	chords := b.chords[:0]
	for _, p := range b.chords {
		if p.level.at == 0 && p.let {
			continue
		}
		chords = append(chords, p)
		l, r := p.next()
		left += l
		right += r
		hall += (l + r) * 0.4
	}
	clear(b.chords[len(chords):])
	b.chords = chords

	if v := b.fall.next(b.noise) * 0.16; v != 0 {
		a := (b.fall.pan + 1) * math.Pi / 4
		left += v * math.Cos(a)
		right += v * math.Sin(a)
		hall += v * 0.4
	}

	fl, fr := b.bombs.next(b.noise)
	left += fl * 0.12
	right += fr * 0.12
	hall += (fl + fr) * 0.04

	dl, dr := b.draw.next()
	left += dl * 0.15
	right += dr * 0.15
	hall += (dl + dr) * 0.05

	if v := b.hum.next(b.noise) * 0.30; v != 0 {
		left += v
		right += v
		hall += v * 0.35
	}

	ml, mr := b.melt.next(b.noise)
	left += ml * 1.35
	right += mr * 1.35
	hall += (ml + mr) * 0.16

	wl, wr := b.wind.next(b.noise)
	left += wl
	right += wr
	hall += (wl + wr) * 0.2

	l, r := b.drone.next(b.noise)
	duck := b.ducked.next()
	left += l * duck
	right += r * duck
	hall += (l + r) * 0.15 * duck

	// The echo goes from side to side.
	el, er := b.echo[0].read(), b.echo[1].read()
	b.echo[0].write(b.soft[0].lowpass(echo+er*0.42, 2400, 0.6))
	b.echo[1].write(b.soft[1].lowpass(el*0.80, 2400, 0.6))
	left += el
	right += er
	hall += (el + er) * 0.3

	hl, hr := b.hall.next(hall)
	al, ar := b.analog.next()
	return left + hl*0.62 + al, right + hr*0.62 + ar
}

// voice plays one part of a tune: the lead, or the low one, which has a
// note an octave down with it.
type voice struct {
	freq   glide
	level  smooth
	age    float64 // seconds into the note
	saws   [3]osc
	sub    osc
	wave   osc // the vibrato's
	filter filter
	mood   mood
}

func (v *voice) note(p part, m mood) {
	if p.Freq == 0 {
		v.level.to, v.level.rate = 0, dt/0.22
		return
	}
	if v.freq.k == 0 {
		v.freq.k = over(0.012)
	}
	if v.level.at < 0.05 {
		v.freq.at = p.Freq // it doesn't slide in from nowhere
	}
	v.freq.to, v.mood = p.Freq, m
	if p.Start {
		v.age = 0
		v.level.at *= 0.55
	}
	v.level.to, v.level.rate = 1, dt/0.018
	if m == grave {
		v.level.rate = dt / 0.045
	}
}

func (v *voice) next(low bool) float64 {
	level := v.level.next()
	if level == 0 {
		return 0
	}
	v.age += dt
	f := v.freq.next()
	f *= 1 + 0.0045*min(1, max(0, v.age-0.18)*4)*v.wave.sine(5.3)
	x := (v.saws[0].saw(f) + v.saws[1].saw(f*1.0042) + v.saws[2].saw(f*0.9957)) / 3
	open := 1.0
	if v.mood == grave {
		open = 0.45
	}
	bite := math.Exp(-v.age / 0.16)
	if low {
		x = x*0.6 + v.sub.sine(f/2)*0.75
		return v.filter.lowpass(x, 420+f*open+900*open*bite, 0.7) * level
	}
	return v.filter.lowpass(x, 700+f*1.6*open+3200*open*bite, 0.8) * level * (0.78 + 0.22*bite)
}

// pads are a chord held on strings.
type pads struct {
	notes []pad
	level smooth
	let   bool // it's let go
}

type pad struct {
	freq  float64
	a, b  osc
	left  filter
	right filter
}

func newPads(c *chord) *pads {
	p := &pads{level: smooth{to: 1, rate: dt / 0.16}}
	for i, n := range append([]int{c.Root + 12}, c.Notes...) {
		o := pad{freq: midi(n)}
		// Apart from the start, so that they don't beat together.
		o.a.phase, o.b.phase = math.Mod(float64(i)*0.37, 1), math.Mod(float64(i)*0.61+0.3, 1)
		p.notes = append(p.notes, o)
	}
	return p
}

func (p *pads) next() (left, right float64) {
	if p.let {
		p.level.to, p.level.rate = 0, dt/0.5
	}
	level := p.level.next() * 0.055
	for i := range p.notes {
		n := &p.notes[i]
		a, b := n.a.saw(n.freq*0.9975), n.b.saw(n.freq*1.0028)
		left += n.left.lowpass(a+b*0.35, 1150, 0.6)
		right += n.right.lowpass(b+a*0.35, 1150, 0.6)
	}
	return left * level, right * level
}

// whistle is the air going by as he falls, at the original's whistle's
// pitch.
type whistle struct {
	on    bool
	freq  glide
	level smooth
	pan   float64
	tone  osc
	shake osc
	air   filter
}

func (w *whistle) next(n noise) float64 {
	w.level.to, w.level.rate = 0, dt/0.12
	if w.on {
		w.level.to, w.level.rate = 1, dt/0.06
	}
	level := w.level.next()
	if level == 0 {
		w.freq.at = 0
		return 0
	}
	if w.freq.at == 0 {
		w.freq.at = w.freq.to
	}
	w.freq.k = over(0.05)
	if !w.on {
		w.freq.to = w.freq.at
	}
	f := w.freq.next() * (1 + 0.012*w.shake.sine(7))
	return (w.tone.sine(f)*0.45 + w.air.bandpass(n.next(), f*2, 5)*1.3) * level
}

// wind is level 12's: gusts that come from the left, howl as they pass,
// and go off to the right. They're as strong as the original's, and as
// high the stronger they are.
type wind struct {
	level glide
	freq  glide
	pan   glide
	rush  [2]filter
	howl  [2]filter
	low   [2]filter
	shake osc
}

func (w *wind) gust(g gust) {
	w.level.to = g.Level
	if g.Level == 0 {
		w.level.k = over(0.25)
		return
	}
	if w.freq.at == 0 {
		w.freq.at, w.pan.at = g.Freq, g.Pan
	}
	w.level.k, w.freq.k, w.pan.k = over(0.09), over(0.12), over(0.30)
	w.freq.to, w.pan.to = g.Freq, g.Pan
}

func (w *wind) next(n noise) (left, right float64) {
	level := w.level.next()
	if w.level.to == 0 && level < 0.0005 {
		w.level.at, w.freq.at = 0, 0
		return 0, 0
	}
	f := w.freq.next() * 0.25 * (1 + 0.04*w.shake.sine(2.3))
	a := (w.pan.next() + 1) * math.Pi / 4
	// Air on each side of its own, so that it's wide.
	side := func(i int) float64 {
		v := n.next()
		return w.rush[i].bandpass(v, f*1.6, 0.8)*0.55 +
			w.howl[i].bandpass(v, f*(1+0.03*float64(i)), 14)*1.5*level +
			w.low[i].lowpass(v, 220, 0.7)*0.6
	}
	return side(0) * level * math.Cos(a), side(1) * level * math.Sin(a)
}

// drone is the sound of the place: a low fifth that breathes, dark at
// first, opening up with a chord over it as the bombs are taken.
type drone struct {
	level smooth
	calm  glide
	key   float64 // what its pitches are multiplied by
	low   [4]osc
	over  [3]osc
	slow  [3]osc
	left  filter
	right filter
	wind  filter
}

func (d *drone) next(n noise) (left, right float64) {
	if d.level.rate == 0 {
		d.level.rate, d.calm.k = dt/2.5, over(1.2)
	}
	level := d.level.next()
	if level == 0 {
		return 0, 0
	}
	calm := d.calm.next()
	a := d.low[0].saw(55*d.key*0.9985) + d.low[1].saw(82.41*d.key)*0.55
	b := d.low[2].saw(55*d.key*1.0018) + d.low[3].saw(82.41*d.key*1.0021)*0.55
	cut := 130 + 45*d.slow[0].sine(0.07) + 520*calm
	left = d.left.lowpass(a, cut, 0.9)
	right = d.right.lowpass(b, cut*1.07, 0.9)
	wind := d.wind.bandpass(n.next(), 420+190*d.slow[1].sine(0.11), 1.6) * (0.35 + 0.2*d.slow[2].sine(0.17))
	air := 0.0
	for i, m := range [3]int{61, 64, 71} {
		air += d.over[i].sine(midi(m) * d.key)
	}
	air *= calm * 0.09
	return (left + wind*0.5 + air) * 0.042 * level, (right + wind*0.4 + air) * 0.042 * level
}
