package modern

import (
	"math"

	"jumpman/internal/screen"
)

// Level 11's bombs, which sit about until they take fright and run: then they
// have legs, and eyes that look back at the player. The sitting ones the level
// has drawn in a colour of their own.

// pixelSitting is that colour.
const pixelSitting = 10

const runawayMiddle = pixelBombSize / 2

// ranOff reports whether the sitting bomb that was at p has taken to its heels,
// not been taken: then one bomb fewer is left, and the player is there.
func (k *Look) ranOff(p point) bool {
	if !k.has("runaways") {
		return false
	}
	d := k.player.add(point{0, -5}).sub(p)
	return k.sinceTaken > 0 || math.Abs(d.X) > 14 || math.Abs(d.Y) > 14
}

func (k *Look) updateRunaway(i int, f *foe, fresh bool, step point) {
	if fresh {
		f.Phase = float64(i) * 2
		if f.target.X > 2 && f.target.X < screen.Width-10 { // it has just taken fright
			f.Heat = 1
			k.fx.dust(f.At.add(point{3, 6}), 6)
			k.fx.flash(k.foeMiddle(f), f.Colour.mul(0.7), 42, 16)
		}
	}
	f.Phase += 0.42
	if m := k.foeMiddle(f); k.bombsLeft == 0 && k.sinceTaken == 0 && !k.ranOff(m) { // the last: the game stops with it there
		k.bombAt = m
		k.fx.bombTaken(m)
	}
	want := 0.0
	if k.figure.Shown {
		want = max(-1, min(1, (k.figure.At.X-f.At.X)/12))
	}
	f.Facing += (want - f.Facing) * 0.15
}

// runawayGone is one taken, or sitting down again.
func (k *Look) runawayGone(f *foe) {
	m := f.target.add(f.kind.middle)
	for _, b := range k.level.Bombs {
		if d := b.sub(m); math.Abs(d.X) <= 4 && math.Abs(d.Y) <= 4 {
			k.fx.dust(f.At.add(point{3, 6}), 6)
			return
		}
	}
	if k.sinceTaken < 4 {
		k.bombAt = m
		k.fx.bombTaken(m)
	}
}

func (k *Look) drawRunaway(i int, f *foe, front, shine canvas) {
	m, c := k.foeMiddle(f), f.Colour
	hop := math.Abs(math.Sin(f.Phase))
	m.Y -= 0.9 * hop
	for n := range 2 {
		s := float64(1 - 2*n)
		sin, cos := math.Sincos(f.Phase + float64(n)*math.Pi)
		foot := f.At.add(point{3 + 1.0*s + 1.9*cos*0.7, 6.4 - max(0, 1.5*sin)})
		hip := m.add(point{0.9 * s, 2.4})
		knee := hip.lerp(foot, 0.5).add(point{0.6 * s, 0})
		front.path([]point{hip, knee, foot}, 0.95, robotDark.opaque())
		shine.path([]point{hip, knee, foot}, 0.5, c.mul(0.8).opaque())
		shine.line(foot.add(point{-0.5, 0}), foot.add(point{0.5, 0}), 0.55, c.opaque())
	}
	for n := range 4 { // the bomb it is
		sin, cos := math.Sincos(float64(n) * math.Pi / 2)
		p := m.add(point{cos, sin}.mul(2.1))
		front.circle(p, 1.5, robotDark.opaque())
		front.circle(p, 1.2, c.mul(0.45).opaque())
		shine.ring(p, 1.15, 0.35, c.mul(0.75).opaque())
	}
	front.circle(m, 1.7, c.mul(0.3).opaque())
	for _, s := range []float64{-1, 1} {
		eye := m.add(point{0.85 * s, -0.7})
		front.circle(eye, 1.05, robotDark.opaque())
		shine.ring(eye.add(point{-0.12 * f.Facing, 0}), 0.55, 0.4, rgb{0.9, 0.93, 1}.opaque())
	}
	k.glows.round(shine, m, 8, c.mul(0.16+0.35*f.Heat))
}

func (k *Look) runawayLight(f *foe) (point, rgb, float64) {
	return k.foeMiddle(f), f.Colour.mul(0.55 + 0.3*f.Heat), 46
}
