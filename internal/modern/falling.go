package modern

import "math"

// Level 9's pieces of girder, which fall through the girders below and knock
// them up; and level 10's flames, which the player leaves where they jump and
// which burn a hole there.

func (k *Look) updatePiece(_ int, f *foe, fresh bool, step point) {
	if fresh {
		k.fx.dust(f.At.add(point{3, 0}), 8)
	}
	if step.Y > 5 { // through a girder
		f.Heat = 1
	}
	f.Turn = 0.16*math.Sin(f.Age*0.21) + 0.3*f.Heat*math.Sin(f.Age*0.6)
	if between(0, 1) < 0.6 {
		k.fx.add(particle{At: f.At.add(point{between(0, 6), 0}), V: point{between(-0.12, 0.12), between(-0.1, 0.5)},
			Colour: fireGlow.mix(f.Colour, 0.4).mul(between(0.3, 0.8)), Size: between(0.2, 0.45), Life: between(12, 30), Drag: 0.97})
	}
}

// pieceGone is it reaching the bottom.
func (k *Look) pieceGone(f *foe) {
	if at := f.target.add(point{3, 6}); at.Y > 160 {
		k.fx.dust(point{at.X, 172}, 14)
		k.fx.sparks(point{at.X, 172}, 16, f.Colour, 1.0)
		k.fx.flash(point{at.X, 170}, f.Colour, 50, 16)
		k.fx.shake = max(k.fx.shake, 0.8)
	}
}

func (k *Look) drawPiece(_ int, f *foe, front, shine canvas) {
	m, c, t := k.foeMiddle(f), f.Colour, &k.theme
	sin, cos := math.Sincos(f.Turn)
	at := func(x, y float64) point { return m.add(point{x*cos - y*sin, x*sin + y*cos}) }
	k.drawTrail(shine, f, len(f.Trail), 3.2, 0.32)
	k.glows.round(shine, m, 9, c.mix(fireGlow, 0.5).mul(0.24+0.3*f.Heat))
	box := func(r float64) []point { return []point{at(-r, -r), at(r, -r), at(r, r), at(-r, r)} }
	front.polygon(box(3.3), robotDark.opaque())
	front.polygon(box(2.0), t.Web.opaque())
	for _, s := range []float64{-1, 1} {
		front.line(at(-2.4, 2.3*s), at(2.4, 2.3*s), 1.5, t.Beam.mul(1.6).opaque())
		front.line(at(2.3*s, -2), at(2.3*s, 2), 1.3, t.Beam.mul(1.2).opaque())
	}
	shine.line(at(-2.7, -2.8), at(2.7, -2.8), 0.6, c.mul(0.9).opaque())
	// Its underside is hot.
	shine.line(at(-2.7, 2.8), at(2.7, 2.8), 0.7, fireGlow.mix(rgb{1, 1, 0.8}, 0.3).mul(0.9).opaque())
	k.glows.spot(shine, at(0, 3), point{3.6, 0}, 1.8, fireGlow.mul(0.55))
}

func (k *Look) pieceLight(f *foe) (point, rgb, float64) {
	return k.foeMiddle(f), f.Colour.mix(fireGlow, 0.5).mul(0.55 + 0.3*f.Heat), 52
}

// A flame's pictures: each is two sprites, of which the left one is drawn.
const (
	flamePictures = 0xA4
	flameWide     = 8 // from one picture's pattern to the next's
)

func leftFlame(f *foe) bool { return (f.Pattern-flamePictures)%flameWide == 0 }

func (k *Look) updateFlame(_ int, f *foe, fresh bool, step point) {
	if !leftFlame(f) {
		return
	}
	foot := f.At.add(point{12, 5})
	if fresh {
		f.Phase = between(0, 1)
		k.fx.flash(foot, fireGlow, 75, 24)
		k.fx.sparks(foot, 22, fireGlow, 1.0)
	}
	want := 0.55 + 0.35*float64((f.Pattern-flamePictures)/flameWide)
	f.Awake += (want - f.Awake) * 0.25
	k.ember(foot.add(point{between(-5, 5), between(-4, 1)}))
}

func (k *Look) drawFlame(_ int, f *foe, front, shine canvas) {
	if !leftFlame(f) {
		return
	}
	base := f.At.add(point{12, 7})
	k.drawFire(shine, fire{Base: base, Power: f.Awake, seed: f.Phase})
	k.glows.spot(shine, base.add(point{0, -2}), point{9, 0}, 4, f.Colour.mul(0.30*f.Awake)) // the original's colours
}

func (k *Look) flameLight(f *foe) (point, rgb, float64) {
	if !leftFlame(f) {
		return point{}, rgb{}, 0
	}
	return k.foeMiddle(f), fireGlow.mix(f.Colour, 0.3).mul(1.1 * f.Awake), 74
}

// burnt is a piece of the level that a flame has burnt away.
func (k *Look) burnt(at point) {
	for range 10 {
		k.ember(at.add(point{between(-4, 4), between(-3, 3)}))
	}
	k.fx.sparks(at, 10, fireGlow, 0.7)
	for range 2 {
		k.fx.chunks = append(k.fx.chunks, chunk{At: at.add(point{between(-3, 3), 2}), V: point{between(-0.2, 0.2), between(0, 0.2)},
			Spin: between(-0.15, 0.15), Size: between(0.8, 1.4), Life: 120, Glow: fireGlow})
	}
}
