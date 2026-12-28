package hazard

import (
	"jumpman/internal/pixel"
	"jumpman/internal/screen"
	"jumpman/internal/soundset"
)

// AtariBullets are the level's bullets on a level with the Atari 800
// Jumpman's player: that game's (SpawnBullets, $4800), whole, rather than
// Jumpman Junior's (MOVE_BULLETS in package game). They aren't a kind a level
// lists: its "bullets" and "bullet_colour" are theirs. The game has them as
// the last of the level's hazards. Names in brackets are that game's.
//
// As in that game:
//   - they move on a tick of their own, as often as the game's but never
//     stopping for the player's falls, after the player has moved;
//   - one that's out comes in on the next tick, from the top, the right or the
//     left, and drifts up, right, down or left, a clock or a line a tick;
//   - level with the player exactly, across or down, it fires at them, 3 clocks
//     or lines a tick, and goes straight on until it's off the screen: nothing
//     stops it;
//   - what they touch on the screen kills, to the pixel, by the player's body
//     (World.TouchesPlayer), looked at every frame;
//   - they stand still past a player lying dead, but while one touches them
//     (DeadFrame), and are gone as the next life begins to appear.
type AtariBullets struct {
	colour byte
	list   []atariBullet

	out   bool // play has started
	wait  int  // frames to the next tick (EnemyDelayCount)
	due   bool // it's this frame's (EnemyTickFlag)
	hit   bool // one has touched the player since the last game-speed tick
	woken waking
}

// atariBullet is a bullet: its left edge and top as that game counts them,
// in colour clocks and lines (MslX, MslY), and what it moves a tick.
type atariBullet struct {
	state  byte
	x, y   byte
	dx, dy int8
}

// A bullet's states (BulletState).
const (
	bulletOut = iota
	bulletDrifts
	bulletFired
)

const (
	bulletSpeed = 3 // fired

	bulletIdleTick = 5 // frames a tick until play starts (EnemyDelay 4)

	bulletMinX = 0x04 // left of here it's off the screen
	bulletMaxX = 0xFB // and from here
	bulletMaxY = 0xCA // and from here down, or up past 0

	// Where it is from the player's place when it's level with them: their
	// middle.
	bulletAimX, bulletAimY = 3, 5

	// The clocks where that game's chip sees touches: a little past the
	// playfield's sides.
	atariSeesFrom, atariSeesTo = 0x22, 0xDD

	// The playfield's first clock and line, as that game counts sprites'
	// places; the player's Y (PlayerAt) is a line less.
	atariLeft, atariTop = 48, 32
)

// bulletClock is one of a bullet's two clocks, a character a line high.
var bulletClock = []string{"#", "#"}

// NewAtariBullets are n bullets, 1-4, in a colour, 2-15, or 0 for white.
func NewAtariBullets(n int, colour byte) *AtariBullets {
	if colour == 0 {
		colour = 15
	}
	return &AtariBullets{colour: colour, list: make([]atariBullet, n)}
}

// Become has them go on as n bullets, 1-4, in a colour, as a level goes on to
// its second screen: those in fly on, and more come in on the next tick.
func (b *AtariBullets) Become(n int, colour byte) {
	list := make([]atariBullet, n)
	copy(list, b.list)
	b.list, b.colour = list, NewAtariBullets(n, colour).colour
}

// Start: none is in. That game never sets the count back: until play starts
// it goes on at 5 frames a tick, whatever the speed, and so is anywhere in
// those 5 as it does (measured). wait counts from the frame that begins the
// life (Alive), where a tick due just before play still comes.
func (b *AtariBullets) Start(w World) {
	b.Restart(w)
	b.out, b.due = false, false
	b.wait = 1
	if at := int(bulletRandom(w) % bulletIdleTick); at != 0 {
		b.wait += max(w.Speed()-at, 1)
	}
}

// Restart: the player is about to appear again: they're all gone (HideBullets).
func (b *AtariBullets) Restart(World) {
	clear(b.list)
	b.hit, b.woken = false, waking{}
}

// Frame: a look at what touches, and whether their tick is due.
func (b *AtariBullets) Frame(w World) {
	b.out, b.woken = true, waking{}
	b.hit = b.hit || b.TouchPlayer(w)
	b.count(w)
}

// LateFrame: their tick, the player having moved.
func (b *AtariBullets) LateFrame(w World) {
	if b.due {
		b.move(w)
	}
}

// DeadFrame: they stand still, their ticks going on, but a touch sets them
// moving (waking). The player's tick, which puts that back on one lying dead,
// comes before theirs.
func (b *AtariBullets) DeadFrame(w World, p DeadPhase) {
	if !b.out && p != Alive { // the player appears in the first life
		return
	}
	on, tick := b.woken.dead(w, b.TouchPlayer(w) || w.HazardWakes(), p)
	b.count(w)
	if b.due && on && !(p == Lying && tick) {
		b.move(w)
	}
}

