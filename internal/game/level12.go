package game

import (
	"jumpman/internal/rom"
	"jumpman/internal/sym"
)

// Level 12, the wind: three birds (sprites 28-30) fly with the gust,
// always right and down, and come back at the left or top edge when they
// leave the screen. They kill on touch (L12_HAZARDS, in CheckHits). The
// wind also pushes the player 2 pixels right every other tick.
// SpecialState[0] is the phase (every other tick), [1] the ticks left of
// the gust, [2] the gust (a byte offset into L12_GUSTS: 0, 2, 4 or 6),
// and [3] the flap's step.

const (
	l12Bird       = 28 // the first of the 3 birds
	l12Birds      = 3
	soundL12Wind1 = 38
	soundL12Wind2 = 39
)

// L12_INIT: the first gust, the wind's sounds, and the birds placed.
func l12Init(g *Game) {
	g.phaseReset()
	g.l12NewGust()
	g.bios.PlayIt(soundL12Wind1)
	g.bios.PlayIt(soundL12Wind2)
	g.l12PlaceBirds()
}

// L12_PLACE_BIRDS: each bird at a random place on the left edge or
// above the top. Also run after each death on level 12.
func (g *Game) l12PlaceBirds() {
	for i := range l12Birds {
		g.l12PlaceBird(l12Bird + i)
	}
}

// L12_WIND: each tick: the birds move by the gust's steps, flapping, and
// any that leaves the screen is placed again. A new gust when this one
// runs out, and the player pushed right every other tick.
func l12Wind(g *Game) {
	g.SpecialState[1]--
	if g.SpecialState[1] == 0 {
		g.l12NewGust()
	}
	gust := sym.L12Gusts + int(g.SpecialState[2])
	dx, dy := rom.Byte(gust), rom.Byte(gust+1)
	g.SpecialState[3]++
	pattern := rom.Byte(sym.L12Flap + int(g.SpecialState[3]&7))

	for i := range l12Birds {
		b := &g.SpriteAttrs[l12Bird+i]
		b.Pattern = pattern
		// Off the bottom ($AC-$DD) it is placed again; from $DE up it is
		// still coming in from above the top.
		y := b.Y + dy
		if y >= 0xAC && y < 0xDE {
			g.l12PlaceBird(l12Bird + i)
			continue
		}
		b.Y = y
		x := int(b.X) + int(dx)
		if x > 0xFF { // off the right edge
			g.l12PlaceBird(l12Bird + i)
			continue
		}
		b.X = byte(x)
	}
	if g.phaseToggle() {
		g.PlayerX += 2
	}
}

// L12_PLACE_BIRD: bird n at X 0 and a random Y below $A0, or at Y $EC
// (above the top) and a random X below $E0.
func (g *Game) l12PlaceBird(n int) {
	b := &g.SpriteAttrs[n]
	if g.random7()&1 != 0 {
		b.X = 0
		y := g.random7()
		for y >= 0xA0 {
			y = g.random7()
		}
		b.Y = y
		return
	}
	b.Y = 0xEC
	x := g.random7()
	for x >= 0xE0 {
		x = g.random7()
	}
	b.X = x
}

// L12_NEW_GUST: a gust lasting 30-157 ticks, in a different one of the
// four directions.
func (g *Game) l12NewGust() {
	g.SpecialState[1] = g.bios.RandGen()&0x7F + 0x1E
	gust := g.random7() & 6
	for gust == g.SpecialState[2] {
		gust = g.random7() & 6
	}
	g.SpecialState[2] = gust
}
