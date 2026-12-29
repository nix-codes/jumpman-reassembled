package modern

import "math"

// Level 17's birds, which rise from the bottom towards the player and, level
// with them, fly straight at them, all in one colour that changes.

// Their sprite patterns: held up by something, then two each of flying right,
// left, and rising to the right and to the left.
const (
	heldBird       = 0xA4
	firstRightBird = 0xA8
	firstLeftBird  = 0xB0
	firstRising    = 0xB8
	firstRisingL   = 0xC0
)

func (k *Look) updateRoost(i int, f *foe, fresh bool, step point) {
	if fresh {
		f.Phase = float64(i) * 1.9
		f.Turn = -math.Pi / 3
	}
	way, climb, open := 1.0, 0.0, 1.0
	switch p := f.Pattern; {
	case p == heldBird:
		way, climb, open = f.heading.X, 0.9, 0.25
	case p >= firstRisingL:
		way, climb = -1, 0.65
	case p >= firstRising:
		climb = 0.65
	case p >= firstLeftBird:
		way = -1
	}
	flies := func(p byte) bool { return p >= firstRightBird && p < firstRising }
	if !fresh && flies(f.Pattern) && !flies(f.was) {
		f.Heat = 1 // level with the player: here it comes
		k.fx.flash(k.foeMiddle(f), f.Colour, 50, 16)
	}
	if way != 0 {
		f.Facing += (math.Copysign(1, way) - f.Facing) * 0.25
	}
	f.Turn += (-climb - f.Turn) * 0.15 // its beak up
	f.Awake += (open - f.Awake) * 0.2
	f.Phase += 0.30 + 0.16*f.Heat
	if between(0, 1) < 0.05 { // a feather
		k.fx.add(particle{At: k.foeMiddle(f), V: point{between(-0.1, 0.1), between(0.02, 0.15)}, Colour: f.Colour.mul(0.5),
			Size: between(0.2, 0.4), Life: between(24, 50), Drag: 0.98})
	}
}

func (k *Look) drawRoost(i int, f *foe, front, shine canvas) {
	m, c, white := k.foeMiddle(f), f.Colour, rgb{1, 1, 1}
	side := math.Copysign(math.Max(0.3, math.Abs(f.Facing)), f.Facing)
	sin, cos := math.Sincos(f.Turn)
	at := func(x, y float64) point { // the bird's: its beak at x > 0, y up
		x, y = x*cos+y*sin, y*cos-x*sin
		return m.add(point{x * side, -y})
	}
	beat := math.Sin(f.Phase)
	body := birdBody.mix(c, 0.55)
	k.drawTrail(shine, f, 9, 2, 0.05+0.2*f.Heat)
	k.glows.round(shine, m, 9, c.mul(0.10+0.2*f.Heat))
	wing := func(shift, size, bright float64) {
		up := beat * f.Awake
		long := (1.5 + 4.8*f.Awake) * size
		root, back := at(1.3+shift, 0.6), at(-1.5+shift, 0.3)
		tip := at(-1.3+shift-0.8*(1-math.Abs(up)), 0.8+long*up)
		lead := at(1.2+shift, 0.8+0.55*long*up)
		ps := []point{root, lead, tip, tip.lerp(back, 0.35).add(point{-0.8 * side, 0.2}), tip.lerp(back, 0.5), tip.lerp(back, 0.72).add(point{-0.7 * side, 0.2}), back}
		front.polygon(ps, body.mul(bright).opaque())
		shine.path(ps[:3], 0.42, c.mul(0.45*bright).opaque())
		shine.path(ps[2:], 0.25, c.mul(0.22*bright).opaque())
	}
	wing(0.8, 0.8, 0.65)
	tail := []point{at(-2.2, 0.3), at(-5.2, 0.9+0.2*beat), at(-4.4, 0), at(-5.1, -0.7+0.2*beat), at(-2.2, -0.5)}
	front.polygon(tail, body.opaque())
	shine.path(tail, 0.28, c.mul(0.35).opaque())
	hull := []point{at(3.6, 1.2), at(2.4, 1.6), at(0.4, 1.0), at(-2.4, 0.5), at(-2.4, -0.4), at(0.2, -1.1), at(2.4, -0.4), at(3.6, 0.6)}
	front.polygon(hull, body.mul(1.25).opaque())
	shine.path(hull[:4], 0.35, c.mul(0.42).opaque())
	wing(0, 1, 1)
	front.circle(at(3.3, 1.0), 1.2, body.mul(1.4).opaque())
	shine.ring(at(3.3, 1.0), 1.1, 0.22, c.mul(0.35).opaque())
	shine.path([]point{at(4.2, 1.4), at(5.9, 0.8), at(4.2, 0.6)}, 0.45, rgb{1, 0.68, 0.25}.opaque())
	shine.circle(at(3.6, 1.35), 0.36, white.mix(rgb{1, 0.3, 0.2}, f.Heat).opaque())
}

func (k *Look) roostLight(f *foe) (point, rgb, float64) {
	return k.foeMiddle(f), f.Colour.mul(0.40 + 0.3*f.Heat), 46
}
