package game

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"jumpman/internal/input"
	"jumpman/internal/psg"
	"jumpman/internal/reference/coleco"
	"jumpman/internal/reference/script"
	"jumpman/internal/rom"
	"jumpman/internal/sym"
)

// The comparison tests run the original cartridge on the reference
// emulator, with the real BIOS, and the port side by side, and check that
// they are in the same state each time the game's wait for a frame ends.
//
// They compare at waits rather than at frames because the two don't
// spend the same frames on everything: the original takes several frames
// to clear VRAM or draw a screen, the port none. The game reads its input
// just after a wait, so the port is given, at each wait, the input the
// original had at the same wait, and for frames it spends between waits
// (when * is held in PLAY_AGAIN), the input of the frames that followed
// that wait in the original.

// Where the original's frame waits end (the instruction after each wait
// loop): WAIT_FRAME's and DELAY_FRAMES's.
var waitEnds = map[uint16]bool{0xAD8C: true, 0xADCD: true}

// snapshot is the original's state at the end of a wait.
type snapshot struct {
	machineState
	frame int // the original's frame
	input input.Controller
}

// biosDump reads the BIOS dump the comparison tests need: JUMPMAN_BIOS,
// or coleco-bios.rom in the project's root. Without one they're skipped.
func biosDump(t *testing.T) []byte {
	t.Helper()
	path := os.Getenv("JUMPMAN_BIOS")
	if path == "" {
		path = "../../coleco-bios.rom"
	}
	dump, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		t.Skipf("no BIOS dump at %s: put it there (or set JUMPMAN_BIOS) to compare with the original", path)
	}
	if err != nil {
		t.Fatal(err)
	}
	return dump
}

// original is a run of the original: the state at each wait.
type original struct {
	snaps   []snapshot
	input   func(frame int) input.Controller
	pokes   []script.Poke
	stopped string // why it stopped before the end, if it did
}

// runOriginal runs the original for frames frames, with joystick giving the
// controller for each frame, or until it reaches one of stops (an
// address, and what it means). pokes are applied when it reaches their
// addresses.
func runOriginal(t *testing.T, joystick func(frame int) coleco.Joystick, pokes []script.Poke, frames int, stops map[int]string) original {
	t.Helper()
	m, err := coleco.New(rom.Image(), biosDump(t))
	if err != nil {
		t.Fatal(err)
	}
	o := original{input: func(f int) input.Controller { return controller(joystick(f)) }, pokes: pokes}
	frame := 0
	m.Trap = func(pc uint16) bool {
		if why, ok := stops[int(pc)]; ok {
			o.stopped = why
			return true
		}
		if waitEnds[pc] {
			s := snapshot{
				machineState: machineState{
					psg:  psg.Registers(m.PSG.Registers()),
					vram: append([]byte(nil), m.VDP.VRAM[:]...),
					regs: m.VDP.Reg,
					ram:  map[int]byte{},
				},
				frame: frame,
				input: controller(m.Input),
			}
			for _, v := range ramVars {
				for i := range v.size {
					s.ram[v.addr+i] = m.Peek(uint16(v.addr + i))
				}
			}
			o.snaps = append(o.snaps, s)
		}
		return false
	}
	script.Script{Pokes: pokes}.Attach(m)
	for ; frame < frames && o.stopped == ""; frame++ {
		m.Input = joystick(frame)
		if err := m.RunFrame(); err != nil {
			t.Fatal(err)
		}
	}
	return o
}

// controller converts the reference emulator's input to the port's.
func controller(j coleco.Joystick) input.Controller {
	c := input.Controller{
		Up: j.Up, Down: j.Down, Left: j.Left, Right: j.Right,
		FireLeft: j.FireLeft, FireRight: j.FireRight,
	}
	if j.Key >= 0 {
		c.Keys[j.Key] = true
	}
	return c
}

// comparePort runs the port through the original's waits, giving it the
// original's input, and fails at the first difference.
func comparePort(t *testing.T, o original) {
	t.Helper()
	want := o.snaps
	if len(want) == 0 {
		t.Fatal("the original never waited for a frame")
	}
	chip := psg.NewPSG()
	var controllers [2]input.Controller
	waits := 0
	sinceWait := 0
	var r *Runner
	failed := ""
	check := func() {
		if failed != "" || waits >= len(want) {
			return
		}
		if msg := diff(project(r.Game), want[waits].machineState); msg != "" {
			failed = fmt.Sprintf("wait %d (the original's frame %d): %s", waits, want[waits].frame, msg)
		}
		controllers[0] = want[waits].input
		sinceWait = 0
		waits++
	}
	controllers[0] = o.input(0)
	r = Start(chip, &controllers)
	r.AfterWait = check
	r.At = func(c Checkpoint) {
		for _, p := range o.pokes {
			if int(p.PC) == checkpointAddrs[c] {
				pokePort(r.Game, int(p.Addr), p.Value)
			}
		}
	}
	for waits < len(want) && failed == "" {
		sinceWait++
		if waits > 0 {
			controllers[0] = o.input(want[waits-1].frame + sinceWait)
		}
		if err := r.Frame(); err != nil {
			if waits == len(want) && failed == "" && o.stopped != "" {
				break // it went on into what the original stopped at
			}
			t.Fatalf("after %d of %d waits: %v", waits, len(want), err)
		}
	}
	if failed != "" {
		t.Fatal(failed)
	}
	t.Logf("%d waits match (%d frames of the original)", len(want), want[len(want)-1].frame)
}

// noInput is a controller with nothing pressed.
func noInput(int) coleco.Joystick { return coleco.Joystick{Key: -1} }

// TestTitle: the title screen, the tune and the player's four walks,
// until the game goes to the selection menu.
func TestTitle(t *testing.T) {
	o := runOriginal(t, noInput, nil, 3000, map[int]string{sym.Menu: "menu"})
	if o.stopped != "menu" {
		t.Fatal("the original didn't reach the menu")
	}
	comparePort(t, o)
}

// notPortedYet are where the original goes into parts the port doesn't
// have yet: the comparison stops there.
var notPortedYet = map[int]string{}

// TestSessions replays the recorded sessions in testdata/sessions through
// both, up to the parts not ported yet. Their pokes (writes to RAM when
// the game reaches an address) are applied to both. They were
// recorded with coleco-reveng: each is the controller input by frame.
func TestSessions(t *testing.T) {
	files, _ := filepath.Glob("testdata/sessions/*.txt")
	if len(files) == 0 {
		t.Fatal("no sessions in testdata/sessions")
	}
	for _, path := range files {
		t.Run(strings.TrimSuffix(filepath.Base(path), ".txt"), func(t *testing.T) {
			s, err := script.Load(path)
			if err != nil {
				t.Fatal(err)
			}
			o := runOriginal(t, s.At, s.Pokes, s.End()+600, notPortedYet)
			if o.stopped != "" {
				t.Logf("stopped at %s", o.stopped)
			}
			comparePort(t, o)
		})
	}
}
