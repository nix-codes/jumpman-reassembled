package hazard

import (
	"fmt"

	"jumpman/internal/data"
	"jumpman/internal/screen"
	"jumpman/internal/sound"
	"jumpman/internal/soundset"
)

// Bombs fall from the top of the screen at random places, straight
// through girders and ladders, and explode at the bottom. A bomb or its
// explosion kills on touch. Modelled on Jumpman's level 3, BOMBS AWAY
// (DropBombs, ExplodeBombs).
//
//	{"kind": "bombs", "count": 2, "from": 9, "to": 235, "bottom": 163}
//
// count is how many can fall at once, 1-4 (2 if left out). A bomb starts
// at an X from from to to (sprite positions; 9-235 if left out, JM's
// range on a level 1.5 times as wide), and explodes at Y bottom (163 if
// left out), having fallen 195 lines from above the screen, 3 a tick, as
// JM's do.
//
// On each tick, one time in eight, a random one of 8 is picked, and if
// it's a bomb that isn't falling or exploding, it starts: so each starts
// with a chance of 1 in 64 on each tick, as JM's two do (its 8 picks
// include its 3 other sprites). A falling bomb spins and whistles, lower
// as it falls. Reaching the bottom it explodes, a frame of the explosion
// every 2 frames of play (whatever the game's speed), and is then free
// again. As in JM, the bombs don't start again when the player loses a
// life: they go on from where they were.
//
// JM's explosion is drawn double width, 16 of JM's pixels; here it's 16
// pixels, a sprite's width (JM's would be 24), so the bombs and the
// player stay within 4 sprites on a line.
//
// The state is JM's: per bomb a state byte, X and Y, and one spin
// counter and frame count for all.
type bombs struct {
	from, to, bottom byte
	b                []bomb
	spin             byte // the falling frame - 1, 0-3, stepped each tick (BombSpin)
	half             bool // explosions step on every other frame (HalfFrame)
}

type bomb struct {
	state byte // bombFree, bombFalling, or 5-9 exploding (the frame shown next), 10 done
	x, y  byte
	frame byte // the frame drawn: 1-4 falling, 5-9 the explosion
}

const (
	maxBombs     = 4
	bombFree     = 0
	bombFalling  = 1
	bombExplodes = 5  // the first explosion frame
	bombDone     = 10 // after the last
	bombDrop     = 3  // lines a tick
	bombFall     = 195
	bombPattern  = 0xBC // falling frame 1; frame n is bombPattern + 4(n-1)
	bombColour   = 13   // JM's $6A, magenta
)

// bombBlast: the explosion's colours, by frame 5-9 (JM's ExplodeColors
// $54, $1A, $0F, $28, $54).
var bombBlast = [5]byte{13, 11, 15, 9, 13}

// bombHitboxes: where each frame's pixels are, as a hitbox for Hits with
// the sprite at (x, y+top). The player's pixels are columns 1-7 and
// lines 0-9 of their position. Falling, the bomb's are columns 1-6,
// lines 0-7. The explosions, drawn 4 pixels left, are columns l-r,
// lines top-7: Right is r, Left 8 - l, Below 8 - top, Above 10.
var bombHitboxes = [10]struct {
	top byte
	box data.Hitbox
}{
	1: {0, data.Hitbox{Below: 8, Above: 10, Right: 6, Left: 7}},
	2: {0, data.Hitbox{Below: 8, Above: 10, Right: 6, Left: 7}},
	3: {0, data.Hitbox{Below: 8, Above: 10, Right: 6, Left: 7}},
	4: {0, data.Hitbox{Below: 8, Above: 10, Right: 6, Left: 7}},
	5: {5, data.Hitbox{Below: 3, Above: 10, Right: 11, Left: 4}},
	6: {3, data.Hitbox{Below: 5, Above: 10, Right: 13, Left: 6}},
	7: {0, data.Hitbox{Below: 8, Above: 10, Right: 15, Left: 8}},
	8: {2, data.Hitbox{Below: 6, Above: 10, Right: 15, Left: 8}},
	9: {3, data.Hitbox{Below: 5, Above: 10, Right: 13, Left: 6}},
}

