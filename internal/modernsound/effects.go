package modernsound

import "math"

// shot is a sound that plays once: wave gives its sample t seconds in.
type shot struct {
	wave   func(t float64) float64
	at     int
	length float64 // seconds
	left   float64 // its levels to the left and right, and to the hall
	right  float64
	wet    float64
	follow bool // it goes where the bullet does
}

// place sets a level and pan, at the same loudness wherever it is.
func (s *shot) place(level, pan float64) {
	a := (pan + 1) * math.Pi / 4
	s.left, s.right = level*math.Cos(a), level*math.Sin(a)
}

// play starts a sound.
func (b *band) play(level, pan, wet, length float64, wave func(t float64) float64) *shot {
	s := &shot{wave: wave, length: length, wet: wet}
	s.place(level, pan)
	b.shots = append(b.shots, s)
	return s
}

// bells are the notes bombs ring, up a scale as they're taken.
var bells = []int{69, 71, 73, 76, 78, 81}

// bellFor is the note for a bomb, with calm of them taken.
func bellFor(calm float64) int {
	return bells[min(int(calm*float64(len(bells))), len(bells)-1)]
}

// hit starts an effect.
func (b *band) hit(h hit) {
	if b.jumpman(h) {
		return
	}
	switch h.Kind {
	case songWalk:
		b.step(h.Pan)
	case songClimb:
		b.rung(h.Pan)
	case songJump:
		b.jump(h.Pan)
	case landing:
		b.thud(0.20, h.Pan, 95, 0.05)
	case songBounce:
		b.bounce(h.Pan)
	case songDeath:
		b.thud(0.55, h.Pan, 52, 0.26)
		b.clang(0.12, h.Pan, 0.6)
		b.duck(0.25)
	case songBomb:
		b.bomb(h.Pan, h.Calm)
	case songBullet:
		b.shoot(h.Pan)
	case songAppear:
		b.appear(h.Pan)
	case songStone:
		b.stone(h.Pan)
	case songTeleport:
		b.teleport(h.From, h.Pan, h.Calm)
	case songChaser:
		b.chaser(h.Pan)
	case songBonusTick: // the original's note
		b.bell(0.32, 0, 1331, 0.05, 0.3)
	case songLifeBonus: // up two octaves, as the original
		for i, hz := range []float64{440, 880, 1775} {
			b.later(float64(i)*3/60, func() { b.bell(0.28, 0, hz, 0.12+0.08*float64(i), 0.4) })
		}
	case songExtraLife:
		b.extraLife()
	}
}

// stepped is the pitch t seconds into notes, each frames long.
func stepped(t float64, frames int, notes []float64) float64 {
	return notes[min(int(t*60)/frames, len(notes)-1)]
}

// extraLife falls by octaves, as the original does: bells, over sawtooths.
func (b *band) extraLife() {
	notes := []float64{3608, 1775, 880, 440, 220, 110}
	for i, hz := range notes {
		b.later(float64(i)*4/60, func() {
			side, ring := float64(i%2)-0.5, 0.40
			if i == len(notes)-1 {
				ring = 0.9
			}
			if hz < 2000 { // a bell higher than that is piercing
				b.bell(0.22, side, hz, ring, 0.7)
			}
			var one, two osc
			var soft filter
			b.play(0.34, side*0.5, 0.35, ring, func(t float64) float64 {
				return soft.lowpass(one.saw(hz)+0.7*two.saw(hz*1.006), min(9000, 600+hz*3), 0.9) * strike(t, 0.002, ring/4) * 0.6
			})
		})
	}
}

