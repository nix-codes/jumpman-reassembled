// Package game is Jumpman Junior, rewritten in Go from the annotated
// disassembly. Each function is a routine of the original, named after
// it (the original's label is given in capitals in its comment), and
// Game's fields are its RAM variables.
//
// The original is one sequential program that waits for each frame's
// interrupt in a busy loop. The port keeps that shape: the game runs on
// its own goroutine, and each wait hands control back to the Runner until
// the next frame ends (frames.go).
package game

import (
	"jumpman/internal/data"
	"jumpman/internal/input"
	"jumpman/internal/rand"
	"jumpman/internal/sound"
	"slices"

	"jumpman/internal/screen"
)

// Game is the game's state: the original's RAM variables ($7050-$73B9),
// with its names.
type Game struct {
	// Sound is the BIOS's sound driver, Input the controllers (the
	// machine's, which it sets each frame), and Rand the BIOS's random
	// number (RAND_NUM).
	Sound sound.Driver
	Input *[2]input.Controller
	Rand  rand.Rand
	// MuxSprites is the BIOS's MUX_SPRITES, which the game sets as play
	// starts. It made the BIOS keep sprite attributes in RAM, as the port
	// does anyway.
	MuxSprites bool

	// Screen is what the game shows: the video chip's tables.
	Screen screen.Screen

	// Debug turns on the debug tools (debug.go), and DebugLevel is the
	// level they start games at. Neither is in the original.
	Debug      bool
	DebugLevel byte

	Level     byte // LEVEL: 1-12
	Players   Players
	Bonus     int  // BONUS: the level's bonus (2 BCD bytes)
	BombsLeft byte // BOMBS_LEFT

	Jumpman Jumpman // the player's figure
	Bullets bullets

	// special is the state of the levels' own routines, which the
	// original keeps in SPECIAL_STATE, and specialLeft the bytes it held
	// when that state took it over (special.go).
	special     levelState
	specialLeft [specialSize]byte

	// Scratch2 is SCRATCH2, a byte several routines borrow: FindContact
	// leaves a row's Y offset in it, and DrawBCDA the number it draws.
	// It's kept because FindContact can read what an earlier frame left.
	Scratch2 byte

	// Map is the level's map (LEVEL_MAP), nil from the time a text
	// screen clears VRAM, where the original keeps it, to the next level.
	Map *tileMap

	NearTiles [6]nearTile // NEAR_TILES: the tiles around the player
	TextPos   int         // TEXT_POS: where PutText writes next

	SpriteCount int               // SPRITE_COUNT: sprites UpdateSprites sends
	SpriteOrder [16]byte          // SPRITE_ORDER: the display list
	SpriteAttrs [32]screen.Sprite // SPRITE_ATTRS: the RAM copy of the sprite table

	// spriteOwners are what's drawn into the sprite table (sprites.go).
	spriteOwners []spriteOwner

	Clock     Clock
	Flags     flags // GAME_FLAGS
	Backdrop  byte  // BACKDROP: copy of VDP register 7
	FrameFlag bool  // FRAME_FLAG bit 7: set by the frame interrupt
	VDPStatus byte  // VDP_STATUS: the VDP status read at the last frame

	HighScores [20]highScore // HIGH_SCORE_TABLE

	// Sounds is the sound table the BIOS plays (SOUND_TABLE): the game's
	// own copy of data.Sounds, in which it builds sound 32, the falling
	// whistle, as the original builds it in RAM (FALL_NOTE).
	Sounds []sound.Song

	runner *Runner
}

// Jumpman is the figure the player moves.
type Jumpman struct {
	X, Y    byte    // PLAYER_X, PLAYER_Y: its sprite position
	Contact contact // PLAYER_CONTACT: what it touches
	// NudgeSide is the byte after PLAYER_CONTACT: bit 0 is the side
	// SpriteLadders found a ladder 2 pixels off on (1 left of the
	// player, 0 right).
	NudgeSide contact
	Steps     byte // STEP_COUNT: its steps, for StepFrame
	Jump      jump
	Fall      fall
}

// jump is a jump under way.
type jump struct {
	Dir byte // JUMP_DIR: the jump's direction bits, 0 when not jumping
	Pos byte // JUMP_POS: position in JUMP_ARC
}

// fall is a fall: down a gap, or after a hit, bouncing along FALL_ARC.
type fall struct {
	Falling        bool // GAME_FLAGS bit 7: the player is falling
	SteppedOffEdge bool // GAME_FLAGS bit 6: the player stepped off an edge once
	BounceDir      byte // BOUNCE_DIR: 1 right, 2 left, 3 down, 0 between bounces
	ArcStep        byte // ARC_STEP: position in FALL_ARC
	Frame          byte // FALL_FRAME: the fall's steps, for TumbleFrame
}

// Players are the people playing, who take turns.
type Players struct {
	Count   byte // NUM_PLAYERS: 1-4
	Current byte // CUR_PLAYER: whose turn it is, 0-3
	All     [4]Player
}

// Player is one of the people playing: an entry of each of the
// original's per-player tables.
type Player struct {
	Speed    byte    // PLAYER_SPEEDS: the game speed they chose, 1-8
	Lives    byte    // PLAYER_LIVES
	Score    int     // PLAYER_SCORES (3 BCD bytes each in the original)
	Initials [3]byte // PLAYER_INITIALS: indexes into INITIAL_CHARS
}

