package game

import (
	"jumpman/internal/data"
)

// More sounds (see title.go).
const (
	soundDeath1     = 9
	soundDeath2     = 10
	soundLevelOpen1 = 11
	soundLevelOpen2 = 12
)

// SELECTION_MENU: restarts from the selection menu (# during play).
func (g *Game) selectionMenu() {
	g.soundReset()
	g.menu()
	g.playAgain()
}

// PLAY_AGAIN: restarts with the same players and speeds (* during play):
// clears VRAM, loads the tiles and sprites, and starts a new game.
func (g *Game) playAgain() {
	g.soundReset()
	g.keypadCommands() // * still held restarts it again
	g.clearScreen()
	g.MuxSprites = true
	// GAME_FLAGS: all clear but DrawLevel.
	g.Flags = flags{DrawLevel: true}
	g.Clock.clearDue()
	g.Jumpman.Fall.Falling, g.Jumpman.Fall.SteppedOffEdge = false, false
	g.loadGameTiles()
	g.loadSpritePatterns()
	g.initSprites()
	g.newGame()
	g.playLevel()
}

// NEW_GAME: every player gets 4 lives and a score of 0; level 1, player 1.
func (g *Game) newGame() {
	g.Players.setAll(func(p *Player) { p.Lives = 4 })
	g.Level = 1
	if g.Debug && g.DebugLevel != 0 {
		g.Level = g.DebugLevel
	}
	g.at(NewGameLevelSet)
	g.Clock.SpeedCountdown = 1
	g.Players.setAll(func(p *Player) { p.Score = 0 })
	g.Players.Current = 0
}

// PLAY_LEVEL: the game, one turn after another: sets up the level for
// the current player and plays it, then passes the turn on.
func (g *Game) playLevel() {
	for {
		g.levelSetup()
		if g.playTurn() {
			g.levelComplete()
		}
		g.nextPlayer()
	}
}

// PLAY_LEVEL.main_loop: one pass per frame. It returns true when the
// player has taken the last bomb, and false when they're out of lives
// and another player has some. (When nobody has, OutOfLives waits for *
// or # and never returns.)
func (g *Game) playTurn() (completed bool) {
	for {
		if g.keypadCommands() == 0 {
			g.pause()
		}
		g.waitFrame()
		g.frameService()
		g.spriteListReset()
		g.levelTimer()
		g.bonusTick()
		g.findNearTiles()
		g.revealNearTiles()
		g.findContact()
		if g.collectBomb() {
			return true
		}
		if g.fallStep() {
			if !g.playerDied() {
				g.outOfLives()
				return false
			}
			continue
		}
		speedTick := g.Clock.SpeedTick
		g.Clock.SpeedTick = false
		if speedTick {
			g.checkHits()
			g.levelSpecial()
			g.spriteLadders()
			g.checkHits()
			g.moveBullets()
		}
		g.buildSpriteList()
		g.Rand.Next()
		g.idleTick()
	}
}

// PLAY_LEVEL.player_died: the player's fall reached the bottom. The
// player spins, loses a life, and starts the level again if they have
// one left: it returns false if they haven't.
func (g *Game) playerDied() bool {
	g.Sound.Play(soundDeath1)
	g.Sound.Play(soundDeath2)
	g.buildSpriteList()
	for range 32 {
		g.deathFrame(0x24)
		g.deathFrame(0x2C)
	}
	g.spriteListReset()
	g.updateSprites()
	switch {
	case g.onOriginal(11):
		g.l11Init()
	case g.onOriginal(12):
		g.l12PlaceBirds()
	}
	g.restartHazards()
	if g.loseLife() {
		return false
	}
	g.playerStart()
	return true
}

// DEATH_FRAME: shows player frame p for 4 frames.
func (g *Game) deathFrame(p byte) {
	g.setPlayerFrame(p)
	g.updateSprites()
	g.delayFrames(4)
	g.keypadCommands()
}

// OUT_OF_LIVES: the current player has lost their last life: the high
// scores, then the next player's turn if anyone has lives left. If nobody
// has, it waits for * or # (WAIT_KEY ends there).
func (g *Game) outOfLives() {
	g.soundReset()
	g.highScores()
	for _, p := range g.Players.All[:g.Players.Count] {
		if p.Lives != 0 {
			return // NEXT_PLAYER
		}
	}
	g.printTexts(data.KeysHelp)
	for {
		g.waitKey()
	}
}

