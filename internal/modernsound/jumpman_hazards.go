package modernsound

import (
	"math"

	"jumpman/internal/game"
	"jumpman/internal/screen"
)

// The sounds of the hazards on Jumpman's levels 2-5: the robots set off by a
// bomb, the bombs that fall and explode, and the vampires turning on the
// player. Level 4's blocks have the bullets'.

// The areas of the held sounds, whose notes change all the time, so that
// they aren't found by them.
const jmWhistle = 10 // level 3's falling bombs

// The falling bombs' sprites: 4 pictures of one falling, then 5 of it
// exploding.
const (
	jmBombFalls    = 0xBC
	jmBombExplodes = 0xCC
)

// jmFoe is a hazard's sprite: where it is, for how many frames it has been,
// and what it shows.
type jmFoe struct {
	x, y    int
	pattern byte
	shown   bool
	still   int
	waited  int // still, the frame before
}

// watchFoes takes in where the level's hazards are.
func (w *jmWatcher) watchFoes(g *game.Game) {
	at := g.ShownLevel().Sprites
	now := g.SpriteAttrs[at.First:][:at.Count]
	if len(w.foes) != len(now) {
		w.foes = make([]jmFoe, len(now))
	}
	for i, a := range now {
		x, y := int(a.X), int(a.Y)
		if a.Colour&screen.EarlyClock != 0 {
			x -= 32
		}
		if y > 0xE0 { // coming in from above
			y -= 256
		}
		f := &w.foes[i]
		f.waited = f.still
		if f.still++; f.x != x || f.y != y {
			f.still = 0
		}
		f.x, f.y, f.pattern, f.shown = x, y, a.Pattern, y < screen.PlayHeight
	}
}

func (f *jmFoe) pan() float64 { return pan(float64(f.x) + 5) }

// setOff is where the robots are that a bomb sets off, all those waiting:
// the ones that have stood still the longest. It's between them.
func (w *jmWatcher) setOff() float64 {
	const waiting = 12 // frames: more than from one step to the next
	longest := 0
	for _, f := range w.foes {
		longest = max(longest, f.waited)
	}
	sum, n := 0.0, 0
	for _, f := range w.foes {
		if f.waited >= min(waiting, longest) {
			sum += f.pan()
			n++
		}
	}
	return sum / float64(max(n, 1))
}

// whistling is the bomb that whistles: the last of those falling, or -1.
func (w *jmWatcher) whistling() int {
	for i := len(w.foes) - 1; i >= 0; i-- {
		if f := w.foes[i]; f.shown && f.pattern >= jmBombFalls && f.pattern < jmBombExplodes {
			return i
		}
	}
	return -1
}

// exploding is where a bomb begins to explode: the lowest of those that
// aren't yet, as its sprite is a frame late.
func (w *jmWatcher) exploding() float64 {
	at, lowest := 0.0, -1000
	for _, f := range w.foes {
		if !f.shown || f.pattern < jmBombFalls || f.pattern > jmBombExplodes || f.y <= lowest {
			continue
		}
		at, lowest = pan(float64(f.x)+4), f.y
		if f.pattern == jmBombExplodes { // wider, and from further left
			at = pan(float64(f.x) + 8)
		}
	}
	return at
}

// facing is the hazard that's level with the player, across or down, as a
// block is when it fires and a vampire when it turns.
func (w *jmWatcher) facing(g *game.Game) int {
	best, off := 0, 1000
	for i, f := range w.foes {
		if !f.shown {
			continue
		}
		dx, dy := f.x-int(g.Jumpman.X), f.y-int(g.Jumpman.Y)
		if d := min(max(dx, -dx), max(dy, -dy)); d < off {
			best, off = i, d
		}
	}
	return best
}

// foePan is where hazard i is heard.
func (w *jmWatcher) foePan(i int) float64 {
	if i < 0 || i >= len(w.foes) {
		return 0
	}
	return w.foes[i].pan()
}

