package game

import (
	"jumpman/internal/data"
	"jumpman/internal/os7"
)

// The ending, after level 12, once: CONGRATULATIONS !!! between two
// towers topped with fires, the three level 12 birds flying across, and
// the player dancing through ENDING_MOVES. The game then goes on at
// random levels (NextPlayer).

// endingState is the ending's SPECIAL_STATE. Only birdWait, dancePlace
// and stepTicks are set at its start: the others start from what level
// 12 left.
type endingState struct {
	fires      animStep // byte 0: the fires' animation step
	birdWait   byte     // 1: the frames until the birds next move
	flap       byte     // 2: the birds' flap
	danceClock byte     // 3: counts frames; the dance ticks every 4th
	dancePlace uint16   // 4-5: the dance's place in ENDING_MOVES (see endingMovesAddr)
	stepTicks  byte     // 6: the ticks left of the dance's step

	// Not in SPECIAL_STATE: the positions of the birds (sprites 28-30)
	// and the fires (18-19).
	birds   [l12Birds]data.YX
	firePos [2]data.YX
}

func (s *endingState) loadSprites(t *[32]os7.SpriteAttr) {
	loadYX(t, l12Bird, s.birds[:])
	loadYX(t, l2Fire, s.firePos[:])
}

func (s *endingState) drawSprites(t *[32]os7.SpriteAttr) {
	drawYX(t, l12Bird, s.birds[:])
	drawYX(t, l2Fire, s.firePos[:])
}

func (s *endingState) pack(b *[specialSize]byte) {
	b[0], b[1], b[2], b[3] = byte(s.fires), s.birdWait, s.flap, s.danceClock
	b[4], b[5], b[6] = byte(s.dancePlace), byte(s.dancePlace>>8), s.stepTicks
}

func (s *endingState) unpack(b *[specialSize]byte) {
	s.fires, s.birdWait, s.flap, s.danceClock = animStep(b[0]), b[1], b[2], b[3]
	s.dancePlace, s.stepTicks = uint16(b[4])|uint16(b[5])<<8, b[6]
}

func (g *Game) ending() *endingState { return specialState[endingState](g) }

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
	data.DanceWalkRight:   func(g *Game) { g.walkRight(&g.Jumpman.X) },
	data.DanceWalkLeft:    func(g *Game) { g.walkLeft(&g.Jumpman.X) },
	data.DanceBounceRight: func(g *Game) { g.bounceInDir(1) }, // DANCE_BOUNCE
	data.DanceBounceLeft:  func(g *Game) { g.bounceInDir(2) },
	data.DanceBounceDown:  func(g *Game) { g.bounceInDir(3) },
	data.DanceBounceStep:  func(g *Game) { g.bounceStep() },
	data.DanceFaceLadder:  func(g *Game) { g.setPlayerFrame(patternFacing) },
	data.DanceHold:        func(g *Game) {}, // the pose holds
}

// endingMovesAddr is where ENDING_MOVES is in the cartridge. The original
// keeps the dance's place as an address in it, and the port keeps the
// same number, so that its state matches: during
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
	s := g.ending()
	g.takeSprites(s)
	s.birds, s.firePos = data.EndingBirds, data.EndingFires
	g.SpriteAttrs[l2Fire].Colour = red
	g.SpriteAttrs[l2Fire+1].Colour = red
	g.Jumpman.X, g.Jumpman.Y = endingPlayerX, endingPlayerY
	s.birdWait = 3
	g.setDanceStep(-1) // the first tick moves on to step 0
	g.Jumpman.Contact = 0
	s.stepTicks = 1

	for range endingFrames {
		g.delay1()
		g.keypadCommands()
		s.birdWait--
		if s.birdWait == 0 {
			s.birdWait = 3
			g.endingFlyBirds()
			g.animateFires(&s.fires)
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
	s := g.ending()
	s.flap++
	pattern := data.L12Flap[s.flap&7]
	for i := range l12Birds {
		s.birds[i].X--
		g.SpriteAttrs[l12Bird+i].Pattern = pattern
	}
}

// CONGRATULATIONS.dance_tick: every 4th frame the player takes a step
// and the dance ticks: a step's first tick runs its first routine, and
// moves the place on to its other routine, which the others run.
func (g *Game) endingDanceTick() {
	s := g.ending()
	s.danceClock++
	if s.danceClock&3 != 0 {
		return
	}
	g.Jumpman.Steps++
	s.stepTicks--
	var move data.DanceMove
	if s.stepTicks == 0 {
		i := g.danceStep() + 1
		step := data.EndingMoves[i]
		move = step.First
		s.stepTicks = step.Ticks
		g.setDanceStep(i)
	} else {
		move = data.EndingMoves[g.danceStep()].Then
	}
	danceMoves[move](g)
}

// danceStep is the step of the dance the player is on (-1 before the
// first), from its place.
func (g *Game) danceStep() int {
	return (int(g.ending().dancePlace) - dancePlace(0)) / 5
}

func (g *Game) setDanceStep(i int) { g.ending().dancePlace = uint16(dancePlace(i)) }
