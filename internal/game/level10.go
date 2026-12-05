package game

import (
	"jumpman/internal/data"
	"jumpman/internal/screen"
	"jumpman/internal/soundset"
)

// Level 10, HERE THERE EVERYWHERE: a marker (sprite 18) stays 2 seconds
// in each of 8 places in turn (L10_MARKER_SPOTS), and each bomb touched
// takes the player to wherever it is.

const (
	l10Marker        = 18
	l10MarkerPattern = 0xB8 // its 4 frames: $B8, $BC, $C0, $C4
	l10MarkerStay    = 8    // timer runs in each place
	l10Spots         = 8
)

// l10TeleportSound is the teleport's.
var l10TeleportSound = soundset.Songs("level10/teleport", 34)

// l10State is level 10's SPECIAL_STATE.
type l10State struct {
	frame animStep // byte 0: the marker's animation step
	stay  byte     // 1: the timer runs left in this place
	spot  byte     // 2: the place, as its offset in L10_MARKER_SPOTS (2 a place)

	marker data.YX // the marker's position (not in SPECIAL_STATE)
}

func (s *l10State) loadSprites(t *[32]screen.Sprite) { s.marker = yxOf(t[l10Marker]) }
func (s *l10State) drawSprites(t *[32]screen.Sprite) { setYX(&t[l10Marker], s.marker) }

func (s *l10State) pack(b *[specialSize]byte) {
	b[0], b[1], b[2] = byte(s.frame), s.stay, s.spot
}

func (s *l10State) unpack(b *[specialSize]byte) {
	s.frame, s.stay, s.spot = animStep(b[0]), b[1], b[2]
}

func (g *Game) l10() *l10State { return specialState[l10State](g) }

// L10_INIT: hides sprites 18-19, and starts the marker's animation and
// places so that the first timer run puts it in the first place, on its
// first frame. The timer runs every 15 frames.
func l10Init(g *Game) {
	s := g.l10()
	s.marker.Y = hiddenY
	g.SpriteAttrs[l10Marker+1].Y = hiddenY
	s.frame, s.stay, s.spot = beforeFirst, 1, 0xFE // the first run makes them 0
	g.setTimer(15)
}

// L10_MOVE_MARKER: the timer: every 8th run the marker moves to its next
// place; each run it's put in its place (again) on its next frame, its
// colour cycling with the frame (2, 6, 10, 14).
func l10MoveMarker(g *Game) {
	s := g.l10()
	s.stay--
	if s.stay == 0 {
		s.spot += 2
		if s.spot >= l10Spots*2 {
			s.spot = 0
		}
		s.stay = l10MarkerStay
	}
	s.marker = data.L10MarkerSpots[s.spot/2]
	p := l10MarkerPattern + s.frame.next()
	g.SpriteAttrs[l10Marker].Pattern = p
	g.SpriteAttrs[l10Marker].Colour = p - 0xB6
}

// L10_TELEPORT: on each bomb touched, the player goes to the marker,
// with a sound.
func l10Teleport(g *Game) {
	g.Jumpman.X, g.Jumpman.Y = g.l10().marker.X, g.l10().marker.Y
	g.play(l10TeleportSound)
}
