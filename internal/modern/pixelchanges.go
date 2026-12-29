package modern

import (
	"math"

	"jumpman/internal/screen"
)

// What changes in Jumpman's levels, as changes.go has it for Junior's: girders
// and ladders that go fall in pieces, and those that come (level 8 has the
// most) are white-hot and cool one after the other. A piece of girder that's
// only moved a few lines, as level 9's falling pieces do to those they go
// through, is knocked there.

// addedPart is a piece of girder or ladder that has just come.
type addedPart struct {
	At        point // its top left
	Ladder    bool
	Age, Wait float64 // frames so far, and until it starts to cool
}

func (n *addedPart) heat() float64 { return max(0, 1-max(0, n.Age-n.Wait)/coolTime) }

func (n *addedPart) middle() point {
	if n.Ladder {
		return n.At.add(point{railGap / 2, 4})
	}
	return n.At.add(point{pieceHeight / 2, pieceHeight / 2})
}

// changedPieces are the places, a piece of girder each, where a has girder
// and b hasn't: at least so many pixels of it.
func changedPieces(a, b *level, least int) (at []point) {
	var done [screen.PlayHeight][screen.Width]bool
	for x := range screen.Width {
		for y := range screen.PlayHeight {
			if done[y][x] || !a.Solid[y][x] || b.Solid[y][x] {
				continue
			}
			n := 0
			for dy := range min(pieceHeight+2, screen.PlayHeight-y) {
				for dx := range min(pieceHeight, screen.Width-x) {
					if a.Solid[y+dy][x+dx] && !b.Solid[y+dy][x+dx] {
						n++
					}
					done[y+dy][x+dx] = true
				}
			}
			if n >= least {
				at = append(at, point{float64(x), float64(y)})
			}
		}
	}
	return at
}

// ladderParts are the parts of a's ladders, 8 lines each, that b hasn't.
func ladderParts(a, b *level) (at []point) {
	for _, d := range a.Ladders {
		for y := d.Top; y < d.Bottom; y += 8 {
			there := false
			for _, n := range b.Ladders {
				there = there || n.Left == d.Left && n.Top <= y+4 && n.Bottom > y+4
			}
			if !there {
				at = append(at, point{d.Left, y})
			}
		}
	}
	return at
}

// ropeParts are the parts of a's ropes, 8 lines each, that b hasn't.
func ropeParts(a, b *level) (parts []rope) {
	for _, r := range a.Ropes {
		for y := r.Top; y < r.Bottom; y += 8 {
			there := false
			for _, n := range b.Ropes {
				there = there || n.X == r.X && n.Up == r.Up && n.Top <= y+4 && n.Bottom > y+4
			}
			if !there {
				parts = append(parts, rope{r.X, y, min(y+8, r.Bottom), r.Up})
			}
		}
	}
	return parts
}

// showPixelChanges shows what a bomb's taking, or a hazard, changed in the
// level.
func (k *Look) showPixelChanges(old *level) {
	now := k.level
	for _, b := range old.Bombs {
		there := false
		for _, n := range now.Bombs {
			there = there || n == b
		}
		if !there && !k.ranOff(b) {
			k.bombAt = b
			k.fx.bombTaken(b)
		}
	}

	if k.theme.Hidden.Girder >= 1 { // nobody sees it
		return
	}
	lost, come := changedPieces(old, now, 1), changedPieces(now, old, 3)
	moved := func(p point) bool { // some of it is a few lines away now
		for _, c := range come {
			if d := c.sub(p); math.Abs(d.X) < pieceHeight && math.Abs(d.Y) <= pieceHeight+2 {
				return true
			}
		}
		return false
	}
	for _, p := range lost {
		switch {
		case moved(p):
			k.fx.sparks(p.add(point{3, 0}), 12, k.theme.Broken, 0.9)
			k.fx.flash(p.add(point{3, 0}), k.theme.BrokenLight, 45, 16)
			k.fx.dust(p.add(point{3, 6}), 5)
			k.fx.shake = max(k.fx.shake, 0.8)
		case k.has("flames"):
			k.burnt(p.add(point{3, 3}))
		default:
			k.fx.girderLost(p)
		}
	}
	for _, p := range ladderParts(old, now) {
		k.fx.ladderLost(p)
	}

	n := 0
	add := func(p addedPart) {
		p.Wait = 6 + 2*float64(n)
		n++
		k.added = append(k.added, p)
		k.fx.partCame(p.middle(), n%2 == 1)
	}
	for _, p := range come {
		shifted := false // it was a few lines away, or is half there
		for _, l := range lost {
			d := l.sub(p)
			shifted = shifted || math.Abs(d.X) < pieceHeight && math.Abs(d.Y) <= pieceHeight+2
		}
		if !shifted {
			add(addedPart{At: p})
		}
	}
	for _, p := range ladderParts(now, old) {
		add(addedPart{At: p, Ladder: true})
	}
	for i, r := range ropeParts(now, old) {
		c := k.theme.Down
		if r.Up {
			c = k.theme.Up
		}
		k.fx.ropeCame(point{r.X, (r.Top + r.Bottom) / 2}, c, i%4 == 1)
	}
}

// updateAdded cools the new parts, and forgets those that are cold.
func (k *Look) updateAdded() {
	keep := k.added[:0]
	for _, n := range k.added {
		if n.Age++; n.heat() > 0 {
			keep = append(keep, n)
		}
	}
	k.added = keep
}

func (k *Look) drawAdded(shine canvas) {
	for i := range k.added {
		n := &k.added[i]
		h := n.heat()
		c := builtGlow.mix(hotGlow, h).mul(h)
		if n.Ladder {
			left, bottom := n.At.X, n.At.Y+8
			for _, d := range k.level.Ladders { // which may end before
				if d.Left == left && d.Top <= n.At.Y && d.Bottom > n.At.Y {
					bottom = min(bottom, d.Bottom)
				}
			}
			for _, x := range []float64{left, left + railGap} {
				shine.line(point{x, n.At.Y}, point{x, bottom}, 0.6+0.9*h, c.opaque())
			}
		} else {
			top := func(x float64) float64 { // the girder's, which is straightened
				for _, g := range k.level.Girders {
					if x >= g.Top[0].X && x <= g.Top[len(g.Top)-1].X && math.Abs(g.at(x)-n.At.Y) <= 4 {
						return g.at(x)
					}
				}
				return n.At.Y
			}
			l, r := n.At, point{n.At.X + pieceHeight, 0}
			l.Y, r.Y = top(l.X+0.5), top(r.X-0.5)
			down := point{0, pieceHeight}
			shine.polygon([]point{l, r, r.add(down), l.add(down)}, c.mul(0.45*h).opaque())
			shine.line(l.add(point{0, 0.4}), r.add(point{0, 0.4}), 0.8+0.5*h, c.opaque())
		}
		k.glows.round(shine, n.middle(), 9, builtGlow.mul(0.22*h))
	}
}
