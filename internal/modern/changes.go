package modern

import (
	"math"
)

// What taking a bomb changes in the level. Pieces of girder and of ladder
// that go break up and fall; those that come (level 5 has the most) are
// there at once, as in the game, but white-hot, and cool from one end to
// the other.

// newPart is a tile of girder or ladder that has just come.
type newPart struct {
	Row, Col    int
	Ladder      bool
	Top, Bottom float64 // a girder's
	Age, Wait   float64 // frames so far, and until it starts to cool
}

// coolTime is how many frames a new part takes to cool.
const coolTime = 45

var (
	hotGlow   = rgb{0.85, 1.0, 1.0}
	builtGlow = rgb{0.35, 0.9, 1.0}
)

// heat is how hot it still is, 1 to 0.
func (n *newPart) heat() float64 { return max(0, 1-max(0, n.Age-n.Wait)/coolTime) }

// middle is the middle of it.
func (n *newPart) middle() point {
	at := point{float64(n.Col * 8), float64(n.Row * 8)}
	if n.Ladder {
		return at.add(point{4 + railGap/2, 4})
	}
	return point{at.X + 4, (n.Top + n.Bottom) / 2}
}

// girderRows is where tile n has girder: from line top to before bottom.
func girderRows(n byte) (top, bottom int) {
	for y := range 8 {
		if girderPixel(n, 2, y) || girderPixel(n, 5, y) {
			if bottom == 0 {
				top = y
			}
			bottom = y + 1
		}
	}
	return top, bottom
}

// hasLadder reports whether tile n is the left half of a ladder.
func hasLadder(n byte) bool { return n == tileLadder || n == tileLadderCross }

// ropeColour is the colour of the rope tile n has, if any.
func ropeColour(n byte) (c rgb, ok bool) {
	switch n {
	case tileUpRope, tileUpRopeTop:
		return upGlow, true
	case tileDownRope, tileDownRopeTop, tileDownRopeEnd:
		return downGlow, true
	}
	return rgb{}, false
}

// showChanges shows what changed in the level from the tiles was.
func (k *Look) showChanges(was *playNames) {
	coming := 0
	come := func(n newPart) {
		n.Wait = 6 + 2.5*float64(coming)
		coming++
		k.built = append(k.built, n)
		k.fx.partCame(n.middle(), coming%2 == 1)
	}
	// Down the columns, so that a ladder cools from its top.
	for col := range columns {
		for row := range playRows {
			i := row*columns + col
			now, before := k.names[i], was[i]
			if now == before {
				continue
			}
			at := point{float64(col * 8), float64(row * 8)}
			if before == tileBomb {
				k.bombAt = at.add(point{4, 5})
				k.fx.bombTaken(k.bombAt)
			}
			top, bottom := girderRows(now)
			topBefore, bottomBefore := girderRows(before)
			thick, thickBefore := bottom-top, bottomBefore-topBefore
			switch {
			case thick*2 <= thickBefore && thickBefore > 0: // gone, or as good as
				k.fx.girderLost(at)
			case thickBefore == 0 && thick > 0:
				come(newPart{Row: row, Col: col, Top: at.Y + float64(top), Bottom: at.Y + float64(bottom)})
			}
			if c, ok := ropeColour(now); ok {
				if old, had := ropeColour(before); !had || old != c {
					k.fx.ropeCame(at.add(point{4, 4}), c, row%4 == 1)
				}
			}
			switch {
			case hasLadder(before) && !hasLadder(now):
				k.fx.ladderLost(at.add(point{4, 0}))
			case !hasLadder(before) && hasLadder(now):
				come(newPart{Row: row, Col: col, Ladder: true})
			}
		}
	}
}

// updateBuilt cools the new parts, and forgets those that are cold, or
// gone again.
func (k *Look) updateBuilt() {
	keep := k.built[:0]
	for _, n := range k.built {
		n.Age++
		tile := k.names[n.Row*columns+n.Col]
		_, bottom := girderRows(tile)
		if there := n.Ladder && hasLadder(tile) || !n.Ladder && bottom > 0; there && n.heat() > 0 {
			keep = append(keep, n)
		}
	}
	k.built = keep
}

func (k *Look) drawBuilt(shine canvas) {
	for i := range k.built {
		n := &k.built[i]
		h := n.heat()
		c := builtGlow.mix(hotGlow, h).mul(h)
		x, y := float64(n.Col*8), float64(n.Row*8)
		if n.Ladder {
			for _, rail := range []float64{x + 4, x + 4 + railGap} {
				shine.line(point{rail, y}, point{rail, y + 8}, 0.6+0.9*h, c.opaque())
			}
			shine.line(point{x + 4, y + 2.7}, point{x + 4 + railGap, y + 2.7}, 0.5+0.7*h, c.opaque())
		} else {
			shine.polygon([]point{{x, n.Top}, {x + 8, n.Top}, {x + 8, n.Bottom}, {x, n.Bottom}}, c.mul(0.45*h).opaque())
			shine.line(point{x, n.Top + 0.4}, point{x + 8, n.Top + 0.4}, 0.8+0.5*h, c.opaque())
		}
		k.glows.round(shine, n.middle(), 9, builtGlow.mul(0.22*h))
	}
}

// partCame is a part of the level coming at at: what it's made of is drawn
// in to it. Every other one lights up what's around.
func (e *effects) partCame(at point, lit bool) {
	for range 9 {
		life := between(10, 24)
		sin, cos := math.Sincos(between(0, 2*math.Pi))
		from := point{cos, sin}.mul(between(9, 20))
		e.add(particle{At: at.add(from), V: from.mul(-1 / life), Colour: builtGlow.mul(between(0.4, 0.9)),
			Size: between(0.2, 0.45), Life: life, Streak: 3})
	}
	if lit {
		e.flash(at, builtGlow.mul(0.7), 48, 34)
	}
}

// ladderLost breaks up a tile's height of ladder, whose left rail is at at.
func (e *effects) ladderLost(at point) {
	piece := func(p point, turn float64) {
		e.chunks = append(e.chunks, chunk{At: p, V: point{between(-0.4, 0.4), between(-0.8, 0.1)}, Turn: turn,
			Spin: between(-0.15, 0.15), Size: between(1.6, 2.8), Life: 140, Glow: e.theme.Ladder})
	}
	for _, x := range []float64{0, railGap} {
		piece(at.add(point{x, 2}), math.Pi/2)
		piece(at.add(point{x, 6}), math.Pi/2)
	}
	piece(at.add(point{railGap / 2, 3}), 0)
	middle := at.add(point{railGap / 2, 4})
	e.sparks(middle, 12, e.theme.Ladder, 0.9)
	e.flash(middle, e.theme.Ladder.mul(0.8), 45, 26)
	e.shake = max(e.shake, 1.8)
}

// ropeCame is a tile of rope coming at at, its middle, or turning into the
// other kind, as on level 6 with each bomb. Some light up what's around.
func (e *effects) ropeCame(at point, c rgb, lit bool) {
	for range 5 {
		e.add(particle{At: at.add(point{between(-1.5, 1.5), between(-4, 4)}), V: point{between(-0.6, 0.6), between(-0.25, 0.25)},
			Colour: c.mul(between(0.5, 1)), Size: between(0.2, 0.45), Life: between(14, 32), Drag: 0.93, Streak: 2.5})
	}
	if lit {
		e.flash(at, c.mul(0.6), 42, 24)
	}
}
