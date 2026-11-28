package game

import (
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"jumpman/internal/cartridge"
	"jumpman/internal/hazard"
	"jumpman/internal/input"
	"jumpman/internal/psg"
	"jumpman/internal/screen"
)

// TestMain gives the game 10 seconds to reach each frame wait (a frame
// takes well under a millisecond): a game that loops without waiting
// fails its test, with the game's stack, rather than hanging the run.
func TestMain(m *testing.M) {
	frameTimeout = 10 * time.Second
	os.Exit(m.Run())
}

// looper is a hazard that loops on its first tick until released: a
// game that never waits for its next frame.
type looper struct{ released *atomic.Bool }

var loopersReleased atomic.Bool

func init() {
	hazard.Register(hazard.Kind{Name: "test-loop", New: func([]byte, hazard.Level) (hazard.Hazard, error) {
		return looper{&loopersReleased}, nil
	}})
}

func (l looper) Sprites() int           { return 0 }
func (l looper) Start(hazard.World)     {}
func (l looper) Draw([]screen.Sprite)   {}
func (l looper) Touches(x, y byte) bool { return false }
func (l looper) Tick(hazard.World) {
	for !l.released.Load() {
	}
}

// TestLoopingGameFails: a game that loops without waiting for a frame
// makes Frame fail after frameTimeout, saying so and where, and keep
// failing; Stop then returns.
func TestLoopingGameFails(t *testing.T) {
	saved := frameTimeout
	frameTimeout = 200 * time.Millisecond
	t.Cleanup(func() { frameTimeout = saved; loopersReleased.Store(true) })

	c, _, err := hazard.Parse([]byte(`{"kind": "test-loop"}`), hazard.Level{})
	if err != nil {
		t.Fatal(err)
	}
	l := cartridge.Level{Level: standingLevel(), Hazards: []hazard.Config{c}}
	r, err := StartLevel(&cartridge.Cartridge{Title: "LOOP", Levels: []cartridge.Level{l}}, psg.NewPSG(), new([2]input.Controller), LevelPlay{Level: 1, Speed: 1, Lives: 1})
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	for i := 0; ; i++ {
		if i == 2000 {
			t.Fatal("2000 frames and the hazard never looped")
		}
		if err = r.Frame(); err != nil {
			break
		}
	}
	if took := time.Since(start); took > 5*time.Second {
		t.Fatalf("took %v to notice", took)
	}
	msg := err.Error()
	if !strings.Contains(msg, "without waiting for a frame") || !strings.Contains(msg, "game.looper.Tick") {
		t.Fatalf("error doesn't say the game loops, or where:\n%s", msg)
	}
	if err2 := r.Frame(); err2 != err {
		t.Fatalf("the next frame: %v, want the same error", err2)
	}
	r.Stop() // returns, though the game can't be stopped
}
