package game

import (
	"jumpman/internal/cartridge"
	"jumpman/internal/data"
	"jumpman/internal/hazard"
	"jumpman/internal/soundset"
)

// SELECTION_MENU: restarts from the selection menu (# during play).
func (g *Game) selectionMenu() {
	g.soundReset()
	if g.Cartridge.Menu != nil {
		g.gameMenu()
	} else {
		g.menu()
	}
	g.playAgain()
}

// PLAY_AGAIN: restarts with the same players and speeds (* during play):
// clears VRAM, loads the tiles and sprites, and starts a new game.
func (g *Game) playAgain() {
	g.soundReset()
	g.keypadCommands() // * still held restarts it again
	g.setUpPlay()
	g.newGame()
	g.playLevel()
}

// setUpPlay is PLAY_AGAIN's setting up, before the game: VRAM cleared,
// the tiles and sprites loaded, the flags cleared but DrawLevel.
func (g *Game) setUpPlay() {
	g.clearScreen()
	g.page = nil
	g.MuxSprites = true
	// GAME_FLAGS: all clear but DrawLevel.
	g.Flags = flags{DrawLevel: true}
	g.Clock.clearDue()
	g.Jumpman.Fall.Falling, g.Jumpman.Fall.SteppedOffEdge = false, false
	g.loadGameTiles()
	g.loadSpritePatterns()
	g.initSprites()
}

// NEW_GAME: every player gets 4 lives, or the cartridge's own number, and a
// score of 0; level 1, player 1.
func (g *Game) newGame() {
	lives := byte(g.Cartridge.StartLives())
	g.Players.setAll(func(p *Player) { p.Lives = lives })
	g.variantLives = lives
	g.Level = 1
	if g.picked != nil {
		g.Level = byte(g.picked.First)
	}
	if g.DebugLevel != 0 {
		g.Level = g.DebugLevel
	}
	if g.picked == nil {
		g.picked = g.gameWith(g.Level)
	}
	g.at(NewGameLevelSet)
	g.Clock.SpeedCountdown = 1
	g.Players.setAll(func(p *Player) { p.Score, p.LifeGiven, p.TotalBonus = 0, 0, 0 })
	g.Players.Current = 0
}

// PLAY_LEVEL: the game, one turn after another: sets up the level for
// the current player and plays it, then passes the turn on. (When nobody
// has lives left, OutOfLives waits for * or # and never returns.)
func (g *Game) playLevel() {
	g.inGame = true
	defer func() { g.inGame = false }() // * and # leave from there too
	for {
		completed := g.turn()
		g.endLives = g.Players.Cur().Lives
		if completed {
			g.levelComplete()
		} else {
			g.outOfLives()
		}
		g.nextPlayer()
	}
}

// turn sets the level up and plays a turn of it. PauseKey works throughout.
func (g *Game) turn() (completed bool) {
	g.inTurn, g.pauseAsked = true, false
	defer func() { g.inTurn, g.pauseAsked = false, false }() // * and # leave from there too
	g.levelSetup()
	return g.playTurn()
}

// PLAY_LEVEL.main_loop: one pass per frame. It returns true when the
// player has taken the last bomb, and false when they've lost their last
// life.
func (g *Game) playTurn() (completed bool) {
	g.panelShown = true
	defer func() { g.panelShown = false }()
	for {
		if g.rules.secondScreen() {
			g.secondScreen()
		}
		if g.keypadCommands() == 0 || g.pauseAsked {
			g.pause()
			g.keyHeld = g.readKeypad() // the key that ended it isn't a speed
		}
		g.waitFrame()
		g.frameService()
		g.spriteListReset()
		g.levelTimer()
		g.bonusTick()
		g.field.look(true)
		// A hazard's defused bombs (World.DefuseBomb) can take the last.
		last := g.collectBomb() || g.BombsLeft == 0
		if g.atariField() != nil {
			g.atariCarried()
		} else if last {
			return true
		}
		if g.fallStep() {
			if last {
				return true
			}
			if !g.playerDied() {
				return false
			}
			if g.atariField() != nil && (g.BombsLeft == 0 || g.onSecond) {
				return true
			}
			continue
		}
		speedTick := g.Clock.SpeedTick
		g.Clock.SpeedTick = false
		if speedTick {
			g.checkHits()
			g.levelSpecial()
			g.spriteLadders()
			// On the Atari what's drawn hits: the player and the bullets
			// each after their move, as the next tick finds them.
			if g.atariField() == nil {
				g.checkHits()
			}
			g.moveBullets()
		}
		if g.atariField() != nil {
			g.atariBonusFrame()
			if last { // the Atari's player has made their move by then
				g.rules.lateFrame()
				return true
			}
			// Off the screen without a fall: dead from this frame on.
			if g.Jumpman.Atari.Dead && g.fallStep() {
				if !g.playerDied() {
					return false
				}
				if g.BombsLeft == 0 || g.onSecond {
					return true
				}
				continue
			}
			g.rules.lateFrame()
		}
		g.buildSpriteList()
		g.Rand.Next()
		g.idleTick()
	}
}

