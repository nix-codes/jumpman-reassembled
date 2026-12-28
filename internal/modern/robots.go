package modern

import "math"

// Level 2's robots. The original's have no arms: a round head whose face
// looks where they go, a thin spine, and long bowed legs. They wait, looking
// left and right, until a bomb taken sends them off.

const (
	robotHeight = 12
	robotStride = 14.0 // pixels in a cycle of both legs
	robotWaits  = 12   // frames without a step and it's waiting
)

var robotDark = rgb{0.02, 0.025, 0.04}

func (k *Look) updateRobot(i int, f *foe, fresh bool, step point) {
	if step != (point{}) && f.still > robotWaits { // sent off
		eye := k.foeMiddle(f).add(point{0, -4})
		f.Heat = 1
		k.fx.flash(eye, f.Colour, 60, 26)
		k.fx.sparks(eye, 14, f.Colour, 0.8)
		k.fx.wave(eye, 0.8)
	}
	walking := step != (point{}) || f.still < robotWaits
	want, awake := math.Sin(k.time*1.7+float64(i)*2), 0.0
	if walking {
		awake = 1
		if step == (point{}) {
			step = f.heading
		}
		want = 0 // up or down, its back to us
		if step.X != 0 {
			want = math.Copysign(1, step.X)
		}
	}
	f.Awake += (awake - f.Awake) * 0.15
	f.Facing += (want - f.Facing) * 0.2
	moved := k.foeMiddle(f).sub(f.Trail[0])
	if f.climbing() {
		f.Phase += moved.Y * 2 * math.Pi / robotStride
		return
	}
	was := math.Floor(f.Phase / math.Pi)
	f.Phase += math.Abs(moved.X) * 2 * math.Pi / robotStride
	if math.Floor(f.Phase/math.Pi) != was { // a foot comes down
		k.fx.dust(f.At.add(point{5, robotHeight}), 2)
	}
}

// climbing reports whether a robot is on its way straight up or down.
func (f *foe) climbing() bool {
	return f.still < robotWaits && f.heading.X == 0 && f.heading.Y != 0
}

func (k *Look) drawRobot(_ int, f *foe, front, shine canvas) {
	c, metal := f.Colour, rgb{0.20, 0.21, 0.25}.mix(f.Colour, 0.30)
	feet := f.At.add(point{5, robotHeight})
	at := func(x, y float64) point { return feet.add(point{x, -y}) }
	sin, cos := math.Sincos(f.Phase)
	walk := f.Awake
	climbs := f.climbing()
	bob := 0.25 * walk * math.Cos(2*f.Phase)
	if walk < 0.5 {
		bob = 0.12 * math.Sin(k.time*2.4)
	}
	hip, neck, head := at(0, 5.1+bob), at(0.2*f.Facing*walk, 8.2+bob), at(0.3*f.Facing*walk, 10.1+bob)

	k.glows.round(shine, at(0, 6), 9, c.mul(0.10+0.08*walk+0.2*f.Heat))
	for n := range 2 {
		s := float64(1 - 2*n)
		foot := point{s * 2.5, 0}
		if climbs {
			foot = point{s * 2.4, 1.0 + 1.0*s*sin}
		} else {
			foot = foot.lerp(point{s * robotStride / 4 * cos, math.Max(0, 1.7*s*sin)}, walk)
		}
		end := at(foot.X, foot.Y)
		// The knees are out to the sides, as the original's, and in front as
		// it walks.
		out := 2.6 * s
		if !climbs {
			out += (1.1*f.Facing - out) * walk
		}
		knee := hip.lerp(end, 0.45).add(point{out, 0})
		leg := []point{hip, knee, end}
		front.path(leg, 1.35, robotDark.opaque())
		front.path(leg, 0.9, metal.opaque())
		shine.path(leg, 0.35, c.mul(0.55).opaque())
		front.circle(knee, 0.75, metal.mul(1.4).opaque())
		shine.line(end.add(point{-0.8, -0.2}), end.add(point{0.8, -0.2}), 0.45, c.mul(0.75).opaque())
	}
	front.line(hip, neck, 2.1, robotDark.opaque())
	front.line(hip, neck, 1.5, metal.opaque())
	for i := range 3 { // its spine
		p := hip.lerp(neck, 0.15+0.35*float64(i))
		shine.line(p.add(point{-0.5, 0}), p.add(point{0.5, 0}), 0.35, c.mul(0.7).opaque())
	}
	front.circle(head, 2.25, robotDark.opaque())
	front.circle(head, 1.9, metal.mul(0.8).opaque())
	shine.ring(head, 1.9, 0.38, c.mul(0.7).opaque())
	if climbs { // the back of its head
		shine.circle(head, 0.5, c.mul(0.7).opaque())
		return
	}
	// Its eye goes along its visor.
	bright := 0.6 + 0.4*walk + 0.5*f.Heat
	eye := head.add(point{1.0 * f.Facing, 0})
	front.line(head.add(point{-1.2, 0}), head.add(point{1.2, 0}), 1.1, robotDark.opaque())
	shine.line(eye.add(point{-0.4, 0}), eye.add(point{0.4, 0}), 0.75, c.mix(rgb{1, 1, 1}, 0.6).mul(bright).opaque())
	k.glows.round(shine, eye, 2.8, c.mul(0.5*bright))
}

func (k *Look) robotLight(f *foe) (point, rgb, float64) {
	return f.At.add(point{5, 2}), f.Colour.mul(0.28 + 0.22*f.Awake + 0.4*f.Heat), 46
}
