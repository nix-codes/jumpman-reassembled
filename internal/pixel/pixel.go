// Package pixel is levels drawn in pixels: shapes, pixel art, stamped at
// any pixel of the play area, as JM (Jumpman for the Atari) draws its
// levels. The game plays them on a pixel playfield, where colour means
// what it means on tiles (green stands, dark blue is a ladder, dark red
// a wavy line, red a bomb), but with a colour per pixel: the
// ColecoVision's limits aren't kept, only reported (Report).
package pixel

import "jumpman/internal/screen"

// Clear is a pixel a shape leaves as it is.
const Clear = 0xFF

// Shape is pixel art: a colour (0-15) per pixel, a row at a time from the
// top, or Clear. Column makes the player able to use it as a ladder or a
// wavy line.
type Shape struct {
	Name   string
	Rows   [][]byte
	Column Column
	// Touch is what the Atari 800's Jumpman's player touches of it, on
	// the levels that have that player (type Touch): cells a colour clock
	// wide and 2 lines high.
	Touch [][]byte
}

// Column is what a shape lets the player do at its column.
type Column int

const (
	NoColumn Column = iota
	Ladder          // climb it
	Wavy            // be carried down it
)

func (s *Shape) Width() int  { return len(s.Rows[0]) }
func (s *Shape) Height() int { return len(s.Rows) }

// Stamp draws a shape at X, Y (its top-left corner, in screen pixels),
// Count times, moving DX, DY each time. Erase draws colour 0 where the
// shape has pixels, taking a shape drawn there off.
type Stamp struct {
	Shape  *Shape
	X, Y   int
	Count  int
	DX, DY int
	Erase  bool
}

// Places are the top-left corners the stamp draws its shape at.
func (s Stamp) Places() [][2]int {
	out := make([][2]int, s.Count)
	for i := range s.Count {
		out[i] = [2]int{s.X + i*s.DX, s.Y + i*s.DY}
	}
	return out
}

// Bomb is a bomb, its shape's top-left corner at X, Y, and what taking
// it draws: its event. A Hidden bomb isn't drawn as the level starts:
// another bomb's event draws it, and until then it can't be touched, as
// JM's level 8's bombs that appear as the level is built.
type Bomb struct {
	X, Y   int
	Event  []Stamp
	Hidden bool
}

// Level is a level's playfield in pixels: what's drawn as it starts,
// then its bombs, each drawn with the bomb shape.
type Level struct {
	Shapes []*Shape
	Draw   []Stamp
	Bomb   *Shape
	Bombs  []Bomb
	// Shown, if set, is the colour each colour is shown in. The pixels
	// keep their own colours, which say what the player touches (green
	// stood on, dark blue climbed...): only the screen changes.
	Shown *[16]byte
	// Cycle, if set, shows a colour in turn in each of a list of
	// colours, as JM's level 7's bombs cycle through the hues.
	Cycle *Cycle
	// WideFeet: the line under the player's feet is 6 pixels wide, the
	// outline's width, not the 4 of its last lines: green under any of
	// them stands the player, as JM's player stands on more of a girder
	// than JMJ's. A hole 6 pixels wide at an even x is then walked over.
	// With the cartridge's rule WideWalk it counts only in a jump.
	WideFeet bool
	// LadderRails: on a ladder's column its rails hold the player, as
	// JM's do, not only its rungs: they climb past a missing rung.
	LadderRails bool
	// Curtain, if set, is what's seen and touched as the level starts, Draw
	// and the bombs being behind it until the Atari's player comes near.
	Curtain []Stamp
	// Hide, if set, is groups of colours: each bomb taken shows the last one
	// again and hides the next, from the first on and round. As the player
	// falls or is dead, and as the level ends, all are shown, until the next
	// bomb. Hidden pixels show the backdrop, and are touched as ever.
	Hide [][]byte
}

// Cycle shows the pixels of colour Colour in each of Shown in turn, the
// next every Frames frames while the level is on the screen, from the
// first. Like Level's Shown, it changes only the screen: the pixels keep
// their colour.
type Cycle struct {
	Colour byte
	Shown  []byte
	Frames int
}

// Bitmap is the level's pixels, a colour each.
type Bitmap = screen.Bitmap

// Paint draws s into b.
func Paint(b *Bitmap, s Stamp) {
	for _, p := range s.Places() {
		put(b, s.Shape, p[0], p[1], s.Erase)
	}
}

// put draws shape sh at x, y, or erases it.
func put(b *Bitmap, sh *Shape, x, y int, erase bool) {
	for dy, row := range sh.Rows {
		for dx, c := range row {
			px, py := x+dx, y+dy
			if c == Clear || px < 0 || px >= screen.Width || py < 0 || py >= screen.PlayHeight {
				continue
			}
			if erase {
				c = 0
			}
			b[py][px] = c
		}
	}
}

// Build is the level as it starts: its drawing, then its bombs, but
// the hidden ones.
func (l *Level) Build() *Bitmap {
	b := new(Bitmap)
	for _, s := range l.Draw {
		Paint(b, s)
	}
	for _, bm := range l.Bombs {
		if !bm.Hidden {
			put(b, l.Bomb, bm.X, bm.Y, false)
		}
	}
	return b
}

// BuildTouch is what the Atari's player touches as the level starts.
func (l *Level) BuildTouch() *Touch {
	t := new(Touch)
	for _, s := range l.Draw {
		t.Paint(s)
	}
	for i, bm := range l.Bombs {
		if !bm.Hidden {
			t.Paint(l.BombStamp(i, false))
		}
	}
	return t
}

// BuildCurtain is the curtain, as Build and BuildTouch are the level.
func (l *Level) BuildCurtain() (*Bitmap, *Touch) {
	b, t := new(Bitmap), new(Touch)
	for _, s := range l.Curtain {
		Paint(b, s)
		t.Paint(s)
	}
	return b, t
}

// PutBomb draws bomb i, or with erase takes it off.
func (l *Level) PutBomb(b *Bitmap, i int, erase bool) {
	Paint(b, l.BombStamp(i, erase))
}

// BombStamp is what draws bomb i, or with erase takes it off.
func (l *Level) BombStamp(i int, erase bool) Stamp {
	return Stamp{Shape: l.Bomb, X: l.Bombs[i].X, Y: l.Bombs[i].Y, Count: 1, Erase: erase}
}

// DrawEvent draws bomb i's event.
func (l *Level) DrawEvent(b *Bitmap, i int) {
	for _, s := range l.Bombs[i].Event {
		Paint(b, s)
	}
}

// Columns are the player X positions at which the level's ladders can be
// climbed, and its wavy lines carry the player down: where the player,
// 6 pixels wide from X+2, is centred on the shape. Stamps that draw them
// in events count, as in tile maps.
func (l *Level) Columns() (ladders, wavy []byte) {
	stamps := append([]Stamp(nil), l.Draw...)
	for _, b := range l.Bombs {
		stamps = append(stamps, b.Event...)
	}
	for _, s := range stamps {
		if s.Erase || s.Shape.Column == NoColumn {
			continue
		}
		for _, p := range s.Places() {
			x := byte(p[0] + s.Shape.Width()/2 - 5)
			if s.Shape.Column == Ladder {
				ladders = append(ladders, x)
			} else {
				wavy = append(wavy, x)
			}
		}
	}
	return sorted(ladders), sorted(wavy)
}

func sorted(xs []byte) []byte {
	var seen [256]bool
	var out []byte
	for _, x := range xs {
		seen[x] = true
	}
	for x, ok := range seen {
		if ok {
			out = append(out, byte(x))
		}
	}
	return out
}
