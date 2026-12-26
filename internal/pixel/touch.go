package pixel

import "jumpman/internal/screen"

// Touch is what the Atari 800's Jumpman's player touches on a level: a
// colour, meaning what a pixel's does, for each of that game's cells, a
// colour clock wide. A clock is a pixel and a half: an even one has two
// pixels, an odd one one, from TouchLeft on. It's drawn with the level's
// shapes (Shape.Touch), so what's touched is Jumpman's own shapes, to the
// clock, however the level's are drawn.
type Touch [screen.PlayHeight][TouchWidth]byte

const (
	TouchWidth = 160 // the Atari's playfield
	TouchLeft  = 8   // the pixel its first clock starts at
)

// Clock is the colour clock that pixel x starts, or is the nearest to it.
func Clock(x int) int { return (2*(x-TouchLeft)+300+1)/3 - 100 }

// Paint draws s, as the function Paint draws it into a Bitmap.
func (t *Touch) Paint(s Stamp) {
	for _, p := range s.Places() {
		x := Clock(p[0])
		for dy, row := range s.Shape.Touch {
			for dx, c := range row {
				if c == Clear || x+dx < 0 || x+dx >= TouchWidth {
					continue
				}
				if s.Erase {
					c = 0
				}
				for y := p[1] + 2*dy; y < p[1]+2*dy+2; y++ {
					if y >= 0 && y < screen.PlayHeight {
						t[y][x+dx] = c
					}
				}
			}
		}
	}
}

// At is the colour at clock x, line y; 0 off the playfield.
func (t *Touch) At(x, y int) byte {
	if x < 0 || x >= TouchWidth || y < 0 || y >= screen.PlayHeight {
		return 0
	}
	return t[y][x]
}
