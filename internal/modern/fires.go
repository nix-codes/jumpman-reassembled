package modern

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"jumpman/internal/screen"
)

// Level 2's fires. The game moves them each time a bomb is taken: here one
// goes out while the other flares up. What's burning is always where the
// game has a fire, from its first frame there.

// Fires' sprite patterns: 4 frames of 10 by 10 pixels.
const (
	firstFirePattern = 0xA8
	lastFirePattern  = 0xB4
)

var fireGlow = rgb{1.0, 0.46, 0.12}

// fire is a fire, burning or going out.
type fire struct {
	Base  point // the middle of its foot
	Lit   bool  // the game has it there
	Power float64
	seed  float64
}

// middle is the middle of what burns.
func (f *fire) middle() point { return f.Base.add(point{0, -5}) }

// spriteFires are the feet of the fires among the sprites shown.
func spriteFires(s *screen.Screen) []point {
	var at []point
	for _, a := range s.Sprites {
		if a.Y == screen.SpriteListEnd {
			break
		}
		if a.Pattern < firstFirePattern || a.Pattern > lastFirePattern || int(a.Y)+1 >= screen.PlayHeight {
			continue
		}
		at = append(at, point{float64(a.X) + 5, float64(a.Y) + 11})
	}
	return at
}

func (k *Look) updateFires(s *screen.Screen) {
	for i := range k.fires {
		k.fires[i].Lit = false
	}
	for _, at := range spriteFires(s) {
		found := false
		for i := range k.fires {
			if f := &k.fires[i]; f.Base == at {
				f.Lit, found = true, true
			}
		}
		if found {
			continue
		}
		f := fire{Base: at, Lit: true, Power: 1.45, seed: between(0, 1)}
		k.fires = append(k.fires, f)
		k.fx.flash(f.middle(), fireGlow, 90, 24)
		k.fx.sparks(f.middle(), 26, fireGlow, 1.1)
	}
	keep := k.fires[:0]
	for _, f := range k.fires {
		if f.Lit {
			f.Power += (1 - f.Power) * 0.07
			if between(0, 1) < 0.30 {
				k.ember(f.Base.add(point{between(-4, 4), between(-9, -2)}))
			}
		} else if f.Power -= 0.06; f.Power <= 0.1 {
			for range 8 {
				k.ember(f.Base.add(point{between(-3, 3), between(-4, 0)}))
			}
			continue
		}
		keep = append(keep, f)
	}
	k.fires = keep

	// A player who falls from a fire, or a hellstone, burns on the way down.
	if k.burn > 0 {
		k.burn--
		if k.figure.Shown {
			for range 2 {
				k.ember(k.figure.At.add(point{between(-3, 3), between(-9, -1)}))
			}
		}
	}
}

// burnTime is how long a player who touched a fire or a hellstone burns, in frames.
const burnTime = 110

// atFire reports whether a player whose feet are at p is at a fire.
func (k *Look) atFire(p point) bool {
	for _, f := range k.fires {
		if d := p.sub(f.Base); f.Lit && math.Abs(d.X) < 9 && math.Abs(d.Y) < 13 {
			return true
		}
	}
	return false
}

// ember is a spark that a fire lets go of, which rises and dies.
func (k *Look) ember(at point) {
	k.fx.add(particle{At: at, V: point{between(-0.12, 0.12), between(-0.55, -0.2)}, Fall: -0.004,
		Colour: fireGlow.mul(between(0.5, 1.1)), Size: between(0.18, 0.42), Life: between(22, 60), Drag: 0.985, Streak: 1.5})
}

func (k *Look) drawFires(shine canvas) {
	for _, f := range k.fires {
		k.drawFire(shine, f)
	}
}

func (k *Look) drawFire(shine canvas, f fire) {
	// Its glow, round about.
	k.glows.round(shine, f.middle(), 13*f.Power, fireGlow.mul(0.16*k.flicker(f)))
	x0, y0 := (f.Base.X-13)*shine.scale, (f.Base.Y-26)*shine.scale
	x1, y1 := (f.Base.X+13)*shine.scale, (f.Base.Y+3)*shine.scale
	var vs [4]ebiten.Vertex
	for i, p := range [4][2]float64{{x0, y0}, {x1, y0}, {x0, y1}, {x1, y1}} {
		vs[i] = ebiten.Vertex{DstX: float32(p[0]), DstY: float32(p[1]), ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1}
	}
	shine.img.DrawTrianglesShader(vs[:], []uint16{0, 1, 2, 1, 2, 3}, k.shaders["fire"], &ebiten.DrawTrianglesShaderOptions{
		Blend: ebiten.BlendLighter, Uniforms: map[string]any{
			"Time": float32(k.time), "Scale": float32(shine.scale), "Power": float32(f.Power), "Seed": float32(f.seed),
			"Base": []float32{float32(f.Base.X), float32(f.Base.Y)},
		}})
}

// flicker is how brightly f shines now.
func (k *Look) flicker(f fire) float64 {
	t := k.time + f.seed*50
	return f.Power * (0.84 + 0.10*math.Sin(t*11) + 0.08*math.Sin(t*23.7+1) + 0.05*math.Sin(t*41))
}
