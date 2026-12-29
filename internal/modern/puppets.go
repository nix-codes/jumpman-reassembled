package modern

import "math"

// Those shaped as the player is: level 23's shadows, which go the way he went,
// and level 26's gunmen. Each is a figure (figure.go), whose pose the
// original's picture gives.

// puppet is f as a figure, its feet where its picture has them.
func (f *foe) puppet(p pose) *figure {
	return &figure{Shown: true, At: f.At.add(point{6, 10}), Pose: p, Joints: f.Joints, Facing: f.Facing, Turn: f.Turn}
}

// movePuppet moves f's joints towards pose p, facing face (0: as it was).
func (k *Look) movePuppet(f *foe, p pose, face float64, fresh bool) {
	moved := k.foeMiddle(f).sub(f.Trail[0])
	switch p {
	case running:
		f.Phase -= math.Abs(moved.X) * 2 * math.Pi / stride
	case climbing:
		f.Phase += moved.Y * 2 * math.Pi / 10
	case riding:
		f.Phase += moved.Y * 0.4
	}
	if face != 0 {
		f.Facing += (face - f.Facing) * 0.35
	}
	switch p {
	case tumbling:
		f.Turn += 0.2
	case lying:
		f.Turn += math.Remainder(math.Pi/2-f.Turn, 2*math.Pi) * 0.3
	default:
		f.Turn += math.Remainder(-f.Turn, 2*math.Pi) * 0.3
	}
	want := jointsOf(p, f.Phase, k.time, 1)
	if fresh {
		f.Joints = want
	}
	f.Joints = f.Joints.lerp(want, 0.5)
}

// drawPuppet draws d: its limbs in body, those behind darker, edged with glow.
func drawPuppet(front, shine canvas, d *figure, body, glow rgb) (hip, chest, head point) {
	j := d.Joints
	hip, chest, head = d.place(j.Hip), d.place(j.Chest), d.place(j.Head)
	side := math.Copysign(1, d.Facing)
	dark := rgb{0.015, 0.015, 0.025}
	limb := func(from, to point, bends, width, bright float64) {
		end := d.place(to)
		ps := []point{from, bend(from, end, 2.3, bends), end}
		front.path(ps, width+0.55, dark.opaque())
		front.path(ps, width, body.mul(bright).opaque())
		shine.path(ps, 0.35, glow.mul(0.45*bright).opaque())
	}
	kneeing := func(i int) float64 {
		if d.Pose == climbing || d.Pose == tumbling {
			return float64(1 - 2*i)
		}
		return -side
	}
	shoulder := chest.lerp(head, -0.1)
	limb(shoulder, j.Hands[1], -kneeing(1), 0.75, 0.6)
	limb(hip, j.Feet[1], kneeing(1), 0.9, 0.6)
	front.line(hip, chest, 2.6, dark.opaque())
	front.line(hip, chest, 2.0, body.opaque())
	shine.line(hip, chest, 0.8, glow.mul(0.30).opaque())
	limb(hip, j.Feet[0], kneeing(0), 0.95, 1)
	limb(shoulder, j.Hands[0], -kneeing(0), 0.8, 1)
	front.circle(head, 1.8, dark.opaque())
	front.circle(head, 1.5, body.mul(1.2).opaque())
	shine.ring(head, 1.5, 0.3, glow.mul(0.6).opaque())
	return hip, chest, head
}

// shadowPose is the pose of a shadow's picture, which are the Atari's
// player's, in their order (pixel.AtariFigure), and the way it faces.
func shadowPose(pattern byte) (pose, float64) {
	switch n := int(pattern-0xA4)/4 + 1; {
	case n == 1:
		return standing, 0
	case n <= 3:
		return riding, 0
	case n <= 7:
		return climbing, 0
	case n <= 11:
		return running, 1
	case n <= 15:
		return running, -1
	case n == 16:
		return leaping, 1
	case n == 17:
		return leaping, -1
	case n <= 21:
		return tumbling, 0
	}
	return lying, 0
}

func (k *Look) updateShadow(_ int, f *foe, fresh bool, step point) {
	p, face := shadowPose(f.Pattern)
	k.movePuppet(f, p, face, fresh)
	if fresh { // out of nowhere
		m := k.foeMiddle(f)
		f.Heat = 1
		k.fx.flash(m, f.Colour, 70, 26)
		k.fx.wave(m, 1.1)
		k.fx.sparks(m, 24, f.Colour, 0.8)
	}
	if between(0, 1) < 0.45 { // it smokes
		k.fx.add(particle{At: k.foeMiddle(f).add(point{between(-2, 2), between(-4, 4)}), V: point{between(-0.08, 0.08), between(-0.3, -0.08)},
			Colour: f.Colour.mul(between(0.10, 0.28)), Size: between(0.6, 1.2), Life: between(18, 40), Drag: 0.98})
	}
}

func (k *Look) drawShadow(i int, f *foe, front, shine canvas) {
	p, _ := shadowPose(f.Pattern)
	d, c := f.puppet(p), f.Colour
	k.drawTrail(shine, f, 14, 3.2, 0.10)
	k.glows.round(shine, k.foeMiddle(f), 10, c.mul(0.13+0.25*f.Heat))
	_, _, head := drawPuppet(front, shine, d, rgb{0.17, 0.17, 0.22}, c)
	if p == climbing {
		return // its back
	}
	sin, cos := math.Sincos(d.Turn)
	eye := head.add(point{0.7 * d.Facing * cos, 0.7*d.Facing*sin - 0.1})
	flicker := 0.85 + 0.15*math.Sin(k.time*13+float64(i)*2)
	shine.line(eye.add(point{-0.45, 0}), eye.add(point{0.45, 0}), 0.6, rgb{1, 0.25, 0.2}.mul(flicker).opaque())
	k.glows.round(shine, eye, 2.4, rgb{1, 0.2, 0.15}.mul(0.45*flicker))
}

