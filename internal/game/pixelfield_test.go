package game

import (
	"encoding/json"
	"fmt"
	"jumpman/internal/data"
	"jumpman/internal/pixel"
	"slices"
	"strconv"
	"strings"
	"testing"

	"jumpman/internal/cartridge"
	"jumpman/internal/hazard"
	"jumpman/internal/input"
	"jumpman/internal/rand"
	"jumpman/internal/screen"
)

// untilAppeared runs r until the player has started appearing, and 44
// frames on: where 300 frames from a level play's start leave it with
// JMJ's level-start tune (JM's is longer, and the player appears after
// it).
func untilAppeared(t *testing.T, r *Runner) {
	t.Helper()
	appeared := false
	r.At = func(c Checkpoint) { appeared = appeared || c == PlayerAppears }
	for i := 0; !appeared; i++ {
		if i == 2000 {
			t.Fatal("the player hasn't appeared after 2000 frames")
		}
		frames(t, r, 1)
	}
	r.At = nil
	frames(t, r, 44)
}

// route plays steps on r's level with in, as a player would, running
// each frame with frame (by default, just r's): L19, R123,
// U45, D157 hold a direction until X or Y gets there; ju, jl, jr jump
// (held until Y changes); wN waits N frames; flN and frN hold fire and a
// side for N. Each step then lets 12
// frames pass (70 after a jump). It returns a line per step, X, Y and
// the bombs left after it, and stops at a death, a fall or a step that
// doesn't get there.
func route(t *testing.T, r *Runner, in *[2]input.Controller, steps string, frame func()) []string {
	t.Helper()
	if frame == nil {
		frame = func() { frames(t, r, 1) }
	}
	g := r.Game
	lives := g.Players.Cur().Lives
	var out []string
	for _, s := range strings.Fields(steps) {
		in[0] = input.Controller{}
		c := &in[0]
		n, _ := strconv.Atoi(s[1:])
		y0 := g.Jumpman.Y
		done := func() bool { return false }
		max := 600
		switch s[0] {
		case 'L':
			c.Left, done = true, func() bool { return int(g.Jumpman.X) <= n }
		case 'R':
			c.Right, done = true, func() bool { return int(g.Jumpman.X) >= n }
		case 'U':
			c.Up, done = true, func() bool { return g.Jumpman.signedY() <= n }
		case 'D':
			c.Down, done = true, func() bool { return g.Jumpman.signedY() >= n }
		case 'w':
			max = n
		case 'f':
			max, _ = strconv.Atoi(s[2:])
			c.FireLeft, c.Left, c.Right = true, s[1] == 'l', s[1] == 'r'
		case 'j':
			c.FireLeft = true
			c.Up, c.Left, c.Right = s[1] == 'u', s[1] == 'l', s[1] == 'r'
			done = func() bool { return g.Jumpman.Y != y0 }
		}
		i := 0
		for ; i < max && !done() && g.Players.Cur().Lives == lives && r.Outcome() == Playing; i++ {
			frame()
		}
		in[0] = input.Controller{}
		settle := 12
		if s[0] == 'j' {
			settle = 70
		}
		for k := 0; k < settle && r.Outcome() == Playing; k++ {
			frame()
		}
		line := fmt.Sprintf("%s X=%d Y=%d bombs=%d", s, g.Jumpman.X, g.Jumpman.signedY(), g.BombsLeft)
		out = append(out, line)
		switch {
		case g.Players.Cur().Lives != lives:
			return append(out, "died")
		case g.Jumpman.Fall.Falling:
			return append(out, "falling")
		case i == 600:
			return append(out, "stuck")
		case r.Outcome() != Playing:
			return append(out, "over")
		}
	}
	return out
}

// pixelTest is the hand-written test cartridge drawn in pixels.
func pixelTest(t *testing.T) *cartridge.Cartridge {
	t.Helper()
	c, err := cartridge.Load("../cartridge/testdata/pixel-test.json")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// tilesAsPixels is level l's tile map drawn in pixels: each tile a shape
// of its pixels in its colours, stamped in its cell, and the bombs as the
// bomb tile. Events become stamps of their tiles too.
func tilesAsPixels(l data.Level) *pixel.Level {
	shapes := map[byte]*pixel.Shape{}
	shape := func(tile byte) *pixel.Shape {
		if sh, ok := shapes[tile]; ok {
			return sh
		}
		sh := &pixel.Shape{Name: fmt.Sprint(tile)}
		for r := range 8 {
			row := make([]byte, 8)
			if tile >= data.FirstTile {
				raw := data.TileRowAt(int(tile-data.FirstTile)*8 + r)
				for c := range 8 {
					if raw.Pattern&(0x80>>c) != 0 {
						row[c] = raw.Colour >> 4
					} else {
						row[c] = raw.Colour & 0x0F
					}
				}
			}
			sh.Rows = append(sh.Rows, row)
		}
		shapes[tile] = sh
		return sh
	}
	at := func(row, col int, ch byte) pixel.Stamp {
		return pixel.Stamp{Shape: shape(data.MapTile(ch)), X: col * 8, Y: row * 8, Count: 1}
	}
	p := &pixel.Level{Bomb: shape(bombTile)}
	for r, row := range l.Map {
		for c := range len(row) {
			p.Draw = append(p.Draw, at(r, c, row[c]))
		}
	}
	for _, b := range l.Bombs {
		pb := pixel.Bomb{X: b.Col * 8, Y: b.Row * 8}
		for _, s := range b.Event {
			for i := range len(s.Tiles) {
				r, c := s.Row, s.Col+i
				if s.Down {
					r, c = s.Row+i, s.Col
				}
				pb.Event = append(pb.Event, at(r, c, s.Tiles[i]))
			}
		}
		p.Bombs = append(p.Bombs, pb)
	}
	return p
}

// TestPixelLevel: the hand-written pixel level plays: the player walks,
// climbs its ladder, rides its wavy line down, takes every bomb (one by
// jumping) and their events change the pixels: a ledge drawn, the
// platform's end erased, which is then fatal to walk off.
func TestPixelLevel(t *testing.T) {
	tests := []struct {
		name, steps string
		want        string // the last line of the route
		check       func(t *testing.T, g *Game)
	}{
		{"all bombs", "L11 R123 U103 L77 R157 L123 D159 R215 ju", "over", func(t *testing.T, g *Game) {
			if g.BombsLeft != 0 {
				t.Errorf("%d bombs left", g.BombsLeft)
			}
			f := g.field.(*pixelField)
			if f.at(16, 140) != 2 {
				t.Error("the first bomb's ledge isn't drawn")
			}
			if f.at(176, 114) != 0 || f.at(191, 114) != 0 || f.at(175, 114) != 2 {
				t.Error("the third bomb didn't erase the platform's end, and only that")
			}
			if g.Screen.Pixels != f.pix {
				t.Error("the screen doesn't show the playfield's pixels")
			}
		}},
		{"wavy line", "R123 U103 L63 w80 R123", "R123 X=123 Y=159 bombs=3", nil},
		{"erased end", "R123 U103 L77 R185", "died", nil},
		{"platform's end", "R123 U103 R183", "R183 X=183 Y=103 bombs=3", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var in [2]input.Controller
			r := startLevel(t, pixelTest(t), &in, LevelPlay{Level: 1, Speed: 3, Lives: 4})
			frames(t, r, 300)
			if _, ok := r.Game.field.(*pixelField); !ok {
				t.Fatalf("the playfield is a %T", r.Game.field)
			}
			lines := route(t, r, &in, tt.steps, nil)
			if got := lines[len(lines)-1]; got != tt.want {
				t.Fatalf("the route ends %q, want %q:\n%s", got, tt.want, strings.Join(lines, "\n"))
			}
			if tt.check != nil {
				tt.check(t, r.Game)
			}
		})
	}
}

// TestPixelHiddenBomb: a hidden bomb can't be taken before the bomb
// whose event draws it (the test level's 4th, drawn by the 1st here):
// the player walks through its place; after, it's taken there, and the
// level ends with every bomb.
func TestPixelHiddenBomb(t *testing.T) {
	tests := []struct{ name, steps, want string }{
		{"before", "R123 U103 L77 R157", "R157 X=157 Y=103 bombs=3"},
		{"after", "L11 R123 U103 L77 R157", "R157 X=157 Y=103 bombs=1"},
		{"all bombs", "L11 R123 U103 L77 R157 L123 D159 R215 ju", "over"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := pixelTest(t)
			s := c.Levels[0].Shapes
			s.Bombs[3].Hidden = true
			s.Bombs[0].Event = append(s.Bombs[0].Event, pixel.Stamp{Shape: s.Bomb, X: s.Bombs[3].X, Y: s.Bombs[3].Y, Count: 1})
			var in [2]input.Controller
			r := startLevel(t, c, &in, LevelPlay{Level: 1, Speed: 3, Lives: 4})
			frames(t, r, 300)
			lines := route(t, r, &in, tt.steps, nil)
			if got := lines[len(lines)-1]; got != tt.want {
				t.Fatalf("the route ends %q, want %q:\n%s", got, tt.want, strings.Join(lines, "\n"))
			}
		})
	}
}

// TestPixelWideFeet: a hole 6 pixels wide at an even x in the floor
// (as level 9's falling girder pieces leave) is a fatal fall with the
// 4 pixels under the feet, and walked over with "wide_feet".
func TestPixelWideFeet(t *testing.T) {
	tests := []struct {
		wide bool
		want string
	}{
		{false, "died"},
		{true, "R101 X=101 Y=159 bombs=4"},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprint("wide ", tt.wide), func(t *testing.T) {
			c := pixelTest(t)
			s := c.Levels[0].Shapes
			s.WideFeet = tt.wide
			hole := &pixel.Shape{Name: "hole"}
			for range 6 {
				hole.Rows = append(hole.Rows, []byte{2, 2, 2, 2, 2, 2})
			}
			s.Draw = append(s.Draw, pixel.Stamp{Shape: hole, X: 60, Y: 170, Count: 1, Erase: true})
			var in [2]input.Controller
			r := startLevel(t, c, &in, LevelPlay{Level: 1, Speed: 3, Lives: 4})
			frames(t, r, 300)
			lines := route(t, r, &in, "R101", nil)
			if got := lines[len(lines)-1]; got != tt.want {
				t.Fatalf("the route ends %q, want %q:\n%s", got, tt.want, strings.Join(lines, "\n"))
			}
		})
	}
}

// TestPixelHazards: hazards play on a level drawn in pixels. A robot
// waiting on the test level's floor sets off when the first bomb is
// taken, and kills the player it walks into.
func TestPixelHazards(t *testing.T) {
	c := pixelTest(t)
	h, _, err := hazard.Parse([]byte(`{"kind": "robots", "robots": [{"x": 201, "y": 159, "groups": [[[-2, 0, 90]]]}]}`), c.Levels[0].HazardLevel())
	if err != nil {
		t.Fatal(err)
	}
	c.Levels[0].Hazards = []hazard.Config{h}
	c.Levels[0].Sprites = data.SpriteRange{First: cartridge.FirstHazardSprite, Count: 1}
	var in [2]input.Controller
	r := startLevel(t, c, &in, LevelPlay{Level: 1, Speed: 3, Lives: 4})
	frames(t, r, 300)
	robot := func() int { return int(r.Game.SpriteAttrs[cartridge.FirstHazardSprite].X) }
	if robot() != 201 {
		t.Fatalf("the robot is at X %d before any bomb, want 201", robot())
	}
	lines := route(t, r, &in, "L11 R41 w600", nil)
	if got := lines[len(lines)-1]; got != "died" {
		t.Errorf("the route ends %q, want the robot to kill the player:\n%s", got, strings.Join(lines, "\n"))
	}
	if robot() >= 201 {
		t.Errorf("the robot is at X %d: it didn't set off", robot())
	}
}

