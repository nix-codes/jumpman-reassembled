package modern

import (
	"math"

	"jumpman/internal/screen"
)

// Level 15's gates, curtains of light that come down to shut a passage, and
// what's behind them: four things worth 500, whose shapes are the original's.
// Both are drawn over the level (Screen.Overlay), each in its own colour. While
// the player can't be seen, they're behind it, and here they fade too.

const (
	overlayGate = 5
	overlayOwn  = 10
	gateWidth   = 6
)

// gateBar is a gate as it hangs.
type gateBar struct {
	Left, Top float64
	Bottom    float64 // moving smoothly
	bottom    float64 // where the game has it
	Way       float64 // 1 as it shuts, -1 as it opens, going back to 0
}

// relic is one of the things worth 500: its picture's pixels, from its place.
type relic struct {
	At     point
	middle point
	edges  [][2]point // of its outline
	cells  []point
}

// readOverlay finds the gates and the relics.
func readOverlay(b *screen.Bitmap) (gates []gateBar, relics []relic) {
	if b == nil {
		return nil, nil
	}
	at := func(x, y int) byte {
		if x < 0 || x >= screen.Width || y < 0 || y >= screen.PlayHeight {
			return 0
		}
		return b[y][x]
	}
	var seen [screen.PlayHeight][screen.Width]bool
	for y := range b {
		for x, c := range b[y] {
			if seen[y][x] {
				continue
			}
			switch c {
			case overlayGate:
				g := gateBar{Left: float64(x), Top: float64(y)}
				for end := y; at(x, end) == overlayGate; end++ {
					for dx := range gateWidth {
						if x+dx < screen.Width {
							seen[end][x+dx] = true
						}
					}
					g.bottom = float64(end + 1)
				}
				g.Bottom = g.bottom
				gates = append(gates, g)
			case overlayOwn:
				// Its picture is 12 by 8, in pieces: all that's near is of it.
				const wide, high = 12, 8
				r := relic{}
				lo, hi := point{screen.Width, screen.PlayHeight}, point{}
				for py := y; py < min(y+high, screen.PlayHeight); py++ {
					for px := max(0, x-wide); px < min(x+wide, screen.Width); px++ {
						if b[py][px] != overlayOwn {
							continue
						}
						seen[py][px] = true
						p := point{float64(px), float64(py)}
						r.cells = append(r.cells, p)
						lo = point{min(lo.X, p.X), min(lo.Y, p.Y)}
						hi = point{max(hi.X, p.X+1), max(hi.Y, p.Y+1)}
						for _, e := range [4][6]int{{0, -1, 0, 0, 1, 0}, {0, 1, 0, 1, 1, 1}, {-1, 0, 0, 0, 0, 1}, {1, 0, 1, 0, 1, 1}} {
							if at(px+e[0], py+e[1]) != overlayOwn {
								r.edges = append(r.edges, [2]point{p.add(point{float64(e[2]), float64(e[3])}), p.add(point{float64(e[4]), float64(e[5])})})
							}
						}
					}
				}
				r.At, r.middle = lo, lo.lerp(hi, 0.5)
				relics = append(relics, r)
			}
		}
	}
	return gates, relics
}

func (k *Look) updateGates(s *screen.Screen) {
	gates, relics := readOverlay(s.Overlay)
	for i := range gates {
		g := &gates[i]
		for _, o := range k.gates {
			if o.Left != g.Left || o.Top != g.Top {
				continue
			}
			g.Bottom, g.Way = o.Bottom+(g.bottom-o.Bottom)*0.3, o.Way*0.9
			if d := g.bottom - o.bottom; d != 0 {
				g.Way = math.Copysign(1, d)
			} else if o.Way > 0.95 && math.Abs(o.Way) < 1 && between(0, 1) < 0.5 {
				k.fx.dust(point{g.Left + gateWidth/2, g.bottom}, 1)
			}
		}
	}
	for _, o := range k.relics {
		there := false
		for _, r := range relics {
			there = there || math.Abs(r.middle.X-o.middle.X) < 6 && math.Abs(r.middle.Y-o.middle.Y) < 6
		}
		if !there && k.power > 0 {
			k.bombAt = o.middle
			k.fx.bombTaken(o.middle)
		}
	}
	k.gates, k.relics = gates, relics
	want := 1.0
	if s.OverlayBehind {
		want = 0.3
	}
	k.gateSeen += (want - k.gateSeen) * 0.08
}

