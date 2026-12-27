package hazard

import (
	"fmt"

	"jumpman/internal/data"
	"jumpman/internal/pixel"
	"jumpman/internal/screen"
	"jumpman/internal/soundset"
)

// Hail is stones that fall straight down from above the player, bounce at
// random off whatever the level has drawn, girders, ladders, ropes and
// bombs, and fall on; out of the play area they fall again from above the
// player. They kill on touch. Modelled on the Atari 800 Jumpman's level 13,
// HAILSTONES (HailHandler). Jumpman Junior's own are the kind "stones".
//
//	{"kind": "hail", "count": 4, "colours": [14, 10, 11, 9]}
//
// count is how many, 1-4 (4 if left out). All of them show in the same one
// of colours, the next each frame, each 2-15 (white if left out).
//
// As in that game:
//   - they move 2 lines on a tick of their own, as often as the game's but
//     never stopping for the player's falls;
//   - all start at once, and stay together until chance parts them;
//   - a stone touching something as its tick comes bounces, down, right or
//     left at random, a third each: up 4 lines and down 12, 9 ticks in which
//     nothing stops it;
//   - they stand still from a death until the next life starts, where they
//     are, but while they touch the player (DeadFrame);
//   - what a stone touches on the screen kills, to the pixel, by the
//     player's body (World.TouchesPlayer), looked at every frame.
type hail struct {
	colours []byte
	stones  []hailstone

	out    bool // play has started
	wait   int  // frames to the next step
	colour int  // the one of colours that shows
	hit    bool // one has touched the player since the last tick
	woken  bool // falling though the player is dead
}

type hailstone struct {
	on       bool
	clock, y int // its top-left corner, in the Atari's colour clocks and in lines
	path     int // the bounce, 0-2
	step     int // the bounce's next step, from 1; 0 when falling
}

const (
	maxHail     = 4
	hailTop     = -30 // the line they start at
	hailBottom  = 170 // from this one on they've left the play area
	hailAside   = 3   // clocks right of the player's left edge: their middle
	hailFall    = 2   // lines a step
	hailPattern = 0xA4
	hailColour  = 15
)

// hailBounces are the bounces' steps, in clocks and lines (BouncePage): down,
// right and left. A step straight down ends each.
var hailBounces = [3][8][2]int{
	{{0, -2}, {0, -2}, {0, 0}, {0, 2}, {0, 2}, {0, 2}, {0, 2}, {0, 2}},
	{{2, -2}, {2, -2}, {2, 0}, {2, 2}, {2, 2}, {0, 2}, {0, 2}, {0, 2}},
	{{-2, -2}, {-2, -2}, {-2, 0}, {-2, 2}, {-2, 2}, {0, 2}, {0, 2}, {0, 2}},
}

// hailArt is a stone, a missile of that game: a character a colour clock wide
// and a line high.
var hailArt = []string{"##", "##"}

// hailBounce is a bounce's sound: JMJ's stones'; JM's set has JM's clatter
// (BounceSound).
var hailBounce = soundset.Songs("hail/bounce", 26)

func init() {
	art := data.Sprite{"###.............", "###............."}
	for i := 2; i < len(art); i++ {
		art[i] = "................"
	}
	Register(Kind{Name: "hail", New: newHail, Slots: []byte{hailPattern},
		Sprites: map[byte]data.Sprite{hailPattern: art}, Sounds: []soundset.Event{hailBounce}})
}

func newHail(settings []byte, _ Level) (Hazard, error) {
	var s struct {
		Count   *int  `json:"count"`
		Colours []int `json:"colours"`
	}
	if err := Decode(settings, &s); err != nil {
		return nil, err
	}
	n := maxHail
	if s.Count != nil {
		n = *s.Count
	}
	if n < 1 || n > maxHail {
		return nil, fmt.Errorf(`"count" is %d: it should be 1-%d`, n, maxHail)
	}
	h := &hail{stones: make([]hailstone, n), colours: []byte{hailColour}}
	for i, c := range s.Colours {
		if c < 2 || c > 15 {
			return nil, fmt.Errorf(`"colours" has %d: they should be 2-15`, c)
		}
		if i == 0 {
			h.colours = nil
		}
		h.colours = append(h.colours, byte(c))
	}
	return h, nil
}

