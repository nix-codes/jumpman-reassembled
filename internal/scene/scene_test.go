package scene

import (
	"bytes"
	"slices"
	"strings"
	"testing"
)

// TestParseErrors: a scene's mistakes are caught as it's read, each
// with a message saying what's wrong.
func TestParseErrors(t *testing.T) {
	const screen = `{"screen": {"mode": "text", "backdrop": 4}}`
	// a 24-pixel wide, 16-line picture on cells' edges: 6 cells, 9 a line lower
	art168 := `{"art": {"x": 0, "y": 0, "first": 168, "colour": 11, "pixels": [` + strings.Repeat(`"########################",`, 15) + `"########################"]}}`
	tests := []struct{ scene, want string }{
		{`[]`, "at least one step"},
		{`[{"wait": 10}]`, "after a screen step"},
		{`[{"screen": {"mode": "bitmap", "backdrop": 4}}]`, `screen mode "bitmap"`},
		{`[{"screen": {"mode": "text", "backdrop": 16}}]`, "backdrop 16"},
		{`[` + screen + `, {"wait": 10, "sound": "title"}]`, "this one has 2"},
		{`[` + screen + `, {}]`, "this one has 0"},
		{`[` + screen + `, {"scroll": 1}]`, `unknown field "scroll"`},
		{`[` + screen + `, {"sound": "trumpet"}]`, `sound "trumpet": there are title, `},
		{`[` + screen + `, {"text": {"row": 23, "col": 30, "chars": "ABC"}}]`, "column 30, 3 characters"},
		{`[` + screen + `, {"text": {"row": 24, "col": 0, "chars": "A"}}]`, "row 24"},
		{`[` + screen + `, {"text": {"row": 0, "col": 0, "chars": "A{8}"}}]`, "a { starts a character code"},
		{`[` + screen + `, {"text": {"row": 0, "col": 0, "chars": "{GG}"}}]`, `"{GG}" isn't a character code`},
		{`[` + screen + `, {"text": {"row": 0, "col": 0, "chars": "é"}}]`, "write character $C3 as {C3}"},
		{`[` + screen + `, {"tiles": {"first": 250, "patterns": [` + strings.Repeat(`["........","........","........","........","........","........","........","........"],`, 6) + `["........","........","........","........","........","........","........","........"]]}}]`, "from 250, 7 of them"},
		{`[` + screen + `, {"tiles": {"first": 0, "patterns": [["#######","........","........","........","........","........","........","........"]]}}]`, "tile 0: row 0"},
		{`[` + screen + `, {"tiles": {"first": 0, "patterns": [["#######x","........","........","........","........","........","........","........"]]}}]`, "a pixel is '#' or '.'"},
		{`[` + screen + `, {"walk": {"x": 10, "y": 200, "steps": 5}}]`, "walk from 10, 200"},
		{`[` + screen + `, {"wait": -1}]`, "wait -1"},
		{`[{"screen": {"mode": "bitmap", "backdrop": 4}}]`, `the modes are "text" and "tiles"`},
		{`[` + screen + `, {"draw": []}]`, "draw has no strokes"},
		{`[` + screen + `, {"draw": [{"row": 0, "col": 0, "tiles": "=@"}]}]`, `stroke 1: '@' isn't a map character`},
		{`[` + screen + `, {"draw": [{"row": 20, "col": 0, "down": true, "tiles": "[[[[["}]}]`, "goes off the screen"},
		{`[` + screen + `, {"birds": [{"x": 1, "y": 2}]}]`, "birds: 1 places, want 3"},
		{`[` + screen + `, {"fires": [{"x": 1, "y": 2}, {"x": 300, "y": 2}]}]`, "fires at 300, 2"},
		{`[` + screen + `, {"dance": {"x": 1, "y": 2, "moves": []}}]`, "the dance has no moves"},
		{`[` + screen + `, {"dance": {"x": 1, "y": 2, "moves": [{"first": "jump-right", "ticks": 0, "then": "hold"}]}}]`, "0 ticks"},
		{`[` + screen + `, {"dance": {"x": 1, "y": 2, "moves": [{"first": "moonwalk", "ticks": 3, "then": "hold"}]}}]`, `move "moonwalk": the moves are jump-right,`},
		{`[` + screen + `, {"art": {"x": 0, "y": 0, "first": 168, "colour": 11, "pixels": []}}]`, "no pixels"},
		{`[` + screen + `, {"art": {"x": 0, "y": 0, "first": 168, "colour": 11, "pixels": ["#.", "#"]}}]`, "row 1 is 1 pixels"},
		{`[` + screen + `, {"art": {"x": 0, "y": 0, "first": 168, "colour": 11, "pixels": ["#x"]}}]`, `row 0, "#x": a pixel is`},
		{`[` + screen + `, {"art": {"x": 0, "y": 0, "first": 168, "colour": 11, "pixels": [".."]}}]`, "no set pixels"},
		{`[` + screen + `, {"art": {"x": 250, "y": 0, "first": 168, "colour": 11, "pixels": ["#######"]}}]`, "7 by 1 at 250, 0 goes off the screen"},
		{`[` + screen + `, {"art": {"x": 0, "y": 191, "first": 168, "colour": 11, "pixels": ["#", "#"]}}]`, "goes off the screen"},
		{`[` + screen + `, {"art": {"x": 0, "y": 0, "first": 168, "colour": 0, "pixels": ["#"]}}]`, "colour 0"},
		{`[` + screen + `, {"art": {"x": 0, "y": 0, "first": 170, "colour": 11, "pixels": ["#"]}}]`, "first character 170: a multiple of 8"},
		{`[` + screen + `, {"art": {"x": 4, "y": 0, "first": 248, "colour": 11, "pixels": ["` + strings.Repeat("#", 65) + `"]}}]`, "takes 9 characters, from 248"},
		{`[` + screen + `, {"art": {"x": 0, "y": 0, "first": 256, "colour": 11, "pixels": ["#"]}}]`, "takes 1 characters, from 256"},
		{`[` + screen + `, {"colours": []}]`, "colours has no bands"},
		{`[` + screen + `, {"colours": [{"first": 164, "count": 8, "colour": 6}]}]`, "band 1: characters from 164, 8 of them: whole colour groups"},
		{`[` + screen + `, {"colours": [{"first": 168, "count": 0, "colour": 6}]}]`, "from 168, 0 of them: whole"},
		{`[` + screen + `, {"colours": [{"first": 168, "count": 8, "colour": 6}, {"first": 248, "count": 16, "colour": 6}]}]`, "band 2: characters from 248, 16 of them: there are 256"},
		{`[` + screen + `, {"colours": [{"first": 168, "count": 8, "colour": 16}]}]`, "colour 16 on 0"},
		{`[` + screen + `, {"colours": [{"first": 168, "count": 8, "colour": 1, "background": -1}]}]`, "colour 1 on -1"},
		{`[` + screen + `, {"colours": [{"first": 168, "count": 8, "colour": 1}], "wait": 3}]`, "art, colours, slide, marquee or wait: this one has 2"},
		{`[` + screen + `, {"slide": {"art": [], "lines": 2, "frames": 5}}]`, "the slide has no pictures"},
		{`[` + screen + `, {"slide": {"art": [168], "lines": 2, "frames": 5}}]`, "picture 1: no art step before it starts at character 168"},
		{`[` + screen + `, ` + art168 + `, {"slide": {"art": [168], "lines": 0, "frames": 5}}]`, "0 lines, a line every 5 frames"},
		{`[` + screen + `, ` + art168 + `, {"slide": {"art": [168], "lines": 2, "frames": 0}}]`, "a line every 0 frames"},
		{`[` + screen + `, ` + art168 + `, {"slide": {"art": [168, 168], "lines": 2, "frames": 5}}]`, "picture 2: character 168's picture is in the slide twice"},
		{`[` + screen + `, ` + art168 + `, {"slide": {"art": [168], "lines": 177, "frames": 5}}]`, "16 lines at line 0, slid 177 lines goes off the screen"},
		{`[` + screen + `, ` + art168 + `, {"slide": {"art": [168], "lines": 170, "frames": 5}}, {"slide": {"art": [168], "lines": 7, "frames": 5}}]`, "step 4: character 168's picture, 16 lines at line 170, slid 7"},
		{`[` + screen + `, ` + art168 + `, {"art": {"x": 0, "y": 100, "first": 176, "colour": 6, "pixels": ["#"]}}, {"slide": {"art": [168], "lines": 1, "frames": 5}}]`, "takes up to 9 characters on its way down, into character 176's"},
		{`[` + screen + `, {"marquee": {"row": 23, "first": 208, "colour": 15, "frames": 1, "text": ""}}]`, "the marquee has no text"},
		{`[` + screen + `, {"marquee": {"row": 24, "first": 208, "colour": 15, "frames": 1, "text": "A"}}]`, "row 24: the screen's rows are 0-23"},
		{`[` + screen + `, {"marquee": {"row": 23, "first": 212, "colour": 15, "frames": 1, "text": "A"}}]`, "first character 212: a multiple of 8"},
		{`[` + screen + `, {"marquee": {"row": 23, "first": 232, "colour": 15, "frames": 1, "text": "A"}}]`, "first character 232"},
		{`[` + screen + `, {"marquee": {"row": 23, "first": 208, "colour": 0, "frames": 1, "text": "A"}}]`, "colour 0: a colour is 1-15"},
		{`[` + screen + `, {"marquee": {"row": 23, "first": 208, "colour": 15, "frames": 0, "text": "A"}}]`, "a pixel every 0 frames: 1-255"},
		{`[` + screen + `, {"marquee": {"row": 23, "first": 208, "colour": 15, "frames": 255, "text": "` + strings.Repeat("A", 33) + `"}}]`, "is 67320 frames: at most 65535"},
		{`[` + screen + `, {"marquee": {"row": 23, "first": 208, "colour": 15, "frames": 1, "text": "{G0}"}}]`, "isn't a character code"},
		{`[` + screen + `, ` + art168 + `, {"marquee": {"row": 23, "first": 160, "colour": 15, "frames": 1, "text": "A"}}]`, "characters 160-191, into character 168's picture's"},
		{`[` + screen + `, {"art": {"x": 0, "y": 0, "first": 248, "colour": 11, "pixels": [` + strings.Repeat(`"########################",`, 15) + `"########################"]}}, {"slide": {"art": [248], "lines": 1, "frames": 5}}]`, "takes up to 9 characters on its way down: there are 256"},
	}
	for _, tt := range tests {
		_, err := Parse([]byte(tt.scene))
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: error %v, want one saying %q", tt.scene, err, tt.want)
		}
	}
}

