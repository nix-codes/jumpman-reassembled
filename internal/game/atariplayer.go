package game

import (
	"jumpman/internal/data"
	"jumpman/internal/hazard"
	"jumpman/internal/input"
	"jumpman/internal/pixel"
	"jumpman/internal/screen"
	"jumpman/internal/soundset"
)

// The Atari 800 Jumpman's player, on the levels that have it
// (cartridge.AtariPlayer): MovePlayer ($3870) and what it runs on to,
// PlayerFalling ($4200) among them, whole, rather than Jumpman Junior's
// player (player.go) with the differences made up for. Names in brackets
// are that game's.
//
// It goes by what the figure touches (pixel.AtariFigure against pixel.Touch):
// Body's and Legs' contacts are its collision registers. Green holds the
// player up, and so does any part of a ladder or a rope, in reach of being
// climbed or not. With green at their body they're lifted 2 lines a tick:
// that's how they go up slopes and steps, and up ropes, which are green.

// atari is that player's state, beyond Jumpman's. A jump under way is in
// Jump (Pos is JumpCounter), a fall in Fall, and SteppedOffEdge is
// AirFrames.
type atari struct {
	Clock      int     // SprX: the figure's left edge, in colour clocks from the playfield's
	ShownX     byte    // the Jumpman.X that Clock was last shown as
	Picture    byte    // SprFrame, 1-23
	Phase      byte    // AnimPhase: the picture's place in its cycle
	Steps      byte    // StepToggle: every other step sounds
	Body, Legs contact // P0PF, P1PF: what the body touches, and the line under it
	BombWait   byte    // BombCooldown: frames since a bomb was taken

	// The fall: whether it's moving yet (FallStage), frames to its next
	// step, and the bounce, its path and its step, 0 for none
	// (BouncePath, BounceCounter). A life lost in a bounce leaves its step
	// to the next fall, which goes on from it, but straight down, as in
	// that game.
	Moving     bool
	FallWait   byte
	BouncePath byte
	BounceStep byte
	Jolt       bool // the screen but its sprites is joltLines higher, from a bounce's first step to its second
	Dead       bool // they've left the screen without falling
	EndTick    byte // as the level ends: frames to their next tick, 0 in play

	// NoLegs: the line under the body isn't there. Dying takes it away
	// (StopDeathFall gives it picture 0), and a life after it starts without:
	// its first tick puts it back.
	NoLegs bool

	// Feet: the picture whose line under the body counts, 0 for Picture. Drawing
	// a second screen turns the body's pictures only, and the first tick after
	// it goes by them.
	Feet byte
	// SlowFall: the fall was under way as a second screen was drawn, and goes on
	// at the game's speed (PlayerDelay = EnemyDelay).
	SlowFall bool

	// DyingTick, DyingTurn: where the two pictures of lying dead are in their
	// turns (DeathAnimDelay, DeathAnimToggle), which nothing sets back: a death
	// goes on from the last one's, in the next level and the next game too,
	// and the levels without this player count theirs.
	DyingTick, DyingTurn byte

	BonusFrames byte // BonusTick: frames of play towards the bonus's next 100

	WasClock int // OldX, OldY: where the tick found them
	WasY     byte
	Carried  int // clocks a moving ladder took them across since the last frame: a move, to them
}

// The player's Y (Jumpman's, 33 less than that game's) where things end.
const (
	atariBottomY  = 0xC6 - 33 // here or lower they've left the screen, dead
	atariClimbEnd = 0xC2 - 33 // no climbing or sliding this low
	atariJumpEnd  = 0xC8 - 33 // a jump this low has left the screen
)

// Pictures (SprFrame).
const (
	atariStanding  = 1
	atariRope      = 2 // and 3
	atariLadder    = 4 // to 7: the first faces it, idle
	atariRight     = 8
	atariLeft      = 12
	atariJumpRight = 16
	atariJumpLeft  = 17
	atariTumble    = 18
	atariDead      = 22 // and 23: lying
)

