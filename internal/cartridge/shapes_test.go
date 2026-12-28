package cartridge

import (
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"jumpman/internal/data"
	"jumpman/internal/pixel"
)

// pixelTest is the hand-written test cartridge drawn in pixels.
func pixelTest(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("testdata/pixel-test.json")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestShapes: a level drawn in pixels reads into its shapes, stamps and
// bombs, an empty map, its bombs' cells, and the columns of its ladder
// and wavy line, where the player is centred on them.
func TestShapes(t *testing.T) {
	c, err := Parse([]byte(pixelTest(t)))
	if err != nil {
		t.Fatal(err)
	}
	l := c.Levels[0]
	s := l.Shapes
	if s == nil {
		t.Fatal("no shapes")
	}
	if len(s.Shapes) != 4 || s.Bomb.Name != "bomb" || len(s.Draw) != 4 || len(s.Bombs) != 4 {
		t.Fatalf("%d shapes, bomb %q, %d stamps, %d bombs", len(s.Shapes), s.Bomb.Name, len(s.Draw), len(s.Bombs))
	}
	if g := s.Draw[0]; g.Shape.Name != "girder" || g.Count != 32 || g.DX != 8 || g.Shape.Rows[2][0] != pixel.Clear || g.Shape.Rows[2][1] != 2 {
		t.Errorf("the floor stamp is %+v", g)
	}
	if e := s.Bombs[2].Event; len(e) != 1 || !e[0].Erase || e[0].Count != 2 {
		t.Errorf("the third bomb's event is %+v", e)
	}
	if l.Map[0] != strings.Repeat(" ", 32) {
		t.Errorf("the map isn't empty: %q", l.Map[0])
	}
	if want := []data.Bomb{{Row: 20, Col: 2}, {Row: 19, Col: 27}, {Row: 13, Col: 10}, {Row: 13, Col: 20}}; !reflect.DeepEqual(l.Bombs, want) {
		t.Errorf("bombs %v, want %v", l.Bombs, want)
	}
	if !slices.Equal(l.LadderColumns, []byte{123}) || !slices.Equal(l.WavyColumns, []byte{63}) {
		t.Errorf("ladder columns %v, wavy %v: want [123], [63]", l.LadderColumns, l.WavyColumns)
	}
	b := s.Build()
	if b[170][0] != 2 || b[172][0] != 0 || b[164][19] != 8 || b[106][123] != 4 {
		t.Error("the level isn't drawn as its stamps say")
	}
}

// TestShapesRoundTrip: a level drawn in pixels writes and reads back as
// it was.
func TestShapesRoundTrip(t *testing.T) {
	c, err := Parse([]byte(pixelTest(t)))
	if err != nil {
		t.Fatal(err)
	}
	b, err := Encode(c.Title, c.Levels)
	if err != nil {
		t.Fatal(err)
	}
	back, err := Parse(b)
	if err != nil {
		t.Fatalf("%v\n%s", err, b)
	}
	if !reflect.DeepEqual(back.Levels, c.Levels) {
		t.Errorf("read back differently:\n%s", b)
	}
}

// TestShapesColours: "colours" shows colours as others, leaving the
// pixels, and so what the player touches, as they are; it writes and
// reads back.
func TestShapesColours(t *testing.T) {
	c, err := Parse([]byte(strings.Replace(pixelTest(t), `"shapes": {`, `"shapes": {"colours": {"2": "4", "4": "a"},`, 1)))
	if err != nil {
		t.Fatal(err)
	}
	s := c.Levels[0].Shapes
	if s.Shown == nil || s.Shown[2] != 4 || s.Shown[4] != 10 || s.Shown[8] != 8 {
		t.Fatalf("shown as %v", s.Shown)
	}
	if b := s.Build(); b[170][0] != 2 || b[106][123] != 4 {
		t.Error("the pixels' colours changed")
	}
	b, err := Encode(c.Title, c.Levels)
	if err != nil {
		t.Fatal(err)
	}
	back, err := Parse(b)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(back.Levels, c.Levels) {
		t.Errorf("read back differently:\n%s", b)
	}
}

// TestShapesCycle: "cycle" shows a colour in each of its colours in
// turn, every frame if "frames" is left out; it writes and reads back.
func TestShapesCycle(t *testing.T) {
	c, err := Parse([]byte(strings.Replace(pixelTest(t), `"shapes": {`, `"shapes": {"cycle": {"colour": "8", "shown": "adc"},`, 1)))
	if err != nil {
		t.Fatal(err)
	}
	want := &pixel.Cycle{Colour: 8, Shown: []byte{10, 13, 12}, Frames: 1}
	if got := c.Levels[0].Shapes.Cycle; !reflect.DeepEqual(got, want) {
		t.Fatalf("cycle %+v, want %+v", got, want)
	}
	b, err := Encode(c.Title, c.Levels)
	if err != nil {
		t.Fatal(err)
	}
	back, err := Parse(b)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(back.Levels, c.Levels) {
		t.Errorf("read back differently:\n%s", b)
	}
}

// TestShapesHide: "hide" is groups of colours; it writes and reads back.
func TestShapesHide(t *testing.T) {
	with := func(s, hide string) string {
		return strings.Replace(s, `"draw": [`, `"hide": [`+hide+`], "draw": [`, 1)
	}
	good := atariTest(t)
	c, err := Parse([]byte(with(good, `"8", "24"`)))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := c.Levels[0].Shapes.Hide, [][]byte{{8}, {2, 4}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("hide %v, want %v", got, want)
	}
	b, err := Encode(c.Title, c.Levels)
	if err != nil {
		t.Fatal(err)
	}
	back, err := Parse(b)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(back.Levels, c.Levels) {
		t.Errorf("read back differently:\n%s", b)
	}
	for _, tt := range []struct{ file, want string }{
		{with(good, `"8"`), `"hide" has 1 groups`},
		{with(good, `"8", ""`), `group 2 is empty`},
		{with(good, `"8", "0"`), `hex digits 1-F`},
		{with(good, `"8", "28"`), `colour 8 twice`},
		{with(strings.Replace(good, `"draw": [`, `"cycle": {"colour": "8", "shown": "ad"}, "draw": [`, 1), `"8", "2"`), `which "cycle" shows`},
		{with(pixelTest(t), `"8", "2"`), `"hide" takes "atari_player"`},
	} {
		if _, err := Parse([]byte(tt.file)); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("got %v, want an error with %q", err, tt.want)
		}
	}
}

