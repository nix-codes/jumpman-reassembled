// Package game is Jumpman Junior, rewritten in Go from the annotated
// disassembly of the ColecoVision original. Most functions are a routine
// of the original, named after it (its label is given in capitals in the
// comment), and keep its behaviour exactly, quirks that affect play
// included. The state is the original's, in Go types: the players, the
// level and its routines' state, the figure, the bullets, the clock.
//
// The original is one sequential program that waits for each frame's
// interrupt in a busy loop. The port keeps that shape: the game runs on
// its own goroutine, and each wait hands control back to the Runner until
// the next frame ends (frames.go).
//
// The tests run the original on an emulator and compare it with the port
// at every frame wait (compare_test.go). They see the port only through
// projection_test.go, which rebuilds the original's RAM, video memory and
// sound chip from the port's state.
package game

import (
	"fmt"
	"slices"

	"jumpman/internal/cartridge"
	"jumpman/internal/data"
	"jumpman/internal/input"
	"jumpman/internal/rand"
	"jumpman/internal/screen"
	"jumpman/internal/sound"
	"jumpman/internal/soundset"
)

// Game is the game's state. Where a field is one of the original's RAM
// variables, its comment gives the variable's name.
type Game struct {
	// The machine.

	Screen screen.Screen        // what the game shows: the video chip's tables
	Sound  sound.Driver         // the BIOS's sound driver
	Input  *[2]input.Controller // the controllers: the machine's, which it sets each frame
	Rand   rand.Rand            // the BIOS's random number (RAND_NUM)
	// MuxSprites is the BIOS's MUX_SPRITES, which the game sets as play
	// starts. It made the BIOS keep sprite attributes in RAM, as the port
	// does anyway.
	MuxSprites bool
	// Sounds is the sound table the driver plays (SOUND_TABLE): the
	// game's own copy of data.Sounds, in which it builds sound 32, the
	// falling whistle, as the original builds it in RAM (FALL_NOTE),
	// with the hazard kinds' own sounds after them (hazard.Sounds). With
	// another sound set, the set's table (soundset.Set.Table): the songs
	// of those the cartridge plays, then the set's own.
	Sounds []sound.Song
	// SoundSet is what the game's events sound like (not in the
	// original): soundset.JMJ, the original's sounds, or the cartridge's.
	// soundTable says where its songs are in Sounds.
	SoundSet     *soundset.Set
	soundTable   soundset.Table
	soundLasts   int        // frames the events so far said their sounds last yet (soundset.Context.Lasts), counted as the level ends
	unplayedFall sound.Song // the falling whistle, when the set has its own fall

	// dance is the ending's dance: ENDING_MOVES, or a scene's (not in the
	// original, which has only its own).
	dance []data.DanceStep
	// forced is the joystick a scene's demo holds for the player, in
	// place of the controller's (not in the original; Jumpman's
	// StickState and TriggerState forced).
	forced *forcedStick
	// silent: nothing starts a sound, as a scene's silent player moves (not
	// in the original).
	silent bool

	// The game: the levels, the players, and the level they're on.

	// Cartridge is the levels played (not in the original, which has
	// only its own 12): cartridge.JumpmanJunior, the original, or one
	// from a file, whose levels have no routines of their own.
	Cartridge *cartridge.Cartridge
	Players   Players
	Level     byte // LEVEL: 1 to the cartridge's last level
	// variantLives are the lives that pick which of the level's variants all the
	// players have (not in the original): endLives as the level came, or those
	// a game or a level play starts with.
	variantLives byte
	// endLives are the lives the last turn ended with, before the level's
	// bonuses, which can give one more; 0 if it was lost.
	endLives   byte
	Flags      flags         // GAME_FLAGS: whether to draw the level, and whether levels come at random
	HighScores [20]highScore // HIGH_SCORE_TABLE
	// Tops are the high scores of a cartridge with Jumpman's (not in the
	// original), and SaveTops, if set, keeps them as a player has entered
	// their initials.
	Tops     *cartridge.HighScores
	SaveTops func(*cartridge.HighScores)

	// The level being played.

	Bonus     int     // BONUS: the level's bonus (2 BCD bytes in the original)
	BombsLeft byte    // BOMBS_LEFT
	Jumpman   Jumpman // the player's figure
	// field is the level's playfield (playfield.go): nil from the time a
	// text screen clears VRAM, where the original keeps its map, to the
	// next level.
	field   playfield
	Bullets bullets
	// special is the state of the level's own routines, which the
	// original keeps in SPECIAL_STATE, and specialLeft the bytes it held
	// when that state took it over (special.go).
	special     levelState
	specialLeft [specialSize]byte
	// onSecond is whether the level is on its second screen (secondscreen.go).
	onSecond bool
	// rules are what the level does beyond what every level does: its
	// routines on the original, its hazards and settings on other
	// cartridges (rules.go).
	rules levelRules

	// What the player touches (contact.go).

	// Scratch2 is SCRATCH2, a byte several routines borrow: FindContact
	// leaves a row's Y offset in it, and DrawBCDA the number it draws.
	// It's kept because FindContact can read what an earlier frame left.
	Scratch2 byte

	// Drawing.

	SpriteCount int               // SPRITE_COUNT: sprites UpdateSprites sends
	SpriteOrder [16]byte          // SPRITE_ORDER: the display list
	SpriteMore  [17]byte          // the display list past SpriteOrder's end: hazards can have more sprites than the original
	SpriteAttrs [32]screen.Sprite // SPRITE_ATTRS: the sprites' attributes, before they're sent
	// spriteOwners are what's drawn into SpriteAttrs (sprites.go).
	spriteOwners []spriteOwner
	TextPos      int  // TEXT_POS: where PutText writes next
	Backdrop     byte // BACKDROP: the backdrop colour the game set last

	// Time.

	Clock     Clock
	FrameFlag bool // FRAME_FLAG bit 7: set by the frame interrupt
	VDPStatus byte // VDP_STATUS: the video chip's status, read at the last frame

	// DebugLevel, if not 0, is the level games start at: set by the
	// debug menu (debug.go), not in the original.
	DebugLevel byte
	// InfiniteLives, a debug tool: a death takes no life.
	InfiniteLives bool
	// picked is the game picked from the cartridge's own menu, if it has one
	// (gamemenu.go).
	picked  *cartridge.MenuGame
	winning *Winning // the winning screen, while it shows
	over    *Over    // what follows a game, while it shows
	scene   *Scene   // a scene's pixels screen, while it shows
	page    *Page    // the title, a menu or the like, while it shows (page.go)
	// keyHeld is the keypad's key when last read for speedKey, and panelShown
	// is while a turn is played, the status panel on the screen.
	keyHeld byte
	// still is the frames since the joystick last moved, and stillOff is while
	// they aren't counted (idle.go).
	still      int
	stillOff   bool
	panelShown bool
	// inTurn is from a turn's level setup to its end, and pauseAsked is when
	// PauseKey asks for a pause, or in one for its end.
	inTurn, pauseAsked bool
	// inGame is while a game is on (InGame).
	inGame bool

	// star and hash are where * and # restart the game (StarHash):
	// PLAY_AGAIN and SELECTION_MENU, or in a level play its start.
	star, hash func()
	// levelPlay is what the game plays if it's a level play (StartLevel),
	// and outcome how it has gone.
	levelPlay *LevelPlay
	outcome   Outcome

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
	Steps     byte   // STEP_COUNT: its steps, for StepFrame
	Figure    figure // with Rules.WideWalk: Jumpman's, for its feet
	Jump      jump
	Fall      fall
	Atari     atari // on levels with the Atari 800 Jumpman's player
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
	// LifeGiven, if not 0, is the multiple of the score that has given an extra
	// life already, points taken back having put them under it (takeScore).
	LifeGiven int
	// TotalBonus is the levels' bonuses so far, for the winning screen (win.go).
	TotalBonus int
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
	RandomLevels bool // bit 5: levels come at random (after the last level)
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

// New returns the game, about to start, playing cart (the original if
// nil) on chip and reading controllers.
func New(cart *cartridge.Cartridge, chip sound.Chip, controllers *[2]input.Controller) *Game {
	if cart == nil {
		cart = cartridge.JumpmanJunior
	}
	g := &Game{Cartridge: cart, Input: controllers, SoundSet: cart.SoundSet, Tops: cart.HighScores.Clone()}
	if g.SoundSet == nil {
		g.SoundSet = soundset.JMJ
	}
	t := cart.SoundTable()
	g.soundTable = t
	// Notes and all: sounds made by code change theirs as they play.
	g.Sounds = make([]sound.Song, len(t.Songs))
	for i, song := range t.Songs {
		g.Sounds[i] = sound.Song{Area: song.Area, Notes: slices.Clone(song.Notes)}
	}
	g.Sound.PSG = chip
	g.star, g.hash = g.playAgain, g.selectionMenu
	return g
}

// play plays event e's sounds, as the sound set has them.
func (g *Game) play(e soundset.Event) { g.playAt(e, 0) }

// playAt plays event e's sounds, which follow height (soundset.Context).
func (g *Game) playAt(e soundset.Event, height byte) {
	if g.silent {
		return
	}
	jmj := func(n int) int {
		m := g.soundTable.JMJ(n)
		if m == 0 {
			panic(fmt.Sprintf("game: %s plays JMJ's sound %d, which the sound table hasn't: it isn't in the event's Uses, or its hazard kind's Sounds", e.Name, n))
		}
		return m
	}
	g.SoundSet.Play(e, soundset.Context{
		Play:    func(n int) { g.Sound.Play(jmj(n)) },
		Own:     func(i int) { g.Sound.Play(g.soundTable.Own(i)) },
		Random:  g.Rand.Next,
		Song:    func(n int) *sound.Song { return &g.Sounds[jmj(n)-1] },
		OwnSong: func(i int) *sound.Song { return &g.Sounds[g.soundTable.Own(i)-1] },
		Height:  height,
		Lasts:   func(frames int) { g.soundLasts = max(g.soundLasts, frames) },
	})
}

// fallSong is the falling whistle's song (sound 32 of JMJ's), which the
// game builds as the player falls. If the sound set has its own fall,
// it's built all the same, but not in the table: nothing plays it.
func (g *Game) fallSong() *sound.Song {
	n := g.soundTable.JMJ(data.FallSound)
	if n == 0 {
		return &g.unplayedFall
	}
	return &g.Sounds[n-1]
}

// main runs the game from entry: START, the game from power on, which
// runs on into the selection menu and the game. Pressing * or # jumps
// back to PLAY_AGAIN or SELECTION_MENU from wherever the game is
// (StarHash); the original resets its stack and jumps there, the port
// unwinds to here.
func (g *Game) main(entry func()) {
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
