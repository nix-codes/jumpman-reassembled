package game

import (
	"jumpman/internal/data"
)

// Level 7: the bullets weave. Each fired bullet swerves across its path
// along WEAVE_TABLE, one step a tick.

// l7State is level 7's SPECIAL_STATE: bytes 0-2 are the bullets' steps
// along WEAVE_TABLE.
type l7State struct{ steps [3]byte }

func (s *l7State) pack(b *[specialSize]byte)   { copy(b[0:3], s.steps[:]) }
func (s *l7State) unpack(b *[specialSize]byte) { copy(s.steps[:], b[0:3]) }

// WEAVE_BULLETS: each tick, each of the 3 bullets on screen: a fired one
// takes its next weave step, sideways to its direction; one still
// creeping in has its step set back to 0.
func weaveBullets(g *Game) { g.weave(&specialState[l7State](g).steps) }

// WEAVE_BULLETS, with the bullets' steps along WEAVE_TABLE in steps:
// level 7's state, or on other cartridges the rules' (cartridgeRules.weaveSteps).
func (g *Game) weave(steps *[3]byte) {
	for i := range 3 {
		b := &g.Bullets.list[i]
		if b.Y == hiddenY {
			continue
		}
		step := &steps[i]
		if !b.Fired {
			*step = 0
			continue
		}
		offset := byte(data.WeaveTable[*step&0x0F])
		*step++
		switch b.Dir {
		case bulletUp, bulletDown:
			b.X += offset
		default:
			b.Y += offset
		}
	}
}
