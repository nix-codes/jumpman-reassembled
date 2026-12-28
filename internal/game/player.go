package game

import (
	"jumpman/internal/hazard"
	"slices"

	"jumpman/internal/data"
	"jumpman/internal/input"
	"jumpman/internal/screen"
	"jumpman/internal/sound"
	"jumpman/internal/soundset"
)

// The player's movement, on each game-speed tick: SpriteLadders looks at
// where the player stands, then a jump goes on, or the joystick moves
// them. Falls run every other frame (FallStep).

const (
	bottomY    = 0xA3 // PLAYER_Y at the bottom of the screen (BOTTOM_Y)
	hiddenY    = 0xDF // a sprite parked off screen (HIDDEN_Y)
	ladderFoot = 0x9D // PLAYER_Y at the foot of a ladder on the bottom floor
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
// sprites. So it does on other cartridges' levels with ladder hazards.
func (g *Game) spriteLadders() {
	if g.atariField() != nil {
		g.atariTick()
		return
	}
	if g.Jumpman.Fall.Falling {
		return
	}
	if g.VDPStatus&0x20 != 0 && g.rules.spriteLadders() {
		g.Jumpman.Contact |= touchLadder
	}
	if g.Jumpman.Y == bottomY {
		g.startFall()
		return
	}
	if g.Cartridge.Rules.WideWalk {
		g.Jumpman.Figure.Phase++
		g.wideWalkColumns()
	} else {
		g.findColumns()
	}
	if g.Jumpman.Jump.Dir != 0 {
		g.jumpStep()
		return
	}
	g.readJoystick()
}

// SPRITE_LADDERS.columns: what the level's columns add to Contact.
func (g *Game) findColumns() {
	if g.xInList(g.field.ladderColumns(), 0) {
		g.Jumpman.Contact |= atLadderColumn
	}
	if g.xInList(g.field.ladderColumns(), 0xFE) { // a ladder 2 pixels to the right
		g.Jumpman.Contact |= atLadderColumn | nearLadderColumn
		g.Jumpman.NudgeSide &^= nudgeLeft
	}
	if g.xInList(g.field.ladderColumns(), 2) { // a ladder 2 pixels to the left
		g.Jumpman.Contact |= atLadderColumn | nearLadderColumn
		g.Jumpman.NudgeSide |= nudgeLeft
	}
	if g.xInList(g.field.wavyColumns(), 0) {
		g.Jumpman.Contact |= atWavyColumn
	}
}

// Rules.WideWalk's steps, in pixels. In Jumpman the player's X, walking or
// jumping, is always a whole number of walking steps (2 colour clocks)
// from every ladder's and rope's: exactly on it or a step or more off.
// Here jumps go 2 pixels at a time, and leave the player up to a pixel
// beside those places; "within a step" is so within wideReach.
const (
	walkStep  = 2
	wideStep  = 3
	wideReach = wideStep + 1 // a step either side of a column, and the pixel
	jumpReach = 1            // on the column, and the pixel
)

// wideWalkColumns: findColumns with Rules.WideWalk, as in Jumpman: a
// ladder or a rope can be used from its column and from a walking step
// either side (FindLadder, SlideDown), but a jump to the side ends
// only on the column itself (JumpGrabLadder).
func (g *Game) wideWalkColumns() {
	reach := wideReach
	if g.Jumpman.Jump.Dir&(input.StickLeft|input.StickRight) != 0 {
		reach = jumpReach
	}
	if _, ok := g.columnNear(g.field.ladderColumns(), reach); ok {
		g.Jumpman.Contact |= atLadderColumn
	}
	if _, ok := g.columnNear(g.field.wavyColumns(), reach); ok {
		g.Jumpman.Contact |= atWavyColumn
	}
}

// columnNear is the column nearest to the player's X, and whether it's
// no more than reach away.
func (g *Game) columnNear(xs []byte, reach int) (x byte, ok bool) {
	for _, c := range xs {
		d := int(c) - int(g.Jumpman.X)
		if d = max(d, -d); d <= reach {
			x, ok, reach = c, true, d-1
		}
	}
	return x, ok
}

// X_IN_LIST: whether PlayerX is one of xs, plus offset.
func (g *Game) xInList(xs []byte, offset byte) bool {
	for _, x := range xs {
		if x+offset == g.Jumpman.X {
			return true
		}
	}
	return false
}

// READ_JOYSTICK: a direction with fire jumps; otherwise the stick moves
// the player. A cartridge level's hazard can push them (hazard.Pusher):
// its direction, with fire, instead of the joystick. On a level whose
// hazards take the fire button (hazard.Shooter), the player's own fire
// doesn't jump. One that has frozen the player (hazard.Freezer) lets go of both.
func (g *Game) readJoystick() {
	stick, fire := g.joystick()
	if g.forced == nil {
		if g.rules.takesFire(stick) {
			fire = 0
		}
		if g.rules.frozen() {
			stick, fire = 0, 0
		}
		if d := g.rules.push(); d != 0 {
			stick, fire = d, 1
		}
	}
	if stick&0x0F != 0 {
		g.idleReset()
		// Jumpman's player jumps only from what holds them up (OnGround).
		grounded := !g.Cartridge.Rules.WideWalk || g.Jumpman.Contact.supported()
		if fire != 0 && grounded {
			g.startJump(stick)
			return
		}
	}
	g.stickMove(stick)
}

// joystick is the player's joystick, or the one a scene's demo holds.
func (g *Game) joystick() (stick, fire byte) {
	if f := g.forced; f != nil {
		return f.stick, f.fire
	}
	return g.Input[0].Decode(false)
}

// STICK_MOVE: up and down climb a ladder, left and right walk along what
// the player stands on. With nothing pressed, wavy lines carry the player
// down and dotted lines carry them up. Then, if nothing holds the player
// up, they step off: down 2 pixels the first time, a fall the second.
func (g *Game) stickMove(stick byte) {
	g.standFrame()
	c := g.Jumpman.Contact
	if stick != 0 || c.has(touchDotted) || c.has(touchWavy|atWavyColumn) {
		g.Jumpman.Steps++
	}

	wide := g.Cartridge.Rules.WideWalk
	if wide {
		defer g.idleFigure(g.Jumpman.X, g.Jumpman.Y)
	}
	if wide && !c.supported() && !g.Jumpman.Fall.SteppedOffEdge {
		// FirstAirFrame: the drop, and the player still walks as if they
		// stood. (Jumpman's climb on too, and fall off the top of a ladder
		// if up is held there; here they stay at it, as Junior's.)
		g.Jumpman.Fall.SteppedOffEdge = true
		g.Jumpman.Y += 2
		g.walk(stick)
		return
	}

	// What CHECK_FOOTING tests: Contact, except after a nudge onto a
	// ladder, when the original's pointer has moved on to NudgeSide.
	footing := &g.Jumpman.Contact

	climb := false
	switch {
	case stick&input.StickUp != 0 && c.has(onLadder):
		g.Jumpman.Y -= 2
		climb = true
	case stick&input.StickDown != 0 && c.has(onLadder) && !g.field.ladderFoot():
		g.Jumpman.Y += 2
		climb = true
	}
	if climb {
		if x, ok := g.columnNear(g.field.ladderColumns(), wideReach); wide && ok {
			g.Jumpman.X = x
		} else if c.has(nearLadderColumn) {
			footing = &g.Jumpman.NudgeSide
			if g.Jumpman.NudgeSide.has(nudgeLeft) {
				g.Jumpman.X -= 2
			} else {
				g.Jumpman.X += 2
			}
		}
		g.Jumpman.Figure.Pose = climbing
		g.stepFrame(data.ClimbFrames, &soundset.Climb)
	} else {
		switch {
		case c.has(touchWavy | atWavyColumn):
			g.Jumpman.Y += 2
			g.Jumpman.Figure.Pose = riding
			g.lineFrame()
		case c.has(touchDotted) && !c.has(touchLadder):
			g.Jumpman.Y -= 2
			g.Jumpman.Figure.Pose = riding
			g.lineFrame()
		}
		if c.has(touchDotted) || c.has(standing) {
			g.walk(stick)
		}
	}

	// STICK_MOVE.check_footing
	f := *footing
	if f.supported() {
		g.Jumpman.Fall.SteppedOffEdge = false
		return
	}
	// STICK_MOVE.step_off_edge
	if g.Jumpman.Fall.SteppedOffEdge {
		g.startFall()
		return
	}
	g.Jumpman.Fall.SteppedOffEdge = true
	g.Jumpman.Y += 2
}

// supported: whether c holds the player up.
func (c contact) supported() bool {
	return c.has(touchDotted) || c.has(touchWavy) || c.has(standing) || c.has(onLadder)
}

// STICK_MOVE.walk: a step left or right, if the stick says so.
func (g *Game) walk(stick byte) {
	switch {
	case stick&input.StickLeft != 0:
		g.walkBy(-1)
		g.Jumpman.Figure.Pose = walkingLeft
		g.stepFrame(data.WalkLeftFrames, &soundset.Walk)
	case stick&input.StickRight != 0:
		g.walkBy(1)
		g.Jumpman.Figure.Pose = walkingRight
		g.stepFrame(data.WalkRightFrames, &soundset.Walk)
	}
}

// walkBy moves the player a step in direction dir, -1 or 1. A wide step
// off the screen's side ends where airStep's do.
func (g *Game) walkBy(dir int) {
	if !g.Cartridge.Rules.WideWalk {
		g.Jumpman.X += byte(dir * walkStep)
		return
	}
	x := int(g.Jumpman.X) + dir*wideStep
	if g.Cartridge.Rules.EdgeFalls && (x < 0 || x > offScreenX) {
		x = offScreenX
	}
	g.Jumpman.X = byte(x)
}

// STAND_FRAME: the player standing, or facing the ladder when on one.
func (g *Game) standFrame() {
	if g.Jumpman.Contact.has(onLadder) {
		g.setPlayerFrame(patternOnLadder)
		return
	}
	g.setPlayerFrame(patternStanding)
}

// LINE_FRAME: the player riding a dotted or wavy line, silently.
func (g *Game) lineFrame() { g.stepFrame(data.LineFrames, nil) }

// TUMBLE_FRAME: the next frame of the falling player's tumble.
func (g *Game) tumbleFrame() { g.pickFrame(data.TumbleFrames, g.Jumpman.Fall.Frame) }

// END_JUMP: the jump has landed: the player stands, and the joystick
// takes over again at once.
func (g *Game) endJump() {
	g.Jumpman.Jump.Dir = 0
	g.setPlayerFrame(patternStanding)
	g.readJoystick()
}

// START_JUMP: a direction with fire. Up, left and right jump (and
// combinations of them); down with fire is just down.
func (g *Game) startJump(stick byte) {
	dir := stick & (input.StickUp | input.StickRight | input.StickLeft)
	if dir == 0 {
		g.stickMove(stick)
		return
	}
	g.play(soundset.Jump)
	g.setJump(dir)
	if g.forced == nil { // not in a scene's demo, which has no level
		g.rules.jumped()
	}
}

// SET_JUMP: starts a jump in direction dir: its frame, and the start of
// the arc.
func (g *Game) setJump(dir byte) {
	g.Jumpman.Jump.Dir = dir
	switch {
	case dir&input.StickRight != 0:
		g.setPlayerFrame(patternJumpRight)
	case dir&input.StickLeft != 0:
		g.setPlayerFrame(patternJumpLeft)
	default:
		g.setPlayerFrame(patternOnLadder)
	}
	g.Jumpman.Jump.Pos = 0
	g.jumpStep()
}

// JUMP_STEP: one step along JUMP_ARC, plus 2 pixels sideways for a jump
// left or right. From the 8th step on, landing on something, a ladder or
// a line ends the jump; but by the cartridge's rules a jump straight up
// can go past ladders and wavy lines, and end on one only at the arc's
// end. Past the end of the arc the player falls.
func (g *Game) jumpStep() {
	if g.Jumpman.Jump.Pos >= 8 {
		c := g.Jumpman.Contact
		up, rules := g.Jumpman.Jump.Dir == input.StickUp, g.Cartridge.Rules
		if c.has(standing) || c.has(touchDotted) ||
			c.has(onLadder) && !(up && rules.JumpUpPassesLadders) ||
			c.has(onWavyLine) && !(up && rules.JumpUpPassesRopes) {
			g.ontoColumn(c)
			g.endJump()
			return
		}
	}
	dy, end := arcStep(data.JumpArc, g.Jumpman.Jump.Pos)
	g.Jumpman.Jump.Pos++
	if end {
		if c := g.Jumpman.Contact; c.has(onLadder) || c.has(onWavyLine) {
			g.endJump() // a jump up, on what it passed
			return
		}
		g.startFall()
		return
	}
	g.Jumpman.Y += dy
	if g.Jumpman.Jump.Dir&input.StickRight != 0 {
		g.airStep(2)
	}
	if g.Jumpman.Jump.Dir&input.StickLeft != 0 {
		g.airStep(-2)
	}
}

// ontoColumn: with Rules.WideWalk, a jump to the side that a ladder or a
// rope ends is on its column, as Jumpman's are, not a pixel beside it.
func (g *Game) ontoColumn(c contact) {
	if !g.Cartridge.Rules.WideWalk || c.has(standing) || c.has(touchDotted) {
		return
	}
	xs := g.field.wavyColumns()
	if c.has(onLadder) {
		xs = g.field.ladderColumns()
	}
	if x, ok := g.columnNear(xs, jumpReach); ok {
		g.Jumpman.X = x
	}
}

// offScreenX is the player's X from which their outline is off the right
// edge: where a step off either side of the screen takes them.
const offScreenX = 0xFE

// offScreen: the player has gone off the side of the screen, on a
// cartridge where they don't come in at the other (Rules.EdgeFalls).
func (g *Game) offScreen() bool { return g.Cartridge.Rules.EdgeFalls && g.Jumpman.X >= offScreenX }

// airStep is a jump's or a bounce's step sideways. Off the screen the
// player stays there, to fall, touching nothing.
func (g *Game) airStep(dx int) {
	if !g.offScreen() {
		g.Jumpman.X += byte(dx)
	}
}

// START_FALL: the player falls (a jump that found nothing, a step off an
// edge, a hit, or the bottom of the screen), with the falling whistle,
// sound 32, which the game builds in its sound table (fallNotes).
func (g *Game) startFall() {
	if g.Jumpman.Fall.Falling {
		return
	}
	g.Jumpman.Fall.Falling = true
	if g.atariField() != nil {
		return // it moves on their next tick (atariTick)
	}
	g.tumbleFrame()
	g.startWhistle()
}

// startWhistle starts the falling whistle.
func (g *Game) startWhistle() {
	g.fallSong().Notes = slices.Clone(data.FallNoteTemplate)
	g.fallPitch()
	g.playAt(soundset.Fall, g.Jumpman.Y)
}

// FALL_STEP: while the player falls, every other frame: down 2 pixels,
// or bouncing along FALL_ARC after landing on something, so they bounce
// down the level. It returns true when the fall reaches the bottom: every
// death ends this way.
func (g *Game) fallStep() (died bool) {
	if g.atariField() != nil {
		return g.atariFallFrame()
	}
	if !g.Jumpman.Fall.Falling {
		return false
	}
	odd := g.Clock.OddFrame
	g.Clock.OddFrame = false
	if !odd {
		return false
	}
	g.playAt(soundset.FallStep, g.Jumpman.Y)
	if g.Jumpman.Fall.BounceDir != 0 {
		return g.bounceStep()
	}
	return g.fallDrop()
}

// FALL_DROP: falling straight down: the whistle drops, then at the bottom
// the fall ends (where the playfield says it does), on landing the
// player bounces, else drops 2 pixels.
func (g *Game) fallDrop() (died bool) {
	g.fallPitch()
	if g.field.fallEnds() {
		return g.reachedBottom()
	}
	if g.Jumpman.Contact.has(standing) {
		return g.startBounce()
	}
	g.Jumpman.Y += 2
	return false
}

// REACHED_BOTTOM: ends the falling whistle: its repeat becomes an end.
func (g *Game) reachedBottom() (died bool) {
	g.fallNotes()[1].Kind = sound.End
	g.play(soundset.FallEnd)
	return true
}

// START_BOUNCE: the falling player landed: a bounce in a random
// direction (1 right, 2 left, 3 straight down). The sound plays again for
// each random number that comes up 0.
func (g *Game) startBounce() (died bool) {
	for {
		g.play(soundset.Land)
		if dir := g.Rand.Next() & 3; dir != 0 {
			return g.bounceInDir(dir)
		}
	}
}

// BOUNCE_IN_DIR: starts a FALL_ARC bounce in direction dir.
func (g *Game) bounceInDir(dir byte) (died bool) {
	g.Jumpman.Fall.BounceDir = dir
	g.Jumpman.Fall.ArcStep = 0
	return g.bounceStep()
}

// BOUNCE_STEP: one step of a bounce along FALL_ARC, tumbling. At the end
// of the arc the fall goes on straight down.
func (g *Game) bounceStep() (died bool) {
	g.Jumpman.Fall.Frame++
	dy, end := arcStep(data.FallArc, g.Jumpman.Fall.ArcStep)
	g.Jumpman.Fall.ArcStep++
	if end {
		g.Jumpman.Fall.BounceDir = 0
		return g.fallDrop()
	}
	g.Jumpman.Y += dy
	if g.Jumpman.Y == g.field.bottom() {
		return g.reachedBottom()
	}
	switch g.Jumpman.Fall.BounceDir {
	case 1:
		g.airStep(2)
	case 2:
		g.airStep(-2)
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
	period := 0x5000 + int(g.Jumpman.Y+0x10)*4 + 0x50
	g.fallNotes()[0].Tone = uint16(period)
}

// fallNotes are the falling whistle's notes, as StartFall built them:
// FALL_NOTE.
func (g *Game) fallNotes() []sound.Note { return g.fallSong().Notes }

// PLAYER_APPEARS: the player appears from the feet up: the four masks
// start just above the feet and rise a pixel every 6 frames for 10 steps,
// hiding the lines they cover. Then they're parked over the status panel.
func (g *Game) playerAppears() {
	g.at(PlayerAppears)
	g.field.look(false)
	g.Jumpman.Contact |= atLadderColumn
	g.standFrame()
	if g.atariField() != nil {
		g.setPlayerFrame(patternStanding)
	}
	g.play(soundset.Appear)
	masks := g.SpriteAttrs[maskSprite : maskSprite+4]
	for i := range masks {
		masks[i].Y = g.Jumpman.Y - 6
	}
	g.spriteListReset()
	g.addLevelSprites()
	g.addSprites(4, maskSprite)
	g.addPlayer()
	for i := range 10 {
		frames := byte(6)
		if g.atariField() != nil {
			// 47 in all, so that a death takes the original's 303.
			frames = 5
			if i >= 7 {
				frames = 4
			}
		}
		g.updateSprites()
		if i == 9 {
			frames--
		}
		g.rules.deadFrames(frames, hazard.Appearing)
		if i == 9 {
			g.rules.deadFrames(1, hazard.Alive)
		}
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
	g.editSprites(func(t *[32]screen.Sprite) {
		for i := 4; i < 8; i++ {
			t[i].Y = hiddenY
			t[i].Colour &^= earlyClock
		}
	})
}
