package modern

import "math"

// Level 27's robots, which make for the player: round, with two feelers and
// one eye that turns to him; level 29's elevator, in its shaft; and level 30's
// key, which kills until it can be caught.

func (k *Look) updateSeeker(i int, f *foe, fresh bool, step point) {
	moved := k.foeMiddle(f).sub(f.Trail[0])
	f.Phase += (math.Abs(moved.X) + math.Abs(moved.Y)) * 0.55
	if step != (point{}) && (f.still > 12 || f.heading != (point{}) && (step.X == 0) != (f.heading.X == 0)) {
		f.Heat = 1 // it has made up its mind
		k.fx.flash(k.foeMiddle(f), f.Colour, 45, 16)
	}
	if k.figure.Shown { // Turn: where he is
		d := k.figure.At.add(point{0, -5}).sub(k.foeMiddle(f))
		f.Turn += math.Remainder(math.Atan2(d.Y, d.X)-f.Turn, 2*math.Pi) * 0.12
		f.Awake += (max(0, 1-d.len()/90) - f.Awake) * 0.1 // the nearer
	}
}

func (k *Look) drawSeeker(i int, f *foe, front, shine canvas) {
	m, c, white := k.foeMiddle(f), f.Colour, rgb{1, 1, 1}
	metal := rgb{0.13, 0.12, 0.13}.mix(c, 0.10)
	at := func(x, y float64) point { return m.add(point{x, y}) }
	k.drawTrail(shine, f, 9, 3, 0.07)
	k.glows.round(shine, m, 10.5, c.mul(0.07+0.05*f.Awake+0.2*f.Heat))
	for n := range 2 {
		side := float64(2*n - 1)
		// Feet, by turns.
		up := max(0, math.Sin(f.Phase*1.5+float64(n)*math.Pi))
		foot := at(side*(2.5+0.4*up), 4.0-1.3*up)
		front.path([]point{at(side*1.4, 1.8), at(side*2.6, 2.6-0.5*up), foot}, 1.0, metal.mul(1.2).opaque())
		front.line(foot.add(point{-0.8, 0}), foot.add(point{0.8, 0}), 1.0, metal.mul(1.7).opaque())
		// Feelers, waving.
		wave := math.Sin(k.time*7 + float64(i) + float64(n)*2.2)
		tip := at(side*(4.3+0.6*wave), -5.4+0.7*wave)
		feeler := []point{at(side*1.2, -1.8), at(side*2.6, -3.3), at(side*(3.2+0.2*wave), -4.4), tip}
		front.path(feeler, 0.9, robotDark.opaque())
		shine.path(feeler, 0.35, c.mul(0.65).opaque())
		k.glows.round(shine, tip, 1.5, c.mix(white, 0.3).mul(0.6+0.3*wave))
	}
	// The body, wider than it's high, and its rim.
	oval := func(rx, ry float64) (ps []point) {
		for n := range 25 {
			sin, cos := math.Sincos(float64(n) * math.Pi / 12)
			ps = append(ps, at(rx*cos, ry*sin))
		}
		return ps
	}
	front.polygon(oval(4.9, 3.5), robotDark.opaque())
	front.polygon(oval(4.4, 3.0), metal.opaque())
	shine.path(oval(4.4, 3.0), 0.4, c.mul(0.60+0.3*f.Heat).opaque())
	// The eye.
	sin, cos := math.Sincos(f.Turn)
	eye := at(1.5*cos, 0.8*sin)
	front.circle(eye, 1.9, robotDark.opaque())
	hot := c.mix(rgb{1, 0.22, 0.12}, 0.35+0.5*f.Awake)
	shine.circle(eye, 1.35, hot.mul(0.75).opaque())
	shine.circle(eye.add(point{0.4 * cos, 0.4 * sin}), 0.6, white.opaque())
	k.glows.round(shine, eye, 4, hot.mul(0.22+0.2*f.Awake+0.3*f.Heat))
}

func (k *Look) seekerLight(f *foe) (point, rgb, float64) {
	return k.foeMiddle(f), f.Colour.mul(0.28 + 0.15*f.Awake + 0.3*f.Heat), 50
}

