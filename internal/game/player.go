package game

import (
	"slices"

	"jumpman/internal/data"
	"jumpman/internal/os7"
)

// The player's movement, on each game-speed tick: SpriteLadders looks at
// where the player stands, then a jump goes on, or the joystick moves
// them. Falls run every other frame (FallStep).

const (
	bottomY    = 0xA3 // PLAYER_Y at the bottom of the screen (BOTTOM_Y)
	hiddenY    = 0xDF // a sprite parked off screen (HIDDEN_Y)
	ladderFoot = 0x9D // PLAYER_Y at the foot of a ladder on the bottom floor

	soundClimb    = 36
	soundWalk     = 35
	soundJump     = 29
	soundBounce   = 30
	soundFall     = 32
	soundAppear   = 33
	soundBombTake = 31
)

// Player patterns.
const (
	patternJumpRight = 0x1C
	patternJumpLeft  = 0x14
	patternOnLadder  = 0x54 // facing the ladder; also jumping up
)

// Sprites 8-11: transparent masks. Listed before the player they hide
// the lines they cover, the chip showing only four sprites on a line.
const (
	maskSprite = 8
	maskParkY  = 0xAD // over the top of the status panel
)

// SPRITE_LADDERS: on the game-speed tick, unless falling: adds what the
// level's columns say to Contact (on a ladder's column, or 2 pixels off
// one and on which side, or on a wavy line's), starts a fall at the
// bottom of the screen, then goes on with the jump or the joystick. On
// level 3 a sprite collision counts as touching a ladder: its ladders are
// sprites.
func (g *Game) spriteLadders() {
	if g.Flags.Falling {
		return
	}
	if g.VDPStatus&0x20 != 0 && g.Level == 3 {
		g.Contact |= touchLadder
	}
	if g.PlayerY == bottomY {
		g.startFall()
		return
	}
	if g.xInList(g.level().LadderColumns, 0) {
		g.Contact |= atLadderColumn
	}
	if g.xInList(g.level().LadderColumns, 0xFE) { // a ladder 2 pixels to the right
		g.Contact |= atLadderColumn | nearLadderColumn
		g.NudgeSide &^= nudgeLeft
	}
	if g.xInList(g.level().LadderColumns, 2) { // a ladder 2 pixels to the left
		g.Contact |= atLadderColumn | nearLadderColumn
		g.NudgeSide |= nudgeLeft
	}
	if g.xInList(g.level().WavyColumns, 0) {
		g.Contact |= atWavyColumn
	}
	if g.JumpDir != 0 {
		g.jumpStep()
		return
	}
	g.readJoystick()
}

// X_IN_LIST: whether PlayerX is one of xs, plus offset.
func (g *Game) xInList(xs []byte, offset byte) bool {
	for _, x := range xs {
		if x+offset == g.PlayerX {
			return true
		}
	}
	return false
}

// READ_JOYSTICK: a direction with fire jumps; otherwise the stick moves
// the player.
func (g *Game) readJoystick() {
	stick, fire := g.bios.Decoder(0, false)
	if stick&0x0F != 0 {
		g.idleReset()
		if fire != 0 {
			g.startJump(stick)
			return
		}
	}
	g.stickMove(stick)
}

// STICK_MOVE: up and down climb a ladder, left and right walk along what
// the player stands on. With nothing pressed, wavy lines carry the player
// down and dotted lines carry them up. Then, if nothing holds the player
// up, they step off: down 2 pixels the first time, a fall the second.
func (g *Game) stickMove(stick byte) {
	g.standFrame()
	c := g.Contact
	if stick != 0 || c.has(touchDotted) || c.has(touchWavy|atWavyColumn) {
		g.StepCount++
	}

	// What CHECK_FOOTING tests: Contact, except after a nudge onto a
	// ladder, when the original's pointer has moved on to NudgeSide.
	footing := &g.Contact

	climb := false
	switch {
	case stick&os7.StickUp != 0 && c.has(onLadder):
		g.PlayerY -= 2
		climb = true
	case stick&os7.StickDown != 0 && c.has(onLadder) &&
		!(c.has(standing) && g.PlayerY == ladderFoot):
		g.PlayerY += 2
		climb = true
	}
	if climb {
		if c.has(nearLadderColumn) {
			footing = &g.NudgeSide
			if g.NudgeSide.has(nudgeLeft) {
				g.PlayerX -= 2
			} else {
				g.PlayerX += 2
			}
		}
		g.stepFrame(data.ClimbFrames, soundClimb)
	} else {
		switch {
		case c.has(touchWavy | atWavyColumn):
			g.PlayerY += 2
			g.lineFrame()
		case c.has(touchDotted) && !c.has(touchLadder):
			g.PlayerY -= 2
			g.lineFrame()
		}
		footed := c.has(touchDotted) || c.has(standing)
		switch {
		case stick&os7.StickLeft != 0 && footed:
			g.PlayerX -= 2
			g.stepFrame(data.WalkLeftFrames, soundWalk)
		case stick&os7.StickRight != 0 && footed:
			g.PlayerX += 2
			g.stepFrame(data.WalkRightFrames, soundWalk)
		}
	}

	// STICK_MOVE.check_footing
	f := *footing
	if f.has(touchDotted) || f.has(touchWavy) || f.has(standing) || f.has(onLadder) {
		g.Flags.SteppedOffEdge = false
		return
	}
	// STICK_MOVE.step_off_edge
	if g.Flags.SteppedOffEdge {
		g.startFall()
		return
	}
	g.Flags.SteppedOffEdge = true
	g.PlayerY += 2
}