// TestShapesWideFeet: "wide_feet" and "ladder_rails" set the level's; it writes
// and reads back.
func TestShapesWideFeet(t *testing.T) {
	c, err := Parse([]byte(strings.Replace(pixelTest(t), `"shapes": {`, `"shapes": {"wide_feet": true, "ladder_rails": true,`, 1)))
	if err != nil {
		t.Fatal(err)
	}
	if s := c.Levels[0].Shapes; !s.WideFeet || !s.LadderRails {
		t.Fatal("WideFeet or LadderRails isn't set")
	}
	b, err := Encode(c.Title, c.Levels)
	if err != nil {
		t.Fatal(err)
	}
	back, err := Parse(b)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(back.Levels, c.Levels) {
		t.Errorf("read back differently:\n%s", b)
	}
}

// bombDrawn is the end of the test level's first bomb's event, for a
// bomb shape stamp to go after.
const bombDrawn = `{"shape": "girder", "x": 16, "y": 140, "count": 3, "dx": 8}`

// hiddenTest is the test level with its 4th bomb hidden, drawn by the
// 1st bomb's event.
func hiddenTest(t *testing.T) string {
	t.Helper()
	s := strings.Replace(pixelTest(t), `{"x": 160, "y": 108}`, `{"x": 160, "y": 108, "hidden": true}`, 1)
	return strings.Replace(s, bombDrawn, bombDrawn+`, {"shape": "bomb", "x": 160, "y": 108}`, 1)
}

