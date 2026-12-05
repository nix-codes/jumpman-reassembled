package game

import (
	"bytes"
	"fmt"
	"image/color"
	"reflect"
	"slices"
	"strings"
	"testing"

	"jumpman/internal/cartridge"
	"jumpman/internal/data"
	"jumpman/internal/input"
	"jumpman/internal/psg"
	"jumpman/internal/reference/script"
	"jumpman/internal/scene"
	"jumpman/internal/screen"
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

// remadeLevel is Jumpman Junior Remade's remake of the original's level
// n: the level of the same name.
func remadeLevel(t *testing.T, n int) cartridge.Level {
	t.Helper()
	for _, c := range cartridge.Included() {
		if c.Title != "JUMPMAN JUNIOR REMADE" {
			continue
		}
		for _, l := range c.Levels {
			if l.Name == cartridge.JumpmanJunior.Levels[n-1].Name {
				return l
			}
		}
	}
	t.Fatalf("Jumpman Junior Remade has no level %d", n)
	return cartridge.Level{}
}

// remadeScenes are Jumpman Junior Remade's title screen and ending: the
// original's, as scenes.
func remadeScenes(t *testing.T) (title, ending scene.Scene) {
	t.Helper()
	for _, c := range cartridge.Included() {
		if c.Title == "JUMPMAN JUNIOR REMADE" {
			if c.TitleScreen == nil || c.Ending == nil {
				t.Fatal("Jumpman Junior Remade has no title screen or no ending")
			}
			return c.TitleScreen, c.Ending
		}
	}
	t.Fatal("Jumpman Junior Remade isn't included")
	return nil, nil
}

// remadeAs is the original's levels with level n replaced by its remake,
// and so are all the levels before it that have one: a cartridge that
// isn't the original, for sessions that play level n.
func remadeAs(t *testing.T, n int) *cartridge.Cartridge {
	t.Helper()
	levels := slices.Clone(cartridge.JumpmanJunior.Levels)
	levels[n-1] = remadeLevel(t, n)
	title, _ := remadeScenes(t)
	for _, c := range cartridge.Included() {
		if c.Title != "JUMPMAN JUNIOR REMADE" {
			continue
		}
		for _, l := range c.Levels {
			for i := range n - 1 {
				if l.Name == levels[i].Name {
					levels[i] = l
				}
			}
		}
	}
	return &cartridge.Cartridge{Title: "TEST", Levels: levels, TitleScreen: title}
}

// TestRemadeLevels: Jumpman Junior Remade's levels, the original's levels
// 1 and 5 read from a file, play exactly as the original's do, with the
// same input: the whole state (as the original's RAM, video memory and
// sound chip) is the same at every frame, from power on until the level
// is over. Neither level has routines of its own, so the file holds all
// there is of them.
func TestRemadeLevels(t *testing.T) {
	tests := []struct {
		session string
		level   int
	}{
		{"20261126-230226", 1}, // played through levels 1-4
		{"01-scripted-level05", 5},
		{"00-scripted-start", 1},
	}
	for _, tt := range tests {
		t.Run(tt.session, func(t *testing.T) {
			s, err := script.Load("testdata/sessions/" + tt.session + ".txt")
			if err != nil {
				t.Fatal(err)
			}
			orig := startPort(nil, s)
			file := startPort(remadeAs(t, tt.level), s)
			played := 0
			for orig.frames < s.End()+600 {
				g := orig.r.Game
				if g.Level != 0 && g.Level != byte(tt.level) {
					break // the level is over
				}
				if g.Level == byte(tt.level) && g.field != nil {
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

// TestRemadeEnding: Jumpman Junior Remade's ending, the original's as a
// scene, is the original's: the original with it in place of its own
// plays the same, the whole state at every frame, through the sessions
// that reach the ending (one pressing * during it).
func TestRemadeEnding(t *testing.T) {
	_, ending := remadeScenes(t)
	cart := *cartridge.JumpmanJunior
	cart.Ending = ending
	for _, session := range []string{"05-scripted-level12-ending", "05-scripted-level12-ending-star"} {
		t.Run(session, func(t *testing.T) {
			s, err := script.Load("testdata/sessions/" + session + ".txt")
			if err != nil {
				t.Fatal(err)
			}
			orig := startPort(nil, s)
			file := startPort(&cart, s)
			ended := 0
			for orig.frames < s.End()+600 {
				if _, ok := orig.r.Game.special.(*endingState); ok {
					ended++
				}
				if msg := diff(project(file.r.Game), project(orig.r.Game)); msg != "" {
					t.Fatalf("frame %d: %s", orig.frames, msg)
				}
				for _, p := range []*portRun{orig, file} {
					if err := p.frame(); err != nil {
						t.Fatal(err)
					}
				}
			}
			if ended < 100 {
				t.Fatalf("only %d frames of the ending", ended)
			}
			t.Logf("%d frames the same, %d of them in the ending", orig.frames, ended)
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

// TestCartridgeEnding: after a cartridge's last level comes its ending,
// if it has one, then its levels at random, never past its last. One
// without an ending goes straight on to them.
func TestCartridgeEnding(t *testing.T) {
	_, ending := remadeScenes(t)
	for _, withEnding := range []bool{true, false} {
		t.Run(fmt.Sprintf("ending %v", withEnding), func(t *testing.T) {
			cart := &cartridge.Cartridge{Title: "QUICK", Levels: cartridge.Levels([]data.Level{quickLevel("A"), quickLevel("B"), quickLevel("C")})}
			if withEnding {
				cart.Ending = ending
			}
			var in [2]input.Controller
			r := Start(cart, psg.NewPSG(), &in)
			t.Cleanup(r.Stop)
			frames(t, r, 100)
			r.GoToLevel(1)
			g := r.Game
			var played []byte // the levels played, in order
			r.At = func(c Checkpoint) {
				if c == PlayerAppears {
					played = append(played, g.Level)
				}
			}
			ended := false
			for frame := 0; frame < 40000 && len(played) < 12; frame++ {
				frames(t, r, 1)
				if strings.Contains(string(g.Screen.Names()[11*32:12*32]), "CONGRATULATIONS") {
					if len(played) != 3 {
						t.Fatalf("the ending after levels %v", played)
					}
					ended = true
				}
			}
			if ended != withEnding {
				t.Fatalf("ending shown: %v; levels %v", ended, played)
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
		})
	}
}

// TestCartridgeWithoutTitle: a cartridge without a title screen starts
// at the selection menu, with nothing of the original's title.
func TestCartridgeWithoutTitle(t *testing.T) {
	cart := &cartridge.Cartridge{Title: "QUICK", Levels: cartridge.Levels([]data.Level{quickLevel("A")})}
	var in [2]input.Controller
	r := Start(cart, psg.NewPSG(), &in)
	t.Cleanup(r.Stop)
	frames(t, r, 2)
	names := string(r.Game.Screen.Names()[:])
	if !strings.Contains(names, data.PlayersText) || strings.Contains(names, "JUMPMAN JUNIOR") || r.Game.Sound.Playing() {
		t.Fatalf("2 frames in, the screen isn't the menu's, or the title tune plays:\n%q", names)
	}
}

// TestSceneArt: a title's art steps draw their pictures where they
// say, in their colour on the backdrop, over the text beneath; a hidden
// one is in place, in its characters, but shows only the backdrop.
func TestSceneArt(t *testing.T) {
	title, err := scene.Parse([]byte(`[
		{"screen": {"mode": "text", "backdrop": 4}},
		{"text": {"row": 2, "col": 0, "chars": "ABCDEFGH"}},
		{"art": {"x": 14, "y": 21, "first": 168, "colour": 11, "pixels": ["#.#", ".#.", "#.#"]}},
		{"art": {"x": 100, "y": 100, "first": 176, "colour": 6, "hidden": true, "pixels": ["##", "##"]}},
		{"wait": 1000}]`))
	if err != nil {
		t.Fatal(err)
	}
	cart := &cartridge.Cartridge{Title: "QUICK", Levels: cartridge.Levels([]data.Level{quickLevel("A")}), TitleScreen: title}
	var in [2]input.Controller
	r := Start(cart, psg.NewPSG(), &in)
	t.Cleanup(r.Stop)
	frames(t, r, 3)
	s := &r.Game.Screen
	pix := make([]byte, screen.Width*screen.Height*4)
	s.Render(pix)
	colour := func(x, y int) color.RGBA {
		i := (y*screen.Width + x) * 4
		return color.RGBA{pix[i], pix[i+1], pix[i+2], pix[i+3]}
	}
	yellow, backdrop := screen.Palette[11], screen.Palette[4]
	for _, p := range []struct {
		x, y int
		want color.RGBA
	}{
		{14, 21, yellow}, {15, 21, backdrop}, {16, 21, yellow}, // x 14-16: across the cells at x 8 and 16
		{15, 22, yellow}, {14, 22, backdrop},
		{14, 23, yellow}, {16, 23, yellow},
		{13, 21, backdrop}, {10, 18, backdrop}, // the rest of the cell is clear, the 'B' beneath gone
		{100, 100, backdrop}, {101, 101, backdrop}, // hidden
	} {
		if got := colour(p.x, p.y); got != p.want {
			t.Errorf("pixel %d, %d: %v, want %v", p.x, p.y, got, p.want)
		}
	}
	names := s.Names()
	if names[2*32+1] != 168 || names[2*32+2] != 169 || names[12*32+12] != 176 {
		t.Errorf("names: row 2 % X, row 12 % X", names[2*32:2*32+4], names[12*32+12:12*32+13])
	}
	if names[2*32] != 'A' || names[2*32+3] != 'D' {
		t.Errorf("the text beside the picture is gone: % X", names[2*32:2*32+8])
	}
}

// TestSceneColours: a colours step shows a hidden picture, its set
// pixels in the band's colour and the rest of its cells in the band's
// background, and leaves the other characters' colours alone.
func TestSceneColours(t *testing.T) {
	title, err := scene.Parse([]byte(`[
		{"screen": {"mode": "text", "backdrop": 4}},
		{"text": {"row": 2, "col": 0, "chars": "A"}},
		{"art": {"x": 100, "y": 100, "first": 176, "colour": 6, "hidden": true, "pixels": ["##", "##"]}},
		{"art": {"x": 20, "y": 100, "first": 184, "colour": 11, "pixels": ["#"]}},
		{"wait": 10},
		{"colours": [{"first": 176, "count": 8, "colour": 6, "background": 15}]},
		{"wait": 1000}]`))
	if err != nil {
		t.Fatal(err)
	}
	cart := &cartridge.Cartridge{Title: "QUICK", Levels: cartridge.Levels([]data.Level{quickLevel("A")}), TitleScreen: title}
	var in [2]input.Controller
	r := Start(cart, psg.NewPSG(), &in)
	t.Cleanup(r.Stop)
	s := &r.Game.Screen
	pix := make([]byte, screen.Width*screen.Height*4)
	colour := func(x, y int) color.RGBA {
		i := (y*screen.Width + x) * 4
		return color.RGBA{pix[i], pix[i+1], pix[i+2], pix[i+3]}
	}
	red, white, yellow, backdrop := screen.Palette[6], screen.Palette[15], screen.Palette[11], screen.Palette[4]
	check := func(when string, want []struct {
		x, y int
		want color.RGBA
	}) {
		s.Render(pix)
		for _, p := range want {
			if got := colour(p.x, p.y); got != p.want {
				t.Errorf("%s: pixel %d, %d: %v, want %v", when, p.x, p.y, got, p.want)
			}
		}
	}
	frames(t, r, 3)
	check("hidden", []struct {
		x, y int
		want color.RGBA
	}{{100, 100, backdrop}, {101, 101, backdrop}, {97, 100, backdrop}, {20, 100, yellow}})
	frames(t, r, 15)
	check("shown", []struct {
		x, y int
		want color.RGBA
	}{
		{100, 100, red}, {101, 101, red}, // the picture
		{96, 96, white}, {103, 103, white}, // the rest of its cell, the band's background
		{104, 100, backdrop}, {95, 100, backdrop}, // beyond its cell
		{20, 100, yellow}, {21, 100, backdrop}, // the other picture, its own colours
	})
	if s.Names()[2*32] != 'A' {
		t.Errorf("the text is gone")
	}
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

// seen is what a game shows and its player has, for comparing a remade
// level with the original's: the player, score, lives and bombs left,
// the tiles on screen, and the sprites on screen, as positions and
// colours (their patterns, the frames of animations, can differ),
// sorted. Sprites parked below the screen aren't seen.
type seen struct {
	names        screen.Names
	x, y         byte
	score        int
	lives, bombs byte
	level        byte
	sprites      []screen.Sprite
}

func see(g *Game) seen {
	s := seen{x: g.Jumpman.X, y: g.Jumpman.Y, score: g.Players.All[0].Score,
		lives: g.Players.All[0].Lives, bombs: g.BombsLeft, level: g.Level,
		names: *g.Screen.Names()}
	for _, sp := range g.Screen.Sprites {
		if sp.Y == screen.SpriteListEnd {
			break
		}
		if sp.Y >= 0xBF && sp.Y < 0xE0 {
			continue // below the screen: not seen
		}
		sp.Pattern = 0
		s.sprites = append(s.sprites, sp)
	}
	slices.SortFunc(s.sprites, func(a, b screen.Sprite) int {
		return int(a.Y)<<16 | int(a.X)<<8 | int(a.Colour) - (int(b.Y)<<16 | int(b.X)<<8 | int(b.Colour))
	})
	return s
}

// runAsOriginal runs the port on cart with the input the original had at
// each of its waits, as comparePort gives it, and returns what it sees at
// each wait.
func runAsOriginal(t *testing.T, o original, cart *cartridge.Cartridge) []seen {
	t.Helper()
	want := o.snaps
	var controllers [2]input.Controller
	var out []seen
	waits, sinceWait := 0, 0
	var r *Runner
	controllers[0] = o.input(0)
	r = Start(cart, psg.NewPSG(), &controllers)
	r.AfterWait = func() {
		if waits >= len(want) {
			return
		}
		out = append(out, see(r.Game))
		controllers[0] = want[waits].input
		sinceWait = 0
		waits++
	}
	r.At = func(c Checkpoint) {
		for _, p := range o.pokes {
			if int(p.PC) == checkpointAddrs[c] {
				pokePort(r.Game, int(p.Addr), p.Value)
			}
		}
	}
	for waits < len(want) {
		sinceWait++
		if waits > 0 {
			controllers[0] = o.input(want[waits-1].frame + sinceWait)
		}
		if err := r.Frame(); err != nil {
			t.Fatalf("after %d of %d waits: %v", waits, len(want), err)
		}
	}
	return out
}

// diffSeen says how got differs from want, or "" if they're the same.
func diffSeen(got, want seen) string {
	var d []string
	if got.x != want.x || got.y != want.y {
		d = append(d, fmt.Sprintf("player at %d, %d, want %d, %d", got.x, got.y, want.x, want.y))
	}
	if got.score != want.score || got.lives != want.lives || got.bombs != want.bombs || got.level != want.level {
		d = append(d, fmt.Sprintf("score %d lives %d bombs %d level %d, want %d %d %d %d",
			got.score, got.lives, got.bombs, got.level, want.score, want.lives, want.bombs, want.level))
	}
	for i := range got.names {
		if got.names[i] != want.names[i] {
			d = append(d, fmt.Sprintf("tile at row %d, column %d is $%02X, want $%02X", i/32, i%32, got.names[i], want.names[i]))
			break
		}
	}
	if !reflect.DeepEqual(got.sprites, want.sprites) {
		var extra, missing []screen.Sprite
		for _, s := range got.sprites {
			if !slices.Contains(want.sprites, s) {
				extra = append(extra, s)
			}
		}
		for _, s := range want.sprites {
			if !slices.Contains(got.sprites, s) {
				missing = append(missing, s)
			}
		}
		d = append(d, fmt.Sprintf("sprites: %d, want %d; shown but shouldn't be %+v; not shown %+v",
			len(got.sprites), len(want.sprites), extra, missing))
	}
	return strings.Join(d, "; ")
}

// TestRemadeBehaviour: on a remade level whose hazards use no random
// numbers, the player sees the same as on the original's, with the
// original's input: where everything is, the score, lives and bombs, at
// every frame wait of the level. (Like the comparison tests, it needs
// the BIOS dump, to run the original for its input.)
func TestRemadeBehaviour(t *testing.T) {
	tests := []struct {
		session string
		level   int
		bombs   bool // the session takes bombs
	}{
		{"20261126-230226", 2, true}, // played through levels 1-4
		{"20261126-230226", 3, true},
		{"20261126-230226", 4, true},
		{"01-scripted-level04", 4, false},
		{"01-scripted-level06", 6, true},
		{"06-scripted-level06-bomb", 6, true},
		{"01-scripted-level07", 7, true},
		{"01-scripted-level09", 9, false},
		{"06-scripted-level09-bomb", 9, true},
		{"01-scripted-level08", 8, true},
		{"06-scripted-level08-bomb", 8, true},
		{"06-scripted-level08-letter-bonus", 8, true},
		{"01-scripted-level10", 10, false},
		{"06-scripted-level10-bomb", 10, true},
		{"01-scripted-level11", 11, false},
		{"06-scripted-level11-bomb", 11, true},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s/level%02d", tt.session, tt.level), func(t *testing.T) {
			s, err := script.Load("testdata/sessions/" + tt.session + ".txt")
			if err != nil {
				t.Fatal(err)
			}
			o := runOriginal(t, s.At, s.Pokes, s.End()+600, nil)
			want := runAsOriginal(t, o, nil)
			got := runAsOriginal(t, o, remadeAs(t, tt.level))
			played, taken := 0, 0
			for i, w := range want {
				if w.level != byte(tt.level) {
					continue
				}
				played++
				if i > 0 && w.bombs < want[i-1].bombs {
					taken++
				}
				if d := diffSeen(got[i], w); d != "" {
					t.Fatalf("wait %d: %s", i, d)
				}
			}
			if played < 600 || tt.bombs != (taken > 0) {
				t.Fatalf("%d waits on level %d, %d bombs taken", played, tt.level, taken)
			}
			t.Logf("%d waits of level %d the same, %d bombs taken", played, tt.level, taken)
		})
	}
}

// TestCartridgeEndingStartsClean: on a cartridge, the ending starts from
// its own start each time, not from what the last ending left, as the
// original's does: a second game's ending (after * during the first) is
// the same as the first's on its first frame.
func TestCartridgeEndingStartsClean(t *testing.T) {
	_, ending := remadeScenes(t)
	cart := &cartridge.Cartridge{Title: "QUICK", Levels: cartridge.Levels([]data.Level{quickLevel("A")}), Ending: ending}
	var in [2]input.Controller
	r := Start(cart, psg.NewPSG(), &in)
	t.Cleanup(r.Stop)
	frames(t, r, 100)
	r.GoToLevel(1)
	g := r.Game
	var starts []endingState // the ending's state on its first frame, each time
	inEnding := false
	for i := 0; len(starts) < 2; i++ {
		if i == 20000 {
			t.Fatalf("%d endings in 20000 frames, want 2", len(starts))
		}
		frames(t, r, 1)
		now := g.Screen.UseTextNames && g.Screen.Backdrop == endingBackdrop
		if now && !inEnding {
			starts = append(starts, *g.special.(*endingState))
			i = 0
		}
		inEnding = now
		// * for a few frames, a while into the first ending.
		in[0].Keys[input.KeyStar] = len(starts) == 1 && i >= 100 && i < 105
	}
	if starts[0] != starts[1] {
		t.Fatalf("the second ending started at %+v, the first at %+v", starts[1], starts[0])
	}
}

// TestSceneSlide: a slide step moves pictures down a line every so
// many frames, redrawn on its characters, the cells it leaves cleared;
// lower down it takes more characters than it was drawn on, and their
// colour group takes its colours.
func TestSceneSlide(t *testing.T) {
	// 64 by 8 pixels on a cell's edge, a line across and a line down
	// its right: 8 characters, 168-175; lower, 9, into group 176-183.
	title, err := scene.Parse([]byte(`[
		{"screen": {"mode": "text", "backdrop": 4}},
		{"text": {"row": 9, "col": 12, "chars": "AB"}},
		{"art": {"x": 96, "y": 56, "first": 168, "colour": 6, "pixels": ["` + strings.Repeat("#", 64) + `"` + strings.Repeat(`, "`+strings.Repeat(".", 63)+`#"`, 7) + `]}},
		{"art": {"x": 8, "y": 6, "first": 192, "colour": 6, "pixels": ["#"]}},
		{"slide": {"art": [168, 192], "lines": 3, "frames": 5}},
		{"wait": 1000}]`))
	if err != nil {
		t.Fatal(err)
	}
	cart := &cartridge.Cartridge{Title: "QUICK", Levels: cartridge.Levels([]data.Level{quickLevel("A")}), TitleScreen: title}
	var in [2]input.Controller
	r := Start(cart, psg.NewPSG(), &in)
	t.Cleanup(r.Stop)
	s := &r.Game.Screen
	pix := make([]byte, screen.Width*screen.Height*4)
	red, backdrop := screen.Palette[6], screen.Palette[4]
	colour := func(x, y int) color.RGBA {
		i := (y*screen.Width + x) * 4
		return color.RGBA{pix[i], pix[i+1], pix[i+2], pix[i+3]}
	}
	top := func() int { // the picture's top line, at x 96
		s.Render(pix)
		for y := range screen.Height {
			if colour(96, y) == red {
				return y
			}
		}
		return -1
	}
	frames(t, r, 1)
	var moved []int // the frames the picture moved on
	y := top()
	if y != 56 {
		t.Fatalf("drawn at line %d, want 56", y)
	}
	for f := 2; f < 40; f++ {
		frames(t, r, 1)
		if now := top(); now != y {
			if now != y+1 {
				t.Fatalf("frame %d: from line %d to %d, want a line down", f, y, now)
			}
			y = now
			moved = append(moved, f)
		}
	}
	if len(moved) != 3 || moved[1]-moved[0] != 5 || moved[2]-moved[1] != 5 {
		t.Fatalf("moved on frames %v: want 3 lines, 5 frames apart", moved)
	}
	s.Render(pix)
	for _, p := range []struct {
		x, y int
		want color.RGBA
	}{
		{96, 59, red}, {159, 59, red}, {159, 66, red}, // the picture, 3 lines down, into the row of cells below
		{96, 56, backdrop}, {159, 58, backdrop}, // where it was
		{160, 59, backdrop}, {95, 59, backdrop}, {159, 67, backdrop},
		{96, 60, backdrop}, {158, 64, backdrop}, // the rest of its cells
	} {
		if got := colour(p.x, p.y); got != p.want {
			t.Errorf("pixel %d, %d: %v, want %v", p.x, p.y, got, p.want)
		}
	}
	names := s.Names()
	if names[7*32+12] != 168 || names[7*32+19] != 175 || names[8*32+19] != 176 || names[8*32+12] != 0 {
		t.Errorf("names: row 7 % X, row 8 % X", names[7*32+12:7*32+20], names[8*32+12:8*32+20])
	}
	if names[0*32+1] != 0 || names[1*32+1] != 192 || colour(8, 9) != red || colour(8, 6) != backdrop {
		t.Errorf("a picture slid out of its cell: names % X, % X, pixel 8, 9 %v, 8, 6 %v", names[1], names[32+1], colour(8, 9), colour(8, 6))
	}
	if names[9*32+12] != 'A' || names[9*32+13] != 'B' {
		t.Errorf("the text below the picture is gone: % X", names[9*32+12:9*32+14])
	}
	if groups := r.Game.charColours(); groups[176/8] != groups[168/8] || groups[168/8] != 0x60 {
		t.Errorf("colour groups 168, 176: %02X %02X, want 60 60", groups[168/8], groups[176/8])
	}
}

// TestSceneMarquee: a marquee step scrolls its text in from the right
// of its row on characters of its own, a pixel every so many frames,
// the animations going on; when its last character has come in, the
// scene goes on, the text left where it is.
func TestSceneMarquee(t *testing.T) {
	title, err := scene.Parse([]byte(`[
		{"screen": {"mode": "text", "backdrop": 4}},
		{"text": {"row": 23, "col": 4, "chars": "BY SOMEONE"}},
		{"fires": [{"x": 27, "y": 69}, {"x": 219, "y": 69}]},
		{"marquee": {"row": 23, "first": 208, "colour": 11, "frames": 2, "text": "HI"}},
		{"wait": 1000}]`))
	if err != nil {
		t.Fatal(err)
	}
	cart := &cartridge.Cartridge{Title: "QUICK", Levels: cartridge.Levels([]data.Level{quickLevel("A")}), TitleScreen: title}
	var in [2]input.Controller
	r := Start(cart, psg.NewPSG(), &in)
	t.Cleanup(r.Stop)
	s := &r.Game.Screen
	pix := make([]byte, screen.Width*screen.Height*4)
	yellow := screen.Palette[11]
	right := func() int { // the leftmost yellow pixel on the row, or -1
		s.Render(pix)
		for x := range screen.Width {
			for y := 23 * 8; y < 24*8; y++ {
				i := (y*screen.Width + x) * 4
				if (color.RGBA{pix[i], pix[i+1], pix[i+2], pix[i+3]}) == yellow {
					return x
				}
			}
		}
		return -1
	}
	frames(t, r, 1)
	names := s.Names()
	for c := range 32 {
		if names[23*32+c] != byte(208+c) {
			t.Fatalf("row 23: % X, want characters 208-239", names[23*32:])
		}
	}
	if groups := r.Game.charColours(); !bytes.Equal(groups[26:30], []byte{0xB0, 0xB0, 0xB0, 0xB0}) {
		t.Errorf("colour groups 208-239: % X, want B0", groups[26:30])
	}
	cells := func() []byte { return slices.Clone(s.Patterns[0][208*8 : 240*8]) }
	fire := r.Game.SpriteAttrs[l2Fire]
	fires := false  // the fires flickered meanwhile
	var moved []int // the frames the text moved on
	was := cells()
	for f := 2; f < 60; f++ {
		frames(t, r, 1)
		if now := cells(); !bytes.Equal(now, was) {
			moved = append(moved, f)
			was = now
		}
		fires = fires || r.Game.SpriteAttrs[l2Fire] != fire
	}
	// "HI", 16 pixels, 2 frames a pixel: the last move 30 frames after the first
	if len(moved) != 16 || moved[15]-moved[0] != 30 || moved[1]-moved[0] != 2 {
		t.Errorf("moved on frames %v, want 16 times, every 2", moved)
	}
	if !fires {
		t.Errorf("the fires didn't go on during the marquee")
	}
	if x := right(); x < 240 {
		t.Errorf("at the end the text starts at x %d, want in the last 2 cells, from 240", x)
	}
	if names[23*32+4] != 212 {
		t.Errorf("the row's text is still there: % X", names[23*32:])
	}
}

// TestScenePath: a path step's sprites go along their paths a tick
// every so many frames, with their own patterns, a sound at a place,
// the other animations going on; waiting, the step ends with the
// paths; at the scene's end the sprites and patterns are as they were.
func TestScenePath(t *testing.T) {
	full := `"` + strings.Repeat("#", 16) + `"`
	half := `"` + strings.Repeat("#", 8) + strings.Repeat(".", 8) + `"`
	title, err := scene.Parse([]byte(`[
		{"screen": {"mode": "text", "backdrop": 4}},
		{"fires": [{"x": 27, "y": 69}, {"x": 219, "y": 69}]},
		{"path": {"sprite": 4, "first": 224, "frames": 2, "wait": true,
			"patterns": [[` + strings.TrimSuffix(strings.Repeat(full+",", 16), ",") + `], [` + strings.TrimSuffix(strings.Repeat(half+",", 16), ",") + `]],
			"sprites": [
				[{"to": {"x": 40, "y": 50}, "colour": 6, "sound": "title"}, {"dx": 2, "steps": 10, "frames": [0, 1]}],
				[{"to": {"x": 100, "y": 60}, "colour": 11}, {"dy": 1, "steps": 4, "frames": [1]}]]}},
		{"wait": 100}]`))
	if err != nil {
		t.Fatal(err)
	}
	cart := &cartridge.Cartridge{Title: "QUICK", Levels: cartridge.Levels([]data.Level{quickLevel("A")}), TitleScreen: title}
	var in [2]input.Controller
	r := Start(cart, psg.NewPSG(), &in)
	t.Cleanup(r.Stop)
	g := r.Game
	frames(t, r, 1)
	fire := g.SpriteAttrs[l2Fire]
	fires, sound := false, false
	var moved []int // the frames sprite 4 moved on
	x := -1
	for f := 2; f < 40; f++ {
		frames(t, r, 1)
		fires = fires || g.SpriteAttrs[l2Fire] != fire
		sound = sound || g.Sound.Playing()
		shown := map[byte]screen.Sprite{}
		for _, s := range g.Screen.Sprites {
			if s.Y == screen.SpriteListEnd {
				break
			}
			shown[s.Pattern] = s
		}
		s4 := g.SpriteAttrs[4]
		if s4.Colour != 6 {
			continue // not placed yet
		}
		if _, ok := shown[s4.Pattern]; !ok {
			t.Fatalf("frame %d: sprite 4 (%+v) isn't in the display list", f, s4)
		}
		if int(s4.X) != x {
			moved = append(moved, f)
			x = int(s4.X)
		}
	}
	if len(moved) != 11 || moved[2]-moved[1] != 2 || moved[10]-moved[1] != 18 {
		t.Errorf("sprite 4 placed and moved on frames %v, want placed, then 10 moves every 2 frames", moved)
	}
	if x != 60 {
		t.Errorf("sprite 4 ends at x %d, want 60", x)
	}
	if s5 := g.SpriteAttrs[5]; s5.X != 100 || s5.Y != 64 || s5.Colour != 11 || s5.Pattern != 228 {
		t.Errorf("sprite 5 ends %+v, want at 100, 64 in colour 11, pattern 228", s5)
	}
	if got := g.Screen.SpritePatterns[228*8 : 228*8+32]; got[0] != 0xFF || got[16] != 0 {
		t.Errorf("pattern 228 isn't the second's (left half set): % X", got)
	}
	if !fires || !sound {
		t.Errorf("fires flickered %v, the place's sound played %v: want both", fires, sound)
	}
	// At the scene's end, the same as without the path: the path's
	// wait (25 frames) as a wait instead.
	frames(t, r, 120)
	plain, err := scene.Parse([]byte(`[
		{"screen": {"mode": "text", "backdrop": 4}},
		{"fires": [{"x": 27, "y": 69}, {"x": 219, "y": 69}]},
		{"wait": 125}]`))
	if err != nil {
		t.Fatal(err)
	}
	r2 := Start(&cartridge.Cartridge{Title: "QUICK", Levels: cart.Levels, TitleScreen: plain}, psg.NewPSG(), &in)
	t.Cleanup(r2.Stop)
	frames(t, r2, 159)
	g2 := r2.Game
	if g.Screen.SpritePatterns != g2.Screen.SpritePatterns || *g.Screen.Names() != *g2.Screen.Names() {
		t.Error("after the scene, the screen isn't as after the scene without the path")
	}
	if g.SpriteAttrs != g2.SpriteAttrs {
		t.Errorf("after the scene, the sprites are\n%+v\nnot as without the path\n%+v", g.SpriteAttrs, g2.SpriteAttrs)
	}
}

// demoScene is a scene with a level-like screen drawn by draw steps (a
// floor, a ladder up to a girder, level 1's middle) and a demo on it,
// then steps after it.
func demoScene(t *testing.T, demo, after string) *Runner {
	t.Helper()
	title, err := scene.Parse([]byte(`[
		{"screen": {"mode": "tiles", "backdrop": 1}},
		{"draw": [{"row": 21, "col": 0, "tiles": "################################"},
			{"row": 9, "col": 8, "tiles": "======={}======="},
			{"row": 10, "col": 15, "down": true, "tiles": "[[[[[[[[[[["},
			{"row": 10, "col": 16, "down": true, "tiles": "]]]]]]]]]]]"}]},
		{"demo": ` + demo + `}` + after + `]`))
	if err != nil {
		t.Fatal(err)
	}
	cart := &cartridge.Cartridge{Title: "QUICK", Levels: cartridge.Levels([]data.Level{quickLevel("A")}), TitleScreen: title}
	var in [2]input.Controller
	r := Start(cart, psg.NewPSG(), &in)
	t.Cleanup(r.Stop)
	return r
}

// TestSceneDemo: a demo moves the player by the game's own movement
// on what draw steps drew, the joystick held as its input says: right
// until at the ladder, a move every tick (2 frames), up it until on
// the girder, then right for 10 ticks. Then the joystick is let go and
// the player stays, shown, to the scene's end, after which the
// joystick and the playfield are the game's again.
func TestSceneDemo(t *testing.T) {
	r := demoScene(t, `{"from": {"x": 63, "y": 157}, "speed": 2, "ladders": [123], "wait": true,
		"input": [{"stick": "right", "until": {"x": 123}}, {"stick": "up", "until": {"y": 61}}, {"stick": "right", "ticks": 10}]}`, `, {"wait": 50}`)
	g := r.Game
	type pos struct{ x, y byte }
	var path []pos  // where the player has been, in order
	var moved []int // the frames they moved on
	for f := range 220 {
		frames(t, r, 1)
		p := pos{g.Jumpman.X, g.Jumpman.Y}
		if len(path) == 0 || path[len(path)-1] != p {
			path = append(path, p)
			moved = append(moved, f)
		}
		if f == 200 {
			shown := false
			for _, s := range g.Screen.Sprites {
				shown = shown || s.X == 143 && s.Y == 61
			}
			if !shown {
				t.Error("the player isn't shown after the demo's input has ended")
			}
		}
	}
	want := []pos{{123, 157}, {123, 61}, {143, 61}}
	for _, p := range path {
		if len(want) > 0 && p == want[0] {
			want = want[1:]
		}
	}
	if len(want) > 0 || path[len(path)-1] != (pos{143, 61}) {
		t.Errorf("the player went %v: want by 123,157 and 123,61 to stay at 143,61", path)
	}
	for i := 2; i < len(moved); i++ {
		if moved[i]-moved[i-1] != 2 {
			t.Fatalf("the player moved on frames %v: want a move every 2 frames", moved)
		}
	}
	frames(t, r, 100)
	if g.forced != nil {
		t.Error("the joystick is still held after the scene")
	}
}

// TestSceneDemoFall: a demo's jump and fall are the game's: the player
// jumps right off the girder's end, walks back left off its other end,
// falls, and the fall reaching the bottom ends the input, so that the
// step waiting on it ends.
func TestSceneDemoFall(t *testing.T) {
	r := demoScene(t, `{"from": {"x": 131, "y": 61}, "speed": 2, "wait": true,
		"input": [{"stick": "right", "fire": true, "ticks": 1}, {"stick": "left", "until": {"x": 0}}]}`, `, {"wait": 1000}`)
	g := r.Game
	jumped, fell := false, false
	for range 300 {
		frames(t, r, 1)
		jumped = jumped || g.Jumpman.Y < 61
		fell = fell || g.Jumpman.Fall.Falling
	}
	if !jumped || !fell {
		t.Fatalf("jumped %v, fell %v: want both", jumped, fell)
	}
	if g.Jumpman.Y != bottomY || g.forced == nil || *g.forced != (forcedStick{}) {
		t.Errorf("player at Y %d, joystick %v: want at the bottom, %d, the joystick let go", g.Jumpman.Y, g.forced, bottomY)
	}
}

// TestSceneCycle: a cycle steps its groups' colour through its colours
// every so many frames, round and round; a later cycle on its groups
// takes them over.
func TestSceneCycle(t *testing.T) {
	title, err := scene.Parse([]byte(`[
		{"screen": {"mode": "text", "backdrop": 4}},
		{"cycle": {"first": 168, "count": 16, "colours": [6, 0, 15], "background": 1, "frames": 4}},
		{"wait": 20},
		{"cycle": {"first": 176, "count": 8, "colours": [3], "frames": 1}},
		{"wait": 20}]`))
	if err != nil {
		t.Fatal(err)
	}
	cart := &cartridge.Cartridge{Title: "QUICK", Levels: cartridge.Levels([]data.Level{quickLevel("A")}), TitleScreen: title}
	var in [2]input.Controller
	r := Start(cart, psg.NewPSG(), &in)
	t.Cleanup(r.Stop)
	g := r.Game
	var seen []byte
	for range 19 {
		frames(t, r, 1)
		if c := g.charColours()[168/8]; len(seen) == 0 || seen[len(seen)-1] != c {
			seen = append(seen, c)
		}
	}
	if !slices.Equal(seen, []byte{0x61, 0x01, 0xF1, 0x61, 0x01}) {
		t.Errorf("group 21's colours went % X: want 61 01 F1 61 01, a colour every 4 frames", seen)
	}
	frames(t, r, 10)
	if got := g.charColours()[176/8 : 176/8+1]; got[0] != 0x30 {
		t.Errorf("group 22 is %02X after the second cycle took it: want 30", got[0])
	}
}

// keyScene starts a cartridge whose title is steps after a text screen
// with "TITLE" on it, controller 1 as held, the controllers the test's
// to press.
func keyScene(t *testing.T, held input.Controller, steps string) (*Runner, *[2]input.Controller) {
	t.Helper()
	title, err := scene.Parse([]byte(`[{"screen": {"mode": "text", "backdrop": 4}},
		{"text": {"row": 0, "col": 0, "chars": "TITLE"}}, ` + steps + `]`))
	if err != nil {
		t.Fatal(err)
	}
	cart := &cartridge.Cartridge{Title: "QUICK", Levels: cartridge.Levels([]data.Level{quickLevel("A")}), TitleScreen: title}
	in := &[2]input.Controller{held}
	r := Start(cart, psg.NewPSG(), in)
	t.Cleanup(r.Stop)
	return r, in
}

// onScreen is whether the screen shows text.
func onScreen(r *Runner, text string) bool {
	return strings.Contains(string(r.Game.Screen.Names()[:]), text)
}

// TestSceneKey: a key step holds the title until a press, which ends
// it for the menu; a button held from before isn't a press until it's
// let go, and the joystick and * aren't presses.
func TestSceneKey(t *testing.T) {
	r, in := keyScene(t, input.Controller{FireLeft: true}, `{"key": {}}, {"text": {"row": 1, "col": 0, "chars": "AFTER"}}, {"wait": 1000}`) // held from the cartridge menu
	frames(t, r, 30)
	in[0].Right = true
	frames(t, r, 30)
	in[0].FireLeft, in[0].Right = false, false
	frames(t, r, 300)
	if !onScreen(r, "TITLE") || onScreen(r, "AFTER") || onScreen(r, data.PlayersText) {
		t.Fatalf("the title has gone on without a press: title %v, after %v, menu %v", onScreen(r, "TITLE"), onScreen(r, "AFTER"), onScreen(r, data.PlayersText))
	}
	for _, press := range []func(c *input.Controller, down bool){
		func(c *input.Controller, down bool) { c.FireRight = down },
		func(c *input.Controller, down bool) { c.Keys[0] = down },
	} {
		r, in := keyScene(t, input.Controller{}, `{"key": {}}, {"text": {"row": 1, "col": 0, "chars": "AFTER"}}, {"wait": 1000}`)
		frames(t, r, 10)
		press(&in[1], true)
		frames(t, r, 2)
		press(&in[1], false)
		frames(t, r, 2)
		if onScreen(r, "AFTER") || !onScreen(r, data.PlayersText) {
			t.Error("a press on controller 2 hasn't ended the title for the menu")
		}
	}
}

// TestSceneKeyTicks: a key step with ticks goes on to the next step
// when they run out; a press ends the scene.
func TestSceneKeyTicks(t *testing.T) {
	r, in := keyScene(t, input.Controller{}, `{"key": {"ticks": 20}}, {"text": {"row": 1, "col": 0, "chars": "AFTER"}}, {"key": {"ticks": 20}}, {"text": {"row": 2, "col": 0, "chars": "LAST"}}, {"wait": 1000}`)
	frames(t, r, 19)
	if onScreen(r, "AFTER") {
		t.Fatal("the key step ended before its 20 ticks")
	}
	frames(t, r, 3)
	if !onScreen(r, "AFTER") {
		t.Fatal("the key step hasn't ended after its 20 ticks")
	}
	in[0].FireLeft = true
	frames(t, r, 3)
	if onScreen(r, "LAST") || !onScreen(r, data.PlayersText) {
		t.Error("a press in the second key step hasn't ended the title for the menu")
	}
}

// TestSceneSkip: before a skip step a press does nothing; after it, a
// press ends the scene in any step that takes frames (a wait, a walk),
// and the scene's sprites go.
func TestSceneSkip(t *testing.T) {
	for _, step := range []string{`{"wait": 1000}`, `{"walk": {"x": 10, "y": 85, "steps": 200}}`} {
		r, in := keyScene(t, input.Controller{}, `{"wait": 20}, {"skip": true}, `+step+`, {"text": {"row": 1, "col": 0, "chars": "AFTER"}}, {"wait": 1000}`)
		frames(t, r, 5)
		in[0].Keys[5] = true
		frames(t, r, 25)
		if onScreen(r, data.PlayersText) {
			t.Fatalf("%s: a press before the skip step ended the title", step)
		}
		in[0].Keys[5] = false
		frames(t, r, 20)
		in[0].Keys[5] = true
		frames(t, r, 5)
		if onScreen(r, "AFTER") || !onScreen(r, data.PlayersText) {
			t.Errorf("%s: a press after the skip step hasn't ended the title for the menu", step)
		}
	}
}