// LEVEL_COMPLETE: the bonus goes to the score, one of the four level-end
// tunes plays, then the life bonus. After the last level (the first
// time) comes the ending.
//
// On a cartridge other than the original, the ending starts clean: the
// original's starts from what level 12's routines left (special.go).
func (g *Game) levelComplete() {
	g.delay30()
	g.soundReset()
	g.addScore(g.Bonus)
	g.drawScore()
	tune := int(g.Rand.Next()&0x06) + 1 // 1, 3, 5 or 7, and the next
	g.Sound.Play(tune)
	g.Sound.Play(tune + 1)
	g.waitFrames(390)
	g.lifeBonus()
	g.spriteListReset()
	g.updateSprites()
	if !g.Flags.RandomLevels && g.Level == g.lastLevel() {
		if !g.Cartridge.Original {
			g.special, g.specialLeft = nil, [specialSize]byte{}
		}
		g.congratulations()
	}
}

// NEXT_PLAYER: passes the turn to the next player with lives left. After
// the last player, the level goes up (at random after the last level) and
// it's the first player's turn again.
//
// The original picks a random level as a random number's low 4 bits, until
// they're one of its 12 levels: a cartridge's levels are picked the same
// way, with as many low bits as its levels need.
func (g *Game) nextPlayer() {
	for {
		next := g.Players.Current + 1
		if next == g.Players.Count {
			level := g.Level + 1
			if level > g.lastLevel() {
				g.Flags.RandomLevels = true
			}
			if g.Flags.RandomLevels {
				mask := lowBits(g.lastLevel())
				for {
					level = g.Rand.Next() & mask
					if level < g.lastLevel() {
						break
					}
				}
				level++
			}
			g.Level = level
			next = 0
			g.Flags.DrawLevel = true
		}
		g.Players.Current = next
		if g.Players.All[next].Lives != 0 {
			return
		}
	}
}

// lowBits is the low bits that numbers 0 to n-1 need: $0F for the
// original's 12 levels, or level 9's 16 bombs.
func lowBits(n byte) byte {
	var mask byte
	for mask < n-1 {
		mask = mask<<1 | 1
	}
	return mask
}

// LEVEL_SETUP: sets up the level: its bonus, and when it's new, draws
// it, shows its name and walks the player in along the bottom. With more
// than one player, the GET READY screen comes first.
func (g *Game) levelSetup() {
	g.takeLevelSprites()
	g.Bonus = g.level().Bonus
	g.Clock.Frames = 0
	g.Clock.BonusTick = false
	draw := g.Flags.DrawLevel
	g.Flags.DrawLevel = false
	if draw {
		g.drawLevel()
		g.showLevelName()
		g.Sound.Play(soundLevelOpen1)
		g.Sound.Play(soundLevelOpen2)
		g.Jumpman.X, g.Jumpman.Y = 0x00, 0xB5
		g.titleWalk(128)
		g.spriteListReset()
		g.updateSprites()
	}
	if g.Players.Count != 1 {
		g.getReady()
		g.drawLevel()
	}
	g.drawStatus()
	g.levelInit()
	g.playerStart()
}

// PLAYER_START: at the start of a level and after each death: the player
// appears at the level's start, not jumping or falling, with the bullets
// parked.
func (g *Game) playerStart() {
	g.Jumpman.X, g.Jumpman.Y = g.level().StartX, g.level().StartY
	g.Jumpman.Jump.Dir = 0
	g.Jumpman.Fall.BounceDir = 0
	g.Jumpman.Fall.Falling = false
	g.hideObjects()
	g.playerAppears()
}

// BUILD_SPRITE_LIST: the display list in priority order: the player, the
// four masks, the bullets, the level's sprites.
func (g *Game) buildSpriteList() {
	g.addPlayer()
	g.addSprites(4, maskSprite)
	g.addBullets()
	g.addLevelSprites()
}

// PAUSE: keypad 0. The screen says *PAUSE*: PRESS 8 TO CONTINUE, but any
// of 1-9 resumes (* and # still work). Returns the key.
func (g *Game) pause() byte {
	g.soundReset()
	g.printTexts(data.PauseText)
	var key byte
	for key == 0 {
		key = g.waitNewKey()
	}
	g.idleReset()
	g.drawStatus()
	return key
}
