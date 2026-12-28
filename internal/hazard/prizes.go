package hazard

import (
	"fmt"
	"slices"

	"jumpman/internal/data"
	"jumpman/internal/screen"
)

// Prizes are bombs worth more: taking one adds points on top of the
// bomb's 100, and shows JM's "500" over the player for 64 frames,
// flashing through JM's cycling colours. Modelled on Jumpman's level
// 7, GRAND PUZZLE I (BonusBomb, AddBonus, BonusHandler), whose top four
// bombs are prizes. Only on a level drawn in pixels, whose bombs are
// named by their x, y.
//
//	{"kind": "prizes", "points": 400, "bombs": [{"x": 62, "y": 6}, {"x": 92, "y": 6}]}
//
// bombs are the prize bombs, by their x, y in the level's "bombs";
// points is what each adds, 0-9999 (400, if left out, making JM's 500
// with the bomb's).
//
// The "500" is JM's sprite, 8x26: two of the game's sprites, one above
// the other. It stays where it started, at the player's X and 9 lines
// above their Y, as JM's; another prize taken while it shows starts it
// again there. It keeps showing through a death, as JM's. With "goes_on": true
// its time goes on there and at the level's end too, as on JM's level 30; else
// it stands still. The state is
// JM's: the frames it has shown (BonusTimer), where, and the cycling
// colour's frame count and index (CycleStep's).
type prizes struct {
	bombs  []Cell
	points int

	shown  int  // frames the "500" has shown; 0 when it isn't
	x, y   byte // where it shows
	frames byte // frames counted, for the colour (CycleMask's 7)
	colour byte // index in blockColours (CycleIndex)
}

const (
	prizePattern = 0xA8 // the "500"'s top 16 lines; its last 10 at $AC
	prizePoints  = 400
	maxPoints    = 9999
	prizeFrames  = 64 // frames the "500" shows (BonusHandler's $40)
	prizeAbove   = 9  // lines above the player's Y
)

// prizeArt is JM's BonusGfx: "500", one digit above the other, 8x26.
var prizeArt = [26]byte{
	0x7C, 0x7C, 0x60, 0x7C, 0x7E, 0x06, 0x7E, 0x3C, 0x00,
	0x3C, 0x7E, 0x66, 0x66, 0x66, 0x66, 0x7E, 0x3C, 0x00,
	0x3C, 0x7E, 0x66, 0x66, 0x66, 0x66, 0x7E, 0x3C,
}

// prizeSprites: prizeArt in two sprites, one column in from the left, in
// slots $A8 and $AC.
var prizeSprites = map[byte]data.Sprite{
	prizePattern:     artSprite(prizeArt[:16]),
	prizePattern + 4: artSprite(prizeArt[16:]),
}

func init() {
	Register(Kind{Name: "prizes", New: newPrizes, Slots: []byte{prizePattern, prizePattern + 4}, Sprites: prizeSprites})
}

func newPrizes(settings []byte, level Level) (Hazard, error) {
	var s struct {
		Points *int     `json:"points"`
		GoesOn bool     `json:"goes_on"`
		Bombs  []bombAt `json:"bombs"`
	}
	if err := Decode(settings, &s); err != nil {
		return nil, err
	}
	if level.Pixels == nil {
		return nil, fmt.Errorf("prizes are named by their pixels, on a level drawn in pixels: this one is a map")
	}
	h := &prizes{points: prizePoints}
	if s.Points != nil {
		if *s.Points < 0 || *s.Points > maxPoints {
			return nil, fmt.Errorf(`"points" is %d: it should be 0-%d`, *s.Points, maxPoints)
		}
		h.points = *s.Points
	}
	if len(s.Bombs) == 0 {
		return nil, fmt.Errorf(`"bombs" is empty: no bomb is a prize`)
	}
	var err error
	if h.bombs, err = pixelBombs(level, s.Bombs); err != nil {
		return nil, err
	}
	if s.GoesOn {
		return lastingPrizes{h}, nil
	}
	return h, nil
}

// bombAt is a bomb's x, y in the level's "bombs".
type bombAt struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// pixelBombs are the cells of the level's bombs at places.
func pixelBombs(level Level, places []bombAt) (cells []Cell, err error) {
	for i, b := range places {
		c, ok := level.PixelBomb(b.X, b.Y)
		if !ok {
			return nil, fmt.Errorf("bomb %d: there's no bomb at x %d, y %d (or another shares its cell)", i+1, b.X, b.Y)
		}
		if slices.Contains(cells, c) {
			return nil, fmt.Errorf("bomb %d at x %d, y %d is listed twice", i+1, b.X, b.Y)
		}
		cells = append(cells, c)
	}
	return cells, nil
}

func (h *prizes) Sprites() int { return 2 }

func (h *prizes) Start(World) { h.shown, h.frames, h.colour = 0, 0, 0 }

// BombTaken: a prize adds its points and starts the "500" over the
// player (BonusBomb, AddBonus).
func (h *prizes) BombTaken(w World, row, col int) {
	if !slices.Contains(h.bombs, Cell{Row: row, Col: col}) {
		return
	}
	w.AddScore(h.points)
	x, y := w.Player()
	h.x, h.y, h.shown = x, y-prizeAbove, 1
}

func (h *prizes) Tick(World) {}

// Frame: the cycling colour steps every 8 frames (CycleStep); the "500"
// goes after its 64 frames (BonusHandler).
func (h *prizes) Frame(World) {
	if h.frames++; h.frames&7 == 0 {
		h.colour = (h.colour + 1) & 7
	}
	if h.shown != 0 { // 1 as the prize is taken: shown on the next 64 frames
		if h.shown++; h.shown > prizeFrames+1 {
			h.shown = 0
		}
	}
}

// lastingPrizes are prizes with goes_on.
type lastingPrizes struct{ *prizes }

// DeadFrame: the "500" goes on (BonusHandler).
func (h lastingPrizes) DeadFrame(w World, _ DeadPhase) { h.Frame(w) }

func (h *prizes) Draw(s []screen.Sprite) {
	if h.shown == 0 {
		s[0], s[1] = screen.Sprite{Y: hiddenY}, screen.Sprite{Y: hiddenY}
		return
	}
	c := blockColours[h.colour]
	for i := range 2 {
		y := h.y + byte(16*i)
		if y == 208 { // never: it would end the sprite list
			y++
		}
		s[i] = screen.Sprite{Y: y, X: h.x, Pattern: byte(prizePattern + 4*i), Colour: c}
	}
}

// Touches: a prize's "500" never kills.
func (h *prizes) Touches(byte, byte) bool { return false }
