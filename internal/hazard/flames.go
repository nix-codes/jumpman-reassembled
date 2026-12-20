package hazard

import (
	"fmt"

	"jumpman/internal/data"
	"jumpman/internal/screen"
	"jumpman/internal/soundset"
)

// Flames are the fires the player's jumps start: a flame under their
// feet as they leave the ground, which burns a hole there. Modelled on
// Jumpman's level 10, HOT FOOT (FlameHandler). Only on a level drawn in
// pixels: the hole is one of its shapes, erased from it.
//
//	{"kind": "flames", "shape": "burn", "colours": [13, 9, 10, 9, 13]}
//
// "shape" is the hole: all its pixels but the '.'s are erased, girder,
// ladder or bomb, centred under the player, from the line under their
// feet. "colours" are the flame's frames', 2-15 (JM's, as above, if left
// out).
//
// As in JM:
//   - the frame after a jump's first step (JumpCounter 2), the flame
//     starts where the player is then, with its sound, unless one is
//     still burning. It stays there;
//   - it waits for the jump's next step, then counts a frame each frame
//     (FlameTimer): a new picture every 4, the hole burnt at the third
//     (BurnPending), gone at 20;
//   - it doesn't kill, and holes stay after a death.
//
// The picture is JM's, 8 double-width pixels, 24 here: two sprites.
type flames struct {
	shape         string
	width         int // the shape's
	colours       [flameFrames]byte
	started, held bool // a jump has just started; it's on its first step
	timer         int  // frames since it started, 0 no flame (FlameTimer)
	x, y          int  // the player's, as it started
}

const (
	flamePattern = 0xA4 // 3 pictures, each its left 16 pixels and its right 8
	flameFrames  = 5
	flameStep    = 4  // frames a picture
	flameBurn    = 8  // the timer as the hole is burnt
	flameEnd     = 20 // the timer as it's gone
	flameLeft    = 7  // pixels left of the player's X (JM's 4 clocks, its X being 1 left of the port's)
	flameBelow   = 13 // lines below the Y after a jump's first step: the line under the feet before it
)

// flameArt is JM's FlameGfx, frames 1-3; 4 and 5 are 2 and 1 again.
var flameArt = [3][8]byte{
	{0x00, 0x00, 0x28, 0x18, 0x14, 0x08, 0x00, 0x00},
	{0x99, 0x08, 0x24, 0x1C, 0x1C, 0x7A, 0x10, 0x00},
	{0x08, 0x79, 0x36, 0x7C, 0x3E, 0x5C, 0x34, 0x22},
}

var flamePictures = [flameFrames]byte{0, 1, 2, 1, 0}

var flameSprites = func() map[byte]data.Sprite {
	m := map[byte]data.Sprite{}
	for i, art := range flameArt {
		var left, right data.Sprite
		for r := range left {
			line := []byte("................................")
			if r < len(art) {
				for c := range 24 {
					if art[r]&(0x80>>(c/3)) != 0 {
						line[c] = '#'
					}
				}
			}
			left[r], right[r] = string(line[:16]), string(line[16:])
		}
		m[byte(flamePattern+8*i)], m[byte(flamePattern+8*i+4)] = left, right
	}
	return m
}()

// The flame's sound: JMJ's firing; JM's set has JM's FlameSound.
var flameSound = soundset.Songs("flames/start", 22)

func init() {
	var slots []byte
	for i := range 2 * len(flameArt) {
		slots = append(slots, byte(flamePattern+4*i))
	}
	Register(Kind{Name: "flames", New: newFlames, Slots: slots,
		Sprites: flameSprites, Sounds: []soundset.Event{flameSound}})
}

func newFlames(settings []byte, level Level) (Hazard, error) {
	var s struct {
		Shape   string `json:"shape"`
		Colours []int  `json:"colours"`
	}
	if err := Decode(settings, &s); err != nil {
		return nil, err
	}
	if level.Pixels == nil {
		return nil, fmt.Errorf("flames burn holes in a level drawn in pixels: this one is a map")
	}
	if s.Shape == "" {
		return nil, fmt.Errorf(`"shape" is missing: it names the level's shape of the hole`)
	}
	sh := level.Shape(s.Shape)
	if sh == nil {
		return nil, fmt.Errorf(`"shape" is %q: the level has no such shape in "art"`, s.Shape)
	}
	h := &flames{shape: s.Shape, width: sh.Width(), colours: [flameFrames]byte{13, 9, 10, 9, 13}}
	if s.Colours != nil {
		if len(s.Colours) != flameFrames {
			return nil, fmt.Errorf(`"colours" has %d: it should have %d, one a frame`, len(s.Colours), flameFrames)
		}
		for i, c := range s.Colours {
			if c < 2 || c > 15 {
				return nil, fmt.Errorf(`"colours" has %d: they should be 2-15`, c)
			}
			h.colours[i] = byte(c)
		}
	}
	return h, nil
}

func (h *flames) Sprites() int { return 2 }

func (h *flames) Start(World) { h.started, h.held, h.timer = false, false, 0 }

// Jumped: the next frame starts a flame.
func (h *flames) Jumped(World) { h.started, h.held = true, true }

// Tick comes before the jump's step: its first is over.
func (h *flames) Tick(World) { h.held = false }

// Frame is FlameHandler.
func (h *flames) Frame(w World) {
	if h.started {
		h.started = false
		if h.timer == 0 {
			x, y := w.Player()
			h.x, h.y, h.timer = int(x), int(y), 1
			if y >= 0xE0 { // above the top
				h.y -= 256
			}
			w.PlaySound(flameSound)
			return
		}
	}
	if h.held || h.timer == 0 {
		return
	}
	switch h.timer++; h.timer {
	case flameBurn:
		// The feet are 6 pixels from X+2: centred on X+5.
		w.EraseShape(h.shape, h.x+5-(h.width+1)/2, h.y+flameBelow)
	case flameEnd:
		h.timer = 0
	}
}

func (h *flames) Draw(s []screen.Sprite) {
	for i := range 2 {
		s[i] = screen.Sprite{Y: hiddenY, Pattern: flamePattern}
		x, y := h.x-flameLeft+16*i, h.y+flameBelow
		if h.timer == 0 || x > 255 || y > screen.PlayHeight {
			continue
		}
		f := h.timer / flameStep
		s[i] = screen.Sprite{X: byte(x), Y: byte(y - 1), Pattern: flamePattern + 8*flamePictures[f] + byte(4*i), Colour: h.colours[f]}
		if x < 0 {
			s[i].X, s[i].Colour = byte(x+32), s[i].Colour|screen.EarlyClock
		}
	}
}

// Touches: JM's flame kills nobody.
func (h *flames) Touches(x, y byte) bool { return false }
