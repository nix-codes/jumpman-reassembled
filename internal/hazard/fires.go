package hazard

import (
	"errors"
	"fmt"

	"jumpman/internal/data"
	"jumpman/internal/screen"
	"jumpman/internal/soundset"
)

// Fires burn the player on touch. They start hidden, and each time a
// bomb is taken they move to the places listed for it, or hide if it has
// none. Modelled on level 2, FIRE! FIRE!.
//
//	{"kind": "fires", "moves": [
//	  {"bomb": {"row": 1, "col": 3}, "to": [{"x": 39, "y": 9}, {"x": 51, "y": 41}]}
//	]}
//
// Each move is for one of the level's bombs; the number of fires is the
// most places a move has (up to 8). A fire's place is a sprite position.
type fires struct {
	moves map[Cell][]point
	at    []point // where each fire is; hidden ones have Y hiddenY
	step  byte    // the animation's frame, 0-3
	clock byte    // frames to the next one
}

type point struct {
	X int `json:"x"`
	Y int `json:"y"`
}

const (
	maxFires    = 8
	firePattern = 0xA8 // its 4 frames: $A8, $AC, $B0, $B4
	fireColour  = 0x08 // red
	fireFrames  = 4    // frames between animation steps
	hiddenY     = 0xDF // a sprite parked off screen
	maxSpriteY  = 0xBF // the bottom line of the screen
)

// fireSound is a fire lighting: the bullets' firing sound.
var fireSound = soundset.Songs("fires/light", 22, 23)

// fireHitbox is level 2's (L2_HAZARDS).
var fireHitbox = data.Hitbox{Below: 10, Above: 8, Right: 6, Left: 6}

func init() {
	Register(Kind{Name: "fires", New: newFires, Slots: []byte{0xA8, 0xAC, 0xB0, 0xB4}, Sounds: []soundset.Event{fireSound}})
}

func newFires(settings []byte, level Level) (Hazard, error) {
	var s struct {
		Moves []struct {
			Bomb Cell    `json:"bomb"`
			To   []point `json:"to"`
		} `json:"moves"`
	}
	if err := Decode(settings, &s); err != nil {
		return nil, err
	}
	if len(s.Moves) == 0 {
		return nil, errors.New(`"moves" is missing: without them the fires never show`)
	}
	f := &fires{moves: map[Cell][]point{}}
	n := 0
	for i, m := range s.Moves {
		if !level.HasBomb(m.Bomb) {
			return nil, fmt.Errorf("move %d: there's no bomb at row %d, column %d", i+1, m.Bomb.Row, m.Bomb.Col)
		}
		if _, ok := f.moves[m.Bomb]; ok {
			return nil, fmt.Errorf("move %d: the bomb at row %d, column %d already has a move", i+1, m.Bomb.Row, m.Bomb.Col)
		}
		for _, p := range m.To {
			if p.X < 0 || p.X > 255 || p.Y < 0 || p.Y > maxSpriteY {
				return nil, fmt.Errorf("move %d: a fire at x %d, y %d: x should be 0-255 and y 0-%d", i+1, p.X, p.Y, maxSpriteY)
			}
		}
		f.moves[m.Bomb] = m.To
		n = max(n, len(m.To))
	}
	if n == 0 || n > maxFires {
		return nil, fmt.Errorf("the moves have up to %d fires: there should be 1-%d", n, maxFires)
	}
	f.at = make([]point, n)
	return f, nil
}

func (f *fires) Sprites() int { return len(f.at) }

// Start: the fires hidden (L2_INIT).
func (f *fires) Start(World) {
	f.hide()
	f.clock = fireFrames
}

func (f *fires) hide() {
	for i := range f.at {
		f.at[i] = point{Y: hiddenY}
	}
}

func (f *fires) Tick(World) {}

// Frame: every 4 frames, the fires' next animation frame (L2_ANIMATE).
func (f *fires) Frame(World) {
	if f.clock--; f.clock == 0 {
		f.clock = fireFrames
		f.step = (f.step + 1) & 3
	}
}

// BombTaken: a sound, and the fires move to the bomb's places
// (L2_MOVE_HAZARDS).
func (f *fires) BombTaken(w World, row, col int) {
	w.PlaySound(fireSound)
	f.hide()
	copy(f.at, f.moves[Cell{Row: row, Col: col}])
}

func (f *fires) Draw(s []screen.Sprite) {
	for i, p := range f.at {
		s[i] = screen.Sprite{Y: byte(p.Y), X: byte(p.X), Pattern: firePattern + 4*f.step, Colour: fireColour}
	}
}

func (f *fires) Touches(x, y byte) bool {
	for _, p := range f.at {
		if p.Y != hiddenY && Hits(fireHitbox, x, y, screen.Sprite{Y: byte(p.Y), X: byte(p.X)}) {
			return true
		}
	}
	return false
}