// TestFaithfulLevels: JM's levels converted from their draw scripts (the
// JM LEVELS FAITHFUL cartridge) can be finished: each route takes every
// bomb in one life (level 7's, the 12 JM's level ends on), level 2's
// around its robots. A fall with
// nothing below ends, and the bottom floor stops a climb down.
func TestFaithfulLevels(t *testing.T) {
	routes := []struct {
		level       int
		steps, want string
	}{
		{1, "L27 D159 L15 R111 jl R131 R135 jr R231 L219 U127 L159 R183 ju w60 ju R187 jr U47 R231 ju " +
			"L219 U7 R235 L211 jl L141 L139 jl L75 D39 R123 D79 L99 D111 L65 ju w60 ju L61 jl U47 L15 ju R27 U7 L11", "over"},
		{2, "R231 U127 L177 U95 R195 R231 U17 L209 ju L123 U1 L90 R157 w120 L123 D31 R153 D63 R200 w90 L140 " +
			"R231 D95 L177 D159 L160 R177 U95 R231 U63 L64 w30 L51 D95 L15 D159 R41 L15 U127 R50 w150 L15 U95 " +
			"R51 U63 L41 jl U19 R41 ju L15 D63 R19 jr D95 R77 jr", "over"},
		{3, "L27 U103 R97 L27 U71 R97 L27 U39 R97 L27 D71 L13 R27 D159 L13 R27 U133 jr jl L27 D159 " +
			"R219 U103 L151 R219 U71 L151 R219 U39 L151 R219 D71 R233 L219 D159 R233 L219 U133 jl", "over"},
		// Level 4: the floating bombs jumped for, the side girders and the
		// centre girders reached by jumping the gaps, the up-ropes caught
		// by jumping from the floor.
		{4, "U39 L97 jl L45 jl L11 R21 jr R63 U1 L13 R105 L63 D39 R67 jr R123 D79 jl L61 ju w30 L45 D119 " +
			"R107 ju w30 R105 D159 L45 ju w30 L13 ju w150 R21 jr R67 jr R149 jr R201 jr R235 L225 jl L183 U1 " +
			"R233 L141 R183 D39 L179 jl L123 D79 jr R185 ju w30 R201 D119 L139 ju w30 L141 D159 R201 ju w30 R233", "over"},
		// Level 5: the floating bombs over the pits by jumping over them,
		// (125,20) by jumping across the valley (straight up, the valley's
		// floor goes with the bomb and the fall is deadly, as in JM), the
		// wavy lines down from the top side girders.
		{5, "D119 L99 jl L33 D159 L19 ju R55 jr R161 jr R227 ju L213 U119 L195 jl jr R213 U87 L167 ju " +
			"R183 U15 R201 jr R237 w60 L227 L183 U15 L105 jr R183 D55 L173 jl L123 w10 L113 jl L63 U15 " +
			"L53 jl L11 w60 R21 R63 D87 R77 ju", "over"},
		// Level 6: no jumps (JM's trigger fires instead there): every
		// girder to its ends and every ladder, the one bomb last.
		{6, "R219 D39 R235 L123 L109 R123 D79 U39 D79 L9 R235 L27 D119 L9 R133 L27 D159 L9 R123 U119 " +
			"D159 R235", "over"},
		// Level 7: the 12 bombs JM's level ends on (LVL_BOMBS_LEFT,
		// bombs_needed) below the top, the inner y25 girders by jumping
		// from the outer ones, the floating bombs by jumping up from the
		// V's slopes; the top's 4 prizes left (TestFaithfulRungs takes
		// them).
		{7, "L11 R21 U71 L11 R21 U39 R31 jr R91 L65 jl L21 D71 R99 ju R147 ju L123 D127 L93 R157 L123 D159 " +
			"R225 U71 R237 L225 U39 L215 jl L159 R189 jr R225 D127 L207 R225 D159 R237 L21 U127 R45", "over"},
		// Level 8: the 16 bombs, the opening jump up taking the peak's
		// and its wavy line carrying the player down through the one
		// under the start; the y65 gaps jumped; the side up-ropes (drawn
		// by the floor ends' bombs) up to the y29 girders, their ladders
		// (drawn by the bombs floating there) to the top ones; back from
		// the top left by jumping to the roof and riding the wavy line.
		{8, "ju w60 L99 D151 L71 ju w40 R113 jr R179 ju w40 R213 R225 U119 R227 ju w40 D119 L193 jl ju w40 " +
			"L139 jl L83 jl D119 L21 ju w40 D159 R39 L21 U119 R51 U87 L33 ju w60 ju w40 L21 U7 R39 R45 jr " +
			"D9 R123 w120 R147 D119 R171 jr D119 L195 U87 R219 ju w60 L213 ju w40 R225 U7 L211", "over"},
		// Level 9: the 14 bombs, with its falling girder pieces: their
		// holes walked over ("wide_feet"); off the bombs whose pieces
		// fall onto the player at once (JM's (60,18) from X 91, (120,34)
		// from X 155: the jump before it is for that X, off the 3-pixel
		// grid); waiting for the bottom bombs' pieces to fall
		// past the ladders; down from the raised pieces that lift the
		// player onto a ladder; the one raised 4 lines on the y53
		// girder (by JM's bomb (152,18)), fatal to step off, jumped.
		{9, "U95 R65 L41 D95 L15 D127 R39 D159 R65 w150 R75 U127 R97 R105 U63 L57 L39 U31 L11 R91 L75 U1 " +
			"R171 D31 R174 jr L155 R237 L207 D63 L191 R207 D95 L185 R205 D95 jr L231 D127 L209 D159 L189 w150 L173 " +
			"U127 L155", "over"},
		// Level 10: the 14 bombs, its flames burning where it jumps. The floor's outer bombs
		// before the bumps drawn over them, the inner ones jumped until
		// then; the y48 girders by their ladders before the bombs across
		// cut them; the top gaps jumped once their bombs have narrowed
		// them; the middle girder's last, by the lower left slope, as
		// their pillars wall the centre ladder's foot in.
		{10, "D159 L111 jl L51 L27 U37 L15 ju w60 R45 jr R107 R147 L123 D159 R143 jr R201 R219 U37 R237 ju w60 " +
			"L209 jl L123 D159 R159 R187 jr D159 R219 U101 R237 L219 D159 L211 jl L93 L59 jl D159 L27 U101 L15 " +
			"R45 jr R87 jr R147", "over"},
		// Level 12: the 16 bombs, and the two corners without one.
		{12, "R150 L135 U-1 L102 R135 D31 R207 L183 U-1 R231 L183 D31 R231 D63 L183 D95 L159 R231 D127 L183 D159 " +
			"L15 R39 U127 L15 R63 U95 L45 L15 U63 R60 L39 U31 R54", "over"},
		{12, "L99 U31 L15 U-1 R18 L15 D31 R99 D63 R135 D95 R231 D159 L222", "L222 X=222 Y=159 bombs=14"},
		// Level 13: the 4 bombs, by the rope up and the rope down, and both
		// ends of the girder at the top of the ladders between them.
		{13, "U133 L108 U107 L96 w60 R108 U33 R123 U-1 L107 R123 R147 L123 D33 R138 D63 R153 w40 L138 D133 L123 D159 " +
			"R225 U-1 L207 R225 D159 L21 U-1 R39", "over"},
		{13, "U133 L108 U107 L96 w60 R108 U33 L93 R153", "R153 X=153 Y=31 bombs=4"},
		// Level 14: its one bomb, at the bottom left; and up the ropes at
		// both sides.
		{14, "L21 D39 R225 D79 L21 D119 R225 D159 L24", "over"},
		{14, "L21 D39 R225 D79 L21 D119 R225 D159 R237 w250 L225 L21 D39 L9 w100 R21", "R21 X=21 Y=-1 bombs=1"},
		// Level 15: its table's ten bombs; and over the gaps in both split
		// floors, along their middles.
		{15, "L21 R33 D39 L21 R33 D119 L21 ju R33 D159 R213 U119 R231 ju L213 U39 R231 L213 U-1 R231 L183", "over"},
		{15, "L33 D39 R63 jr R150 R159 jr R213 D119 L183 jl L87 jl L33", "L33 X=33 Y=119 bombs=9"},
		// Level 10's centre ladder, cut by two of the floor's bombs: past
		// either cut the player climbs, up and down; both stop them.
		{10, "D159 L85 R123 U69 D159", "D159 X=123 Y=159 bombs=13"},
		{10, "D159 R159 L123 U69 D159", "D159 X=123 Y=159 bombs=13"},
		{10, "D159 L85 R159 L123 U69", "stuck"},
		// Level 8's middle up-ropes carry the player to their ladders'
		// reach: Up climbs on to the y10 girder.
		{8, "ju w60 L101 jl w90 U9", "U9 X=75 Y=9 bombs=14"},
		// Level 7's (24,66) cuts the left ladder above the y69 girder.
		{7, "L21 U127 R45 L21 U71", "stuck"},
		// Level 5's arch is decor (JM's player can be hoisted onto it, a
		// dead end, where here Y would be below 0): a jump from the V's
		// slope goes through it, landing in the valley.
		{5, "D119 L99 jl L33 U87 R63 U15 R81 jr w60", "w60 X=121 Y=31 bombs=13"},
		// Level 3's wavy line carries the player from the top girder down
		// to the floor, where they walk off it.
		{3, "L27 U1 R43 jr R81 jr R125 w20 D159 w30 L99", "L99 X=97 Y=159 bombs=12"},
		// Off the floor's left end: the fall ends at the bottom, a life
		// lost (with an even Y, standing, it would wrap round forever). Left
		// is held until then: X never gets to -1.
		{1, "L27 D159 L-1", "died"},
		// Down at a ladder's foot on the bottom floor, the player stays
		// standing: the step never gets there. On a girder above, as on
		// the original's, they sink into it (6 lines here, 4 on tiles),
		// and walking lifts them out.
		{1, "L27 D159 D161", "stuck"},
		{1, "R147 U79 D117 R157", "R157 X=159 Y=111 bombs=12"},
		// A ladder crossing a girder is climbed down through it.
		{1, "R147 U79 L123 U47 D79", "D79 X=123 Y=79 bombs=12"},
	}
	c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	// Level 3's bombs fall, and level 4's blocks fly, at random: the
	// routes are their layouts', played without them (TestFaithfulBombs
	// and TestFaithfulBlocks play them). Level 5's are its layout's too,
	// without its vampires (TestFaithfulVampires), and level 6's without
	// its saucers (TestFaithfulSaucers), and level 12's without its robots
	// (TestFaithfulHunters), and level 13's without its hail
	// (TestFaithfulHail), and level 14's without its dragons
	// (TestFaithfulDragons), and level 15's without its bars
	// (TestFaithfulGates).
	for _, l := range []int{3, 4, 5, 6, 12, 13, 14, 15} {
		c.Levels[l-1].Hazards, c.Levels[l-1].Sprites = nil, data.SpriteRange{}
	}
	for i, tt := range routes {
		level, steps, want := tt.level, tt.steps, tt.want
		t.Run(fmt.Sprint(i+1, " level ", level, " ", strings.Fields(want)[0]), func(t *testing.T) {
			c.Levels[level-1].Bullets = 0
			var in [2]input.Controller
			r := startLevel(t, c, &in, LevelPlay{Level: byte(level), Speed: 3, Lives: 4})
			untilAppeared(t, r)
			lines := route(t, r, &in, steps, nil)
			if got := lines[len(lines)-1]; got != want || want == "over" && r.Outcome() != Completed ||
				want == "stuck" && r.Game.Players.Cur().Lives != 4 {
				t.Fatalf("the route ends %q, outcome %v, want %q:\n%s", got, r.Outcome(), want, strings.Join(lines, "\n"))
			}
		})
	}
}

// TestFaithfulHunters: level 12 can be finished in one life with its robots,
// which go by the player's quarter of the screen, not by chance: by the same
// route they're always at the same places. By another they catch the player,
// and stand still where they are until the next life, 303 frames later as
// in the original.
func TestFaithfulHunters(t *testing.T) {
	c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	play := func(steps string) (*Runner, []string) {
		var in [2]input.Controller
		r := startLevel(t, c, &in, LevelPlay{Level: 12, Speed: 3, Lives: 4})
		untilAppeared(t, r)
		return r, route(t, r, &in, steps, nil)
	}
	r, lines := play("R135 D95 R183 U63 R231 U31 L183 U-1 R231 L183 D31 L165 L135 D63 R153 L135 U31 U-1 L99 L63 D31 L39 D63 R57 " +
		"L39 L15 D95 R39 R63 D127 L39 L15 R39 D159 L15 R39 w20 w50 R63 R99 U127 D159 R135 R183 U127 R231")
	if last := lines[len(lines)-1]; last != "over" || r.Outcome() != Completed || r.Game.Players.Cur().Lives != 4 {
		t.Errorf("the route ends %q, outcome %v, lives %d:\n%s", last, r.Outcome(), r.Game.Players.Cur().Lives, strings.Join(lines, "\n"))
	}

	r, lines = play("R135 D95 w400 w400 w400 w400")
	if last := lines[len(lines)-1]; last != "died" && last != "falling" {
		t.Fatalf("standing at the start ends %q", last)
	}
	g := r.Game
	robots := func() []screen.Sprite {
		at := make([]screen.Sprite, 3)
		g.rules.(*cartridgeRules).hazards[0].Draw(at)
		return at
	}
	until := func(what string, done func() bool) (n int) {
		for ; !done(); n++ {
			if n > 1000 {
				t.Fatal("never:", what)
			}
			frames(t, r, 1)
		}
		return n
	}
	// The clock's frames are play's: they stand still from death to life.
	n := g.Clock.Frames
	playing := func() bool { was := n; n = g.Clock.Frames; return n != was }
	playing()
	until("the next life", playing)
	g.startFall()
	until("its death", func() bool { return g.Jumpman.Atari.Picture >= atariDead })
	was := robots()
	playing()
	frames(t, r, 1)
	if dead := until("the life after", playing); dead != 303 {
		t.Errorf("dead for %d frames, want 303", dead)
	}
	for i, s := range robots() {
		// The step the life can begin with is all.
		if dx, dy := int(s.X)-int(was[i].X), int(s.Y)-int(was[i].Y); max(dx, -dx) > 3 || max(dy, -dy) > 2 {
			t.Errorf("robot %d moved %d, %d while the player was dead", i+1, dx, dy)
		}
	}
}

// TestFaithfulHail: level 13 can be finished in one life with its hail on.
// The four stones start over the player and fall 2 lines every 4 frames, at
// speed 4; standing on the lowest girder gets the player killed by one, and while
// they're dead the stones stand still, all 303 frames of it.
func TestFaithfulHail(t *testing.T) {
	c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	var in [2]input.Controller
	start := func() *Runner {
		in = [2]input.Controller{}
		r := startLevel(t, c, &in, LevelPlay{Level: 13, Speed: 4, Lives: 4})
		untilAppeared(t, r)
		return r
	}
	r := start()
	lines := route(t, r, &in, "U133 w38 L108 U107 L96 w31 R108 U33 R123 U-1 L107 w33 R123 R147 L123 D33 w74 R138 D63 R153 w39 L138 "+
		"w143 D133 w85 L123 D159 R225 w148 U-1 L207 R225 D159 w12 L21 w83 U-1 R39", nil)
	if last := lines[len(lines)-1]; last != "over" || r.Outcome() != Completed || r.Game.Players.Cur().Lives != 4 {
		t.Errorf("the route ends %q, outcome %v, lives %d:\n%s", last, r.Outcome(), r.Game.Players.Cur().Lives, strings.Join(lines, "\n"))
	}

	r = start()
	g := r.Game
	stones := func() []screen.Sprite {
		at := make([]screen.Sprite, 4)
		g.rules.(*cartridgeRules).hazards[0].Draw(at)
		for i := range at {
			at[i].Colour = 0 // changes every frame
		}
		return at
	}
	first := stones()
	for n := 0; first[0].X == 0; n++ {
		if n > 10 {
			t.Fatal("no stones")
		}
		frames(t, r, 1)
		first = stones()
	}
	for i, s := range first {
		if s.X != g.Jumpman.X+3 || s != first[0] {
			t.Errorf("stone %d starts at X %d, Y %d with the player at X %d", i+1, s.X, s.Y, g.Jumpman.X)
		}
	}
	frames(t, r, 40)
	if s := stones()[0]; int8(s.Y-first[0].Y) != 20 {
		t.Errorf("40 frames on they've fallen %d lines, want 20", int8(s.Y-first[0].Y))
	}
	dead := func() bool { return g.Jumpman.Atari.Picture >= atariDead }
	if lines := route(t, r, &in, "U133 L108 w400 w400 w400 w400", nil); lines[len(lines)-1] != "falling" {
		t.Fatalf("standing on the ladder's girder ends %q", lines)
	}
	for n := 0; !dead(); n++ {
		if n > 500 {
			t.Fatal("the fall never ends")
		}
		frames(t, r, 1)
	}
	was := stones()
	for n := range 250 {
		frames(t, r, 1)
		if now := stones(); !slices.Equal(now, was) {
			t.Fatalf("%d frames into the death they moved from %v to %v", n+1, was, now)
		}
	}
	frames(t, r, 60)
	if g.Players.Cur().Lives != 3 || slices.Equal(stones(), was) {
		t.Errorf("in the next life, with %d lives: the stones at %v, still", g.Players.Cur().Lives, stones())
	}
}

