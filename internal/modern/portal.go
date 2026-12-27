package modern

import (
	"math"

	"jumpman/internal/screen"
)

// Level 10's marker, which stays a while in each of eight places, and to
// which each bomb touched takes the player. The original's is a square that
// grows and changes colour; here it's a gate of such squares, one coming out
// of the other, over a pad where the player will stand. It closes where it
// was as it opens where it is. The player goes there in a streak of light.

// The marker's sprite patterns: its square is 4, 6, 8 and 10 pixels wide.
const (
	firstPortalPattern = 0xB8
	lastPortalPattern  = 0xC4
)

// portal is the marker in one of its places, there or closing.
type portal struct {
	At     point // its middle
	Lit    bool  // the game has it there
	Open   float64
	Half   float64 // half its square's width, growing smoothly
	Colour rgb
	Surge  float64 // how much it flares up, 1 to 0
}

// foot is where the feet are of a player who comes out of it.
func (p *portal) foot() point { return p.At.add(point{0, 5}) }

// spriteAt is a sprite's top left, and whether it's in the play area at all.
func spriteAt(a screen.Sprite) (at point, shown bool) {
	x, y := int(a.X), int(a.Y)+1
	if y > 0xE0 {
		y -= 256
	}
	if a.Colour&screen.EarlyClock != 0 {
		x -= 32
	}
	return point{float64(x), float64(y)}, y > -spriteHeight && y < screen.PlayHeight
}

// spritesOf are the sprites in the play area with a pattern from first to
// last.
func spritesOf(s *screen.Screen, first, last byte) (as []screen.Sprite) {
	for _, a := range s.Sprites {
		if a.Y == screen.SpriteListEnd {
			break
		}
		if _, shown := spriteAt(a); shown && a.Pattern >= first && a.Pattern <= last {
			as = append(as, a)
		}
	}
	return as
}

func (k *Look) updatePortals(s *screen.Screen) {
	for i := range k.portals {
		k.portals[i].Lit = false
	}
	for _, a := range spritesOf(s, firstPortalPattern, lastPortalPattern) {
		at, _ := spriteAt(a)
		at = at.add(point{5, 5})
		var p *portal
		for i := range k.portals {
			if k.portals[i].At == at {
				p = &k.portals[i]
			}
		}
		colour, half := barColour(a.Colour), 2+float64(a.Pattern-firstPortalPattern)/4
		if p == nil {
			k.portals = append(k.portals, portal{At: at, Half: half, Colour: colour})
			p = &k.portals[len(k.portals)-1]
			k.fx.flash(at, beamGlow, 60, 22)
			k.fx.sparks(at, 14, beamGlow, 0.8)
		}
		p.Lit = true
		p.Colour = p.Colour.mix(colour, 0.12)
		if half < p.Half-1 { // it starts again from the smallest
			p.Half = half
		}
		p.Half += (half - p.Half) * 0.12
	}
	keep := k.portals[:0]
	for _, p := range k.portals {
		p.Surge *= 0.94
		if p.Lit {
			p.Open += (1 - p.Open) * 0.12
			if between(0, 1) < 0.25 { // drawn in to it
				sin, cos := math.Sincos(between(0, 2*math.Pi))
				from, life := point{cos, sin}.mul(between(8, 13)), between(18, 32)
				k.fx.add(particle{At: p.At.add(from), V: from.mul(-0.8 / life), Colour: p.Colour.mix(beamGlow, 0.5).mul(between(0.4, 0.9)),
					Size: between(0.2, 0.4), Life: life, Streak: 2})
			}
		} else if p.Open *= 0.86; p.Open < 0.03 {
			continue
		}
		keep = append(keep, p)
	}
	k.portals = keep
}

// teleported shows the player's going to the marker, if that's what took
// them from from to where they are.
func (k *Look) teleported(from point) {
	to := k.figure.At
	for i := range k.portals {
		p := &k.portals[i]
		if p.foot().sub(to).len() > 3 {
			continue
		}
		p.Surge = 1
		body := point{0, -5}
		a, b := from.add(body), to.add(body)
		way := b.sub(a)
		// He leaves as a streak of light, and comes together there.
		for range 90 {
			life := between(10, 34)
			start := a.add(point{between(-3, 3), between(-5, 5)})
			k.fx.add(particle{At: start, V: b.sub(start).mul(1 / life), Colour: beamGlow.mix(rgb{1, 1, 1}, between(0, 0.5)).mul(between(0.4, 0.9)),
				Size: between(0.25, 0.6), Life: life, Streak: 2.5})
		}
		k.fx.flash(a, beamGlow, 80, 24)
		k.fx.flash(a.add(way.mul(0.5)), beamGlow.mul(0.5), 70, 18)
		k.fx.flash(b, beamGlow.mix(rgb{1, 1, 1}, 0.3), 95, 32)
		k.fx.sparks(a, 18, beamGlow, 0.9)
		k.fx.sparks(b, 34, beamGlow, 1.2)
		k.fx.wave(b, 2)
		k.fx.shake = max(k.fx.shake, 1.2)
		return
	}
}

// square draws a square's outline, half as wide as half, round at, turned.
func square(c canvas, at point, half, turn, width float64, col rgb) {
	sin, cos := math.Sincos(turn)
	ps := make([]point, 0, 5)
	for _, q := range [5]point{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}, {-1, -1}} {
		ps = append(ps, at.add(point{q.X*cos - q.Y*sin, q.X*sin + q.Y*cos}.mul(half)))
	}
	c.path(ps, width, col.opaque())
}

func (k *Look) drawPortals(shine canvas) {
	white := rgb{1, 1, 1}
	for i := range k.portals {
		p := &k.portals[i]
		bright := p.Open * (0.85 + 0.08*math.Sin(k.time*13) + 0.8*p.Surge)
		k.glows.round(shine, p.At, 13*p.Open+5*p.Surge, p.Colour.mix(beamGlow, 0.5).mul(0.30*bright))
		// The game's square, and those it sends out after it.
		square(shine, p.At, p.Half*p.Open, 0, 0.8, p.Colour.mix(white, 0.25+0.4*p.Surge).mul(bright))
		for n := range 3 {
			run := math.Mod(k.time*0.9+float64(n)/3, 1)
			square(shine, p.At, (1+6*run)*p.Open, 0, 0.35, p.Colour.mix(beamGlow, 0.6).mul(0.55*bright*(1-run)*math.Min(1, run*5)))
		}
		// What holds it open: corners, turning.
		for n := range 4 {
			turn := k.time*0.8 + float64(n)*math.Pi/2
			at := func(d float64) point {
				sin, cos := math.Sincos(turn + d)
				return p.At.add(point{cos, sin}.mul((7.6 + 4*(1-p.Open)) * (1 - 0.08*math.Abs(d))))
			}
			shine.path([]point{at(-0.28), at(0), at(0.28)}, 0.5, beamGlow.mul(0.7*bright).opaque())
		}
		k.glows.spot(shine, p.foot(), point{9 * p.Open, 0}, 1.4, beamGlow.mul(0.45*bright))
	}
}

// portalLights calls light for each marker's light.
func (k *Look) portalLights(light func(at point, c rgb, radius float64)) {
	for i := range k.portals {
		p := &k.portals[i]
		light(p.At, p.Colour.mix(beamGlow, 0.6).mul((0.55+0.5*p.Surge)*p.Open), 58)
	}
}
