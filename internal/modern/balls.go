package modern

import "math"

// Level 18's balls, which roll round and flash white where they turn. The
// original's are wider than they're high: here each is a little planet, with a
// ring as wide as that.

func (k *Look) updateBall(i int, f *foe, fresh bool, step point) {
	if step != (point{}) && f.heading != (point{}) && step.sub(f.heading).len() > 0.5 {
		f.Heat = 1
		k.fx.flash(k.foeMiddle(f), f.Colour.mix(rgb{1, 1, 1}, 0.4), 48, 14)
		k.fx.sparks(f.At.add(point{6, 6}), 7, f.Colour, 0.7)
	}
	moved := k.foeMiddle(f).sub(f.Trail[0])
	roll := moved.X
	if roll == 0 {
		roll = moved.Y
	}
	f.Turn += roll / 3
	f.Phase += 0.03
}

func (k *Look) drawBall(i int, f *foe, front, shine canvas) {
	const r = 3.0
	m, c, white := k.foeMiddle(f), lights[9].mix(f.Colour, 0.5), rgb{1, 1, 1}
	k.drawTrail(shine, f, 12, 2.6, 0.22)
	k.glows.round(shine, m, 9.5, c.mul(0.09+0.25*f.Heat))
	tilt := 0.22 * math.Sin(f.Phase+float64(i))
	ring := func(from, to, rx, ry float64) (ps []point) {
		st, ct := math.Sincos(tilt)
		for n := range 17 {
			sin, cos := math.Sincos(from + (to-from)*float64(n)/16)
			x, y := rx*cos, ry*sin
			ps = append(ps, m.add(point{x*ct - y*st, x*st + y*ct}))
		}
		return ps
	}
	shine.path(ring(math.Pi, 2*math.Pi, 5.2, 1.3), 0.5, c.mul(0.3).opaque()) // behind it
	front.circle(m, r+0.35, robotDark.opaque())
	front.circle(m, r, rgb{0.16, 0.11, 0.14}.mix(c, 0.6).opaque())
	// Its bands go round as it rolls.
	sin, cos := math.Sincos(f.Turn)
	for _, off := range []float64{-1.5, 0, 1.5} {
		half := math.Sqrt(r*r-off*off) - 0.35
		a, b := point{-half, off}, point{half, off}
		turn := func(p point) point { return m.add(point{p.X*cos - p.Y*sin, p.X*sin + p.Y*cos}) }
		shine.line(turn(a), turn(b), 0.5, c.mul(0.14).opaque())
	}
	spot := m.add(point{1.6*cos - 0.7*sin, 1.6*sin + 0.7*cos})
	shine.circle(spot, 0.7, c.mix(white, 0.25).mul(0.6).opaque())
	shine.ring(m, r-0.15, 0.4, c.mix(white, 0.6*f.Heat).mul(0.32+0.5*f.Heat).opaque())
	front.path(ring(0, math.Pi, 5.2, 1.3), 1.1, robotDark.opaque())
	shine.path(ring(0, math.Pi, 5.2, 1.3), 0.6, c.mix(white, 0.1+0.6*f.Heat).mul(0.42+0.45*f.Heat).opaque())
}

func (k *Look) ballLight(f *foe) (point, rgb, float64) {
	return k.foeMiddle(f), f.Colour.mul(0.48 + 0.4*f.Heat), 48
}
