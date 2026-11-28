package game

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

	// sprites is the level's state, when it keeps the positions of
	// sprites of its own (not in the original, where they're only in the
	// sprite table).
	sprites func(g *Game) spriteOwner
}

// levels are the routines of levels 1-12, in the levels' own files.
// Levels 1 and 5 have none.
var levels = [12]levelRoutines{
	{},
	{init: l2Init, timer: l2Animate, bombTaken: l2MoveHazards, sprites: func(g *Game) spriteOwner { return g.l2() }},
	{init: l3Init, bombTouched: l3Reverse, special: l3MoveLadders, sprites: func(g *Game) spriteOwner { return g.l3() }},
	{init: l4Init, special: l4MoveDrops, sprites: func(g *Game) spriteOwner { return specialState[l4State](g) }},
	{},
	{init: l6Init, bombTouched: l6BombTouched, special: l6MoveBars, sprites: func(g *Game) spriteOwner { return g.l6() }},
	{special: weaveBullets},
	{init: l8Init, bombTaken: l8AddLetter},
	{init: l9Init, bombTouched: l9BombTouched},
	{init: l10Init, timer: l10MoveMarker, bombTouched: l10Teleport, sprites: func(g *Game) spriteOwner { return g.l10() }},
	{init: (*Game).l11Init, timer: l11Hatch, bombTaken: l11HatchAtBomb, special: l11Chase, sprites: func(g *Game) spriteOwner { return g.l11() }},
	{init: l12Init, special: l12Wind, sprites: func(g *Game) spriteOwner { return g.l12() }},
}

// routines are the level's routines: none on a cartridge other than the
// original.
func (g *Game) routines() levelRoutines {
	if !g.Cartridge.Original {
		return levelRoutines{}
	}
	return levels[g.Level-1]
}

// LEVEL_INIT: the level's start routine, and its hazards'.
func (g *Game) levelInit() {
	if f := g.routines().init; f != nil {
		f(g)
	}
	g.hideBombs()
	g.startSpell()
	g.startHazards()
}

// LEVEL_SPECIAL: the level's routine for each game-speed tick, and its
// hazards'.
func (g *Game) levelSpecial() {
	if f := g.routines().special; f != nil {
		f(g)
	}
	g.tickHazards()
}

// LEVEL_TIMER: every frame: counts TimerCount down, and when it runs out
// runs the level's timer routine and starts the count again. And the
// hazards' frame.
func (g *Game) levelTimer() {
	g.frameHazards()
	g.Clock.TimerCount--
	if g.Clock.TimerCount != 0 {
		return
	}
	if f := g.routines().timer; f != nil {
		f(g)
	}
	g.Clock.TimerCount = g.Clock.TimerPeriod
}

// SET_TIMER: the level's timer runs every n frames.
func (g *Game) setTimer(n byte) {
	g.Clock.TimerPeriod = n
	g.Clock.TimerCount = n
}

// COLLECT_BOMB: when the player touches a bomb: a sound and 100 points,
// the bomb goes from the map and the screen, the bomb's event (if the
// level has events) changes the level, and BombsLeft counts down. It
// returns true for the last bomb, which ends the level.
func (g *Game) collectBomb() (last bool) {
	if !g.Jumpman.Contact.has(touchBomb) {
		return false
	}
	g.Sound.Play(soundBombTake)
	if f := g.routines().bombTouched; f != nil { // BOMB_TOUCHED
		f(g)
	}
	g.touchDrawing()
	g.bombTouchedHazards()
	g.BombsLeft -= g.hiddenUncounted
	g.hiddenUncounted = 0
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

	bombs := g.level().Bombs
	bomb := -1
	for i, b := range bombs {
		if b.Pos() == pos {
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
	g.spellBomb(bombs[bomb].Pos())
	g.bombTakenHazards(bombs[bomb].Row, bombs[bomb].Col)
	g.drawCommandsBoth(bombs[bomb].Event)
	g.BombsLeft--
	return g.BombsLeft == 0
}

// ADD_LEVEL_SPRITES: adds the level's own sprites (LEVEL_SPRITE_LIST:
// first sprite, count) to the display list. A group of more than one is
// added in two halves, which swap places every frame: with more than four
// on a line, the chip then drops a different one each frame, so they
// flicker instead of vanishing.
func (g *Game) addLevelSprites() {
	first, n := g.level().Sprites.First, g.level().Sprites.Count
	if first == 0 && n == 0 {
		return
	}
	if n == 1 {
		g.addSprites(1, first)
		return
	}
	half := n / 2
	if g.Clock.Frames&1 == 0 {
		g.addSprites(int(half), first)
		g.addSprites(int(n-half), first+half)
	} else {
		g.addSprites(int(n-half), first+half)
		g.addSprites(int(half), first)
	}
}