// TestFaithfulGates: level 15 can be finished in one life with its bars on,
// the player fading out and back on the way; the bars at the guards catch a
// player in sight, and one out of sight gets through. The bars are drawn over
// the playfield, and behind it while the player is out of sight.
func TestFaithfulGates(t *testing.T) {
	c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	var in [2]input.Controller
	start := func() *Runner {
		in = [2]input.Controller{}
		r := startLevel(t, c, &in, LevelPlay{Level: 15, Speed: 4, Lives: 4})
		untilAppeared(t, r)
		return r
	}
	colours := func(r *Runner) [2]byte {
		return [2]byte{r.Game.SpriteAttrs[playerSprite1].Colour & 15, r.Game.SpriteAttrs[playerSprite2].Colour & 15}
	}
	own := c.Levels[14].PlayerColours

	// Ten of its fourteen bombs, two of the hazard's among them, past the bars
	// that swing (level15.py's FINISH, which finishes it in the original too).
	r := start()
	frames(t, r, 8)
	if o := r.Game.Screen.Overlay; o == nil || *o == (screen.Bitmap{}) || r.Game.Screen.OverlayBehind {
		t.Error("the bars aren't drawn over the playfield")
	}
	seen := map[[2]byte]bool{}
	watch := func() { frames(t, r, 1); seen[colours(r)] = true }
	lines := route(t, r, &in, "R231 L213 D39 R231 L213 D119 R231 ju L213 D159 L183 R213 U79", watch)
	if s := lines[len(lines)-1]; !strings.HasSuffix(s, "bombs=5") {
		t.Fatalf("the right side: %q", lines)
	}
	if !seen[own] || !seen[[2]byte{14, 14}] || !seen[[2]byte{1, 1}] || colours(r) != own {
		t.Errorf("the player's colours as they fade: %v, at last %v; want %v again", seen, colours(r), own)
	}
	hit := true
	for wait := 0; wait < 150 && hit; wait += 8 {
		r = start()
		route(t, r, &in, "R231 L213 D39 R231 L213 D119 R231 ju L213 D159 L183 R213 U79", nil)
		lines = route(t, r, &in, fmt.Sprintf("w%d L33 D119 L21 ju R33 D159 R69 L33 U39 L21 R33 R51 jr R117", wait), nil)
		hit = lines[len(lines)-1] != "over"
	}
	if p := r.Game.Players.Cur(); hit || r.Outcome() != Completed || p.Lives != 4 || p.Score != 8*100+2*500 {
		t.Errorf("it ends with %q, %v, %d lives, score %d; want 4 and 1800", lines, r.Outcome(), p.Lives, p.Score)
	}

	// Past the guards on the floor in sight: they shut on the player.
	r = start()
	if lines := route(t, r, &in, "L33 D159 R213", nil); lines[len(lines)-1] != "died" {
		t.Errorf("through the guards in sight: %q", lines)
	}
	// Out of sight, they don't; and a death shows the player again. (The
	// bomb by the ladder that would end it is jumped.)
	r = start()
	route(t, r, &in, "L33 D119 L21 ju R33 w80", nil)
	if got := colours(r); got != [2]byte{} {
		t.Errorf("faded, the player is in colours %v, want none", got)
	}
	if !r.Game.Screen.OverlayBehind {
		t.Error("faded, the bars are over the girders")
	}
	r.Game.startFall()
	frames(t, r, 2)
	if r.Game.Screen.OverlayBehind {
		t.Error("falling, the bars are behind the girders")
	}
	if got := colours(r); got != own {
		t.Errorf("falling, the player is in colours %v, want %v", got, own)
	}
}

// TestFaithfulDragons: level 14 can be finished in one life with its dragons
// on, with the sword; straight down one catches the player. Fire with a
// side throws and doesn't jump; with the stick up it jumps. Every fourth
// dragon hit takes a piece off the bumps, seen and touched, for the lives after too.
func TestFaithfulDragons(t *testing.T) {
	c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	var in [2]input.Controller
	start := func() *Runner {
		in = [2]input.Controller{}
		r := startLevel(t, c, &in, LevelPlay{Level: 14, Speed: 4, Lives: 4})
		untilAppeared(t, r)
		return r
	}
	// The sticks, each for so many frames, that finish it in the original too
	// (level14.py's FINISH), capitals with fire.
	const finish = "l72 L8 l80 L8 l88 L8 l16 d80 r64 R8 r96 R8 r88 R8 d80 L8 l96 L8 l48 d8 l16 L8 l72 r8 L8 l16 d64 R8 d16 r64 R8 " +
		"r96 R8 r72 d8 R8 r16 d80 l32 L8 l120 L8 l88 L8 l16"
	r := start()
	frames(t, r, 5) // the 4 frames any tick fits in: 4-7
	for _, s := range strings.Fields(finish) {
		n, _ := strconv.Atoi(s[1:])
		in[0] = input.Controller{Left: s[0]|32 == 'l', Right: s[0]|32 == 'r', Down: s[0] == 'd', FireLeft: s[0] < 'a'}
		for ; n > 0 && r.Outcome() == Playing; n-- {
			frames(t, r, 1)
		}
	}
	if p := r.Game.Players.Cur(); r.Outcome() != Completed || p.Lives != 4 || p.Score != 400 {
		t.Errorf("it ends with %v, %d lives, score %d; want 4 and the bomb's 100 and six dragons' 300", r.Outcome(), p.Lives, p.Score)
	}
	r = start()
	if lines := route(t, r, &in, "L21 D39 R225 D79 L21 D119 R225 D159 L24", nil); lines[len(lines)-1] != "died" {
		t.Errorf("straight there ends %q", lines)
	}

	r = start()
	g := r.Game
	swords := func() screen.Sprite {
		at := make([]screen.Sprite, 3)
		g.rules.(*cartridgeRules).hazards[0].Draw(at)
		return at[2]
	}
	in[0] = input.Controller{Left: true, FireLeft: true}
	x := g.Jumpman.X
	for range 60 {
		frames(t, r, 1)
		if g.Jumpman.Jump.Dir != 0 {
			t.Fatal("fire to a side jumps")
		}
	}
	if g.Jumpman.X >= x || swords().Colour != 5 {
		t.Errorf("fire to the left: from X %d to %d, the sword %+v", x, g.Jumpman.X, swords())
	}
	in[0] = input.Controller{}
	frames(t, r, 120)
	in[0] = input.Controller{Up: true, FireLeft: true}
	frames(t, r, 8)
	if g.Jumpman.Jump.Dir == 0 || swords().Y != hiddenY {
		t.Errorf("fire and up: jump %d, the sword %+v", g.Jumpman.Jump.Dir, swords())
	}

	// In a fall the sword goes at its pace, a step every 2 frames.
	r = start()
	g = r.Game
	frames(t, r, 20)
	g.startFall()
	in[0] = input.Controller{Left: true, FireLeft: true}
	frames(t, r, 12)
	thrown := swords()
	if frames(t, r, 10); int(thrown.X)-int(swords().X) != 5*9/2 && int(thrown.X)-int(swords().X) != 5*9/2+1 {
		t.Errorf("10 frames of a fall take the sword from X %d to %d", thrown.X, swords().X)
	}

	// The first bump's top moves down on it.
	r = start()
	p := r.Game.field.(*pixelField)
	drawn := func() (rows []int) {
		for y := 40; y < 48; y += 2 {
			n := 0
			for x := 188; x < 194; x++ {
				if p.pix[y][x] != 0 && p.touch[y][pixel.Clock(x)] != 0 {
					n++
				}
			}
			rows = append(rows, n)
		}
		return rows
	}
	was := drawn()
	world{r.Game}.LowerField(188, 42, 6, 6, 2)
	if now := drawn(); was[1] == 0 || now[1] != 0 || !slices.Equal(now[2:], was[1:3]) {
		t.Errorf("the bump's top was %v by rows, and is %v", was, now)
	}
	in[0] = input.Controller{}
	r.Game.startFall()
	life := r.Game.Players.Cur().Lives
	for r.Game.Players.Cur().Lives == life {
		frames(t, r, 1)
	}
	frames(t, r, 100)
	if now := drawn(); now[1] != 0 {
		t.Errorf("in the next life the bump is back: %v", now)
	}
}

// TestFieldJolt: as the player bounces in a fall the picture but its sprites
// is 2 lines higher for 2 frames, and so is the playfield for a hazard, at
// speed 1 for the second one only.
func TestFieldJolt(t *testing.T) {
	c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	c.Levels[12].Hazards, c.Levels[12].Sprites = nil, data.SpriteRange{}
	for speed, want := range map[byte]string{1: ".J", 4: "JJ"} {
		var in [2]input.Controller
		r := startLevel(t, c, &in, LevelPlay{Level: 13, Speed: speed, Lives: 4})
		untilAppeared(t, r)
		route(t, r, &in, "U133 L108 U107 L96", nil)
		g := r.Game
		w := world{g}
		// The highest line of the floor under them.
		y := g.Jumpman.signedY() + 8
		x := int(g.Jumpman.X)
		for !w.TouchesField([]string{"#"}, x, y) {
			y++
		}
		g.startFall()
		got, shown := "", ""
		for n := 0; g.Jumpman.Fall.Falling && n < 300; n++ {
			bounced := g.Jumpman.Atari.Jolt
			frames(t, r, 1)
			// With the sprites, which show what the frame before did.
			if up := g.Screen.Up; up != 0 != bounced {
				t.Errorf("speed %d: the picture is %d lines up, bounced %t", speed, up, bounced)
			}
			shown += fmt.Sprint(g.Screen.Up)
			switch {
			case w.TouchesField([]string{"#"}, x, y-2):
				got += "J"
			case got != "" || g.Jumpman.Atari.Jolt:
				got += "."
			}
		}
		if !strings.HasPrefix(strings.TrimLeft(shown, "0"), "220") {
			t.Errorf("speed %d: the picture is up by %s lines, want 2 for 2 frames", speed, shown)
		}
		if !strings.HasPrefix(got, want+".") {
			t.Errorf("speed %d: from the first bounce on the floor is up %q, want %q", speed, got, want+".")
		}
	}
}

// TestJumpRules: the cartridge's rules of movement, Jumpman's and Jumpman
// Junior's. A jump straight up on level 3's wavy line, or on its
// left ladder, ends lower than it started, or caught at its top; a jump off
// level 1's floor at either side never shows the player at the other.
func TestJumpRules(t *testing.T) {
	for _, jm := range []bool{false, true} {
		c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
		if err != nil {
			t.Fatal(err)
		}
		c.Rules = cartridge.Rules{EdgeFalls: jm, JumpUpPassesLadders: jm, JumpUpPassesRopes: jm}
		c.Levels[2].Hazards, c.Levels[2].Sprites = nil, data.SpriteRange{}
		c.Levels[0].Bullets, c.Levels[2].Bullets = 0, 0
		start := func(t *testing.T, level byte, in *[2]input.Controller, steps string) *Runner {
			r := startLevel(t, c, in, LevelPlay{Level: level, Speed: 3, Lives: 4})
			untilAppeared(t, r)
			lines := route(t, r, in, steps, nil)
			if len(lines) != len(strings.Fields(steps)) {
				t.Fatalf("the route to the jump ends early:\n%s", strings.Join(lines, "\n"))
			}
			return r
		}
		for _, tt := range []struct {
			name  string
			level byte
			steps string
		}{
			{"rope", 3, "L27 U1 R43 jr R81 jr R125 w20"},
			{"ladder", 3, "L27 D159 U137"},
		} {
			t.Run(fmt.Sprint(tt.name, " JM ", jm), func(t *testing.T) {
				var in [2]input.Controller
				r := start(t, tt.level, &in, tt.steps)
				j := &r.Game.Jumpman
				for i := 0; j.Jump.Dir == 0; i++ {
					if i > 20 {
						t.Fatal("no jump")
					}
					in[0] = input.Controller{Up: true, FireLeft: true}
					frames(t, r, 1)
				}
				in[0] = input.Controller{}
				y0 := int(j.Y) + 2 // before the jump's first step
				for i := 0; j.Jump.Dir != 0 && !j.Fall.Falling; i++ {
					if i > 300 {
						t.Fatal("the jump doesn't end")
					}
					frames(t, r, 1)
				}
				if dy := int(j.Y) - y0; j.Fall.Falling || jm && dy < 12 || !jm && dy > -8 {
					t.Errorf("the jump from Y %d ends at %d, falling %v", y0, j.Y, j.Fall.Falling)
				}
			})
		}
		for _, side := range []string{"L27 D159 L9 jl", "R219 D159 R231 jr"} {
			t.Run(fmt.Sprint(side, " JM ", jm), func(t *testing.T) {
				var in [2]input.Controller
				steps := strings.Fields(side)
				r := start(t, 1, &in, strings.Join(steps[:3], " "))
				g := r.Game
				left, crossed := g.Jumpman.X < 128, false
				lines := route(t, r, &in, steps[3]+" w300", func() {
					frames(t, r, 1)
					x := g.Jumpman.X
					if g.Players.Cur().Lives == 4 && x < offScreenX && (x < 128) != left {
						crossed = true
					}
				})
				if crossed == jm {
					t.Errorf("came in at the other side: %v", crossed)
				}
				if got := lines[len(lines)-1]; jm && got != "died" && got != "falling" {
					t.Errorf("the jump ends %q, want a fall", got)
				}
			})
		}
	}
}

