package game

import (
	"jumpman/internal/hazard"
	"jumpman/internal/screen"
)

// A level's rules are what it does beyond what every level does, at the
// points of play where the original's levels have routines of their own.
// They're made as each level starts, for a player's turn (levelSetup):
//
//   - on the original, originalRules: the level's routines, from the
//     levels table (levels.go), and what the original does by level
//     number. Their state carries over from level to level (special.go).
//   - on other cartridges, cartridgeRules (hazards.go): the level's
//     hazards and settings, made afresh.
//
// The rest of the game doesn't ask which cartridge it's playing.
type levelRules interface {
	// owners keep the state of the level's own sprites, which take
	// their slots over as the level starts.
	owners() []spriteOwner
	start()                     // LEVEL_INIT: the level starts
	frame()                     // each frame of play, before the timer counts
	lateFrame()                 // the end of each frame, on a level with the Atari's player
	timer()                     // every TimerPeriod frames (LEVEL_TIMERS)
	tick()                      // each game-speed tick (LEVEL_SPECIALS)
	hits() bool                 // whether the level's hazards touch the player (LEVEL_HAZARDS)
	floor() []hazard.Footing    // what the level's hazards hold the player up with, on a level with the Atari's player
	carriers() []hazard.Carrier // the level's hazards' moving ladders, on a level with the Atari's player
	frozen() bool               // the level's hazards hold the joystick still
	push() byte                 // a direction the level's hazards jump the player in, or 0
	// takesFire: the level's hazards take the fire button, with the
	// joystick held this way: it doesn't jump.
	takesFire(stick byte) bool
	jumped()            // the player has jumped: after the jump's first step
	bombTouched()       // a bomb is touched, before it's taken (BOMB_TOUCH_HOOKS)
	bombTaken(bomb int) // bomb, its index in the level's bombs, is taken (BOMB_TAKEN_HOOKS)
	fallEnded()         // the player's fall has reached the bottom, before the death tune
	died()              // the player has died, before they start again
	// deadFrames waits n frames between a death and the next life.
	deadFrames(n byte, p hazard.DeadPhase)
	dots() []screen.Dot  // what shows besides the sprites: the Atari's bullets
	secondScreen() bool  // a hazard has opened the level's second screen
	letterBonus()        // the level is complete: before the life bonus
	ending()             // the ending comes next, after this level
	dark() bool          // the map stays off the screen (level 9)
	spriteLadders() bool // the sprite collision flag counts as touching a ladder (level 3)
}

// newRules are the rules of the level about to start.
func (g *Game) newRules() levelRules {
	if g.Cartridge.Original {
		return originalRules{g: g, level: g.Level, routines: levels[g.Level-1]}
	}
	return newCartridgeRules(g)
}

// originalRules are the rules of one of the original's levels.
type originalRules struct {
	g        *Game
	level    byte
	routines levelRoutines
}

func (o originalRules) owners() []spriteOwner {
	if o.routines.sprites == nil {
		return nil
	}
	return []spriteOwner{o.routines.sprites(o.g)}
}

func (o originalRules) start() {
	if f := o.routines.init; f != nil {
		f(o.g)
	}
}

func (o originalRules) frame() {}

func (o originalRules) lateFrame() {}

func (o originalRules) floor() []hazard.Footing { return nil }

func (o originalRules) carriers() []hazard.Carrier { return nil }

func (o originalRules) secondScreen() bool { return false }

func (o originalRules) dots() []screen.Dot { return nil }

func (o originalRules) timer() {
	if f := o.routines.timer; f != nil {
		f(o.g)
	}
}

func (o originalRules) tick() {
	if f := o.routines.special; f != nil {
		f(o.g)
	}
}

func (o originalRules) hits() bool {
	h := o.g.level().HitSprites
	return h != nil && o.g.hitTest(int(h.Sprites.Count), int(h.Sprites.First), h.Hitbox)
}

func (o originalRules) frozen() bool        { return false }
func (o originalRules) push() byte          { return 0 }
func (o originalRules) takesFire(byte) bool { return false }
func (o originalRules) jumped()             {}

func (o originalRules) bombTouched() {
	if f := o.routines.bombTouched; f != nil {
		f(o.g)
	}
}

func (o originalRules) bombTaken(bomb int) {
	if f := o.routines.bombTaken; f != nil {
		f(o.g, byte(bomb))
	}
}

// died: level 11's hatchlings start again, and level 12's birds go back
// to their places.
func (o originalRules) fallEnded() {}

func (o originalRules) deadFrames(n byte, _ hazard.DeadPhase) { o.g.delayFrames(n) }

func (o originalRules) died() {
	switch o.level {
	case 11:
		o.g.l11Init()
	case 12:
		o.g.l12PlaceBirds()
	}
}

func (o originalRules) letterBonus() {
	if o.level == 8 {
		o.g.l8LetterBonus()
	}
}

// ending: the original's ending starts from what level 12's routines
// left (special.go).
func (o originalRules) ending() {}

func (o originalRules) dark() bool          { return o.level == 9 }
func (o originalRules) spriteLadders() bool { return o.level == 3 }
