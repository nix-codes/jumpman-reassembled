package modern

import (
	"slices"

	"math"

	"jumpman/internal/screen"
)

// What moves in the title's demo besides the player: something that gnaws its
// way down the ladders on the left and up again, shots, a star that comes down
// and goes, and a sword with a bird after it. They're a path's sprites.

const (
	firstJaws, lastJaws           = 0xC0, 0xD4 // two each to the right, left, and up or down
	firstStar, lastStar           = 0xD8, 0xDC
	firstTitleSword               = 0xE0
	lastTitleSword                = 0xE4
	firstTitleBird, lastTitleBird = 0xE8, 0xEC
	firstTitleShot, lastTitleShot = 0xF0, 0xF4
)

var titleKinds = []*foeKind{
	{first: firstJaws, last: lastJaws, middle: point{6, 4},
		update: (*Look).updateJaws, draw: (*Look).drawJaws, light: (*Look).jawsLight},
	{first: firstStar, last: lastStar, middle: point{6, 4},
		update: (*Look).updateStar, draw: (*Look).drawStar, light: (*Look).swordLight},
	{first: firstTitleSword, last: lastTitleSword, middle: point{6, 3.5},
		update: (*Look).updateSword, draw: (*Look).drawSword, light: (*Look).swordLight},
	{first: firstTitleBird, last: lastTitleBird, middle: point{6, 3.5},
		update: (*Look).updateTitleBird, draw: (*Look).drawRoost, light: (*Look).roostLight},
	{first: firstTitleShot, last: lastTitleShot, middle: point{6.5, 4},
		update: (*Look).updateTitleShot, draw: (*Look).drawTitleShot, light: (*Look).swordLight},
}

// moveTitleFoes moves them, each in its place in the sprites' order.
func (k *Look) moveTitleFoes(s *screen.Screen) {
	k.foeKinds, k.foeSprites = slices.Clone(titleKinds), nil // a level writes over it
	for _, a := range s.Sprites {
		if a.Y == screen.SpriteListEnd {
			break
		}
		if a.Pattern < firstJaws {
			continue
		}
		if a.Colour&0x0F == 0 { // it isn't seen
			a.Pattern = 0
		}
		k.foeSprites = append(k.foeSprites, a)
	}
	k.moveFoes()
}

func (k *Look) updateJaws(_ int, f *foe, fresh bool, step point) {
	want := f.Facing
	switch p := f.Pattern; {
	case p < firstJaws+8:
		want = 1
	case p < firstJaws+16:
		want = -1
	}
	f.Facing += (want - f.Facing) * 0.2
	f.Phase += 0.28
	if between(0, 1) < 0.12 { // crumbs
		k.fx.add(particle{At: k.foeMiddle(f).add(point{5 * f.Facing, 1}), V: point{between(-0.2, 0.3) * f.Facing, between(-0.3, 0)}, Colour: f.Colour.mul(0.7),
			Size: between(0.2, 0.4), Life: between(14, 30), Fall: 0.03})
	}
}