// TestWideWalk: Rules.WideWalk's walk, against the original's as traced
// (game-recomp's docs/level-tiles/trace/walk.py compares the two at
// length), and Jumpman Junior's without it.
func TestWideWalk(t *testing.T) {
	// play puts the player at x, y on level, holds in and calls each after
	// every frame, until it returns false.
	play := func(t *testing.T, wide bool, level, x, y byte, in input.Controller, each func(j *Jumpman) bool) {
		t.Helper()
		c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
		if err != nil {
			t.Fatal(err)
		}
		c.Rules.WideWalk = wide
		c.Levels[level-1].Bullets = 0
		var pads [2]input.Controller
		r := startLevel(t, c, &pads, LevelPlay{Level: level, Speed: 3, Lives: 4})
		untilAppeared(t, r)
		j := &r.Game.Jumpman
		j.X, j.Y = x, y
		for dx := range 6 { // a piece of girder to stand on, where there's none
			r.Game.field.(*pixelField).pix[y+11][int(x)+2+dx] = 2
		}
		frames(t, r, 1) // what they touch there
		pads[0] = in
		for i := 0; each(j); i++ {
			if i == 600 {
				t.Fatal("nothing after 600 frames")
			}
			if j.Jump.Dir != 0 {
				pads[0] = input.Controller{} // one jump
			}
			frames(t, r, 1)
		}
	}

	// playWait puts the player at x, y on level, with a 6-pixel hole under
	// each of holes (a piece of level 11's girder off), waits, calls each
	// before every frame, to set the joystick, until it returns false, and
	// then end.
	playWait := func(t *testing.T, level, x, y byte, wait int, each func(j *Jumpman, pad *input.Controller) bool, end func(j *Jumpman), holes ...int) {
		t.Helper()
		c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
		if err != nil {
			t.Fatal(err)
		}
		c.Levels[level-1].Bullets = 0
		var pads [2]input.Controller
		r := startLevel(t, c, &pads, LevelPlay{Level: level, Speed: 3, Lives: 4})
		untilAppeared(t, r)
		for _, h := range holes {
			r.Game.field.(*pixelField).eraseShape("girder-2", h+2, int(y)+11)
		}
		j := &r.Game.Jumpman
		j.X, j.Y = x, y
		frames(t, r, 3+wait) // a tick, and wait
		for i := 0; each(j, &pads[0]); i++ {
			if i == 600 {
				t.Fatal("nothing after 600 frames")
			}
			frames(t, r, 1)
		}
		end(j)
	}

	t.Run("steps", func(t *testing.T) {
		// Level 1's bottom floor to its right end: the last X stood on,
		// and the one the fall starts from.
		for _, tt := range []struct {
			wide             bool
			step, last, fall int
		}{{true, 3, 243, 246}, {false, 2, 239, 239}} {
			x, last := 219, 0
			play(t, tt.wide, 1, 219, 159, input.Controller{Right: true}, func(j *Jumpman) bool {
				if d := int(j.X) - x; d != 0 && d != tt.step {
					t.Errorf("wide %v: a step of %d", tt.wide, d)
				}
				x = int(j.X)
				if j.Y == 159 {
					last = x
				}
				return !j.Fall.Falling
			})
			if last != tt.last || x != tt.fall {
				t.Errorf("wide %v: stood until X %d and fell at %d, want %d and %d", tt.wide, last, x, tt.last, tt.fall)
			}
		}
	})

	t.Run("ladders", func(t *testing.T) {
		// Level 1's ladder at 27, up from the floor. The original's player
		// climbs from its column and a 3-pixel step either side; every X
		// here is within a pixel of one of its places.
		for _, wide := range []bool{true, false} {
			for d := -9; d <= 9; d++ {
				want := d >= -4 && d <= 4
				if !wide {
					want = d == 0 || d == 2 || d == -2
				}
				n := 0
				play(t, wide, 1, byte(27+d), 159, input.Controller{Up: true}, func(j *Jumpman) bool {
					n++
					if n < 20 {
						return true
					}
					if got := j.Y < 159; got != want || got && j.X != 27 {
						t.Errorf("wide %v, %d pixels off the ladder: at %d,%d, climbing should be %v", wide, d, j.X, j.Y, want)
					}
					return false
				})
			}
		}
	})

	t.Run("jumps", func(t *testing.T) {
		// Onto level 10's centre ladder from the floor, and the top of a
		// ladder of level 8's, where only its rails are. The original jumps
		// from X 93 and 99; the pixel either side is where jumps leave the
		// player.
		for _, tt := range []struct {
			level, from, y byte
			in             input.Controller
			ladder         byte
		}{
			{10, 93, 159, input.Controller{Right: true, FireLeft: true}, 123},
			{8, 99, 15, input.Controller{Left: true, FireLeft: true}, 75},
		} {
			for x := tt.from - 1; x <= tt.from+1; x++ {
				jumped := false
				play(t, true, tt.level, x, tt.y, tt.in, func(j *Jumpman) bool {
					if jumped && j.Jump.Dir == 0 {
						if j.X != tt.ladder || j.Y >= tt.y {
							t.Errorf("level %d: the jump from X %d ends at %d,%d, not on the ladder at %d", tt.level, x, j.X, j.Y, tt.ladder)
						}
						return false
					}
					jumped = jumped || j.Jump.Dir != 0
					return true
				})
			}
		}
	})

	t.Run("stops", func(t *testing.T) {
		// The original's player, traced: walking on they get to a girder's
		// end; stopping short of it, they stand with their feet together,
		// and fall from the last step the walk still held them at, also on
		// a level with WideFeet (10). Each walks from x to stop and stops.
		for _, tt := range []struct {
			level, x, y, stop byte
			falls             bool
		}{
			{1, 123, 47, 60, true}, {1, 123, 47, 63, false},
			{1, 123, 47, 186, true}, {1, 123, 47, 183, false},
			{1, 123, 79, 162, true}, {1, 123, 79, 159, false},
			{10, 123, 5, 96, true}, {10, 123, 5, 99, false},
			{11, 123, 255, 240, true}, {11, 123, 255, 237, false}, // Y -1
			// Touching a ladder they turn to it, with their feet apart.
			{4, 123, 79, 114, false}, {4, 123, 79, 132, false}, {9, 39, 159, 30, false},
		} {
			for wait := range 2 { // either of the walk's pictures
				in := input.Controller{Left: tt.stop < tt.x, Right: tt.stop > tt.x}
				stopped := 0
				playWait(t, tt.level, tt.x, tt.y, 3*wait, func(j *Jumpman, pad *input.Controller) bool {
					if *pad = in; stopped > 0 || j.X == tt.stop {
						*pad = input.Controller{}
						stopped++
					}
					return stopped < 40
				}, func(j *Jumpman) {
					if j.Fall.Falling != tt.falls || j.X != tt.stop && !tt.falls {
						t.Errorf("level %d, from %d,%d, stopping at %d: at %d,%d, falling %v, want %v",
							tt.level, tt.x, tt.y, tt.stop, j.X, j.Y, j.Fall.Falling, tt.falls)
					}
				})
			}
		}
	})

	t.Run("ends", func(t *testing.T) {
		// Level 1's middle girder ends right at X 189, where the player is
		// already off it, though they walk on. The original's doesn't jump
		// from there; turned back, they're on the girder again.
		for _, tt := range []struct {
			name  string
			in    input.Controller
			falls bool
		}{
			{"up with fire", input.Controller{Up: true, FireLeft: true}, true},
			{"right with fire", input.Controller{Right: true, FireLeft: true}, true},
			{"left", input.Controller{Left: true}, false},
		} {
			for wait := range 2 {
				off, top := 0, byte(255)
				playWait(t, 1, 123, 47, 3*wait, func(j *Jumpman, pad *input.Controller) bool {
					if *pad = (input.Controller{Right: true}); off > 0 || j.X == 189 {
						*pad = tt.in
						off++
						top = min(top, j.Y)
					}
					return off < 30 && !j.Fall.Falling
				}, func(j *Jumpman) {
					if j.Fall.Falling != tt.falls || top < 39 {
						t.Errorf("%s at the end: at %d,%d, falling %v, want %v; up to Y %d", tt.name, j.X, j.Y, j.Fall.Falling, tt.falls, top)
					}
				})
			}
		}
	})

	t.Run("holes", func(t *testing.T) {
		// Level 9's girder pieces leave 6-pixel holes. As in the original,
		// the player walks over one either way, and falls standing right
		// over it.
		for _, tt := range []struct {
			in    input.Controller
			x     byte
			falls bool
		}{
			{input.Controller{}, 156, true}, {input.Controller{}, 159, false}, {input.Controller{}, 153, false},
			{input.Controller{Right: true}, 144, false}, {input.Controller{Left: true}, 168, false},
		} {
			for wait := range 2 {
				n := 0
				playWait(t, 11, tt.x, 95, 3*wait, func(j *Jumpman, pad *input.Controller) bool {
					*pad = tt.in
					n++
					return n < 24
				}, func(j *Jumpman) {
					if j.Fall.Falling != tt.falls {
						t.Errorf("a hole at X 156, from X %d, %+v: at %d,%d, falling %v, want %v", tt.x, tt.in, j.X, j.Y, j.Fall.Falling, tt.falls)
					}
				}, 156)
			}
		}
	})
}

// TestFaithfulBombs: on level 3, standing at the start, the bombs fall
// and explode on the floor, 4 lines below the player's Y, and in time one
// kills them.
func TestFaithfulBombs(t *testing.T) {
	c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	var in [2]input.Controller
	r := startLevel(t, c, &in, LevelPlay{Level: 3, Speed: 3, Lives: 4})
	exploded := false
	for range 6000 {
		frames(t, r, 1)
		for _, s := range r.Game.SpriteAttrs[cartridge.FirstHazardSprite : cartridge.FirstHazardSprite+2] {
			if s.Pattern >= 0xCC && s.Pattern <= 0xDC { // an explosion frame
				exploded = true
				if s.Y != 163 {
					t.Fatalf("an explosion at Y %d", s.Y)
				}
			}
		}
		if r.Game.Players.Cur().Lives < 4 {
			break
		}
	}
	if !exploded || r.Game.Players.Cur().Lives == 4 {
		t.Fatalf("exploded %v, %d lives", exploded, r.Game.Players.Cur().Lives)
	}
}

// TestFaithfulVampires: on level 5, the vampires hang asleep under the
// arch; the third bomb taken wakes the left one, which flies down through
// everything to the player's Y, turns at them with a squeak and kills
// them; the others still hang.
func TestFaithfulVampires(t *testing.T) {
	c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	var in [2]input.Controller
	r := startLevel(t, c, &in, LevelPlay{Level: 5, Speed: 3, Lives: 4})
	untilAppeared(t, r)
	g := r.Game
	vampire := func(i int) screen.Sprite { return g.SpriteAttrs[cartridge.FirstHazardSprite+i] }
	for i, want := range []screen.Sprite{{Y: 9, X: 111}, {Y: 7, X: 123}, {Y: 9, X: 135}} {
		if v := vampire(i); v.Y != want.Y || v.X != want.X || v.Pattern != 0xA4 || v.Colour != 14 {
			t.Fatalf("vampire %d at the start: %+v, want asleep at %d,%d, grey", i+1, v, want.X, want.Y)
		}
	}
	lines := route(t, r, &in, "D119 L99 jl L33 D159 L19 ju R55 jr", nil)
	if got := lines[len(lines)-1]; got != "jr X=89 Y=159 bombs=11" {
		t.Fatalf("the route ends %q:\n%s", got, strings.Join(lines, "\n"))
	}
	turned := false
	for range 3000 {
		frames(t, r, 1)
		if v := vampire(0); v.Y == 159 && v.X < 111 {
			turned = true
		}
		if g.Players.Cur().Lives < 4 {
			break
		}
	}
	if !turned || g.Players.Cur().Lives == 4 {
		t.Fatalf("turned at the player %v, %d lives; vampire 1 %+v", turned, g.Players.Cur().Lives, vampire(0))
	}
	if v := vampire(1); v.Y != 7 || v.Pattern != 0xA4 {
		t.Errorf("vampire 2 woke: %+v", v)
	}

	// All 14 bombs in one life with the vampires flying: the layout's
	// route (TestFaithfulLevels), waiting once for a vampire to pass.
	r = startLevel(t, c, &in, LevelPlay{Level: 5, Speed: 3, Lives: 4})
	untilAppeared(t, r)
	n := 0
	lines = route(t, r, &in, "D119 L99 jl L33 D159 L19 ju R55 jr R161 jr w180 R227 ju L213 U119 L195 jl jr R213 "+
		"U87 L167 ju R183 U15 R201 jr R237 w60 L227 L183 U15 L105 jr R183 D55 L173 jl L123 w10 L113 jl L63 U15 "+
		"L53 jl L11 w60 R21 R63 D87 R77 ju", func() { frames(t, r, 1); n++ })
	if got := lines[len(lines)-1]; got != "over" || r.Outcome() != Completed {
		t.Fatalf("the route with the vampires ends %q, outcome %v:\n%s", got, r.Outcome(), strings.Join(lines, "\n"))
	}
	t.Logf("all the bombs with the vampires in %d frames", n)
}

// TestFaithfulSaucers: on level 6, fire never jumps: standing at the
// start firing down, the shots stream down from the player's middle and
// shoot saucers down, falling in their own frames, 25 points each,
// without a death; standing at the middle ladder's top, in time a saucer
// kills the player. And the layout's route takes the bomb with the
// saucers flying.
func TestFaithfulSaucers(t *testing.T) {
	c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	var in [2]input.Controller
	r := startLevel(t, c, &in, LevelPlay{Level: 6, Speed: 3, Lives: 4})
	untilAppeared(t, r)
	g := r.Game
	x0, y0 := g.Jumpman.X, g.Jumpman.Y
	in[0] = input.Controller{Down: true, FireLeft: true}
	shots, falling := false, false
	for range 1800 {
		frames(t, r, 1)
		if g.Jumpman.X != x0 || g.Jumpman.Y != y0 {
			t.Fatalf("the player moved to %d,%d firing down", g.Jumpman.X, g.Jumpman.Y)
		}
		for i, s := range g.SpriteAttrs[cartridge.FirstHazardSprite : cartridge.FirstHazardSprite+6] {
			switch {
			case i >= 2 && s.Pattern == 0xBC && s.Y != 0xDF:
				if s.X != x0+4 {
					t.Fatalf("a shot at X %d, from a player at %d", s.X, x0)
				}
				shots = true
			case i < 2 && s.Pattern >= 0xAC && s.Pattern <= 0xB8:
				falling = true
			}
		}
	}
	in[0] = input.Controller{}
	if score := g.Players.Cur().Score; !shots || !falling || score < 50 || score%25 != 0 || g.Players.Cur().Lives != 4 {
		t.Fatalf("shots %v, a saucer falling %v, score %d, %d lives", shots, falling, score, g.Players.Cur().Lives)
	}

	r = startLevel(t, c, &in, LevelPlay{Level: 6, Speed: 3, Lives: 4})
	untilAppeared(t, r)
	g = r.Game
	route(t, r, &in, "R123", nil)
	for i := 0; g.Players.Cur().Lives == 4; i++ {
		if i == 5000 {
			t.Fatal("no saucer touched the player in 5000 frames")
		}
		frames(t, r, 1)
	}

	r = startLevel(t, c, &in, LevelPlay{Level: 6, Speed: 3, Lives: 4})
	untilAppeared(t, r)
	lines := route(t, r, &in, "w75 R219 D39 R235 L123 L109 R123 D79 U39 D79 L9 R235 L27 D119 L9 R133 L27 D159 L9 R123 U119 "+
		"D159 R235", nil)
	if got := lines[len(lines)-1]; got != "over" || r.Outcome() != Completed {
		t.Fatalf("the route with the saucers ends %q, outcome %v:\n%s", got, r.Outcome(), strings.Join(lines, "\n"))
	}
}

// TestFaithfulBlocks: on level 4, standing at the start, the blocks
// flash and a block bumps the player into a jump, without killing them:
// the stick isn't touched.
func TestFaithfulBlocks(t *testing.T) {
	c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	var in [2]input.Controller
	r := startLevel(t, c, &in, LevelPlay{Level: 4, Speed: 3, Lives: 4})
	untilAppeared(t, r)
	g := r.Game
	jumps := 0
	colours := map[byte]bool{}
	jumping := false
	for i := 0; i < 20000 && jumps < 3; i++ {
		frames(t, r, 1)
		s := g.SpriteAttrs[cartridge.FirstHazardSprite]
		if s.Pattern != 0xA4 {
			t.Fatalf("a block's pattern $%02X", s.Pattern)
		}
		colours[s.Colour&0x0F] = true
		j := g.Jumpman.Jump.Dir != 0
		if j && !jumping {
			jumps++
		}
		jumping = j
		if g.Players.Cur().Lives < 4 && jumps == 0 {
			t.Fatal("a life lost before a bump")
		}
	}
	if jumps < 3 || len(colours) != 8 {
		t.Fatalf("%d jumps, %d colours", jumps, len(colours))
	}
}

// TestFaithfulDeathPlace: a deadly fall ends where the player lies on
// something: in a pit, on the status panel's top (Y 165), even past a
// floor's end, touching its side. On the bottom floor, a girder, with
// Rules.FloorBounces (the faithful cartridge's, as in JM) the player
// bounces off it and sinks in it to Y 165; without, they lie on top of it
// (level 2's, Y 159).
func TestFaithfulDeathPlace(t *testing.T) {
	c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		steps  string
		bounce bool
		want   byte
	}{
		{"L205", true, 165}, // into the pit left of the start
		{"L205", false, 165},
		{"R231 U127 L150", true, 165}, // off the y69 girder's end onto the floor
		{"R231 U127 L150", false, 159},
	} {
		c.Levels[1].Bullets = 0
		c.Rules.FloorBounces = tt.bounce
		var in [2]input.Controller
		r := startLevel(t, c, &in, LevelPlay{Level: 2, Speed: 3, Lives: 4})
		untilAppeared(t, r)
		lines := route(t, r, &in, tt.steps, nil)
		if lines[len(lines)-1] != "falling" {
			t.Fatalf("%s: no fall: %v", tt.steps, lines)
		}
		g := r.Game
		var y byte
		for i := 0; i < 1000 && g.Players.Cur().Lives == 4; i++ {
			y = g.Jumpman.Y
			frames(t, r, 1)
		}
		if g.Players.Cur().Lives != 3 || y != tt.want {
			t.Errorf("%s, floor bounces %v: lies dead at Y %d (lives %d), want %d", tt.steps, tt.bounce, y, g.Players.Cur().Lives, tt.want)
		}
	}
}