// TouchPlayer: whether what the last frame showed touches the player (DefaultFrameHook).
func (b *AtariBullets) TouchPlayer(w World) bool {
	for _, l := range b.list {
		if l.touchesPlayer(w) {
			return true
		}
	}
	return false
}

func (l atariBullet) touchesPlayer(w World) bool {
	for x := l.x; l.state != bulletOut && x < l.x+2; x++ {
		if x >= atariSeesFrom && x <= atariSeesTo && w.TouchesPlayer(bulletClock, clockLeft(x), l.top()) {
			return true
		}
	}
	return false
}

func (b *AtariBullets) count(w World) {
	b.wait--
	if b.due = b.wait <= 0; b.due {
		b.wait = w.Speed()
	}
}

// move is their tick (BulletsTick).
func (b *AtariBullets) move(w World) {
	x, y := w.PlayerAt()
	px, py := byte(pixel.Clock(x-1)+atariLeft), byte(y+1+atariTop)
	for i := range b.list {
		l := &b.list[i]
		if l.state == bulletOut {
			l.comeIn(w)
		}
		if l.state == bulletFired {
			l.step()
		} else {
			l.aim(w, px, py)
		}
	}
}

// comeIn puts the bullet at the top, the right or the left, and has it drift
// up, right, down or left, all at random (SpawnBullet). One that comes in
// where it's off the screen, or drifts off it at once, is out until the next
// tick.
func (l *atariBullet) comeIn(w World) {
	side := byte(0)
	for side == 0 {
		side = bulletRandom(w) & 3
	}
	switch side {
	case 1:
		l.x, l.y = bulletRandom(w), 5
	case 2:
		l.x, l.y = 0xFA, bulletRandomY(w)
	case 3:
		l.x, l.y = 5, bulletRandomY(w)
	}
	way := [4][2]int8{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}[bulletRandom(w)&3]
	l.state, l.dx, l.dy = bulletDrifts, way[0], way[1]
}

func bulletRandomY(w World) byte {
	for {
		if y := bulletRandom(w); y < bulletMaxY {
			return y
		}
	}
}

// bulletRandom is a random number that has nothing of the last one in it: two
// of World.Random's share a bit, and the side would tell the height.
func bulletRandom(w World) byte {
	w.Random()
	return w.Random()
}

// aim is a drifting bullet's tick (BulletDrift): it fires at the player, at
// px, py, if it's level with them, setting off on the next, or drifts on.
func (l *atariBullet) aim(w World, px, py byte) {
	switch {
	case l.x < bulletMinX || l.x >= bulletMaxX:
		l.state = bulletOut
	case l.x-bulletAimX == px:
		l.fire(w, 0, bulletTowards(l.y, py))
	case l.y-bulletAimY == py:
		l.fire(w, bulletTowards(l.x, px), 0)
	default:
		l.step()
	}
}

func (l *atariBullet) fire(w World, dx, dy int8) {
	l.state, l.dx, l.dy = bulletFired, dx, dy
	w.PlaySound(soundset.Bullet)
}

func bulletTowards(from, to byte) int8 {
	if to < from {
		return -bulletSpeed
	}
	return bulletSpeed
}

// step moves the bullet, or off the screen it's out (BulletMove).
func (l *atariBullet) step() {
	l.x += byte(l.dx)
	l.y += byte(l.dy)
	if l.x < bulletMinX || l.x >= bulletMaxX || l.y >= bulletMaxY {
		l.state = bulletOut
	}
}

// left and top are the pixel and the line of its top-left corner.
func (l atariBullet) left() int { return clockLeft(l.x) }
func (l atariBullet) top() int  { return int(l.y) - atariTop }

func clockLeft(x byte) int { return (int(x)-atariLeft)*3>>1 + pixel.TouchLeft }

// Dots are the bullets as the screen shows them: that game's missiles are
// over the playfield and under all its sprites, and as many as there are
// show on a line.
func (b *AtariBullets) Dots() []screen.Dot {
	var out []screen.Dot
	for _, l := range b.list {
		if l.state != bulletOut {
			out = append(out, l.dot(b.colour))
		}
	}
	return out
}

func (l atariBullet) dot(colour byte) screen.Dot {
	return screen.Dot{X: l.left(), Y: l.top(), Width: 3, Height: 2, Colour: colour}
}

func (b *AtariBullets) Sprites() int         { return 0 }
func (b *AtariBullets) Draw([]screen.Sprite) {}

// Tick: a touch counts until the next tick's look at Touches.
func (b *AtariBullets) Tick(World) { b.hit = false }

func (b *AtariBullets) Touches(_, _ byte) bool { return b.hit }