// TestText: character codes in braces round-trip.
func TestText(t *testing.T) {
	chars, err := Chars("{9C} JUMP{7B}{00}")
	if err != nil || string(chars) != "\x9C JUMP{\x00" {
		t.Fatalf("Chars: %q, %v", chars, err)
	}
	if s := TextOf(chars); s != "{9C} JUMP{7B}{00}" {
		t.Fatalf("TextOf: %q", s)
	}
}

// TestPattern: a pattern round-trips through its bytes.
func TestPattern(t *testing.T) {
	p := [8]string{"#.......", ".#......", "..#.....", "...#....", "....#...", ".....#..", "......#.", "########"}
	b, err := PatternBytes(p)
	if err != nil || b[0] != 0x80 || b[7] != 0xFF {
		t.Fatalf("PatternBytes: % X, %v", b, err)
	}
	if PatternOf(b) != p {
		t.Fatalf("PatternOf: %v", PatternOf(b))
	}
}

// TestArtCells: a picture at a pixel not on a cell's edge is cut into
// the cells its set pixels touch, in reading order, each with its part.
func TestArtCells(t *testing.T) {
	a := Art{X: 6, Y: 7, Pixels: []string{
		"###",
		"..#",
		"...",
		"...",
		"...",
		"...",
		"...",
		"...",
		"...",
		"#..", // row 9: y 16, in cell row 2; nothing at y 8-15 for x 8
	}}
	got := a.Cells()
	want := []Cell{
		{Row: 0, Col: 0, Pattern: [8]byte{7: 0x03}}, // x 6, 7 at y 7
		{Row: 0, Col: 1, Pattern: [8]byte{7: 0x80}}, // x 8 at y 7
		{Row: 1, Col: 1, Pattern: [8]byte{0: 0x80}}, // x 8 at y 8
		{Row: 2, Col: 0, Pattern: [8]byte{0: 0x02}}, // x 6 at y 16
	}
	if !slices.Equal(got, want) {
		t.Fatalf("cells %+v, want %+v", got, want)
	}
}

