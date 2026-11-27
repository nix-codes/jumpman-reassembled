package game

import (
	"jumpman/internal/rom"
	"jumpman/internal/sym"
)

// Level 11, HATCHLINGS: each bomb taken leaves a hatch (sprite 26) where
// it was, and a chaser (sprite 27) comes out of it after 4 steps, then
// creeps towards the player 1 pixel a tick on each axis. It kills on
// touch (L11_HAZARDS, in CheckHits). A new bomb taken starts a new hatch
// and takes the old chaser away. SpecialState[0] is the hatch's or the
// chaser's animation step, and [1] their phase: l11Stopped, l11Hatching,
// or (from the step the chaser came out at) chasing.

const (
	l11HatchSprite   = 26
	l11ChaserSprite  = 27
	l11HatchPattern  = 0xCC // its 4 frames: $CC, $D0, $D4, $D8
	l11ChaserPattern = 0xDC // and the chaser's: $DC, $E0, $E4, $E8
	l11Stopped       = 0xFF
	l11Hatching      = 0
	l11HatchSteps    = 0x0C // the step at which the chaser comes out
	soundChaser      = 37
)

// L11_INIT: hatch and chaser hidden and stopped. Also run after each
// death on level 11.
func (g *Game) l11Init() {
	g.SpriteAttrs[l11HatchSprite].Y = hiddenY
	g.SpriteAttrs[l11ChaserSprite].Y = hiddenY
	g.SpecialState[1] = l11Stopped
}

// L11_HATCH_AT_BOMB: on each bomb taken: a hatch where the bomb was, the
// chaser hidden, and the timer every 15 frames.
func l11HatchAtBomb(g *Game, bomb byte) {
	pos := rom.Word(g.levelEntry(sym.BombLists) + 1 + int(bomb)*2)
	x, y := tileToPixel(pos)
	hatch := &g.SpriteAttrs[l11HatchSprite]
	hatch.Y, hatch.X = y-2, x-1
	hatch.Pattern = l11HatchPattern
	g.SpriteAttrs[l11ChaserSprite].Y = hiddenY
	g.SpriteAttrs[l11ChaserSprite].Pattern = l11ChaserPattern
	g.SpecialState[0] = 0xFC // NextAnimStep makes it 0
	g.SpecialState[1] = l11Hatching
	g.setTimer(15)
}

// L11_HATCH: the timer: the hatch steps to its next frame, and on its
// last the chaser comes out where it is. Once out, the chaser steps to
// its next frame, with a sound.
func l11Hatch(g *Game) {
	switch phase := g.SpecialState[1]; {
	case phase&0x80 != 0: // stopped
		return
	case phase == l11Hatching:
		step := g.nextAnimStep()
		if step == l11HatchSteps {
			g.SpecialState[1] = step
			g.SpriteAttrs[l11ChaserSprite].Y = g.SpriteAttrs[l11HatchSprite].Y
			g.SpriteAttrs[l11ChaserSprite].X = g.SpriteAttrs[l11HatchSprite].X
		}
		g.SpriteAttrs[l11HatchSprite].Pattern = l11HatchPattern + step
	default:
		g.SpriteAttrs[l11ChaserSprite].Pattern = l11ChaserPattern + g.nextAnimStep()
		g.bios.PlayIt(soundChaser)
	}
}

// L11_CHASE: each tick, once out, the chaser moves 1 pixel towards the
// player on each axis.
func l11Chase(g *Game) {
	if (g.SpecialState[1]-1)&0x80 != 0 { // stopped or hatching
		return
	}
	c := &g.SpriteAttrs[l11ChaserSprite]
	c.Y = towards(c.Y, g.PlayerY)
	c.X = towards(c.X, g.PlayerX)
}

// towards: v a step closer to target.
func towards(v, target byte) byte {
	switch {
	case target < v:
		return v - 1
	case target > v:
		return v + 1
	}
	return v
}
