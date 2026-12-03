package pixel

import (
	"strings"
	"testing"
)

// cell is an 8x8 shape: n's bits as pixels of colour c, a bit a row
// from the top.
func cell(n int, c byte) *Shape {
	sh := &Shape{Name: "cell"}
	for y := range 8 {
		row := make([]byte, 8)
		for x := range 8 {
			if n>>y&1 != 0 && x == 0 {
				row[x] = c
			}
		}
		sh.Rows = append(sh.Rows, row)
	}
	return sh
}

var bomb = &Shape{Name: "bomb", Rows: [][]byte{{8}}}

// TestCheckFits: a level that fits has no warnings. Colour 0 and black
// are the same colour (0 shows the black tile beneath).
func TestCheckFits(t *testing.T) {
	two := &Shape{Name: "two", Rows: [][]byte{{2, 1, 0, 2}}}
	l := &Level{Draw: []Stamp{{Shape: two, X: 0, Y: 0, Count: 1}}, Bomb: bomb, Bombs: []Bomb{{X: 100, Y: 100}}}
	r := Check(l, 4)
	if w := r.Warnings(); len(w) != 0 {
		t.Errorf("warnings %q", w)
	}
	if r.Tiles != [3]int{2, 2, 1} {
		t.Errorf("tiles per third %v, want [2 2 1]: the empty one and the drawn one, the bomb's", r.Tiles)
	}
}

// TestCheckLimits: each limit gone past is a warning, and the playfield
// is measured after each bomb's event too.
func TestCheckLimits(t *testing.T) {
	three := &Shape{Name: "three", Rows: [][]byte{{2, 4, 6}}}
	l := &Level{Bomb: bomb, Bombs: []Bomb{{X: 200, Y: 160, Event: []Stamp{{Shape: three, X: 8, Y: 100, Count: 1}}}}}
	for n := range 255 { // 255 distinct tiles drawn, and the empty one
		l.Draw = append(l.Draw, Stamp{Shape: cell(n+1, 2), X: n % 32 * 8, Y: n / 32 * 8, Count: 1})
	}
	l.Draw = append(l.Draw, Stamp{Shape: cell(1, 4), X: 0, Y: 64, Count: 1}) // the middle third
	r := Check(l, 5)
	if r.Tiles[0] != 256 {
		t.Errorf("top third %d tiles, want 256: the most there's room for", r.Tiles[0])
	}
	r.Tiles[0]++ // one more
	w := strings.Join(r.Warnings(), "\n")
	for _, want := range []string{
		"1 rows of tiles have more than 2 colours (x 8, y 100)",
		"the top third has 257 tiles: it has room for 256",
		"5 sprites could be on one line: the chip shows 4",
	} {
		if !strings.Contains(w, want) {
			t.Errorf("warnings:\n%s\nhave no %q", w, want)
		}
	}
	if !strings.Contains(r.String(), "warning: 5 sprites") {
		t.Errorf("the report has no warnings:\n%s", r)
	}
}

// TestCheckBottomThird: the bottom third's 6 rows of play area, every
// cell a different tile, still leave room for the status panel's
// characters.
func TestCheckBottomThird(t *testing.T) {
	l := &Level{Bomb: bomb, Bombs: []Bomb{{X: 0, Y: 0}}}
	for n := range 192 {
		l.Draw = append(l.Draw, Stamp{Shape: cell(n+1, 2), X: n % 32 * 8, Y: 128 + n/32*8, Count: 1})
	}
	r := Check(l, 1)
	if w := r.Warnings(); r.Tiles[2] != 192 || len(w) != 0 {
		t.Errorf("bottom third %d tiles, warnings %q: want 192, none", r.Tiles[2], w)
	}
}