// The whistle: JM's falls with the bomb, its pitch the bomb's height
// (AUDF3 = Y, 4-196, pure tone, volume 2), set on each tick for the last
// bomb moved, until no bomb is falling or exploding. Here it's a sound
// made by code (soundset.Held) at the same pitch, its tone set on each
// tick. The explosion: JM's ExplodeSoundData, noise fading and falling
// in 5 steps of 3 frames.
var (
	soundBombWhistle = AddSound(soundset.Held(6, 3, 0))
	soundBombExplode = AddSound(sound.Song{Area: 5, Notes: []sound.Note{
		{Kind: sound.Plain, Channel: 0, Tone: 0x1400, Length: 3},
		{Kind: sound.Plain, Channel: 0, Tone: 0x3500, Length: 3},
		{Kind: sound.Plain, Channel: 0, Tone: 0x6500, Length: 3},
		{Kind: sound.Plain, Channel: 0, Tone: 0x9600, Length: 3},
		{Kind: sound.Plain, Channel: 0, Tone: 0xD600, Length: 3},
		{Kind: sound.End, Channel: 0},
	}})
)

// The whistle, played with how far the bomb has fallen (3-195, JM's Y
// - 1), the whistle falling quiet, and the explosion, as events.
var (
	bombWhistleSound = soundset.Event{Name: "bombs/whistle", Uses: []int{soundBombWhistle}, JMJ: func(c soundset.Context) {
		soundset.Hold(c.Song(soundBombWhistle), soundset.PokeyTone(c.Height+1, 2))
		c.Play(soundBombWhistle)
	}}
	bombQuietSound = soundset.Event{Name: "bombs/quiet", Uses: []int{soundBombWhistle}, JMJ: func(c soundset.Context) {
		soundset.Release(c.Song(soundBombWhistle))
	}}
	bombExplodeSound = soundset.Songs("bombs/explode", soundBombExplode)
)

func init() {
	slots := make([]byte, 0, len(bombSprites))
	for slot := byte(bombPattern); slot < bombPattern+4*9; slot += 4 {
		slots = append(slots, slot)
	}
	Register(Kind{Name: "bombs", New: newBombs, Slots: slots, Sprites: bombSprites,
		Sounds: []soundset.Event{bombWhistleSound, bombQuietSound, bombExplodeSound}})
}

func newBombs(settings []byte, _ Level) (Hazard, error) {
	var s struct {
		Count  *int `json:"count"`
		From   *int `json:"from"`
		To     *int `json:"to"`
		Bottom *int `json:"bottom"`
	}
	if err := Decode(settings, &s); err != nil {
		return nil, err
	}
	get := func(p *int, def int) int {
		if p == nil {
			return def
		}
		return *p
	}
	n, from, to, bottom := get(s.Count, 2), get(s.From, 9), get(s.To, 235), get(s.Bottom, 163)
	switch {
	case n < 1 || n > maxBombs:
		return nil, fmt.Errorf(`"count" is %d: it should be 1-%d`, n, maxBombs)
	case from < 0 || from > 247:
		return nil, fmt.Errorf(`"from" is %d: it should be 0-247`, from)
	case to < from || to > 247:
		return nil, fmt.Errorf(`"to" is %d: it should be %d-247, from "from" to the screen's edge`, to, from)
	case bottom < 0 || bottom > 183:
		return nil, fmt.Errorf(`"bottom" is %d: it should be 0-183, on the screen`, bottom)
	}
	return &bombs{from: byte(from), to: byte(to), bottom: byte(bottom), b: make([]bomb, n)}, nil
}

func (bs *bombs) Sprites() int { return len(bs.b) }

// Start: none falling.
func (bs *bombs) Start(World) {
	for i := range bs.b {
		bs.b[i] = bomb{}
	}
	bs.spin, bs.half = 0, false
}

// Tick: one time in eight a bomb may start, then the falling ones move
// down, and one at the bottom explodes (DropBombs).
func (bs *bombs) Tick(w World) {
	if w.Random()&7 == 0 {
		if i := int(w.Random() & 7); i < len(bs.b) && bs.b[i].state == bombFree {
			x := w.Random()
			for x < bs.from || x > bs.to {
				x = w.Random()
			}
			bs.b[i] = bomb{state: bombFalling, x: x, y: bs.bottom - bombFall, frame: 1}
		}
	}
	bs.spin = (bs.spin + 1) & 3
	whistle := -1
	for i := range bs.b {
		b := &bs.b[i]
		if b.state != bombFalling {
			continue
		}
		if b.y-(bs.bottom-bombFall) >= bombFall-bombDrop+1 {
			b.state = bombExplodes
			continue
		}
		b.y += bombDrop
		b.frame = bs.spin + 1
		whistle = int(b.y - (bs.bottom - bombFall)) // the last moved, as JM's AUDF3
	}
	switch {
	case whistle >= 0:
		w.PlaySoundAt(bombWhistleSound, byte(whistle))
	case !bs.busy():
		w.PlaySound(bombQuietSound)
	}
}