// Cur is the player whose turn it is.
func (p *Players) Cur() *Player { return &p.All[p.Current] }

// setAll does set to each of the 4 players (whether playing or not).
func (p *Players) setAll(set func(p *Player)) {
	for i := range p.All {
		set(&p.All[i])
	}
}

// Clock counts the frames, and what's due on them.
type Clock struct {
	Frames         uint16 // FRAME_COUNT: frames since the level (or turn) started
	SpeedCountdown byte   // SPEED_COUNTDOWN: frames to the next game-speed tick
	TimerPeriod    byte   // TIMER_PERIOD: frames between the level timer's runs
	TimerCount     byte   // TIMER_COUNT: frames to its next run
	Idle           uint16 // IDLE_COUNT: frames since the last input

	// GAME_FLAGS bits 0-3, set by FrameTick for the main loop.
	FrameTicked bool // bit 0: a frame ticked (nothing reads it)
	SpeedTick   bool // bit 1: a game-speed tick is due
	BonusTick   bool // bit 2: 256 frames have passed (BonusTick)
	OddFrame    bool // bit 3: set every other frame (the fall moves on it)
}

// clearDue clears GAME_FLAGS bits 0-3.
func (c *Clock) clearDue() {
	c.FrameTicked, c.SpeedTick, c.BonusTick, c.OddFrame = false, false, false, false
}

// flags are GAME_FLAGS bits 4-5 (Clock has bits 0-3, Jumpman.Fall 6-7).
type flags struct {
	DrawLevel    bool // bit 4: the level must be drawn
	RandomLevels bool // bit 5: levels come at random (after level 12)
}

// contact is PLAYER_CONTACT: what the player touches, rebuilt each frame
// by FindContact from the colours of the tiles under the player, and
// added to by SpriteLadders.
type contact byte

const (
	touchDotted      contact = 1 << 0 // a dotted vertical line (green); underfoot, standing
	touchLadder      contact = 1 << 1 // a ladder (dark blue)
	touchWavy        contact = 1 << 2 // a wavy vertical line (dark red)
	touchBomb        contact = 1 << 3 // a bomb (red)
	atLadderColumn   contact = 1 << 4 // on, or 2 pixels off, a ladder's column
	atWavyColumn     contact = 1 << 5 // on a wavy line's column
	nearLadderColumn contact = 1 << 6 // 2 pixels off a ladder's column: nudged onto it
	standing         contact = 1 << 7 // standing on something
	nudgeLeft        contact = 1 << 0 // in NudgeSide: the ladder is to the left
	onLadder                 = touchLadder | atLadderColumn
	onWavyLine               = touchWavy | atWavyColumn
)

func (c contact) has(bits contact) bool { return c&bits == bits }

// nearTile is a NEAR_TILES entry: a tile near the player, its name table
// position (0 for none), the player's pixel offset in it, and the tile.
type nearTile struct {
	Pos    uint16
	DX, DY byte // signed in the original
	Tile   byte
}

// highScore is a HIGH_SCORE_TABLE entry. In the original: 3 letters
// (ASCII) and a 3-byte BCD score; an entry of $FFs is unused.
type highScore struct {
	Initials [3]byte
	Score    int // -1 when unused
}

// New returns the game, about to start, playing on chip and reading
// controllers.
func New(chip sound.Chip, controllers *[2]input.Controller) *Game {
	g := &Game{Input: controllers, Sounds: slices.Clone(data.Sounds[:])}
	g.Sound.PSG = chip
	return g
}

// main is the game from power on: START, which runs on into the
// selection menu and the game. Pressing * or # jumps back to PLAY_AGAIN
// or SELECTION_MENU from wherever the game is (StarHash); the original
// resets its stack and jumps there, the port unwinds to here.
func (g *Game) main() {
	entry := g.start
	for {
		entry = g.runUntilRestart(entry)
	}
}

// restart is what jump panics with to go back to an entry point.
type restart struct{ to func() }

// runUntilRestart runs f, which never returns, until it restarts the
// game, and returns where to restart.
//
// A restart that comes before the game has waited for a frame since the
// last one is the original spinning: * held in PLAY_AGAIN restarts it
// again at once, until the key is let go. The port lets a frame pass for
// each such restart, as the original's busy loop would see frames go by.
func (g *Game) runUntilRestart(f func()) (next func()) {
	defer func() {
		r := recover()
		jump, ok := r.(restart)
		if !ok {
			panic(r)
		}
		if g.runner.waits == g.runner.waitsAtRestart {
			g.runner.spin()
		}
		g.runner.waitsAtRestart = g.runner.waits
		next = jump.to
	}()
	f()
	panic("game: an entry point returned")
}

// jump abandons what the game is doing and goes on at entry, as the
// original's JPs to PLAY_AGAIN and SELECTION_MENU, which reset the
// stack, do.
func (g *Game) jump(entry func()) { panic(restart{entry}) }

// reset is the original's JP $0000, which restarts the console. The game
// does it if a bomb it collects isn't where it should be, which never
// happens.
func (g *Game) reset() {
	panic("game: jumped to $0000 (a collected bomb wasn't found)")
}
