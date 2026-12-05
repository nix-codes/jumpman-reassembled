package game

import (
	"jumpman/internal/data"
	"jumpman/internal/screen"
	"jumpman/internal/soundset"
)

// Level 11, HATCHLINGS: each bomb taken leaves a hatch (sprite 26) where
// it was, and a chaser (sprite 27) comes out of it after 4 steps, then
// creeps towards the player 1 pixel a tick on each axis. It kills on
// touch (L11_HAZARDS, in CheckHits). A new bomb taken starts a new hatch
// and takes the old chaser away.

const (
	l11HatchSprite   = 26
	l11ChaserSprite  = 27
	l11HatchPattern  = 0xCC // its 4 frames: $CC, $D0, $D4, $D8
	l11ChaserPattern = 0xDC // and the chaser's: $DC, $E0, $E4, $E8
	l11Stopped       = 0xFF
	l11Hatching      = 0
	l11HatchSteps    = 0x0C // the step at which the chaser comes out
)

// l11ChaserSound is the chaser's, each step.
var l11ChaserSound = soundset.Songs("level11/chaser", 37)

// l11State is level 11's SPECIAL_STATE.
type l11State struct {
	frame animStep // byte 0: the hatch's or the chaser's animation step
	// phase is byte 1: l11Stopped, l11Hatching, or once the chaser is out
	// the step it came out at (l11HatchSteps).
	phase byte

	hatch, chaser data.YX // their positions (not in SPECIAL_STATE)
}

func (s *l11State) loadSprites(t *[32]screen.Sprite) {
	s.hatch, s.chaser = yxOf(t[l11HatchSprite]), yxOf(t[l11ChaserSprite])
}

func (s *l11State) drawSprites(t *[32]screen.Sprite) {
	setYX(&t[l11HatchSprite], s.hatch)
	setYX(&t[l11ChaserSprite], s.chaser)
}

func (s *l11State) pack(b *[specialSize]byte)   { b[0], b[1] = byte(s.frame), s.phase }
func (s *l11State) unpack(b *[specialSize]byte) { s.frame, s.phase = animStep(b[0]), b[1] }

func (g *Game) l11() *l11State { return specialState[l11State](g) }

// L11_INIT: hatch and chaser hidden and stopped. Also run after each
// death on level 11.
func (g *Game) l11Init() {
	s := g.l11()
	s.hatch.Y, s.chaser.Y = hiddenY, hiddenY
	s.phase = l11Stopped
}

// L11_HATCH_AT_BOMB: on each bomb taken: a hatch where the bomb was, the
// chaser hidden, and the timer every 15 frames.
func l11HatchAtBomb(g *Game, bomb byte) {
	pos := g.level().Bombs[bomb].Pos()
	x, y := tileToPixel(pos)
	s := g.l11()
	s.hatch = data.YX{Y: y - 2, X: x - 1}
	g.SpriteAttrs[l11HatchSprite].Pattern = l11HatchPattern
	s.chaser.Y = hiddenY
	g.SpriteAttrs[l11ChaserSprite].Pattern = l11ChaserPattern
	s.frame, s.phase = beforeFirst, l11Hatching
	g.setTimer(15)
}

// L11_HATCH: the timer: the hatch steps to its next frame, and on its
// last the chaser comes out where it is. Once out, the chaser steps to
// its next frame, with a sound.
func l11Hatch(g *Game) {
	s := g.l11()
	switch {
	case s.phase&0x80 != 0: // stopped
		return
	case s.phase == l11Hatching:
		step := s.frame.next()
		if step == l11HatchSteps {
			s.phase = step
			s.chaser = s.hatch
		}
		g.SpriteAttrs[l11HatchSprite].Pattern = l11HatchPattern + step
	default:
		g.SpriteAttrs[l11ChaserSprite].Pattern = l11ChaserPattern + s.frame.next()
		g.play(l11ChaserSound)
	}
}

// L11_CHASE: each tick, once out, the chaser moves 1 pixel towards the
// player on each axis.
func l11Chase(g *Game) {
	s := g.l11()
	if (s.phase-1)&0x80 != 0 { // stopped or hatching
		return
	}
	c := &s.chaser
	c.Y = towards(c.Y, g.Jumpman.Y)
	c.X = towards(c.X, g.Jumpman.X)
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