// TestShapesHidden: a hidden bomb isn't drawn as the level starts; the
// event of the bomb that draws it does. It writes and reads back. A
// hidden bomb drawn twice, or by itself, is refused.
func TestShapesHidden(t *testing.T) {
	c, err := Parse([]byte(hiddenTest(t)))
	if err != nil {
		t.Fatal(err)
	}
	s := c.Levels[0].Shapes
	if !s.Bombs[3].Hidden || s.Bombs[0].Hidden || len(c.Levels[0].Bombs) != 4 {
		t.Fatalf("bombs %+v", s.Bombs)
	}
	b := s.Build()
	if b[110][162] == 8 {
		t.Error("the hidden bomb is drawn as the level starts")
	}
	if b[166][18] != 8 {
		t.Error("the first bomb isn't drawn")
	}
	s.DrawEvent(b, 0)
	if b[110][162] != 8 {
		t.Error("the first bomb's event doesn't draw the hidden bomb")
	}
	enc, err := Encode(c.Title, c.Levels)
	if err != nil {
		t.Fatal(err)
	}
	back, err := Parse(enc)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(back.Levels, c.Levels) {
		t.Errorf("read back differently:\n%s", enc)
	}
	twice := strings.Replace(hiddenTest(t), `{"x": 216, "y": 150}`, `{"x": 216, "y": 150, "draw": [{"shape": "bomb", "x": 160, "y": 108}]}`, 1)
	if _, err := Parse([]byte(twice)); err == nil || !strings.Contains(err.Error(), "hidden bomb 4 is drawn by bombs 1 and 2") {
		t.Errorf("drawn twice: got %v", err)
	}
	itself := strings.Replace(pixelTest(t), `{"x": 160, "y": 108}`, `{"x": 160, "y": 108, "hidden": true, "draw": [{"shape": "bomb", "x": 160, "y": 108}]}`, 1)
	if _, err := Parse([]byte(itself)); err == nil || !strings.Contains(err.Error(), "bomb 4 draws itself") {
		t.Errorf("drawn by itself: got %v", err)
	}
}

// TestShapesErrors: a broken level drawn in pixels is refused, saying
// what's wrong.
func TestShapesErrors(t *testing.T) {
	good := pixelTest(t)
	tests := []struct {
		name, old, new, want string
	}{
		{"map too", `"shapes": {`, `"map": [], "shapes": {`, `both "map" and "shapes"`},
		{"events", `"bullets": 0,`, `"bullets": 0, "events": [],`, `"events" can't be used with "shapes"`},
		{"dark", `"bullets": 0,`, `"bullets": 0, "dark": true,`, `"dark" can't be used with "shapes"`},
		{"bad colour", `".22..22.",`, `".22..2G.",`, `shape "girder": row 3, pixel 7: 'G' isn't a colour`},
		{"ragged", `".22..22.",`, `".22..22",`, `shape "girder": row 3 is 7 pixels wide, row 1 8`},
		{"column", `"column": "ladder"`, `"column": "rope"`, `"column" is "rope"`},
		{"no shape", `{"shape": "girder", "x": 0, "y": 170`, `{"shape": "girdle", "x": 0, "y": 170`, `"draw", stamp 1: there's no shape "girdle"`},
		{"outside", `"count": 32, "dx": 8}`, `"count": 33, "dx": 8}`, `"draw", stamp 1: copy 33 of "girder", at x 256, y 170, goes outside the play area`},
		{"event outside", `"x": 176, "y": 114`, `"x": 176, "y": 171`, `bomb 3, stamp 1: copy 1 of "girder", at x 176, y 171, goes outside`},
		{"no bomb shape", `"bomb": "bomb",`, `"bomb": "girder",`, `the bomb shape "girder" has no red (8) pixel`},
		{"red elsewhere", `"..66....",`, `"..68....",`, `shape "wavy" has red (8) pixels`},
		{"bomb outside", `{"x": 216, "y": 150}`, `{"x": 250, "y": 150}`, `bomb 2 at x 250, y 150: its shape goes outside`},
		{"bombs overlap", `{"x": 216, "y": 150}`, `{"x": 20, "y": 160}`, `bomb 2 at x 20, y 160 overlaps bomb 1`},
		{"colours", `"shapes": {`, `"shapes": {"colours": {"2": "G"},`, `"colours": "2": "G" should be colours`},
		{"cycle colour", `"shapes": {`, `"shapes": {"cycle": {"colour": "0", "shown": "A"},`, `"cycle": "colour" is "0"`},
		{"cycle empty", `"shapes": {`, `"shapes": {"cycle": {"colour": "8", "shown": ""},`, `"cycle": "shown" has 0 colours`},
		{"cycle shown", `"shapes": {`, `"shapes": {"cycle": {"colour": "8", "shown": "A0"},`, `"cycle": "shown" colour 2 is "0"`},
		{"cycle frames", `"shapes": {`, `"shapes": {"cycle": {"colour": "8", "shown": "A", "frames": 256},`, `"cycle": "frames" is 256`},
		{"hidden bombs", `"bullets": 0,`, `"bullets": 0, "hidden_bombs": 4,`, `"hidden_bombs" is 4`},
		{"hidden, never drawn", `{"x": 160, "y": 108}`, `{"x": 160, "y": 108, "hidden": true}`, `bomb 4 is hidden, and no bomb's "draw" draws it`},
		{"bomb drawn on no hidden one", bombDrawn, bombDrawn + `, {"shape": "bomb", "x": 160, "y": 108}`, `bomb 1 draws the bomb shape at x 160, y 108, where there's no hidden bomb`},
		{"bomb drawn elsewhere", bombDrawn, bombDrawn + `, {"shape": "bomb", "x": 100, "y": 20}`, `bomb 1 draws the bomb shape at x 100, y 20, where there's no hidden bomb`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !strings.Contains(good, tt.old) {
				t.Fatalf("the test's file has no %q", tt.old)
			}
			_, err := Parse([]byte(strings.Replace(good, tt.old, tt.new, 1)))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("got %v, want an error with %q", err, tt.want)
			}
		})
	}
	neither := `{"format": 1, "title": "T", "levels": [{"name": "N", "start": {"x": 1, "y": 1}}]}`
	if _, err := Parse([]byte(neither)); err == nil || !strings.Contains(err.Error(), `no "map" or "shapes"`) {
		t.Errorf("neither map nor shapes: got %v", err)
	}
}

