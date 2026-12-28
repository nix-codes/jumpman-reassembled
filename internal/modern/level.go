package modern

import (
	"math"

	"jumpman/internal/data"
	"jumpman/internal/screen"
)

// What the level is made of, read back from the tiles on the screen: the
// girders, ladders, ropes and bombs, as shapes that can be drawn at any
// size. A bomb's changes to the level show in the tiles, so they do here.

// Tiles, by their characters in the level maps (data.MapTile).
var (
	tileBomb        = byte(0x74)
	tileLadder      = data.MapTile('[')
	tileLadderCross = data.MapTile('{')
	tileUpRope      = data.MapTile(':')
	tileUpRopeTop   = data.MapTile('y')
	tileDownRope    = data.MapTile('S')
	tileDownRopeTop = data.MapTile('Z')
	tileDownRopeEnd = data.MapTile('\'')
	tileBlock       = data.MapTile('o')
)

const (
	playRows = screen.PlayHeight / 8
	columns  = 32
	half     = 4 // girders step at most once every half tile
)

type point struct{ X, Y float64 }

func (p point) add(q point) point             { return point{p.X + q.X, p.Y + q.Y} }
func (p point) sub(q point) point             { return point{p.X - q.X, p.Y - q.Y} }
func (p point) mul(k float64) point           { return point{p.X * k, p.Y * k} }
func (p point) len() float64                  { return math.Hypot(p.X, p.Y) }
func (p point) lerp(q point, k float64) point { return p.add(q.sub(p).mul(k)) }

// girder is a girder: the line along its top, left to right, and how
// thick it is.
type girder struct {
	Top   []point
	Thick float64
}

// at is the girder's top at x.
func (g girder) at(x float64) float64 {
	for i := 1; i < len(g.Top); i++ {
		a, b := g.Top[i-1], g.Top[i]
		if x <= b.X {
			return a.Y + (b.Y-a.Y)*(x-a.X)/(b.X-a.X)
		}
	}
	return g.Top[len(g.Top)-1].Y
}

// ladder is a ladder: its rails at Left and Left+railGap, its first
// rung Rung below its top.
type ladder struct{ Left, Top, Bottom, Rung float64 }

const (
	railGap   = 8
	firstRung = 3 // Junior's ladders' Rung
)

// rope is a line that carries the player: up, or down.
type rope struct {
	X, Top, Bottom float64
	Up             bool
}

type level struct {
	Girders []girder
	Ladders []ladder
	Ropes   []rope
	Bombs   []point // their centres
	// Solid is where there's girder, for what bounces off it.
	Solid [screen.PlayHeight][screen.Width]bool
}

// playNames are the tiles of the play area.
type playNames [playRows * columns]byte

// girderPixel reports whether tile n has girder at (x, y).
func girderPixel(n byte, x, y int) bool {
	if n < data.FirstTile || int(n-data.FirstTile) >= len(data.Tiles) || n == tileUpRope {
		return false
	}
	if n == tileUpRopeTop && y >= 6 { // the rope hanging from it
		return false
	}
	r := data.Tiles[n-data.FirstTile][y]
	if r.Bg == data.Green {
		return true // behind a ladder or a rope
	}
	return r.Fg == data.Green && r.Pixels[x] == '#'
}

// run is a girder's top and thickness in one half-tile column.
type run struct{ top, thick int }

