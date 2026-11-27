package game

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"jumpman/internal/os7"
	"jumpman/internal/psg"
	"jumpman/internal/reference/coleco"
	"jumpman/internal/reference/script"
	"jumpman/internal/rom"
	"jumpman/internal/sym"
	"jumpman/internal/vdp"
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

// snapshot is the state at the end of a wait.
type snapshot struct {
	frame int // the original's frame
	psg   psg.Registers
	vram  []byte
	regs  [8]byte
	ram   map[int]byte // the RAM variables the port has, by address
	input os7.Controller
}

// ramVar is a RAM variable of the original, and how to read it from the
// port, laid out as the original has it.
type ramVar struct {
	name string
	addr int
	get  func(g *Game) []byte
}

func one(b byte) []byte    { return []byte{b} }
func word(w uint16) []byte { return []byte{byte(w), byte(w >> 8)} }

// bcdBytes is n as BCD, lowest two digits first.
func bcdBytes(n, size int) []byte {
	b := make([]byte, size)
	for i := range b {
		b[i] = byte(n%10 | n/10%10<<4)
		n /= 100
	}
	return b
}

func flagsByte(f flags) byte {
	var b byte
	for i, on := range []bool{f.FrameTicked, f.SpeedTick, f.BonusTick, f.OddFrame,
		f.DrawLevel, f.RandomLevels, f.SteppedOffEdge, f.Falling} {
		if on {
			b |= 1 << i
		}
	}
	return b
}