func (h *hail) Sprites() int { return len(h.stones) }

// Start: none is falling. The first tick comes with the first frame of play
// up to speed 4, and a frame later for each speed beyond it: that game counts
// at speed 4 until play starts.
func (h *hail) Start(w World) {
	clear(h.stones)
	h.out, h.hit, h.woken = false, false, false
	h.colour = max(len(h.colours)-2, 0)
	h.wait = max(w.Speed()-3, 1)
}

// Restart: what killed the player is over; the stones stay where they are.
func (h *hail) Restart(World) { h.hit, h.woken = false, false }

// Frame: a look at what touches, the next colour, and on their tick a step.
func (h *hail) Frame(w World) {
	h.hit = h.hit || h.touch(w)
	h.out = true
	h.count(w, true)
}

// DeadFrame: they stand still, their ticks going on, but as in that game a
// touch sets them falling (it makes the player's state falling, not dead):
// past a player lying dead for as long as one touches, and once one has
// touched a player appearing until the life starts.
func (h *hail) DeadFrame(w World, p DeadPhase) {
	if !h.out {
		return
	}
	h.woken = h.touch(w) || h.woken && p != Lying || p == Alive
	h.count(w, h.woken)
}

// touch: whether what the last frame showed touches the player
// (DefaultFrameHook).
func (h *hail) touch(w World) bool {
	for _, s := range h.stones {
		if s.on && w.TouchesPlayer(hailArt, s.x(), s.y) {
			return true
		}
	}
	return false
}

// count is a frame of their ticks and of their colours (HailColorHandler),
// with a step on the tick if they fall.
func (h *hail) count(w World, fall bool) {
	h.colour = (h.colour + 1) % len(h.colours)
	if h.wait--; h.wait > 0 {
		return
	}
	h.wait = w.Speed()
	if fall {
		for i := range h.stones {
			h.stones[i].fall(w)
		}
	}
}

// fall is a stone's step: one that's out starts above the player, the others
// go on, a bounce beginning where they touch something.
func (s *hailstone) fall(w World) {
	if !s.on {
		x, _ := w.PlayerAt()
		*s = hailstone{on: true, clock: pixel.Clock(x-1) + hailAside, y: hailTop}
		return
	}
	if s.step == 0 && w.TouchesField(hailArt, s.x(), s.y) {
		s.path, s.step = hailPath(w), 1
		w.PlaySound(hailBounce)
	}
	dx, dy := 0, hailFall
	if s.step != 0 {
		if path := hailBounces[s.path]; s.step <= len(path) {
			dx, dy = path[s.step-1][0], path[s.step-1][1]
			s.step++
		} else {
			s.step = 0
		}
	}
	s.clock += dx
	if s.y += dy; s.y >= hailBottom {
		s.on = false
	}
}

// hailPath is a bounce at random (StartBounce).
func hailPath(w World) int {
	for {
		if r := w.Random() & 3; r != 0 {
			return int(r) - 1
		}
	}
}

// x is the pixel the stone's left edge is on, a clock being one and a half.
func (s hailstone) x() int { return s.clock*3>>1 + pixel.TouchLeft }

// Tick: a touch counts until the next tick's look at Touches.
func (h *hail) Tick(World) { h.hit = false }

func (h *hail) Touches(_, _ byte) bool { return h.hit }

func (h *hail) Draw(sp []screen.Sprite) {
	for i, s := range h.stones {
		sp[i] = screen.Sprite{Y: hiddenY, Pattern: hailPattern}
		if x := s.x(); s.on && x >= 0 && x < screen.Width {
			sp[i] = screen.Sprite{X: byte(x), Y: byte(s.y - 1), Pattern: hailPattern, Colour: h.colours[h.colour]}
		}
	}
}
