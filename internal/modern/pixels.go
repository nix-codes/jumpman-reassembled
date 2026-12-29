package modern

import (
	"math"
	"slices"

	"jumpman/internal/game"
	"jumpman/internal/screen"
)

// Jumpman's levels, read back from their pixels as Junior's are from their
// tiles (level.go). A pixel's own colour says what it's part of; the shapes
// are the cartridge's: girders in pieces 6 pixels by 6 with holes in them,
// ladders 10 wide, ropes 4 wide, and bombs 6 by 6.

const (
	pieceHeight   = 6 // a girder's
	pixelBombSize = 6
)

// readPixels finds what the level is made of in b.
func readPixels(b *screen.Bitmap) *level {
	l := &level{}
	at := func(x, y int) byte {
		if x < 0 || x >= screen.Width || y < 0 || y >= screen.PlayHeight {
			return 0
		}
		return b[y][x]
	}

	l.Ropes = pixelRopes(at, pixelGirder, true)
	l.Ropes = append(l.Ropes, pixelRopes(at, pixelWavy, false)...)
	l.Ladders = pixelLadders(at)
	l.Bombs = pixelBombs(b)

	inRope := func(x, y int) bool {
		for _, r := range l.Ropes {
			if r.Up && math.Abs(float64(x)+0.5-r.X) < 2 && float64(y) >= r.Top && float64(y) < r.Bottom {
				return true
			}
		}
		return false
	}
	runs := make([][]run, screen.Width)
	girderAt := func(x, y int) bool {
		c := at(x, y)
		return (c == pixelGirder || c == pixelGable) && !inRope(x, y)
	}
	heaped := 0 // columns
	for x := range runs {
		for y := range screen.PlayHeight {
			if heap(y, func(y int) bool { return girderAt(x, y) }) > 0 {
				heaped++
				break
			}
		}
	}
	for x := range runs {
		girder := func(y int) bool { return girderAt(x, y) }
		for y := 0; y < screen.PlayHeight; y++ {
			if !girder(y) {
				continue
			}
			// A whole piece, with its hole or without; or what's left of one,
			// at the top as the level slides in, or under something.
			thick := pieceHeight
			if !girder(y+1) || !girder(y+4) || !girder(y+5) {
				for thick = 1; thick < pieceHeight && girder(y+thick); thick++ {
				}
				if y == 0 && thick == 2 && girder(4) && girder(5) {
					thick = 6
				} else if y == 0 && thick <= 2 && girder(thick+2) { // the hole
					thick += 4
				}
			}
			if h := heap(y, girder); h > 0 && heaped > leastHeap {
				thick = h
			}
			runs[x] = append(runs[x], run{y, thick})
			y += thick - 1
		}
	}
	heaps(runs)
	bridge(runs, at)
	underRopes(runs, l.Ropes, at)
	ropeTops(runs, l.Ropes)
	for x, rs := range runs {
		for _, r := range rs {
			for y := r.top; y < min(r.top+r.thick, screen.PlayHeight); y++ {
				l.Solid[y][x] = true
			}
		}
	}
	l.Girders = joinRuns(runs, 1)
	return l
}

// leastHeap is how many columns there are of a heap, at least: a piece knocked
// into another, on levels 9 and 10, isn't one.
const leastHeap = 30

// heap is how high the girders heaped up from line y are, one a few lines
// over the other so that only the lowest one's holes show, as at the bottom of
// level 22; 0 for a girder by itself.
func heap(y int, girder func(y int) bool) int {
	for _, high := range []int{pieceHeight + 2, pieceHeight + 4} {
		if y == 0 || y+high > screen.PlayHeight || girder(y+high) {
			continue
		}
		all := true
		for dy := range high {
			if hole := dy == high-4 || dy == high-3; !hole {
				all = all && girder(y+dy)
			}
		}
		if all && girder(y+high-4) == girder(y+high-3) {
			return high
		}
	}
	return 0
}

// heaps puts back what of a heap is behind a bomb: between two parts of the
// same height.
func heaps(runs [][]run) {
	const widest = pixelBombSize + 1
	is := func(x int, h run) bool { return x < len(runs) && slices.Contains(runs[x], h) }
	for x := range runs {
		for _, h := range runs[x] {
			if h.thick <= pieceHeight || is(x+1, h) {
				continue
			}
			for to := x + 2; to <= x+widest; to++ {
				if !is(to, h) {
					continue
				}
				for c := x + 1; c < to; c++ {
					runs[c] = append(slices.DeleteFunc(runs[c], func(r run) bool {
						return r.top+r.thick > h.top-pieceHeight && r.top < h.top+h.thick
					}), h)
				}
				break
			}
		}
	}
}