// bounce is him hitting a girder as he falls: a thud, under the original's
// notes, which zigzag between high and low.
func (b *band) bounce(pan float64) {
	b.thud(0.26, pan, 80, 0.08)
	notes := []float64{1775, 880, 1491, 261, 1256, 311, 1055, 370, 880, 440}
	var one, two osc
	var soft filter
	pitch := glide{at: notes[0], k: over(0.0015)}
	b.play(0.62, pan, 0.22, 20.5/60, func(t float64) float64 {
		pitch.to = stepped(t, 2, notes)
		f := pitch.next()
		v := soft.lowpass(0.5*one.saw(f)+0.4*two.saw(f*1.007), 1400+2*f, 1.2)
		return math.Tanh(1.5*v) * (1 - 0.5*t) * min(1, t/0.002) * 0.7
	})
}

// step is a boot on a girder; every other one a little lower.
func (b *band) step(pan float64) {
	b.foot = !b.foot
	pitch := 1 + 0.06*b.noise.next()
	if b.foot {
		pitch *= 0.88
	}
	var body osc
	var tap, ring filter
	b.play(0.22, pan, 0.10, 0.16, func(t float64) float64 {
		n := b.noise.next()
		return body.sine((85+90*math.Exp(-t/0.012))*pitch)*strike(t, 0.001, 0.030) +
			tap.bandpass(n, 1500*pitch, 1.2)*strike(t, 0.0005, 0.008)*1.1 +
			ring.bandpass(n, 2900*pitch, 22)*strike(t, 0.0005, 0.030)*0.9
	})
}

// rung is a hand on a ladder: a small ring of metal.
func (b *band) rung(pan float64) {
	b.foot = !b.foot
	pitch := 1 + 0.02*b.noise.next()
	if b.foot {
		pitch *= 1.122
	}
	var x, y, z osc
	var tap filter
	b.play(0.10, pan, 0.22, 0.4, func(t float64) float64 {
		return x.sine(622*pitch)*strike(t, 0.001, 0.055)*0.6 +
			y.sine(1713*pitch)*strike(t, 0.001, 0.035)*0.35 +
			z.sine(3340*pitch)*strike(t, 0.001, 0.018)*0.2 +
			tap.bandpass(b.noise.next(), 1100, 1)*strike(t, 0.0005, 0.010)
	})
}

// jump is the suit's thrusters: a puff of air, and a note that rises and
// sinks as he does.
func (b *band) jump(pan float64) {
	var air filter
	var a, c osc
	var soft filter
	b.play(0.50, pan, 0.18, 0.55, func(t float64) float64 {
		arc := math.Sin(math.Pi * min(1, t/0.47))
		puff := air.bandpass(b.noise.next(), 500+1700*arc, 0.9) * strike(t, 0.015, 0.14)
		note := soft.lowpass(a.saw(165+165*arc)+c.saw((165+165*arc)*1.006), 500+900*arc, 0.8)
		return puff*0.9 + note*0.20*strike(t, 0.02, 0.20)
	})
}

// thud is something heavy landing, at about freq.
func (b *band) thud(level, pan, freq, decay float64) {
	var body osc
	var dust, click filter
	b.play(level, pan, 0.16, decay*7, func(t float64) float64 {
		n := b.noise.next()
		boom := math.Tanh(1.8 * body.sine(freq*(1+1.6*math.Exp(-t/0.025))) * strike(t, 0.001, decay))
		return boom*0.8 + dust.lowpass(n, 420, 0.7)*strike(t, 0.002, decay*0.7)*0.8 +
			click.bandpass(n, 1900, 0.8)*strike(t, 0.0005, 0.006)*0.7
	})
}

// clang is a girder struck: partials that don't fit each other.
func (b *band) clang(level, pan, pitch float64) {
	var o [5]osc
	b.play(level, pan, 0.45, 1.4, func(t float64) float64 {
		v := 0.0
		for i, f := range [5]float64{211, 487, 803, 1291, 1987} {
			v += o[i].sine(f*pitch) * strike(t, 0.001, 0.32/(1+0.7*float64(i))) / (1 + 0.4*float64(i))
		}
		return v * 0.5
	})
}

