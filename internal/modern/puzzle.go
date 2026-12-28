package modern

import "math"

// What the levels called GRAND PUZZLE have: the piece of ladder that the
// player carries to its place on level 7, and the "500" over them for a bomb
// that's worth it, one digit above the other.

func (k *Look) updateRung(_ int, f *foe, fresh bool, step point) {
	if fresh {
		f.Heat = 1
		k.fx.partCame(k.foeMiddle(f), true)
	}
}

// drawRung draws it on the player's back.
func (k *Look) drawRung(_ int, f *foe, front, shine canvas) {
	at := func(x, y float64) point { return f.At.add(point{5 + x, 5 + y}) }
	c := f.Colour.mix(hotGlow, 0.6*f.Heat).mul(0.75 + 0.2*math.Sin(k.time*6))
	for _, x := range []float64{-4, 4} {
		front.line(at(x, -4), at(x, 4), 1.9, k.theme.Rail.opaque())
		shine.line(at(x, -4), at(x, 4), 0.6, c.opaque())
	}
	front.line(at(-4, 0), at(4, 0), 1.6, k.theme.Rail.opaque())
	shine.line(at(-3.4, 0), at(3.4, 0), 0.5, c.opaque())
	k.glows.round(shine, at(0, 0), 9, f.Colour.mul(0.16+0.3*f.Heat))
}

func (k *Look) rungLight(f *foe) (point, rgb, float64) {
	return k.foeMiddle(f), f.Colour.mul(0.35 + 0.4*f.Heat), 40
}

// prizeKind is the "500" whose top half has the pattern first: the bottom one
// has the next, and is drawn with it.
func prizeKind(first byte) *foeKind {
	top := func(f *foe) bool { return f.Pattern == first }
	return &foeKind{first: first, last: first + 4, middle: point{5, 13}, harmless: true,
		update: func(k *Look, _ int, f *foe, fresh bool, _ point) {
			if !top(f) {
				return
			}
			if fresh {
				k.fx.sparks(k.foeMiddle(f), 40, f.Colour, 1.2)
				k.fx.flash(k.foeMiddle(f), f.Colour, 90, 30)
			}
			if between(0, 1) < 0.5 {
				k.fx.add(particle{At: f.At.add(point{between(0, 10), between(0, 26)}), V: point{between(-0.1, 0.1), between(-0.35, -0.1)},
					Colour: f.Colour.mul(between(0.4, 1)), Size: between(0.2, 0.45), Life: between(16, 34)})
			}
		},
		draw: func(k *Look, _ int, f *foe, front, shine canvas) {
			if top(f) {
				k.drawPrize(f, front, shine)
			}
		},
		light: func(k *Look, f *foe) (point, rgb, float64) {
			if !top(f) {
				return point{}, rgb{}, 0
			}
			return k.foeMiddle(f), f.Colour.mul(0.7), 62
		}}
}

func (k *Look) drawPrize(f *foe, front, shine canvas) {
	k.glows.round(shine, k.foeMiddle(f), 17, f.Colour.mul(0.20))
	for n := range 3 {
		grow := max(0, min(1, (f.Age-4*float64(n))/8))
		if grow == 0 {
			continue
		}
		grow *= 1 + 0.35*math.Sin(grow*math.Pi) // it springs up
		m := f.At.add(point{5, 4 + 9*float64(n)})
		var ps []point
		if n == 0 { // a 5
			for _, p := range [][2]float64{{2.1, -3.2}, {-2.0, -3.2}, {-2.1, -0.5}, {0.6, -0.7}, {2.0, 0.1}, {2.2, 1.5}, {1.2, 3.0}, {-0.6, 3.2}, {-2.2, 2.5}} {
				ps = append(ps, m.add(point{p[0], p[1]}.mul(grow)))
			}
		} else {
			for i := range 25 {
				sin, cos := math.Sincos(float64(i) * math.Pi / 12)
				ps = append(ps, m.add(point{2.2 * cos, 3.2 * sin}.mul(grow)))
			}
		}
		front.path(ps, 2.2, robotDark.opaque())
		shine.path(ps, 1.1, f.Colour.mul(0.95).opaque())
		shine.path(ps, 0.4, f.Colour.mix(rgb{1, 1, 1}, 0.75).opaque())
	}
}
