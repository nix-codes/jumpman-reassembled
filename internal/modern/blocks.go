package modern

import (
	"math"
	"sort"
)

// Level 4's blocks. They fly as bullets do, but bump the player into a jump,
// and flash, all together, through 8 colours. Here they're cubes of light
// that tumble as they go.

const blockHalf = 1.75 // half an edge

func (k *Look) updateBlock(i int, f *foe, fresh bool, step point) {
	if fresh {
		f.Turn = float64(i) * 1.3
	}
	fired := step.len() > 2
	if fired && f.Awake < 0.05 {
		f.Heat = 1
		k.fx.flash(k.foeMiddle(f), f.Colour, 55, 14)
		k.fx.sparks(k.foeMiddle(f), 12, f.Colour, 0.8)
	}
	if fired || f.Awake > 0.05 { // it stays fired
		f.Awake += (1 - f.Awake) * 0.2
	}
	f.Turn += 0.035 + 0.13*f.Awake
}

// bumped shows a block near a player who has just jumped, whose feet are at
// p: it's what made them.
func (k *Look) bumped(p point) {
	if k.foeKind != foeKinds["blocks"] {
		return
	}
	if f := k.foeAt(p); f != nil {
		f.Heat = 1
		k.fx.flash(k.foeMiddle(f), f.Colour, 70, 20)
		k.fx.sparks(k.foeMiddle(f), 24, f.Colour, 1.1)
		k.fx.wave(k.foeMiddle(f), 1.1)
	}
}

func (k *Look) drawBlock(_ int, f *foe, front, shine canvas) {
	m, c, white := k.foeMiddle(f), f.Colour, rgb{1, 1, 1}
	k.drawTrail(shine, f, 6+int(10*f.Awake), 1.9, 0.25+0.35*f.Awake)
	k.glows.round(shine, m, 6.5+2*f.Heat, c.mul(0.16+0.10*f.Awake+0.3*f.Heat))

	type corner struct{ X, Y, Z float64 }
	sa, ca := math.Sincos(f.Turn)
	sb, cb := math.Sincos(0.6 + 0.7*f.Turn)
	turned := func(x, y, z float64) corner {
		x, z = x*ca+z*sa, z*ca-x*sa
		y, z = y*cb-z*sb, z*cb+y*sb
		return corner{x, y, z}
	}
	type side struct {
		ps     []point
		facing float64
	}
	var sides []side
	for axis := range 3 {
		for _, s := range []float64{-1, 1} {
			on := func(u, v float64) corner {
				p := [3]float64{}
				p[axis], p[(axis+1)%3], p[(axis+2)%3] = s, u, v
				return turned(p[0], p[1], p[2])
			}
			normal := on(0, 0)
			if normal.Z <= 0 {
				continue
			}
			d := side{facing: normal.Z}
			for _, uv := range [4][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
				q := on(uv[0], uv[1])
				d.ps = append(d.ps, m.add(point{q.X, q.Y}.mul(blockHalf)))
			}
			sides = append(sides, d)
		}
	}
	sort.Slice(sides, func(i, j int) bool { return sides[i].facing < sides[j].facing })
	for _, d := range sides {
		front.polygon(d.ps, c.mul(0.35).opaque())
		shine.polygon(d.ps, c.mul(0.06+0.18*d.facing).opaque())
	}
	for _, d := range sides {
		shine.path(append(d.ps, d.ps[0]), 0.38, c.mix(white, 0.12+0.5*f.Heat).mul(0.85).opaque())
	}
}

func (k *Look) blockLight(f *foe) (point, rgb, float64) {
	return k.foeMiddle(f), f.Colour.mul(0.42 + 0.2*f.Awake + 0.4*f.Heat), 46
}
