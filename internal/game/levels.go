package game

import (
	"fmt"

	"jumpman/internal/rom"
	"jumpman/internal/sym"
)

// Each level can have routines of its own, run at five points: when it
// starts, by a timer, when a bomb is touched, when a bomb is taken, and
// on each game-speed tick. The original keeps a table of them per point
// (LEVEL_INITS, LEVEL_TIMERS, BOMB_TOUCH_HOOKS, BOMB_TAKEN_HOOKS,
// LEVEL_SPECIALS), with NO_SPECIAL for the levels without one. Some
// tables are short and run on into the next one's NO_SPECIALs; here those
// levels just have none.

// levelRoutines are one level's routines. nil is NO_SPECIAL.
type levelRoutines struct {
	init        func(g *Game)            // LEVEL_INITS: when the level starts
	timer       func(g *Game)            // LEVEL_TIMERS: every TimerPeriod frames
	bombTouched func(g *Game)            // BOMB_TOUCH_HOOKS: a bomb is touched
	bombTaken   func(g *Game, bomb byte) // BOMB_TAKEN_HOOKS: bomb (its index) is taken
	special     func(g *Game)            // LEVEL_SPECIALS: each game-speed tick
}

// levels are the routines of levels 1-12, in the levels' own files.
// Levels 1 and 5 have none. Those not ported yet stop the game.
var levels = [12]levelRoutines{
	{},
	{init: l2Init, timer: l2Animate, bombTaken: l2MoveHazards},
	{init: l3Init, bombTouched: l3Reverse, special: l3MoveLadders},
	{init: l4Init, special: l4MoveDrops},
	{},
	{init: l6Init, bombTouched: l6BombTouched, special: l6MoveBars},
	{special: weaveBullets},
	{init: notPorted, bombTaken: notPortedBomb},
	{init: notPorted, bombTouched: notPorted},
	{init: notPorted, timer: notPorted, bombTouched: notPorted},
	{init: notPorted, timer: notPorted, bombTaken: notPortedBomb, special: notPorted},
	{init: notPorted, special: notPorted},
}

func notPorted(g *Game) {
	panic(fmt.Sprintf("level %d isn't ported yet", g.Level))
}

func notPortedBomb(g *Game, _ byte) { notPorted(g) }

func (g *Game) routines() levelRoutines { return levels[g.Level-1] }

// LEVEL_INIT: the level's start routine.
func (g *Game) levelInit() {
	if f := g.routines().init; f != nil {
		f(g)
	}
}

// LEVEL_SPECIAL: the level's routine for each game-speed tick.
func (g *Game) levelSpecial() {
	if f := g.routines().special; f != nil {
		f(g)
	}
}

// LEVEL_TIMER: every frame: counts TimerCount down, and when it runs out
// runs the level's timer routine and starts the count again.
func (g *Game) levelTimer() {
	g.TimerCount--
	if g.TimerCount != 0 {
		return
	}
	if f := g.routines().timer; f != nil {
		f(g)
	}
	g.TimerCount = g.TimerPeriod
}

// SET_TIMER: the level's timer runs every n frames.
func (g *Game) setTimer(n byte) {
	g.TimerPeriod = n
	g.TimerCount = n
}

// COLLECT_BOMB: when the player touches a bomb: a sound and 100 points,
// the bomb goes from the map and the screen, the bomb's event (if the
// level has events) changes the level, and BombsLeft counts down. It
// returns true for the last bomb, which ends the level.
func (g *Game) collectBomb() (last bool) {
	if !g.Contact.has(touchBomb) {
		return false
	}
	g.bios.PlayIt(soundBombTake)
	if f := g.routines().bombTouched; f != nil { // BOMB_TOUCHED
		f(g)
	}
	g.addScore(100)
	g.drawScore()

	// The bomb is in the head or body rows of the near tiles.
	pos := -1
	for _, t := range g.NearTiles[:4] {
		if t.Tile == bombTile {
			pos = int(t.Pos)
			break
		}
	}
	if pos < 0 {
		g.reset()
	}
	g.putTileBoth(pos, 0)

	list := g.levelEntry(sym.BombLists)
	n := int(rom.Byte(list))
	bomb := -1
	for i := range n {
		if rom.Word(list+1+i*2) == pos {
			bomb = i
			break
		}
	}
	if bomb < 0 {
		g.reset()
	}
	if f := g.routines().bombTaken; f != nil { // BOMB_TAKEN
		f(g, byte(bomb))
	}
	if events := g.levelEntry(sym.BombEvents); events != 0 {
		g.drawCommandsBoth(rom.Word(events + bomb*2))
	}
	g.BombsLeft--
	return g.BombsLeft == 0
}

// ADD_LEVEL_SPRITES: adds the level's own sprites (LEVEL_SPRITE_LIST:
// first sprite, count) to the display list. A group of more than one is
// added in two halves, which swap places every frame: with more than four
// on a line, the chip then drops a different one each frame, so they
// flicker instead of vanishing.
func (g *Game) addLevelSprites() {
	entry := sym.LevelSpriteList + (int(g.Level)-1)*2
	first, n := rom.Byte(entry), rom.Byte(entry+1)
	if first == 0 && n == 0 {
		return
	}
	if n == 1 {
		g.addSprites(1, first)
		return
	}
	half := n / 2
	if g.FrameCount&1 == 0 {
		g.addSprites(int(half), first)
		g.addSprites(int(n-half), first+half)
	} else {
		g.addSprites(int(n-half), first+half)
		g.addSprites(int(half), first)
	}
}

// Routines of later stages.

// CONGRATULATIONS: the ending, after level 12 (stage 5).
func (g *Game) congratulations() { panic("the ending isn't ported yet") }

// L8_LETTER_BONUS: level 8's letter bonus (stage 4).
func (g *Game) l8LetterBonus() { notPorted(g) }

// L11_INIT: level 11's start, also run after a death (stage 4).
func (g *Game) l11Init() { notPorted(g) }

// L12_PLACE_BIRDS: level 12's birds, put back after a death (stage 4).
func (g *Game) l12PlaceBirds() { notPorted(g) }
