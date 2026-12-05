package hazard

import (
	"jumpman/internal/data"
	"jumpman/internal/screen"
	"jumpman/internal/soundset"
)

// Hatchlings: each bomb taken leaves a hatch where it was, and after 4
// steps of 15 frames a chaser comes out of it, which creeps towards the
// player 1 pixel a tick on each axis, and kills on touch. A new bomb
// taken starts a new hatch and takes the old chaser away; a death takes
// both. Modelled on level 11, HATCHLINGS.
//
//	{"kind": "hatchlings"}
type hatchlings struct {
	hatch, chaser point
	phase         byte // hatchStopped, hatchHatching, or once the chaser is out hatchSteps
	frame         byte // the hatch's or the chaser's animation step: 0, 4, 8, 12
	hatchPattern  byte
	chaserPattern byte
	clock         byte // frames to the next step
}

const (
	hatchStopped   = 0xFF
	hatchHatching  = 0
	hatchSteps     = 0x0C // the step at which the chaser comes out
	hatchPattern0  = 0xCC // the hatch's 4 frames: $CC, $D0, $D4, $D8
	chaserPattern0 = 0xDC // and the chaser's: $DC, $E0, $E4, $E8
	hatchColour    = 0x05 // light blue
	chaserColour   = 0x0F // white
	hatchFrames    = 15   // frames between steps
	beforeFirst    = 0xFC // the step before the first, 0
)

// chaserSound is the chaser's, each step (level 11's).
var chaserSound = soundset.Songs("hatchlings/chaser", 37)

// chaserHitbox is level 11's (L11_HAZARDS).
var chaserHitbox = data.Hitbox{Below: 8, Above: 8, Right: 6, Left: 6}

func init() {
	Register(Kind{Name: "hatchlings", Sounds: []soundset.Event{chaserSound}, Slots: []byte{0xCC, 0xD0, 0xD4, 0xD8, 0xDC, 0xE0, 0xE4, 0xE8}, New: func(settings []byte, _ Level) (Hazard, error) {
		if err := Decode(settings, &struct{}{}); err != nil {
			return nil, err
		}
		return &hatchlings{}, nil
	}})
}

func (h *hatchlings) Sprites() int { return 2 }

// Start: hatch and chaser hidden and stopped (L11_INIT).
func (h *hatchlings) Start(w World) { h.Restart(w) }

// Restart: after a death, the same (L11_INIT).
func (h *hatchlings) Restart(World) {
	h.hatch.Y, h.chaser.Y = hiddenY, hiddenY
	h.phase = hatchStopped
}

// BombTaken: a hatch where the bomb was, the chaser hidden, and a step
// every 15 frames from now (L11_HATCH_AT_BOMB).
func (h *hatchlings) BombTaken(w World, row, col int) {
	x, y := byte(col*8), byte(row*8-1) // the bomb's tile, as a sprite position
	h.hatch = point{X: int(x - 1), Y: int(y - 2)}
	h.hatchPattern = hatchPattern0
	h.chaser.Y = hiddenY
	h.chaserPattern = chaserPattern0
	h.frame, h.phase = beforeFirst, hatchHatching
	h.clock = hatchFrames
}

// next steps the animation: 0, 4, 8, 12, 0...
func (h *hatchlings) next() byte {
	h.frame += 4
	if h.frame >= 0x10 {
		h.frame = 0
	}
	return h.frame
}

// Frame: every 15 frames a step: the hatch's next frame, and on its last
// the chaser comes out where it is; once out, the chaser's next frame,
// with a sound (L11_HATCH).
func (h *hatchlings) Frame(w World) {
	if h.clock--; h.clock != 0 {
		return
	}
	h.clock = hatchFrames
	switch {
	case h.phase&0x80 != 0: // stopped
	case h.phase == hatchHatching:
		step := h.next()
		if step == hatchSteps {
			h.phase = step
			h.chaser = h.hatch
		}
		h.hatchPattern = hatchPattern0 + step
	default:
		h.chaserPattern = chaserPattern0 + h.next()
		w.PlaySound(chaserSound)
	}
}

// Tick: once out, the chaser moves 1 pixel towards the player on each
// axis (L11_CHASE).
func (h *hatchlings) Tick(w World) {
	if (h.phase-1)&0x80 != 0 { // stopped or hatching
		return
	}
	x, y := w.Player()
	h.chaser.Y = towards(h.chaser.Y, int(y))
	h.chaser.X = towards(h.chaser.X, int(x))
}

// towards: v a step closer to target.
func towards(v, target int) int {
	switch {
	case target < v:
		return v - 1
	case target > v:
		return v + 1
	}
	return v
}

func (h *hatchlings) Draw(s []screen.Sprite) {
	s[0] = screen.Sprite{Y: byte(h.hatch.Y), X: byte(h.hatch.X), Pattern: h.hatchPattern, Colour: hatchColour}
	s[1] = screen.Sprite{Y: byte(h.chaser.Y), X: byte(h.chaser.X), Pattern: h.chaserPattern, Colour: chaserColour}
}

// Touches: the chaser kills; the hatch doesn't.
func (h *hatchlings) Touches(x, y byte) bool {
	return Hits(chaserHitbox, x, y, screen.Sprite{Y: byte(h.chaser.Y), X: byte(h.chaser.X)})
}
