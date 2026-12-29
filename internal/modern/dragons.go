package modern

import "math"

// Level 14's dragons, which walk upright with their little arms out and fire
// in their throats, and climb with their wings spread; and the sword the
// player throws at them.

// Their sprite patterns: two each of walking right, left, and climbing, and
// the sword's.
const (
	firstDragonPattern = 0xA4
	leftDragonPattern  = 0xAC
	climbingDragon     = 0xB4
	firstSwordPattern  = 0xBC
	lastSwordPattern   = 0xC0
	dragonStride       = 9.0
	dragonOut          = -4 // left of here it's off the screen
	swordReach         = 26 // pixels: a dragon gone with a sword this near was hit
	dragonFlicker      = 13 // how fast its belly glows
)

func (k *Look) updateDragon(i int, f *foe, fresh bool, step point) {
	want, up := 0.0, 0.0
	switch {
	case f.Pattern >= climbingDragon:
		up = 1
	case f.Pattern >= leftDragonPattern:
		want = -1
	default:
		want = 1
	}
	if up == 0 {
		f.Facing += (want - f.Facing) * 0.2
	}
	f.Awake += (up - f.Awake) * 0.15 // how far its wings are open
	moved := k.foeMiddle(f).sub(f.Trail[0])
	was := math.Floor(f.Phase / math.Pi)
	f.Phase += moved.len() * 2 * math.Pi / dragonStride
	if up == 0 && math.Floor(f.Phase/math.Pi) != was {
		k.fx.dust(f.At.add(point{6, 10}), 2)
	}
	if up == 0 && between(0, 1) < 0.10 { // smoke from its nose
		k.fx.add(particle{At: f.At.add(point{6 + 5*f.Facing, 2.6}), V: point{0.12 * f.Facing, -0.12}, Colour: fireGlow.mul(0.4),
			Size: between(0.3, 0.6), Life: between(12, 26), Drag: 0.97})
	}
}

// dragonGone is one that the sword hit, back to where it started.
func (k *Look) dragonGone(f *foe) {
	if f.target.X < dragonOut {
		return
	}
	near := false
	for i := range k.foes {
		s := &k.foes[i]
		near = near || s.Shown && s.Pattern >= firstSwordPattern && k.foeMiddle(s).sub(k.foeMiddle(f)).len() < swordReach
	}
	if !near {
		return
	}
	m := k.foeMiddle(f)
	k.fx.flash(m, fireGlow, 90, 28)
	k.fx.sparks(m, 40, f.Colour, 1.3)
	k.fx.sparks(m, 26, fireGlow, 1.1)
	k.fx.wave(m, 1.5)
	k.fx.dust(m.add(point{0, 5}), 14)
	k.fx.shake = max(k.fx.shake, 1.0)
}

