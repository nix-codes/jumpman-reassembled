package game

import (
	"jumpman/internal/rom"
	"jumpman/internal/sym"
)

// Level 9, BLACKOUT: the map isn't drawn on the screen (DrawLevel skips
// it), so the player only sees what's around them (RevealNearTiles). Of
// its 16 bombs, 8 picked at random are taken off the map at the start.

const (
	l9Bombs   = 16
	l9Removed = 8
)

// L9_INIT: picks 8 of the 16 bombs at random and takes them off the map.
// The original keeps its 16 flags in NEAR_TILES, which FindNearTiles
// fills again before anything reads it.
func l9Init(g *Game) {
	var removed [l9Bombs]bool
	for range l9Removed {
		i := g.random7() & 0x0F
		for removed[i] {
			i = g.random7() & 0x0F
		}
		removed[i] = true
	}
	for i, r := range removed {
		if r {
			g.putTileBoth(rom.Word(sym.L9BombSpots+i*2), 0)
		}
	}
}

// L9_BOMB_TOUCHED: on each bomb touched, the 8 bombs taken away count as
// taken too: while BombsLeft is 9 or more, 8 come off it, so the level
// ends after the 8 left on the map.
func l9BombTouched(g *Game) {
	if g.BombsLeft >= 9 {
		g.BombsLeft -= l9Removed
	}
}