// bridge puts back the girder behind ladders and bombs: between two whole
// runs with nothing but them in between.
func bridge(runs [][]run, at func(x, y int) byte) {
	const widest = 14 // more than a ladder
	covered := func(x, top int) bool {
		for _, dy := range []int{0, 1, 4, 5} {
			if at(x, top+dy) == 0 {
				return false
			}
		}
		return true
	}
	whole := func(x, top int) (run, bool) {
		for _, r := range runs[x] {
			if d := r.top - top; r.thick == pieceHeight && d >= -4 && d <= 4 {
				return r, true
			}
		}
		return run{}, false
	}
	for x := range runs {
		for _, from := range runs[x] {
			if from.thick != pieceHeight || x+1 >= len(runs) {
				continue
			}
			if _, ok := whole(x+1, from.top); ok {
				continue
			}
			for to := x + 2; to < min(x+widest, len(runs)); to++ {
				end, ok := whole(to, from.top)
				if !ok {
					continue
				}
				tops, clear := make([]int, 0, widest), true
				for c := x + 1; c < to; c++ {
					top := from.top + int(math.Round(float64((end.top-from.top)*(c-x))/float64(to-x)))
					clear = clear && (covered(c, top) || covered(c, from.top) || covered(c, end.top))
					tops = append(tops, top)
				}
				if !clear {
					break
				}
				for i, top := range tops {
					c := x + 1 + i
					keep := runs[c][:0:0]
					for _, r := range runs[c] {
						if r.top+r.thick <= top || r.top >= top+pieceHeight {
							keep = append(keep, r)
						}
					}
					runs[c] = append(keep, run{top, pieceHeight})
				}
				break
			}
		}
	}
}

// underRopes puts back a girder's end behind a rope: girder shows between the
// rope's turns, and goes on whole at one side of it only.
func underRopes(runs [][]run, ropes []rope, at func(x, y int) byte) {
	for _, r := range ropes {
		left := int(r.X) - 2
		if left < 1 || left+4 >= len(runs) {
			continue
		}
		for _, side := range []int{left - 1, left + 4} {
			for _, g := range runs[side] {
				if g.thick != pieceHeight || float64(g.top+pieceHeight) <= r.Top || float64(g.top) >= r.Bottom {
					continue
				}
				shows := false
				for x := left; x < left+4; x++ {
					shows = shows || at(x, g.top) == pixelGirder || at(x, g.top+pieceHeight-1) == pixelGirder
				}
				for x := left; x < left+4 && shows; x++ {
					keep := runs[x][:0:0]
					for _, o := range runs[x] {
						if o.top+o.thick <= g.top || o.top >= g.top+pieceHeight {
							keep = append(keep, o)
						}
					}
					runs[x] = append(keep, g)
				}
			}
		}
	}
}

// ropeTops gives the ropes up back their first turns, beside a girder's end:
// they look like a piece of girder, but only as wide as the rope is.
func ropeTops(runs [][]run, ropes []rope) {
	const wide = 2
	for i := range ropes {
		r := &ropes[i]
		top := int(r.Top) - pieceHeight
		from := int(r.X) - 2
		is := func(x int) bool {
			return x >= 0 && x < len(runs) && slices.Contains(runs[x], run{top, pieceHeight})
		}
		for x := from; r.Up && top > 0 && x <= from+wide; x++ {
			if is(x-1) || !is(x) || !is(x+1) || is(x+wide) {
				continue
			}
			for c := x; c < x+wide; c++ {
				runs[c] = slices.DeleteFunc(runs[c], func(o run) bool { return o == run{top, pieceHeight} })
			}
			r.Top = float64(top)
			break
		}
	}
}

// pixelLadders are the ladders: two rails of 2 pixels, railGap
// apart.
func pixelLadders(at func(x, y int) byte) []ladder {
	rail := func(x, y int) bool { return at(x, y) == pixelLadder && at(x+1, y) == pixelLadder }
	rails := func(x, y int) bool { return rail(x, y) && rail(x+railGap, y) && at(x-1, y) != pixelLadder }
	var ls []ladder
	for x := range screen.Width - railGap - 1 {
		for y := 0; y < screen.PlayHeight; y++ {
			if !rails(x, y) {
				continue
			}
			d := ladder{Left: float64(x + 1), Top: float64(y), Rung: -1}
			for ; rails(x, y); y++ {
				if d.Rung < 0 && rail(x+3, y) && rail(x+5, y) {
					d.Rung = math.Mod(float64(y)+1-d.Top, 8)
				}
			}
			if d.Rung == 0 { // cut through the middle of it
				d.Rung = 8
			}
			if d.Rung < 0 { // none
				d.Rung = float64(y)
			}
			d.Bottom = float64(y)
			ls = append(ls, d)
		}
	}
	return ls
}

