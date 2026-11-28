package game

import (
	"jumpman/internal/data"
)

// Level 2, FIRE! FIRE!: two fires (sprites 18-19) that move to a new
// place each time a bomb is taken (L2_HAZARD_SPOTS), and burn the player
// on touch (L2_HAZARDS, in CheckHits).

const (
	l2Fire        = 18   // the first fire's sprite; the second is 19
	l2FirePattern = 0xA8 // its 4 frames: $A8, $AC, $B0, $B4
	red           = 0x08
)

// L2_INIT: hides the fires, makes them red, and animates them every 4
// frames.
func l2Init(g *Game) {
	for i := range 2 {
		g.SpriteAttrs[l2Fire+i].Y = hiddenY
		g.SpriteAttrs[l2Fire+i].Colour = red
	}
	g.setTimer(4)
}

// L2_ANIMATE: the timer: both fires step to their next frame.
func l2Animate(g *Game) {
	p := l2FirePattern + g.nextAnimStep()
	g.SpriteAttrs[l2Fire].Pattern = p
	g.SpriteAttrs[l2Fire+1].Pattern = p
}

// L2_MOVE_HAZARDS: on each bomb taken: a sound, and the fires move to the
// bomb's places in L2_HAZARD_SPOTS (Y, X for each; Y HIDDEN_Y hides one).
func l2MoveHazards(g *Game, bomb byte) {
	g.bulletFires() // the same two sounds
	spots := data.L2HazardSpots[bomb]
	g.copyYX(spots[0], l2Fire)
	g.copyYX(spots[1], l2Fire+1)
}
