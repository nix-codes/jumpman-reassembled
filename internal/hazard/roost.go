package hazard

import (
	"fmt"

	"jumpman/internal/pixel"
	"jumpman/internal/screen"
	"jumpman/internal/soundset"
)

// Roost is birds that rise from the bottom of the screen, drifting towards
// the player, and once level with them fly straight at them. They kill on
// touch. Modelled on the Atari 800 Jumpman's level 17, THE ROOST
// (BirdHandler). Jumpman Junior's own are the kind "birds".
//
//	{"kind": "roost", "y": 162, "birds": [{"x": 62}, {"x": 182}, {"x": 122}],
//	 "colours": [13, 4, 15], "every": 8}
//
// x, y is the top-left corner a bird starts at, each time. All of them show
// in the same one of colours, 2-15 (white if left out), the next every so
// many frames (8 if left out).
//
// As in that game, there's no chance in it:
//   - they move on a tick of their own, as often as the game's but never
//     stopping for the player's falls. A tick takes a bird 2 clocks (3
//     pixels) towards the player and 2 lines up, or none if it's level with
//     them;
//   - one touching anything of the playfield as its tick comes only backs
//     out of it, a line up, unless it's level with the player;
//   - one that would leave the screen's top is gone, and starts again on the
//     next tick;
//   - they stand still from a death until the next life starts, where they
//     are, but while they touch the player (DeadFrame);
//   - what a bird's picture touches on the screen kills, to the pixel, by
//     the player's body (World.TouchesPlayer), looked at every frame.
type roost struct {
	startY  int
	colours []byte
	every   int
	birds   []roostBird

	out     bool // play has started
	wait    int  // frames to the next step
	flap    int  // 0 or 1, turning each step (BirdAnim)
	colour  int  // the one of colours that shows
	shown   int  // the same as the birds last had it: they keep it past a death
	changes int  // frames to the next colour
	hit     bool // one has touched the player since the last tick
	woken   waking
}

type roostBird struct {
	startClock int
	on         bool
	clock, y   int // its top-left corner, in the Atari's colour clocks and in lines
	picture    int // of roostArt
}

const (
	maxRoost     = 4
	roostTop     = -27 // a line above this one it's gone
	roostRise    = 2   // lines a step
	roostDrift   = 2   // clocks a step
	roostLines   = 8
	roostEvery   = 8
	roostColour  = 15
	roostPattern = 0xA4
)

// roostArt is JM's bird (BirdGfx), a character a colour clock wide and a line
// high: held up by something, and two each of flying right, left, and rising
// to the right and to the left.
var roostArt = [9][]string{
	{"...##...", "..####..", ".######.", ".######.", ".######.", ".#.##.#.", "...##...", "..#..#.."},
	{"........", "........", "........", "#####.#.", "...#####", "#.####..", ".#......", "#......."},
	{"........", "###.....", ".###....", "..###.#.", "...#####", "#.####..", ".#......", "#......."},
	{"........", "........", "........", ".#.#####", "#####...", "..####.#", "......#.", ".......#"},
	{"........", ".....###", "....###.", ".#.###..", "#####...", "..####.#", "......#.", ".......#"},
	{"......#.", "......##", "...####.", "..####..", "#####..#", "...#.##.", "..#....#", "........"},
	{"..#...#.", ".###..##", "#######.", ".#####..", "..###..#", "...#.##.", "..#....#", "........"},
	{".#......", "##......", ".####...", "..####..", "#..#####", ".##.#...", "#....#..", "........"},
	{".#...#..", "##..###.", ".#######", "..#####.", "#..###..", ".##.#...", "#....#..", "........"},
}

// The first of roostArt's pictures of each.
const (
	roostHeld   = 0
	roostFliesR = 1
	roostFliesL = 3
	roostRisesR = 5
	roostRisesL = 7
)

// A step's sound, for as long as the step takes (its height is the frames),
// every other step: birds rising, or one flying at the player. JMJ has none
// for the first; the second's is its chaser's. JM's set has JM's (BirdSound).
var (
	roostRises = soundset.Event{Name: "roost/rise", JMJ: func(soundset.Context) {}}
	roostFlies = soundset.Songs("roost/chase", 37)
)

func init() {
	sprites := clockSprites(roostArt[:])
	var slots []byte
	for i := range roostArt {
		slots = append(slots, roostPattern+4*byte(i))
	}
	Register(Kind{Name: "roost", New: newRoost, Slots: slots, Sprites: sprites, Sounds: []soundset.Event{roostRises, roostFlies}})
}

