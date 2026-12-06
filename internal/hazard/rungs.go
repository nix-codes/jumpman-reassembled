package hazard

import (
	"fmt"
	"slices"

	"jumpman/internal/data"
	"jumpman/internal/pixel"
	"jumpman/internal/screen"
	"jumpman/internal/soundset"
)

// Rungs build a ladder a piece at a time: taking one of the carry bombs
// gives the player a rung to carry, and carried to the ladder's column
// at the next piece's height, it becomes that piece of the ladder.
// Modelled on Jumpman's level 7, GRAND PUZZLE I (CarryBomb, RungHandler,
// PlaceRung). Only on a level drawn in pixels: the pieces are its own
// shape, drawn into it.
//
//	{"kind": "rungs", "shape": "ladder", "x": 122, "y": 66, "count": 8,
//	 "dy": -8, "player_y": 71, "colour": 10,
//	 "carry": [{"x": 14, "y": 76}, {"x": 101, "y": 78}]}
//
// The pieces are the level's shape "shape" (a ladder: its "column" is
// "ladder"), drawn in turn at x, y, then "dy" lines on each time,
// "count" of them (1-255). The ladder's column, where the player is
// centred on the shape, must already be one of the level's, as the
// ladder's start makes it. A piece is drawn when the player, carrying,
// is at that column with their Y at "player_y" for the first piece, "dy"
// on for each after. "carry" are the bombs that give a rung, by their
// x, y in the level's "bombs". colour is the carried rung's, 2-15 (15,
// white, if left out).
//
// The carried rung is JM's 8x10 sprite on the player. Taking another
// carry bomb while carrying gives nothing more: that rung is lost, as
// in JM. So is the one carried as the player dies: the rung goes as the
// fall ends (JM: as it starts), and the player starts again empty-handed
// (JM: white again). The check runs every frame, as JM's VBI does,
// whatever the player is doing. The state is JM's: whether carrying
// (Carrying) and the next piece (RungIndex). The rung is drawn where the
// player is as the sprites are drawn, after the player's move (JM's
// RungHandler copies the player's position), so Draw asks the World
// Start was given.
type rungs struct {
	shape    string
	x, y, dy int
	count    int
	column   byte
	playerY  int
	colour   byte
	carry    []Cell

	carrying bool
	next     int   // the next piece (RungIndex)
	w        World // the World from Start, for Draw
}

const (
	rungPattern = 0xA4
	rungColour  = 15
	rungLines   = 10
)

// rungArt is JM's RungGfx: a ladder piece, 8x10.
var rungArt = [rungLines]byte{0x00, 0xC3, 0xC3, 0xC3, 0xC3, 0xFF, 0xFF, 0xC3, 0xC3, 0x00}

// rungSprites: rungArt one column in from the left, as the player is
// drawn, in slot $A4.
var rungSprites = map[byte]data.Sprite{rungPattern: artSprite(rungArt[:])}

// artSprite is 8-pixel-wide art, a byte a line, as a 16x16 sprite, one
// column in from the left.
func artSprite(art []byte) data.Sprite {
	var s data.Sprite
	for r := range s {
		line := []byte("................")
		if r < len(art) {
			for c := range 8 {
				if art[r]&(0x80>>c) != 0 {
					line[1+c] = '#'
				}
			}
		}
		s[r] = string(line)
	}
	return s
}

// The rung placed: JMJ's bonus tick; JM's set has JM's RungSound.
var rungPlaceSound = soundset.Songs("rungs/place", 24)

func init() {
	Register(Kind{Name: "rungs", New: newRungs, Slots: []byte{rungPattern}, Sprites: rungSprites,
		Sounds: []soundset.Event{rungPlaceSound}})
}

