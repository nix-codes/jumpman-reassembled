package game

import (
	"jumpman/internal/rom"
	"jumpman/internal/sym"
)

// Level 7: the bullets weave. Each fired bullet swerves across its path
// along WEAVE_TABLE, one step a tick. SpecialState[0]-[2] are the
// bullets' steps along the table.

// WEAVE_BULLETS: each tick, each of the 3 bullets on screen: a fired one
// takes its next weave step, sideways to its direction; one still
// creeping in has its step set back to 0.
func weaveBullets(g *Game) {
	for i := range 3 {
		s := &g.SpriteAttrs[bulletSprite+i]
		if s.Y == hiddenY {
			continue
		}
		state, step := g.BulletState[i], &g.SpecialState[i]
		if state&bulletFired == 0 {
			*step = 0
			continue
		}
		offset := rom.Byte(sym.WeaveTable + int(*step&0x0F))
		*step++
		switch state &^ bulletFired {
		case bulletUp, bulletDown:
			s.X += offset
		default:
			s.Y += offset
		}
	}
}
