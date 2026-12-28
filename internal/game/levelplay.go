package game

import (
	"fmt"

	"jumpman/internal/cartridge"
	"jumpman/internal/input"
	"jumpman/internal/sound"
)

// A level play is one level of a cartridge, played by one player without
// the title or the menus: how an editor tries out a level. It isn't in
// the original. The level opens and plays as in a game, and when the
// player has taken its last bomb, or lost their last life, the play is
// over: the screen stays as it is until * plays the level again (as #
// does), or whoever started it stops it.

// LevelPlay is what a level play plays.
type LevelPlay struct {
	Level byte // 1 to the cartridge's last
	Speed byte // the player's speed, 1-8: frames between game-speed ticks, as the menu sets it
	Lives byte // the lives the player starts with, 1-9 (a game's are Cartridge.StartLives)
	// Game plays on from the level as a game does, for one player: the
	// level's end with its bonuses, then the next level, and so on.
	// The outcome stays Playing.
	Game bool
}

// Outcome is how a level play has gone.
type Outcome int

const (
	Playing    Outcome = iota // still playing, or not a level play
	Completed                 // the player took the last bomb
	OutOfLives                // the player lost their last life
)

func (o Outcome) String() string {
	switch o {
	case Playing:
		return "playing"
	case Completed:
		return "completed"
	case OutOfLives:
		return "out of lives"
	}
	return fmt.Sprintf("Outcome(%d)", int(o))
}

// StartLevel starts a level play of cart (the original if nil) on chip,
// reading controllers, and runs it to its first wait.
func StartLevel(cart *cartridge.Cartridge, chip sound.Chip, controllers *[2]input.Controller, p LevelPlay) (*Runner, error) {
	g := New(cart, chip, controllers)
	switch {
	case p.Level < 1 || int(p.Level) > len(g.Cartridge.Levels):
		return nil, fmt.Errorf("level %d: the cartridge has levels 1-%d", p.Level, len(g.Cartridge.Levels))
	case p.Speed < 1 || p.Speed > 8:
		return nil, fmt.Errorf("speed %d: it should be 1-8", p.Speed)
	case p.Lives < 1 || p.Lives > 9:
		return nil, fmt.Errorf("%d lives: it should be 1-9", p.Lives)
	}
	g.levelPlay = &p
	g.Rand = randSeed // the plays after run on from it, as a game's do
	g.star, g.hash = g.playOneLevel, g.playOneLevel
	return run(g, g.playOneLevel), nil
}

// Outcome is how the level play has gone so far: Playing until it's
// over, and always in a game. Call it between frames.
func (r *Runner) Outcome() Outcome { return r.Game.outcome }

// playOneLevel plays the level play's level, from the start: as
// PLAY_AGAIN starts a game, but for one player, and without the menu.
// When the play is over it waits, the sound running, for * or #.
func (g *Game) playOneLevel() {
	g.outcome = Playing
	g.soundReset()
	g.keypadCommands() // * still held plays it again
	g.setUpPlay()
	p := g.levelPlay
	g.Players = Players{Count: 1}
	g.Players.Cur().Speed, g.Players.Cur().Lives = p.Speed, p.Lives
	g.Level, g.variantLives = p.Level, p.Lives
	g.Clock.SpeedCountdown = 1
	if p.Game {
		g.playLevel() // doesn't return
	}
	g.levelSetup()
	if g.playTurn() {
		g.outcome = Completed
	} else {
		g.outcome = OutOfLives
	}
	g.delay30()
	g.soundReset()
	for {
		g.waitFrames(1)
	}
}
