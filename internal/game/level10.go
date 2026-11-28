package game

import (
	"jumpman/internal/data"
)

// Level 10, HERE THERE EVERYWHERE: a marker (sprite 18) stays 2 seconds
// in each of 8 places in turn (L10_MARKER_SPOTS), and each bomb touched
// takes the player to wherever it is. SpecialState[0] is the marker's
// animation step, [1] the timer runs left in this place, and [2] the
// place's offset in L10_MARKER_SPOTS.

const (
	l10Marker        = 18
	l10MarkerPattern = 0xB8 // its 4 frames: $B8, $BC, $C0, $C4
	l10MarkerStay    = 8    // timer runs in each place
	l10Spots         = 8
	soundTeleport    = 34
)

// L10_INIT: hides sprites 18-19, and starts the marker's animation and
// places so that the first timer run puts it in the first place, on its
// first frame. The timer runs every 15 frames.
func l10Init(g *Game) {
	g.SpriteAttrs[l10Marker].Y = hiddenY
	g.SpriteAttrs[l10Marker+1].Y = hiddenY
	g.SpecialState[0] = 0xFC // NextAnimStep makes it 0
	g.SpecialState[1] = 1
	g.SpecialState[2] = 0xFE // and this, 0
	g.setTimer(15)
}

// L10_MOVE_MARKER: the timer: every 8th run the marker moves to its next
// place; each run it's put in its place (again) on its next frame, its
// colour cycling with the frame (2, 6, 10, 14).
func l10MoveMarker(g *Game) {
	count := g.SpecialState[1] - 1
	if count == 0 {
		place := g.SpecialState[2] + 2
		if place >= l10Spots*2 {
			place = 0
		}
		g.SpecialState[2] = place
		count = l10MarkerStay
	}
	g.SpecialState[1] = count
	g.copyYX(data.L10MarkerSpots[g.SpecialState[2]/2], l10Marker) // [2] counts in bytes, 2 a place
	p := l10MarkerPattern + g.nextAnimStep()
	g.SpriteAttrs[l10Marker].Pattern = p
	g.SpriteAttrs[l10Marker].Colour = p - 0xB6
}

// L10_TELEPORT: on each bomb touched, the player goes to the marker,
// with a sound.
func l10Teleport(g *Game) {
	g.PlayerX = g.SpriteAttrs[l10Marker].X
	g.PlayerY = g.SpriteAttrs[l10Marker].Y
	g.bios.PlayIt(soundTeleport)
}
