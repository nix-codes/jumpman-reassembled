package hazard

import (
	"encoding/json"

	"jumpman/internal/screen"
	"jumpman/internal/soundset"
)

// Balls roll round on paths (paths.go), and kill on touch. Modelled on the
// Atari 800 Jumpman's level 18, ROLL ME OVER (BallHandler), whose balls go
// as the platforms of its level 16 do. Jumpman Junior's rolling stones are the
// kind "stones".
//
//	{"kind": "balls",
//	 "balls": [{"x": 20, "y": 120, "colour": 9, "path": "up"}],
//	 "paths": {"up": [[0, -2, 22], {"rest": 10}, [0, 2, 22], {"go": "up"}]}}
//
// The settings are the platforms': x, y the top-left corner, a move's dx in
// colour clocks, a pixel and a half each, its dy in lines.
//
// As in that game, there's no chance in it:
//   - they take a step every game-speed tick, by a count of their own that
//     goes on through the player's falls, and show from the first on;
//   - with each step of its path a ball starts it clicks, and flashes white
//     for that frame;
//   - they stand still from a death until the next life starts, where they
//     are, and once the last bomb is taken, but while they or a bullet touch
//     the player (DeadFrame);
//   - what a ball's picture touches on the screen kills, to the pixel, by the
//     player's body (World.TouchesPlayer), looked at every frame.
type balls struct {
	rounds
	hit  bool // one has touched the player since the last tick
	dead bool // one touched them in the last DeadFrame
}

const (
	ballPattern = 0xA4
	ballClocks  = 8
	ballHeight  = 6
	ballWhite   = 15
)

// ballArt are its pictures (BallGfx), a character a colour clock wide and a
// line high.
var ballArt = [4][]string{
	{"..####..", ".######.", ".#.####.", ".####.#.", ".######.", "..####.."},
	{"..####..", ".######.", ".##.###.", ".###.##.", ".######.", "..####.."},
	{"..####..", ".######.", ".###.##.", ".##.###.", ".######.", "..####.."},
	{"..####..", ".######.", ".####.#.", ".#.####.", ".######.", "..####.."},
}

// A ball starting a step of its path: JMJ's sound is its stones' bounce. JM's
// set has JM's (TurnSound).
var ballTurn = soundset.Songs("balls/turn", 26)

func init() {
	Register(Kind{Name: "balls", New: newBalls, Slots: []byte{0xA4, 0xA8, 0xAC, 0xB0},
		Sprites: clockSprites(ballArt[:]), Sounds: []soundset.Event{ballTurn}})
}

func newBalls(settings []byte, _ Level) (Hazard, error) {
	var s struct {
		Balls []roundStart                 `json:"balls"`
		Paths map[string][]json.RawMessage `json:"paths"`
	}
	if err := Decode(settings, &s); err != nil {
		return nil, err
	}
	r, err := newRounds("ball", s.Balls, s.Paths, ballClocks, ballHeight)
	if err != nil {
		return nil, err
	}
	return &balls{rounds: r}, nil
}

func (b *balls) Sprites() int { return len(b.p) }

func (b *balls) Start(w World) {
	b.start(w)
	b.hit = false
}

// Restart: what killed the player is over; the balls stay where they are.
func (b *balls) Restart(World) { b.hit, b.woken = false, waking{} }

// Frame: a look at what touches, and on their tick a step.
func (b *balls) Frame(w World) {
	b.woken = waking{}
	b.hit = b.hit || b.touch(w)
	b.began = true
	b.roll(w, true)
}

// DeadFrame: they stand still, their ticks going on, but as in that game a
// touch, a bullet's too, sets them going (waking).
func (b *balls) DeadFrame(w World, p DeadPhase) {
	if b.began {
		b.dead = b.touch(w)
		on, _ := b.woken.dead(w, b.dead || w.BulletTouches(), p)
		b.roll(w, on)
	}
}

// Wakes: their touch sets the bullets going too (DefaultFrameHook).
func (b *balls) Wakes() bool { return b.dead }

func (b *balls) roll(w World, move bool) {
	if b.count(w, move) {
		w.PlaySound(ballTurn)
	}
}

// touch: whether what the last frame showed touches the player
// (DefaultFrameHook).
func (b *balls) touch(w World) bool {
	if b.out {
		for _, o := range b.p {
			if w.TouchesPlayer(ballArt[b.picture], clockPixel(o.x), o.y) {
				return true
			}
		}
	}
	return false
}

// Tick: a touch counts until the next tick's look at Touches.
func (b *balls) Tick(World) { b.hit = false }

func (b *balls) Touches(_, _ byte) bool { return b.hit }

func (b *balls) Draw(s []screen.Sprite) {
	for i, o := range b.p {
		s[i] = screen.Sprite{Y: hiddenY, Pattern: ballPattern}
		if b.out {
			s[i] = screen.Sprite{X: byte(clockPixel(o.x)), Y: byte(o.y - 1), Pattern: ballPattern + 4*byte(b.picture), Colour: o.colour}
			if o.turned {
				s[i].Colour = ballWhite
			}
		}
	}
}