// atariFrames are Jumpman Junior's patterns for the pictures.
var atariFrames = [...]byte{
	atariStanding: patternStanding,
	atariRope:     data.LineFrames[0], data.LineFrames[1],
	atariLadder: data.ClimbFrames[0], data.ClimbFrames[1], data.ClimbFrames[2], data.ClimbFrames[3],
	atariRight: data.WalkRightFrames[0], data.WalkRightFrames[1], data.WalkRightFrames[2], data.WalkRightFrames[3],
	atariLeft: data.WalkLeftFrames[0], data.WalkLeftFrames[1], data.WalkLeftFrames[2], data.WalkLeftFrames[3],
	atariJumpRight: patternJumpRight,
	atariJumpLeft:  patternJumpLeft,
	atariTumble:    data.TumbleFrames[0], data.TumbleFrames[1], data.TumbleFrames[2], data.TumbleFrames[3],
}

// atariMove is a step of a jump or a bounce, in clocks and lines.
type atariMove struct{ dx, dy int8 }

// The jumps' steps 1-22 (JumpPathUp, JumpPathRight; JumpPathLeft is its
// mirror image). From step 9 on the player can land; after the last they
// stand in the air, and fall from there if nothing holds them.
var (
	atariJumpUp = [...]atariMove{
		{0, -2}, {0, -2}, {0, -2}, {0, -2}, {0, -2}, {0, -2}, {0, 0}, {0, 0},
		{0, 0}, {0, 2}, {0, 2}, {0, 2}, {0, 2}, {0, 2}, {0, 2}, {0, 2},
		{0, 2}, {0, 2}, {0, 2}, {0, 2}, {0, 2}, {0, 2},
	}
	atariJumpAside = [...]atariMove{
		{2, -2}, {0, -2}, {2, -2}, {0, -2}, {2, -2}, {2, -2}, {2, 0}, {2, 0},
		{2, 0}, {2, 2}, {2, 2}, {0, 2}, {2, 2}, {0, 2}, {2, 2}, {0, 2},
		{0, 2}, {2, 2}, {0, 2}, {0, 2}, {0, 2}, {2, 2},
	}
)

const atariLandFrom = 9

const joltLines = 2 // GameDisplayList's first blank lines, 6 for 8

// atariBounces are the bounces' steps 1-9 (BouncePaths), by a random
// number 1-3: down, right, left.
var atariBounces = [...][9]atariMove{
	1: {{0, -2}, {0, -2}, {0, -2}, {0, 2}, {0, 2}, {0, 2}, {0, 2}, {0, 2}, {0, 2}},
	2: {{0, -2}, {2, -2}, {2, 0}, {2, 0}, {2, 2}, {2, 2}, {0, 2}, {0, 2}, {0, 2}},
	3: {{0, -2}, {-2, 2}, {-2, 0}, {-2, 0}, {-2, 2}, {-2, 2}, {0, 2}, {0, 2}, {0, 2}},
}

// atariField is the playfield if the level has the Atari's player, or nil.
func (g *Game) atariField() *pixelField {
	if p, ok := g.field.(*pixelField); ok && p.atari != nil {
		return p
	}
	return nil
}

// atariStart: the player at the start of a life.
func (g *Game) atariStart() {
	j := &g.Jumpman
	j.Fall = fall{}
	j.Atari.Picture = atariStanding
	j.Atari.Moving, j.Atari.Dead, j.Atari.Jolt, j.Atari.EndTick = false, false, false, 0
	g.atariPlace()
}

// atariPlace takes the player's X, if anything but their own moves has set
// it, as the nearest clock.
func (g *Game) atariPlace() {
	j := &g.Jumpman
	if a := &j.Atari; j.X != a.ShownX {
		a.Clock, a.ShownX = pixel.Clock(int(j.X)-1), j.X
	}
}

// atariStep moves the player dx clocks and dy lines. Jumpman.X follows, a
// pixel and a half a clock; where the figure is off the playfield, touching
// nothing, it's offScreenX.
func (g *Game) atariStep(dx, dy int8) { g.atariTo(g.Jumpman.Atari.Clock+int(dx), dy) }

