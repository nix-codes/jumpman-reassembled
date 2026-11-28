package game

import (
	"jumpman/internal/data"
	"jumpman/internal/screen"
)

// Level 2, FIRE! FIRE!: two fires (sprites 18-19) that move to a new
// place each time a bomb is taken (L2_HAZARD_SPOTS), and burn the player
// on touch (L2_HAZARDS, in CheckHits).

// l2State is level 2's SPECIAL_STATE: byte 0 is the fires' animation
// step. L2_INIT doesn't set it: they start from what the last level left.
// And its fires' places.
type l2State struct {
	fires   animStep
	firePos [2]data.YX
}

func (s *l2State) loadSprites(t *[32]screen.Sprite) { loadYX(t, l2Fire, s.firePos[:]) }
func (s *l2State) drawSprites(t *[32]screen.Sprite) { drawYX(t, l2Fire, s.firePos[:]) }

func (s *l2State) pack(b *[specialSize]byte)   { b[0] = byte(s.fires) }
func (s *l2State) unpack(b *[specialSize]byte) { s.fires = animStep(b[0]) }

func (g *Game) l2() *l2State { return specialState[l2State](g) }

const (
	l2Fire        = 18   // the first fire's sprite; the second is 19
	l2FirePattern = 0xA8 // its 4 frames: $A8, $AC, $B0, $B4
	red           = 0x08
)

// L2_INIT: hides the fires, makes them red, and animates them every 4
// frames.
func l2Init(g *Game) {
	for i := range 2 {
		g.l2().firePos[i].Y = hiddenY
		g.SpriteAttrs[l2Fire+i].Colour = red
	}
	g.setTimer(4)
}

// L2_ANIMATE: the timer: both fires step to their next frame.
func l2Animate(g *Game) { g.animateFires(&g.l2().fires) }

// L2_ANIMATE, for both level 2 and the ending, which keep the fires'
// step in their own state.
func (g *Game) animateFires(step *animStep) {
	p := l2FirePattern + step.next()
	g.SpriteAttrs[l2Fire].Pattern = p
	g.SpriteAttrs[l2Fire+1].Pattern = p
}

// L2_MOVE_HAZARDS: on each bomb taken: a sound, and the fires move to the
// bomb's places in L2_HAZARD_SPOTS (Y, X for each; Y HIDDEN_Y hides one).
func l2MoveHazards(g *Game, bomb byte) {
	g.bulletFires() // the same two sounds
	g.l2().firePos = data.L2HazardSpots[bomb]
}