// drawJaws draws it as the original's is: a head all teeth, on treads.
func (k *Look) drawJaws(_ int, f *foe, front, shine canvas) {
	c, metal := f.Colour.mix(rgb{1, 1, 1}, 0.08), rgb{0.13, 0.14, 0.17}.mix(f.Colour, 0.10)
	side := math.Copysign(math.Max(0.3, math.Abs(f.Facing)), f.Facing)
	at := func(x, y float64) point { return k.foeMiddle(f).add(point{x * side, y}) }
	open := 0.9 + 0.9*math.Sin(f.Phase)
	k.glows.round(shine, at(0, 0), 10, c.mul(0.10))

	upper := []point{at(-5.6, 0.4), at(-5.6, -3.0), at(-4.4, -4.2), at(4.6, -4.2), at(5.8, -3.2), at(5.8, -1.2-0.4*open), at(-1.8, -0.4)}
	lower := []point{at(-5.6, 0.2), at(-1.8, 0.6), at(5.6, 1.2+0.5*open), at(5.6, 2.6+0.3*open), at(4.4, 3.4), at(-4.6, 3.4), at(-5.6, 2.4)}
	for _, jaw := range [][]point{lower, upper} {
		front.path(append(jaw, jaw[0]), 0.9, robotDark.opaque())
		front.polygon(jaw, metal.opaque())
		shine.path(append(jaw, jaw[0]), 0.42, c.mul(0.7).opaque())
	}
	k.glows.spot(shine, at(1.5, 0.3), point{3.5, 0}, 1.5, fireGlow.mul(0.35)) // its throat
	for n := range 4 {
		x := -0.6 + 1.7*float64(n)
		up, down := 0.5+0.12*x+0.07*x*open, 0.7+0.1*x+0.08*x*open
		front.polygon([]point{at(x-0.6, -up), at(x+0.6, -up), at(x, -up+1.3)}, rgb{0.75, 0.80, 0.80}.opaque())
		front.polygon([]point{at(x+0.2, down), at(x+1.4, down), at(x+0.8, down-1.3)}, rgb{0.75, 0.80, 0.80}.opaque())
	}
	front.circle(at(2.2, -2.8), 1.0, robotDark.opaque())
	shine.circle(at(2.5, -2.8), 0.6, rgb{1, 0.85, 0.35}.opaque())
	k.glows.round(shine, at(2.5, -2.8), 2.4, rgb{1, 0.7, 0.2}.mul(0.4))
	for n := range 4 { // the treads
		front.circle(at(-3.9+2.6*float64(n), 3.7), 0.9, metal.mul(0.6).opaque())
		shine.circle(at(-3.9+2.6*float64(n), 3.7), 0.35, c.mul(0.6).opaque())
	}
}

func (k *Look) jawsLight(f *foe) (point, rgb, float64) { return k.foeMiddle(f), f.Colour.mul(0.45), 44 }

func (k *Look) updateStar(_ int, f *foe, fresh bool, step point) {
	f.Turn += 0.11
	k.fx.add(particle{At: k.foeMiddle(f), V: point{between(-0.3, 0.3), between(-0.3, 0.3)}, Colour: f.Colour.mul(between(0.3, 0.8)),
		Size: between(0.2, 0.4), Life: between(12, 28), Drag: 0.96})
}

func (k *Look) drawStar(_ int, f *foe, front, shine canvas) {
	m, c, white := k.foeMiddle(f), f.Colour, rgb{1, 1, 1}
	k.glows.round(shine, m, 9, c.mul(0.35))
	var ps []point
	for n := range 8 {
		sin, cos := math.Sincos(f.Turn + float64(n)*math.Pi/4)
		r := 5.2
		if n%2 == 1 {
			r = 1.5
		}
		ps = append(ps, m.add(point{cos, sin}.mul(r)))
	}
	front.polygon(ps, c.mul(0.5).opaque())
	shine.path(append(ps, ps[0]), 0.5, c.mix(white, 0.25).opaque())
	shine.circle(m, 1.1, white.opaque())
}

// updateTitleBird: it flies as level 17's birds do across the screen.
func (k *Look) updateTitleBird(i int, f *foe, fresh bool, step point) {
	was, now := f.was, f.Pattern
	f.was, f.Pattern = firstLeftBird, firstLeftBird
	k.updateRoost(i, f, fresh, step)
	f.was, f.Pattern = was, now
}

func (k *Look) updateTitleShot(_ int, f *foe, fresh bool, step point) {
	if between(0, 1) < 0.4 {
		k.fx.add(particle{At: k.foeMiddle(f), V: point{between(-0.15, 0.15), between(-0.15, 0.15)}, Colour: f.Colour.mul(0.7),
			Size: 0.35, Life: between(12, 28), Drag: 0.97})
	}
}

func (k *Look) drawTitleShot(_ int, f *foe, front, shine canvas) {
	m, white := k.foeMiddle(f), rgb{1, 1, 1}
	k.drawTrail(shine, f, 14, 1.4, 0.8)
	k.glows.round(shine, m, 5.5, f.Colour.mul(0.6))
	k.glows.round(shine, m, 2.2, white)
	shine.circle(m, 0.95, white.opaque())
}