// ramVars lists the original's RAM variables the port has. Left out:
// NEAR_TILES (the original also uses it as a buffer when drawing a level,
// and the port reads it only after rebuilding it), and the bytes the
// original borrows for a moment (SCRATCH, MASK_ROWS, CONTACT_BITS).
var ramVars = []ramVar{
	{"NUM_PLAYERS", sym.NumPlayers, func(g *Game) []byte { return one(g.NumPlayers) }},
	{"LEVEL", sym.Level, func(g *Game) []byte { return one(g.Level) }},
	{"CUR_PLAYER", sym.CurPlayer, func(g *Game) []byte { return one(g.CurPlayer) }},
	{"PLAYER_SPEEDS", sym.PlayerSpeeds, func(g *Game) []byte { return g.PlayerSpeeds[:] }},
	{"PLAYER_LIVES", sym.PlayerLives, func(g *Game) []byte { return g.PlayerLives[:] }},
	{"PLAYER_SCORES", sym.PlayerScores, func(g *Game) []byte {
		var b []byte
		for _, s := range g.PlayerScores {
			b = append(b, bcdBytes(s, 3)...)
		}
		return b
	}},
	{"BONUS", sym.Bonus, func(g *Game) []byte { return bcdBytes(g.Bonus, 2) }},
	{"BOMBS_LEFT", sym.BombsLeft, func(g *Game) []byte { return one(g.BombsLeft) }},
	{"PLAYER_X", sym.PlayerX, func(g *Game) []byte { return one(g.PlayerX) }},
	{"PLAYER_Y", sym.PlayerY, func(g *Game) []byte { return one(g.PlayerY) }},
	{"PLAYER_CONTACT", sym.PlayerContact, func(g *Game) []byte { return one(byte(g.Contact)) }},
	{"nudge side", sym.PlayerContact + 1, func(g *Game) []byte { return one(byte(g.NudgeSide)) }},
	{"JUMP_DIR", sym.JumpDir, func(g *Game) []byte { return one(g.JumpDir) }},
	{"JUMP_POS", sym.JumpPos, func(g *Game) []byte { return one(g.JumpPos) }},
	{"BOUNCE_DIR", sym.BounceDir, func(g *Game) []byte { return one(g.BounceDir) }},
	{"ARC_STEP", sym.ArcStep, func(g *Game) []byte { return one(g.ArcStep) }},
	{"STEP_COUNT", sym.StepCount, func(g *Game) []byte { return one(g.StepCount) }},
	{"FALL_FRAME", sym.FallFrame, func(g *Game) []byte { return one(g.FallFrame) }},
	{"BULLET_STATE", sym.BulletState, func(g *Game) []byte { return g.BulletState[:] }},
	{"SPECIAL_STATE", sym.SpecialState, func(g *Game) []byte { return g.SpecialState[:] }},
	{"SCRATCH2", sym.Scratch2, func(g *Game) []byte { return one(g.Scratch2) }},
	{"TEXT_POS", sym.TextPos, func(g *Game) []byte { return word(uint16(g.TextPos)) }},
	{"FALL_NOTE", sym.FallNote, func(g *Game) []byte { return g.FallNote[:] }},
	{"SPRITE_COUNT", sym.SpriteCount, func(g *Game) []byte { return one(byte(g.SpriteCount)) }},
	{"SPRITE_ORDER", sym.SpriteOrder, func(g *Game) []byte { return g.SpriteOrder[:] }},
	{"SPRITE_ATTRS", sym.SpriteAttrs, func(g *Game) []byte {
		var b []byte
		for _, s := range g.SpriteAttrs {
			b = append(b, s.Y, s.X, s.Pattern, s.Colour)
		}
		return b
	}},
	{"FRAME_COUNT", sym.FrameCount, func(g *Game) []byte { return word(g.FrameCount) }},
	{"SPEED_COUNTDOWN", sym.SpeedCountdown, func(g *Game) []byte { return one(g.SpeedCountdown) }},
	{"TIMER_PERIOD", sym.TimerPeriod, func(g *Game) []byte { return one(g.TimerPeriod) }},
	{"TIMER_COUNT", sym.TimerCount, func(g *Game) []byte { return one(g.TimerCount) }},
	{"GAME_FLAGS", sym.GameFlags, func(g *Game) []byte { return one(flagsByte(g.Flags)) }},
	{"BACKDROP", sym.Backdrop, func(g *Game) []byte { return one(g.Backdrop) }},
	{"VDP_STATUS", sym.VdpStatus, func(g *Game) []byte { return one(g.VDPStatus) }},
	{"IDLE_COUNT", sym.IdleCount, func(g *Game) []byte { return word(g.IdleCount) }},
	{"PLAYER_INITIALS", sym.PlayerInitials, func(g *Game) []byte {
		var b []byte
		for _, p := range g.PlayerInitials {
			b = append(b, p[:]...)
		}
		return b
	}},
	{"HIGH_SCORE_TABLE", sym.HighScoreTable, func(g *Game) []byte {
		var b []byte
		for _, e := range g.HighScores {
			b = append(b, e.Initials[:]...)
			if e.Score < 0 {
				b = append(b, 0xFF, 0xFF, 0xFF)
			} else {
				b = append(b, bcdBytes(e.Score, 3)...)
			}
		}
		return b
	}},
	// The BIOS's variables.
	{"RAND_NUM", sym.RandNum, func(g *Game) []byte { return word(g.bios.Rand) }},
	{"VDP_REG1", sym.VdpReg1, func(g *Game) []byte { return one(g.bios.Reg1) }},
	{"MUX_SPRITES", sym.MuxSprites, func(g *Game) []byte {
		if g.bios.MuxSprites {
			return one(1)
		}
		return one(0)
	}},
	{"sound areas", sym.SoundArea1, func(g *Game) []byte {
		var b []byte
		areas := g.bios.Sound.Areas
		for _, a := range areas[:len(areas)-1] {
			b = append(b, a.Bytes()...)
		}
		return append(b, areas[len(areas)-1].Song) // the end marker
	}},
	{"sound table", 0x7020, func(g *Game) []byte { return word(sym.SoundTable) }},
	{"sound channels", 0x7022, func(g *Game) []byte {
		var b []byte
		for _, i := range g.bios.Sound.Channels() {
			addr := uint16(0x024C) // the BIOS's silent area
			if i >= 0 {
				addr = uint16(sym.SoundArea1 + i*10)
			}
			b = append(b, word(addr)...)
		}
		return b
	}},
	{"last noise", 0x702A, func(g *Game) []byte { return one(g.bios.Sound.LastNoise()) }},
	{"table addresses", 0x73F2, func(g *Game) []byte {
		var b []byte
		for _, a := range g.bios.TableAddr {
			b = append(b, word(uint16(a))...)
		}
		return b
	}},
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
	if err := os7.UseBIOSFont(dump); err != nil {
		t.Fatal(err)
	}
	return dump
}

// original is a run of the original: the state at each wait.
type original struct {
	snaps   []snapshot
	input   func(frame int) os7.Controller
	pokes   []script.Poke
	stopped string // why it stopped before the end, if it did
}

// sizer is a game whose variables have their sizes, for runOriginal.
var sizer = func() *Game {
	b := &os7.BIOS{Read: rom.Byte}
	b.SoundInit(7, sym.SoundTable)
	return New(b)
}()

