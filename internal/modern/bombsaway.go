package modern

import "math"

// Level 3's bombs, which fall through everything and explode at the bottom.
// The original's explosion lasts 5 pictures, 2 frames each, in the colours its
// sprite takes; here the fire outlives them a little, fading, no wider.

// firstBlastPattern is the first of the explosion's sprite patterns.
const firstBlastPattern = 0xCC

const blastLife = 26

// blast is an explosion.
type blast struct {
	At     point // in the middle of its foot
	Colour rgb
	Age    float64
}

func (b *blast) fade() float64 { return 1 - b.Age/blastLife }

func (k *Look) updateFallingBomb(_ int, f *foe, fresh bool, step point) {
	if f.was < firstBlastPattern && f.Pattern >= firstBlastPattern && !fresh {
		at := f.target.add(point{8, 8})
		k.blasts = append(k.blasts, blast{At: at, Colour: f.Colour})
		k.fx.flash(at.add(point{0, -4}), rgb{0.8, 0.5, 0.35}, 85, 14)
		k.fx.sparks(at.add(point{0, -2}), 30, rgb{1.0, 0.62, 0.25}, 1.3)
		k.fx.sparks(at.add(point{0, -2}), 18, f.Colour, 1.0)
		k.fx.dust(at, 14)
		k.fx.wave(at.add(point{0, -3}), 1.3)
		k.fx.shake = max(k.fx.shake, 0.9)
	}
	f.Phase += 0.22
	if f.Pattern >= firstBlastPattern {
		for i := range k.blasts {
			if b := &k.blasts[i]; b.At == f.target.add(point{8, 8}) {
				b.Colour = b.Colour.mix(f.Colour, 0.5)
			}
		}
	} else if between(0, 1) < 0.5 {
		k.fx.add(particle{At: f.At.add(point{between(3, 5), 0}), V: point{between(-0.15, 0.15), between(-0.1, 0.35)},
			Colour: f.Colour.mul(between(0.4, 0.9)), Size: between(0.25, 0.45), Life: between(12, 30), Drag: 0.97})
	}
}

func (k *Look) updateBlasts() {
	keep := k.blasts[:0]
	for _, b := range k.blasts {
		if b.Age++; b.Age < blastLife {
			keep = append(keep, b)
		}
	}
	k.blasts = keep
}

// drawFallingBomb draws it nose down, spinning round its length: its fins and
// the stripe on it go round.
func (k *Look) drawFallingBomb(_ int, f *foe, front, shine canvas) {
	if f.Pattern >= firstBlastPattern {
		return // a blast
	}
	m, c, white := k.foeMiddle(f), f.Colour, rgb{1, 1, 1}
	at := func(x, y float64) point { return m.add(point{x, y}) }
	k.drawTrail(shine, f, len(f.Trail), 2.0, 0.55)
	k.glows.round(shine, m, 7.5, c.mul(0.26))

	for n := range 2 { // two pairs of fins
		wide := 2.5 * math.Cos(f.Phase+float64(n)*math.Pi/2)
		fins := []point{at(-wide, -4.2), at(-wide, -2.6), at(0, -0.8), at(wide, -2.6), at(wide, -4.2), at(0, -3.0)}
		front.polygon(fins, rgb{0.34, 0.32, 0.40}.mix(c, 0.25).opaque())
		shine.path([]point{fins[1], fins[0], fins[5], fins[4], fins[3]}, 0.32, c.mul(0.65).opaque())
	}
	body := func(grow float64) (ps []point) {
		for i := range 16 {
			sin, cos := math.Sincos(float64(i) * math.Pi / 8)
			ps = append(ps, at((1.75+grow)*sin*(1-0.18*cos), 0.8-(3.0+grow)*cos))
		}
		return ps
	}
	front.polygon(body(0.35), robotDark.opaque())
	front.polygon(body(0), rgb{0.22, 0.20, 0.27}.mix(c, 0.22).opaque())
	outline := body(-0.1)
	shine.path(append(outline, outline[0]), 0.35, c.mul(0.75).opaque())
	if s := math.Sin(f.Phase); math.Cos(f.Phase) > 0 {
		shine.line(at(1.2*s, -0.6), at(1.2*s, 1.6), 0.5, c.mix(white, 0.3).mul(0.8).opaque())
	}
	shine.circle(at(0, 3.0), 0.75, c.mix(white, 0.75).opaque()) // its nose
	k.glows.round(shine, at(0, 3.2), 3, c.mix(white, 0.4).mul(0.6))
}

func (k *Look) drawBlasts(shine canvas) {
	white := rgb{1, 1, 1}
	for i := range k.blasts {
		b := &k.blasts[i]
		fade := b.fade()
		grow := 1 - math.Pow(1-min(1, b.Age/12), 3)
		hot := b.Colour.mix(white, 0.5*fade)
		k.glows.round(shine, b.At.add(point{0, -3}), 5+8*grow, b.Colour.mul(0.38*fade))
		k.glows.round(shine, b.At.add(point{0, -3}), 2+3.5*grow, rgb{1.0, 0.55, 0.2}.mix(hot, fade).mul(0.42*fade*fade))
		k.glows.spot(shine, b.At, point{4 + 6*grow, 0}, 1.5, rgb{1.0, 0.45, 0.15}.mix(b.Colour, 0.4).mul(0.4*fade))
		// Tongues of fire, up and to the sides, as the original's.
		for n := range 7 {
			turn := (float64(n)-3)*0.44 + 0.12*math.Sin(b.Age*0.5+float64(n)*2)
			sin, cos := math.Sincos(turn)
			long := (4.5 + 3.5*math.Abs(math.Sin(float64(n)*2.3+b.At.X))) * grow
			tip := b.At.add(point{sin * long, -cos * long * 0.95})
			k.glows.spot(shine, b.At.lerp(tip, 0.55), tip.sub(b.At).mul(0.6), 1.1*fade+0.3, rgb{1.0, 0.55, 0.2}.mix(b.Colour, 0.45).mul(0.45*fade))
		}
	}
}

func (k *Look) fallingBombLight(f *foe) (point, rgb, float64) {
	if f.Pattern >= firstBlastPattern {
		return k.foeMiddle(f), rgb{}, 0
	}
	return k.foeMiddle(f), f.Colour.mul(0.55), 50
}