// PLAY_LEVEL.player_died: the player's fall reached the bottom. The
// player spins, loses a life, and starts the level again if they have
// one left: it returns false if they haven't. On a level with the Atari's
// player they can take the last bomb as they lie there: BombsLeft is 0 then,
// and no life lost. On a level's second screen losing a life ends the level,
// too.
func (g *Game) playerDied() bool {
	g.rules.fallEnded()
	g.play(soundset.Death)
	g.buildSpriteList()
	if g.atariField() != nil {
		if g.atariDying() {
			return true
		}
	} else {
		for range 32 {
			g.deathFrame(0x24)
			g.deathFrame(0x2C)
		}
		for range atariDyingTicks {
			g.Jumpman.Atari.dyingTick()
		}
	}
	g.spriteListReset()
	g.updateSprites()
	g.rules.died()
	if g.loseLife() {
		return false
	}
	if g.onSecond {
		g.leaveSecond()
		return true
	}
	g.playerStart()
	if g.atariField() != nil {
		// Measured in the original: whenever the death was, the new life's
		// first tick is 2 frames short of a whole count away.
		g.Clock.SpeedTick = false
		g.Clock.SpeedCountdown = max(g.Players.Cur().Speed, 3) - 2
	}
	return true
}

// DEATH_FRAME: shows player frame p for 4 frames.
func (g *Game) deathFrame(p byte) {
	g.setPlayerFrame(p)
	g.updateSprites()
	g.rules.deadFrames(4, hazard.Lying)
	g.keypadCommands()
}

// OUT_OF_LIVES: the current player has lost their last life: the high
// scores, then the next player's turn if anyone has lives left. If nobody
// has, it waits for * or # (WAIT_KEY ends there). A cartridge with Jumpman's
// game over has that instead (meltedOver).
func (g *Game) outOfLives() {
	if g.melts() {
		g.meltedOver()
		return
	}
	g.soundReset()
	g.highScores()
	for _, p := range g.Players.All[:g.Players.Count] {
		if p.Lives != 0 {
			return // NEXT_PLAYER
		}
	}
	g.printTexts(data.KeysHelp)
	g.page.Over = true
	g.inGame = false
	for {
		g.waitKey()
	}
}

// LEVEL_COMPLETE: 30 frames later the bonus goes to the score, one of the
// four level-end tunes plays for 390 frames, then the life bonus (none with
// Rules.NoLifeBonus). With Rules.NoEndPause the tune comes at once, and lasts
// until it's over. A level with the Atari 800
// Jumpman's player ends as in that game, with neither wait nor life bonus.
// Either way the next level then takes the time Jumpman's disk did.
// After the last level (the first time) comes the ending: the original's,
// or a cartridge's own, if it has one.
func (g *Game) levelComplete() {
	g.Players.Cur().TotalBonus += g.Bonus
	if g.atariField() != nil {
		g.atariLevelEnd()
	} else {
		if g.Cartridge.Rules.NoEndPause {
			// The last bomb's sound goes on under the tune, but whistles stop.
			g.play(soundset.FallEnd)
			g.rules.fallEnded()
		} else {
			g.delay30()
			g.soundReset()
		}
		g.addScore(g.Bonus)
		g.drawScore()
		g.soundLasts = 0
		g.play(soundset.LevelEnd)
		if g.Cartridge.Rules.NoEndPause {
			for g.soundLasts > 0 || g.Sound.Playing() {
				g.soundLasts--
				g.waitFrames(1)
			}
		} else {
			g.waitFrames(390)
		}
		g.lifeBonus()
	}
	g.spriteListReset()
	g.updateSprites()
	if g.atariField() != nil || g.Cartridge.Rules.NoEndPause {
		g.waitFrames(atariNextFrames)
		if g.lastTurn() {
			g.waitFrames(atariDiskFrames)
		}
	}
	if g.Flags.RandomLevels || g.Level != g.lastLevel() {
		return
	}
	switch {
	case g.Cartridge.Ending != nil:
		g.rules.ending()
		g.runScene(g.Cartridge.Ending)
	case g.Cartridge.Original:
		g.congratulations()
	}
}