func newRungs(settings []byte, level Level) (Hazard, error) {
	var s struct {
		Shape   string `json:"shape"`
		X       int    `json:"x"`
		Y       int    `json:"y"`
		Count   int    `json:"count"`
		DY      int    `json:"dy"`
		PlayerY int    `json:"player_y"`
		Colour  *int   `json:"colour"`
		Carry   []struct {
			X int `json:"x"`
			Y int `json:"y"`
		} `json:"carry"`
	}
	if err := Decode(settings, &s); err != nil {
		return nil, err
	}
	if level.Pixels == nil {
		return nil, fmt.Errorf("rungs are drawn into a level drawn in pixels: this one is a map")
	}
	sh := level.Shape(s.Shape)
	switch {
	case s.Shape == "":
		return nil, fmt.Errorf(`"shape" is missing: it names the level's shape the ladder is built of`)
	case sh == nil:
		return nil, fmt.Errorf(`"shape" is %q: the level has no such shape in "art"`, s.Shape)
	case sh.Column != pixel.Ladder:
		return nil, fmt.Errorf(`"shape" %q isn't a ladder (its "column" should be "ladder")`, s.Shape)
	case s.Count < 1 || s.Count > 255:
		return nil, fmt.Errorf(`"count" is %d: it should be 1-255`, s.Count)
	}
	for i := range s.Count {
		if y := s.Y + i*s.DY; s.X < 0 || s.X+sh.Width() > screen.Width || y < 0 || y+sh.Height() > screen.PlayHeight {
			return nil, fmt.Errorf("piece %d at x %d, y %d goes outside the play area", i+1, s.X, y)
		}
		if y := s.PlayerY + i*s.DY; y < 0 || y > 175 {
			return nil, fmt.Errorf(`piece %d is placed from Y %d ("player_y" and "dy"): it should be 0-175`, i+1, y)
		}
	}
	column := byte(s.X + sh.Width()/2 - 5)
	if ladders, _ := level.Pixels.Columns(); !slices.Contains(ladders, column) {
		return nil, fmt.Errorf("the ladder's column, X %d, isn't one of the level's ladders': draw the ladder's start in its shapes", column)
	}
	h := &rungs{shape: s.Shape, x: s.X, y: s.Y, dy: s.DY, count: s.Count, column: column, playerY: s.PlayerY, colour: rungColour}
	if s.Colour != nil {
		if *s.Colour < 2 || *s.Colour > 15 {
			return nil, fmt.Errorf(`"colour" is %d: it should be 2-15`, *s.Colour)
		}
		h.colour = byte(*s.Colour)
	}
	if len(s.Carry) == 0 {
		return nil, fmt.Errorf(`"carry" is empty: no bomb gives a rung`)
	}
	for i, b := range s.Carry {
		c, ok := level.PixelBomb(b.X, b.Y)
		if !ok {
			return nil, fmt.Errorf("carry bomb %d: there's no bomb at x %d, y %d (or another shares its cell)", i+1, b.X, b.Y)
		}
		if slices.Contains(h.carry, c) {
			return nil, fmt.Errorf("carry bomb %d at x %d, y %d is listed twice", i+1, b.X, b.Y)
		}
		h.carry = append(h.carry, c)
	}
	return h, nil
}

func (h *rungs) Sprites() int { return 1 }

// Start: nothing carried, nothing built.
func (h *rungs) Start(w World) { h.carrying, h.next, h.w = false, 0, w }

// Restart: the player starts again empty-handed (JM: white again).
func (h *rungs) Restart(World) { h.carrying = false }

// Quiet: the rung goes as the player's deadly fall ends.
func (h *rungs) Quiet(World) { h.carrying = false }

// BombTaken: a carry bomb gives a rung (CarryBomb).
func (h *rungs) BombTaken(_ World, row, col int) {
	if slices.Contains(h.carry, Cell{Row: row, Col: col}) {
		h.carrying = true
	}
}

func (h *rungs) Tick(World) {}

// Frame: carried to the column, at the next piece's Y, the rung becomes
// that piece (PlaceRung).
func (h *rungs) Frame(w World) {
	if !h.carrying {
		return
	}
	x, y := w.Player()
	if h.next >= h.count || x != h.column || int(y) != h.playerY+h.next*h.dy {
		return
	}
	w.DrawShape(h.shape, h.x, h.y+h.next*h.dy)
	h.next++
	h.carrying = false
	w.PlaySound(rungPlaceSound)
}

// Draw: the carried rung on the player (RungHandler).
func (h *rungs) Draw(s []screen.Sprite) {
	if !h.carrying {
		s[0] = screen.Sprite{Y: hiddenY}
		return
	}
	x, y := h.w.Player()
	s[0] = screen.Sprite{Y: y, X: x, Pattern: rungPattern, Colour: h.colour}
}

// Touches: a rung never kills.
func (h *rungs) Touches(byte, byte) bool { return false }