// TestPixelsPlayAsTiles: the pixel playfield reads the same colours the
// same way as the tile map. Its test levels (jm-levels-tiles.json), drawn in
// pixels from their tiles, play exactly as on their maps: the same
// route, every bomb in one life, gives the player the same place,
// contacts and bombs left at every frame. (The tile map's quirks, rows
// read past a tile's end and an outline reshaped by its place in the
// tile, could make them differ elsewhere: not on these routes.)
func TestPixelsPlayAsTiles(t *testing.T) {
	routes := map[int]string{
		1: "L19 D157 L5 R19 U125 R227 D157 R241 L227 U125 L201 L183 ju R189 jl " +
			"L123 U45 L75 U5 L19 L5 R19 D45 L5 R19 U5 R35 jr R107 " +
			"L75 D37 R123 R171 U5 L139 R171 R227 R241 L227 D45 R241 L227 U5 L211 jl L171 D37 L123 D77 L99 D109 L45 R63 ju L57 jr R99 D109 L19 D157 R125 L107 jl R125 R139 jr",
		2: "R235 U125 L179 U93 R195 R235 U21 L208 ju L170 L123 U5 L88 R160 w90 L123 D29 " +
			"R155 D61 L144 R200 R235 D93 L179 D157 L163 R179 U93 R235 U21 L91 D61 L56 L43 " +
			"D93 L11 D125 R48 L11 D157 R37 L11 U93 R43 U61 jl U21 R40 ju L11 D61 jr D93 R75 jr",
	}
	draft, err := cartridge.Load("../cartridge/testdata/jm-levels-tiles.json")
	if err != nil {
		t.Fatal(err)
	}
	for level, steps := range routes {
		t.Run(fmt.Sprint("level ", level), func(t *testing.T) {
			tiles := &cartridge.Cartridge{Title: "TILES", Levels: slices.Clone(draft.Levels[level-1 : level])}
			tiles.Levels[0].Bullets = 0
			pixels := &cartridge.Cartridge{Title: "PIXELS", Levels: slices.Clone(tiles.Levels)}
			pixels.Levels[0].Shapes = tilesAsPixels(tiles.Levels[0].Level)
			var in, inP [2]input.Controller
			r := startLevel(t, tiles, &in, LevelPlay{Level: 1, Speed: 3, Lives: 4})
			p := startLevel(t, pixels, &inP, LevelPlay{Level: 1, Speed: 3, Lives: 4})
			n := 0
			both := func() {
				inP = in
				frames(t, r, 1)
				frames(t, p, 1)
				n++
				a, b := &r.Game.Jumpman, &p.Game.Jumpman
				if a.X != b.X || a.Y != b.Y || a.Contact != b.Contact || r.Game.BombsLeft != p.Game.BombsLeft {
					t.Fatalf("frame %d: on tiles X %d Y %d contact %#x bombs %d, on pixels X %d Y %d contact %#x bombs %d",
						n, a.X, a.Y, a.Contact, r.Game.BombsLeft, b.X, b.Y, b.Contact, p.Game.BombsLeft)
				}
			}
			for range 300 {
				both()
			}
			if _, ok := p.Game.field.(*pixelField); !ok {
				t.Fatalf("the playfield is a %T", p.Game.field)
			}
			lines := route(t, r, &in, steps, both)
			if got := lines[len(lines)-1]; got != "over" || r.Outcome() != Completed {
				t.Fatalf("the route ends %q, outcome %v:\n%s", got, r.Outcome(), strings.Join(lines, "\n"))
			}
			t.Logf("%d frames the same", n)
		})
	}
}

// TestFaithfulBulletColour: level 1's bullet is in its "bullet_colour",
// light green (JM's $CA), and level 2, with no bullets, gives the sprite
// back its starting colour.
func TestFaithfulBulletColour(t *testing.T) {
	c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	var in [2]input.Controller
	r := startLevel(t, c, &in, LevelPlay{Level: 1, Speed: 3, Lives: 4})
	frames(t, r, 60)
	g := r.Game
	white := data.InitialSprites[bulletSprite-1].Colour & 0x0F
	if got := g.spriteTable()[bulletSprite].Colour & 0x0F; got != 3 {
		t.Errorf("level 1's bullet is colour %d, want 3", got)
	}
	g.Level = 2
	g.takeLevelSprites()
	if got := g.spriteTable()[bulletSprite].Colour & 0x0F; got != white {
		t.Errorf("on level 2 the bullet sprite is colour %d, want %d", got, white)
	}
}

// TestPlayerColours: a level's "player_colours" colour the player's two
// sprites, and a level without them gives them back their starting
// colours, white and dark yellow.
func TestPlayerColours(t *testing.T) {
	c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	c.Levels[0].PlayerColours = [2]byte{15, 15}
	c.Levels[1].PlayerColours = [2]byte{}
	var in [2]input.Controller
	r := startLevel(t, c, &in, LevelPlay{Level: 1, Speed: 3, Lives: 4})
	frames(t, r, 60)
	g := r.Game
	colours := func() [2]byte {
		s := g.spriteTable()
		return [2]byte{s[playerSprite1].Colour & 0x0F, s[playerSprite2].Colour & 0x0F}
	}
	if got := colours(); got != [2]byte{15, 15} {
		t.Errorf("on level 1 the player is %v, want [15 15]", got)
	}
	g.Level = 2
	g.takeLevelSprites()
	if got := colours(); got != [2]byte{15, 10} {
		t.Errorf("on level 2 the player is %v, want [15 10]", got)
	}
}

// TestPixelCycle: a pixel level's cycling colour shows on the screen as
// the next of its colours every "frames" frames, from as the level appears, while the
// pixels, what the player touches, keep their own.
func TestPixelCycle(t *testing.T) {
	c := pixelTest(t)
	shapes := *c.Levels[0].Shapes
	shapes.Cycle = &pixel.Cycle{Colour: 8, Shown: []byte{10, 13, 3}, Frames: 2}
	c.Levels[0].Shapes = &shapes
	var in [2]input.Controller
	r := startLevel(t, c, &in, LevelPlay{Level: 1, Speed: 3, Lives: 4})
	untilAppeared(t, r)
	g := r.Game
	p := g.field.(*pixelField)
	seen := map[byte]int{}
	last, changes := g.Screen.PixelColours[8], 0
	for range 60 {
		frames(t, r, 1)
		got := g.Screen.PixelColours[8]
		seen[got]++
		if got != last {
			changes++
			last = got
		}
	}
	if len(seen) != 3 || seen[10] == 0 || seen[13] == 0 || seen[3] == 0 {
		t.Errorf("the bombs were shown in %v, want 10, 13 and 3", seen)
	}
	if changes < 25 || changes > 31 {
		t.Errorf("the colour changed %d times in 60 frames, want about 30", changes)
	}
	if g.Screen.PixelColours[2] != 2 {
		t.Errorf("green is shown as %d", g.Screen.PixelColours[2])
	}
	b := shapes.Bombs[0]
	if px := p.pix[b.Y+2][b.X+2]; px != 8 && px != 0 {
		t.Errorf("a bomb's pixel is %d: the pixels changed colour", px)
	}
}

// TestFaithfulLooks: the faithful cartridge's player is white and cyan
// on every level (the cartridge's outfit; JMJ's dark yellow is the
// ladders' colour on most of them); level 7's, 15's and 30's bombs cycle through
// JM's 16 hues, one a frame.
func TestFaithfulLooks(t *testing.T) {
	c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	for i, l := range c.Levels {
		want := [2]byte{15, 7}
		if l.PlayerColours != want {
			t.Errorf("level %d: player colours %v, want %v", i+1, l.PlayerColours, want)
		}
		cy := l.Shapes.Cycle
		if cy != nil {
			if got := fmt.Sprintf("%X", cy.Shown); got != map[int]string{7: "0A08060D0D050505040707030C0C0A0E", 15: "0A06060D0D0404040407070C0C0C0A0E", 30: "0A06060D0D0404040407070C0C0C0A0E"}[i+1] {
				t.Errorf("level %d's bombs cycle through %s", i+1, got)
			}
		}
		switch cycles := i+1 == 7 || i+1 == 15 || i+1 == 30; {
		case cycles && (cy == nil || cy.Colour != 8 || len(cy.Shown) != 16 || cy.Frames != 1):
			t.Errorf("level %d's bombs cycle as %+v", i+1, cy)
		case !cycles && cy != nil:
			t.Errorf("level %d has a cycle", i+1)
		}
	}
}

// TestFaithfulRungs: level 7's puzzle, as JM's: the 8 carry bombs each
// give a rung, carried up the middle ladder to its next piece, the
// floating ones first (their bombs' scripts erase the 4th and 5th
// pieces' places); off the finished ladder's top, jumps take the 4
// prizes, 500 each with the "500" shown, and the 12th bomb taken ends the
// level, the 4 others left.
func TestFaithfulRungs(t *testing.T) {
	c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	c.Levels[6].Bullets = 0
	var in [2]input.Controller
	r := startLevel(t, c, &in, LevelPlay{Level: 7, Speed: 3, Lives: 4})
	untilAppeared(t, r)
	g := r.Game
	carried, prize := false, false
	// The hazards' sprites are drawn as each frame's sprites go to the
	// screen, the player's where the last frame left them.
	player := g.SpriteAttrs[playerSprite1]
	lines := route(t, r, &in, "U95 L99 ju R123 U71 D95 R147 ju L123 U63 D159 R225 U71 R237 L225 D159 L123 U55 D159 L21 U71 L11 R21 D159 R123 U4"+
		"7 D159 R237 L123 U39 D159 L11 R123 U31 D159 L21 U127 R45 L21 D159 R123 U23 D159 R225 U127 L207 R225 D159 L123 U15 "+
		"jl w30 jl w30 L56 jr w30 L89 jr w30 U15 jr w30 R187", func() {
		player = g.SpriteAttrs[playerSprite1]
		frames(t, r, 1)
		hz := g.SpriteAttrs[cartridge.FirstHazardSprite : cartridge.FirstHazardSprite+3]
		if hz[0].Pattern == 0xA4 && hz[0].Y != 0xDF {
			carried = true
			if hz[0].X != player.X || hz[0].Y != player.Y {
				t.Fatalf("the rung at %d,%d, the player's sprite at %d,%d", hz[0].X, hz[0].Y, player.X, player.Y)
			}
		}
		if hz[1].Pattern == 0xA8 && hz[1].Y != 0xDF && hz[2].Pattern == 0xAC {
			prize = true
		}
	})
	if got := lines[len(lines)-1]; got != "over" || r.Outcome() != Completed {
		t.Fatalf("the route ends %q, outcome %v:\n%s", got, r.Outcome(), strings.Join(lines, "\n"))
	}
	if score := g.Players.Cur().Score; !carried || !prize || score != 8*100+4*500 {
		t.Fatalf("a rung carried %v, a prize shown %v, score %d: want both, %d", carried, prize, score, 8*100+4*500)
	}
	f := g.field.(*pixelField)
	for y := 10; y < 74; y += 8 {
		if f.at(123, y+4) != 4 {
			t.Errorf("no ladder piece at 122,%d", y)
		}
	}
}

// TestFaithfulFlames: level 10's flames, as JM's (measured in its Go
// port): a jump at the start burns the checker out of the girder and the
// ladder under the player; whatever jumps burn around the ladder, they
// climb down it and back up; one or two burns hold them.
// TestFaithfulRunaways: level 11's 12 bombs sit on 12 of its 18 spots,
// drawn in dark yellow; standing still, the player sees them start running
// and sit down again; one they touch sitting is defused at once, 100 points,
// in a fall too; and so are those caught as they run (the player put on each
// runner for a frame, then back at the start); the twelfth ends the level.
func TestFaithfulRunaways(t *testing.T) {
	c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	spots := c.Levels[10].Hazards[0]
	var set struct {
		Spots []struct{ X, Y int }
	}
	if err := json.Unmarshal(spots.JSON, &set); err != nil || len(set.Spots) != 18 {
		t.Fatalf("level 11's runaways: %v, %d spots", err, len(set.Spots))
	}
	c.Levels[10].Bullets = 0
	var in [2]input.Controller
	r := startLevel(t, c, &in, LevelPlay{Level: 11, Speed: 3, Lives: 4})
	untilAppeared(t, r)
	g := r.Game
	p := g.field.(*pixelField)
	sitting := func() int {
		n := 0
		for _, sp := range set.Spots {
			if p.at(sp.X+2, sp.Y) == 10 {
				n++
			}
		}
		return n
	}
	if n := sitting(); n != 12 || g.BombsLeft != 12 {
		t.Fatalf("%d bombs sitting, %d left, want 12", n, g.BombsLeft)
	}
	runners := func() []screen.Sprite {
		var out []screen.Sprite
		for _, s := range g.SpriteAttrs[cartridge.FirstHazardSprite : cartridge.FirstHazardSprite+2] {
			if s.Pattern == 0xA4 && s.Y != 0xDF && s.Colour&screen.EarlyClock == 0 {
				out = append(out, s)
			}
		}
		return out
	}
	ran, sat := false, false
	for i, n := 0, 12; i < 3000 && !sat; i++ {
		frames(t, r, 1)
		ran = ran || len(runners()) > 0
		m := sitting()
		sat, n = m > n, m
	}
	if !ran || !sat {
		t.Fatalf("standing still: ran %v, sat down again %v", ran, sat)
	}

	// On two sitting ones, standing and falling, each for a frame.
	for _, falling := range []bool{false, true} {
		i := slices.IndexFunc(set.Spots, func(sp struct{ X, Y int }) bool { return sp.Y < 140 && p.at(sp.X+2, sp.Y) == 10 })
		sp, was, left, score := set.Spots[i], g.Jumpman, g.BombsLeft, g.Players.Cur().Score
		g.Jumpman.X, g.Jumpman.Y = byte(sp.X-2), byte(sp.Y-1)
		g.atariPlace()
		g.Jumpman.Fall.Falling = falling
		frames(t, r, 1)
		if p.at(sp.X+2, sp.Y) != 0 || g.BombsLeft != left-1 || g.Players.Cur().Score != score+100 {
			t.Fatalf("on the bomb at %d,%d, falling %v: %d bombs left of %d, %d points", sp.X, sp.Y, falling, g.BombsLeft, left, g.Players.Cur().Score-score)
		}
		g.Jumpman = was
		frames(t, r, 1)
	}

	// Every girder is reached, runners or not: the centre girder, the
	// y95's ends, the floor's, both halves of the y127's.
	lines := route(t, r, &in, "D63 L101 R147 L123 D95 L67 R185 L171 D159 L15 R237 L219 U127 L153 R237 L219 U31 R237 L123 U-1", nil)
	if got := lines[len(lines)-1]; !strings.HasPrefix(got, "U-1 X=123 Y=-1 ") || g.Players.Cur().Lives != 4 {
		t.Fatalf("the route ends %q, %d lives:\n%s", got, g.Players.Cur().Lives, strings.Join(lines, "\n"))
	}

	score := g.Players.Cur().Score - 100*int(12-g.BombsLeft)
	for i := 0; r.Outcome() == Playing; i++ {
		if i == 50000 {
			t.Fatalf("%d bombs left after %d frames", g.BombsLeft, i)
		}
		if rs := runners(); len(rs) > 0 && rs[0].Y < screen.PlayHeight-10 {
			// Up to 8 frames: a catch waits 5 after the last.
			left, standing := g.BombsLeft, g.Jumpman
			for k := 0; k < 8 && g.BombsLeft == left && r.Outcome() == Playing; k++ {
				if rs = runners(); len(rs) == 0 {
					break
				}
				g.Jumpman.X, g.Jumpman.Y = rs[0].X-2, rs[0].Y
				frames(t, r, 1)
			}
			if r.Outcome() == Playing {
				g.Jumpman = standing
			}
			if g.BombsLeft != left-1 {
				t.Fatalf("put on a runner at %d,%d: %d bombs left, want %d", rs[0].X, rs[0].Y, g.BombsLeft, left-1)
			}
			frames(t, r, 6)
			continue
		}
		frames(t, r, 1)
	}
	if r.Outcome() != Completed || g.Players.Cur().Lives != 4 || g.Players.Cur().Score-score < 1200 {
		// The bonus is added as the level ends: at least the 12 catches.
		t.Fatalf("outcome %v, %d lives, %d points", r.Outcome(), g.Players.Cur().Lives, g.Players.Cur().Score-score)
	}
}

