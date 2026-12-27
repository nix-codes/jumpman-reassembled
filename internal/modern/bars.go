package modern

import (
	"math"

	"jumpman/internal/screen"
)

// Level 6's bars, which come out one by one as bombs are touched, slide
// across the screen and shove the player along. Here they're walls of force
// between two emitters, in the colours the original gives them, with
// arrows running the way they push; they flare up against the player.

// barPattern is the bars' sprite pattern: barWidth pixels, as high as the
// sprite.
const (
	barPattern = 0xC8
	barWidth   = 5
)

// bar is one of the bars. Each has a band of its own.
type bar struct {
	Shown       bool
	At          point // its top left, moving smoothly
	target      point // where the game has it
	left, since int   // see follow
	Way         float64
	Colour      rgb
	Surge       float64 // how much it flares up, 1 to 0
	Pushing     bool    // the player's at it
}

func (b *bar) middle() point { return b.At.add(point{barWidth / 2.0, spriteHeight / 2}) }

// barColour is the original's colour c as light: darker where it's dark, so
// that it shows as a colour and not as white.
func barColour(c byte) rgb {
	p := screen.Palette[c&0x0F]
	ch := func(v uint8) float64 { return math.Pow(float64(v)/255, 2) }
	r := rgb{ch(p.R), ch(p.G), ch(p.B)}
	return r.mul(1 / max(r.R, r.G, r.B, 0.1))
}

// spriteBars are the bars out among the sprites shown, by their top left.
// Those not out yet are off the left edge.
func spriteBars(s *screen.Screen) map[point]byte {
	bars := map[point]byte{}
	for _, a := range s.Sprites {
		if a.Y == screen.SpriteListEnd {
			break
		}
		if a.Pattern == barPattern && a.Colour&screen.EarlyClock == 0 {
			bars[point{float64(a.X), float64(a.Y) + 1}] = a.Colour
		}
	}
	return bars
}

func (k *Look) updateBars(s *screen.Screen) {
	for i := range k.bars {
		k.bars[i].Shown = false
	}
	for at, colour := range spriteBars(s) {
		var b *bar
		for i := range k.bars {
			if k.bars[i].target.Y == at.Y {
				b = &k.bars[i]
			}
		}
		if b == nil { // it has just come out
			k.bars = append(k.bars, bar{At: at, target: at, Surge: 1})
			b = &k.bars[len(k.bars)-1]
			b.Colour = barColour(colour)
			k.fx.flash(b.middle(), b.Colour, 70, 24)
			k.fx.sparks(b.middle(), 16, b.Colour, 0.9)
		}
		b.Shown = true
		if d := at.X - b.target.X; d != 0 {
			if math.Abs(d) > screen.Width/2 { // round to the other edge
				d = -d
				b.Surge = max(b.Surge, 0.6)
			}
			b.Way = math.Copysign(1, d)
		}
		b.At = follow(b.At, b.target, at, &b.left, &b.since)
		b.target = at
		b.Surge *= 0.94

		pushing := k.atBar(b)
		if pushing {
			face := point{b.middle().X + b.Way*barWidth/2, k.figure.At.Y - 5}
			if !b.Pushing {
				k.fx.flash(face, b.Colour, 55, 16)
				k.fx.sparks(face, 14, b.Colour, 0.9)
			} else if between(0, 1) < 0.4 {
				k.fx.sparks(face, 1, b.Colour, 0.6)
			}
			b.Surge = max(b.Surge, 0.75)
		}
		b.Pushing = pushing
		if b.Way != 0 && between(0, 1) < 0.3 { // left behind
			from := point{b.middle().X - b.Way*barWidth/2, b.At.Y + between(1, spriteHeight-1)}
			k.fx.add(particle{At: from, V: point{-b.Way * between(0.05, 0.35), between(-0.05, 0.05)},
				Colour: b.Colour.mul(between(0.3, 0.8)), Size: between(0.2, 0.4), Life: between(14, 34), Drag: 0.97, Streak: 2})
		}
	}
	keep := k.bars[:0]
	for _, b := range k.bars {
		if b.Shown {
			keep = append(keep, b)
		}
	}
	k.bars = keep
}

// atBar reports whether the player is at b.
func (k *Look) atBar(b *bar) bool {
	f := &k.figure
	if !f.Shown || f.Coming {
		return false
	}
	d := f.At.add(point{0, -5}).sub(b.middle())
	return math.Abs(d.X) < 6 && math.Abs(d.Y) < spriteHeight/2+5
}

func (k *Look) drawBars(front, shine canvas) {
	for i := range k.bars {
		b := &k.bars[i]
		x, y, m := b.At.X, b.At.Y, b.middle()
		bright := 0.8 + 0.07*math.Sin(k.time*21+y) + 0.7*b.Surge
		white := rgb{1, 1, 1}
		k.glows.spot(shine, m, point{0, 13}, 8, b.Colour.mul(0.2*bright))

		// The field, and where it's been.
		box := func(x0, x1 float64, c rgb) {
			shine.polygon([]point{{x0, y + 1.5}, {x1, y + 1.5}, {x1, y + spriteHeight - 1.5}, {x0, y + spriteHeight - 1.5}}, c.opaque())
		}
		for n := range 4 {
			back := m.X - b.Way*(barWidth/2+1.2*float64(n))
			box(min(back, back-b.Way*1.2), max(back, back-b.Way*1.2), b.Colour.mul(0.13*bright*(1-float64(n)/4)))
		}
		box(x, x+barWidth, b.Colour.mul(0.34*bright))

		// Arrows, running the way it pushes.
		if b.Way != 0 {
			const gap = 4.0
			run := math.Mod(k.time*9, 1)
			for n := range 3 {
				ay := y + 4 + gap*float64(n)
				ax := m.X + b.Way*(run-0.5)*3.2
				c := b.Colour.mix(white, 0.35).mul(0.75 * bright * math.Sin(run*math.Pi))
				shine.path([]point{{ax - b.Way*0.8, ay - 1.3}, {ax + b.Way*0.6, ay}, {ax - b.Way*0.8, ay + 1.3}}, 0.45, c.opaque())
			}
		}

		// Its edges: the one in front is the brighter.
		for _, side := range []float64{-1, 1} {
			c, w := b.Colour.mul(0.55*bright), 0.4
			if side == b.Way {
				c, w = b.Colour.mix(white, 0.3+0.3*b.Surge).mul(bright), 0.75
			}
			ex := m.X + side*(barWidth/2.0-0.3)
			shine.line(point{ex, y + 1.4}, point{ex, y + spriteHeight - 1.4}, w, c.opaque())
		}
		// The emitters.
		for _, ey := range []float64{y + 0.8, y + spriteHeight - 0.8} {
			front.line(point{x - 0.3, ey}, point{x + barWidth + 0.3, ey}, 1.7, steel.mul(1.9).opaque())
			shine.line(point{x + 0.8, ey}, point{x + barWidth - 0.8, ey}, 0.5, b.Colour.mul(0.9*bright).opaque())
		}
	}
}

// barLights calls light for each bar's light.
func (k *Look) barLights(light func(at point, c rgb, radius float64)) {
	for i := range k.bars {
		b := &k.bars[i]
		light(b.middle().add(point{0, -1}), b.Colour.mul(0.5+0.5*b.Surge), 52)
	}
}