// runOriginal runs the original for frames frames, with input giving the
// controller for each frame, or until it reaches one of stops (an
// address, and what it means). pokes are applied when it reaches their
// addresses.
func runOriginal(t *testing.T, input func(frame int) coleco.Joystick, pokes []script.Poke, frames int, stops map[int]string) original {
	t.Helper()
	m, err := coleco.New(rom.Image(), biosDump(t))
	if err != nil {
		t.Fatal(err)
	}
	o := original{input: func(f int) os7.Controller { return controller(input(f)) }, pokes: pokes}
	frame := 0
	m.Trap = func(pc uint16) bool {
		if why, ok := stops[int(pc)]; ok {
			o.stopped = why
			return true
		}
		if waitEnds[pc] {
			s := snapshot{
				frame: frame,
				psg:   psg.Registers(m.PSG.Registers()),
				vram:  append([]byte(nil), m.VDP.VRAM[:]...),
				regs:  m.VDP.Reg,
				ram:   map[int]byte{},
				input: controller(m.Input),
			}
			for _, v := range ramVars {
				for i := range len(v.get(sizer)) {
					s.ram[v.addr+i] = m.Peek(uint16(v.addr + i))
				}
			}
			o.snaps = append(o.snaps, s)
		}
		return false
	}
	script.Script{Pokes: pokes}.Attach(m)
	for ; frame < frames && o.stopped == ""; frame++ {
		m.Input = input(frame)
		if err := m.RunFrame(); err != nil {
			t.Fatal(err)
		}
	}
	return o
}

// pokePort writes value to the original's RAM address addr in the port:
// the variables the sessions poke.
func pokePort(g *Game, addr int, value byte) {
	switch addr {
	case sym.Level:
		g.Level = value
	case sym.BombsLeft:
		g.BombsLeft = value
	case sym.PlayerX:
		g.PlayerX = value
	case sym.PlayerY:
		g.PlayerY = value
	case sym.PlayerScores + 1: // player 1's hundreds and thousands
		s := g.PlayerScores[0]
		g.PlayerScores[0] = s/10000*10000 + bcd(int(value))*100 + s%100
	default:
		panic(fmt.Sprintf("pokePort: $%04X isn't a variable the port can poke", addr))
	}
}

// controller converts the reference emulator's input to the port's.
func controller(j coleco.Joystick) os7.Controller {
	c := os7.Controller{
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
	var v vdp.VDP
	chip := psg.NewPSG()
	bios := &os7.BIOS{VDP: &v, PSG: chip}
	waits := 0
	sinceWait := 0
	var r *Runner
	failed := ""
	check := func() {
		if failed != "" || waits >= len(want) {
			return
		}
		if msg := diff(r.Game, want[waits]); msg != "" {
			failed = fmt.Sprintf("wait %d (the original's frame %d): %s", waits, want[waits].frame, msg)
		} else if got := chip.Registers(); got != want[waits].psg {
			msg = fmt.Sprintf("sound chip is %+v, want %+v", got, want[waits].psg)
			failed = fmt.Sprintf("wait %d (the original's frame %d): %s", waits, want[waits].frame, msg)
		}
		bios.Input[0] = want[waits].input
		sinceWait = 0
		waits++
	}
	bios.Input[0] = o.input(0)
	r = Start(bios)
	r.AfterWait = check
	r.At = func(addr int) {
		for _, p := range o.pokes {
			if int(p.PC) == addr {
				pokePort(r.Game, int(p.Addr), p.Value)
			}
		}
	}
	for waits < len(want) && failed == "" {
		sinceWait++
		if waits > 0 {
			bios.Input[0] = o.input(want[waits-1].frame + sinceWait)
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

// diff describes the first difference between the port and the
// original's snapshot, or returns "".
func diff(g *Game, want snapshot) string {
	for _, v := range ramVars {
		got := v.get(g)
		for i, b := range got {
			if w := want.ram[v.addr+i]; b != w {
				return fmt.Sprintf("%s+%d ($%04X) is $%02X, want $%02X", v.name, i, v.addr+i, b, w)
			}
		}
	}
	if g.vdp.Reg != want.regs {
		return fmt.Sprintf("VDP registers are % X, want % X", g.vdp.Reg, want.regs)
	}
	for a, b := range g.vdp.VRAM {
		if w := want.vram[a]; b != w {
			return fmt.Sprintf("VRAM $%04X is $%02X, want $%02X", a, b, w)
		}
	}
	return ""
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
var notPortedYet = map[int]string{
	sym.L3Init:          "level 3",
	sym.L4Init:          "level 4",
	sym.L6Init:          "level 6",
	sym.WeaveBullets:    "level 7",
	sym.L8Init:          "level 8",
	sym.L9Init:          "level 9",
	sym.L10Init:         "level 10",
	sym.L11Init:         "level 11",
	sym.L12Init:         "level 12",
	sym.Congratulations: "the ending",
}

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
