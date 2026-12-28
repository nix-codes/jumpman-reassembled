package game

import (
	"jumpman/internal/data"
	"jumpman/internal/hazard"
	"jumpman/internal/screen"
	"jumpman/internal/soundset"
)

// Jumpman Junior's bullets (levels with the Atari 800 Jumpman's player have
// that game's, hazard.AtariBullets): up to 3 (BULLET_COUNTS per level),
// sprites 4-6. A bullet creeps in from an edge, 1 pixel per tick, until it's
// level with the player, then fires at them, 3 pixels per tick. Off the
// screen it starts again at a random edge.

const (
	bulletSprite  = 4
	earlyClock    = 0x80 // sprite colour bit: drawn 32 pixels further left
	speedCreeping = 1
	speedFired    = 3
)

// Bullet directions, BULLET_STATE bits 0-1.
const (
	bulletUp = iota
	bulletRight
	bulletDown
	bulletLeft
)

// bullet is a bullet: its sprite's position, and BULLET_STATE.
type bullet struct {
	X, Y  byte
	Dir   byte // bulletUp, bulletRight, bulletDown or bulletLeft
	Fired bool // fired at the player, rather than creeping in

	// FromLeft is its sprite's early clock bit: a bullet coming in from
	// the left edge is drawn 32 pixels left of its X, so that it can
	// start off the screen. Hits don't count while it's set (HitTest).
	FromLeft bool
}

// bullets are the 3 bullets, and the number the level has (BULLET_COUNT),
// which own sprites 4 on.
type bullets struct {
	list [3]bullet
	n    int
}

func (b *bullets) loadSprites(t *[32]screen.Sprite) {
	for i := range b.n {
		s, l := &t[bulletSprite+i], &b.list[i]
		l.X, l.Y, l.FromLeft = s.X, s.Y, s.Colour&earlyClock != 0
	}
}

func (b *bullets) drawSprites(t *[32]screen.Sprite) {
	for i, l := range b.list[:b.n] {
		s := &t[bulletSprite+i]
		s.X, s.Y = l.X, l.Y
		s.Colour &^= earlyClock
		if l.FromLeft {
			s.Colour |= earlyClock
		}
	}
}

// BULLET_COUNT: how many bullets the current level has. (The table has
// 10 entries; levels 11 and 12 read the 0s that follow.) The Atari's
// (hazard.AtariBullets) aren't counted.
func (g *Game) bulletCount() int {
	if g.cartLevel().AtariPlayer != nil {
		return 0
	}
	return g.level().Bullets
}

// ADD_BULLETS: adds the level's bullets to the display list.
func (g *Game) addBullets() {
	if n := g.bulletCount(); n != 0 {
		g.addSprites(n, bulletSprite)
	}
}

// MOVE_BULLETS: on the game-speed tick, moves each of the level's
// bullets, firing those level with the player and starting again those
// that have left the screen (or are parked, as at the level's start).
func (g *Game) moveBullets() {
	for i := range g.bulletCount() {
		b := &g.Bullets.list[i]
		if b.Y == hiddenY || g.moveBullet(b) {
			g.newBullet(b)
		}
	}
}

// MOVE_BULLETS.move: moves one bullet. It returns true when the bullet
// has left the screen.
func (g *Game) moveBullet(b *bullet) (gone bool) {
	speed := byte(speedFired)
	if !b.Fired {
		switch {
		case g.Jumpman.Y == b.Y: // MOVE_BULLETS.fire_across
			b.Dir = bulletRight
			if cmpPlayerX(g.Jumpman.X, b) < 0 {
				b.Dir = bulletLeft
			}
			b.Fired = true
			g.bulletFires()
		case cmpPlayerX(g.Jumpman.X, b) == 0: // MOVE_BULLETS.fire_up_down
			b.Dir = bulletUp
			if g.Jumpman.Y+0x10 >= b.Y+0x10 {
				b.Dir = bulletDown
			}
			b.Fired = true
			g.bulletFires()
		default:
			speed = speedCreeping
		}
	}
	switch b.Dir {
	case bulletUp:
		return b.moveY(-speed)
	case bulletRight:
		return b.moveX(speed)
	case bulletDown:
		return b.moveY(speed)
	default:
		return b.moveX(-speed)
	}
}

