package game

import (
	"jumpman/internal/data"
)

// Helpers the levels' routines share. Most keep their state in
// SpecialState, whose first byte is often an animation step or phase.

// PHASE_RESET: the phase (SpecialState[0]) to 0.
func (g *Game) phaseReset() { g.SpecialState[0] = 0 }

// PHASE_TOGGLE: flips the phase between 0 and $FF, and reports whether
// it is now $FF.
func (g *Game) phaseToggle() bool {
	g.SpecialState[0] ^= 0xFF
	return g.SpecialState[0] != 0
}

// NEXT_ANIM_STEP: steps SpecialState[0] through 0, 4, 8, 12: the pattern
// offsets of a sprite's 4 frames.
func (g *Game) nextAnimStep() byte {
	step := g.SpecialState[0] + 4
	if step >= 0x10 {
		step = 0
	}
	g.SpecialState[0] = step
	return step
}

// COPY_Y_X: puts sprite n at p.
func (g *Game) copyYX(p data.YX, n int) {
	g.SpriteAttrs[n].Y = p.Y
	g.SpriteAttrs[n].X = p.X
}
