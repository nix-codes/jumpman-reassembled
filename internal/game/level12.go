package game

import (
	"jumpman/internal/data"
	"jumpman/internal/screen"
	"jumpman/internal/soundset"
)

// Level 12, the wind: three birds (sprites 28-30) fly with the gust,
// always right and down, and come back at the left or top edge when they
// leave the screen. They kill on touch (L12_HAZARDS, in CheckHits). The
// wind also pushes the player 2 pixels right every other tick.

const (
	l12Bird  = 28 // the first of the 3 birds
	l12Birds = 3
)

// l12WindSound is the wind, in two parts.
var l12WindSound = soundset.Songs("level12/wind", 38, 39)

// l12State is level 12's SPECIAL_STATE.
type l12State struct {
	push      phase // byte 0: the player is pushed every other tick
	gustTicks byte  // 1: the ticks left of the gust
	// gust is byte 2: the gust, as its offset in L12_GUSTS (0, 2, 4 or
	// 6). The first gust must differ from what an earlier level left.
	gust byte
	flap byte // 3: the birds' flap's step

	birds [l12Birds]data.YX // their positions (not in SPECIAL_STATE)
}

func (s *l12State) loadSprites(t *[32]screen.Sprite) { loadYX(t, l12Bird, s.birds[:]) }
func (s *l12State) drawSprites(t *[32]screen.Sprite) { drawYX(t, l12Bird, s.birds[:]) }

func (s *l12State) pack(b *[specialSize]byte) {
	b[0], b[1], b[2], b[3] = byte(s.push), s.gustTicks, s.gust, s.flap
}

func (s *l12State) unpack(b *[specialSize]byte) {
	s.push, s.gustTicks, s.gust, s.flap = phase(b[0]), b[1], b[2], b[3]
}

func (g *Game) l12() *l12State { return specialState[l12State](g) }

// L12_INIT: the first gust, the wind's sounds, and the birds placed.
func l12Init(g *Game) {
	g.l12().push.reset()
	g.l12NewGust()
	g.play(l12WindSound)
	g.l12PlaceBirds()
}

// L12_PLACE_BIRDS: each bird at a random place on the left edge or
// above the top. Also run after each death on level 12.
func (g *Game) l12PlaceBirds() {
	for i := range l12Birds {
		g.l12PlaceBird(i)
	}
}

// L12_WIND: each tick: the birds move by the gust's steps, flapping, and
// any that leaves the screen is placed again. A new gust when this one
// runs out, and the player pushed right every other tick.
func l12Wind(g *Game) {
	s := g.l12()
	s.gustTicks--
	if s.gustTicks == 0 {
		g.l12NewGust()
	}
	gust := data.L12Gusts[s.gust/2]
	dx, dy := gust.DX, gust.DY
	s.flap++
	pattern := data.L12Flap[s.flap&7]

	for i := range l12Birds {
		b := &s.birds[i]
		g.SpriteAttrs[l12Bird+i].Pattern = pattern
		// Off the bottom ($AC-$DD) it is placed again; from $DE up it is
		// still coming in from above the top.
		y := b.Y + dy
		if y >= 0xAC && y < 0xDE {
			g.l12PlaceBird(i)
			continue
		}
		b.Y = y
		x := int(b.X) + int(dx)
		if x > 0xFF { // off the right edge
			g.l12PlaceBird(i)
			continue
		}
		b.X = byte(x)
	}
	if s.push.toggle() {
		g.Jumpman.X += 2
	}
}

// L12_PLACE_BIRD: bird i at X 0 and a random Y below $A0, or at Y $EC
// (above the top) and a random X below $E0.
func (g *Game) l12PlaceBird(i int) {
	b := &g.l12().birds[i]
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
	s := g.l12()
	s.gustTicks = g.Rand.Next()&0x7F + 0x1E
	gust := g.random7() & 6
	for gust == s.gust {
		gust = g.random7() & 6
	}
	s.gust = gust
}