func (k *Look) drawDragon(i int, f *foe, front, shine canvas) {
	c, white := f.Colour, rgb{1, 1, 1}
	skin := rgb{0.13, 0.14, 0.20}.mix(c, 0.30)
	k.glows.round(shine, k.foeMiddle(f), 9.5, c.mul(0.20))
	sin, cos := math.Sincos(f.Phase)

	if f.Awake > 0.5 { // from behind, climbing
		at := func(x, y float64) point { return f.At.add(point{6 + x, 10.5 - y}) }
		open := (f.Awake - 0.5) * 2
		beat := 0.6 * math.Sin(k.time*7+float64(i))
		for _, s := range []float64{-1, 1} {
			root, wrist, tip := at(0.6*s, 6.2), at(3.0*s*open, 8.8+beat), at(6.0*s*open, 7.0+1.5*beat)
			wing := []point{root, wrist, tip, at(4.0*s*open, 5.6), at(2.2*s*open, 5.2), at(0.6*s, 4.2)}
			front.polygon(wing, skin.mul(0.7).opaque())
			shine.path(wing[:3], 0.42, c.mul(0.8).opaque())
			shine.path(wing[2:], 0.25, c.mul(0.45).opaque())
			foot := at(2.2*s, 1.0+0.9*sin*s)
			front.path([]point{at(0.8*s, 3), at(2.4*s, 2.6), foot}, 1.0, skin.mul(1.4).opaque())
			shine.circle(foot, 0.4, c.opaque())
		}
		front.line(at(0, 2.8), at(0, 7.2), 2.8, skin.opaque())
		tail := []point{at(0, 3), at(0.5*sin, 1.6), at(1.3*sin, 0.2)}
		front.path(tail, 1.1, skin.mul(1.2).opaque())
		shine.path(tail, 0.3, c.mul(0.7).opaque())
		front.circle(at(0, 8.6), 1.7, skin.mul(1.3).opaque())
		shine.ring(at(0, 8.6), 1.6, 0.3, c.mul(0.7).opaque())
		for n := range 4 { // the ridge down its back
			shine.circle(at(0, 7.6-1.5*float64(n)), 0.45, c.mix(white, 0.3).mul(0.8).opaque())
		}
		return
	}

	side := math.Copysign(math.Max(0.25, math.Abs(f.Facing)), f.Facing)
	bob := 0.25 * math.Cos(2*f.Phase)
	at := func(x, y float64) point { return f.At.add(point{6 + x*side, 10 - y}) }
	// The tail, swinging behind.
	sway := 0.5 * math.Sin(k.time*4+float64(i)*2)
	tail := []point{at(-0.6, 3.2), at(-2.4, 1.7), at(-4.2, 1.2+0.5*sway), at(-5.8, 2.2+sway)}
	for n := range 3 {
		front.line(tail[n], tail[n+1], 1.9-0.55*float64(n), skin.mul(1.1).opaque())
	}
	shine.path(tail, 0.32, c.mul(0.7).opaque())
	for n := range 2 { // legs
		s := float64(1 - 2*n)
		foot := at(0.2+dragonStride/4*cos*s, math.Max(0.2, 1.3*sin*s))
		knee := at(0.9+1.0*cos*s, 1.9)
		front.path([]point{at(-0.2, 3.4), knee, foot}, 1.35-0.2*float64(n), skin.mul(1.5-0.5*float64(n)).opaque())
		shine.line(foot, foot.add(point{1.1 * side, 0}), 0.45, c.mul(0.9).opaque())
	}
	// A wing, folded.
	wing := []point{at(0.2, 6.6+bob), at(-2.6, 8.6+bob+0.4*sway), at(-3.4, 5.4+bob), at(-1.8, 5.0+bob), at(-1.4, 3.9+bob)}
	front.polygon(wing, skin.mul(0.75).opaque())
	shine.path(wing[:3], 0.38, c.mul(0.65).opaque())
	shine.path(wing[2:], 0.22, c.mul(0.35).opaque())
	// Its body, neck and head.
	body := []point{at(-1.6, 3.2+bob), at(-1.0, 5.4+bob), at(0.2, 7.4+bob), at(1.4, 7.6+bob), at(1.5, 5.8+bob), at(1.9, 4.2+bob), at(0.9, 2.5+bob)}
	front.polygon(body, skin.mul(1.15).opaque())
	shine.path(body[:3], 0.4, c.mul(0.8).opaque())
	shine.path([]point{body[4], body[5], body[6]}, 0.35, fireGlow.mul(0.45+0.15*math.Sin(k.time*dragonFlicker)).opaque())
	arm := at(3.4, 4.9+bob+0.4*sin)
	front.path([]point{at(1.2, 5.8+bob), at(2.2, 4.8+bob), arm}, 0.8, skin.mul(1.6).opaque())
	shine.circle(arm, 0.35, c.opaque())
	jaw := 0.35 + 0.35*math.Sin(k.time*3+float64(i))
	head := []point{at(-0.2, 7.6+bob), at(0.2, 9.4+bob), at(2.2, 9.8+bob), at(5.0, 8.7+bob), at(5.0, 8.1+bob), at(2.4, 7.9+bob)}
	front.polygon(head, skin.mul(1.35).opaque())
	front.polygon([]point{at(1.0, 7.7+bob), at(4.4, 7.4+bob-jaw), at(1.4, 6.8+bob)}, skin.mul(1.2).opaque())
	shine.path(head[1:5], 0.38, c.mul(0.85).opaque())
	shine.line(at(0.4, 9.4+bob), at(-1.3, 10.6+bob), 0.5, c.mix(white, 0.3).mul(0.9).opaque()) // a horn
	shine.circle(at(2.2, 8.9+bob), 0.42, rgb{1, 0.85, 0.35}.opaque())
	k.glows.round(shine, at(3.8, 7.8+bob), 2.4, fireGlow.mul(0.35+0.3*jaw))
}

func (k *Look) dragonLight(f *foe) (point, rgb, float64) {
	return f.At.add(point{6, 3}), f.Colour.mul(0.40).mix(fireGlow, 0.18), 48
}

func (k *Look) updateSword(_ int, f *foe, fresh bool, step point) {
	if fresh {
		k.fx.flash(k.foeMiddle(f), f.Colour, 50, 12)
	}
	if f.heading != (point{}) {
		want := math.Atan2(f.heading.Y, f.heading.X)
		if step != (point{}) {
			want = math.Atan2(step.Y, step.X)
		}
		if fresh || f.Age < 3 {
			f.Turn = want
		}
		f.Turn += math.Remainder(want-f.Turn, 2*math.Pi) * 0.25
	} else if f.Pattern == lastSwordPattern {
		f.Turn = math.Pi
	}
}

func (k *Look) drawSword(_ int, f *foe, front, shine canvas) {
	m, c, white := k.foeMiddle(f), f.Colour, rgb{1, 1, 1}
	sin, cos := math.Sincos(f.Turn)
	at := func(x, y float64) point { return m.add(point{x*cos - y*sin, x*sin + y*cos}) }
	k.drawTrail(shine, f, 11, 1.8, 0.55)
	k.glows.round(shine, m, 6.5, c.mul(0.35))
	blade := []point{at(-2.6, -0.75), at(4.2, -0.6), at(6.0, 0), at(4.2, 0.6), at(-2.6, 0.75)}
	front.polygon(blade, rgb{0.62, 0.66, 0.78}.opaque())
	shine.path(blade, 0.35, c.mix(white, 0.45).opaque())
	shine.line(at(-2, 0), at(5, 0), 0.3, white.mul(0.7).opaque())
	front.line(at(-2.8, -2.1), at(-2.8, 2.1), 1.0, k.theme.Torso.opaque())
	shine.line(at(-2.8, -2.1), at(-2.8, 2.1), 0.45, c.opaque())
	front.line(at(-3, 0), at(-5.2, 0), 1.0, suitDark.opaque())
	shine.circle(at(-5.4, 0), 0.6, c.mix(white, 0.3).opaque())
}

func (k *Look) swordLight(f *foe) (point, rgb, float64) {
	return k.foeMiddle(f), f.Colour.mix(rgb{1, 1, 1}, 0.3).mul(0.6), 44
}