// TestFaithfulPlatforms: level 16 can be finished in one life with its
// platforms (its bullets, which come at random, left out), over the gaps in
// the middle and along the bottom on them. On one the player stands, going
// where they walk and not where it goes; it rises under them, and they with it.
func TestFaithfulPlatforms(t *testing.T) {
	c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	if n := c.Levels[15].Bullets; n != 2 {
		t.Errorf("%d bullets, want 2", n)
	}
	c.Levels[15].Bullets = 0
	var in [2]input.Controller
	start := func() *Runner {
		in = [2]input.Controller{}
		r := startLevel(t, c, &in, LevelPlay{Level: 16, Speed: 4, Lives: 4})
		untilAppeared(t, r)
		return r
	}
	// The sticks, each for so many frames, capitals with fire: level16.py's
	// FINISH, which finishes the original too.
	const finish = "l95 .12 u128 .24 U4 .70 r30 .12 u80 .12 r40 .12 U4 .70 r22 .12 R4 .70 r50 .12 R4 .70 r10 .12 U4 .70 l14 .12 L4 .70 l18 " +
		".12 d80 .12 r32 .12 U4 .70 d214 .12 r56 .12 l24 .12 u60 .12 r24 .12 l24 .12 u92 .12 l44 .504 L4 .70 l42 .12 l8 .12 L4 " +
		".70 l38 .12 l48 .274 U2 .70 r22 .12 R4 .70 r10 .12 d80 .12 l32 .12 d216 .12 l32 .12 u60 .12 l16 .12 r16 .12 d60 .12 l16 " +
		".12 r72 .24 r12 .12 r8 .12 r8 .12 r8 .12 r8 .12 r8 .12 r8 .12 r8 .12 r8 .12 r8 .12 r8 .12 r8 .1"
	r := start()
	frames(t, r, 5)
	for _, s := range strings.Fields(finish) {
		n, _ := strconv.Atoi(s[1:])
		k := s[0] | 32
		in[0] = input.Controller{Left: k == 'l', Right: k == 'r', Up: k == 'u', Down: k == 'd', FireLeft: s[0] >= 'A' && s[0] < 'a'}
		for ; n > 0 && r.Outcome() == Playing; n-- {
			frames(t, r, 1)
		}
	}
	if p := r.Game.Players.Cur(); r.Outcome() != Completed || p.Lives != 4 || p.Score != 1400 {
		t.Errorf("it ends with %v, %d lives, score %d, %d bombs left; want 4 and 1400", r.Outcome(), p.Lives, p.Score, r.Game.BombsLeft)
	}

	r = start()
	g := r.Game
	p := g.rules.(*cartridgeRules).hazards[0].(hazard.Floor)
	for range 1000 { // on the right one's way up
		if frames(t, r, 1); len(p.Floor()) == 2 && p.Floor()[1].X == 158 && p.Floor()[1].Y == 158 {
			break
		}
	}
	g.Jumpman.X, g.Jumpman.Y = 165, 147
	for range 160 {
		frames(t, r, 1)
	}
	f := p.Floor()[1]
	if d := f.Y - int(g.Jumpman.Y); g.Jumpman.X != 165 || f.X != 158 || f.Y > 120 || d < 8 || d > 12 || g.Jumpman.Fall.Falling {
		t.Errorf("the platform at %d, %d, the player at %d, %d: they should have come up with it", f.X, f.Y, g.Jumpman.X, g.Jumpman.Y)
	}
}

// TestFaithfulRoost: level 17 can be finished in one life with its birds on
// (there's no chance in them). Its last two bombs come up as the outer top ones
// are taken, each over a ladder's foot, and take the rail at its corner with
// them, in what's seen and what's touched.
func TestFaithfulRoost(t *testing.T) {
	c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	var in [2]input.Controller
	r := startLevel(t, c, &in, LevelPlay{Level: 17, Speed: 4, Lives: 4})
	untilAppeared(t, r)
	p := r.Game.field.(*pixelField)
	// The rail beside each of the two bombs, and the clock it's touched at.
	rails := func() (seen, touched [2]byte) {
		for i, x := range []int{15, 240} {
			seen[i], touched[i] = p.at(x, 164), p.touch.At(pixel.Clock(x), 164)
		}
		return seen, touched
	}
	if seen, touched := rails(); seen != [2]byte{4, 4} || touched != [2]byte{4, 4} {
		t.Errorf("the rails at the start: seen %d, touched %d", seen, touched)
	}
	// The sticks as TestFaithfulPlatforms': level17.py's FINISH.
	const finish = "u55 U4 .60 r80 u64 l84 u64 r40 r40 u64 l40 r44 R4 .60 R4 .60 l8 R4 .60 r44 l44 d64 r44 .220 " +
		"r36 d64 l80 d64 r80 d56 l36 L4 .60 l40 l40 l88 l41"
	frames(t, r, 5)
	for _, s := range strings.Fields(finish) {
		n, _ := strconv.Atoi(s[1:])
		k := s[0] | 32
		in[0] = input.Controller{Left: k == 'l', Right: k == 'r', Up: k == 'u', Down: k == 'd', FireLeft: s[0] >= 'A' && s[0] < 'a'}
		for ; n > 0 && r.Outcome() == Playing; n-- {
			frames(t, r, 1)
		}
	}
	if p := r.Game.Players.Cur(); r.Outcome() != Completed || p.Lives != 4 || p.Score != 1200 {
		t.Errorf("it ends with %v, %d lives, score %d, %d bombs left; want 4 and 1200", r.Outcome(), p.Lives, p.Score, r.Game.BombsLeft)
	}
	if seen, touched := rails(); seen != [2]byte{} || touched != [2]byte{} {
		t.Errorf("the rails once the bombs are taken: seen %d, touched %d", seen, touched)
	}
}

// TestFaithfulBalls: level 18 can be finished in one life with its balls on
// (its bullets, which come at random, left out); and a ball knocks the player
// off, who stands where one comes up the middle ladder.
func TestFaithfulBalls(t *testing.T) {
	c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	if n := c.Levels[17].Bullets; n != 2 {
		t.Errorf("%d bullets, want 2", n)
	}
	c.Levels[17].Bullets = 0
	var in [2]input.Controller
	r := startLevel(t, c, &in, LevelPlay{Level: 18, Speed: 4, Lives: 4})
	untilAppeared(t, r)
	// The sticks as TestFaithfulPlatforms': level18.py's FINISH.
	const finish = ".128 u16 .136 d95 l48 l60 U4 .60 .4 l16 U4 .32 .20 l16 u80 .12 r44 r8 R4 .60 r12 r12 R4 .60 r8 r8 R4 .60 r12 r36 .20 d56 .16 " +
		"l20 L4 .76 .4 u28 .52 r40 L4 .52 .8 r32 U4 .60 r36 d88 L4 .52 .8 U4 .60 l60 U4 .60 l80 U4 .56 l48 U4 .56 l44 d88 l8 r24 U4 .34 " +
		"R4 .60 r74 u44 .388 d44 r136 U4 .34 L4 .60 r95"
	frames(t, r, 5)
	for _, s := range strings.Fields(finish) {
		n, _ := strconv.Atoi(s[1:])
		k := s[0] | 32
		in[0] = input.Controller{Left: k == 'l', Right: k == 'r', Up: k == 'u', Down: k == 'd', FireLeft: s[0] >= 'A' && s[0] < 'a'}
		for ; n > 0 && r.Outcome() == Playing; n-- {
			frames(t, r, 1)
		}
	}
	if p := r.Game.Players.Cur(); r.Outcome() != Completed || p.Lives != 4 || p.Score != 1400 {
		t.Errorf("it ends with %v, %d lives, score %d, %d bombs left; want 4 and 1400", r.Outcome(), p.Lives, p.Score, r.Game.BombsLeft)
	}

	in = [2]input.Controller{}
	r = startLevel(t, c, &in, LevelPlay{Level: 18, Speed: 4, Lives: 4})
	untilAppeared(t, r)
	n := 0
	for ; n < 400 && !r.Game.Jumpman.Fall.Falling; n++ {
		frames(t, r, 1)
	}
	if n < 100 || n == 400 {
		t.Errorf("standing at the start the player falls after %d frames, want a ball to knock them off", n)
	}
}

// finish plays level n of the faithful cartridge in one life, its bullets, which
// come at random, and level 22's flakes left out, with the sticks held as steps says, as
// TestFaithfulPlatforms' are.
func finish(t *testing.T, n int, steps string) *Runner {
	t.Helper()
	return finishWith(t, n, 4, steps)
}

// finishWith is finish, with so many lives.
func finishWith(t *testing.T, n int, lives byte, steps string) *Runner {
	t.Helper()
	c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	if c.Levels[n-1].Bullets == 0 && n != 23 && n != 25 && n != 26 && n != 27 {
		t.Error("no bullets, want some")
	}
	c.Levels[n-1].Bullets = 0
	if n == 22 {
		c.Levels[n-1].Hazards = nil // at random too
	}
	score := 100 * len(c.Levels[n-1].For(int(lives)).Shapes.Bombs)
	var in [2]input.Controller
	r := startLevel(t, c, &in, LevelPlay{Level: byte(n), Speed: 4, Lives: lives})
	untilAppeared(t, r)
	frames(t, r, 5)
	for _, s := range strings.Fields(steps) {
		n, _ := strconv.Atoi(s[1:])
		k := s[0] | 32
		in[0] = input.Controller{Left: k == 'l', Right: k == 'r', Up: k == 'u', Down: k == 'd', FireLeft: s[0] >= 'A' && s[0] < 'a'}
		for ; n > 0 && r.Outcome() == Playing; n-- {
			frames(t, r, 1)
		}
	}
	if p := r.Game.Players.Cur(); r.Outcome() != Completed || p.Lives != lives || int(p.Score) != score {
		t.Errorf("it ends with %v, %d lives, score %d, %d bombs left; want %d and %d", r.Outcome(), p.Lives, p.Score, r.Game.BombsLeft, lives, score)
	}
	return r
}

// TestFaithfulSlideladder: level 19 can be finished in one life with its sliding
// ladder and marks on. The sticks are level19.py's FINISH.
func TestFaithfulSlideladder(t *testing.T) {
	finish(t, 19, ".152 l87 u64 r8 R4 .92 l124 L4 .184 r12 R4 .80 r40 R4 .120 r48 .8 u64 l32 U4 .104 l196 U4 .124 r12 u64 .132 r32 U4 .124 l172 "+
		"u64 r112 R4 .100 R4 .100 r92 d64 l96 U4 .136 r104 d52 r56 d64 l56 d64 r60 .8 l292 .100 r56 u64 l56 u64 .24 r88 U4 .140 l160 "+
		"d64 r56 d64 r176 u64 r56 u64 .16 l88 U4 .9")
}

// TestFaithfulFigurit: level 20 can be finished in one life (the sticks are
// level20.py's FINISH), its bombs drawing and erasing what the player goes by,
// or can't, after them.
func TestFaithfulFigurit(t *testing.T) {
	r := finish(t, 20, "u127 .8 r64 R4 .80 d84 .8 r128 U4 .102 L2 .152 l60 r12 U4 .102 U2 .72 r128 .12 l76 U4 .112 L4 .80 l140 .12 r32 d56 .8 r32 "+
		"d192 .8 L4 .116 r8 R4 .64 r4 u192 .8 r184 .8 l296 .8 r112 d64 L4 .80 l52 .8 l20 U4 .92 U4 .100 r116 d192 .8 r28 R4 .92 R4 "+
		".172 r44 R4 .84 r28 .8 l24 d64 .8 l36 r36 u64 .10 l22 L4 .80 l48 L4 .84 l20 u64 .8 L4 .100 l68 .8 r16 d128 .8 l16 .12 r157")
	touch := r.Game.field.(*pixelField).touch
	for _, c := range []struct {
		what   string
		x, y   int // in the original's pixels
		colour byte
	}{
		{"the down-rope from the top girder", 45, 1, 6},
		{"the up-rope at the left", 5, 24, 2},
		{"the top girder, erased", 48, 5, 0},
		{"the third girder's end, erased", 32, 37, 0},
		{"the slope down, erased", 92, 6, 0},
		{"the slope up", 88, 20, 2},
		{"the girder it leads to", 148, 5, 2},
		{"the girder moved down, erased", 80, 69, 0},
		{"the girder moved down", 80, 73, 2},
		{"the right ladder's gap", 140, 49, 0},
		{"the left ladder's gap", 12, 61, 0},
		{"the step, erased", 32, 73, 0},
		{"the floor's hole", 120, 85, 0},
	} {
		if got := touch.At(c.x, 2*c.y); got != c.colour {
			t.Errorf("%s: colour %d at %d,%d, want %d", c.what, got, c.x, c.y, c.colour)
		}
	}
}

// TestFaithfulJumpNRun: level 21 can be finished in one life (the sticks are
// level21.py's FINISH), its bombs erasing pieces of the ladders and slopes.
func TestFaithfulJumpNRun(t *testing.T) {
	r := finish(t, 21, ".9 d54 R4 .152 R4 .68 r60 .8 u12 .8 u44 .8 l84 .12 l4 .8 L4 .68 l160 .8 l4 .8 d160 .8 r44 .16 R4 .88 d18 R4 .86 d160 .12 l52 "+
		".74 L4 .68 l54 .76 l4 .8 r44 .8 R4 .92 r12 .8 R4 .68 R4 .68 r16 .74 R4 .68 R4 .68 l4 .8 l4 .8 l12 .8 d6 L4 .92 U4 .92 U4 .88 "+
		"l40 .8 d78 R4 .68 l130 .8 l84 .8 u4 .8 R4 .76 r100 .8 r144 .8 u4 .8 L4 .60")
	touch := r.Game.field.(*pixelField).touch
	for _, c := range []struct {
		what string
		x, y int // in the original's pixels
	}{
		{"the top left slope", 53, 9},
		{"the top right slope", 93, 6},
		{"the second left slope", 30, 27},
		{"the second right slope", 126, 27},
		{"the middle ladder, upper gap", 76, 23},
		{"the middle ladder, lower gap", 76, 51},
		{"the low left ladder", 62, 75},
		{"the low right ladder", 90, 75},
	} {
		if got := touch.At(c.x, 2*c.y); got != 0 {
			t.Errorf("%s: colour %d at %d,%d, want it erased", c.what, got, c.x, c.y)
		}
	}
}