// STAND_FRAME: the player standing, or facing the ladder when on one.
func (g *Game) standFrame() {
	if g.Contact.has(onLadder) {
		g.setPlayerFrame(patternOnLadder)
		return
	}
	g.setPlayerFrame(patternStanding)
}

// LINE_FRAME: the player riding a dotted or wavy line, silently.
func (g *Game) lineFrame() { g.stepFrame(data.LineFrames, 0) }

// TUMBLE_FRAME: the next frame of the falling player's tumble.
func (g *Game) tumbleFrame() { g.pickFrame(data.TumbleFrames, g.FallFrame) }

// END_JUMP: the jump has landed: the player stands, and the joystick
// takes over again at once.
func (g *Game) endJump() {
	g.JumpDir = 0
	g.setPlayerFrame(patternStanding)
	g.readJoystick()
}

// START_JUMP: a direction with fire. Up, left and right jump (and
// combinations of them); down with fire is just down.
func (g *Game) startJump(stick byte) {
	dir := stick & (os7.StickUp | os7.StickRight | os7.StickLeft)
	if dir == 0 {
		g.stickMove(stick)
		return
	}
	g.bios.PlayIt(soundJump)
	g.setJump(dir)
}

// SET_JUMP: starts a jump in direction dir: its frame, and the start of
// the arc.
func (g *Game) setJump(dir byte) {
	g.JumpDir = dir
	switch {
	case dir&os7.StickRight != 0:
		g.setPlayerFrame(patternJumpRight)
	case dir&os7.StickLeft != 0:
		g.setPlayerFrame(patternJumpLeft)
	default:
		g.setPlayerFrame(patternOnLadder)
	}
	g.JumpPos = 0
	g.jumpStep()
}

// JUMP_STEP: one step along JUMP_ARC, plus 2 pixels sideways for a jump
// left or right. From the 8th step on, landing on something, a ladder or
// a line ends the jump. Past the end of the arc the player falls.
func (g *Game) jumpStep() {
	if g.JumpPos >= 8 {
		c := g.Contact
		if c.has(standing) || c.has(touchDotted) || c.has(onLadder) || c.has(onWavyLine) {
			g.endJump()
			return
		}
	}
	dy, end := arcStep(data.JumpArc, g.JumpPos)
	g.JumpPos++
	if end {
		g.startFall()
		return
	}
	g.PlayerY += dy
	if g.JumpDir&os7.StickRight != 0 {
		g.PlayerX += 2
	}
	if g.JumpDir&os7.StickLeft != 0 {
		g.PlayerX -= 2
	}
}

// START_FALL: the player falls (a jump that found nothing, a step off an
// edge, a hit, or the bottom of the screen), with the falling whistle,
// sound 32, which the game builds in its sound table (fallNotes).
func (g *Game) startFall() {
	if g.Flags.Falling {
		return
	}
	g.Flags.Falling = true
	g.tumbleFrame()
	g.Sounds[data.FallSound-1].Notes = slices.Clone(data.FallNoteTemplate)
	g.fallPitch()
	g.bios.PlayIt(soundFall)
}

