package game

import "jumpman/internal/data"

// Level 6: up to six bars (sprites 20-25), one released at the left edge
// with each bomb touched, sliding across the screen 2 pixels a tick
// either way. Each bomb touched also swaps the centre climb between
// dotted and wavy lines. A bar touching the player (the chip's sprite
// collision flag) shoves them along. SpecialState[0] is the climb's
// phase, [1] the number of bars out, and [2]-[7] the bars' speeds, +2
// or -2.

const (
	l6Bar        = 20 // the first bar's sprite
	l6Bars       = 6
	l6SpeedRight = 2
	l6SpeedLeft  = 0xFE // -2
	l6BandHeight = 3    // the rows (of 8 pixels) of each bar's band
)

// L6_INIT: no bars out, and all six parked off the left edge: at X 0
// with the early clock on, which also makes HitTest skip them.
func l6Init(g *Game) {
	g.phaseReset()
	g.SpecialState[1] = 0
	for i := range l6Bars {
		g.SpriteAttrs[l6Bar+i].X = 0
		g.SpriteAttrs[l6Bar+i].Colour = earlyClock
	}
}

// L6_BOMB_TOUCHED: the centre climb becomes wavy or dotted again, in
// turn, and the next bar (until all six are out) comes out at the left
// edge, with a random speed and colour (2-14).
func l6BombTouched(g *Game) {
	if g.phaseToggle() {
		g.drawCommandsBoth(data.L6Wavy)
	} else {
		g.drawCommandsBoth(data.L6Dotted)
	}
	n := g.SpecialState[1]
	if n == l6Bars {
		return
	}
	g.SpecialState[1] = n + 1
	speed := &g.SpecialState[2+n]
	*speed = l6SpeedRight
	if g.bios.RandGen()&1 != 0 {
		*speed = l6SpeedLeft
	}
	bar := &g.SpriteAttrs[l6Bar+int(n)]
	bar.X = 0
	colour := g.random7()&0x0F + 2
	for colour >= 0x0F {
		colour = g.random7()&0x0F + 2
	}
	bar.Colour = colour
}

// L6_MOVE_BARS: each tick the bars out move by their speeds. On a
// sprite collision the player moves by the speed of the bar whose band
// they're in: the bars are 24 pixels apart, the first band from Y 5.
func l6MoveBars(g *Game) {
	n := int(g.SpecialState[1])
	if n == 0 {
		return
	}
	for i := range n {
		g.SpriteAttrs[l6Bar+i].X += g.SpecialState[2+i]
	}
	if g.VDPStatus&0x20 == 0 {
		return
	}
	// The collision may be with any sprite, and the band's bar need not
	// be out yet: its speed is then whatever SpecialState holds. Above Y
	// 5 the band would be past SpecialState's end, but the player can't
	// get there.
	band := ((g.PlayerY - 5) >> 3) / l6BandHeight
	g.PlayerX += g.SpecialState[2+band]
}
