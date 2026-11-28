package game

import (
	"jumpman/internal/data"
	"jumpman/internal/os7"
	"jumpman/internal/rom"
	"jumpman/internal/sym"
)

// The ending, after level 12, once: CONGRATULATIONS !!! between two
// towers topped with fires, the three level 12 birds flying across, and
// the player dancing through ENDING_MOVES. The game then goes on at
// random levels (NextPlayer).
//
// SpecialState[0] is the fires' animation step (L2_ANIMATE), [1] the
// frames until the birds next move, [2] their flap, [3] the frames until
// the next dance tick, [4]-[5] the dance's place in ENDING_MOVES (an
// address), and [6] the ticks left of its step.

const (
	soundEnding1   = 15
	soundEnding2   = 16
	endingBackdrop = 0x04 // dark blue
	endingFrames   = 560
	endingPlayerX  = 0x7B
	endingPlayerY  = 0x75
	patternFacing  = 0x54 // facing the ladder, as StandFrame shows
)

// danceRoutines are the routines ENDING_MOVES names, by address: each
// step has one for its first tick and one for the others.
var danceRoutines = map[int]func(g *Game){
	sym.DanceJumpRight:   func(g *Game) { g.setJump(os7.StickRight) }, // DANCE_JUMP
	sym.DanceJumpLeft:    func(g *Game) { g.setJump(os7.StickLeft) },
	sym.JumpStep:         (*Game).jumpStep,
	sym.WalkRight:        func(g *Game) { g.walkRight(&g.PlayerX) },
	sym.WalkLeft:         func(g *Game) { g.walkLeft(&g.PlayerX) },
	sym.DanceBounceRight: func(g *Game) { g.bounceInDir(1) }, // DANCE_BOUNCE
	sym.DanceBounceLeft:  func(g *Game) { g.bounceInDir(2) },
	sym.DanceBounceDown:  func(g *Game) { g.bounceInDir(3) },
	sym.BounceStep:       func(g *Game) { g.bounceStep() },
	sym.DanceFaceLadder:  func(g *Game) { g.setPlayerFrame(patternFacing) },
	sym.DanceHold:        func(g *Game) {}, // the pose holds
}

// CONGRATULATIONS: sets up the scene, then each frame for 560 frames:
// every 3rd the birds fly a pixel left, flapping, and the fires step;
// every 4th the dance ticks.
func (g *Game) congratulations() {
	g.bios.Mode1()
	g.bios.InitTable(os7.NameTable, textNames)
	g.setBackdrop(endingBackdrop)
	g.bios.InitTable(os7.ColourTable, textColours)
	g.clearNames()
	g.displayOn()
	g.printTexts(data.EndingText)
	g.drawCommands(data.EndingScene)
	g.bios.PlayIt(soundEnding1)
	g.bios.PlayIt(soundEnding2)
	g.copyYXs(sym.EndingBirds, l12Bird, l12Birds)
	g.copyYXs(sym.EndingFires, l2Fire, 2)
	g.SpriteAttrs[l2Fire].Colour = red
	g.SpriteAttrs[l2Fire+1].Colour = red
	g.PlayerX, g.PlayerY = endingPlayerX, endingPlayerY
	g.SpecialState[1] = 3
	g.setDanceStep(sym.EndingMoves - 2) // the first tick moves on to step 0
	g.Contact = 0
	g.SpecialState[6] = 1

	for range endingFrames {
		g.delay1()
		g.keypadCommands()
		g.SpecialState[1]--
		if g.SpecialState[1] == 0 {
			g.SpecialState[1] = 3
			g.endingFlyBirds()
			l2Animate(g)
		}
		g.endingDanceTick()
		// CONGRATULATIONS.draw
		g.spriteListReset()
		g.addSprites(l12Birds, l12Bird)
		g.addSprites(2, l2Fire)
		g.addPlayer()
		g.updateSprites()
	}
	g.spriteListReset()
	g.updateSprites()
}

// The birds fly a pixel left, with the next frame of their flap.
func (g *Game) endingFlyBirds() {
	g.SpecialState[2]++
	pattern := rom.Byte(sym.L12Flap + int(g.SpecialState[2]&7))
	for i := range l12Birds {
		g.SpriteAttrs[l12Bird+i].X--
		g.SpriteAttrs[l12Bird+i].Pattern = pattern
	}
}

// CONGRATULATIONS.dance_tick: every 4th frame the player takes a step
// and the dance ticks: a step's first tick runs its first routine, and
// moves the place on to its other routine, which the others run.
func (g *Game) endingDanceTick() {
	g.SpecialState[3]++
	if g.SpecialState[3]&3 != 0 {
		return
	}
	g.StepCount++
	g.SpecialState[6]--
	var routine int
	if g.SpecialState[6] == 0 {
		step := g.danceStep() + 2
		routine = rom.Word(step)
		g.SpecialState[6] = rom.Byte(step + 2)
		g.setDanceStep(step + 3)
	} else {
		routine = rom.Word(g.danceStep())
	}
	danceRoutines[routine](g)
}

func (g *Game) danceStep() int { return int(g.SpecialState[4]) | int(g.SpecialState[5])<<8 }

func (g *Game) setDanceStep(addr int) {
	g.SpecialState[4], g.SpecialState[5] = byte(addr), byte(addr>>8)
}

// COPY_Y_XS: sets n sprites' Y and X, from first on, from the pairs at
// addr.
func (g *Game) copyYXs(addr int, first, n int) {
	for i := range n {
		g.copyYX(addr+i*2, first+i)
	}
}