func (k *Look) shadowLight(f *foe) (point, rgb, float64) {
	return k.foeMiddle(f), f.Colour.mul(0.22 + 0.4*f.Heat), 42
}

func (k *Look) shadowGone(f *foe) {
	m := k.foeMiddle(f)
	for range 14 {
		k.fx.add(particle{At: m.add(point{between(-3, 3), between(-5, 5)}), V: point{between(-0.25, 0.25), between(-0.5, 0)},
			Colour: f.Colour.mul(between(0.2, 0.5)), Size: between(0.5, 1.1), Life: between(20, 46), Drag: 0.97})
	}
}

// gunmanPose is the pose of a gunman's picture, two of each, and the way it
// faces.
func gunmanPose(pattern byte) (pose, float64) {
	switch (pattern - 0xA4) / 8 {
	case 0:
		return running, 1
	case 1:
		return running, -1
	}
	return climbing, 0
}

func (k *Look) updateGunman(_ int, f *foe, fresh bool, step point) {
	p, face := gunmanPose(f.Pattern)
	near := 1000.0
	for _, b := range k.bullet {
		if b.Shown {
			near = min(near, b.target.sub(k.foeMiddle(f)).len())
		}
	}
	// A shot starts at it: Awake is how near one was.
	if near < 9 && f.Awake > 14 && !fresh {
		f.Heat = 1
		k.fx.flash(k.foeMiddle(f), lights[5], 60, 14)
	}
	f.Awake = near
	k.movePuppet(f, p, face, fresh)
}

func (k *Look) drawGunman(_ int, f *foe, front, shine canvas) {
	p, _ := gunmanPose(f.Pattern)
	d, c, white := f.puppet(p), f.Colour, rgb{1, 1, 1}
	k.glows.round(shine, k.foeMiddle(f), 9, c.mul(0.10+0.15*f.Heat))
	_, chest, head := drawPuppet(front, shine, d, rgb{0.36, 0.36, 0.42}, c.mul(0.8))
	side := d.Facing
	// The hat, its brim wider than the original's picture has room for.
	hat, band := rgb{0.62, 0.60, 0.62}, lights[8]
	brim := head.add(point{0, -1.0})
	front.polygon([]point{brim.add(point{-1.5, 0}), brim.add(point{-1.2, -2.1}), brim.add(point{0, -1.7}), brim.add(point{1.2, -2.1}), brim.add(point{1.5, 0})}, hat.opaque())
	front.path([]point{brim.add(point{-3.1, -0.6}), brim.add(point{-1.5, 0.1}), brim.add(point{1.5, 0.1}), brim.add(point{3.1, -0.6})}, 0.9, hat.mul(1.25).opaque())
	shine.path([]point{brim.add(point{-3.1, -0.8}), brim.add(point{-1.5, -0.1}), brim.add(point{1.5, -0.1}), brim.add(point{3.1, -0.8})}, 0.3, c.mul(0.7).opaque())
	shine.line(brim.add(point{-1.2, -0.7}), brim.add(point{1.2, -0.7}), 0.4, band.mul(0.8).opaque())
	front.line(chest.add(point{-0.9, -0.5}), chest.add(point{0.9, -0.5}), 0.9, band.mul(0.7).opaque()) // his kerchief
	if p == climbing {
		return
	}
	eye := head.add(point{0.6 * side, 0.1})
	shine.line(eye.add(point{-0.4, 0}), eye.add(point{0.5, 0}), 0.5, band.mix(white, 0.25).opaque())
	// The gun, held out before him.
	hand := chest.add(point{2.3 * side, 0.5})
	front.line(chest, hand, 0.9, rgb{0.36, 0.36, 0.42}.opaque())
	front.line(hand, hand.add(point{2.2 * side, -0.2}), 0.9, steel.mul(2).opaque())
	front.line(hand, hand.add(point{-0.1 * side, 0.9}), 0.8, steel.mul(1.6).opaque())
	muzzle := hand.add(point{2.5 * side, -0.2})
	shine.circle(muzzle, 0.35, lights[5].mix(white, 0.3).opaque())
	k.glows.round(shine, muzzle, 1.6+4*f.Heat, lights[5].mix(white, 0.4*f.Heat).mul(0.4+0.5*f.Heat))
}

func (k *Look) gunmanLight(f *foe) (point, rgb, float64) {
	return k.foeMiddle(f), f.Colour.mul(0.32).mix(lights[5], 0.5*f.Heat), 46
}

// gunmanGone: one that's hit is somewhere else at once.
func (k *Look) gunmanGone(f *foe) {
	m, shot := k.foeMiddle(f), false
	for _, b := range k.bullet {
		shot = shot || b.At.sub(m).len() < 14
	}
	if !shot {
		return
	}
	k.fx.flash(m, lights[5].mix(rgb{1, 1, 1}, 0.4), 85, 28)
	k.fx.wave(m, 1.8)
	k.fx.sparks(m, 40, f.Colour, 1.4)
	k.fx.sparks(m, 24, lights[8], 1.0)
	k.fx.shake = max(k.fx.shake, 1.4)
}
