package game

import (
	"jumpman/internal/os7"
	"jumpman/internal/rom"
	"jumpman/internal/sym"
)

// The bullets: up to 3 (BULLET_COUNTS per level), sprites 4-6. A bullet
// creeps in from an edge, 1 pixel per tick, until it's level with the
// player, then fires at them, 3 pixels per tick. Off the screen it starts
// again at a random edge.

const (
	bulletSprite  = 4
	earlyClock    = 0x80 // sprite colour bit: drawn 32 pixels further left
	bulletFired   = 0x80 // BULLET_STATE bit 7
	soundBullet1  = 22
	soundBullet2  = 23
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

// BULLET_COUNT: how many bullets the current level has. (The table has
// 10 entries; levels 11 and 12 read the 0s that follow.)
func (g *Game) bulletCount() int {
	return int(rom.Byte(sym.BulletCounts + int(g.Level) - 1))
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
		s := &g.SpriteAttrs[bulletSprite+i]
		state := &g.BulletState[i]
		if s.Y == hiddenY || g.moveBullet(s, state) {
			g.newBullet(s, state)
		}
	}
}

// MOVE_BULLETS.move: moves one bullet. It returns true when the bullet
// has left the screen.
func (g *Game) moveBullet(s *os7.SpriteAttr, state *byte) (gone bool) {
	speed := byte(speedFired)
	if *state&bulletFired == 0 {
		switch {
		case g.PlayerY == s.Y: // MOVE_BULLETS.fire_across
			if cmp := cmpPlayerX(g.PlayerX, s); cmp < 0 {
				*state = bulletFired | bulletLeft
			} else {
				*state = bulletFired | bulletRight
			}
			g.bulletFires()
		case cmpPlayerX(g.PlayerX, s) == 0: // MOVE_BULLETS.fire_up_down
			if g.PlayerY+0x10 >= s.Y+0x10 {
				*state = bulletFired | bulletDown
			} else {
				*state = bulletFired | bulletUp
			}
			g.bulletFires()
		default:
			speed = speedCreeping
		}
	}
	switch *state &^ bulletFired {
	case bulletUp:
		return moveY(s, -speed)
	case bulletRight:
		return moveX(s, speed)
	case bulletDown:
		return moveY(s, speed)
	default:
		return moveX(s, -speed)
	}
}

// moveX moves a bullet across, first taking off the early clock bit if
// it can: the bullets that start at the left edge use it.
func moveX(s *os7.SpriteAttr, d byte) (gone bool) {
	if s.Colour&earlyClock != 0 && s.X >= 0x20 {
		s.X -= 0x20
		s.Colour &^= earlyClock
	}
	return moveCoord(&s.X, d)
}

// moveY moves a bullet up or down: below the play area (Y $A8-$F7), it's
// gone.
func moveY(s *os7.SpriteAttr, d byte) (gone bool) {
	moveCoord(&s.Y, d)
	return s.Y >= 0xA8 && s.Y < 0xF8
}

// MOVE_BULLETS.bullet_fires
func (g *Game) bulletFires() {
	g.bios.PlayIt(soundBullet1)
	g.bios.PlayIt(soundBullet2)
}

// CMP_PLAYER_X: compares PlayerX with the bullet's X, allowing for its
// early clock bit: -1 if the player is to the left, 0 in line, 1 to the
// right.
func cmpPlayerX(x byte, s *os7.SpriteAttr) int {
	if s.Colour&earlyClock != 0 && x&0x80 == 0 {
		x += 0x20
	}
	switch {
	case x < s.X:
		return -1
	case x == s.X:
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
func (g *Game) newBullet(s *os7.SpriteAttr, state *byte) {
	*state = g.random7() & 3
	s.Colour &^= earlyClock
	var edge byte
	for edge == 0 {
		edge = g.random7() & 3
	}
	switch edge {
	case 3: // the top
		s.Y = 0xF8
		x := g.random7()
		for x >= 0xF7 {
			x = g.random7()
		}
		s.X = x
		return
	case 1: // the right
		s.X = 0xFE
	default: // the left: X -8
		s.X = 0x18
		s.Colour |= earlyClock
	}
	y := g.random7()
	for y >= 0x9F {
		y = g.random7()
	}
	s.Y = y
}

// RANDOM_7: a random number: the BIOS's, stepped 7 times.
func (g *Game) random7() byte {
	var r byte
	for range 7 {
		r = g.bios.RandGen()
	}
	return r
}

// CHECK_HITS: tests the player against the bullets, then the level's
// hazards (LEVEL_HAZARDS). A hit starts a fall.
func (g *Game) checkHits() {
	if n := g.bulletCount(); n != 0 && g.hitTest(n, bulletSprite, sym.BulletHitbox) {
		g.startFall()
		return
	}
	hazards := g.levelEntry(sym.LevelHazards)
	if hazards == 0 {
		return
	}
	n, offset := int(rom.Byte(hazards)), int(rom.Byte(hazards+1))
	if g.hitTest(n, offset/4, hazards+2) {
		g.startFall()
	}
}

// HIT_TEST: whether the player is within the hitbox (4 bytes: reach
// below, above, right, left) of any of n sprites from first. Sprites with
// the early clock bit don't count.
func (g *Game) hitTest(n, first int, hitbox int) bool {
	below, above := rom.Byte(hitbox), rom.Byte(hitbox+1)
	right, left := rom.Byte(hitbox+2), rom.Byte(hitbox+3)
	for _, s := range g.SpriteAttrs[first : first+n] {
		if s.Colour&earlyClock != 0 {
			continue
		}
		if g.PlayerY >= s.Y {
			if g.PlayerY-s.Y >= below {
				continue
			}
		} else if s.Y-g.PlayerY >= above {
			continue
		}
		if g.PlayerX >= s.X {
			if g.PlayerX-s.X < right {
				return true
			}
		} else if s.X-g.PlayerX < left {
			return true
		}
	}
	return false
}
