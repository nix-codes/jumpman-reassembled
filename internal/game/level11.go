package game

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
	soundChaser      = 37
)

// l11State is level 11's SPECIAL_STATE.
type l11State struct {
	frame animStep // byte 0: the hatch's or the chaser's animation step
	// phase is byte 1: l11Stopped, l11Hatching, or once the chaser is out
	// the step it came out at (l11HatchSteps).
	phase byte
}

func (s *l11State) pack(b *[specialSize]byte)   { b[0], b[1] = byte(s.frame), s.phase }
func (s *l11State) unpack(b *[specialSize]byte) { s.frame, s.phase = animStep(b[0]), b[1] }

func (g *Game) l11() *l11State { return specialState[l11State](g) }

// L11_INIT: hatch and chaser hidden and stopped. Also run after each
// death on level 11.
func (g *Game) l11Init() {
	g.SpriteAttrs[l11HatchSprite].Y = hiddenY
	g.SpriteAttrs[l11ChaserSprite].Y = hiddenY
	g.l11().phase = l11Stopped
}

// L11_HATCH_AT_BOMB: on each bomb taken: a hatch where the bomb was, the
// chaser hidden, and the timer every 15 frames.
func l11HatchAtBomb(g *Game, bomb byte) {
	pos := g.level().Bombs[bomb].Pos()
	x, y := tileToPixel(pos)
	hatch := &g.SpriteAttrs[l11HatchSprite]
	hatch.Y, hatch.X = y-2, x-1
	hatch.Pattern = l11HatchPattern
	g.SpriteAttrs[l11ChaserSprite].Y = hiddenY
	g.SpriteAttrs[l11ChaserSprite].Pattern = l11ChaserPattern
	s := g.l11()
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
			g.SpriteAttrs[l11ChaserSprite].Y = g.SpriteAttrs[l11HatchSprite].Y
			g.SpriteAttrs[l11ChaserSprite].X = g.SpriteAttrs[l11HatchSprite].X
		}
		g.SpriteAttrs[l11HatchSprite].Pattern = l11HatchPattern + step
	default:
		g.SpriteAttrs[l11ChaserSprite].Pattern = l11ChaserPattern + s.frame.next()
		g.bios.PlayIt(soundChaser)
	}
}

// L11_CHASE: each tick, once out, the chaser moves 1 pixel towards the
// player on each axis.
func l11Chase(g *Game) {
	if (g.l11().phase-1)&0x80 != 0 { // stopped or hatching
		return
	}
	c := &g.SpriteAttrs[l11ChaserSprite]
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