func newRoost(settings []byte, _ Level) (Hazard, error) {
	var s struct {
		Y     int `json:"y"`
		Birds []struct {
			X int `json:"x"`
		} `json:"birds"`
		Colours []int `json:"colours"`
		Every   *int  `json:"every"`
	}
	if err := Decode(settings, &s); err != nil {
		return nil, err
	}
	if len(s.Birds) == 0 || len(s.Birds) > maxRoost {
		return nil, fmt.Errorf(`"birds" has %d: there should be 1-%d`, len(s.Birds), maxRoost)
	}
	if bottom := screen.PlayHeight - roostLines; s.Y < 0 || s.Y > bottom {
		return nil, fmt.Errorf(`"y" is %d: it should be 0-%d`, s.Y, bottom)
	}
	h := &roost{startY: s.Y, every: roostEvery, colours: []byte{roostColour}}
	if s.Every != nil {
		if h.every = *s.Every; h.every < 1 || h.every > 255 {
			return nil, fmt.Errorf(`"every" is %d: it should be 1-255 frames`, h.every)
		}
	}
	for i, b := range s.Birds {
		if left, right := clockPixel(0), clockPixel(pixel.TouchWidth-8); b.X < left || b.X > right {
			return nil, fmt.Errorf("bird %d: x is %d: it should be %d-%d", i+1, b.X, left, right)
		}
		h.birds = append(h.birds, roostBird{startClock: pixel.Clock(b.X)})
	}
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

func (h *roost) Sprites() int { return len(h.birds) }

// Start: none is there. The first tick comes as the hail's.
func (h *roost) Start(w World) {
	for i := range h.birds {
		h.birds[i] = roostBird{startClock: h.birds[i].startClock}
	}
	h.out, h.hit, h.woken = false, false, waking{}
	h.flap, h.colour, h.shown, h.changes = 0, 0, 0, h.every
	h.wait = max(w.Speed()-3, 1)
}

// Restart: what killed the player is over; the birds stay where they are.
func (h *roost) Restart(World) { h.hit, h.woken = false, waking{} }

// Frame: a look at what touches, and on their tick a step.
func (h *roost) Frame(w World) {
	h.woken = waking{}
	h.hit = h.hit || h.touch(w)
	h.out = true
	h.count(w, true)
}

// DeadFrame: they stand still, their ticks going on, but as in that game a
// touch sets them going (waking).
func (h *roost) DeadFrame(w World, p DeadPhase) {
	if !h.out {
		return
	}
	on, _ := h.woken.dead(w, h.touch(w), p)
	h.count(w, on)
}

// touch: whether what the last frame showed touches the player
// (DefaultFrameHook).
func (h *roost) touch(w World) bool {
	for _, b := range h.birds {
		if b.on && w.TouchesPlayer(roostArt[b.picture], clockPixel(b.clock), b.y) {
			return true
		}
	}
	return false
}

// count is a frame of their ticks and colours, with a step on the tick if
// they fly.
func (h *roost) count(w World, fly bool) {
	if h.changes--; h.changes == 0 {
		h.changes, h.colour = h.every, (h.colour+1)%len(h.colours)
	}
	if fly {
		h.shown = h.colour
	}
	if h.wait--; h.wait > 0 {
		return
	}
	h.wait = w.Speed()
	if fly {
		h.step(w)
	}
}

// step is a step of each, and its sound: one flying at the player drowns
// those rising.
func (h *roost) step(w World) {
	h.flap ^= 1
	rises, flies := false, false
	for i := range h.birds {
		r, f := h.birds[i].step(w, h.startY, h.flap)
		rises, flies = rises || r, flies || f
	}
	switch frames := byte(w.Speed()); {
	case h.flap != 0:
	case flies:
		w.PlaySoundAt(roostFlies, frames)
	case rises:
		w.PlaySoundAt(roostRises, frames)
	}
}

// step (MoveBird): whether it rose, or flew at the player.
func (b *roostBird) step(w World, startY, flap int) (rises, flies bool) {
	if !b.on {
		b.on, b.clock, b.y, b.picture = true, b.startClock, startY, roostHeld
		return false, false
	}
	x, y := w.PlayerAt()
	// A step up would put its top line on the player's, a line below their Y.
	level := b.y-roostRise == y+1
	if !level {
		if w.TouchesField(roostArt[b.picture], clockPixel(b.clock), b.y) {
			b.picture = roostHeld
			b.y--
			return false, false
		}
		if b.y-roostRise < roostTop {
			b.on = false
			return false, false
		}
		b.y -= roostRise
	}
	right := b.clock < pixel.Clock(x-1)
	if right {
		b.clock += roostDrift
	} else {
		b.clock -= roostDrift
	}
	switch {
	case level && right:
		b.picture = roostFliesR
	case level:
		b.picture = roostFliesL
	case right:
		b.picture = roostRisesR
	default:
		b.picture = roostRisesL
	}
	b.picture += flap
	return !level, level
}

// Tick: a touch counts until the next tick's look at Touches.
func (h *roost) Tick(World) { h.hit = false }

func (h *roost) Touches(_, _ byte) bool { return h.hit }

func (h *roost) Draw(s []screen.Sprite) {
	for i, b := range h.birds {
		s[i] = screen.Sprite{Y: hiddenY, Pattern: roostPattern}
		if x := clockPixel(b.clock); b.on && x >= 0 && x < screen.Width {
			s[i] = screen.Sprite{X: byte(x), Y: byte(b.y - 1), Pattern: roostPattern + 4*byte(b.picture), Colour: h.colours[h.shown]}
		}
	}
}
