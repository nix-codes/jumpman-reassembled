package modern

import "math"

// Jumpman's girders and bombs keep the shapes the original draws them in:
// girders of square holes between two beams, and bombs of four charges round
// a hollow middle.

// drawPosts draws what's between a girder's beams, posts that leave a hole
// every pieceHeight pixels, and the beams.
func (k *Look) drawPosts(body, neon canvas, g girder) {
	t := &k.theme
	first, last := g.Top[0].X, g.Top[len(g.Top)-1].X
	n := max(1, int(math.Round((last-first)/pieceHeight)))
	step := (last - first) / float64(n)
	for i := 0; i <= n; i++ {
		x := first + step*float64(i)
		x = max(first+0.7, min(last-0.7, x))
		body.line(point{x, g.at(x) + 1}, point{x, g.at(x) + g.Thick - 1}, 1.5, t.Beam.mul(1.2).opaque())
	}
	along := func(dy, in float64) []point {
		ps := make([]point, len(g.Top))
		for i, p := range g.Top {
			ps[i] = point{p.X, p.Y + dy}
		}
		ps[0].X += in
		ps[len(ps)-1].X -= in
		return ps
	}
	body.path(along(0.9, 0.9), 1.8, t.Beam.mul(1.6).opaque())
	body.path(along(g.Thick-0.8, 0.8), 1.6, t.Beam.mul(1.1).opaque())
	neon.path(along(0.4, 0.4), 0.75, t.Girder.mul(0.95).opaque())
	neon.path(along(g.Thick-0.4, 0.4), 0.45, t.Girder.mul(0.42).opaque())
	// A lamp in every hole, faint, so that the girder has its colour all over.
	for i := range n {
		x := first + step*(float64(i)+0.5)
		neon.circle(point{x, g.at(x) + g.Thick/2}, 0.6, t.Girder.mul(0.30).opaque())
	}
}

// drawCross draws bomb i: its charges glow in turn, quicker as its beat does.
func (k *Look) drawCross(front, shine canvas, at point, i int) {
	beat, c := k.beat(i), k.theme.Bomb
	front.circle(at, 2.2, rgb{0.05, 0.04, 0.06}.opaque())
	front.ring(at, 2.0, 0.7, k.theme.Beam.mul(1.5).opaque())
	for n := range 4 {
		sin, cos := math.Sincos(float64(n) * math.Pi / 2)
		p := at.add(point{cos, sin}.mul(2.15))
		turn := 0.5 + 0.5*math.Cos(k.time*3-float64(n)*math.Pi/2+float64(i))
		bright := 0.45 + 0.30*beat + 0.25*turn
		front.circle(p, 1.35, rgb{0.05, 0.04, 0.06}.opaque())
		shine.circle(p, 1.0, c.mix(rgb{1, 1, 1}, 0.45*beat*turn).mul(bright).opaque())
	}
	shine.circle(at, 0.45, rgb{1, 1, 1}.mul(0.25+0.6*beat).opaque())
	k.glows.round(shine, at, 5+3*beat, c.mul(0.24+0.34*beat))
}

// bombLight is the colour of the light bombs give.
func (k *Look) bombLight() rgb {
	if k.theme.Headquarters {
		return k.theme.Bomb.mul(0.85)
	}
	return rgb{1.0, 0.27, 0.12}
}