// TestFaithfulFreeze: level 22 can be finished in one life (the sticks are
// level22.py's FINISH), its flakes, which come at random as the bullets do, left
// out; and a flake that touches the player freezes them: the joystick held,
// they don't walk until it's over, and then they do.
func TestFaithfulFreeze(t *testing.T) {
	finish(t, 22, ".1 u28 R4 .36 r24 R4 .60 r4 u40 L4 .32 r20 u32 R4 .32 r8 l28 d80 l96 .4 l88 L4 .32 u8 L4 .32 l4 .4 r24 d148 L4 .72 r68 R4 .60 "+
		"l20 d80 l44 L4 .48 d92 r8 R4 .40 R4 .84 r48 u20 R4 .32 r84 R4 .48 d92 l8 L4 .40 u24 L4 .32 l12 u28 R4 .32 r28 R4 .20")

	c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	c.Levels[21].Bullets = 0
	var in [2]input.Controller
	r := startLevel(t, c, &in, LevelPlay{Level: 22, Speed: 4, Lives: 4})
	untilAppeared(t, r)
	g := r.Game
	frozen := func() bool { return g.rules.frozen() }
	for i := 0; !frozen(); i++ {
		if i == 5000 {
			t.Fatal("no flake has touched the player standing still")
		}
		frames(t, r, 1)
	}
	for _, down := range []bool{false, true} { // on the ladder they start at
		in[0] = input.Controller{Up: !down, Down: down}
		y := g.Jumpman.Y
		n := 0
		for ; frozen(); n++ {
			if frames(t, r, 1); frozen() && g.Jumpman.Y != y {
				t.Fatalf("frozen, they climb from line %d to %d", y, g.Jumpman.Y)
			}
		}
		if !down && n < 240 {
			t.Errorf("they're frozen for %d frames, want 240 or more", n)
		}
		if frames(t, r, 8); !frozen() && g.Jumpman.Y == y {
			t.Error("thawed, they don't climb")
		}
	}
}

// TestFaithfulShadows: level 23 can be finished in one life, its shadows after
// the player (the sticks are level23.py's FINISH); and a player who takes a bomb
// and then stands still is caught by its shadow.
func TestFaithfulShadows(t *testing.T) {
	finish(t, 23, ".1 l124 l100 r100 u128 l48 u64 l120 r28 R8 .88 r92 u64 l48 r168 d64 l64 d64 r64 "+
		"d64 l120 u64 l168 r64 d64 l64 r16 d128 l16 r120 u64 r100 R8 .84")

	c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	var in [2]input.Controller
	r := startLevel(t, c, &in, LevelPlay{Level: 23, Speed: 4, Lives: 4})
	untilAppeared(t, r)
	g := r.Game
	bombs := g.BombsLeft
	for i := 0; g.BombsLeft == bombs; i++ { // up the slope they start on, jumping at its bomb
		if i == 60 {
			t.Fatal("no bomb is taken")
		}
		in[0] = input.Controller{Left: true, FireLeft: true}
		frames(t, r, 8)
	}
	in[0] = input.Controller{}
	for i := 0; !g.Jumpman.Fall.Falling; i++ {
		if i == 300 {
			t.Fatal("standing still, the player isn't caught by the shadow")
		}
		frames(t, r, 1)
	}
}

// TestFaithfulMazes: each of level 25's mazes can be finished in one life (the
// sticks are level25.py's FINISH), behind its curtain, the third with its guards.
func TestFaithfulMazes(t *testing.T) {
	for _, m := range []struct {
		lives  byte
		bombs  int
		guards int
		steps  string
	}{
		{3, 11, 0, ".9 r8 .12 r44 .12 l96 .12 l64 .12 L4 .12 u12 .20 L4 .4 u12 .76 l32 .12 l20 .12 r20 .12 u44 .12 R4 .12 l12 .24 R4 .20 r12 " +
			".76 l20 .12 l44 .12 r64 .12 R4 .12 l12 .68 R4 .4 r40 .12 R4 .72 R4 .20 r40 .12 R4 .12 u40 .12 l8 .12 d64 .12 d12 .12 L4 " +
			".44 u12 .20 r8 .12 r12 .84 L4 .88 R4 .36 u12 .56 l8 .12 L4 .20 l40 .16 l64 .12 L4 .20 l40 .60"},
		{5, 10, 0, ".9 r8 .12 r44 .12 l4 .12 l32 .12 l128 .12 L4 .52 l12 .12 l64 .12 r4 .12 r64 .12 R4 .20 r40 .12 R4 .28 r40 .12 L4 .20 r40 " +
			".16 L4 .92 l4 .4 L4 .84 u44 .12 L4 .28 l40 .12 l32 .12 R4 .20 u12 .12 R4 .28 r12 .24 R4 .36 r12 .12 R4 .28 r40 .16 R4 " +
			".44 l40 .12 l12 .84 R4 .80 r44 .12 R4 .60 r40 .12 L4 .20 u12 .12 L4 .20 l12 .60"},
		{6, 11, 1, ".9 r8 .12 l4 .12 l128 .12 l4 .12 r4 .12 L4 .168 l8 .12 L4 .64 l32 .12 r12 .12 u32 .12 u44 .12 R4 .44 r12 .12 r32 .12 r4 " +
			".12 l44 .12 L4 .36 L4 .36 r8 .12 d180 .12 d64 .12 R4 .60 L4 .56 d64 .12 d8 .12 l12 .12 r8 .12 u44 .12 R4 .44 R4 .116 U4 " +
			".108 r12 .12 R4 .52 r128 .12 R4 .64 L4 .52 d64 .12 d20 .12 R4 .56 L4 .56 d8 .12 d64 .12 l32 .12 L4 .76 l12 .12 l8 .60"},
	} {
		g := finishWith(t, 25, m.lives, m.steps).Game
		if l := g.cartLevel(); len(l.Shapes.Bombs) != m.bombs || len(l.Hazards) != m.guards {
			t.Errorf("with %d lives: %d bombs, %d hazards, want %d and %d", m.lives, len(l.Shapes.Bombs), len(l.Hazards), m.bombs, m.guards)
		}
	}
}

// TestCurtain: level 25 shows its curtain alone until the player goes by: then
// what's behind it, which they touch, stays shown, through their deaths too.
func TestCurtain(t *testing.T) {
	c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	var in [2]input.Controller
	r := startLevel(t, c, &in, LevelPlay{Level: 25, Speed: 4, Lives: 3})
	p := r.Game.field.(*pixelField)
	off := func() (n int) {
		curtain, _ := p.shapes.BuildCurtain()
		for y := range p.pix {
			for x := range p.pix[y] {
				if p.pix[y][x] != curtain[y][x] {
					n++
				}
			}
		}
		return n
	}
	if n := off(); n != 0 {
		t.Errorf("%d pixels aren't the curtain's before the player's there", n)
	}
	untilAppeared(t, r)
	in[0].Right = true
	frames(t, r, 40)
	in[0].Right = false
	frames(t, r, 12)
	was := off()
	if was == 0 {
		t.Fatal("the player shows nothing")
	}
	if g := r.Game; g.Jumpman.Fall.Falling || g.Jumpman.signedY() != 159 {
		t.Errorf("the player's at Y %d, falling %v: want them on the hidden floor", g.Jumpman.signedY(), g.Jumpman.Fall.Falling)
	}
	r.Game.startFall()
	for n := 0; r.Game.Players.Cur().Lives == 3; n++ {
		if n > 1500 {
			t.Fatal("the death never ends")
		}
		frames(t, r, 1)
	}
	frames(t, r, 60) // into the next life
	if n := off(); n < was {
		t.Errorf("%d pixels are shown after a death, %d before", n, was)
	}
}

// TestFaithfulHidden: level 28 can be finished in one life (the sticks are
// level28.py's FINISH).
func TestFaithfulHidden(t *testing.T) {
	finish(t, 28, "d28 r56 R4 .56 R4 .56 d64 r12 l164 L4 .56 l28 L4 .56 l28 d64 l4 u128 r100 R4 .56 R4 .56 l28 R4 .56 r64 u64 L4 .56 R4 .56 U4 "+
		".56 r12 l12 L4 .56 l48 L4 .72 L4 .56 l48 L4 .56 l12 R4 .56 r64 l64")
}

// TestFaithfulElevator: level 29 can be finished in one life with its lift, the
// only way to and from the floor's bombs but the ropes up at the sides: down it from
// the fourth girder, across it at the bottom and again at the top.
func TestFaithfulElevator(t *testing.T) {
	finish(t, 29, "l15 d64 l40 .8 l32 d64 r32 .8 r40 d64 l40 .8 l32 d64 r32 .8 l52 .44 R4 r60 .20 r56 .505 R4 .252 L4 .90 l57 .8 r72 .569 "+
		"R4 .52 R4 .70 r61 .8 r48 .40 L4 l60 .20 d4 l28 .8 r56 .36 L4 l60 .20 d4 l28 .8 r56 .36 L4 l60 .20 d4 l28 .8 r56 .36 L4 "+
		"l60 .20 d4 l28 .8 r56 .44 l4 .40 r8 L4 .60 l8 L4 .60 l28 .405 L4 .48 L4 .70 l45 L4 .60")
}

// TestHide: level 28's bombs hide the bombs and the girders in turn, both still
// touched as ever; all shows as the player falls, through the death and into the
// next life, until the next bomb, which hides what's due, and as the level ends.
func TestHide(t *testing.T) {
	c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	c.Levels[27].Bullets = 0
	var in [2]input.Controller
	r := startLevel(t, c, &in, LevelPlay{Level: 28, Speed: 4, Lives: 3})
	untilAppeared(t, r)
	p := r.Game.field.(*pixelField)
	look := func(what string, girders, bombs bool) {
		t.Helper()
		if g, l, b := p.shown[2] != 1, p.shown[4] != 1, p.shown[8] != 1; g != girders || !l || b != bombs {
			t.Errorf("%s: girders %v, ladders %v, bombs %v shown; want %v, true, %v", what, g, l, b, girders, bombs)
		}
	}
	take := func(i int) {
		t.Helper()
		b, left := p.shapes.Bombs[i], r.Game.BombsLeft
		r.Game.Jumpman.X, r.Game.Jumpman.Y = byte(b.X-2), byte(b.Y-5)
		frames(t, r, 5)
		if r.Game.BombsLeft != left-1 || r.Game.Jumpman.Fall.Falling {
			t.Fatalf("bomb %d: %d left of %d, falling %v", i+1, r.Game.BombsLeft, left, r.Game.Jumpman.Fall.Falling)
		}
	}
	look("at the start", true, true)
	take(0)
	look("1 bomb taken", true, false)
	take(3)
	look("2 taken", false, true)
	take(4)
	look("3 taken", true, false)
	frames(t, r, 60)
	look("a second on", true, false)
	r.Game.Jumpman.X, r.Game.Jumpman.Y = 164, 140 // no bomb below
	r.Game.startFall()
	frames(t, r, 2)
	look("falling", true, true)
	for n := 0; r.Game.Players.Cur().Lives == 3; n++ {
		if n > 1500 {
			t.Fatal("the death never ends")
		}
		frames(t, r, 1)
	}
	frames(t, r, 60)
	look("the next life", true, true)
	take(5)
	look("4 taken", false, true)
	r.Game.Jumpman.Atari.EndTick = atariEndTicks
	p.frame()
	look("the level ending", true, true)
}

// TestVariants: level 25 is one of three mazes, by the lives left as the level
// before is over, its bonus life not counted, and stays the same through deaths.
// With several players the last turn on level 24 picks for all, as in the
// original, the first maze if it ends in their last death; level 26 follows any.
func TestVariants(t *testing.T) {
	c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	vs := c.Levels[24].Variants
	if len(vs) != 3 {
		t.Fatalf("%d variants, want 3", len(vs))
	}
	which := func(g *Game) int {
		for i := range vs {
			if g.cartLevel() == &vs[i].Level {
				return i + 1
			}
		}
		return 0
	}
	for lives, want := range map[byte]int{1: 1, 3: 1, 4: 2, 5: 2, 6: 3, 9: 3} {
		r := startLevel(t, c, new([2]input.Controller), LevelPlay{Level: 25, Speed: 4, Lives: lives})
		g := r.Game
		if got := which(g); got != want || g.Level != 25 {
			t.Errorf("started with %d lives: variant %d of level %d, want %d of 25", lives, got, g.Level, want)
		}
		if lives == 1 {
			continue
		}
		untilAppeared(t, r)
		g.startFall()
		for n := 0; g.Players.Cur().Lives == lives; n++ {
			if n > 1500 {
				t.Fatal("the death never ends")
			}
			frames(t, r, 1)
		}
		frames(t, r, 60)
		if got := which(g); got != want {
			t.Errorf("after a death from %d lives: variant %d, want still %d", lives, got, want)
		}
	}

	c.Levels = append(c.Levels[:25:25], c.Levels[0])
	for _, tt := range []struct {
		name  string
		lives []byte // each player's on level 24, 0 for one out before it
		dies  []bool // those who lose their last life on level 24
		want  int
	}{
		{"the last's 6, not the first's 3", []byte{3, 6}, []bool{false, false}, 3},
		{"the last's 3, before a bonus life", []byte{6, 3}, []bool{false, false}, 1},
		{"the last's 5, before a bonus life", []byte{9, 1, 5}, []bool{false, false, false}, 2},
		{"the last dies out", []byte{6, 1}, []bool{false, true}, 1},
		{"the first dies out", []byte{1, 6}, []bool{true, false}, 3},
		{"the last was out before", []byte{4, 0}, []bool{false, false}, 2},
	} {
		var in [2]input.Controller
		r := startLevel(t, c, &in, LevelPlay{Level: 24, Speed: 4, Lives: 4, Game: true})
		g := r.Game
		g.Players.Count = byte(len(tt.lives))
		for i, l := range tt.lives {
			g.Players.All[i] = Player{Speed: 4, Lives: l, Score: 9900}
		}
		turn := func(level, player int) {
			t.Helper()
			for n := 0; int(g.Level) != level || int(g.Players.Current) != player; n++ {
				if n > 5000 {
					t.Fatalf("%s: level %d, player %d never comes: at level %d, player %d", tt.name, level, player+1, g.Level, g.Players.Current+1)
				}
				in[0].FireLeft = n%8 < 4 // past the high scores
				frames(t, r, 1)
			}
			in[0].FireLeft = false
			if level < 26 {
				untilAppeared(t, r)
				frames(t, r, 20)
			}
		}
		for i, l := range tt.lives {
			if l == 0 {
				continue
			}
			turn(24, i)
			if !tt.dies[i] {
				g.BombsLeft = 0
				continue
			}
			g.startFall()
			for n := 0; g.Players.All[i].Lives != 0; n++ {
				if n > 1500 {
					t.Fatal("the death never ends")
				}
				frames(t, r, 1)
			}
		}
		for i, l := range tt.lives {
			if l == 0 || tt.dies[i] {
				continue
			}
			turn(25, i)
			if got := which(g); got != tt.want {
				t.Errorf("%s: player %d has variant %d, want %d", tt.name, i+1, got, tt.want)
			}
			if got := g.Players.Cur().Lives; got != l+1 {
				t.Errorf("%s: player %d has %d lives on level 25, want %d, one for the bonus", tt.name, i+1, got, l+1)
			}
			g.BombsLeft = 0
		}
		first := 0
		for tt.lives[first] == 0 || tt.dies[first] {
			first++
		}
		turn(26, first)
	}
}