func (g *Game) atariTo(clock int, dy int8) {
	j := &g.Jumpman
	a := &j.Atari
	a.Clock = clock
	j.Y += byte(dy)
	j.X = offScreenX
	if clock > -8 && clock < pixel.TouchWidth {
		j.X = byte(atariX(clock))
	}
	a.ShownX = j.X
}

// atariX is Jumpman.X with the figure's left edge at clock.
func atariX(clock int) int { return clock*3/2 + pixel.TouchLeft + 1 }

// signedY is the player's Y, above the screen's top negative.
func (j *Jumpman) signedY() int { return signed(j.Y) }

func signed(y byte) int {
	if y >= hiddenY {
		return int(y) - 256
	}
	return int(y)
}

// atariTop is the playfield's line under the first of the body's: a bounce's
// jolt moves the playfield up, not the sprites (World.TouchesField).
func (g *Game) atariTop() int {
	a := &g.Jumpman.Atari
	y := g.Jumpman.signedY() + 1
	if p := g.atariField(); p != nil {
		y += p.up
	}
	if a.Jolt && (g.Players.Cur().Speed > 1 || a.FallWait == 1 || a.EndTick != 0) {
		y += joltLines
	}
	return y
}

// atariLook sets what the player touches, each frame, and Contact from it,
// for the rest of the game: a bomb touched counts with the body only, and
// not within 6 frames of the last while the player stays on one
// (CheckBombPickup).
func (g *Game) atariLook(p *pixelField) {
	g.atariPlace()
	j := &g.Jumpman
	a := &j.Atari
	a.Body, a.Legs = 0, 0
	top := g.atariTop()
	feet := a.Picture
	if a.Feet != 0 {
		feet = a.Feet
	}
	for dy, line := range pixel.AtariFigure[a.Picture-1] {
		if dy == 10 {
			line = pixel.AtariFigure[feet-1][dy]
		}
		for dx := range line {
			if line[dx] != '#' || dy == 10 && a.NoLegs {
				continue
			}
			c := colourContact(p.touch.At(a.Clock+dx, top+dy))
			if dy < 10 {
				a.Body |= c
			} else {
				a.Legs |= c
			}
		}
	}
	if p.offCurtain() {
		a.Body &^= touchLadder | touchWavy
		a.Legs &^= touchLadder | touchWavy
	}
	for _, f := range g.rules.floor() { // as green (RideHook)
		body, legs := j.atariTouches(f.Art, pixel.Clock(f.X), f.Y)
		if body {
			a.Body |= touchDotted
		}
		if legs && !a.NoLegs {
			a.Legs |= touchDotted
		}
	}
	a.BombWait++
	if a.Body&touchBomb == 0 {
		a.BombWait = 0x80
	}
	j.Contact = (a.Body | a.Legs) &^ touchBomb
	if a.Body&touchBomb != 0 && a.BombWait >= 6 {
		j.Contact |= touchBomb
	}
}

// atariCarried: a moving ladder the player's body touches counts as one they
// touch, and takes them along, before their own move (RideHandler).
func (g *Game) atariCarried() {
	j := &g.Jumpman
	j.Atari.Carried = 0
	for _, c := range g.rules.carriers() {
		if on, clocks := c.Carry(); on {
			j.Atari.Body |= touchLadder
			j.Contact |= touchLadder
			if clocks != 0 {
				g.atariStep(int8(clocks), 0)
				j.Atari.Carried += clocks
			}
		}
	}
}

// atariLadders are the player's columns on the level's ladders, those that
// move last (LadderX).
func (g *Game) atariLadders() []int {
	xs := g.atariField().atari.Ladders
	for _, c := range g.rules.carriers() {
		if x, ok := c.Column(); ok {
			xs = append(xs[:len(xs):len(xs)], x)
		}
	}
	return xs
}

