package game

import "jumpman/internal/soundset"

// A level's second screen (cartridge.Level.Second), as the Atari 800 Jumpman's
// level 30, GRAND PUZZLE III, has it: a hazard opens it (hazard.Opener), and
// the turn goes on there, the player where they are, with its shapes, hazards
// and bullets. It isn't in the original. Names in brackets are that game's.

// screenFrames is how long play stops for the second screen to be drawn
// (SecondScreen, StartSecondScreen: measured at speed 4).
const screenFrames = 30

// secondScreen goes on to the level's second screen: play stops, the screen
// black, for as long as that game takes to draw it, but the bullets fly on and
// the bonus counts; the player spins (SecondScreenFx).
func (g *Game) secondScreen() {
	first := g.rules.(*cartridgeRules)
	was, left := g.field.(*pixelField), g.BombsLeft
	g.onSecond = true
	g.takeLevelSprites()
	g.field = g.newPlayfield()
	g.field.build()
	p := g.field.(*pixelField)
	p.step, p.frames, p.blank = was.step, was.frames, true
	p.blankOut()
	g.BombsLeft = left
	g.Screen.Overlay, g.Screen.OverlayBehind = nil, false
	g.field.show()
	g.rules.(*cartridgeRules).goOn(first)

	g.play(soundset.Screen)
	a := &g.Jumpman.Atari
	a.Feet = a.Picture
	g.stopTicks()
	for i := range screenFrames {
		if g.keypadCommands() == 0 || g.pauseAsked {
			g.pause()
		}
		g.waitFrame()
		g.Clock.Frames++
		g.Sound.Send()
		g.Sound.Tick()
		g.updateSprites()
		if a.EndTick--; a.EndTick == 0 {
			a.EndTick = atariEndTicks
		}
		if b := g.rules.(*cartridgeRules).bullets; b != nil {
			b.Frame(world{g})
			b.LateFrame(world{g})
		}
		g.atariBonusFrame()
		g.play(soundset.ScreenStep)
		if i%2 == 1 {
			a.Picture = atariTumble + byte(i/2+1)&3
			g.setPlayerFrame(atariFrames[a.Picture])
		}
		g.spriteListReset()
		g.buildSpriteList()
	}
	g.play(soundset.ScreenEnd)
	g.rules.(*cartridgeRules).moreBullets()
	// The player's ticks, 9 frames apart meanwhile, go on at the game's speed, a
	// fall's too, but not in the next frame.
	next := max(2, g.Players.Cur().Speed-min(g.Players.Cur().Speed, atariEndTicks-a.EndTick))
	a.EndTick = 0
	if a.Moving {
		a.FallWait, a.SlowFall = next, true
	} else {
		g.Clock.SpeedCountdown = next
	}
	p.blank = false
	for c := range p.shown {
		p.shown[c] = p.colour(byte(c))
	}
	g.drawStatus()
}

// stopTicks has the player's ticks come every 9 frames after the last one
// (EndTick) while play stops.
func (g *Game) stopTicks() {
	a := &g.Jumpman.Atari
	pace, next := g.Players.Cur().Speed, g.Clock.SpeedCountdown
	if a.Moving {
		pace, next = 2, a.FallWait
	}
	a.EndTick = atariEndTicks - (pace - next)
	if next == 1 { // a tick due in the next frame comes yet
		a.EndTick = 1
	}
}

// leaveSecond: a life lost on the second screen ends the level: the player is
// gone (LoseLife), and what comes is the level's end.
func (g *Game) leaveSecond() {
	j := &g.Jumpman
	j.Fall = fall{}
	j.Atari.Moving, j.Atari.Dead, j.Atari.Jolt = false, false, false
	g.atariTo(-48, 0)
	g.setPlayerFrame(atariFrames[atariTumble])
}