// TestShapesHazards: a level drawn in pixels can have hazards. They're
// told the level in pixels, not as a map, and their sprites count in the
// hardware report.
func TestShapesHazards(t *testing.T) {
	robot := `"hazards": [{"kind": "robots", "robots": [{"x": 200, "y": 159, "groups": [[[-2, 0, 10]]]}]}],`
	c, err := Parse([]byte(strings.Replace(pixelTest(t), `"bullets": 0,`, `"bullets": 0, `+robot, 1)))
	if err != nil {
		t.Fatal(err)
	}
	l := &c.Levels[0]
	if len(l.Hazards) != 1 || l.Sprites.Count != 1 {
		t.Fatalf("hazards %v, sprites %+v: want the robot, 1 sprite", l.Hazards, l.Sprites)
	}
	h := l.HazardLevel()
	if h.Pixels != l.Shapes || h.Pixels == nil {
		t.Error("the hazards aren't told the level's pixels")
	}
	for r, row := range h.Map {
		if strings.TrimSpace(row) != "" {
			t.Errorf("map row %d isn't blank: %q", r, row)
		}
	}
	if len(h.Bombs) != 4 {
		t.Errorf("the hazards are told %d bombs, want 4", len(h.Bombs))
	}
	if r, _ := l.Hardware(); r.Sprites != 2 {
		t.Errorf("the report counts %d sprites on a line, want 2: the player and the robot", r.Sprites)
	}
	tiles, err := Load("cartridges/jm-levels-tiles.json")
	if err != nil {
		t.Fatal(err)
	}
	if tiles.Levels[1].HazardLevel().Pixels != nil {
		t.Error("a level drawn as a map tells its hazards of pixels")
	}
}

// TestReport: the hardware report measures the levels drawn in pixels,
// and only warns: the test level's ladder and wavy line cross its
// platform in 3 colours, as JM's ladders cross its girders, and it reads
// all the same.
func TestReport(t *testing.T) {
	c, err := Parse([]byte(pixelTest(t)))
	if err != nil {
		t.Fatal(err)
	}
	r, ok := c.Levels[0].Hardware()
	if !ok || r.Clash != 6 || r.Sprites != 1 {
		t.Errorf("report %+v, %v: want 6 clashing rows (2 lines of 3 tiles), 1 sprite", r, ok)
	}
	w := c.Warnings()
	if len(w) != 1 || !strings.HasPrefix(w[0], "level 1: 6 rows of tiles have more than 2 colours (x 64, y 116;") {
		t.Errorf("warnings %q", w)
	}
	if !strings.Contains(c.Report(), "level 1, PIXELS:\n  colours: 6 rows") {
		t.Errorf("report:\n%s", c.Report())
	}
	if _, ok := JumpmanJunior.Levels[0].Hardware(); ok {
		t.Error("a tile map is reported")
	}
	if got := JumpmanJunior.Report(); !strings.HasPrefix(got, "no level is drawn in pixels") {
		t.Errorf("the original's report: %q", got)
	}
}

// atariTest is the pixel test cartridge with the Atari's player: "touch"
// on every shape.
func atariTest(t *testing.T) string {
	t.Helper()
	s := strings.Replace(pixelTest(t), `"shapes": {`, `"atari_player": {"ladders": [123], "ropes": [63]}, "shapes": {`, 1)
	s = strings.Replace(s, `"start": {"x": 41, "y": 159}`, `"start": {"x": 24, "y": -11}`, 1)
	n := 0
	for _, touch := range []string{`"2222", "2020"`, `"44....44"`, `"6.", ".6"`, `"0880", "8008"`} {
		i := strings.Index(s[n:], `"pixels": [`)
		if i < 0 {
			t.Fatal("the test's file has too few shapes")
		}
		n += i
		s = s[:n] + `"touch": [` + touch + `], ` + s[n:]
		n += len(touch) + 30
	}
	return s
}