// jmRobot is the robots setting off: the original's twelve notes, a frame
// each, from high and low by turns to one in the middle, as a motor that
// catches, and a joint of metal.
func (b *band) jmRobot(pan float64) {
	notes := []float64{1512, 133, 523, 159, 316, 198, 226, 264, 254, 275, 244, 288}
	var one, two osc
	var soft, gears filter
	pitch := glide{at: notes[0], k: over(0.0015)}
	b.play(0.46, pan, 0.25, 13.0/60, func(t float64) float64 {
		pitch.to = stepped(t, 1, notes)
		f := pitch.next()
		v := soft.lowpass(0.5*one.saw(f)+0.4*two.saw(f*1.007), 1300+1.6*f, 1.4)
		return (math.Tanh(1.7*v)*0.75 + gears.bandpass(b.noise.next(), 2400, 3)*0.35) * min(1, t/0.002) * max(0, min(1, (13-t*60)/3))
	})
	b.clang(0.10, pan, 1.5)
}

// jmExplode is a falling bomb exploding: the original's noise, which sinks
// as it fades for a quarter of a second, over a boom.
func (b *band) jmExplode(pan float64) {
	b.duck(0.45)
	var boom osc
	var blast, body, crack filter
	b.play(0.50, pan, 0.40, 0.55, func(t float64) float64 {
		n := b.noise.next()
		// Its steps, 3 frames each, are 2, 6, 10 and 24 dB under the first.
		loud := math.Exp(-t/0.12) * min(1, t/0.001)
		cut := 550 + 2300*math.Exp(-t/0.09)
		return math.Tanh(1.7*boom.sine(42+75*math.Exp(-t/0.05))*strike(t, 0.002, 0.15))*0.75 +
			(blast.lowpass(n, cut, 0.8)*1.0+body.bandpass(n, cut*0.4, 0.8)*0.6)*loud +
			crack.highpass(n, 2500, 0.7)*strike(t, 0.0003, 0.010)*0.5
	})
}

// jmSqueak is a vampire turning on him: the original's three high notes, a
// frame each, slurred into a bat's cry, with a beat of its wings. It's again
// at each step, for as long as it's level with him.
func (b *band) jmSqueak(pan float64) {
	const length = 4.0 / 60
	notes := []float64{5327, 1998, 2868}
	var one, two, ring osc
	var throat, wing filter
	pitch := glide{at: notes[0], k: over(0.004)}
	b.play(0.45, pan, 0.40, length, func(t float64) float64 {
		pitch.to = stepped(t, 1, notes)
		f := pitch.next()
		v := throat.lowpass(0.5*one.saw(f)+0.4*two.saw(f*1.009), 5200, 1.1) + 0.45*ring.sine(f)
		return math.Tanh(1.3*v) * min(1, t/0.002) * max(0, min(1, (length-t)/0.018)) * 0.75
	})
	b.play(0.20, pan, 0.15, 0.16, func(t float64) float64 {
		return wing.bandpass(b.noise.next(), 420, 0.9) * strike(t, 0.012, 0.035)
	})
}

// bombWhistle is a falling bomb's whistle, at the original's pitch: from as
// high as can be heard down to a low hum, as it falls.
type bombWhistle struct {
	freq  float64 // 0 for none
	pitch glide
	level smooth
	pan   glide
	tone  osc
	saw   osc
	shake osc
	soft  filter
	air   filter
}

// at takes in the original's pitch on a frame, 0 for none, and where it is.
func (w *bombWhistle) at(freq, pan float64) {
	if freq == 0 {
		w.freq = 0
		return
	}
	// The first, or another bomb that takes over higher up: it doesn't slide
	// there.
	if w.level.at == 0 || freq > w.pitch.at*1.5 {
		w.pitch.at, w.pan.at = freq, pan
		w.level.at *= 0.4
	}
	w.freq, w.pitch.to, w.pan.to = freq, freq, pan
	w.pitch.k, w.pan.k = over(0.04), over(0.02)
}

func (w *bombWhistle) next(n noise) (left, right float64) {
	w.level.to, w.level.rate = 0, dt/0.08
	if w.freq > 0 {
		w.level.to, w.level.rate = 1, dt/0.05
	}
	level := w.level.next()
	if level == 0 {
		return 0, 0
	}
	f := w.pitch.next() * (1 + 0.008*w.shake.sine(9))
	// High up it's piercing, and low down it's hardly heard.
	even := min(1, math.Sqrt(1300/f))
	v := (w.tone.sine(f)*0.5 + w.soft.lowpass(w.saw.saw(f*1.003), min(9000, 300+f*1.5), 0.8)*0.35 +
		w.air.bandpass(n.next(), min(11000, f*2), 4)*0.9) * even * level
	a := (w.pan.next() + 1) * math.Pi / 4
	return v * math.Cos(a), v * math.Sin(a)
}
