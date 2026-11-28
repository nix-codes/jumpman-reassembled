package game

import (
	"jumpman/internal/data"
)

// Helpers the levels' routines share (and see special.go for their
// state's).

// COPY_Y_X: puts sprite n at p.
func (g *Game) copyYX(p data.YX, n int) {
	g.SpriteAttrs[n].Y = p.Y
	g.SpriteAttrs[n].X = p.X
}