// bell is a soft glass bell.
func (b *band) bell(level, pan, freq, decay, wet float64) {
	var a, c, d osc
	b.play(level, pan, wet, decay*6, func(t float64) float64 {
		// One sine bends another, less as it dies away.
		bend := c.sine(freq*3.5) * 0.9 * math.Exp(-t/(decay*0.3))
		return (math.Sin(2*math.Pi*a.step(freq)+bend) + 0.35*d.sine(freq*2.003)*math.Exp(-t/decay)) * strike(t, 0.002, decay) * 0.75
	})
}

// bomb is a bomb taken: a deep pulse, the air drawn in, a bell higher up for
// each, and a hint of the original's trill.
func (b *band) bomb(pan, calm float64) {
	b.duck(0.35)
	var low osc
	b.play(0.55, pan*0.4, 0.10, 1.1, func(t float64) float64 {
		return math.Tanh(1.6*low.sine(46+80*math.Exp(-t/0.045))) * strike(t, 0.003, 0.22) * 0.8
	})
	var air filter
	b.play(0.22, pan, 0.4, 0.5, func(t float64) float64 {
		return air.bandpass(b.noise.next(), 3200*math.Exp(-t/0.16)+250, 1.4) * strike(t, 0.004, 0.10)
	})
	n := bellFor(calm)
	b.bell(0.17, pan, midi(n), 0.55, 0.8)
	b.later(0.07, func() { b.bell(0.13, -pan*0.6, midi(n+7), 0.7, 0.9) })
	b.later(0.14, func() { b.bell(0.09, pan*0.3, midi(n+12), 0.9, 1.0) })
	var one, two osc
	var soft filter
	trill := []float64{1775, 1331, 1775, 1331, 1775, 1331, 1775, 1331}
	b.play(0.30, pan, 0.35, 24.5/60, func(t float64) float64 {
		f := stepped(t, 3, trill)
		return soft.lowpass(one.saw(f)+0.7*two.saw(f*1.006), 3200, 0.9) * min(1, t/0.002) * (1 - 1.2*t) * 0.6
	})
}

// shoot is a bullet fired: a crack, a roar that swells as the original's
// does, and the bullet going by.
func (b *band) shoot(pan float64) {
	b.duck(0.6)
	var crack filter
	var zap osc
	var zapped filter
	b.play(0.41, pan, 0.35, 0.4, func(t float64) float64 {
		c := crack.highpass(b.noise.next(), 900, 0.7) * strike(t, 0.0003, 0.012)
		z := zapped.lowpass(zap.saw(110+1500*math.Exp(-t/0.030)), 2600, 0.9) * strike(t, 0.001, 0.055)
		return c*0.9 + z*0.65
	})
	var by, edge filter
	var hum osc
	s := b.play(0.55, pan, 0.25, 0.85, func(t float64) float64 {
		n := b.noise.next()
		f := 1500*math.Exp(-t/0.45) + 350
		return (by.bandpass(n, f, 2.2)*1.1 + edge.bandpass(n, f*2.7, 5)*0.5 + hum.sine(f*0.25)*0.22) * swell(t+0.12, 0.97)
	})
	s.follow = true
	var roar, body filter
	s = b.play(1.5, pan, 0.25, 26.0/60, func(t float64) float64 {
		n := b.noise.next()
		loud := min(1, 0.3+t*60/5*0.7) * max(0, min(1, (26-t*60)/12))
		return (roar.bandpass(n, 750, 0.8)*0.9 + body.lowpass(n, 260, 0.7)*0.9) * loud
	})
	s.follow = true
}

// appear is him beamed in, for the second it takes: a chord that gathers,
// higher and higher, and closes on a bell.
func (b *band) appear(pan float64) {
	const length = 1.0
	var o [6]osc
	var tremble osc
	var air filter
	b.play(0.20, pan, 0.6, length+0.15, func(t float64) float64 {
		v := 0.0
		for i, n := range [6]int{57, 64, 69, 73, 76, 81} {
			in := max(0, min(1, (t-0.12*float64(i))/0.2))
			v += o[i].sine(midi(n)*(1+0.02*(t-length))) * in
		}
		v = v/3*(0.72+0.28*tremble.sine(11+9*t)) + air.bandpass(b.noise.next(), 900+4200*t, 3)*0.5*t
		return v * min(1, t/0.15) * max(0, min(1, (length+0.15-t)/0.15))
	})
	b.later(length, func() {
		b.bell(0.15, pan, midi(81), 0.6, 0.9)
		b.thud(0.16, pan, 70, 0.08)
	})
}

