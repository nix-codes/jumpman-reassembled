package game

import (
	"jumpman/internal/data"
	"jumpman/internal/os7"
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

// danceMoves are the routines of the dance's moves.
var danceMoves = map[data.DanceMove]func(g *Game){
	data.DanceJumpRight:   func(g *Game) { g.setJump(os7.StickRight) }, // DANCE_JUMP
	data.DanceJumpLeft:    func(g *Game) { g.setJump(os7.StickLeft) },
	data.DanceJumpStep:    (*Game).jumpStep,
	data.DanceWalkRight:   func(g *Game) { g.walkRight(&g.PlayerX) },
	data.DanceWalkLeft:    func(g *Game) { g.walkLeft(&g.PlayerX) },
	data.DanceBounceRight: func(g *Game) { g.bounceInDir(1) }, // DANCE_BOUNCE
	data.DanceBounceLeft:  func(g *Game) { g.bounceInDir(2) },
	data.DanceBounceDown:  func(g *Game) { g.bounceInDir(3) },
	data.DanceBounceStep:  func(g *Game) { g.bounceStep() },
	data.DanceFaceLadder:  func(g *Game) { g.setPlayerFrame(patternFacing) },
	data.DanceHold:        func(g *Game) {}, // the pose holds
}

// endingMovesAddr is where ENDING_MOVES is in the cartridge. The original
// keeps the dance's place as an address in it, in SpecialState[4]-[5],
// and the port keeps the same number, so that its state matches: during
// step i it's the address of the step's second move (dancePlace).
const endingMovesAddr = 0xB20D

// dancePlace is the dance's place during step i: ENDING_MOVES's entries
// are 5 bytes, the first move (2), the ticks (1) and the second move (2).
func dancePlace(i int) int { return endingMovesAddr + i*5 + 3 }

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
	g.copyYXs(data.EndingBirds[:], l12Bird)
	g.copyYXs(data.EndingFires[:], l2Fire)
	g.SpriteAttrs[l2Fire].Colour = red
	g.SpriteAttrs[l2Fire+1].Colour = red
	g.PlayerX, g.PlayerY = endingPlayerX, endingPlayerY
	g.SpecialState[1] = 3
	g.setDanceStep(-1) // the first tick moves on to step 0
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
	pattern := data.L12Flap[g.SpecialState[2]&7]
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
	var move data.DanceMove
	if g.SpecialState[6] == 0 {
		i := g.danceStep() + 1
		step := data.EndingMoves[i]
		move = step.First
		g.SpecialState[6] = step.Ticks
		g.setDanceStep(i)
	} else {
		move = data.EndingMoves[g.danceStep()].Then
	}
	danceMoves[move](g)
}

// danceStep is the step of the dance the player is on (-1 before the
// first), from its place in SpecialState[4]-[5].
func (g *Game) danceStep() int {
	place := int(g.SpecialState[4]) | int(g.SpecialState[5])<<8
	return (place - dancePlace(0)) / 5
}

func (g *Game) setDanceStep(i int) {
	place := dancePlace(i)
	g.SpecialState[4], g.SpecialState[5] = byte(place), byte(place>>8)
}

// COPY_Y_XS: puts sprites from first on at ps.
func (g *Game) copyYXs(ps []data.YX, first int) {
	for i, p := range ps {
		g.copyYX(p, first+i)
	}
}