// atGate reports whether a player whose feet are at p is at a gate.
func (k *Look) atGate(p point) bool {
	for _, g := range k.gates {
		if math.Abs(p.X-g.Left-gateWidth/2) < 9 && p.Y-10 < g.bottom+2 && p.Y > g.Top {
			return true
		}
	}
	return false
}

func (k *Look) drawGates(front, shine canvas) {
	c, white, seen := lights[overlayGate], rgb{1, 1, 1}, k.gateSeen
	for i, g := range k.gates {
		l, r := g.Left, g.Left+gateWidth
		mid := (l + r) / 2
		front.polygon([]point{{l + 0.4, g.Top}, {r - 0.4, g.Top}, {r - 0.4, g.Bottom}, {l + 0.4, g.Bottom}}, c.mul(0.16).alpha(0.8*seen))
		for n := range 3 { // its strands waver
			x := l + 1 + 2*float64(n)
			var ps []point
			for y := g.Top; ; y += 2 {
				y = min(y, g.Bottom)
				ps = append(ps, point{x + 0.35*math.Sin(y*0.7+k.time*9+float64(n)*2+float64(i)), y})
				if y >= g.Bottom {
					break
				}
			}
			shine.path(ps, 0.5, c.mix(white, 0.12).mul(0.7*seen).opaque())
		}
		for _, x := range []float64{l + 0.3, r - 0.3} {
			shine.line(point{x, g.Top}, point{x, g.Bottom}, 0.45, c.mul(0.85*seen).opaque())
		}
		k.glows.spot(shine, point{mid, (g.Top + g.Bottom) / 2}, point{0, (g.Bottom-g.Top)/2 + 3}, 6, c.mul(0.28*seen))
		// Its emitter, and the edge that comes down.
		front.line(point{l + 0.6, g.Top + 0.4}, point{r - 0.6, g.Top + 0.4}, 1.6, steel.mul(1.8).opaque())
		edge := 0.7 + 0.3*math.Abs(g.Way)
		shine.line(point{l + 0.4, g.Bottom - 0.4}, point{r - 0.4, g.Bottom - 0.4}, 0.9, c.mix(white, 0.55).mul(edge*seen).opaque())
		k.glows.spot(shine, point{mid, g.Bottom}, point{4.5, 0}, 2.2, c.mix(white, 0.3).mul((0.35+0.3*math.Abs(g.Way))*seen))
		// Light runs along it the way it goes.
		if g.Way != 0 && g.Bottom-g.Top > 4 {
			y := math.Mod(k.time*30, g.Bottom-g.Top)
			if g.Way < 0 {
				y = g.Bottom - g.Top - y
			}
			k.glows.spot(shine, point{mid, g.Top + y}, point{3.5, 0}, 1.6, white.mul(0.4*math.Abs(g.Way)*seen))
		}
	}

	gold := lights[overlayOwn]
	for i, r := range k.relics {
		pulse := 0.5 + 0.5*math.Sin(k.time*2.6+float64(i)*1.5)
		up := point{0, -0.4 - 0.5*pulse}
		k.glows.round(shine, r.middle, 11, gold.mul((0.20+0.14*pulse)*seen))
		k.glows.spot(shine, point{r.middle.X, r.At.Y + 8.5}, point{6, 0}, 1.2, gold.mul(0.45*seen))
		sweep := math.Mod(k.time*9+float64(i)*4, 26) - 6 // a gleam goes across
		for _, p := range r.cells {
			b := 0.32 + 0.7*max(0, 1-math.Abs(p.X-r.At.X-sweep)/2.2)
			q := p.add(up)
			front.polygon([]point{q, q.add(point{1, 0}), q.add(point{1, 1}), q.add(point{0, 1})}, gold.mul(0.35).alpha(seen))
			shine.polygon([]point{q, q.add(point{1, 0}), q.add(point{1, 1}), q.add(point{0, 1})}, gold.mul(b*seen).opaque())
		}
		for _, e := range r.edges {
			shine.line(e[0].add(up), e[1].add(up), 0.32, gold.mix(white, 0.45).mul(0.9*seen).opaque())
		}
	}
}

func (k *Look) gateLights(light func(at point, c rgb, radius float64)) {
	for _, g := range k.gates {
		light(point{g.Left + gateWidth/2, g.Bottom + 1}, lights[overlayGate].mul((0.35+0.25*math.Abs(g.Way))*k.gateSeen), 40)
	}
	for _, r := range k.relics {
		light(r.middle.add(point{0, -1}), lights[overlayOwn].mul(0.55*k.gateSeen), 48)
	}
}