// lastTurn: no player after this one has lives left to play the level, so
// that a new one comes next.
func (g *Game) lastTurn() bool {
	for _, p := range g.Players.All[g.Players.Current+1 : g.Players.Count] {
		if p.Lives != 0 {
			return false
		}
	}
	return true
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
			if p := g.picked; p != nil && !p.Random && (int(g.Level) == p.Last || g.Level == g.lastLevel()) {
				g.gameWon() // doesn't return
			}
			level := g.Level + 1
			if level > g.lastLevel() || g.picked != nil && g.picked.Random {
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
			g.variantLives = g.endLives // PickLevel25
			if g.Flags.RandomLevels && g.picked != nil {
				g.variantLives = g.randomVariant()
			}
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
// it, shows its name and walks the player in along the bottom (or, for
// a cartridge with Jumpman's opening, wipes it in: levelWipe). With more
// than one player, the GET READY screen comes first.
func (g *Game) levelSetup() {
	g.onSecond = false
	g.takeLevelSprites()
	g.Bonus = g.level().Bonus
	g.Clock.Frames = 0
	g.Clock.BonusTick = false
	g.Jumpman.Atari.BonusFrames, g.Jumpman.Atari.NoLegs, g.Jumpman.Atari.Jolt = 0, false, false
	draw := g.Flags.DrawLevel
	g.Flags.DrawLevel = false
	if draw {
		g.at(LevelOpens)
		if g.Cartridge.Opening == cartridge.Wipe {
			g.levelWipe()
		} else {
			g.drawLevel()
			g.showLevelName()
			g.play(soundset.LevelStart)
			g.Jumpman.X, g.Jumpman.Y = 0x00, 0xB5
			g.titleWalk(128)
			g.spriteListReset()
			g.updateSprites()
		}
		if g.SoundSet.TuneBeforeAppear {
			g.waitSound()
		}
	}
	if g.Players.Count != 1 {
		g.getReady()
		g.drawLevel()
	}
	g.drawStatus()
	g.levelInit()
	g.playerStart()
}

// waitSound waits until the sound is over (not in the original), still
// answering * and #.
func (g *Game) waitSound() {
	for g.Sound.Playing() {
		g.waitFrames(1)
	}
}

// PLAYER_START: at the start of a level and after each death: the player
// appears at the level's start, not jumping or falling, with the bullets
// parked.
func (g *Game) playerStart() {
	g.Jumpman.X, g.Jumpman.Y = g.level().StartX, g.level().StartY
	g.Jumpman.Jump.Dir = 0
	g.Jumpman.Fall.BounceDir = 0
	g.Jumpman.Fall.Falling = false
	if g.atariField() != nil {
		g.atariStart()
	}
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
// of 1-9 resumes (* and # still work), as does PauseKey.
func (g *Game) pause() {
	g.soundReset()
	g.printTexts(data.PauseText)
	g.pauseAsked = false
	g.withoutStill(func() {
		// WAIT_NEW_KEY until it isn't 0: a key counts once the keypad was let go.
		for letGo := false; !g.pauseAsked; {
			g.delay6()
			key := g.readKeypadRand()
			if key >= numKeys {
				letGo = true
			} else if letGo {
				if g.starHash(key) != 0 {
					break
				}
				letGo = false
			}
		}
	})
	g.pauseAsked = false
	g.idleReset()
	g.drawStatus()
}

// PauseKey is the keyboard's Pause key, which the original doesn't have: it
// pauses the game, and resumes it. Pressed where the game can't pause yet, as
// Jumpman walks in, it pauses once it can, unless it's pressed again; outside a
// turn it does nothing.
func (g *Game) PauseKey() {
	if g.inTurn {
		g.pauseAsked = !g.pauseAsked
	}
}