// TestFaithfulJungle: level 24 can be finished in one life (the sticks are
// level24.py's FINISH), and the two bombs on the ropes up at the sides leave
// them whole.
func TestFaithfulJungle(t *testing.T) {
	r := finish(t, 24, ".9 u20 .8 u96 .8 l8 R4 .68 l8 L4 .68 l8 R4 .68 d96 .8 l20 L4 .68 l8 L4 .74 r8 L4 .68 l8 .116 r8 .8 r44 .8 d160 .8 r20 R4 "+
		".68 r20 R4 .68 R4 .68 L4 .68 L4 .68 u20 .8 l8 .8 l20 R4 .68 d20 .8 r44 R4 .68 l8 .8 r20 R4 .140 l8 L4 .128 L4 .80 r20 R4 "+
		".68 r8 L4 .68 l44 L4 .68 l44 L4 .68 l44 .8 l44 R4 .68 r44 R4 .68 r20 .8 d160 .8 u8 .8 l8 R4 .92 U4 .100 l8 U4 .92 l20 U4 "+
		".92 R4 .72 r8 .8 d160 .8 l20 L4 .68 l20 L4 .68 l8 L4 .68 l20 L4 .172 r8 .16 r44 R4 .60")
	touch := r.Game.field.(*pixelField).touch
	for _, x := range []int{6, 152} { // the ropes, in the original's pixels
		for y := 52; y < 84; y++ {
			if touch.At(x, 2*y) == 0 && touch.At(x+1, 2*y) == 0 {
				t.Errorf("the rope at %d has a gap at line %d", x, y)
			}
		}
	}
}

// TestFaithfulGunmen: level 26 can be finished in one life, its gunmen after the
// player (the sticks are level26.py's FINISH), with fire never jumping; and one
// who stands still where it starts is shot.
func TestFaithfulGunmen(t *testing.T) {
	finish(t, 26, ".60 d64 r32 d128 .4 L132 l36 .4 d64 L24 l32 d64 .24 L20 l48 .20")

	c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	var in [2]input.Controller
	r := startLevel(t, c, &in, LevelPlay{Level: 26, Speed: 4, Lives: 4})
	untilAppeared(t, r)
	g := r.Game
	y := g.Jumpman.Y
	in[0] = input.Controller{FireLeft: true}
	for i := 0; !g.Jumpman.Fall.Falling; i++ {
		if g.Jumpman.Y != y {
			t.Fatal("fire jumps")
		}
		if i == 2000 {
			t.Fatal("standing still, the player isn't shot")
		}
		frames(t, r, 1)
	}
	if len(g.rules.dots()) == 0 {
		t.Error("the shot doesn't show")
	}
}

// TestFaithfulSeekers: level 27 can be finished in one life, its robots after
// the player (the sticks are level27.py's FINISH), which way they look being the
// game's own random numbers: the same each time, but the route is for these.
func TestFaithfulSeekers(t *testing.T) {
	finish(t, 27, ".4 u24 L4 .56 l24 L4 .56 l24 L4 .56 L4 .56 r24 u12 L4 .56 r100 r44 R4 .56 r4 r100 L4 .56 d64 R4 .56 l44 d64 r4 l44 L4 .56 l28 l12 r64 d100 d100 r12 R4 .56 l4 R4 "+
		".56 u12 u4 l28 l12 r4 d4 r28 d4 u28 .16 u4 l4 L4 .56 u12 l64 R4 .56 r64 L4 .56 d100 r28 d64 l28 r4 L4 .56 l4 L4 .56 l28 r4 L4 .56 l48 L4 .56 R4 .56 r12 u64 l48")
}

// TestAtariJoltBomb: while a bounce's jolt has the playfield 2 lines up, what
// the Atari's player touches is that much lower: a bomb their body's top just
// reaches isn't touched.
func TestAtariJoltBomb(t *testing.T) {
	c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	var in [2]input.Controller
	r := startLevel(t, c, &in, LevelPlay{Level: 20, Speed: 4, Lives: 4})
	untilAppeared(t, r)
	g := r.Game
	p := g.field.(*pixelField)
	j := &g.Jumpman
	// Bomb (36,66), lines 132-137, as in the original's run that found it.
	j.Atari.Clock, j.Atari.Picture = 38, 19
	j.X = byte(atariX(38))
	j.Atari.ShownX = j.X
	for _, tt := range []struct {
		y    byte
		jolt bool
		want bool
	}{{135, false, true}, {135, true, false}, {133, true, true}} {
		j.Y, j.Atari.Jolt = tt.y, tt.jolt
		g.atariLook(p)
		if got := j.Atari.Body&touchBomb != 0; got != tt.want || tt.want != (p.atariTakeBomb() >= 0) {
			t.Errorf("at Y %d, jolt %v: a bomb touched %v, want %v", tt.y, tt.jolt, got, tt.want)
		}
	}
}

// TestAtariDyingBomb: a bomb the Atari's player touches as they lie dead is
// taken, and the last ends the level, no life lost.
func TestAtariDyingBomb(t *testing.T) {
	c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, last := range []bool{false, true} {
		var in [2]input.Controller
		r := startLevel(t, c, &in, LevelPlay{Level: 16, Speed: 4, Lives: 4})
		untilAppeared(t, r)
		g := r.Game
		g.Jumpman.X, g.Jumpman.Y = 90, 165 // by the bomb at 98, 164
		g.Jumpman.Atari.Dead = true
		if last {
			g.BombsLeft = 1
		}
		left := g.BombsLeft
		frames(t, r, 20)
		if g.Players.Cur().Score != 100 || g.BombsLeft != left-1 || last != (r.Outcome() == Completed) || g.Players.Cur().Lives != 4 {
			t.Errorf("last %v: score %d, %d bombs left of %d, %d lives, %v", last, g.Players.Cur().Score, g.BombsLeft, left, g.Players.Cur().Lives, r.Outcome())
		}
	}
}

// TestFaithfulBullets: level 11 can be finished in one life with its
// runaways and its two bullets on, the bullets shown over the playfield, in
// the original's colour. (The route was searched for; r24 holds the
// stick right for 24 frames, .24 leaves it.)
func TestFaithfulBullets(t *testing.T) {
	c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	var in [2]input.Controller
	r := startLevel(t, c, &in, LevelPlay{Level: 11, Speed: 4, Lives: 4})
	untilAppeared(t, r)
	g := r.Game
	most, sat := 0, g.BombsLeft
	for _, s := range strings.Fields("d16 .92 r96 .56 r20 u140 u100 u44 u44 l124 .88 r88 u124 d24 d16 r68 l120 .36 u136 r64 u100 u136 " +
		"l96 l128 .140 r44 d68 r64 l64 d80 r100 .76 u124 r72 l88 d108 d84 d140 u108 d40 u80 r112 l44 l44 " +
		".76 l52 u28 u48 l56 r116 r92 r132 u112") {
		n, _ := strconv.Atoi(s[1:])
		in[0] = input.Controller{Left: s[0] == 'l', Right: s[0] == 'r', Up: s[0] == 'u', Down: s[0] == 'd'}
		for ; n > 0 && r.Outcome() == Playing; n-- {
			frames(t, r, 1)
			if g.Players.Cur().Lives != 4 || g.Jumpman.Atari.Dead {
				t.Fatalf("killed at %s, %d bombs left", s, g.BombsLeft)
			}
			most = max(most, len(g.Screen.Dots))
			for _, d := range g.Screen.Dots {
				if d.Width != 3 || d.Height != 2 || d.Colour != 13 {
					t.Fatalf("a bullet shows as %+v", d)
				}
			}
		}
	}
	if r.Outcome() != Completed || sat != 12 || most != 2 {
		t.Errorf("outcome %v, %d bombs left of %d, %d bullets at most, want 2", r.Outcome(), g.BombsLeft, sat, most)
	}
}

func TestFaithfulFlames(t *testing.T) {
	c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	c.Levels[9].Bullets = 0
	for _, tt := range []struct{ name, steps, want string }{
		{"one", "ju w60 D37 U5", "U5 X=123 Y=5 bombs=14"},
		{"same place", "ju w60 ju w60 D37 U5", "U5 X=123 Y=5 bombs=14"},
		{"right", "ju w60 R125 ju w60 L123 D37 U5", "U5 X=123 Y=5 bombs=14"},
		{"left", "ju w60 L121 ju w60 R123 D37 U5", "U5 X=123 Y=5 bombs=14"},
		{"two beside", "L119 ju w60 R127 ju w60 L123 D37 U5", "U5 X=123 Y=5 bombs=14"},
		{"two off the ladder", "L117 ju w60 L115 ju w60 L108", "L108 X=108 Y=5 bombs=13"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var in [2]input.Controller
			r := startLevel(t, c, &in, LevelPlay{Level: 10, Speed: 3, Lives: 4})
			untilAppeared(t, r)
			lines := route(t, r, &in, tt.steps, nil)
			if got := lines[len(lines)-1]; got != tt.want {
				t.Fatalf("the route ends %q, want %q:\n%s", got, tt.want, strings.Join(lines, "\n"))
			}
			if tt.name != "one" {
				return
			}
			pix := r.Game.field.(*pixelField).pix
			for i, hole := range []string{"000...000", "000...000", "...000...", "...000...", "000...000", "000...000"} {
				for dx, h := range hole {
					if h == '0' && pix[16+i][123+dx] != 0 {
						t.Errorf("the pixel at %d,%d isn't burnt", 123+dx, 16+i)
					}
				}
			}
		})
	}
}

// TestFloorBounces: level 10's floor bomb under the bump that taking bomb
// 11 draws, as in JM, is taken only as the player dies. Stepping off the
// bump's right end, the player falls on to the floor and, with
// Rules.FloorBounces, bounces off it: to the left, over the bomb, which
// is taken, right or straight down, sinking into the floor to the bottom
// of the play area. Without the rule the fall ends on the floor.
func TestFloorBounces(t *testing.T) {
	for _, tt := range []struct {
		rule  bool
		dir   byte // the bounce forced
		bombs byte // left after the death
		y     byte // where the player lies dead
	}{
		{true, 1, 13, bottomY + 2},
		{true, 2, 12, bottomY + 2},
		{true, 3, 13, bottomY + 2},
		{false, 2, 13, 159},
	} {
		t.Run(fmt.Sprint("rule ", tt.rule, " bounce ", tt.dir), func(t *testing.T) {
			c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
			if err != nil {
				t.Fatal(err)
			}
			c.Rules.FloorBounces = tt.rule
			c.Levels[9].Bullets = 0
			var in [2]input.Controller
			r := startLevel(t, c, &in, LevelPlay{Level: 10, Speed: 3, Lives: 4})
			untilAppeared(t, r)
			if lines := route(t, r, &in, "D159 L85 L45", nil); lines[len(lines)-1] != "L45 X=45 Y=151 bombs=13" {
				t.Fatalf("the route to the bump:\n%s", strings.Join(lines, "\n"))
			}
			g := r.Game
			j := &g.Jumpman
			in[0] = input.Controller{Right: true}
			for i := 0; !j.Fall.Falling; i++ {
				if i > 100 {
					t.Fatal("no fall off the bump's right end")
				}
				frames(t, r, 1)
			}
			in[0] = input.Controller{}
			if j.X != 66 { // as the original's, traced
				t.Fatalf("the fall starts at X %d, want 66", j.X)
			}
			lives := g.Players.Cur().Lives
			var y byte
			bounced := false
			for i := 0; g.Players.Cur().Lives == lives; i++ {
				if i > 600 {
					t.Fatal("no life lost")
				}
				if j.Fall.Falling {
					y = j.Y
					bounced = bounced || j.Fall.BounceDir != 0
					g.Rand = randFor(tt.dir)
				}
				frames(t, r, 1)
			}
			if g.BombsLeft != tt.bombs || y != tt.y || bounced != tt.rule {
				t.Errorf("bombs left %d, dead at Y %d, bounced %v; want %d, %d, %v", g.BombsLeft, y, bounced, tt.bombs, tt.y, tt.rule)
			}
		})
	}
}

// randFor is a random number state whose next number picks bounce dir
// (START_BOUNCE).
func randFor(dir byte) rand.Rand {
	for s := rand.Rand(1); ; s++ {
		n := s
		if n.Next()&3 == dir {
			return s
		}
	}
}

// TestAtariDying: the pictures of the Atari 800 Jumpman's player lying dead
// go on from death to death, so that four in a row differ (the original's, measured with die on levels 11-14; the last
// tick's picture, a frame there, isn't seen here). They go on in a new game,
// from the deaths of a level without that player, and with 303 frames to a
// death all the same.
func TestAtariDying(t *testing.T) {
	c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	var in [2]input.Controller
	start := func(level byte) *Runner {
		in = [2]input.Controller{}
		r := startLevel(t, c, &in, LevelPlay{Level: level, Speed: 4, Lives: 9})
		untilAppeared(t, r)
		return r
	}
	// die is a death: its pictures' first and last frames, and how many
	// frames of them there are.
	die := func(r *Runner) string {
		g := r.Game
		var seen []byte
		lives := g.Players.Cur().Lives
		g.startFall()
		for n := 0; g.Players.Cur().Lives == lives; n++ {
			if n > 1500 {
				t.Fatal("the death never ends")
			}
			frames(t, r, 1)
			if p := g.Jumpman.Atari.Picture; p >= atariDead && g.Players.Cur().Lives == lives {
				seen = append(seen, '0'+p-atariDead)
			}
		}
		frames(t, r, 60) // into the next life
		if len(seen) < 16 {
			return string(seen)
		}
		return fmt.Sprintf("%s..%s %d", seen[:9], seen[len(seen)-5:], len(seen))
	}
	want := []string{"001111000..11100 256", "111100001..10000 256", "000000111..00011 256", "000011110..01111 256"}
	for _, level := range []byte{11, 14} {
		r := start(level)
		for i := range 5 {
			if got := die(r); got != want[i%4] {
				t.Errorf("level %d, death %d: %s, want %s", level, i+1, got, want[i%4])
			}
		}
		in[0].Keys[input.KeyStar] = true
		frames(t, r, 10)
		in[0].Keys[input.KeyStar] = false
		untilAppeared(t, r)
		if got := die(r); got != want[1] {
			t.Errorf("level %d, the first death of the next game: %s, want %s", level, got, want[1])
		}
	}

	r := start(10)
	die(r)
	was := r.Game.Jumpman.Atari
	r = start(11)
	r.Game.Jumpman.Atari.DyingTick, r.Game.Jumpman.Atari.DyingTurn = was.DyingTick, was.DyingTurn
	if got := die(r); got != want[1] {
		t.Errorf("after a death on level 10: %s, want %s", got, want[1])
	}
}
