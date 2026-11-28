package game

import (
	"jumpman/internal/data"
	"jumpman/internal/screen"
)

// Level 6: up to six bars (sprites 20-25), one released at the left edge
// with each bomb touched, sliding across the screen 2 pixels a tick
// either way. Each bomb touched also swaps the centre climb between
// dotted and wavy lines. A bar touching the player (the chip's sprite
// collision flag) shoves them along.

const (
	l6Bar        = 20 // the first bar's sprite
	l6Bars       = 6
	l6SpeedRight = 2
	l6SpeedLeft  = 0xFE // -2
	l6BandHeight = 3    // the rows (of 8 pixels) of each bar's band
)

// l6State is level 6's SPECIAL_STATE: byte 0 is the centre climb's
// phase, 1 the number of bars out, and 2-7 the bars' speeds, +2 or -2.
type l6State struct {
	climb   phase
	barsOut byte
	speeds  [l6Bars]byte
	barX    [l6Bars]byte // the bars' X (not in SPECIAL_STATE)
}

func (s *l6State) loadSprites(t *[32]screen.Sprite) {
	for i := range s.barX {
		s.barX[i] = t[l6Bar+i].X
	}
}

func (s *l6State) drawSprites(t *[32]screen.Sprite) {
	for i, x := range s.barX {
		t[l6Bar+i].X = x
	}
}

func (s *l6State) pack(b *[specialSize]byte) {
	b[0], b[1] = byte(s.climb), s.barsOut
	copy(b[2:], s.speeds[:])
}

func (s *l6State) unpack(b *[specialSize]byte) {
	s.climb, s.barsOut = phase(b[0]), b[1]
	copy(s.speeds[:], b[2:])
}

func (g *Game) l6() *l6State { return specialState[l6State](g) }

// L6_INIT: no bars out, and all six parked off the left edge: at X 0
// with the early clock on, which also makes HitTest skip them.
func l6Init(g *Game) {
	s := g.l6()
	s.climb.reset()
	s.barsOut = 0
	for i := range l6Bars {
		s.barX[i] = 0
		g.SpriteAttrs[l6Bar+i].Colour = earlyClock
	}
}

// L6_BOMB_TOUCHED: the centre climb becomes wavy or dotted again, in
// turn, and the next bar (until all six are out) comes out at the left
// edge, with a random speed and colour (2-14).
func l6BombTouched(g *Game) {
	s := g.l6()
	if s.climb.toggle() {
		g.drawCommandsBoth(data.L6Wavy)
	} else {
		g.drawCommandsBoth(data.L6Dotted)
	}
	n := s.barsOut
	if n == l6Bars {
		return
	}
	s.barsOut = n + 1
	speed := &s.speeds[n]
	*speed = l6SpeedRight
	if g.bios.RandGen()&1 != 0 {
		*speed = l6SpeedLeft
	}
	s.barX[n] = 0
	colour := g.random7()&0x0F + 2
	for colour >= 0x0F {
		colour = g.random7()&0x0F + 2
	}
	g.SpriteAttrs[l6Bar+int(n)].Colour = colour
}

// L6_MOVE_BARS: each tick the bars out move by their speeds. On a
// sprite collision the player moves by the speed of the bar whose band
// they're in: the bars are 24 pixels apart, the first band from Y 5.
func l6MoveBars(g *Game) {
	s := g.l6()
	n := int(s.barsOut)
	if n == 0 {
		return
	}
	for i := range n {
		s.barX[i] += s.speeds[i]
	}
	if g.VDPStatus&0x20 == 0 {
		return
	}
	// The collision may be with any sprite, and the band's bar need not
	// be out yet: its speed is then whatever an earlier level left.
	band := ((g.Jumpman.Y - 5) >> 3) / l6BandHeight
	g.Jumpman.X += g.l6BandSpeed(int(band))
}

// l6BandSpeed is the speed L6_MOVE_BARS reads for band: the speed of its
// bar, or below the six bars' bands, the bytes after their speeds in
// SPECIAL_STATE, which level 6 doesn't use: what an earlier level left
// there. Above Y 5 the band would be past SPECIAL_STATE's end, but the
// player can't get there.
func (g *Game) l6BandSpeed(band int) byte {
	if band < l6Bars {
		return g.l6().speeds[band]
	}
	return g.specialLeft[2+band]
}