// atariTakeBomb is the bomb the body touches, or -1.
func (p *pixelField) atariTakeBomb() int {
	j := &p.g.Jumpman
	j.Atari.BombWait = 0
	top := p.g.atariTop()
	for i, b := range p.shapes.Bombs {
		x, y := j.Atari.Clock-pixel.Clock(b.X), top-b.Y
		for dy, line := range pixel.AtariFigure[j.Atari.Picture-1][:10] {
			for dx := range line {
				row, col := (y+dy)>>1, x+dx
				if t := p.shapes.Bomb.Touch; line[dx] == '#' && row >= 0 && row < len(t) && col >= 0 && col < len(t[row]) &&
					t[row][col] == 8 && p.touch.At(j.Atari.Clock+dx, top+dy) == 8 {
					return i
				}
			}
		}
	}
	return -1
}

// holds: whether c holds the player up.
func (c contact) holds() bool { return c&(touchDotted|touchLadder|touchWavy) != 0 }

// onPF1: whether c is a ladder or a rope down, one colour on the Atari.
func (c contact) onPF1() bool { return c&(touchLadder|touchWavy) != 0 }

// atariTick is the player's move on a game-speed tick (MovePlayer), until a
// fall is moving.
func (g *Game) atariTick() {
	j := &g.Jumpman
	a := &j.Atari
	switch {
	case a.Moving || a.Dead:
		return
	case j.Fall.Falling:
		g.atariFall()
		return
	}
	a.NoLegs = false
	a.WasClock, a.WasY = a.Clock-a.Carried, j.Y
	a.Feet = 0
	defer func() { g.setPlayerFrame(atariFrames[a.Picture]) }()
	stick, fire := g.stickAndFire()
	touching := a.Body | a.Legs
	switch {
	case j.Jump.Dir != 0:
		g.atariJumpOn(stick)
	case touching.holds() || g.atariField().held: // OnGround
		j.Fall.SteppedOffEdge = false
		if !fire || !g.atariJump(stick) {
			g.atariStick(stick)
		}
	case j.Fall.SteppedOffEdge:
		g.startFall()
		g.atariFall()
	default: // FirstAirFrame: a drop, and the stick as if they stood on anything
		j.Fall.SteppedOffEdge = true
		g.atariStep(0, 2)
		if j.Y < hiddenY && j.Y >= atariBottomY {
			a.Dead = true
			return
		}
		a.Legs |= touchDotted | touchLadder
		g.atariStick(stick)
	}
}

// stickAndFire is the joystick as it moves the player: the hazards' push
// instead of it if there's one, no fire if a hazard takes it, and nothing if
// one has frozen them.
func (g *Game) stickAndFire() (stick byte, fire bool) {
	s, f := g.joystick()
	if g.rules.takesFire(s) {
		f = 0
	}
	if g.rules.frozen() {
		s, f = 0, 0
	}
	if d := g.rules.push(); d != 0 {
		s, f = d, 1
	}
	if s &= 0x0F; s != 0 {
		g.idleReset()
	}
	return s, f != 0
}

// joyXY is the way a stick points (JoyDX, JoyDY): nowhere if it's held both
// ways, up and down or left and right, at once.
func joyXY(stick byte) (dx, dy int8) {
	const upDown, leftRight = input.StickUp | input.StickDown, input.StickLeft | input.StickRight
	if stick&upDown == upDown || stick&leftRight == leftRight {
		return 0, 0
	}
	switch stick & leftRight {
	case input.StickLeft:
		dx = -1
	case input.StickRight:
		dx = 1
	}
	switch stick & upDown {
	case input.StickUp:
		dy = -1
	case input.StickDown:
		dy = 1
	}
	return dx, dy
}

// atariStick walks or climbs (TryWalk, TryClimb), and lets the ropes and
// slopes carry the player. The side comes first: up or down doesn't climb
// with a side held.
func (g *Game) atariStick(stick byte) {
	j := &g.Jumpman
	a := &j.Atari
	touching := a.Body | a.Legs
	dx, dy := joyXY(stick)
	climbed := false
	switch {
	case dx != 0 && touching&touchDotted != 0:
		a.Picture = atariRight + a.Phase&3
		if dx < 0 {
			a.Picture = atariLeft + a.Phase&3
		}
		g.atariStep(2*dx, 0)
		if a.Steps++; a.Steps&1 == 0 {
			g.play(soundset.Walk)
		}
	case dx == 0 && dy != 0 && touching.onPF1():
		climbed = g.atariClimb(dy)
	}
	if !climbed {
		g.atariCarry(dx)
	}
	// SettlePlayer: not moved, they stand, or face what they hang on.
	if a.Clock == a.WasClock && j.Y == a.WasY {
		a.Picture = atariStanding
		if (a.Body | a.Legs).onPF1() {
			a.Picture = atariLadder
		}
	}
	a.Phase++ // AdvanceAnim
}

