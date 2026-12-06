package hazard

import (
	"fmt"
	"slices"

	"jumpman/internal/data"
	"jumpman/internal/screen"
	"jumpman/internal/soundset"
)

// Pieces are pieces of girder that fall as bombs are taken: each drop's
// bomb takes a piece out of a girder, leaving a hole, and it falls; on
// each girder it meets it pushes through, the piece there redrawn a few
// lines higher, with a clunk. A falling piece kills on touch. Modelled
// on Jumpman's level 9, LOOK OUT BELOW (PickDrop, StartDrop,
// FallHandler). Only on a level drawn in pixels: the pieces are its
// own shapes, erased from it and drawn into it.
//
//	{"kind": "pieces", "colour": 14,
//	 "drops": [{"bomb": {"x": 110, "y": 6}, "shape": "girder-2",
//	            "x": 98, "y": 12, "from": 10}]}
//
// Each drop is the bomb (its x, y in the level's "bombs") whose taking
// drops it, and the piece: the level's shape "shape", 6×6, at x, y (its
// top-left corner; x even). "from" is the line the falling piece starts
// at, y if left out (JM's top girder is lower here than in JM, and its
// pieces fall from JM's line, as JM's do, so that they meet the girders
// below where JM's do). "bottom" is the line a piece falling to it, or
// past, is gone at (168, JM's $C8, if left out); "colour" the falling
// piece's, 2-15 (2, green, if left out).
//
// As in JM, all of it in lines (JM's scanlines, a line each here):
//   - taking a drop's bomb makes it the next to fall (DropX, DropY): a
//     later bomb's drop, before it starts, takes its place;
//   - on the next tick (StartDrop), the shape is erased at x, y and the
//     piece shows at x, from, replacing one still falling;
//   - on each tick (FallHandler), unless it touched green on the screen
//     (JM's girders, PF0) where it is, it falls 4 lines, and is gone at
//     the bottom. Touching green, it goes 6 lines lower, the shape is
//     erased there, and drawn where it was (RedrawGirder): 2 to 5 lines
//     higher than the girder it met, as the piece's 4-line steps fall
//     on it. Then for 24 frames (Cooldown) it goes through green.
//
// The sprite is JMJ's girder tile, 6 pixels of it as a piece at x shows
// them (patterns $A4, x a multiple of 4, and $A8): the faithful
// cartridge's pieces. Touches is JM's P0 with P2, with the piece's 6×6
// and the player's pixels as hitboxes.
type pieces struct {
	drops  []drop
	bottom int
	colour byte

	pending int // the drop to start on the next tick, -1 none (DropX)
	falling int // the drop falling, -1 none (SprActive+3)
	x, y    int // the falling piece's top-left corner, in screen pixels
	cool    int // frames left going through green (Cooldown)
}

type drop struct {
	bomb       Cell
	shape      string
	x, y, from int
}

const (
	piecePattern  = 0xA4 // x a multiple of 4; 0xA8 x 4k + 2
	pieceSize     = 6
	pieceStep     = 4  // lines a tick
	pieceThrough  = 6  // lines on, meeting a girder
	pieceCooldown = 24 // frames
	pieceBottom   = 168
	pieceColour   = 2
)

// pieceArt is JMJ's girder tile '=' as 6-pixel pieces at x 4k and
// 4k + 2: 2 lines, 2 of 2-pixel holes every 4 pixels, 2 lines.
var pieceArt = [2][pieceSize]string{
	{"######", "######", ".##..#", ".##..#", "######", "######"},
	{"######", "######", "#..##.", "#..##.", "######", "######"},
}

var pieceSprites = func() map[byte]data.Sprite {
	m := map[byte]data.Sprite{}
	for i, art := range pieceArt {
		var s data.Sprite
		for r := range s {
			line := "................"
			if r < pieceSize {
				line = art[r] + line[pieceSize:]
			}
			s[r] = line
		}
		m[byte(piecePattern+4*i)] = s
	}
	return m
}()

// pieceHit: the piece's pixels are columns 0-5, lines 0-5 of its
// sprite's; the player's columns 1-7, lines 0-9.
var pieceHit = data.Hitbox{Below: 6, Above: 10, Right: 5, Left: 8}

// The clunk: JMJ's bounce; JM's set has JM's GirderSoundData.
var pieceClunkSound = soundset.Songs("pieces/clunk", 26)

func init() {
	Register(Kind{Name: "pieces", New: newPieces, Slots: []byte{piecePattern, piecePattern + 4},
		Sprites: pieceSprites, Sounds: []soundset.Event{pieceClunkSound}})
}

