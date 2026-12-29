package modern

import (
	"math"

	"jumpman/internal/screen"
)

// Level 22's snowflakes, which spin, all in one colour that changes, and what
// one does to the player: they're caught in ice of that colour.

// flakeSizes are how large the flake is in each of its pictures.
var flakeSizes = [8]float64{0.50, 0.72, 0.86, 0.95, 1.0, 0.95, 0.86, 0.72}

func (k *Look) updateFlake(i int, f *foe, fresh bool, step point) {
	size := flakeSizes[(f.Pattern-f.kind.first)/4]
	if fresh {
		f.Awake = size
	}
	f.Awake += (size - f.Awake) * 0.22
	f.Turn += 0.045
	if step.X*f.heading.Y != 0 || step.Y*f.heading.X != 0 { // it turns on the player
		if f.Heat < 0.1 { // near them it turns all the time
			k.fx.flash(k.foeMiddle(f), f.Colour, 45, 16)
			f.Heat = 1
		}
	}
	if between(0, 1) < 0.4 {
		k.fx.add(particle{At: k.foeMiddle(f).add(point{between(-4, 4), between(-3, 3)}), V: point{between(-0.1, 0.1), between(0.05, 0.25)},
			Colour: f.Colour.mix(rgb{1, 1, 1}, 0.4).mul(between(0.3, 0.8)), Size: between(0.2, 0.4), Life: between(20, 46), Drag: 0.99})
	}
}

func (k *Look) drawFlake(i int, f *foe, front, shine canvas) {
	m, c, white := k.foeMiddle(f), f.Colour, rgb{1, 1, 1}
	r := 5.6 * f.Awake
	k.drawTrail(shine, f, 12, 2.0, 0.07)
	k.glows.round(shine, m, 10*f.Awake, c.mul(0.08+0.06*f.Heat))
	at := func(turn, out float64) point {
		sin, cos := math.Sincos(turn)
		return m.add(point{cos, sin}.mul(out))
	}
	var core []point
	for n := range 6 {
		arm := f.Turn + float64(n)*math.Pi/3
		tip := at(arm, r)
		front.line(m, tip, 1.3, rgb{0.10, 0.12, 0.17}.mix(c, 0.25).opaque())
		shine.line(m, tip, 0.5, c.mix(white, 0.2).mul(0.62).opaque())
		for _, b := range []float64{0.48, 0.76} { // its branches
			from := at(arm, r*b)
			for _, side := range []float64{-1, 1} {
				sin, cos := math.Sincos(arm + side*math.Pi/3)
				shine.line(from, from.add(point{cos, sin}.mul(r*(1.02-b)*0.62)), 0.4, c.mix(white, 0.1).mul(0.5).opaque())
			}
		}
		k.glows.round(shine, tip, 1.1, white.mix(c, 0.5).mul(0.6))
		core = append(core, at(arm+math.Pi/6, r*0.27))
	}
	front.polygon(core, rgb{0.14, 0.17, 0.24}.mix(c, 0.35).opaque())
	shine.path(append(core, core[0]), 0.35, c.mix(white, 0.3).mul(0.5).opaque())
	shine.circle(m, 0.5, white.opaque())
}

func (k *Look) flakeLight(f *foe) (point, rgb, float64) {
	return k.foeMiddle(f), f.Colour.mul(0.24 + 0.12*f.Heat), 46
}

// ice is what the player is caught in.
type ice struct {
	Thick  float64 // 0 to 1
	Colour rgb
	On     bool
}

// playerColours are those of the two sprites the player is.
func playerColours(s *screen.Screen) (first, second byte, ok bool) {
	for i, a := range s.Sprites[:len(s.Sprites)-1] {
		if a.Y == screen.SpriteListEnd {
			break
		}
		if p := a.Pattern; p >= firstPlayerPattern && p <= lastPlayerPattern && (p-firstPlayerPattern)%8 == 0 && s.Sprites[i+1].Pattern == p+4 {
			return a.Colour & 0x0F, s.Sprites[i+1].Colour & 0x0F, true
		}
	}
	return 0, 0, false
}

// updateIce: frozen, the player's two sprites are in one colour, the flakes'.
func (k *Look) updateIce(s *screen.Screen) {
	c := &k.ice
	a, b, ok := playerColours(s)
	was := c.On
	c.On = ok && a == b && a > 1 && k.figure.Shown && hasHazard(k.cartLevel, "flakes")
	if !c.On {
		if was && k.figure.Shown { // it breaks
			for range 16 {
				k.fx.add(particle{At: k.figure.At.add(point{between(-4, 4), between(-11, 0)}), V: point{between(-0.9, 0.9), between(-0.9, 0.3)},
					Colour: c.Colour.mix(rgb{1, 1, 1}, 0.4), Size: between(0.3, 0.6), Life: between(20, 44), Drag: 0.95, Streak: 2})
			}
			k.fx.flash(k.figure.At.add(point{0, -5}), c.Colour, 60, 18)
		}
		c.Thick = max(0, c.Thick-0.2)
		return
	}
	now := lights[a]
	if !was {
		c.Colour = now
		m := k.figure.At.add(point{0, -5})
		k.fx.flash(m, now, 80, 26)
		k.fx.wave(m, 1.2)
		k.fx.sparks(m, 26, now.mix(rgb{1, 1, 1}, 0.4), 0.8)
	}
	c.Colour = c.Colour.mix(now, 0.25)
	c.Thick = min(1, c.Thick+0.07)
	if between(0, 1) < 0.25 {
		k.fx.add(particle{At: k.figure.At.add(point{between(-6, 6), between(-12, 0)}), V: point{between(-0.04, 0.04), between(0.02, 0.12)},
			Colour: c.Colour.mix(rgb{1, 1, 1}, 0.5).mul(0.7), Size: between(0.2, 0.35), Life: between(20, 40)})
	}
}

// drawIce draws the block, a crystal that he's seen through.
func (k *Look) drawIce(front, shine canvas) {
	c := &k.ice
	if c.Thick == 0 {
		return
	}
	white := rgb{1, 1, 1}
	at := func(x, y float64) point { return k.figure.At.add(point{x * c.Thick, -5.3 + y*c.Thick}) }
	hull := []point{at(-3.4, 6), at(-6, 2.6), at(-5.4, -3.6), at(-1.6, -7.4), at(3.4, -6.6), at(6, -2.2), at(5.2, 3.4), at(2.8, 6)}
	front.polygon(hull, c.Colour.mix(white, 0.1).mul(0.22).alpha(0.30))
	inner := []point{at(-2.2, 6), at(-3.4, 0.8), at(-1.2, -4.6), at(2.6, -3.8), at(3.2, 1.6), at(1.6, 6)}
	for i, j := range []int{0, 1, 3, 4, 5, 7} { // its facets
		shine.line(inner[i], hull[j], 0.25, c.Colour.mix(white, 0.2).mul(0.20).opaque())
	}
	shine.path(inner, 0.25, c.Colour.mix(white, 0.2).mul(0.18).opaque())
	shine.path(append(hull, hull[0]), 0.5, c.Colour.mix(white, 0.15).mul(0.55).opaque())
	gleam := 0.4 + 0.3*math.Sin(k.time*3)
	shine.line(at(-4.3, -2.6), at(-1.8, -5.8), 0.6, white.mul(gleam).opaque())
	k.glows.round(shine, at(0, 0), 11, c.Colour.mul(0.07*c.Thick))
}
