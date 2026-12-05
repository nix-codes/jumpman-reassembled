package hazard

import (
	"jumpman/internal/screen"
	"jumpman/internal/soundset"
)

// Wind pushes the player 2 pixels right every other tick, and plays the
// wind's sound. Modelled on level 12, Hurricane.
//
//	{"kind": "wind"}
type wind struct {
	push bool // the player is pushed on the next tick
}

// windSound is the wind's, in two parts (level 12's).
var windSound = soundset.Songs("wind/start", 38, 39)

func init() {
	Register(Kind{Name: "wind", Sounds: []soundset.Event{windSound}, New: func(settings []byte, _ Level) (Hazard, error) {
		if err := Decode(settings, &struct{}{}); err != nil {
			return nil, err
		}
		return &wind{}, nil
	}})
}

func (w *wind) Sprites() int           { return 0 }
func (w *wind) Draw([]screen.Sprite)   {}
func (w *wind) Touches(x, y byte) bool { return false }

// Start: the wind's sound (in L12_INIT).
func (w *wind) Start(world World) {
	w.push = false
	world.PlaySound(windSound)
}

// Tick: every other tick, the player is pushed (in L12_WIND).
func (w *wind) Tick(world World) {
	if w.push = !w.push; w.push {
		world.MovePlayer(2, 0)
	}
}