// FALL_STEP: while the player falls, every other frame: down 2 pixels,
// or bouncing along FALL_ARC after landing on something, so they bounce
// down the level. It returns true when the fall reaches the bottom: every
// death ends this way.
func (g *Game) fallStep() (died bool) {
	if !g.Flags.Falling {
		return false
	}
	odd := g.Clock.OddFrame
	g.Clock.OddFrame = false
	if !odd {
		return false
	}
	if g.BounceDir != 0 {
		return g.bounceStep()
	}
	return g.fallDrop()
}

// FALL_DROP: falling straight down: the whistle drops, then at the bottom
// the fall ends, on landing the player bounces, else drops 2 pixels.
func (g *Game) fallDrop() (died bool) {
	g.fallPitch()
	if g.PlayerY == bottomY {
		return g.reachedBottom()
	}
	if g.Contact.has(standing) {
		return g.startBounce()
	}
	g.PlayerY += 2
	return false
}

// REACHED_BOTTOM: ends the falling whistle: its repeat becomes an end.
func (g *Game) reachedBottom() (died bool) {
	g.fallNotes()[1].Kind = os7.End
	return true
}

// START_BOUNCE: the falling player landed: a bounce in a random
// direction (1 right, 2 left, 3 straight down). The sound plays again for
// each random number that comes up 0.
func (g *Game) startBounce() (died bool) {
	for {
		g.bios.PlayIt(soundBounce)
		if dir := g.bios.RandGen() & 3; dir != 0 {
			return g.bounceInDir(dir)
		}
	}
}

// BOUNCE_IN_DIR: starts a FALL_ARC bounce in direction dir.
func (g *Game) bounceInDir(dir byte) (died bool) {
	g.BounceDir = dir
	g.ArcStep = 0
	return g.bounceStep()
}

// BOUNCE_STEP: one step of a bounce along FALL_ARC, tumbling. At the end
// of the arc the fall goes on straight down.
func (g *Game) bounceStep() (died bool) {
	g.FallFrame++
	dy, end := arcStep(data.FallArc, g.ArcStep)
	g.ArcStep++
	if end {
		g.BounceDir = 0
		return g.fallDrop()
	}
	g.PlayerY += dy
	if g.PlayerY == bottomY {
		return g.reachedBottom()
	}
	switch g.BounceDir {
	case 1:
		g.PlayerX += 2
	case 2:
		g.PlayerX -= 2
	}
	g.tumbleFrame()
	return false
}

// arcStep is step i of arc as a change to a sprite's Y, and whether the
// arc has ended there (the original's arcs end with $FF). The original
// never reads past an arc's end.
func arcStep(arc []int8, i byte) (dy byte, end bool) {
	if int(i) == len(arc) {
		return 0, true
	}
	return byte(arc[i]), false
}

// FALL_PITCH: the falling whistle's tone period, from PlayerY: the lower
// the player, the lower the note.
func (g *Game) fallPitch() {
	period := 0x5000 + int(g.PlayerY+0x10)*4 + 0x50
	g.fallNotes()[0].Tone = uint16(period)
}

// fallNotes are the falling whistle's notes, as StartFall built them:
// FALL_NOTE.
func (g *Game) fallNotes() []os7.Note { return g.Sounds[data.FallSound-1].Notes }

// PLAYER_APPEARS: the player appears from the feet up: the four masks
// start just above the feet and rise a pixel every 6 frames for 10 steps,
// hiding the lines they cover. Then they're parked over the status panel.
func (g *Game) playerAppears() {
	g.at(PlayerAppears)
	g.findNearTiles()
	g.findContact()
	g.Contact |= atLadderColumn
	g.standFrame()
	g.bios.PlayIt(soundAppear)
	masks := g.SpriteAttrs[maskSprite : maskSprite+4]
	for i := range masks {
		masks[i].Y = g.PlayerY - 6
	}
	g.spriteListReset()
	g.addLevelSprites()
	g.addSprites(4, maskSprite)
	g.addPlayer()
	for range 10 {
		g.updateSprites()
		g.delay6()
		for i := range masks {
			masks[i].Y--
		}
		g.keypadCommands()
	}
	for i := range masks {
		masks[i].Y = maskParkY
	}
}

// HIDE_OBJECTS: parks sprites 4-7 (the bullets, or level 4's falling
// objects) off screen.
func (g *Game) hideObjects() {
	g.editSprites(func(t *[32]os7.SpriteAttr) {
		for i := 4; i < 8; i++ {
			t[i].Y = hiddenY
			t[i].Colour &^= earlyClock
		}
	})
}
