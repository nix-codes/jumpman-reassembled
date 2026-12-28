package hazard

import (
	"errors"
	"fmt"

	"jumpman/internal/pixel"
	"jumpman/internal/screen"
	"jumpman/internal/soundset"
)

// Seekers walk a grid of places, along the ways that join them, after the
// player, and kill on touch. Modelled on the Atari 800 Jumpman's level 27,
// ROBOTS III (RobotHandler).
//
//	{"kind": "seekers",
//	 "seekers": [{"x": 26, "y": 128, "colour": 10}],
//	 "places": [{"x": 26, "y": 128}, {"x": 50, "y": 128}, {"x": 50, "y": 96}],
//	 "ways": [[1, 2]],
//	 "opened": [{"way": [2, 3], "bombs": [{"x": 104, "y": 68}]}]}
//
// x, y is a seeker's top-left corner; it starts at one of the places. A way
// joins two of them, counted from 1, straight across or down. One of "opened"
// is shut until any of its bombs is taken: the bomb's script draws what it goes
// by. colour is 2-15 (15, white, if left out).
//
// As in that game:
//   - they take a step, 2 clocks (3 pixels) or 2 lines, on a tick of their own,
//     as often as the game's but never stopping for the player's falls;
//   - at a place a seeker looks where the player is, across or up and down, one
//     or the other at random, and goes the way that leads there, to the next
//     place. With none it stands, and looks again on the next tick;
//   - they stand still from a death until the next life starts, where they are,
//     touching the player or not;
//   - now and then, 1 frame in 8 at random, one touching the player or another
//     bleeps;
//   - what a seeker's picture touches on the screen kills, to the pixel, by the
//     player's body (World.TouchesPlayer), looked at every frame.
type seekers struct {
	places []seekerPlace
	opened []seekerWay
	c      []seeker

	open    []bool // of opened
	out     bool   // shown
	wait    int    // frames to the next step
	picture int    // 0-3, of seekerArt, the next each step
	hit     bool   // one has touched the player since the last tick
}

// seekerPlace is a place, in clocks and lines, and the place each way from it
// leads to, -1 for none.
type seekerPlace struct {
	x, y int
	to   [4]int
}

// seekerWay is one of "opened": the way between places a and b, and its bombs.
type seekerWay struct {
	a, b  int
	bombs []Cell
}

type seeker struct {
	start  int // the place it starts at
	colour byte

	x, y   int // its top-left corner, in clocks and lines
	at     int // the place it's at, or going to
	dx, dy int
	steps  int // left to it
}

// The ways out of a place.
const (
	seekerUp = iota
	seekerDown
	seekerLeft
	seekerRight
)

const (
	maxSeekers      = 4
	maxSeekerPlaces = 64
	seekerStep      = 2 // clocks or lines
	seekerPattern   = hunterPattern
	seekerClocks    = 8
	seekerHeight    = 10
	seekerColour    = 15
)

// seekerBleep is one touching something: JMJ's chaser; JM's set has JM's 8
// bleeps, at random (ChatterSounds).
var seekerBleep = soundset.Songs("seekers/bleep", 37)

func init() {
	Register(Kind{Name: "seekers", New: newSeekers, Slots: []byte{0xA4, 0xA8, 0xAC, 0xB0},
		Sprites: clockSprites(seekerArt[:]), Sounds: []soundset.Event{seekerBleep}})
}

// seekerArt is JM's robot (RobotGfx), its 4 pictures, a character a colour
// clock wide and a line high.
var seekerArt = [4][]string{
	{"........", ".#....#.", "#.#..#.#", "...##...", "..####..", ".###.##.", ".##..##.", "..####..", "...##...", "..####.."},
	{"#......#", ".#....#.", "..#..#..", "...##...", "..####..", ".##.###.", ".##..##.", "..####..", "...##...", ".##..##."},
	{"..#..#..", ".#....#.", "..#..#..", "...##...", "..####..", ".##..##.", ".##.###.", "..####..", "...##...", "..####.."},
	{"........", ".#....#.", "..#..#..", "...##...", "..####..", ".##..##.", ".###.##.", "..####..", "...##...", ".##..##."},
}

