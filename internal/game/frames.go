package game

import (
	"errors"
	"fmt"
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	"jumpman/internal/cartridge"
	"jumpman/internal/input"
	"jumpman/internal/sound"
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

	// hung is set when the game ran longer than frameTimeout without
	// waiting for a frame. Its goroutine is still running, so Runner
	// leaves err, which that goroutine sets, alone from then on.
	hung  error
	timer *time.Timer // for frameTimeout
	// goroutine is how the game's goroutine's stack starts
	// ("goroutine 7 "), to find it among the others.
	goroutine string
}

// frameTimeout, if not 0, is how long the Runner waits for the game to
// reach its next frame wait. The tests set it (TestMain): a bug that
// makes the game loop without waiting then fails the test at once,
// saying so, rather than when the test run times out.
var frameTimeout time.Duration

// stopped is what the game panics with to end when Stop is called.
type stopped struct{}

// errStopped is Frame's error once the game has been stopped.
var errStopped = errors.New("the game was stopped")

// Start starts the game, playing cart (the original if nil) on chip and
// reading controllers, and runs it to its first wait.
func Start(cart *cartridge.Cartridge, chip sound.Chip, controllers *[2]input.Controller) *Runner {
	g := New(cart, chip, controllers)
	return run(g, g.start)
}

// run runs g from entry on its own goroutine, to its first wait.
func run(g *Game, entry func()) *Runner {
	r := &Runner{
		Game:   g,
		resume: make(chan struct{}),
		parked: make(chan struct{}),
	}
	g.runner = r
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
		r.goroutine = goroutineHeader()
		<-r.resume
		g.main(entry)
	}()
	r.resume <- struct{}{}
	r.waitParked()
	return r
}

// Frame ends the frame: the video chip sets its frame flag and, if its
// interrupt is on, the interrupt handler (NMI_HANDLER) sets FRAME_FLAG.
// Then the game runs until it next waits. It returns an error if the game
// has stopped (a bug: a panic in the game).
func (r *Runner) Frame() error {
	if r.hung != nil {
		return r.hung
	}
	if r.err != nil {
		return r.err
	}
	if r.Game.Screen.EndFrame() {
		r.Game.FrameFlag = true
	}
	r.resume <- struct{}{}
	return r.waitParked()
}

// waitParked waits for the game to reach its next frame wait, or to
// stop, and returns why it stopped if it did. With frameTimeout set, it
// gives up after that long: the game is looping without waiting.
func (r *Runner) waitParked() error {
	if frameTimeout == 0 {
		<-r.parked
		return r.err
	}
	if r.timer == nil {
		r.timer = time.NewTimer(frameTimeout)
	} else {
		r.timer.Reset(frameTimeout)
	}
	select {
	case <-r.parked:
		r.timer.Stop()
		return r.err
	case <-r.timer.C:
		r.hung = fmt.Errorf("the game ran %v without waiting for a frame: it's looping\n%s", frameTimeout, r.gameStack())
		return r.hung
	}
}

// gameStack is the stack of the game's goroutine (or of all of them, if
// it isn't found).
func (r *Runner) gameStack() string {
	buf := make([]byte, 1<<20)
	all := string(buf[:runtime.Stack(buf, true)])
	for _, g := range strings.Split(all, "\n\n") {
		if r.goroutine != "" && strings.HasPrefix(g, r.goroutine) {
			return g
		}
	}
	return all
}

// goroutineHeader is the start of the calling goroutine's stack trace,
// "goroutine 7 ", which names it.
func goroutineHeader() string {
	buf := make([]byte, 64)
	s := string(buf[:runtime.Stack(buf, false)])
	if i := strings.IndexByte(s, '['); i > 0 {
		return s[:i]
	}
	return ""
}

// Checkpoint is a point in the game that Runner.At is told about: where
// the tests' sessions change the game's state, as they poke the
// original's RAM when it reaches an address.
type Checkpoint int

const (
	NewGameLevelSet Checkpoint = iota // NEW_GAME, just after LEVEL is set
	PlayerAppears                     // PLAYER_APPEARS starts
	LevelOpens                        // LEVEL_SETUP: a new level comes on screen (its opening)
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
	if r.hung != nil || r.err != nil {
		return // already ended, or can't be
	}
	r.stopping = true
	r.resume <- struct{}{}
	r.waitParked()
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
	g.cyclePixels()
	if g.runner.AfterWait != nil {
		g.runner.AfterWait()
	}
	g.stillFrame()
}

// cyclePixels: each frame a pixel level is on the screen (as it opens,
// in play, as the player dies), its cycling colour steps, as JM's level
// 7's CycleHandler runs in every vertical blank. (Not in the original.)
func (g *Game) cyclePixels() {
	if p, ok := g.field.(*pixelField); ok && g.Screen.Pixels == p.pix && p.pix != nil {
		p.frame()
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
	if g.Clock.Frames&0xFF == 0 && g.atariField() == nil { // or atariBonusFrame's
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
