package modern

import "math"

// Level 16's platforms, which go round and hold the player up: each is two
// sprites, of which the left one is drawn. And level 19's ladder, which slides
// from side to side, several sprites one under the other, and the marks that
// hang in its way.

const platformWide = 24

func leftPlatform(f *foe) bool { return (f.Pattern-0xA4)%8 == 0 }

func (k *Look) updatePlatform(_ int, f *foe, fresh bool, step point) {
	if !leftPlatform(f) {
		return
	}
	if step != (point{}) && f.heading != (point{}) && (step.X == 0) != (f.heading.X == 0) {
		f.Heat = 1 // round a corner
	}
	moved := k.foeMiddle(f).sub(f.Trail[0])
	f.Phase += moved.X + moved.Y
	if between(0, 1) < 0.5 {
		x := 4.0
		if between(0, 1) < 0.5 {
			x = platformWide - 4
		}
		k.fx.add(particle{At: f.At.add(point{x + between(-1, 1), 7}), V: point{between(-0.08, 0.08), between(0.2, 0.55)},
			Colour: driveGlow.mul(between(0.3, 0.8)), Size: between(0.2, 0.4), Life: between(10, 24), Drag: 0.96, Streak: 2})
	}
}

func (k *Look) drawPlatform(i int, f *foe, front, shine canvas) {
	if !leftPlatform(f) {
		return
	}
	c, white := f.Colour, rgb{1, 1, 1}
	at := func(x, y float64) point { return f.At.add(point{x, y}) }
	metal := rgb{0.13, 0.14, 0.20}.mix(c, 0.22)
	k.glows.spot(shine, at(12, 3), point{17, 0}, 8, c.mul(0.18+0.15*f.Heat))
	front.polygon([]point{at(0, 0), at(24, 0), at(24, 2.2), at(21, 6), at(3, 6), at(0, 2.2)}, metal.opaque())
	front.line(at(0.9, 0.9), at(23.1, 0.9), 1.8, metal.mul(1.9).opaque())
	shine.line(at(0.4, 0.4), at(23.6, 0.4), 0.8, c.mix(white, 0.25).opaque())
	shine.path([]point{at(0.3, 1), at(0.3, 2.2), at(3.1, 5.7), at(20.9, 5.7), at(23.7, 2.2), at(23.7, 1)}, 0.4, c.mul(0.7).opaque())
	// The original's checks: lights that run to and fro as it goes.
	for n := range 6 {
		x := 4.2 + 3.1*float64(n)
		on := 0.5 + 0.5*math.Sin(f.Phase*0.5+float64(n)*math.Pi*0.7)
		shine.line(at(x-0.7, 3.4), at(x+0.7, 3.4), 0.9, c.mix(white, 0.5*on).mul(0.25+0.65*on).opaque())
	}
	for _, x := range []float64{4, 20} { // what holds it up
		front.line(at(x-1.4, 6), at(x+1.4, 6), 1.3, steel.mul(1.9).opaque())
		b := 0.75 + 0.12*math.Sin(k.time*37+x+float64(i))
		k.glows.spot(shine, at(x, 7.6), point{0, 3}, 1.8, driveGlow.mul(b))
	}
}

func (k *Look) platformLight(f *foe) (point, rgb, float64) {
	if !leftPlatform(f) {
		return point{}, rgb{}, 0
	}
	return f.At.add(point{12, 8}), driveGlow.mix(f.Colour, 0.4).mul(0.6 + 0.2*f.Heat), 56
}

// The sliding ladder's sprites: two rungs, one, and a mark.
const (
	slidingRungs = 0xA4
	slidingRung  = 0xA8
)

// slidingLadder is the ladder that sprite f is the top of, if it is.
func (k *Look) slidingLadder(f *foe) (d ladder, ok bool) {
	d = ladder{Left: f.At.X + 1.5, Top: f.At.Y, Bottom: f.At.Y, Rung: 5}
	for i := range k.foes {
		o := &k.foes[i]
		if !o.Shown || o.kind != f.kind {
			continue
		}
		if o.target.Y < f.target.Y {
			return ladder{}, false
		}
		high := 16.0
		if o.Pattern == slidingRung {
			high = 8
		}
		d.Bottom = max(d.Bottom, o.At.Y+high)
	}
	return d, true
}

