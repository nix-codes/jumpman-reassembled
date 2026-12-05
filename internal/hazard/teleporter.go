package hazard

import (
	"errors"
	"fmt"

	"jumpman/internal/screen"
	"jumpman/internal/soundset"
)

// Teleporter is a marker that stays 2 seconds in each of its places in
// turn, and each bomb touched takes the player to wherever it is. It
// doesn't harm. Modelled on level 10, HERE THERE EVERYWHERE.
//
//	{"kind": "teleporter", "spots": [{"x": 179, "y": 5}, {"x": 35, "y": 5}]}
//
// spots are its places (1-16), as sprite positions.
type teleporter struct {
	spots []point
	at    point // where it is; Y hiddenY before its first place
	spot  int   // the place it's in
	stay  int   // the steps left in this place
	step  byte  // its animation's frame, 0-3
	clock byte  // frames to the next step
}

const (
	maxSpots        = 16
	markerPattern   = 0xB8 // its 4 frames: $B8, $BC, $C0, $C4
	markerStepFrame = 15   // frames between steps
	markerStay      = 8    // steps in each place
)

// teleportSound is a teleport's (level 10's).
var teleportSound = soundset.Songs("teleporter/teleport", 34)

func init() {
	Register(Kind{Name: "teleporter", New: newTeleporter, Slots: []byte{0xB8, 0xBC, 0xC0, 0xC4}, Sounds: []soundset.Event{teleportSound}})
}

func newTeleporter(settings []byte, _ Level) (Hazard, error) {
	var s struct {
		Spots []point `json:"spots"`
	}
	if err := Decode(settings, &s); err != nil {
		return nil, err
	}
	if len(s.Spots) == 0 || len(s.Spots) > maxSpots {
		return nil, errors.New(`"spots" should have 1-16 places`)
	}
	for i, p := range s.Spots {
		if p.X < 0 || p.X > 255 || p.Y < 0 || p.Y > maxSpriteY {
			return nil, fmt.Errorf("spot %d is x %d, y %d: x should be 0-255 and y 0-%d", i+1, p.X, p.Y, maxSpriteY)
		}
	}
	return &teleporter{spots: s.Spots}, nil
}

func (t *teleporter) Sprites() int { return 1 }

// Start: hidden, until its first step puts it in its first place
// (L10_INIT).
func (t *teleporter) Start(World) {
	t.at = point{Y: hiddenY}
	t.spot, t.stay, t.step = -1, 1, 3
	t.clock = markerStepFrame
}

func (t *teleporter) Tick(World) {}

// Frame: every 15 frames a step: its next animation frame, and every 8th
// step its next place (L10_MOVE_MARKER).
func (t *teleporter) Frame(World) {
	if t.clock--; t.clock != 0 {
		return
	}
	t.clock = markerStepFrame
	if t.stay--; t.stay == 0 {
		t.spot = (t.spot + 1) % len(t.spots)
		t.stay = markerStay
	}
	t.at = t.spots[t.spot]
	t.step = (t.step + 1) & 3
}

// BombTouched: the player goes to the marker, with a sound
// (L10_TELEPORT).
func (t *teleporter) BombTouched(w World) {
	w.PlacePlayer(byte(t.at.X), byte(t.at.Y))
	w.PlaySound(teleportSound)
}

// Draw: its colour cycles with its frame: 2, 6, 10, 14. Hidden, it's
// transparent.
func (t *teleporter) Draw(s []screen.Sprite) {
	if t.at.Y == hiddenY {
		s[0] = screen.Sprite{Y: hiddenY}
		return
	}
	p := markerPattern + 4*t.step
	s[0] = screen.Sprite{Y: byte(t.at.Y), X: byte(t.at.X), Pattern: p, Colour: p - 0xB6}
}

func (t *teleporter) Touches(x, y byte) bool { return false }