// TestAtariPlayer: "atari_player" and "touch" are read, and written back
// as they were.
func TestAtariPlayer(t *testing.T) {
	c, err := Parse([]byte(strings.NewReplacer(`"bullets": 0`, `"bullets": 4`).Replace(atariTest(t))))
	if err != nil {
		t.Fatal(err)
	}
	l := c.Levels[0]
	if l.Bullets != 4 {
		t.Errorf("%d bullets, want 4", l.Bullets)
	}
	if want := (&AtariPlayer{Ladders: []int{123}, Ropes: []int{63}}); !reflect.DeepEqual(l.AtariPlayer, want) {
		t.Errorf("the player is %+v, want %+v", l.AtariPlayer, want)
	}
	if l.StartY != 256-11 {
		t.Errorf("starts at Y %d, want -11 (245)", l.StartY)
	}
	touch := l.Shapes.BuildTouch()
	// The floor's pieces, 4 clocks each: the one at x 8 is at clocks 0-3,
	// the one at x 240, the last on the playfield, at 155-158.
	for _, tt := range []struct {
		clock, y int
		want     byte
	}{{0, 170, 2}, {3, 171, 2}, {4, 170, 0}, {1, 172, 0}, {0, 174, 0}, {154, 170, 0}, {155, 170, 2}, {158, 170, 2}, {159, 170, 0}} {
		if got := touch.At(tt.clock, tt.y); got != tt.want {
			t.Errorf("the floor at clock %d, line %d touches as %d, want %d", tt.clock, tt.y, got, tt.want)
		}
	}
	b, err := Encode(c.Title, c.Levels)
	if err != nil {
		t.Fatal(err)
	}
	back, err := Parse(b)
	if err != nil {
		t.Fatalf("%v\n%s", err, b)
	}
	if !reflect.DeepEqual(back.Levels, c.Levels) {
		t.Errorf("read back differently:\n%s", b)
	}
}

// TestAtariPlayerErrors: what "atari_player" asks for.
func TestAtariPlayerErrors(t *testing.T) {
	good := atariTest(t)
	for _, tt := range []struct{ name, old, new, want string }{
		{"no touch", `"touch": ["44....44"], `, ``, `so it needs "touch"`},
		{"bomb not red", `"0880", "8008"`, `"0220", "2002"`, `has no red (8) in its "touch"`},
		{"ragged touch", `"2222", "2020"`, `"2222", "202"`, `"touch": row 2 is 3 pixels wide`},
		{"ladder between steps", `"ladders": [123]`, `"ladders": [124]`, `a ladder or rope at X 124`},
		{"start between steps", `"x": 24, "y": -11`, `"x": 25, "y": -11`, `"start" is x 25`},
		{"five bullets", `"bullets": 0`, `"bullets": 5`, `"bullets" is 5: it should be 0-4`},
		{"weaving bullets", `"bullets": 0`, `"bullets": 4, "weave": true`, `"weave" can't be used with "atari_player"`},
		{"start too high", `"x": 24, "y": -11`, `"x": 24, "y": -12`, `"start" is x 24, y -12`},
	} {
		if !strings.Contains(good, tt.old) {
			t.Fatalf("%s: the test's file has no %q", tt.name, tt.old)
		}
		if _, err := Parse([]byte(strings.Replace(good, tt.old, tt.new, 1))); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: got %v, want an error with %q", tt.name, err, tt.want)
		}
	}
	tiles := `{"format": 1, "title": "T", "levels": [{"name": "N", "start": {"x": 0, "y": 1}, "atari_player": {"ladders": [], "ropes": []}, "map": []}]}`
	if _, err := Parse([]byte(tiles)); err == nil || !strings.Contains(err.Error(), "isn't drawn in pixels") {
		t.Errorf("on a level of tiles: got %v", err)
	}
	junior := strings.Replace(pixelTest(t), `"y": 159}`, `"y": -1}`, 1)
	if _, err := Parse([]byte(junior)); err == nil || !strings.Contains(err.Error(), `"start" is x`) {
		t.Errorf("Junior's player above the top: got %v", err)
	}
}