// stone is a hellstone bouncing: a knock of rock on metal, and the embers
// it throws up. There are several a second: it's short, and no two are
// quite alike.
func (b *band) stone(pan float64) {
	pitch := 1 + 0.14*b.noise.next()
	var body, ring osc
	var knock, embers filter
	b.play(0.26, pan, 0.14, 0.22, func(t float64) float64 {
		n := b.noise.next()
		return body.sine((150+170*math.Exp(-t/0.010))*pitch)*strike(t, 0.0008, 0.026)*0.8 +
			knock.bandpass(n, 1050*pitch, 2.5)*strike(t, 0.0005, 0.012)*1.6 +
			ring.sine(1390*pitch)*strike(t, 0.0005, 0.022)*0.22 +
			embers.highpass(n, 4200, 0.7)*strike(t, 0.004, 0.045)*0.10
	})
}

// teleport is him gone from one place and there in another: a note that
// shoots up as it crosses over, and the bell a bomb rings, as it's a bomb
// that sends him.
func (b *band) teleport(from, to, calm float64) {
	const length = 0.5 // as long as the original's
	b.duck(0.35)
	// The same sound at both ends: one fades as the other comes up.
	for i, pan := range [2]float64{from, to} {
		var tone, fifth, wobble osc
		var soft, air filter
		b.play(0.34, pan, 0.45, length+0.1, func(t float64) float64 {
			over := min(1, t/length)
			f := 280 * math.Pow(2, 2.2*over*over) * (1 + 0.03*wobble.sine(26))
			v := soft.lowpass(tone.saw(f)+0.6*fifth.saw(f*1.4983), 700+4200*over, 1.1)*0.42 +
				air.bandpass(b.noise.next(), 900+5000*over, 2)*0.7*over
			side := math.Cos(over * math.Pi / 2)
			if i == 1 {
				side = math.Sin(over * math.Pi / 2)
			}
			return v * side * min(1, t/0.01) * max(0, min(1, (length+0.1-t)/0.1))
		})
	}
	b.later(length, func() {
		n := bellFor(calm)
		b.thud(0.26, to, 70, 0.09)
		b.bell(0.17, to, midi(n), 0.55, 0.8)
		b.later(0.07, func() { b.bell(0.11, to*0.4, midi(n+12), 0.7, 0.9) })
	})
}

// chaserPitch is the original's pitch t seconds into a step of the chaser's:
// it holds, then climbs faster and faster.
func chaserPitch(t float64) float64 {
	const clock = 3579545.0 / 32
	return clock / (220 - 10*max(0, min(9, t*60-4)))
}

// chaser is a step of the hatchling's: a siren's whoop, as the original's:
// on one note, then up, faster and faster, and nearly as long as it is to the
// next, so that it never lets up. Each is the same.
func (b *band) chaser(pan float64) {
	const length = 13.5 / 60
	b.duck(0.4)
	var one, two, low osc
	var throat, feet filter
	b.play(0.42, pan, 0.10, length, func(t float64) float64 {
		f := chaserPitch(t)
		// It opens as it climbs, and is a little overdriven.
		v := throat.lowpass(0.5*one.saw(f)+0.4*two.saw(f*1.007)+0.2*low.saw(f/2), 1800+5100*(f/508-1), 1.6)
		return math.Tanh(1.6*v)*(1-0.35*t/length)*min(1, t/0.002)*0.8 +
			feet.bandpass(b.noise.next(), 2600, 2)*strike(t, 0.0005, 0.007)*0.6
	})
}