func readLevel(names *playNames) *level {
	l := &level{}
	tile := func(row, col int) byte {
		if row < 0 || row >= playRows {
			return 0
		}
		return names[row*columns+col]
	}

	runs := make([][]run, screen.Width/half)
	for c := range runs {
		for y := 0; y < screen.PlayHeight; y++ {
			set := false
			for x := c * half; x < (c+1)*half; x++ {
				if girderPixel(tile(y/8, x/8), x%8, y%8) {
					set = true
				}
			}
			if !set {
				continue
			}
			for x := c * half; x < (c+1)*half; x++ {
				l.Solid[y][x] = true
			}
			// A block on a girder is a piece of its own.
			_, below := girderRows(tile(y/8, c*half/8))
			onto := y%8 == 0 && below >= 6 && tile(y/8-1, c*half/8) == tileBlock
			if n := len(runs[c]); n > 0 && !onto && runs[c][n-1].top+runs[c][n-1].thick == y {
				runs[c][n-1].thick++
			} else {
				runs[c] = append(runs[c], run{y, 1})
			}
		}
	}
	l.Girders = joinRuns(runs, half)
	for col := range columns {
		for row := range playRows {
			n := tile(row, col)
			if n == tileBomb {
				l.Bombs = append(l.Bombs, point{float64(col*8 + 4), float64(row*8 + 5)})
			}
			above := tile(row-1, col)
			isLadder := func(n byte) bool { return n == tileLadder || n == tileLadderCross }
			if isLadder(n) && !isLadder(above) {
				end := row
				for isLadder(tile(end, col)) {
					end++
				}
				l.Ladders = append(l.Ladders, ladder{float64(col*8 + 4), float64(row * 8), float64(end * 8), firstRung})
			}
			isUp := func(n byte) bool { return n == tileUpRope || n == tileUpRopeTop }
			if isUp(n) && !isUp(above) {
				end := row
				for isUp(tile(end, col)) {
					end++
				}
				top := row * 8
				if n == tileUpRopeTop {
					top += 6
				}
				l.Ropes = append(l.Ropes, rope{float64(col*8 + 4), float64(top), float64(end * 8), true})
			}
			isDown := func(n byte) bool { return n == tileDownRope || n == tileDownRopeTop || n == tileDownRopeEnd }
			if isDown(n) && !isDown(above) {
				end := row
				for isDown(tile(end, col)) {
					end++
				}
				bottom := end * 8
				if tile(end-1, col) == tileDownRopeEnd {
					bottom -= 4
				}
				l.Ropes = append(l.Ropes, rope{float64(col*8 + 4), float64(row * 8), float64(bottom), false})
			}
		}
	}
	return l
}

// joinRuns makes girders of the runs that meet, column by column, each column
// width pixels wide. Where a level is drawn in pixels, what a flame has left of
// a girder isn't one with the rest; only at the top, sliding in, is it cut short.
func joinRuns(runs [][]run, width int) []girder {
	var gs []girder
	used := map[[2]int]bool{}
	for c := range runs {
		for i, r := range runs[c] {
			if used[[2]int{c, i}] {
				continue
			}
			g := girder{Thick: float64(r.thick), Top: []point{{float64(c * width), float64(r.top)}}}
			at, end := r, c
			for next := c; ; {
				g.Top = append(g.Top, point{float64(next*width) + float64(width)/2, float64(at.top)})
				end = next
				next++
				found := false
				if next < len(runs) {
					for j, s := range runs[next] {
						if width == 1 && s.thick != at.thick && s.top > 0 && at.top > 0 {
							continue
						}
						if d := s.top - at.top; !used[[2]int{next, j}] && d >= -2 && d <= 2 {
							used[[2]int{next, j}] = true
							at, found = s, true
							break
						}
					}
				}
				if !found {
					break
				}
			}
			g.Top = append(g.Top, point{float64((end + 1) * width), float64(at.top)})
			g.Top = straighten(g.Top)
			gs = append(gs, g)
		}
	}
	return gs
}

// straighten makes slopes of stairs: a short step between two others
// becomes the point in its middle. It stays within a pixel or so of them.
func straighten(ps []point) []point {
	var out []point
	for i := 0; i < len(ps); {
		end := i
		for end+1 < len(ps) && ps[end+1].Y == ps[i].Y {
			end++
		}
		if i > 0 && end < len(ps)-1 && ps[end].X-ps[i].X <= 8 {
			out = append(out, ps[i].lerp(ps[end], 0.5))
		} else if out = append(out, ps[i]); end > i {
			out = append(out, ps[end])
		}
		i = end + 1
	}
	return out
}

// solid reports whether there's girder at p.
func (l *level) solid(p point) bool {
	x, y := int(math.Floor(p.X)), int(math.Floor(p.Y))
	return x >= 0 && x < screen.Width && y >= 0 && y < screen.PlayHeight && l.Solid[y][x]
}