// atariClimb: up or down a ladder the player is on or a step beside, which
// puts them on it. It's false if there's none: a ladder's rail, or a rope,
// can be touched from further away.
func (g *Game) atariClimb(dy int8) bool {
	j := &g.Jumpman
	a := &j.Atari
	clock, ok := columnAt(g.atariLadders(), a.Clock)
	if !ok {
		return false
	}
	if y := j.Y + byte(2*dy); y < hiddenY && y >= atariClimbEnd {
		return true
	}
	g.atariTo(clock, 2*dy)
	a.Picture = atariLadder + a.Phase&3
	if a.Steps++; a.Steps&1 != 0 {
		g.play(soundset.Climb)
	}
	return true
}

// columnAt is the clock of the last of the columns xs that's at clock or a
// step either side (FindLadder, SlideDown).
func columnAt(xs []int, clock int) (int, bool) {
	for i := len(xs) - 1; i >= 0; i-- {
		c := pixel.Clock(xs[i] - 1)
		if d := c - clock; d == 0 || d == 2 || d == -2 {
			return c, true
		}
	}
	return 0, false
}

// atariCarry: a rope down slides the player; else green at their body, a
// rope up, a slope or a step, lifts them (NoMove).
func (g *Game) atariCarry(dx int8) {
	j := &g.Jumpman
	a := &j.Atari
	switch {
	case (a.Body | a.Legs).onPF1():
		if _, ok := columnAt(g.atariField().atari.Ropes, a.Clock); ok && (j.Y >= hiddenY || j.Y+2 < atariClimbEnd) {
			g.atariStep(0, 2)
			a.Picture = atariRope + a.Phase&1
		}
	case a.Body&touchDotted != 0:
		g.atariStep(0, -2)
		if dx == 0 {
			a.Picture = atariRope + a.Phase&1
		}
	}
}

// atariJump starts a jump (StartJump): up only with nothing else held, or
// to a side. It's false if the stick asks for neither.
func (g *Game) atariJump(stick byte) bool {
	j := &g.Jumpman
	a := &j.Atari
	dx, _ := joyXY(stick)
	switch {
	case stick == input.StickUp:
		j.Jump.Dir, a.Picture = input.StickUp, atariLadder
	case dx > 0:
		j.Jump.Dir, a.Picture = input.StickRight, atariJumpRight
	case dx < 0:
		j.Jump.Dir, a.Picture = input.StickLeft, atariJumpLeft
	default:
		return false
	}
	j.Jump.Pos = 1
	g.play(soundset.Jump)
	g.atariJumpMove(stick)
	g.rules.jumped()
	return true
}

// atariJumpOn goes on with the jump: from step 9, green under or at the
// player ends it, and so does a ladder or a rope their body touches, in a
// jump to the side, if they're exactly on its column (JumpCheckGrab).
func (g *Game) atariJumpOn(stick byte) {
	j := &g.Jumpman
	a := &j.Atari
	if j.Jump.Pos >= atariLandFrom {
		on := func(xs []int) bool {
			for _, x := range xs {
				if pixel.Clock(x-1) == a.Clock {
					return true
				}
			}
			return false
		}
		if (a.Body|a.Legs)&touchDotted != 0 ||
			j.Jump.Dir != input.StickUp && a.Body.onPF1() && (on(g.atariLadders()) || on(g.atariField().atari.Ropes)) {
			j.Jump.Dir = 0
			g.atariStick(stick)
			return
		}
	}
	g.atariJumpMove(stick)
}