// busy reports whether a bomb is falling or exploding.
func (bs *bombs) busy() bool {
	for _, b := range bs.b {
		if b.state != bombFree {
			return true
		}
	}
	return false
}

// Quiet: the whistle stops as the player dies (JM's, as PlayerState
// is 2).
func (bs *bombs) Quiet(w World) { w.PlaySound(bombQuietSound) }

// Frame: every other frame, each exploding bomb shows its next frame,
// the first moved 4 left and with the bang; after the last it's free
// (ExplodeBombs).
func (bs *bombs) Frame(w World) {
	bs.half = !bs.half
	if bs.half {
		return
	}
	for i := range bs.b {
		b := &bs.b[i]
		switch {
		case b.state == bombDone:
			*b = bomb{}
		case b.state >= bombExplodes:
			if b.state == bombExplodes {
				b.x -= 4
				w.PlaySound(bombExplodeSound)
			}
			b.frame = b.state
			b.state++
		}
	}
}

func (bs *bombs) Draw(s []screen.Sprite) {
	for i, b := range bs.b {
		if b.state == bombFree {
			s[i] = screen.Sprite{Y: hiddenY, Pattern: bombPattern}
			continue
		}
		y := b.y
		if y == 208 { // never: it would end the sprite list
			y++
		}
		colour := byte(bombColour)
		if b.frame >= bombExplodes {
			colour = bombBlast[b.frame-bombExplodes]
		}
		s[i] = screen.Sprite{Y: y, X: b.x, Pattern: bombPattern + 4*(b.frame-1), Colour: colour}
	}
}

func (bs *bombs) Touches(x, y byte) bool {
	for _, b := range bs.b {
		if b.state == bombFree {
			continue
		}
		h := bombHitboxes[b.frame]
		if Hits(h.box, x, y, screen.Sprite{Y: b.y + h.top, X: b.x}) {
			return true
		}
	}
	return false
}

// bombSprites are JM's bomb (BombGfx): 4 falling frames of 8x8, and 5
// explosion frames drawn double width, 16x8, in slots $BC-$DC.
var bombSprites = map[byte]data.Sprite{
	0xBC: { // falling 1
		".##..##.........",
		"..####..........",
		"...##...........",
		"...##...........",
		"..####..........",
		"..#.##..........",
		"..####..........",
		"...##...........",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
	},
	0xC0: { // falling 2
		"..##.#..........",
		"..####..........",
		"...##...........",
		"...##...........",
		"..####..........",
		"..##.#..........",
		"..####..........",
		"...##...........",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
	},
	0xC4: { // falling 3
		"...##...........",
		"...##...........",
		"...##...........",
		"...##...........",
		"..####..........",
		"..####..........",
		"..####..........",
		"...##...........",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
	},
	0xC8: { // falling 4
		"..#.##..........",
		"..####..........",
		"...##...........",
		"...##...........",
		"..####..........",
		"..####..........",
		"..####..........",
		"...##...........",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
	},
	0xCC: { // explosion 1
		"................",
		"................",
		"................",
		"................",
		"................",
		"....##....##....",
		"......####......",
		"......####......",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
	},
	0xD0: { // explosion 2
		"................",
		"................",
		"................",
		"....##....##....",
		"....########....",
		"......####......",
		"..############..",
		"......####......",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
	},
	0xD4: { // explosion 3
		"......##........",
		"..##....##..##..",
		"..##..##....##..",
		"..##..####..##..",
		"....##..####....",
		"##..########..##",
		"..############..",
		"......####......",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
	},
	0xD8: { // explosion 4
		"................",
		"................",
		"........##......",
		"..##..##....##..",
		"....########....",
		"##....####....##",
		"..############..",
		"......####......",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
	},
	0xDC: { // explosion 5
		"................",
		"................",
		"................",
		"........##......",
		"......##........",
		"..##....##..##..",
		"....########....",
		"......####......",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
	},
}
