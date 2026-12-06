package hazard

import (
	"fmt"

	"jumpman/internal/data"
	"jumpman/internal/input"
	"jumpman/internal/screen"
	"jumpman/internal/soundset"
)

// Blocks fly as the game's bullets do, but don't kill: one that touches
// the player bumps them into a jump, up, right or left at random. They
// flash. Modelled on Jumpman's level 4, JUMPING BLOCKS, whose blocks are
// its 4 bullets, drawn 4 lines tall and double width (LevelInit), and
// whose BlockBump holds the trigger and pushes the stick for the player
// while one touches them.
//
//	{"kind": "blocks", "count": 4}
//
// count is how many, 1-4 (4 if left out). Each creeps in from a random
// place just off the top, the left or the right edge, 1 pixel a tick in
// a random direction, until it's level with the player, across or up
// and down; then it fires at them, 3 pixels a tick, and once off the
// screen it starts again: the bullets' rules (MOVE_BULLETS, NEW_BULLET),
// as JM's bullets also fly. As the bullets, they're parked as the player
// appears, and start again on the next tick.
//
// A block is a square of 4 by 4 pixels (JM's is 4 colour clocks by 4
// lines, drawn here a pixel each, as the robots and falling bombs are),
// where the bullet's 2 by 2 is, so that it fires from the same places.
// All the blocks take the next of JM's 8 cycling colours (CycleColors,
// in the chip's nearest) every 8 frames, as JM's take CycleColor.
//
// The bump: while a block touches the player, the joystick is the
// blocks', with fire held: up for 2 of JM's 4 random values, right for
// one and left for one (RANDOM AND 3: 0 and 3 up). So a player standing,
// climbing or on a line jumps; one jumping or falling goes on, and is
// bumped again if a block is still on them as they land.
type blocks struct {
	b      []block
	frames byte // frames counted, for the colour (CycleMask's 7)
	colour byte // index in blockColours (CycleIndex)
}

// block is JMJ's bullet's state: its sprite's position, direction, and
// whether it has fired.
type block struct {
	x, y     byte
	dir      byte // blockUp, blockRight, blockDown or blockLeft
	fired    bool
	fromLeft bool // drawn 32 pixels left (the early clock bit), coming in from the left
}

const (
	maxBlocks    = 4
	blockPattern = 0xA4
	blockCreep   = 1 // pixels a tick, creeping in
	blockFire    = 3 // and fired

	blockUp    = 0
	blockRight = 1
	blockDown  = 2
	blockLeft  = 3
)

// blockColours are JM's CycleColors ($54, $94, $0F, $66, $18, $07, $F6,
// and $AD, the opcode after the table) in the chip's: magenta, light
// blue, white, dark blue, dark yellow, grey, medium red, cyan.
var blockColours = [8]byte{13, 5, 15, 4, 10, 14, 8, 7}

// blockHitbox: where a block's pixels touch the player's, for Hits. The
// block's are columns 3-6 and lines 3-6 of its pattern, the player's
// columns 1-7 and lines 0-9 (JM counts only the body, player 0, but the
// JMJ figure is the height of JM's body alone).
var blockHitbox = data.Hitbox{Below: 7, Above: 7, Right: 6, Left: 5}

// blockFireSound: a block fires, as the bullets do.
var blockFireSound = soundset.Songs("blocks/fire", 22, 23)