// TestVariants: a level with variants is the one of the lives a game starts with
// until another is asked for, writes and reads back, and is refused with what's
// wrong where it's malformed.
func TestVariants(t *testing.T) {
	c, err := Parse([]byte(atariTest(t)))
	if err != nil {
		t.Fatal(err)
	}
	name := func(l *Level) string { return strings.Trim(l.Name.Chars, "\x75 ") }
	some := func(names ...string) (vs []Variant) {
		for i, n := range names {
			l := c.Levels[0]
			l.Name.Chars = strings.Replace(l.Name.Chars, "PIXELS", n, 1)
			l.Name.Col = (32 - len(l.Name.Chars)) / 2
			vs = append(vs, Variant{UpTo: 3 + 2*i, Level: l})
		}
		vs[len(vs)-1].UpTo = 0
		return vs
	}
	b, err := Encode("T", []Level{{Variants: some("FEW", "SOME", "MANY")}})
	if err != nil {
		t.Fatal(err)
	}
	back, err := Parse(b)
	if err != nil {
		t.Fatalf("%v\n%s", err, b)
	}
	if len(back.Levels) != 1 || name(&back.Levels[0]) != "SOME" {
		t.Fatalf("%d levels, the first %q: want 1, SOME", len(back.Levels), name(&back.Levels[0]))
	}
	for lives, want := range map[int]string{1: "FEW", 3: "FEW", 4: "SOME", 5: "SOME", 6: "MANY", 200: "MANY"} {
		if got := name(back.Levels[0].For(lives)); got != want {
			t.Errorf("with %d lives: %s, want %s", lives, got, want)
		}
	}
	if l := &c.Levels[0]; l.For(9) != l {
		t.Error("a level without variants isn't itself")
	}
	if again, err := Encode("T", back.Levels); err != nil || string(again) != string(b) {
		t.Errorf("written again it differs: %v", err)
	}
	var seen []string
	back.EachLevel(func(where string, l *Level) { seen = append(seen, where+" "+name(l)) })
	if want := []string{"level 1, variant 1 FEW", "level 1, variant 2 SOME", "level 1, variant 3 MANY"}; !slices.Equal(seen, want) {
		t.Errorf("the levels are %q, want %q", seen, want)
	}
	for _, tt := range []struct{ name, old, new, want string }{
		{"not increasing", `"lives_up_to": 5`, `"lives_up_to": 3`, `variant 2's "lives_up_to" is 3: it should be 4-255`},
		{"none before the last", `"lives_up_to": 3,`, ``, `variant 1's "lives_up_to" is 0: it should be 1-255`},
		{"more beside them", `"variants": [`, `"name": "N", "variants": [`, `a level with "variants" has nothing else`},
		{"a bad level", `"name": "SOME",`, `"name": "SOME", "atari": 1,`, `atari`},
	} {
		s := strings.Replace(string(b), tt.old, tt.new, 1)
		if _, err := Parse([]byte(s)); s == string(b) || err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: got %v, want an error with %q", tt.name, err, tt.want)
		}
	}
	for want, vs := range map[string][]Variant{
		`"variants" has 1: it should have 2 or more`: some("ONE"),
		`variant 2, the last, has "lives_up_to"`:     {some("A", "B")[0], {UpTo: 9, Level: c.Levels[0]}},
		`variant 2 has variants itself`:              {some("A", "B")[0], {Level: Level{Variants: some("C", "D")}}},
	} {
		b, err := Encode("T", []Level{{Variants: vs}})
		if err == nil {
			_, err = Parse(b)
		}
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("got %v, want an error with %q", err, want)
		}
	}
}

// TestCurtainErrors: what "curtain" asks for.
func TestCurtainErrors(t *testing.T) {
	good := atariTest(t)
	with := func(s, curtain string) string {
		return strings.Replace(s, `"draw": [`, `"curtain": [`+curtain+`], "draw": [`, 1)
	}
	for _, tt := range []struct{ file, want string }{
		{with(good, ``), `"curtain" is empty`},
		{with(good, `{"shape": "bomb", "x": 8, "y": 0}`), `"curtain" draws the bomb shape`},
		{with(good, `{"shape": "nothing", "x": 8, "y": 0}`), `nothing`},
		{with(pixelTest(t), `{"shape": "girder", "x": 8, "y": 0}`), `"curtain" takes "atari_player"`},
	} {
		if _, err := Parse([]byte(tt.file)); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("got %v, want an error with %q", err, tt.want)
		}
	}
}
