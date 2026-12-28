package modern

import "math"

// Level 5's vampires hang asleep from the gable, wrapped in their wings, each
// until some bombs are taken; then they fly, beating their wings, towards the
// player whenever they're level with them.

// Their sprite patterns: hanging, then six of a wing beat, up first.
const (
	hangingPattern     = 0xA4
	firstFlyingPattern = 0xA8
)

var (
	vampireSkin = rgb{0.085, 0.075, 0.115}
	vampireEye  = rgb{1.0, 0.16, 0.10}
)

func (k *Look) updateVampire(i int, f *foe, fresh bool, step point) {
	pattern := f.Pattern
	if pattern == hangingPattern {
		f.Awake = 0
		return
	}
	m := k.foeMiddle(f)
	if fresh { // it has come round the screen's edge
		f.Awake = 1
	} else if f.was == hangingPattern {
		f.Heat = 1
		k.fx.flash(m, vampireEye, 70, 30)
		k.fx.sparks(m, 16, f.Colour, 0.8)
		k.fx.dust(f.At.add(point{5, 0}), 8)
		k.fx.wave(m, 1.0)
	}
	if step != (point{}) && f.heading != (point{}) && (step.X == 0) != (f.heading.X == 0) {
		f.Heat = 1 // it has seen the player
		k.fx.flash(m, vampireEye.mul(0.6), 45, 16)
	}
	f.Awake += (1 - f.Awake) * 0.07
	// The beat goes on between the original's pictures, with them.
	const beat = 6 * 7 // frames
	want := float64(pattern-firstFlyingPattern) / 4 * 2 * math.Pi / 6
	f.Phase += 2 * math.Pi / beat
	f.Phase += math.Remainder(want-f.Phase, 2*math.Pi) * 0.12
	lean := 0.0
	if f.heading.X != 0 {
		lean = math.Copysign(0.35, f.heading.X)
	}
	f.Turn += (lean - f.Turn) * 0.1
}

// drawVampire draws it as it flies, or with that turned upside down and its
// wings folded, as it hangs.
func (k *Look) drawVampire(i int, f *foe, front, shine canvas) {
	c, open := f.Colour, f.Awake*f.Awake*(3-2*f.Awake)
	hang := 1 - open
	m := k.foeMiddle(f).add(point{0, 0.4 * open * math.Sin(f.Phase)})
	turn := f.Turn*open + math.Pi*hang + 0.07*hang*math.Sin(k.time*1.4+float64(i)*1.8)
	if hang > 0 && open == 0 { // it sways from its feet
		m = m.add(point{0.25 * math.Sin(k.time*1.4+float64(i)*1.8), 0})
	}
	sin, cos := math.Sincos(turn)
	at := func(x, y float64) point { return m.add(point{x*cos + y*sin, x*sin - y*cos}) }
	wing := math.Cos(f.Phase)

	k.drawTrail(shine, f, 12, 2.2, 0.05*open)
	k.glows.round(shine, m, 8.5, c.mul(0.15+0.03*open).mix(vampireEye, 0.25*f.Heat))
	for _, s := range []float64{-1, 1} {
		p := func(folded, spread point) point {
			q := folded.lerp(spread, open)
			return at(s*q.X, q.Y)
		}
		root := p(point{0.5, 1.6}, point{0.7, 1.2})
		wrist := p(point{2.7, 0.9}, point{2.7, 1.9 + 1.5*wing})
		tip := p(point{0.7, -2.6}, point{5.6, 0.3 + 3.0*wing})
		first := p(point{1.2, -1.6}, point{3.9, -0.7 + 1.5*wing})
		rib := p(point{1.6, -1.2}, point{3.0, -1.5 + 1.0*wing})
		second := p(point{1.0, -0.8}, point{1.9, -0.6 + 0.5*wing})
		foot := p(point{0.4, -1.4}, point{0.7, -1.6})
		skin := []point{root, wrist, tip, first, rib, second, foot}
		front.polygon(skin, vampireSkin.mix(c, 0.10).opaque())
		shine.path([]point{root, wrist, tip}, 0.38, c.mul(0.62).opaque())
		shine.path([]point{tip, first, rib, second, foot}, 0.22, c.mul(0.34).opaque())
		shine.line(wrist, rib, 0.2, c.mul(0.30).opaque())
		// A foot, holding on as it hangs.
		shine.line(at(s*0.5, -2.2), at(s*(0.6+0.5*hang), -2.8-0.7*hang), 0.35, c.mul(0.5).opaque())
	}
	front.line(at(0, -1.6), at(0, 0.8), 1.9, vampireSkin.mul(1.5).mix(c, 0.10).opaque())
	head := at(0, 2.2)
	for _, s := range []float64{-1, 1} { // its ears
		ear := []point{at(s*0.1, 2.9), at(s*1.15, 4.2), at(s*1.2, 2.3)}
		front.polygon(ear, vampireSkin.mul(1.6).opaque())
		shine.path(ear, 0.25, c.mul(0.5).opaque())
	}
	front.circle(head, 1.3, vampireSkin.mul(1.6).mix(c, 0.10).opaque())
	shine.ring(head, 1.25, 0.2, c.mul(0.28).opaque())
	for _, s := range []float64{-1, 1} {
		eye := at(s*0.52, 2.3)
		if open < 0.1 { // closed
			shine.line(eye.add(point{-0.22, 0}), eye.add(point{0.22, 0}), 0.18, vampireEye.mul(0.45).opaque())
			continue
		}
		shine.circle(eye, 0.33, vampireEye.mix(rgb{1, 0.9, 0.7}, 0.12+0.4*f.Heat).opaque())
		k.glows.round(shine, eye, 0.9+1.8*f.Heat, vampireEye.mul((0.3+0.4*f.Heat)*open))
	}
}

func (k *Look) vampireLight(f *foe) (point, rgb, float64) {
	return k.foeMiddle(f), f.Colour.mul(0.24).mix(vampireEye, 0.08*f.Awake+0.4*f.Heat), 42
}