// drawElevator draws it as a platform, between two beams from top to bottom
// that guide it.
func (k *Look) drawElevator(i int, f *foe, front, shine canvas) {
	if !leftPlatform(f) {
		return
	}
	c := f.Colour
	for _, x := range []float64{1.2, platformWide - 1.2} {
		x += f.At.X
		shine.line(point{x, 0}, point{x, 175}, 0.3, c.mul(0.20).opaque())
		for y := math.Mod(k.time*22, 16) - 16; y < 176; y += 16 { // lights run down
			k.glows.spot(shine, point{x, y}, point{0, 3}, 0.7, c.mul(0.40))
		}
		k.glows.spot(shine, point{x, f.At.Y + 3}, point{0, 9}, 1.6, c.mul(0.45))
	}
	k.drawPlatform(i, f, front, shine)
}

// goldenKey is the colour of a key that can be caught.
const goldenKey = 10

func (k *Look) keyGolden(i int) bool {
	return i < len(k.foeSprites) && k.foeSprites[i].Colour&0x0F == goldenKey
}

func (k *Look) updateKey(i int, f *foe, fresh bool, step point) {
	golden := k.keyGolden(i)
	want := 0.0
	if golden {
		want = 1
		if f.Awake == 0 && !fresh {
			f.Heat = 1
			m := k.foeMiddle(f)
			k.fx.flash(m, lights[goldenKey], 100, 36)
			k.fx.wave(m, 2)
			k.fx.sparks(m, 40, lights[goldenKey], 1.2)
		}
	}
	f.Awake += max(-0.05, min(0.05, want-f.Awake))
	f.Turn += 0.03
	if between(0, 1) < 0.25+0.35*f.Awake {
		k.fx.add(particle{At: k.foeMiddle(f).add(point{between(-6, 6), between(-4, 4)}), V: point{between(-0.1, 0.1), between(-0.3, 0)},
			Colour: f.Colour.mul(between(0.3, 0.8)), Size: between(0.2, 0.45), Life: between(16, 36), Drag: 0.98})
	}
}

// drawKey draws the original's frame, a way through: arcs crackle in it, until
// it's golden and quiet.
func (k *Look) drawKey(i int, f *foe, front, shine canvas) {
	m, c, white := k.foeMiddle(f), f.Colour, rgb{1, 1, 1}
	pulse := 0.5 + 0.5*math.Sin(k.time*4)
	k.drawTrail(shine, f, 12, 3.4, 0.10)
	k.glows.round(shine, m, 13, c.mul(0.16+0.12*f.Awake*pulse+0.25*f.Heat))
	box := func(x, y float64) []point {
		return []point{m.add(point{-x, -y}), m.add(point{x, -y}), m.add(point{x, y}), m.add(point{-x, y}), m.add(point{-x, -y})}
	}
	front.polygon(box(3.6, 2.4)[:4], c.mul(0.10).alpha(0.8))
	front.path(box(4.7, 3.0), 2.4, robotDark.opaque())
	front.path(box(4.7, 3.0), 1.7, rgb{0.18, 0.16, 0.20}.mix(c, 0.35).opaque())
	shine.path(box(5.4, 3.7), 0.45, c.mix(white, 0.2).mul(0.85).opaque())
	shine.path(box(3.8, 2.2), 0.4, c.mul(0.7).opaque())
	for _, p := range box(4.7, 3.0)[:4] {
		shine.circle(p, 0.5, white.mix(c, 0.4).opaque())
	}
	if f.Awake < 0.5 { // it isn't to be touched
		for n := range 2 {
			var ps []point
			for j := range 6 {
				s := math.Sin(math.Floor(k.time*16)*12.9+float64(j)*78.2+float64(n)*37) * 43758.5
				ps = append(ps, m.add(point{-3.6 + 7.2*float64(j)/5, (s - math.Floor(s) - 0.5) * 3.4}))
			}
			shine.path(ps, 0.35, c.mix(white, 0.5).mul(0.8).opaque())
		}
		return
	}
	// Light turns in it, and rings go out from it: come here.
	for n := range 3 {
		sin, cos := math.Sincos(f.Turn*3 + float64(n)*2*math.Pi/3)
		k.glows.round(shine, m.add(point{2.2 * cos, 1.2 * sin}), 1.8, c.mix(white, 0.4).mul(0.8))
	}
	out := math.Mod(k.time*0.9, 1)
	shine.ring(m, 7+7*out, 0.4, c.mul(0.45*(1-out)).opaque())
}

func (k *Look) keyLight(f *foe) (point, rgb, float64) {
	return k.foeMiddle(f), f.Colour.mul(0.55 + 0.2*f.Awake + 0.3*f.Heat), 54 + 14*f.Awake
}
