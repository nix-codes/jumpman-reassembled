package game

import (
	"slices"
	"strings"
	"testing"

	"jumpman/internal/cartridge"
	"jumpman/internal/data"
	"jumpman/internal/input"
	"jumpman/internal/psg"
	"jumpman/internal/reference/script"
)

// portRun is the port playing a cartridge, with a session's input and
// pokes, a frame at a time.
type portRun struct {
	r      *Runner
	input  [2]input.Controller
	s      script.Script
	frames int
}

func startPort(cart *cartridge.Cartridge, s script.Script) *portRun {
	p := &portRun{s: s}
	p.input[0] = controller(s.At(0))
	p.r = Start(cart, psg.NewPSG(), &p.input)
	p.r.At = func(c Checkpoint) {
		for _, poke := range s.Pokes {
			if int(poke.PC) == checkpointAddrs[c] {
				pokePort(p.r.Game, int(poke.Addr), poke.Value)
			}
		}
	}
	return p
}

// frame runs the port's next frame.
func (p *portRun) frame() error {
	p.frames++
	p.input[0] = controller(p.s.At(p.frames))
	return p.r.Frame()
}

// remadeAs is the original's levels with level n replaced by the remade
// cartridge's level i: a cartridge that isn't the original.
func remadeAs(t *testing.T, n, i int) *cartridge.Cartridge {
	t.Helper()
	var remade *cartridge.Cartridge
	for _, c := range cartridge.Included() {
		if c.Title == "JUMPMAN JUNIOR REMADE" {
			remade = c
		}
	}
	if remade == nil {
		t.Fatal("no JUMPMAN JUNIOR REMADE")
	}
	levels := slices.Clone(cartridge.JumpmanJunior.Levels)
	levels[n-1] = remade.Levels[i]
	return &cartridge.Cartridge{Title: "TEST", Levels: levels}
}

// TestRemadeLevels: Jumpman Junior Remade's levels, the original's levels
// 1 and 5 read from a file, play exactly as the original's do, with the
// same input: the whole state (as the original's RAM, video memory and
// sound chip) is the same at every frame, from power on until the level
// is over. Neither level has routines of its own, so the file holds all
// there is of them.
func TestRemadeLevels(t *testing.T) {
	tests := []struct {
		session  string
		level, i int
	}{
		{"20261126-230226", 1, 0}, // played through levels 1-4
		{"01-scripted-level05", 5, 1},
		{"00-scripted-start", 1, 0},
	}
	for _, tt := range tests {
		t.Run(tt.session, func(t *testing.T) {
			s, err := script.Load("testdata/sessions/" + tt.session + ".txt")
			if err != nil {
				t.Fatal(err)
			}
			orig := startPort(nil, s)
			file := startPort(remadeAs(t, tt.level, tt.i), s)
			played := 0
			for orig.frames < s.End()+600 {
				g := orig.r.Game
				if g.Level != 0 && g.Level != byte(tt.level) {
					break // the level is over
				}
				if g.Level == byte(tt.level) && g.Map != nil {
					played++
				}
				if msg := diff(project(file.r.Game), project(g)); msg != "" {
					t.Fatalf("frame %d: %s", orig.frames, msg)
				}
				for _, p := range []*portRun{orig, file} {
					if err := p.frame(); err != nil {
						t.Fatal(err)
					}
				}
			}
			if played < 600 {
				t.Fatalf("only %d frames on level %d", played, tt.level)
			}
			t.Logf("%d frames the same, %d of them on level %d", orig.frames, played, tt.level)
		})
	}
}

// quickLevel is a level with one bomb, where the player starts: it ends
// as soon as the player appears.
func quickLevel(name string) data.Level {
	l := data.Level{
		Name:     data.Text{Row: 22, Col: 12, Chars: "\x75" + name},
		Bonus:    100,
		Backdrop: 4,
		StartX:   123, StartY: 157,
		Bombs: []data.Bomb{{Row: 20, Col: 15}},
	}
	for r := range data.MapRows - 1 {
		l.Map[r] = strings.Repeat(" ", 32)
	}
	l.Map[data.MapRows-1] = strings.Repeat("#", 32)
	return l
}

// TestCartridgeEnding: after a cartridge's last level comes the ending,
// then its levels at random, only its own.
func TestCartridgeEnding(t *testing.T) {
	cart := &cartridge.Cartridge{Title: "QUICK", Levels: cartridge.Levels([]data.Level{quickLevel("A"), quickLevel("B"), quickLevel("C")})}
	var in [2]input.Controller
	r := Start(cart, psg.NewPSG(), &in)
	for range 100 { // the title
		if err := r.Frame(); err != nil {
			t.Fatal(err)
		}
	}
	r.GoToLevel(1)
	g := r.Game
	var played []byte // the levels played, in order
	r.At = func(c Checkpoint) {
		if c == PlayerAppears {
			played = append(played, g.Level)
		}
	}
	ending := false
	for frame := 0; frame < 40000 && len(played) < 12; frame++ {
		if err := r.Frame(); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(g.Screen.Names()[11*32:12*32]), "CONGRATULATIONS") {
			if len(played) != 3 {
				t.Fatalf("the ending after levels %v", played)
			}
			ending = true
		}
	}
	if !ending {
		t.Fatalf("no ending: levels %v", played)
	}
	if !slices.Equal(played[:3], []byte{1, 2, 3}) {
		t.Fatalf("levels %v: want 1, 2, 3 first", played)
	}
	for _, l := range played[3:] {
		if l < 1 || l > 3 {
			t.Fatalf("levels %v: random level %d isn't one of the cartridge's", played, l)
		}
	}
	if len(played) < 12 {
		t.Fatalf("only levels %v", played)
	}
	t.Logf("levels %v", played)
}

// TestStop: a stopped game ends, mid-play, and its Runner says so.
func TestStop(t *testing.T) {
	r := Start(nil, psg.NewPSG(), new([2]input.Controller))
	for range 100 {
		if err := r.Frame(); err != nil {
			t.Fatal(err)
		}
	}
	r.GoToLevel(2)
	for range 600 {
		r.Frame()
	}
	r.Stop()
	if err := r.Frame(); err != errStopped {
		t.Fatalf("after Stop, Frame returned %v", err)
	}
	r.Stop() // again: nothing happens
}
