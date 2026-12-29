package modern

import "math"

// Level 12's robots, which walk without end and turn towards the player at the
// forks. The original's stand on a broad foot, not on legs as level 2's: here
// it's a skirt on wheels, and it steps up a ladder with its claws.

func (k *Look) updateHunter(i int, f *foe, fresh bool, step point) {
	want := 0.0
	if f.heading.X != 0 {
		want = math.Copysign(1, f.heading.X)
	}
	if step != (point{}) && f.heading != (point{}) && (step.X == 0) != (f.heading.X == 0) {
		f.Heat = 1 // it takes a turning
		k.fx.flash(k.foeMiddle(f).add(point{0, -4}), f.Colour, 45, 16)
	}
	f.Facing += (want - f.Facing) * 0.2
	if n := len(f.Trail); n > 0 {
		moved := k.foeMiddle(f).sub(f.Trail[0])
		f.Phase += (moved.X + moved.Y) * 0.9
	}
	// The head turns to the player.
	if k.figure.Shown {
		look := max(-1, min(1, (k.figure.At.X-f.At.X-6)/20))
		f.Turn += (look - f.Turn) * 0.1
	}
}

func (k *Look) drawHunter(i int, f *foe, front, shine canvas) {
	c, metal := f.Colour, rgb{0.20, 0.21, 0.25}.mix(f.Colour, 0.30)
	at := func(x, y float64) point { return f.At.add(point{6 + x, 10 - y}) }
	climbs := math.Abs(f.heading.Y) > 0 && f.heading.X == 0
	lean := 0.5 * f.Facing
	bob := 0.15 * math.Sin(f.Phase*2)

	k.glows.round(shine, at(0, 5), 9.5, c.mul(0.09+0.2*f.Heat))
	k.drawTrail(shine, f, 8, 2.5, 0.05)
	// The skirt, wide at the foot.
	skirt := []point{at(-1.3+lean, 5.4+bob), at(1.3+lean, 5.4+bob), at(4.0, 1.8), at(3.6, 1.0), at(-3.6, 1.0), at(-4.0, 1.8)}
	front.polygon(skirt, metal.opaque())
	shine.path(append(skirt, skirt[0]), 0.38, c.mul(0.55).opaque())
	for n := range 2 { // bands round it
		y, wide := 4.2-1.3*float64(n), 1.8+0.95*float64(n)
		shine.line(at(-wide+lean*0.6, y), at(wide+lean*0.6, y), 0.3, c.mul(0.45).opaque())
	}
	for n := range 3 {
		x := -2.9 + 2.9*float64(n)
		if climbs { // claws, by turns
			reach := 0.7 * math.Sin(f.Phase*1.4+float64(n)*math.Pi)
			if n != 1 {
				front.line(at(x*1.35, 1.6), at(x*1.55, 3.0+reach), 0.9, metal.mul(1.5).opaque())
				shine.circle(at(x*1.55, 3.0+reach), 0.55, c.opaque())
			}
			continue
		}
		wheel := at(x, 0.8)
		front.circle(wheel, 1.15, robotDark.opaque())
		front.ring(wheel, 0.85, 0.4, metal.mul(1.6).opaque())
		sin, cos := math.Sincos(f.Phase)
		shine.line(wheel.sub(point{0.6 * cos, 0.6 * sin}), wheel.add(point{0.6 * cos, 0.6 * sin}), 0.3, c.mul(0.8).opaque())
	}
	// The neck and the head, a dome that looks round.
	neck, head := at(lean, 5.4+bob), at(1.3*lean, 8.1+bob)
	front.line(neck, head, 1.0, metal.mul(1.3).opaque())
	front.circle(head, 2.3, robotDark.opaque())
	front.circle(head, 1.95, metal.mul(0.9).opaque())
	shine.ring(head, 1.95, 0.38, c.mul(0.6).opaque())
	shine.line(head.add(point{0, -1.9}), head.add(point{0, -3.0}), 0.35, c.mul(0.6).opaque())
	shine.circle(head.add(point{0, -3.1}), 0.45, c.mix(rgb{1, 1, 1}, 0.5+0.5*math.Sin(k.time*7+float64(i))).opaque())
	front.line(head.add(point{-1.2, 0}), head.add(point{1.2, 0}), 1.2, robotDark.opaque())
	for _, s := range []float64{-0.5, 0.5} {
		eye := head.add(point{0.75*f.Turn + s, 0})
		shine.circle(eye, 0.42, c.mix(rgb{1, 1, 1}, 0.6).opaque())
	}
	k.glows.round(shine, head.add(point{0.75 * f.Turn, 0}), 2.6, c.mul(0.32+0.4*f.Heat))
}

func (k *Look) hunterLight(f *foe) (point, rgb, float64) {
	return f.At.add(point{6, 2}), f.Colour.mul(0.32 + 0.4*f.Heat), 48
}