// atariJumpMove is a step of the jump. The last leaves the player to the
// stick at once, going by what they touched before it.
func (g *Game) atariJumpMove(stick byte) {
	j := &g.Jumpman
	a := &j.Atari
	var m atariMove
	switch j.Jump.Dir {
	case input.StickUp:
		m = atariJumpUp[j.Jump.Pos-1]
	case input.StickRight:
		m = atariJumpAside[j.Jump.Pos-1]
	default:
		m = atariJumpAside[j.Jump.Pos-1]
		m.dx = -m.dx
	}
	if y := j.Y + byte(m.dy); y < hiddenY && y >= atariJumpEnd {
		g.atariStep(m.dx, 0)
		j.Jump.Dir, a.Dead = 0, true
		return
	}
	g.atariStep(m.dx, m.dy)
	if j.Jump.Pos++; int(j.Jump.Pos) > len(atariJumpUp) {
		j.Jump.Dir = 0
		g.atariStick(stick)
		return
	}
	a.Phase++
}

// atariBonusFrame counts a frame of play for the bonus (BonusTimer): 100 off
// every 256. A fall stops the count until the next life (BonusTimerOn).
func (g *Game) atariBonusFrame() {
	a := &g.Jumpman.Atari
	if a.Moving || a.Dead {
		return
	}
	if a.BonusFrames++; a.BonusFrames == 0 {
		g.Clock.BonusTick = true
		g.bonusTick()
	}
}

// atariFallFrame is a frame of a fall that's moving: a step every other
// frame, whatever the game's speed (PlayerDelay 1). It returns true when
// the player has left the screen, which ends every death.
func (g *Game) atariFallFrame() (died bool) {
	a := &g.Jumpman.Atari
	if !a.Moving {
		a.NoLegs = a.NoLegs || a.Dead
		return a.Dead
	}
	if a.FallWait--; a.FallWait != 0 {
		return false
	}
	if g.Jumpman.signedY() >= atariBottomY {
		a.NoLegs = true
		return g.reachedBottom()
	}
	g.atariFall()
	return false
}

// atariFall is a step of the fall (PlayerFalling): 2 lines down, or, from a
// girder their body touches, a bounce, down, right or left at random, 9
// steps. The figure keeps its picture until it bounces.
func (g *Game) atariFall() {
	j := &g.Jumpman
	a := &j.Atari
	a.Feet, a.Jolt = 0, false
	if !a.Moving {
		a.SlowFall = false
		if j.signedY() >= atariBottomY {
			a.Dead = true
			return
		}
		a.Moving = true
		a.BouncePath = 1
		g.startWhistle()
	}
	if a.FallWait = 2; a.SlowFall {
		a.FallWait = g.Players.Cur().Speed
	}
	g.fallPitch()
	g.playAt(soundset.FallStep, j.Y)
	if a.BounceStep == 0 {
		if a.Body&touchDotted == 0 {
			g.atariStep(0, 2)
			return
		}
		g.play(soundset.Land)
		a.BounceStep = 1
		a.Jolt = true
		a.BouncePath = 0
		for a.BouncePath == 0 {
			// Junior's STEP_RANDOM and not Rand.Next: that shifts the
			// number a bit at a time, and after a 0 can't give a 3.
			a.BouncePath = g.random7() & 3
		}
	}
	a.Phase++
	a.Picture = atariTumble + a.Phase&3
	g.setPlayerFrame(atariFrames[a.Picture])
	m := atariBounces[a.BouncePath][a.BounceStep-1]
	g.atariStep(m.dx, m.dy)
	if a.BounceStep++; int(a.BounceStep) > len(atariBounces[1]) {
		a.BounceStep = 0
	}
}

const atariDyingTicks = 129 // a death's, one every other frame, for as long as it sounds

// dyingTick is a tick of lying dead: every second one turns the picture
// (DeathAnimLoop).
func (a *atari) dyingTick() (turned bool) {
	if a.DyingTick ^= 1; a.DyingTick == 0 {
		a.DyingTurn ^= 1
		return true
	}
	return false
}

