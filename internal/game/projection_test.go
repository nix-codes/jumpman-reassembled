package game

import (
	"fmt"
	"testing"

	"jumpman/internal/data"
	"jumpman/internal/rom"
	"jumpman/internal/screen"

	"jumpman/internal/psg"
	"jumpman/internal/sym"
)

// The projection: the original machine's state (its RAM variables, VDP
// registers, VRAM and sound chip) as the port's state shows it. The
// comparison tests reach the port's state only through this file
// (project, and pokePort for the sessions' pokes), so the game can change
// shape while they stay as strict: when it does, only this file follows.

// machineState is what the comparison tests compare: the same for the
// original (read from the emulator) and the port (projected).
type machineState struct {
	ram  map[int]byte // the RAM variables in ramVars, by address
	regs [8]byte      // the VDP's registers
	vram []byte       // all 16 KB of VRAM
	psg  psg.Registers
}

// project returns the port's state as the original's machine would hold
// it.
func project(g *Game) machineState {
	s := machineState{
		ram:  map[int]byte{},
		regs: g.Screen.Registers(),
		vram: g.Screen.VRAM(),
		psg:  g.bios.PSG.(*psg.PSG).Registers(),
	}
	if g.Map != nil {
		copy(s.vram[levelMapAddr:], g.Map[:])
	}
	for _, v := range ramVars {
		b := v.get(g)
		if len(b) != v.size {
			panic(fmt.Sprintf("project: %s is %d bytes, want %d", v.name, len(b), v.size))
		}
		for i, x := range b {
			s.ram[v.addr+i] = x
		}
	}
	return s
}

// diff describes the first difference between got and want, or returns
// "".
func diff(got, want machineState) string {
	for _, v := range ramVars {
		for i := range v.size {
			a := v.addr + i
			if b, w := got.ram[a], want.ram[a]; b != w {
				return fmt.Sprintf("%s+%d ($%04X) is $%02X, want $%02X", v.name, i, a, b, w)
			}
		}
	}
	if got.regs != want.regs {
		return fmt.Sprintf("VDP registers are % X, want % X", got.regs, want.regs)
	}
	for a, b := range got.vram {
		if w := want.vram[a]; b != w {
			return fmt.Sprintf("VRAM $%04X is $%02X, want $%02X", a, b, w)
		}
	}
	if got.psg != want.psg {
		return fmt.Sprintf("sound chip is %+v, want %+v", got.psg, want.psg)
	}
	return ""
}

// levelMapAddr is where the original keeps the level's map in VRAM
// (LEVEL_MAP).
const levelMapAddr = 0x0400