func newSeekers(settings []byte, level Level) (Hazard, error) {
	type point struct {
		X int `json:"x"`
		Y int `json:"y"`
	}
	var s struct {
		Seekers []struct {
			X      int  `json:"x"`
			Y      int  `json:"y"`
			Colour *int `json:"colour"`
		} `json:"seekers"`
		Places []point  `json:"places"`
		Ways   [][2]int `json:"ways"`
		Opened []struct {
			Way   [2]int  `json:"way"`
			Bombs []point `json:"bombs"`
		} `json:"opened"`
	}
	if err := Decode(settings, &s); err != nil {
		return nil, err
	}
	if len(s.Seekers) == 0 || len(s.Seekers) > maxSeekers {
		return nil, fmt.Errorf(`"seekers" has %d: there should be 1-%d`, len(s.Seekers), maxSeekers)
	}
	if len(s.Places) == 0 || len(s.Places) > maxSeekerPlaces {
		return nil, fmt.Errorf(`"places" has %d: there should be 1-%d`, len(s.Places), maxSeekerPlaces)
	}
	if len(s.Ways) == 0 {
		return nil, errors.New(`"ways" is missing: without them the seekers never move`)
	}
	h := &seekers{}
	for i, p := range s.Places {
		clock := pixel.Clock(p.X)
		if clock < 0 || clock > pixel.TouchWidth-seekerClocks || p.Y < 0 || p.Y > screen.PlayHeight-seekerHeight {
			return nil, fmt.Errorf("place %d is at x %d, y %d: x should be %d-%d and y 0-%d", i+1, p.X, p.Y,
				clockPixel(0), clockPixel(pixel.TouchWidth-seekerClocks), screen.PlayHeight-seekerHeight)
		}
		h.places = append(h.places, seekerPlace{x: clock, y: p.Y, to: [4]int{-1, -1, -1, -1}})
	}
	// Each way is joined to see that no two leave a place the same way, and
	// those opened later taken off again.
	for i, w := range s.Ways {
		if err := h.join(w[0]-1, w[1]-1); err != nil {
			return nil, fmt.Errorf(`"ways" %d: %w`, i+1, err)
		}
	}
	for i, o := range s.Opened {
		w := seekerWay{a: o.Way[0] - 1, b: o.Way[1] - 1}
		if err := h.join(w.a, w.b); err != nil {
			return nil, fmt.Errorf(`"opened" %d: %w`, i+1, err)
		}
		if len(o.Bombs) == 0 {
			return nil, fmt.Errorf(`"opened" %d: "bombs" is missing: without them it never opens`, i+1)
		}
		for _, b := range o.Bombs {
			c, ok := level.PixelBomb(b.X, b.Y)
			if !ok {
				return nil, fmt.Errorf(`"opened" %d: the level has no bomb at x %d, y %d, or two in its map cell`, i+1, b.X, b.Y)
			}
			w.bombs = append(w.bombs, c)
		}
		h.opened = append(h.opened, w)
	}
	h.shut()
	for i, sc := range s.Seekers {
		c := seeker{start: -1, colour: seekerColour}
		if sc.Colour != nil {
			if *sc.Colour < 2 || *sc.Colour > 15 {
				return nil, fmt.Errorf(`seeker %d: "colour" is %d: it should be 2-15`, i+1, *sc.Colour)
			}
			c.colour = byte(*sc.Colour)
		}
		for k, p := range h.places {
			if p.x == pixel.Clock(sc.X) && p.y == sc.Y {
				c.start = k
			}
		}
		if c.start < 0 {
			return nil, fmt.Errorf("seeker %d starts at x %d, y %d: it should be at one of the places", i+1, sc.X, sc.Y)
		}
		h.c = append(h.c, c)
	}
	return h, nil
}

// join opens the way between places a and b, from 0.
func (h *seekers) join(a, b int) error {
	for _, n := range []int{a, b} {
		if n < 0 || n >= len(h.places) {
			return fmt.Errorf("it joins place %d: it should be 1-%d", n+1, len(h.places))
		}
	}
	p, q := &h.places[a], &h.places[b]
	dx, dy := q.x-p.x, q.y-p.y
	if (dx == 0) == (dy == 0) || dx%seekerStep != 0 || dy%seekerStep != 0 {
		return fmt.Errorf("it goes %d clocks across and %d lines down: it should be straight, and a whole number of %ds", dx, dy, seekerStep)
	}
	there, back := seekerUp, seekerDown
	switch {
	case dy > 0:
		there, back = seekerDown, seekerUp
	case dx < 0:
		there, back = seekerLeft, seekerRight
	case dx > 0:
		there, back = seekerRight, seekerLeft
	}
	if p.to[there] >= 0 || q.to[back] >= 0 {
		return fmt.Errorf("place %d or %d has a way there already", a+1, b+1)
	}
	p.to[there], q.to[back] = b, a
	return nil
}

// shut takes the ways that bombs open off again.
func (h *seekers) shut() {
	h.open = make([]bool, len(h.opened))
	for _, w := range h.opened {
		for _, e := range [][2]int{{w.a, w.b}, {w.b, w.a}} {
			to := &h.places[e[0]].to
			for k := range to {
				if to[k] == e[1] {
					to[k] = -1
				}
			}
		}
	}
}

