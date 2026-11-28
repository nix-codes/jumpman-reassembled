package game

import (
	"errors"
	"fmt"
	"jumpman/internal/cartridge"
	"jumpman/internal/input"
	"jumpman/internal/sound"
	"runtime/debug"
)

// Runner runs the game on its own goroutine, a frame at a time. The game
// runs until it waits for the next frame; Frame ends the frame (as the
// video chip does, raising the interrupt) and lets it run on to its next
// wait. Only one of the two runs at a time, so whoever calls Frame can
// read the video chip between frames.
type Runner struct {
	Game *Game

	resume chan struct{} // the frame is over: run on
	parked chan struct{} // the game is waiting for the next frame
	err    error         // why the game stopped, if it did

	waits          int // frame waits so far
	waitsAtRestart int // waits at the last restart (* or #)

	// AfterWait, if set, is called each time the game's wait for a frame
	// ends, before it goes on: the points where the tests compare it with
	// the original.
	AfterWait func()

	// At, if set, is called when the game reaches a Checkpoint: where the
	// tests' sessions change its state.
	At func(c Checkpoint)

	// jumpTo, if set, is where the game jumps at its next frame wait: a
	// restart asked for from outside (GoToLevel).
	jumpTo func()

	stopping bool // Stop was called: the game unwinds and ends
}

// stopped is what the game panics with to end when Stop is called.
type stopped struct{}

// errStopped is Frame's error once the game has been stopped.
var errStopped = errors.New("the game was stopped")

// Start starts the game, playing cart (the original if nil) on chip and
// reading controllers, and runs it to its first wait.
func Start(cart *cartridge.Cartridge, chip sound.Chip, controllers *[2]input.Controller) *Runner {
	r := &Runner{
		Game:   New(cart, chip, controllers),
		resume: make(chan struct{}),
		parked: make(chan struct{}),
	}
	r.Game.runner = r
	go func() {
		defer func() {
			if p := recover(); p != nil {
				if _, ok := p.(stopped); ok {
					r.err = errStopped
				} else {
					r.err = fmt.Errorf("the game stopped: %v\n%s", p, debug.Stack())
				}
				close(r.parked)
			}
		}()
		<-r.resume
		r.Game.main()
	}()
	r.resume <- struct{}{}
	<-r.parked
	return r
}

// Frame ends the frame: the video chip sets its frame flag and, if its
// interrupt is on, the interrupt handler (NMI_HANDLER) sets FRAME_FLAG.
// Then the game runs until it next waits. It returns an error if the game
// has stopped (a bug: a panic in the game).
func (r *Runner) Frame() error {
	if r.err != nil {
		return r.err
	}
	if r.Game.Screen.EndFrame() {
		r.Game.FrameFlag = true
	}
	r.resume <- struct{}{}
	<-r.parked
	return r.err
}

// Checkpoint is a point in the game that Runner.At is told about: where
// the tests' sessions change the game's state, as they poke the
// original's RAM when it reaches an address.
type Checkpoint int

const (
	NewGameLevelSet Checkpoint = iota // NEW_GAME, just after LEVEL is set
	PlayerAppears                     // PLAYER_APPEARS starts
)

// at tells Runner.At that the game has reached checkpoint c.
func (g *Game) at(c Checkpoint) {
	if g.runner.At != nil {
		g.runner.At(c)
	}
}

// park hands over to the Runner until the next frame has ended.
func (r *Runner) park() {
	r.parked <- struct{}{}
	<-r.resume
	if r.stopping {
		panic(stopped{})
	}
}

// Stop ends the game, which is waiting for a frame: its goroutine
// unwinds and exits. Call it between frames; the Runner can't be used
// after.
func (r *Runner) Stop() {
	if r.err != nil {
		return // already ended
	}
	r.stopping = true
	r.resume <- struct{}{}
	<-r.parked
}

// spin lets a frame pass while the game loops without waiting (see
// runUntilRestart).
func (r *Runner) spin() { r.park() }