// moveX moves a bullet across, first taking off the early clock bit if
// it can: the bullets that start at the left edge use it.
func (b *bullet) moveX(d byte) (gone bool) {
	if b.FromLeft && b.X >= 0x20 {
		b.X -= 0x20
		b.FromLeft = false
	}
	return moveCoord(&b.X, d)
}

// moveY moves a bullet up or down: below the play area (Y $A8-$F7), it's
// gone.
func (b *bullet) moveY(d byte) (gone bool) {
	moveCoord(&b.Y, d)
	return b.Y >= 0xA8 && b.Y < 0xF8
}

// MOVE_BULLETS.bullet_fires
func (g *Game) bulletFires() {
	g.play(soundset.Bullet)
}

// CMP_PLAYER_X: compares PlayerX with the bullet's X, allowing for its
// early clock bit: -1 if the player is to the left, 0 in line, 1 to the
// right.
func cmpPlayerX(x byte, b *bullet) int {
	if b.FromLeft && x&0x80 == 0 {
		x += 0x20
	}
	switch {
	case x < b.X:
		return -1
	case x == b.X:
		return 0
	}
	return 1
}

// MOVE_COORD: adds d to the coordinate c. It returns true when that took
// it across the screen's edge: from the right half to below $40, or from
// the left half to $C0 or more.
func moveCoord(c *byte, d byte) (crossed bool) {
	old := *c
	*c += d
	if *c&0x80 != 0 {
		return old&0x80 == 0 && *c >= 0xC0
	}
	return old&0x80 != 0 && *c < 0x40
}

// NEW_BULLET: puts a bullet back on screen, creeping in a random
// direction from a random place just off the top, the right edge or the
// left edge.
func (g *Game) newBullet(b *bullet) {
	b.Dir, b.Fired = g.random7()&3, false
	b.FromLeft = false
	var edge byte
	for edge == 0 {
		edge = g.random7() & 3
	}
	switch edge {
	case 3: // the top
		b.Y = 0xF8
		x := g.random7()
		for x >= 0xF7 {
			x = g.random7()
		}
		b.X = x
		return
	case 1: // the right
		b.X = 0xFE
	default: // the left: X -8
		b.X = 0x18
		b.FromLeft = true
	}
	y := g.random7()
	for y >= 0x9F {
		y = g.random7()
	}
	b.Y = y
}

// RANDOM_7: a random number: the BIOS's, stepped 7 times.
func (g *Game) random7() byte {
	var r byte
	for range 7 {
		r = g.Rand.Next()
	}
	return r
}

// CHECK_HITS: tests the player against the bullets, then the level's
// hazards (the level's rules: LEVEL_HAZARDS, or package hazard's). A
// hit starts a fall.
func (g *Game) checkHits() {
	if n := g.bulletCount(); n != 0 && g.hitTest(n, bulletSprite, data.BulletHitbox) {
		g.startFall()
		return
	}
	if g.rules.hits() {
		g.startFall()
	}
}

// HIT_TEST: whether the player is within hitbox of any of n sprites
// from first. Sprites with the early clock bit don't count.
func (g *Game) hitTest(n, first int, hitbox data.Hitbox) bool {
	for _, s := range g.sprites()[first : first+n] {
		if hazard.Hits(hitbox, g.Jumpman.X, g.Jumpman.Y, s) {
			return true
		}
	}
	return false
}

// Count is the number of bullets the level has, and Sprite bullet i's
// sprite position and early clock bit (for cmd/coleco-trace).
func (b *bullets) Count() int { return b.n }

func (b *bullets) Sprite(i int) (x, y byte, fromLeft bool) {
	l := b.list[i]
	return l.X, l.Y, l.FromLeft
}
