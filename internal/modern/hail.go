package modern

import "math"

// Level 13's hailstones: splinters of ice that turn as they fall, flash in the
// original's colours, and ring as they bounce.

func (k *Look) updateHail(i int, f *foe, fresh bool, step point) {
	if fresh {
		f.Turn, f.Phase = float64(i)*1.6, float64(i)
	}
	if step.Y < 0 && f.heading.Y >= 0 && !fresh { // it bounces
		f.Heat = 1
		k.fx.flash(k.foeMiddle(f), f.Colour.mix(rgb{1, 1, 1}, 0.4).mul(0.4), 34, 12)
		k.fx.sparks(k.foeMiddle(f), 5, rgb{0.75, 0.9, 1}, 0.7)
	}
	spin := 0.09
	if step.X < 0 || f.heading.X < 0 {
		spin = -spin
	}
	f.Turn += spin * (1 + 2*f.Heat)
	if between(0, 1) < 0.2 {
		k.fx.add(particle{At: k.foeMiddle(f), V: point{between(-0.08, 0.08), between(-0.05, 0.1)},
			Colour: rgb{0.5, 0.7, 0.9}.mul(between(0.3, 0.7)), Size: between(0.15, 0.3), Life: between(14, 30)})
	}
}

func (k *Look) drawHailstone(i int, f *foe, front, shine canvas) {
	m, ice := k.foeMiddle(f), rgb{0.80, 0.93, 1}
	c := f.Colour.mix(ice, 0.10)
	k.drawTrail(shine, f, 12, 1.3, 0.20)
	k.glows.round(shine, m, 5, c.mul(0.12+0.25*f.Heat))
	var ps []point
	for n := range 6 {
		sin, cos := math.Sincos(f.Turn + float64(n)*math.Pi/3)
		r := 1.9
		if n%3 == i%3 {
			r = 2.7
		}
		ps = append(ps, m.add(point{cos, sin}.mul(r)))
	}
	front.polygon(ps, rgb{0.16, 0.22, 0.30}.mix(c, 0.25).opaque())
	shine.path(append(ps, ps[0]), 0.42, c.mul(0.85).opaque())
	shine.line(ps[0], ps[3], 0.22, ice.mul(0.55).opaque())
	shine.line(ps[1], ps[4], 0.22, ice.mul(0.35).opaque())
	glint := math.Max(0, math.Sin(k.time*8+float64(i)*2))
	shine.circle(ps[5].lerp(m, 0.4), 0.45, rgb{1, 1, 1}.mul(0.4+0.6*glint).opaque())
}

func (k *Look) hailLight(f *foe) (point, rgb, float64) {
	return k.foeMiddle(f), f.Colour.mix(rgb{0.8, 0.93, 1}, 0.35).mul(0.20 + 0.25*f.Heat), 36
}
