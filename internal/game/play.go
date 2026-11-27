package game

import (
	"jumpman/internal/rom"
	"jumpman/internal/sym"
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
	g.bios.FillVRAM(0, 0x4000, 0)
	g.bios.MuxSprites = true
	g.Flags = flags{DrawLevel: true}
	g.loadGameTiles()
	g.loadSpritePatterns()
	g.initSprites()
	g.newGame()
	g.playLevel()
}

// newGameLevelSet is the address in NEW_GAME just after LEVEL is set: the
// sessions that start at a later level poke LEVEL there.
const newGameLevelSet = sym.NewGame + 0x0F

// NEW_GAME: every player gets 4 lives and a score of 0; level 1, player 1.
func (g *Game) newGame() {
	g.PlayerLives = [4]byte{4, 4, 4, 4}
	g.Level = 1
	if g.Debug && g.DebugLevel != 0 {
		g.Level = g.DebugLevel
	}
	g.at(newGameLevelSet)
	g.SpeedCountdown = 1
	g.PlayerScores = [4]int{}
	g.CurPlayer = 0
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
		speedTick := g.Flags.SpeedTick
		g.Flags.SpeedTick = false
		if speedTick {
			g.checkHits()
			g.levelSpecial()
			g.spriteLadders()
			g.checkHits()
			g.moveBullets()
		}
		g.buildSpriteList()
		g.bios.RandGen()
		g.idleTick()
	}
}

// PLAY_LEVEL.player_died: the player's fall reached the bottom. The
// player spins, loses a life, and starts the level again if they have
// one left: it returns false if they haven't.
func (g *Game) playerDied() bool {
	g.bios.PlayIt(soundDeath1)
	g.bios.PlayIt(soundDeath2)
	g.buildSpriteList()
	for range 32 {
		g.deathFrame(0x24)
		g.deathFrame(0x2C)
	}
	g.spriteListReset()
	g.updateSprites()
	switch g.Level {
	case 11:
		g.l11Init()
	case 12:
		g.l12PlaceBirds()
	}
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
	for _, lives := range g.PlayerLives[:g.NumPlayers] {
		if lives != 0 {
			return // NEXT_PLAYER
		}
	}
	g.printStrings(sym.KeysHelp, 2)
	for {
		g.waitKey()
	}
}

// LEVEL_COMPLETE: the bonus goes to the score, one of the four level-end
// tunes plays, then the life bonus. After level 12 (the first time) comes
// the ending.
func (g *Game) levelComplete() {
	g.delay30()
	g.soundReset()
	g.addScore(g.Bonus)
	g.drawScore()
	tune := int(g.bios.RandGen()&0x06) + 1 // 1, 3, 5 or 7, and the next
	g.bios.PlayIt(tune)
	g.bios.PlayIt(tune + 1)
	g.waitFrames(390)
	g.lifeBonus()
	g.spriteListReset()
	g.updateSprites()
	if !g.Flags.RandomLevels && g.Level == 12 {
		g.congratulations()
	}
}

// NEXT_PLAYER: passes the turn to the next player with lives left. After
// the last player, the level goes up (at random after level 12) and it's
// the first player's turn again.
func (g *Game) nextPlayer() {
	for {
		next := g.CurPlayer + 1
		if next == g.NumPlayers {
			level := g.Level + 1
			if level == 13 {
				g.Flags.RandomLevels = true
			}
			if g.Flags.RandomLevels {
				for {
					level = g.bios.RandGen() & 0x0F
					if level < 12 {
						break
					}
				}
				level++
			}
			g.Level = level
			next = 0
			g.Flags.DrawLevel = true
		}
		g.CurPlayer = next
		if g.PlayerLives[next] != 0 {
			return
		}
	}
}

// LEVEL_SETUP: sets up the level: its bonus, and when it's new, draws
// it, shows its name and walks the player in along the bottom. With more
// than one player, the GET READY screen comes first.
func (g *Game) levelSetup() {
	g.Bonus = bcd(int(rom.Byte(sym.LevelBonuses+int(g.Level)-1))) * 100
	g.FrameCount = 0
	g.Flags.BonusTick = false
	draw := g.Flags.DrawLevel
	g.Flags.DrawLevel = false
	if draw {
		g.drawLevel()
		g.showLevelName()
		g.bios.PlayIt(soundLevelOpen1)
		g.bios.PlayIt(soundLevelOpen2)
		g.PlayerX, g.PlayerY = 0x00, 0xB5
		g.titleWalk(128)
		g.spriteListReset()
		g.updateSprites()
	}
	if g.NumPlayers != 1 {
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
	start := sym.PlayerStarts + (int(g.Level)-1)*2
	g.PlayerX, g.PlayerY = rom.Byte(start), rom.Byte(start+1)
	g.JumpDir = 0
	g.BounceDir = 0
	g.Flags.Falling = false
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
	g.printStrings(sym.PauseText, 1)
	var key byte
	for key == 0 {
		key = g.waitNewKey()
	}
	g.idleReset()
	g.drawStatus()
	return key
}

// bcd returns the value of a BCD byte.
func bcd(b int) int { return b>>4*10 + b&0x0F }