// pixelRopes are the ropes of colour c: 2 pixels wide, going to and fro by
// their width, every 2 lines those up and every 4 those down.
func pixelRopes(at func(x, y int) byte, c byte, up bool) []rope {
	// side is where the rope is at line y of the 4 pixels from x: -1 left, 1
	// right, 0 it isn't there.
	side := func(x, y int) int {
		on := func(dx int) bool { return at(x+dx, y) == c }
		switch {
		case on(-1) || on(4):
			return 0
		case on(0) && on(1) && !on(2) && !on(3):
			return -1
		case !on(0) && !on(1) && on(2) && on(3):
			return 1
		}
		return 0
	}
	stretch := 2 // lines on a side
	if !up {
		stretch = 4
	}
	var rs []rope
	for x := range screen.Width - 3 {
		n := len(rs)
		for y := 0; y < screen.PlayHeight; y++ {
			top, turns, same := y, 0, 0
			for ; side(x, y) != 0; y++ {
				if y > top && side(x, y) != side(x, y-1) {
					turns, same = turns+1, 0
				}
				if same++; same > stretch { // it's something straight
					break
				}
			}
			if turns == 0 {
				continue
			}
			// Going on under a girder, it's the same rope.
			if len(rs) > n && float64(top)-rs[len(rs)-1].Bottom <= pieceHeight {
				rs[len(rs)-1].Bottom = float64(y)
				continue
			}
			rs = append(rs, rope{float64(x + 2), float64(top), float64(y), up})
		}
	}
	return rs
}

func bombPixel(c byte) bool { return c == pixelBomb || c == pixelSitting }

// pixelBombs are the middles of the bombs.
func pixelBombs(b *screen.Bitmap) []point {
	var seen [screen.PlayHeight][screen.Width]bool
	var at []point
	for y := range b {
		for x := range b[y] {
			if !bombPixel(b[y][x]) || seen[y][x] {
				continue
			}
			left, bottom := x, y
			seen[y][x] = true
			for todo := [][2]int{{x, y}}; len(todo) > 0; {
				p := todo[0]
				todo = todo[1:]
				left, bottom = min(left, p[0]), max(bottom, p[1])
				for dy := -1; dy <= 1; dy++ {
					for dx := -1; dx <= 1; dx++ {
						nx, ny := p[0]+dx, p[1]+dy
						if nx < 0 || nx >= screen.Width || ny < 0 || ny >= screen.PlayHeight || seen[ny][nx] || !bombPixel(b[ny][nx]) {
							continue
						}
						seen[ny][nx] = true
						todo = append(todo, [2]int{nx, ny})
					}
				}
			}
			// By its bottom: at the top of the screen, sliding in, that's
			// what there is of it.
			at = append(at, point{float64(left) + pixelBombSize/2, float64(bottom+1) - pixelBombSize/2})
		}
	}
	return at
}

// steady are the bombs now, at the places they were at: a rope drawn over one
// covers some of it, and what's left can be in pieces.
func steady(now, was []point) (at []point) {
	for _, p := range now {
		for _, o := range was {
			if d := p.sub(o); math.Abs(d.X) <= pixelBombSize && math.Abs(d.Y) <= pixelBombSize {
				p = o
			}
		}
		if !slices.Contains(at, p) {
			at = append(at, p)
		}
	}
	return at
}

// slid reports whether b is old moved down, as a new level comes in
// (levelWipe in package game).
func slid(b, old *screen.Bitmap) bool {
	const by = 2
	for y := by; y < len(b); y++ {
		if b[y] != old[y-by] {
			return false
		}
	}
	return true
}

// newLook is how many pixels have to change at once for it to be another
// level, not what a bomb does.
const newLook = 3000

// readBitmap takes in new pixels, as readTiles does tiles.
func (k *Look) readBitmap(g *game.Game) {
	b := g.Screen.Pixels
	old, was := k.level, k.pixels
	k.pixels = *b
	if l := g.ShownLevel(); l.Shapes != nil && l.Shapes.Curtain != nil {
		k.level = k.curtain.read(b)
	} else {
		k.curtain.cells = [curtainRows][curtainCells]bool{} // the level before may have had it
		k.level = readPixels(b)
	}
	sliding := slid(b, &was)
	if old != nil && !sliding {
		k.level.Bombs = steady(k.level.Bombs, old.Bombs)
	}
	changed := 0
	for y := range b {
		for x := range b[y] {
			if b[y][x] != was[y][x] {
				changed++
			}
		}
	}
	if old == nil || !k.shown || changed > newLook && !sliding {
		cells := k.curtain.cells
		k.restart()
		k.curtain.cells = cells
	}
	switch {
	case k.power == 0 || sliding || old == nil:
	case k.curtain.hangs():
		k.showUncovered(old)
	default:
		k.showPixelChanges(old)
	}
}