var blockSprites = map[byte]data.Sprite{
	blockPattern: {
		"................",
		"................",
		"................",
		"...####.........",
		"...####.........",
		"...####.........",
		"...####.........",
		"................",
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

func init() {
	Register(Kind{Name: "blocks", New: newBlocks, Slots: []byte{blockPattern}, Sprites: blockSprites,
		Sounds: []soundset.Event{blockFireSound}})
}

func newBlocks(settings []byte, _ Level) (Hazard, error) {
	var s struct {
		Count *int `json:"count"`
	}
	if err := Decode(settings, &s); err != nil {
		return nil, err
	}
	n := maxBlocks
	if s.Count != nil {
		n = *s.Count
	}
	if n < 1 || n > maxBlocks {
		return nil, fmt.Errorf(`"count" is %d: it should be 1-%d`, n, maxBlocks)
	}
	return &blocks{b: make([]block, n)}, nil
}

func (bs *blocks) Sprites() int { return len(bs.b) }

// Start: the blocks parked, to start on the first tick; the first colour.
func (bs *blocks) Start(w World) {
	bs.Restart(w)
	bs.frames, bs.colour = 0, 0
}

// Restart: parked as the player appears (HIDE_OBJECTS).
func (bs *blocks) Restart(World) {
	for i := range bs.b {
		bs.b[i] = block{y: hiddenY}
	}
}

// Frame: every 8 frames, the next colour.
func (bs *blocks) Frame(World) {
	bs.frames++
	if bs.frames&7 == 0 {
		bs.colour = (bs.colour + 1) & 7
	}
}

// Tick: each block moves, and one parked or gone starts again
// (MOVE_BULLETS).
func (bs *blocks) Tick(w World) {
	for i := range bs.b {
		b := &bs.b[i]
		if b.y == hiddenY || b.move(w) {
			b.start(w)
		}
	}
}

// move moves a block, firing it if it's level with the player. It
// returns true when it has left the screen.
func (b *block) move(w World) (gone bool) {
	speed := byte(blockFire)
	if !b.fired {
		px, py := w.Player()
		switch {
		case py == b.y:
			b.dir = blockRight
			if b.cmpX(px) < 0 {
				b.dir = blockLeft
			}
			b.fired = true
			w.PlaySound(blockFireSound)
		case b.cmpX(px) == 0:
			b.dir = blockUp
			if py+0x10 >= b.y+0x10 {
				b.dir = blockDown
			}
			b.fired = true
			w.PlaySound(blockFireSound)
		default:
			speed = blockCreep
		}
	}
	switch b.dir {
	case blockUp:
		return b.moveY(-speed)
	case blockRight:
		return b.moveX(speed)
	case blockDown:
		return b.moveY(speed)
	default:
		return b.moveX(-speed)
	}
}

// cmpX compares the player's X with the block's, allowing for its early
// clock bit (CMP_PLAYER_X): -1 if the player is to the left, 0 in line,
// 1 to the right.
func (b *block) cmpX(x byte) int {
	if b.fromLeft && x&0x80 == 0 {
		x += 0x20
	}
	switch {
	case x < b.x:
		return -1
	case x == b.x:
		return 0
	}
	return 1
}

func (b *block) moveX(d byte) (gone bool) {
	if b.fromLeft && b.x >= 0x20 {
		b.x -= 0x20
		b.fromLeft = false
	}
	return crossesEdge(&b.x, d)
}

// moveY: below the play area (Y $A8-$F7), it's gone.
func (b *block) moveY(d byte) (gone bool) {
	crossesEdge(&b.y, d)
	return b.y >= 0xA8 && b.y < 0xF8
}

// crossesEdge adds d to c, and reports whether that took it across the
// screen's edge (MOVE_COORD).
func crossesEdge(c *byte, d byte) bool {
	old := *c
	*c += d
	if *c&0x80 != 0 {
		return old&0x80 == 0 && *c >= 0xC0
	}
	return old&0x80 != 0 && *c < 0x40
}

// start puts a block back, creeping in a random direction from a random
// place just off the top, the right edge or the left edge (NEW_BULLET).
func (b *block) start(w World) {
	b.dir, b.fired, b.fromLeft = w.Random()&3, false, false
	var edge byte
	for edge == 0 {
		edge = w.Random() & 3
	}
	switch edge {
	case 3: // the top
		b.y = 0xF8
		x := w.Random()
		for x >= 0xF7 {
			x = w.Random()
		}
		b.x = x
		return
	case 1: // the right
		b.x = 0xFE
	default: // the left: X -8
		b.x = 0x18
		b.fromLeft = true
	}
	y := w.Random()
	for y >= 0x9F {
		y = w.Random()
	}
	b.y = y
}

func (bs *blocks) Draw(s []screen.Sprite) {
	for i, b := range bs.b {
		y := b.y
		if y == 208 { // never: it would end the sprite list
			y++
		}
		colour := blockColours[bs.colour]
		if b.fromLeft {
			colour |= screen.EarlyClock
		}
		s[i] = screen.Sprite{Y: y, X: b.x, Pattern: blockPattern, Colour: colour}
	}
}

// Touches: blocks never kill.
func (bs *blocks) Touches(x, y byte) bool { return false }

// Push: while a block touches the player, fire and a random direction
// (BlockBump).
func (bs *blocks) Push(w World) byte {
	if !bs.touching(w.Player()) {
		return 0
	}
	switch w.Random() & 3 {
	case 1:
		return input.StickRight
	case 2:
		return input.StickLeft
	}
	return input.StickUp
}

func (bs *blocks) touching(x, y byte) bool {
	for _, b := range bs.b {
		s := screen.Sprite{Y: b.y, X: b.x}
		if b.fromLeft {
			s.Colour = screen.EarlyClock
		}
		if Hits(blockHitbox, x, y, s) {
			return true
		}
	}
	return false
}