func newPieces(settings []byte, level Level) (Hazard, error) {
	var s struct {
		Drops []struct {
			Bomb *struct {
				X int `json:"x"`
				Y int `json:"y"`
			} `json:"bomb"`
			Shape string `json:"shape"`
			X     int    `json:"x"`
			Y     int    `json:"y"`
			From  *int   `json:"from"`
		} `json:"drops"`
		Bottom *int `json:"bottom"`
		Colour *int `json:"colour"`
	}
	if err := Decode(settings, &s); err != nil {
		return nil, err
	}
	if level.Pixels == nil {
		return nil, fmt.Errorf("pieces are taken out of a level drawn in pixels: this one is a map")
	}
	h := &pieces{bottom: pieceBottom, colour: pieceColour}
	if s.Bottom != nil {
		if *s.Bottom < pieceStep || *s.Bottom > screen.PlayHeight {
			return nil, fmt.Errorf(`"bottom" is %d: it should be %d-%d`, *s.Bottom, pieceStep, screen.PlayHeight)
		}
		h.bottom = *s.Bottom
	}
	if s.Colour != nil {
		if *s.Colour < 2 || *s.Colour > 15 {
			return nil, fmt.Errorf(`"colour" is %d: it should be 2-15`, *s.Colour)
		}
		h.colour = byte(*s.Colour)
	}
	if len(s.Drops) == 0 {
		return nil, fmt.Errorf(`"drops" is empty: nothing falls`)
	}
	for i, d := range s.Drops {
		if d.Bomb == nil {
			return nil, fmt.Errorf(`drop %d: "bomb" is missing: it's the bomb whose taking drops the piece`, i+1)
		}
		c, ok := level.PixelBomb(d.Bomb.X, d.Bomb.Y)
		if !ok {
			return nil, fmt.Errorf("drop %d: there's no bomb at x %d, y %d (or another shares its cell)", i+1, d.Bomb.X, d.Bomb.Y)
		}
		if slices.ContainsFunc(h.drops, func(o drop) bool { return o.bomb == c }) {
			return nil, fmt.Errorf("drop %d: the bomb at x %d, y %d already drops a piece", i+1, d.Bomb.X, d.Bomb.Y)
		}
		sh := level.Shape(d.Shape)
		switch {
		case d.Shape == "":
			return nil, fmt.Errorf(`drop %d: "shape" is missing: it names the level's shape of the piece`, i+1)
		case sh == nil:
			return nil, fmt.Errorf(`drop %d: "shape" is %q: the level has no such shape in "art"`, i+1, d.Shape)
		case sh.Width() != pieceSize || sh.Height() != pieceSize:
			return nil, fmt.Errorf(`drop %d: "shape" %q is %dx%d: a piece is %dx%d`, i+1, d.Shape, sh.Width(), sh.Height(), pieceSize, pieceSize)
		case d.X < 0 || d.X+pieceSize > screen.Width || d.X%2 != 0:
			return nil, fmt.Errorf(`drop %d: "x" is %d: it should be even, 0-%d`, i+1, d.X, screen.Width-pieceSize)
		case d.Y < 0 || d.Y+pieceSize > screen.PlayHeight:
			return nil, fmt.Errorf(`drop %d: "y" is %d: it should be 0-%d`, i+1, d.Y, screen.PlayHeight-pieceSize)
		}
		from := d.Y
		if d.From != nil {
			from = *d.From
		}
		if from < 0 || from >= h.bottom {
			return nil, fmt.Errorf(`drop %d: "from" is %d: it should be 0-%d, above the bottom`, i+1, from, h.bottom-1)
		}
		h.drops = append(h.drops, drop{bomb: c, shape: d.Shape, x: d.X, y: d.Y, from: from})
	}
	return h, nil
}

func (h *pieces) Sprites() int { return 1 }

// Start: nothing to fall, nothing falling.
func (h *pieces) Start(World) { h.pending, h.falling, h.cool = -1, -1, 0 }

// BombTaken: the bomb's drop is the next to fall (PickDrop).
func (h *pieces) BombTaken(_ World, row, col int) {
	if i := slices.IndexFunc(h.drops, func(d drop) bool { return d.bomb == Cell{Row: row, Col: col} }); i >= 0 {
		h.pending = i
	}
}

// Frame: the cooldown counts down a frame (CooldownHandler).
func (h *pieces) Frame(World) {
	if h.cool > 0 {
		h.cool--
	}
}

// Tick: the next piece starts (StartDrop), then the falling one falls
// (FallHandler).
func (h *pieces) Tick(w World) {
	if h.pending >= 0 {
		d := h.drops[h.pending]
		h.falling, h.pending = h.pending, -1
		h.x, h.y = d.x, d.from
		w.EraseShape(d.shape, d.x, d.y)
	}
	if h.falling < 0 {
		return
	}
	if h.cool != 0 || !h.onGreen(w) {
		if h.y+pieceStep >= h.bottom {
			h.falling = -1
			return
		}
		h.y += pieceStep
		return
	}
	d := h.drops[h.falling]
	old := h.y
	h.y += pieceThrough
	w.EraseShape(d.shape, h.x, h.y)
	w.DrawShape(d.shape, h.x, old)
	w.PlaySound(pieceClunkSound)
	h.cool = pieceCooldown
}

// onGreen: whether any of the piece's pixels is on green (P2PF's PF0).
func (h *pieces) onGreen(w World) bool {
	art := pieceArt[h.x/2%2]
	for r, line := range art {
		for c := range pieceSize {
			if line[c] == '#' && w.Pixel(h.x+c, h.y+r) == 2 {
				return true
			}
		}
	}
	return false
}

func (h *pieces) sprite() screen.Sprite {
	return screen.Sprite{Y: byte(h.y - 1), X: byte(h.x), Pattern: byte(piecePattern + 4*(h.x/2%2)), Colour: h.colour}
}

func (h *pieces) Draw(s []screen.Sprite) {
	if h.falling < 0 {
		s[0] = screen.Sprite{Y: hiddenY, Pattern: piecePattern}
		return
	}
	s[0] = h.sprite()
}

func (h *pieces) Touches(x, y byte) bool {
	return h.falling >= 0 && Hits(pieceHit, x, y, h.sprite())
}