// TestSlideCells: a picture slid down takes the cells it covers there,
// more off a cell's edge, and a slide's pictures go on from where it
// left them.
func TestSlideCells(t *testing.T) {
	a := Art{X: 4, Y: 8, Pixels: []string{"#", "#", "#", "#", "#", "#", "#", "#", "#", "#", "#", "#", "#", "#", "#", "#"}}
	if n := len(a.Cells()); n != 2 {
		t.Fatalf("16 lines on a cell's edge: %d cells, want 2", n)
	}
	if n := a.MostCells(22); n != 3 {
		t.Fatalf("on the way 22 lines down: at most %d cells, want 3", n)
	}
	got := a.Down(3).Cells()
	if len(got) != 3 || got[0].Row != 1 || got[0].Pattern != [8]byte{3: 0x08, 4: 0x08, 5: 0x08, 6: 0x08, 7: 0x08} || got[2].Row != 3 || got[2].Pattern != [8]byte{0: 0x08, 1: 0x08, 2: 0x08} {
		t.Fatalf("3 lines down: %+v", got)
	}
	const screen = `{"screen": {"mode": "text", "backdrop": 4}}`
	// down 22 lines then 10 more, to y 40-55, on the screen; 11 more would go off.
	art := `{"art": {"x": 0, "y": 8, "first": 168, "colour": 11, "pixels": ["#", "#"]}}`
	if _, err := Parse([]byte(`[` + screen + `, ` + art + `, {"slide": {"art": [168], "lines": 22, "frames": 5}}, {"slide": {"art": [168], "lines": 160, "frames": 5}}]`)); err != nil {
		t.Fatal(err)
	}
	if _, err := Parse([]byte(`[` + screen + `, ` + art + `, {"slide": {"art": [168], "lines": 22, "frames": 5}}, {"slide": {"art": [168], "lines": 161, "frames": 5}}]`)); err == nil || !strings.Contains(err.Error(), "at line 30, slid 161") {
		t.Fatalf("slid off the screen after an earlier slide: %v", err)
	}
}

