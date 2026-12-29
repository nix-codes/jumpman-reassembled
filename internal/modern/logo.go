package modern

import (
	"math"
	"sync"

	"jumpman/internal/data"
)

// The lettering on Junior's title, as outlines: found in the original's
// tiles, their stairs made straight.

const firstLogoTile = 0x80

// logoRows are the title's rows of tiles that the lettering is in.
const logoRows = 8

// logo is the lettering's outlines, holes among them, in the screen's
// coordinates.
var logo = sync.OnceValue(func() [][]point {
	var set [logoRows * 8][columns * 8]bool
	for _, t := range data.TitleStrings {
		if t.Row >= logoRows {
			continue
		}
		for i, ch := range []byte(t.Chars) {
			if ch < firstLogoTile {
				continue
			}
			for y, row := range data.TitleTiles[ch-firstLogoTile] {
				for x := range row {
					set[t.Row*8+y][(t.Col+i)*8+x] = row[x] == '#'
				}
			}
		}
	}
	at := func(x, y int) bool { return y >= 0 && y < len(set) && x >= 0 && x < len(set[0]) && set[y][x] }
	return outlines(at, columns*8, logoRows*8)
})

// outlines are the outlines of the pixels at says are set, in a picture w by h.
func outlines(at func(x, y int) bool, w, h int) [][]point {
	type corner [2]int
	next := map[corner][]corner{} // the edges, with what's set on their right
	for y := range h {
		for x := range w {
			if !at(x, y) {
				continue
			}
			add := func(open bool, a, b corner) {
				if open {
					next[a] = append(next[a], b)
				}
			}
			add(!at(x, y-1), corner{x, y}, corner{x + 1, y})
			add(!at(x+1, y), corner{x + 1, y}, corner{x + 1, y + 1})
			add(!at(x, y+1), corner{x + 1, y + 1}, corner{x, y + 1})
			add(!at(x-1, y), corner{x, y + 1}, corner{x, y})
		}
	}
	var out [][]point
	for y := range h + 1 {
		for x := range w + 1 {
			start := corner{x, y}
			for len(next[start]) > 0 {
				var ps []corner
				for c := start; len(next[c]) > 0; {
					to := next[c][0]
					next[c] = next[c][1:]
					ps = append(ps, c)
					c = to
				}
				var corners []point // where it turns
				for i, c := range ps {
					a, b := ps[(i+len(ps)-1)%len(ps)], ps[(i+1)%len(ps)]
					if (c[0]-a[0])*(b[1]-c[1]) != (c[1]-a[1])*(b[0]-c[0]) {
						corners = append(corners, point{float64(c[0]), float64(c[1])})
					}
				}
				out = append(out, smooth(corners))
			}
		}
	}
	return out
}

// smooth makes slopes of an outline's stairs: a short edge becomes the point in
// its middle, and points that are nearly on a line between others go. Long edges
// stay as they are.
func smooth(ps []point) []point {
	const short, long = 3, 8
	var out []point
	var kept []int // in out: the long edges' ends
	for i, p := range ps {
		q := ps[(i+1)%len(ps)]
		switch l := q.sub(p).len(); {
		case l < short:
			out = append(out, p.lerp(q, 0.5))
		case l < long:
			out = append(out, p, q)
		default:
			kept = append(kept, len(out), len(out)+1)
			out = append(out, p, q)
		}
	}
	if len(kept) == 0 {
		return out
	}
	var line []point
	for i, from := range kept {
		to := kept[(i+1)%len(kept)]
		part := out[from:]
		if to > from {
			part = out[from : to+1]
		} else {
			part = append(part[:len(part):len(part)], out[:to+1]...)
		}
		part = simple(part)
		line = append(line, part[:len(part)-1]...)
	}
	return line
}

// simple is the line ps without the points that are nearly on it anyway.
func simple(ps []point) []point {
	const near = 1.3
	if len(ps) < 3 {
		return ps
	}
	first, last := ps[0], ps[len(ps)-1]
	d := last.sub(first)
	if d.len() == 0 {
		return ps
	}
	at, far := 0, near
	for i, p := range ps[1 : len(ps)-1] {
		e := p.sub(first)
		if off := math.Abs(d.X*e.Y-d.Y*e.X) / d.len(); off > far {
			at, far = i+1, off
		}
	}
	if at == 0 {
		return []point{first, last}
	}
	left := simple(ps[: at+1 : at+1])
	return append(left[:len(left):len(left)], simple(ps[at:])[1:]...)
}