func (h *seekers) Sprites() int { return len(h.c) }

// Start: each at its place, shown from the first tick, which comes as the
// hail's; they set off on the next.
func (h *seekers) Start(w World) {
	h.shut()
	h.out, h.hit, h.picture = false, false, 0
	h.wait = max(w.Speed()-3, 1)
	for i := range h.c {
		c := &h.c[i]
		p := h.places[c.start]
		*c = seeker{start: c.start, colour: c.colour, x: p.x, y: p.y, at: c.start}
	}
}

// Restart: what killed the player is over; the seekers stay where they are.
func (h *seekers) Restart(World) { h.hit = false }

// BombTaken opens the bomb's way (BombAction1, BombAction2).
func (h *seekers) BombTaken(_ World, row, col int) {
	for i, w := range h.opened {
		for _, b := range w.bombs {
			if b == (Cell{Row: row, Col: col}) && !h.open[i] {
				h.open[i] = true
				h.join(w.a, w.b) // checked as the file was read
			}
		}
	}
}

// Frame: a look at what touches, on their tick a step, and the bleeps.
func (h *seekers) Frame(w World) {
	touch, meet := h.touch(w), h.meet()
	h.hit = h.hit || touch
	h.count(w, true)
	if w.Random()&7 == 0 && (touch || meet) {
		w.PlaySound(seekerBleep)
	}
}

// DeadFrame: they stand still, their ticks going on, until the frame the life
// starts with. Unlike other levels', this one's frame hook leaves a dead player
// be, so that touching them sets nothing going.
func (h *seekers) DeadFrame(w World, p DeadPhase) {
	if h.out {
		h.count(w, p == Alive)
	}
}

// touch: whether what the last frame showed touches the player (FrameHook).
func (h *seekers) touch(w World) bool {
	for _, c := range h.c {
		if h.out && w.TouchesPlayer(seekerArt[h.picture], clockPixel(c.x), c.y) {
			return true
		}
	}
	return false
}

// meet: whether two of them touch each other.
func (h *seekers) meet() bool {
	art := seekerArt[h.picture]
	for i, a := range h.c {
		for _, b := range h.c[:i] {
			dx, dy := a.x-b.x, a.y-b.y
			for y := range art {
				for x := range art[y] {
					bx, by := x+dx, y+dy
					if h.out && art[y][x] == '#' && by >= 0 && by < len(art) && bx >= 0 && bx < len(art[by]) && art[by][bx] == '#' {
						return true
					}
				}
			}
		}
	}
	return false
}

// count is a frame of their ticks, with a step on the tick if they move; the
// first only shows them (RobotsReady).
func (h *seekers) count(w World, move bool) {
	if h.wait--; h.wait > 0 {
		return
	}
	h.wait = w.Speed()
	if !move {
		return
	}
	if !h.out {
		h.out = true
		return
	}
	h.picture = (h.picture + 1) % len(seekerArt)
	for i := range h.c {
		c := &h.c[i]
		if c.steps == 0 {
			h.choose(w, c)
		}
		if c.steps > 0 {
			c.steps--
			c.x += c.dx
			c.y += c.dy
		}
	}
}

// choose sends c, at a place, on the way towards the player, if there is one
// (AtJunction, ChooseDirection).
func (h *seekers) choose(w World, c *seeker) {
	x, y := w.PlayerAt()
	var way int
	if seekerAcross(w) {
		if way = seekerLeft; pixel.Clock(x-1) >= c.x {
			way = seekerRight
		}
	} else {
		if way = seekerUp; y+1 >= c.y {
			way = seekerDown
		}
	}
	p := h.places[c.at]
	if p.to[way] < 0 {
		return
	}
	c.at = p.to[way]
	q := h.places[c.at]
	c.steps = max(q.x-p.x, p.x-q.x, q.y-p.y, p.y-q.y) / seekerStep
	c.dx, c.dy = (q.x-p.x)/c.steps, (q.y-p.y)/c.steps
}

// seekerAcross: whether a seeker looks across, not up and down, at random.
func seekerAcross(w World) bool { return w.Random()&1 != 0 }

// Tick: a touch counts until the next tick's look at Touches.
func (h *seekers) Tick(World) { h.hit = false }

func (h *seekers) Touches(_, _ byte) bool { return h.hit }

func (h *seekers) Draw(s []screen.Sprite) {
	for i, c := range h.c {
		s[i] = clockSprite(clockPixel(c.x), c.y, seekerPattern+4*byte(h.picture), c.colour, h.out)
	}
}