func (k *Look) updateSliding(_ int, f *foe, fresh bool, step point) {
	d, ok := k.slidingLadder(f)
	if !ok {
		return
	}
	if step.X*f.heading.X < 0 { // it turns round
		f.Heat = 1
		k.fx.flash(point{d.Left + 4.5, d.Top}, driveGlow, 50, 18)
		k.fx.flash(point{d.Left + 4.5, d.Bottom}, driveGlow, 50, 18)
	}
	if f.heading.X == 0 || between(0, 1) > 0.7 {
		return
	}
	way := math.Copysign(1, f.heading.X)
	at := point{d.Left + 4.5 - way*5, d.Top}
	if between(0, 1) < 0.5 {
		at.Y = d.Bottom
	}
	k.fx.add(particle{At: at, V: point{-way * between(0.1, 0.5), between(-0.08, 0.08)},
		Colour: driveGlow.mul(between(0.4, 0.9)), Size: between(0.2, 0.4), Life: between(12, 30), Drag: 0.97, Streak: 2})
}

func (k *Look) drawSliding(_ int, f *foe, front, shine canvas) {
	d, ok := k.slidingLadder(f)
	if !ok {
		return
	}
	power := max(0, k.power)
	k.glows.spot(shine, point{d.Left + 4.5, (d.Top + d.Bottom) / 2}, point{0, (d.Bottom-d.Top)/2 + 6}, 9, f.Colour.mul(0.16*power))
	t := k.theme
	t.Ladder = f.Colour
	d.Left += 0.5 // its rails are as far apart as any
	drawLadder(front, shine, d, power*(1.15+0.5*f.Heat), &t)
	for _, y := range []float64{d.Top, d.Bottom} {
		for _, x := range []float64{d.Left, d.Left + railGap} {
			front.line(point{x - 0.7, y}, point{x + 0.7, y}, 1.8, steel.mul(1.8).opaque())
			way := math.Copysign(1, f.heading.X)
			k.glows.spot(shine, point{x - way*1.4, y}, point{2.4, 0}, 1.5, driveGlow.mul((0.6+0.5*f.Heat)*power))
		}
	}
}

func (k *Look) slidingLight(f *foe) (point, rgb, float64) {
	d, ok := k.slidingLadder(f)
	if !ok {
		return point{}, rgb{}, 0
	}
	return point{d.Left + 4.5, d.Top}, driveGlow.mul(0.55 + 0.3*f.Heat), 48
}

func (k *Look) updateMark(i int, f *foe, fresh bool, step point) {
	if between(0, 1) < 0.08 {
		k.fx.sparks(f.At.add(point{between(1, 11), 1}), 1, f.Colour, 0.5)
	}
}

// drawMark draws an arc between two points: white, or as it flashes while the
// player is on the ladder.
func (k *Look) drawMark(i int, f *foe, front, shine canvas) {
	c, white := f.Colour, rgb{1, 1, 1}
	l, r := f.At.add(point{0.8, 1}), f.At.add(point{11.2, 1})
	k.glows.spot(shine, l.lerp(r, 0.5), point{9, 0}, 4, c.mul(0.35))
	for n := range 2 {
		var ps []point
		for j := range 9 {
			p := l.lerp(r, float64(j)/8)
			if j > 0 && j < 8 { // it jumps about, a few times a second
				s := math.Sin(math.Floor(k.time*18)*12.9+float64(j)*78.2+float64(n)*37+float64(i)*11) * 43758.5
				p.Y += (s - math.Floor(s) - 0.5) * 2.2
			}
			ps = append(ps, p)
		}
		shine.path(ps, 0.8-0.4*float64(n), c.mix(white, 0.3+0.5*float64(n)).mul(0.9).opaque())
	}
	for _, p := range []point{l, r} {
		front.circle(p, 1.35, robotDark.opaque())
		front.ring(p, 1.1, 0.5, steel.mul(2.2).opaque())
		shine.circle(p, 0.6, c.mix(white, 0.6).opaque())
	}
}

func (k *Look) markLight(f *foe) (point, rgb, float64) {
	return k.foeMiddle(f), f.Colour.mul(0.42 + 0.08*math.Sin(k.time*31+f.At.X)), 40
}