// atariDying is the player lying dead (PlayerDying). A death starts with the
// first picture unless its first tick turns it. The last tick's picture shows
// for a frame in that game; here the next life is appearing by then. A bomb
// that the lying figure touches is taken, and if it's the last, the level ends
// there, no life lost: last (LevelLoop goes on through a death).
func (g *Game) atariDying() (last bool) {
	a := &g.Jumpman.Atari
	a.Picture = atariDead
	for i := range atariDyingTicks {
		if a.dyingTick() {
			a.Picture = atariDead + a.DyingTurn
		}
		if i == atariDyingTicks-1 {
			break
		}
		g.setPlayerFrame([2]byte{0x24, 0x2C}[a.Picture-atariDead])
		g.updateSprites()
		for range 2 {
			g.rules.deadFrames(1, hazard.Lying)
			if g.atariLook(g.atariField()); g.collectBomb() {
				return true
			}
		}
		g.keypadCommands()
	}
	return false
}

const (
	atariEndTicks   = 9 // frames a tick of the player's as a level ends (PlayerDelay 8)
	atariNextFrames = 2 // from the end of its tune to the next level's screen, the disk's time aside

	// atariDiskFrames is that time: LoadLevel ($4400) reads the next level's
	// 16 sectors, the sprites gone and the old picture still there. Measured
	// in atari800 with the disk's real serial speed (-nopatchall). A real
	// drive takes longer still, for its motor and the disk's turning.
	atariDiskFrames = 72
)

// atariLevelEnd is a level's end until its tune is over (EndLevelSequence).
// The player stays as the last bomb found them, in the air too, and the
// hazards stand still. But as in that game a touch, which makes the player's
// state falling, not over, sets them and the bullets moving for the rest of
// it: the player doesn't fall for it, for they no longer move.
func (g *Game) atariLevelEnd() {
	a := &g.Jumpman.Atari
	g.stopTicks()
	g.buildSpriteList()
	g.addScore(g.Bonus)
	g.drawScore()
	g.play(soundset.FallEnd)
	g.soundLasts = 0
	g.play(soundset.LevelEnd)
	for g.soundLasts > 0 || g.Sound.Playing() {
		g.soundLasts--
		if a.EndTick--; a.EndTick == 0 {
			a.EndTick = atariEndTicks
		}
		g.rules.deadFrames(1, hazard.Ended)
		g.keypadCommands()
	}
	a.EndTick = 0
}

// atariBodyTouches: whether a # of art, a picture in clocks and lines with
// its top left at clock, line, is on a pixel of the player's body (P0PL).
func (j *Jumpman) atariBodyTouches(art []string, clock, line int) bool {
	body, _ := j.atariTouches(art, clock, line)
	return body
}

// atariTouches is atariBodyTouches, and legs whether one is on the line under
// the body (P1PL).
func (j *Jumpman) atariTouches(art []string, clock, line int) (body, legs bool) {
	man := pixel.AtariFigure[j.Atari.Picture-1]
	for y, row := range art {
		by := line + y - j.signedY() - 1
		if by < 0 || by >= len(man) {
			continue
		}
		for x := range row {
			if bx := clock + x - j.Atari.Clock; row[x] == '#' && bx >= 0 && bx < len(man[by]) && man[by][bx] == '#' {
				body, legs = body || by < 10, legs || by == 10
			}
		}
	}
	return body, legs
}

// atariDraw puts the player's sprites where the figure is: past the
// playfield's edges, where Jumpman.X can't say, they're still seen partly.
func (g *Game) atariDraw() {
	x := atariX(g.Jumpman.Atari.Clock)
	for _, n := range []int{playerSprite1, playerSprite2} {
		s := &g.SpriteAttrs[n]
		s.Colour &^= earlyClock
		s.Y = g.Jumpman.Y
		placeSprite(s, x)
	}
}

// placeSprite puts a sprite's left edge at x, which can be off the screen.
func placeSprite(s *screen.Sprite, x int) {
	s.X = byte(x)
	switch {
	case x < -16 || x > 255:
		s.Y = hiddenY
	case x < 0:
		s.X, s.Colour = byte(x+32), s.Colour|earlyClock
	}
}
