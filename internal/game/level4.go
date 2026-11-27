package game

import (
	"jumpman/internal/rom"
	"jumpman/internal/sym"
)

// Level 4: four objects (sprites 4-7) dropped from above the screen at
// the player's X. They fall 2 pixels a tick, bounce along FALL_ARC
// towards the player when they land on something, and fall on again;
// out of the bottom of the play area they're dropped again from the top.
// They kill on touch (L4_HAZARDS, in CheckHits). Each has 3 bytes of
// SpecialState: its bounce direction (0 falling, 1 right, 2 left), its
// step along FALL_ARC, and its bounce length in steps.

const (
	l4Drop        = 4    // the first object's sprite
	l4Drops       = 4    // how many
	l4Bottom      = 0xA7 // from this Y an object has fallen out of the play area
	l4AboveScreen = 0xEA // and from this one it's above the screen, being dropped
	soundL4Bounce = 26

	l4Falling     = 0
	l4BounceRight = 1
	l4BounceLeft  = 2
)

// l4State is one object's 3 bytes of SpecialState.
func (g *Game) l4State(i int) []byte { return g.SpecialState[i*3 : i*3+3] }

// L4_INIT: all four falling, the first two bouncing for 6 steps, the
// others for 7. The bounce steps are left as they are.
func l4Init(g *Game) {
	for i := range l4Drops {
		s := g.l4State(i)
		s[0] = l4Falling
		s[2] = 6 + byte(i/2)
	}
}

// L4_MOVE_DROPS: each tick, each object: a parked one (Y HIDDEN_Y) is
// dropped at the player's X, then it moves, and while it's out of the
// bottom of the play area it's dropped again and moves again.
func l4MoveDrops(g *Game) {
	for i := range l4Drops {
		n := l4Drop + i
		if g.SpriteAttrs[n].Y == hiddenY {
			g.l4Drop(i)
		}
		g.l4MoveDrop(i)
		for y := g.SpriteAttrs[n].Y; y >= l4Bottom && y < l4AboveScreen; y = g.SpriteAttrs[n].Y {
			g.l4Drop(i)
			g.l4MoveDrop(i)
		}
	}
}

// L4_MOVE_DROP: object i: bouncing, takes the next FALL_ARC step and 2
// pixels sideways, and falls again once its bounce length is done.
// Falling, it drops 2 pixels, or on landing starts a bounce towards the
// player, with a sound.
func (g *Game) l4MoveDrop(i int) {
	s, spr := g.l4State(i), &g.SpriteAttrs[l4Drop+i]
	if s[0] != l4Falling {
		step := s[1]
		s[1]++
		if step != s[2] {
			spr.Y += rom.Byte(sym.FallArc + int(step))
			if s[0] == l4BounceRight {
				spr.X += 2
			} else {
				spr.X -= 2
			}
			return
		}
		s[0] = l4Falling
	}
	if !g.l4Landed(i) {
		spr.Y += 2
		return
	}
	s[0] = l4BounceRight
	if g.PlayerX < spr.X {
		s[0] = l4BounceLeft
	}
	s[1] = 0
	g.bios.PlayIt(soundL4Bounce)
}

// L4_DROP: object i above the top of the screen (at its L4_DROP_YS,
// listed from the last object), at the player's X, falling.
func (g *Game) l4Drop(i int) {
	spr := &g.SpriteAttrs[l4Drop+i]
	spr.Y = rom.Byte(sym.L4DropYs + l4Drops - 1 - i)
	spr.X = g.PlayerX
	g.l4State(i)[0] = l4Falling
}

// L4_LANDED: whether object i stands on something: the 2 pixels of the
// map under it (at Y+6, X+4) are on a green or dark blue part of a tile,
// tested the way FindContact tests the player.
func (g *Game) l4Landed(i int) bool {
	spr := g.SpriteAttrs[l4Drop+i]
	pos, dx, dy := pixelToTile(spr.X+4, spr.Y+6)
	tile := g.readMapTile(int(pos))
	if tile < 0x60 {
		return false // not one of the game's tiles
	}
	// The offset into TILE_SHAPES is a byte, as in the original, so it
	// would wrap round for tiles past the game's 32.
	off := int((tile-0x60)*8 + dy)
	row := tileRow{shape: sym.TileShapes + off, colour: sym.TileShapes + 0x100 + off}
	return testRowPixels(&row, 0xC0>>dx)&(touchDotted|touchLadder) != 0
}
