package modern

import "math"

// Level 6's saucers, and the player's shots at them. One that's hit falls
// burning, turning over, and blows up at the bottom.

const (
	firstFallingSaucer = 0xAC
	saucerFloor        = 160 // from here down a saucer that's gone has crashed
)

func (k *Look) updateSaucer(i int, f *foe, fresh bool, step point) {
	m := k.foeMiddle(f)
	if fresh {
		f.Phase = float64(i) * 1.7
	}
	f.Phase += 0.11
	if f.Pattern < firstFallingSaucer {
		f.Awake = 0
		lean := 0.0
		if f.heading.X != 0 && f.still < 20 {
			lean = math.Copysign(0.22, f.heading.X)
		}
		f.Turn += (lean + 0.05*math.Sin(k.time*2.1+float64(i)) - f.Turn) * 0.12
		return
	}
	if f.Awake == 0 { // hit
		f.Awake, f.Heat = 1, 1
		k.fx.flash(m, rgb{1, 0.75, 0.5}, 80, 24)
		k.fx.sparks(m, 34, f.Colour, 1.4)
		k.fx.sparks(m, 20, fireGlow, 1.1)
		k.fx.wave(m, 1.4)
		k.fx.shake = max(k.fx.shake, 1.0)
	}
	f.Turn += 0.13 - 0.26*float64(i%2)
	for range 2 {
		k.fx.add(particle{At: m.add(point{between(-3, 3), between(-2, 1)}), V: point{between(-0.2, 0.2), between(-0.5, 0)},
			Colour: fireGlow.mix(f.Colour, between(0, 0.5)).mul(between(0.4, 0.9)), Size: between(0.3, 0.7), Life: between(14, 36), Drag: 0.96})
	}
}

// saucerGone blows up one that has fallen to the bottom.
func (k *Look) saucerGone(f *foe) {
	if f.Pattern >= firstFallingSaucer && f.target.Y > saucerFloor {
		at := point{f.At.X + 5, 172}
		k.blasts = append(k.blasts, blast{At: at, Colour: f.Colour})
		k.fx.flash(at.add(point{0, -4}), rgb{0.8, 0.5, 0.35}, 80, 14)
		k.fx.sparks(at.add(point{0, -2}), 30, fireGlow, 1.3)
		k.fx.dust(at, 12)
	}
}

func (k *Look) drawSaucer(i int, f *foe, front, shine canvas) {
	c, m, white := f.Colour, k.foeMiddle(f), rgb{1, 1, 1}
	sin, cos := math.Sincos(f.Turn)
	at := func(x, y float64) point { return m.add(point{x*cos - y*sin, x*sin + y*cos}) }
	oval := func(x, y, rx, ry, from, to float64) (ps []point) {
		for n := range 21 {
			s, o := math.Sincos(from + (to-from)*float64(n)/20)
			ps = append(ps, at(x+rx*o, y+ry*s))
		}
		return ps
	}
	metal := rgb{0.34, 0.35, 0.42}.mix(c, 0.30)

	k.drawTrail(shine, f, 10, 2.4, 0.10+0.3*f.Awake)
	k.glows.round(shine, m, 9.5, c.mix(fireGlow, 0.5*f.Awake).mul(0.20+0.2*f.Heat))
	if f.Awake == 0 { // what holds it up
		k.glows.spot(shine, at(0, 3.6), point{3.2, 0}, 1.6, c.mul(0.45+0.12*math.Sin(k.time*9+float64(i))))
	}
	dome := oval(0, -0.6, 2.3, 3.0, math.Pi, 2*math.Pi)
	front.polygon(dome, rgb{0.05, 0.07, 0.11}.mix(c, 0.22).opaque())
	shine.path(dome, 0.35, c.mix(white, 0.25).mul(0.7).opaque())
	shine.circle(at(-0.8, -2.2), 0.4, white.mul(0.5).opaque())
	front.polygon(oval(0, 0.6, 5.0, 2.0, 0, 2*math.Pi), robotDark.opaque())
	front.polygon(oval(0, 0.6, 4.6, 1.6, 0, 2*math.Pi), metal.opaque())
	front.polygon(oval(0, 0.2, 4.4, 1.1, math.Pi, 2*math.Pi), metal.mul(1.7).opaque())
	shine.path(oval(0, 0.6, 4.7, 1.7, 0, 2*math.Pi), 0.35, c.mul(0.8).opaque())
	// The lights on its rim go round.
	for n := range 6 {
		s, o := math.Sincos(f.Phase + float64(n)*math.Pi/3)
		if s < -0.2 { // behind
			continue
		}
		p := at(4.1*o, 0.7+1.0*s)
		shine.circle(p, 0.42, c.mix(white, 0.7).mul(0.55+0.45*s).opaque())
		k.glows.round(shine, p, 1.5, c.mul(0.4))
	}
}

func (k *Look) saucerLight(f *foe) (point, rgb, float64) {
	return k.foeMiddle(f), f.Colour.mix(fireGlow, 0.4*f.Awake).mul(0.45 + 0.25*f.Awake + 0.3*f.Heat), 54
}

func (k *Look) updateShot(_ int, f *foe, fresh bool, step point) {
	if fresh {
		k.fx.flash(k.foeMiddle(f), f.Colour, 50, 12)
		k.fx.sparks(k.foeMiddle(f), 9, f.Colour, 0.7)
	}
}

// drawShot draws a bolt of light, the way it flies.
func (k *Look) drawShot(_ int, f *foe, front, shine canvas) {
	m := k.foeMiddle(f)
	k.drawTrail(shine, f, 9, 1.4, 0.75)
	k.glows.round(shine, m, 4.5, f.Colour.mul(0.5))
	d := f.heading
	if n := d.len(); n > 0 {
		d = d.mul(1.6 / n)
	}
	shine.line(m.sub(d), m.add(d), 1.1, f.Colour.mix(rgb{1, 1, 1}, 0.65).opaque())
}

func (k *Look) shotLight(f *foe) (point, rgb, float64) {
	return k.foeMiddle(f), f.Colour.mul(0.7), 42
}