// ramVar is a RAM variable of the original, and how to read it from the
// port, laid out as the original has it.
type ramVar struct {
	name string
	addr int
	size int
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

// perPlayer is a table of the original's with an entry per player: f's
// bytes for each.
func perPlayer(g *Game, f func(p Player) []byte) []byte {
	var b []byte
	for _, p := range g.Players.All {
		b = append(b, f(p)...)
	}
	return b
}

func flagsByte(c Clock, f flags, j fall) byte {
	var b byte
	for i, on := range []bool{c.FrameTicked, c.SpeedTick, c.BonusTick, c.OddFrame,
		f.DrawLevel, f.RandomLevels, j.SteppedOffEdge, j.Falling} {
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
	{"NUM_PLAYERS", sym.NumPlayers, 1, func(g *Game) []byte { return one(g.Players.Count) }},
	{"LEVEL", sym.Level, 1, func(g *Game) []byte { return one(g.Level) }},
	{"CUR_PLAYER", sym.CurPlayer, 1, func(g *Game) []byte { return one(g.Players.Current) }},
	{"PLAYER_SPEEDS", sym.PlayerSpeeds, 4, func(g *Game) []byte { return perPlayer(g, func(p Player) []byte { return one(p.Speed) }) }},
	{"PLAYER_LIVES", sym.PlayerLives, 4, func(g *Game) []byte { return perPlayer(g, func(p Player) []byte { return one(p.Lives) }) }},
	{"PLAYER_SCORES", sym.PlayerScores, 12, func(g *Game) []byte {
		return perPlayer(g, func(p Player) []byte { return bcdBytes(p.Score, 3) })
	}},
	{"BONUS", sym.Bonus, 2, func(g *Game) []byte { return bcdBytes(g.Bonus, 2) }},
	{"BOMBS_LEFT", sym.BombsLeft, 1, func(g *Game) []byte { return one(g.BombsLeft) }},
	{"PLAYER_X", sym.PlayerX, 1, func(g *Game) []byte { return one(g.Jumpman.X) }},
	{"PLAYER_Y", sym.PlayerY, 1, func(g *Game) []byte { return one(g.Jumpman.Y) }},
	{"PLAYER_CONTACT", sym.PlayerContact, 1, func(g *Game) []byte { return one(byte(g.Jumpman.Contact)) }},
	{"nudge side", sym.PlayerContact + 1, 1, func(g *Game) []byte { return one(byte(g.Jumpman.NudgeSide)) }},
	{"JUMP_DIR", sym.JumpDir, 1, func(g *Game) []byte { return one(g.Jumpman.Jump.Dir) }},
	{"JUMP_POS", sym.JumpPos, 1, func(g *Game) []byte { return one(g.Jumpman.Jump.Pos) }},
	{"BOUNCE_DIR", sym.BounceDir, 1, func(g *Game) []byte { return one(g.Jumpman.Fall.BounceDir) }},
	{"ARC_STEP", sym.ArcStep, 1, func(g *Game) []byte { return one(g.Jumpman.Fall.ArcStep) }},
	{"STEP_COUNT", sym.StepCount, 1, func(g *Game) []byte { return one(g.Jumpman.Steps) }},
	{"FALL_FRAME", sym.FallFrame, 1, func(g *Game) []byte { return one(g.Jumpman.Fall.Frame) }},
	{"BULLET_STATE", sym.BulletState, 3, func(g *Game) []byte {
		var b []byte
		for _, l := range g.Bullets.list {
			s := l.Dir
			if l.Fired {
				s |= 0x80
			}
			b = append(b, s)
		}
		return b
	}},
	{"SPECIAL_STATE", sym.SpecialState, 12, func(g *Game) []byte { b := g.specialBytes(); return b[:] }},
	{"SCRATCH2", sym.Scratch2, 1, func(g *Game) []byte { return one(g.Scratch2) }},
	{"TEXT_POS", sym.TextPos, 2, func(g *Game) []byte { return word(uint16(g.TextPos)) }},
	{"FALL_NOTE", sym.FallNote, 5, func(g *Game) []byte {
		var b []byte
		for _, n := range g.fallNotes() {
			b = append(b, n.Bytes()...)
		}
		if b == nil {
			return make([]byte, 5) // not built yet: RAM as it starts
		}
		return b
	}},
	{"SPRITE_COUNT", sym.SpriteCount, 1, func(g *Game) []byte { return one(byte(g.SpriteCount)) }},
	{"SPRITE_ORDER", sym.SpriteOrder, 16, func(g *Game) []byte { return g.SpriteOrder[:] }},
	{"SPRITE_ATTRS", sym.SpriteAttrs, 128, func(g *Game) []byte {
		var b []byte
		for _, s := range g.spriteTable() {
			b = append(b, s.Y, s.X, s.Pattern, s.Colour)
		}
		return b
	}},
	{"FRAME_COUNT", sym.FrameCount, 2, func(g *Game) []byte { return word(g.Clock.Frames) }},
	{"SPEED_COUNTDOWN", sym.SpeedCountdown, 1, func(g *Game) []byte { return one(g.Clock.SpeedCountdown) }},
	{"TIMER_PERIOD", sym.TimerPeriod, 1, func(g *Game) []byte { return one(g.Clock.TimerPeriod) }},
	{"TIMER_COUNT", sym.TimerCount, 1, func(g *Game) []byte { return one(g.Clock.TimerCount) }},
	{"GAME_FLAGS", sym.GameFlags, 1, func(g *Game) []byte { return one(flagsByte(g.Clock, g.Flags, g.Jumpman.Fall)) }},
	{"BACKDROP", sym.Backdrop, 1, func(g *Game) []byte { return one(g.Backdrop) }},
	{"VDP_STATUS", sym.VdpStatus, 1, func(g *Game) []byte { return one(g.VDPStatus) }},
	{"IDLE_COUNT", sym.IdleCount, 2, func(g *Game) []byte { return word(g.Clock.Idle) }},
	{"PLAYER_INITIALS", sym.PlayerInitials, 12, func(g *Game) []byte {
		return perPlayer(g, func(p Player) []byte { return p.Initials[:] })
	}},
	{"HIGH_SCORE_TABLE", sym.HighScoreTable, 120, func(g *Game) []byte {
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
	{"RAND_NUM", sym.RandNum, 2, func(g *Game) []byte { return word(g.bios.Rand) }},
	{"VDP_REG1", sym.VdpReg1, 1, func(g *Game) []byte { return one(g.Screen.Registers()[1]) }},
	{"MUX_SPRITES", sym.MuxSprites, 1, func(g *Game) []byte {
		if g.bios.MuxSprites {
			return one(1)
		}
		return one(0)
	}},
	{"sound areas", sym.SoundArea1, 71, func(g *Game) []byte {
		var b []byte
		areas := g.bios.Sound.Areas
		for _, a := range areas[:len(areas)-1] {
			next := noteAddr(g, a.NextSong, a.Next)
			b = append(b, a.Song, byte(next), byte(next>>8), byte(a.Tone), byte(a.Tone>>8),
				a.Length, a.FreqSweep, a.FreqStep, a.VolSweep, a.VolTiming)
		}
		return append(b, areas[len(areas)-1].Song) // the end marker
	}},
	{"sound table", 0x7020, 2, func(g *Game) []byte { return word(sym.SoundTable) }},
	{"sound channels", 0x7022, 8, func(g *Game) []byte {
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
	{"last noise", 0x702A, 1, func(g *Game) []byte { return one(g.bios.Sound.LastNoise()) }},
	{"table addresses", 0x73F2, 10, func(g *Game) []byte {
		var b []byte
		s := &g.Screen
		// INIT_TABLE's addresses, in its order: sprite attributes, sprite
		// patterns, names, patterns, colours.
		for _, a := range []int{screen.SpritesAddr, screen.SpritePatternsAddr, s.NameAddr(), s.PatternAddr(), s.ColourAddr()} {
			b = append(b, word(uint16(a))...)
		}
		return b
	}},
}

// noteAddr is the address of note next of sound song in the original
// (0 when no sound has played yet): the sound's address in SOUND_TABLE,
// and the bytes of the notes before it.
func noteAddr(g *Game, song, next int) uint16 {
	if song == 0 {
		return 0
	}
	addr := rom.Word(sym.SoundTable + (song-1)*4)
	for _, n := range g.Sounds[song-1].Notes[:next] {
		addr += len(n.Bytes())
	}
	return uint16(addr)
}

// checkpointAddrs are the original's addresses for the port's
// checkpoints: the sessions poke RAM when the original reaches them.
var checkpointAddrs = map[Checkpoint]int{
	NewGameLevelSet: sym.NewGame + 0x0F,
	PlayerAppears:   sym.PlayerAppears,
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
		g.Jumpman.X = value
	case sym.PlayerY:
		g.Jumpman.Y = value
	case sym.PlayerScores + 1: // player 1's hundreds and thousands
		s := g.Players.All[0].Score
		g.Players.All[0].Score = s/10000*10000 + bcd(int(value))*100 + s%100
	default:
		panic(fmt.Sprintf("pokePort: $%04X isn't a variable the port can poke", addr))
	}
}

// bcd is the value of a BCD byte.
func bcd(b int) int { return b>>4*10 + b&0x0F }

// TestEndingMovesAddr: the dance's place is kept as the original keeps
// it, an address in ENDING_MOVES (see endingMovesAddr).
func TestEndingMovesAddr(t *testing.T) {
	if endingMovesAddr != sym.EndingMoves {
		t.Errorf("endingMovesAddr is $%04X, ENDING_MOVES is at $%04X", endingMovesAddr, sym.EndingMoves)
	}
}

// TestConstants: the port's names for the original's constants have
// their values.
func TestConstants(t *testing.T) {
	for _, c := range []struct {
		name      string
		got, want int
	}{
		{"screen.PlayNamesAddr", screen.PlayNamesAddr, sym.ScreenNames},
		{"levelMapAddr", levelMapAddr, sym.LevelMap},
		{"screen.TextNamesAddr", screen.TextNamesAddr, sym.TextNames},
		{"screen.TextColoursAddr", screen.TextColoursAddr, sym.TextColours},
		{"bombTile", bombTile, sym.BombTile},
		{"bombTile's map character", int(data.MapTile('*')), sym.BombTile},
		{"bottomY", bottomY, sym.BottomY},
		{"hiddenY", hiddenY, sym.HiddenY},
	} {
		if c.got != c.want {
			t.Errorf("%s is $%X, want $%X", c.name, c.got, c.want)
		}
	}
}
