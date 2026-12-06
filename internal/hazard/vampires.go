package hazard

import (
	"fmt"

	"jumpman/internal/data"
	"jumpman/internal/screen"
	"jumpman/internal/sound"
	"jumpman/internal/soundset"
)

// Vampires hang asleep until enough bombs are taken, then fly, a step
// every 7 frames at any game speed, turning towards the player whenever
// they're level with them, and kill on touch, asleep or awake. Modelled
// on Jumpman's level 5, VAMPIRE (VampireHandler, VampireSetup,
// WakeVampires).
//
//	{"kind": "vampires", "colour": 14, "vampires": [
//	  {"x": 111, "y": 9, "wake": 3}, {"x": 123, "y": 7, "wake": 6}
//	]}
//
// x and y are where a vampire hangs, as a sprite position (x 0-255, y
// 0-160); wake is how many bombs taken wake it (1-255). colour is 2-15
// (14, grey, if left out), for all of them.
//
// A step is JM's 2 colour clocks across, 3 pixels at the faithful
// levels' scale, or 2 lines up or down. Before each step an awake vampire
// looks at the player: within 1 pixel of their X (JM: the same X, both
// even there; a vampire's 3-pixel steps pass a player once only so), it
// stops moving across and flies at them, up or down; otherwise at the
// same Y, it stops moving up and down and flies at them, left or right;
// either way with a squeak. Otherwise it keeps its course. Each starts
// flying down. One that would go below Y 161 (JM's $C2), or above Y -33
// (JM's 0) flying up, starts again from Y -33, flying down; across, it
// wraps over JM's whole 256 clocks (X -63 to 320), off the screen past
// the edges, as JM's do.
//
// They pause while the player dies and keep their places after, as JM's
// (no Restarter). The state is JM's: per vampire its position, step,
// frame and whether it's awake, a frame counter and the bombs taken.
type vampires struct {
	v      []vampire
	colour byte
	frames byte // frames counted to vampireEvery (FrameDivider)
	taken  byte // bombs taken
}

type vampire struct {
	// Its settings.
	startX, startY int
	wake           byte

	// Its state, set by Start.
	x, y   int // its sprite position: off the screen beyond 0-255 across, above it below 0
	dx, dy int
	frame  byte // 1 asleep, 2-7 flying
	awake  bool
}

const (
	maxVampires    = 4
	vampirePattern = 0xA4 // frame 1; frame n is vampirePattern + 4(n-1)
	vampireEvery   = 7    // frames between steps
	vampireDX      = 3    // JM's 2 clocks, times 1.5
	vampireDY      = 2
	vampireColour  = 14
	vampireTop     = -33 // JM's Y 0
	vampireBottom  = 161 // JM's $C2: a vampire reaching it starts again at the top
	vampireLeft    = -63 // JM's X 0
	vampireWidth   = 384 // JM's 256 clocks
	vampireLines   = 8   // its frames' height
	vampireFlying  = 2   // the first flying frame
	vampireFrames  = 7   // and the last
)

// vampireArt is JM's VampireGfx: frame 1 asleep (hanging), 2-7 flapping,
// 8x8 each.
var vampireArt = [vampireFrames][vampireLines]byte{
	{0x24, 0x18, 0x18, 0x3C, 0x7E, 0x18, 0x18, 0x00},
	{0x81, 0x42, 0x42, 0x3C, 0x18, 0x00, 0x00, 0x00},
	{0x00, 0x00, 0x81, 0x7E, 0x18, 0x00, 0x00, 0x00},
	{0x00, 0x00, 0x00, 0x7E, 0x99, 0x00, 0x00, 0x00},
	{0x00, 0x00, 0x00, 0x3C, 0x5A, 0x42, 0x81, 0x00},
	{0x00, 0x00, 0x00, 0x5A, 0xBD, 0x00, 0x00, 0x00},
	{0x00, 0x00, 0x81, 0xDB, 0x3C, 0x00, 0x00, 0x00},
}

// vampireSprites: vampireArt one column in from the left, as the player
// and the robots are drawn, in slots $A4-$BC.
var vampireSprites = func() map[byte]data.Sprite {
	m := map[byte]data.Sprite{}
	for f, art := range vampireArt {
		var s data.Sprite
		for r := range s {
			line := []byte("................")
			if r < vampireLines {
				for c := range 8 {
					if art[r]&(0x80>>c) != 0 {
						line[1+c] = '#'
					}
				}
			}
			s[r] = string(line)
		}
		m[byte(vampirePattern+4*f)] = s
	}
	return m
}()

// The squeak: JM's TurnSoundData (pure tone, volume 6: notes $05, $0F,
// $0A, a frame each), as JM's set converts it (l05-turn), in area 5, the
// hazards' (with the bullets', which level 5 has none of).
var vampireTurnSound = soundset.Songs("vampires/turn", AddSound(sound.Song{Area: 5, Notes: []sound.Note{
	{Kind: sound.Plain, Channel: 1, Tone: 0x4015, Length: 1},
	{Kind: sound.Plain, Channel: 1, Tone: 0x4038, Length: 1},
	{Kind: sound.Plain, Channel: 1, Tone: 0x4027, Length: 1},
	{Kind: sound.End, Channel: 1},
}}))