// waitForInterrupt is the busy loop on FRAME_FLAG: it hands over to the
// Runner until the frame interrupt has set the flag, then clears it.
func (g *Game) waitForInterrupt() {
	for !g.FrameFlag {
		g.runner.park()
		if to := g.runner.jumpTo; to != nil {
			g.runner.jumpTo = nil
			g.jump(to)
		}
	}
	g.FrameFlag = false
	g.runner.waits++
	if g.runner.AfterWait != nil {
		g.runner.AfterWait()
	}
}

// WAIT_FRAME: waits for the frame interrupt, and keeps the screen's status in
// VDPStatus. If the interrupt has already come (the game overran a
// frame), it ticks the missed frame first and waits for the next.
func (g *Game) waitFrame() {
	if g.FrameFlag {
		g.frameTick()
		g.FrameFlag = false
		g.Screen.ReadStatus()
	}
	g.waitForInterrupt()
	g.VDPStatus = g.Screen.ReadStatus()
}

// FRAME_SERVICE: once a frame in play: the frame counters, the sound,
// and the sprites.
func (g *Game) frameService() {
	g.frameTick()
	g.Sound.Send()
	g.Sound.Tick()
	g.updateSprites()
}

// FRAME_TICK: counts the frame. Every 256 frames the bonus ticks, every
// other frame a fall moves, and every PLAYER_SPEEDS frames (counted down
// in SpeedCountdown) comes a game-speed tick.
func (g *Game) frameTick() {
	g.Clock.Frames++
	g.Clock.FrameTicked = true
	if g.Clock.Frames&0xFF == 0 {
		g.Clock.BonusTick = true
	}
	if g.Clock.Frames&1 == 0 {
		g.Clock.OddFrame = true
	}
	g.Clock.SpeedCountdown--
	if g.Clock.SpeedCountdown == 0 {
		g.Clock.SpeedTick = true
		g.Clock.SpeedCountdown = g.Players.Cur().Speed
	}
}

// DELAY_FRAMES: waits b frames (256 for 0), keeping the sound running.
func (g *Game) delayFrames(b byte) {
	for {
		g.Sound.Send()
		g.Sound.Tick()
		g.waitForInterrupt()
		g.Screen.ReadStatus()
		if b--; b == 0 {
			return
		}
	}
}

// DELAY_1: waits one frame, keeping the sound running.
func (g *Game) delay1() { g.delayFrames(1) }

// DELAY_6: waits 6 frames, keeping the sound running.
func (g *Game) delay6() { g.delayFrames(6) }

// DELAY_30: waits 30 frames, keeping the sound running.
func (g *Game) delay30() { g.delayFrames(30) }

// WAIT_FRAMES: waits n frames (65536 for 0), still answering * and #.
func (g *Game) waitFrames(n uint16) {
	for {
		g.delay1()
		g.keypadCommands()
		if n--; n == 0 {
			return
		}
	}
}

// IDLE_TICK: counts IdleCount up. When it reaches $5300 (about 6 minutes
// of play, or 35 of waiting screens), the screen saver comes on.
func (g *Game) idleTick() {
	g.Clock.Idle++
	if g.Clock.Idle>>8 == 0x53 {
		g.screenSaver()
	}
}

// IDLE_TICK.screen_saver: blanks the screen and silences the sound until
// a joystick direction is pressed.
func (g *Game) screenSaver() {
	g.Screen.On = false
	g.Screen.Backdrop = 0x01 // not kept in BACKDROP
	g.soundReset()
	for {
		g.delay1()
		if stick, _ := g.Input[0].Decode(false); stick&0x0F != 0 {
			break
		}
	}
	g.Screen.On = true
	g.setBackdrop(g.Backdrop)
	g.idleReset()
}

// IDLE_RESET: called on input.
func (g *Game) idleReset() { g.Clock.Idle = 0 }

// GoToLevel starts a new game at level (1 to the cartridge's last), keeping the players and
// speeds, as * does: a debug tool (debug.go). Call it between frames.
func (r *Runner) GoToLevel(level byte) {
	r.Game.Debug = true
	r.Game.DebugLevel = level
	r.jumpTo = r.Game.playAgain
}
