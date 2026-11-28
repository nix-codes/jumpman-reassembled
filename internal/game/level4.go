package game

import (
	"jumpman/internal/data"
	"jumpman/internal/screen"
)

// Level 4: four objects (sprites 4-7) dropped from above the screen at
// the player's X. They fall 2 pixels a tick, bounce along FALL_ARC
// towards the player when they land on something, and fall on again;
// out of the bottom of the play area they're dropped again from the top.
// They kill on touch (L4_HAZARDS, in CheckHits).

const (
	l4FirstSprite = 4    // the first object's sprite
	l4Drops       = 4    // how many
	l4Bottom      = 0xA7 // from this Y an object has fallen out of the play area
	l4AboveScreen = 0xEA // and from this one it's above the screen, being dropped
	soundL4Bounce = 26

	l4Falling     = 0
	l4BounceRight = 1
	l4BounceLeft  = 2
)

// l4State is level 4's SPECIAL_STATE: 3 bytes for each object.
type l4State struct{ drops [l4Drops]drop }

// drop is an object's state.
type drop struct {
	X, Y   byte // its sprite's position (not in SPECIAL_STATE)
	dir    byte // l4Falling, l4BounceRight or l4BounceLeft
	step   byte // its step along FALL_ARC
	length byte // its bounce's length in steps
}

func (s *l4State) pack(b *[specialSize]byte) {
	for i, d := range s.drops {
		b[i*3], b[i*3+1], b[i*3+2] = d.dir, d.step, d.length
	}
}

func (s *l4State) unpack(b *[specialSize]byte) {
	for i := range s.drops {
		d := &s.drops[i]
		d.dir, d.step, d.length = b[i*3], b[i*3+1], b[i*3+2]
	}
}

func (s *l4State) loadSprites(t *[32]screen.Sprite) {
	for i := range s.drops {
		s.drops[i].X, s.drops[i].Y = t[l4FirstSprite+i].X, t[l4FirstSprite+i].Y
	}
}

func (s *l4State) drawSprites(t *[32]screen.Sprite) {
	for i, d := range s.drops {
		t[l4FirstSprite+i].X, t[l4FirstSprite+i].Y = d.X, d.Y
	}
}

// l4Drop is object i's state.
func (g *Game) l4Drop(i int) *drop { return &specialState[l4State](g).drops[i] }

// L4_INIT: all four falling, the first two bouncing for 6 steps, the
// others for 7. The bounce steps are left as they are.
func l4Init(g *Game) {
	for i := range l4Drops {
		d := g.l4Drop(i)
		d.dir = l4Falling
		d.length = 6 + byte(i/2)
	}
}

// L4_MOVE_DROPS: each tick, each object: a parked one (Y HIDDEN_Y) is
// dropped at the player's X, then it moves, and while it's out of the
// bottom of the play area it's dropped again and moves again.
func l4MoveDrops(g *Game) {
	for i := range l4Drops {
		d := g.l4Drop(i)
		if d.Y == hiddenY {
			g.l4DropAgain(i)
		}
		g.l4MoveDrop(i)
		for d.Y >= l4Bottom && d.Y < l4AboveScreen {
			g.l4DropAgain(i)
			g.l4MoveDrop(i)
		}
	}
}

// L4_MOVE_DROP: object i: bouncing, takes the next FALL_ARC step and 2
// pixels sideways, and falls again once its bounce length is done.
// Falling, it drops 2 pixels, or on landing starts a bounce towards the
// player, with a sound.
func (g *Game) l4MoveDrop(i int) {
	d := g.l4Drop(i)
	if d.dir != l4Falling {
		step := d.step
		d.step++
		if step != d.length {
			d.Y += byte(data.FallArc[step])
			if d.dir == l4BounceRight {
				d.X += 2
			} else {
				d.X -= 2
			}
			return
		}
		d.dir = l4Falling
	}
	if !g.l4Landed(i) {
		d.Y += 2
		return
	}
	d.dir = l4BounceRight
	if g.Jumpman.X < d.X {
		d.dir = l4BounceLeft
	}
	d.step = 0
	g.Sound.Play(soundL4Bounce)
}

// L4_DROP: object i above the top of the screen (at its L4_DROP_YS), at
// the player's X, falling.
func (g *Game) l4DropAgain(i int) {
	d := g.l4Drop(i)
	d.Y, d.X = data.L4DropYs[i], g.Jumpman.X
	d.dir = l4Falling
}

// L4_LANDED: whether object i stands on something: the 2 pixels of the
// map under it (at Y+6, X+4) are solid.
func (g *Game) l4Landed(i int) bool {
	d := g.l4Drop(i)
	return g.solid(d.X+4, d.Y+6)
}

// L4_LANDED's test: whether the map's pixels at x and x+1 of line y (as
// sprite positions) are on a green or dark blue part of a tile, tested
// the way FindContact tests the player.
func (g *Game) solid(x, y byte) bool {
	pos, dx, dy := pixelToTile(x, y)
	tile := g.readMapTile(int(pos))
	if tile < data.FirstTile {
		return false // not one of the game's tiles
	}
	// The row's offset is a byte, as in the original, so it would wrap
	// round for tiles past the game's 32.
	row := tileRow((tile-data.FirstTile)*8 + dy)
	return testRowPixels(&row, 0xC0>>dx)&(touchDotted|touchLadder) != 0
}