// TestMarqueePatterns: a marquee's text comes in from the right of its
// row, a pixel a step, its characters as the font has them, and its
// last has come in whole after 8 pixels a character.
func TestMarqueePatterns(t *testing.T) {
	font := make([]byte, 256*8)
	font['A'*8] = 0b10000001 // A: its top row, the left and right pixels
	font['B'*8+7] = 0xFF     // B: its bottom row
	m := Marquee{Row: 23, First: 208, Colour: 15, Frames: 1, Text: "AB "}
	if m.Pixels() != 24 {
		t.Fatalf("pixels %d, want 24", m.Pixels())
	}
	if p := m.Patterns(font, 0); !bytes.Equal(p, make([]byte, 32*8)) {
		t.Errorf("not moved: % X, want nothing", p)
	}
	p := m.Patterns(font, 1) // A's left pixel in the last cell's rightmost
	if p[31*8] != 0x01 || bytes.Count(p, []byte{0}) != 32*8-1 {
		t.Errorf("a pixel in: cell 31 % X", p[31*8:])
	}
	p = m.Patterns(font, 12) // A whole in cell 30 and 4 pixels into 31, B's left 4 pixels in 31
	if p[30*8+4] != 0 || p[30*8] != 0b00001000 || p[31*8] != 0b00010000 || p[31*8+7] != 0b00001111 {
		t.Errorf("12 pixels in: cells 30, 31 % X", p[30*8:])
	}
	p = m.Patterns(font, m.Pixels()) // the end: A in cell 29, B in 30, the space in 31
	if p[29*8] != 0x81 || p[30*8+7] != 0xFF || !bytes.Equal(p[31*8:], make([]byte, 8)) {
		t.Errorf("the end: cells 29-31 % X", p[29*8:])
	}
	m.Text = strings.Repeat(" ", 32) + "A" // the text leaves the left as it comes in at the right
	if p := m.Patterns(font, 33*8); p[0] != 0 || p[31*8] != 0x81 {
		t.Errorf("A at the right after 32 spaces, cells 0, 31: % X, % X", p[:8], p[31*8:])
	}
	m.Text = "A" + strings.Repeat(" ", 32)
	if p := m.Patterns(font, 33*8); !bytes.Equal(p, make([]byte, 32*8)) {
		t.Errorf("A gone off the left: % X", p)
	}
}