func init() {
	var slots []byte
	for f := range vampireFrames {
		slots = append(slots, byte(vampirePattern+4*f))
	}
	Register(Kind{Name: "vampires", New: newVampires, Slots: slots, Sprites: vampireSprites,
		Sounds: []soundset.Event{vampireTurnSound}})
}

func newVampires(settings []byte, _ Level) (Hazard, error) {
	var s struct {
		Colour   *int `json:"colour"`
		Vampires []struct {
			X    int `json:"x"`
			Y    int `json:"y"`
			Wake int `json:"wake"`
		} `json:"vampires"`
	}
	if err := Decode(settings, &s); err != nil {
		return nil, err
	}
	h := &vampires{colour: vampireColour}
	if s.Colour != nil {
		if *s.Colour < 2 || *s.Colour > 15 {
			return nil, fmt.Errorf(`"colour" is %d: it should be 2-15`, *s.Colour)
		}
		h.colour = byte(*s.Colour)
	}
	if len(s.Vampires) == 0 || len(s.Vampires) > maxVampires {
		return nil, fmt.Errorf(`"vampires" has %d: there should be 1-%d`, len(s.Vampires), maxVampires)
	}
	for i, sv := range s.Vampires {
		if sv.X < 0 || sv.X > 255 || sv.Y < 0 || sv.Y >= vampireBottom {
			return nil, fmt.Errorf("vampire %d: it hangs at x %d, y %d: x should be 0-255 and y 0-%d", i+1, sv.X, sv.Y, vampireBottom-1)
		}
		if sv.Wake < 1 || sv.Wake > 255 {
			return nil, fmt.Errorf(`vampire %d: "wake" is %d: it should be 1-255 bombs`, i+1, sv.Wake)
		}
		h.v = append(h.v, vampire{startX: sv.X, startY: sv.Y, wake: byte(sv.Wake)})
	}
	return h, nil
}

func (h *vampires) Sprites() int { return len(h.v) }

// Start: all asleep where they hang, each to fly down (VampireSetup).
func (h *vampires) Start(World) {
	for i := range h.v {
		v := &h.v[i]
		v.x, v.y, v.dx, v.dy = v.startX, v.startY, 0, vampireDY
		v.frame, v.awake = 1, false
	}
	h.frames, h.taken = 0, 0
}

// BombTaken: the vampires this many bombs wake, wake (WakeVampires).
func (h *vampires) BombTaken(World, int, int) {
	h.taken++
	for i := range h.v {
		if h.v[i].wake == h.taken {
			h.v[i].awake = true
		}
	}
}

func (h *vampires) Tick(World) {}

// Frame: every 7th frame, each awake vampire flaps and takes a step
// (VampireHandler).
func (h *vampires) Frame(w World) {
	if h.frames++; h.frames != vampireEvery {
		return
	}
	h.frames = 0
	px, py := w.Player()
	for i := range h.v {
		if v := &h.v[i]; v.awake {
			v.step(w, int(px), int(py))
		}
	}
}

func (v *vampire) step(w World, px, py int) {
	if v.frame++; v.frame > vampireFrames {
		v.frame = vampireFlying
	}
	switch {
	case px-v.x >= -1 && px-v.x <= 1:
		v.dx, v.dy = 0, vampireDY
		if py < v.y {
			v.dy = -vampireDY
		}
		w.PlaySound(vampireTurnSound)
	case py == v.y:
		v.dx, v.dy = vampireDX, 0
		if px < v.x {
			v.dx = -vampireDX
		}
		w.PlaySound(vampireTurnSound)
	}
	v.x += v.dx
	if v.x < vampireLeft {
		v.x += vampireWidth
	} else if v.x >= vampireLeft+vampireWidth {
		v.x -= vampireWidth
	}
	if y := v.y + v.dy; y >= vampireTop && y < vampireBottom {
		v.y = y
	} else {
		v.y, v.dy = vampireTop, vampireDY
	}
}

// Draw: one past the left edge by up to 32 pixels has the early clock
// bit; one further off is parked. Ys below 0 are above the screen (as
// bytes, 223-255: never 208).
func (h *vampires) Draw(s []screen.Sprite) {
	for i, v := range h.v {
		sp := screen.Sprite{Y: byte(v.y), X: byte(v.x), Pattern: byte(vampirePattern + 4*(int(v.frame)-1)), Colour: h.colour}
		switch {
		case v.x < -32 || v.x > 255:
			sp.Y = hiddenY
		case v.x < 0:
			sp.X, sp.Colour = byte(v.x+32), h.colour|screen.EarlyClock
		}
		s[i] = sp
	}
}

// Touches: a pixel of a vampire's frame on the player's figure (its
// sprite's columns 1-7, lines 0-9), as JM's collision registers see it.
func (h *vampires) Touches(x, y byte) bool {
	for _, v := range h.v {
		if v.touches(int(x), int(y)) {
			return true
		}
	}
	return false
}

func (v *vampire) touches(px, py int) bool {
	art := vampireArt[v.frame-1]
	for r, bits := range art {
		ly := v.y + r - py
		if ly < 0 || ly > 9 {
			continue
		}
		for c := range 8 {
			if lx := v.x + 1 + c - px; bits&(0x80>>c) != 0 && lx >= 1 && lx <= 7 {
				return true
			}
		}
	}
	return false
}
