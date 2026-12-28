package hazard

import (
	"fmt"

	"jumpman/internal/pixel"
	"jumpman/internal/screen"
)

// Elevators sink a line at a time, and from the bottom start again at the
// top. They hold the player up as a girder does (Floor), as platforms do: one
// standing on it goes down with it. They don't harm. Only on a level with the
// Atari's player. Modelled on the Atari 800 Jumpman's level 29, GOING DOWN
// (LiftHandler, RideHook).
//
//	{"kind": "elevators", "elevators": [{"x": 116, "top": -32, "bottom": 169, "colour": 5}]}
//
// x is the left edge, top the line its upper edge starts at, over the screen
// if below 0, and bottom the last one it's at; colour 2-15 (15, white, if
// left out).
//
// As in that game, there's no chance in it:
//   - they take a step every game-speed tick, by a count of their own that
//     goes on through the player's falls, and show from the first on;
//   - they stand still from a death until the next life starts, where they
//     are, and once the last bomb is taken, but while a bullet touches the
//     player (DeadFrame);
//   - unlike platforms, they hold up a player a bullet touches, too, as the
//     level's girders do.
type elevators struct {
	list []elevator

	began bool // play has
	out   bool // shown
	wait  int  // frames to the next step
	woken waking
	shown []Footing // as the last frame showed them
}

type elevator struct {
	clock, top, bottom int
	colour             byte
	y                  int
}

const (
	elevatorPattern = 0xA4
	elevatorClocks  = 16
	elevatorHeight  = 6
	maxElevators    = 4
	elevatorColour  = 15
	elevatorHighest = -32 // a sprite's height over the screen
)

// elevatorArt is its picture (LiftGfx, at double width), a character a colour
// clock wide and a line high.
var elevatorArt = []string{
	"################", "################", "##..##....##..##", "##..##....##..##", "################", "################",
}

func init() {
	Register(Kind{Name: "elevators", New: newElevators, Slots: []byte{0xA4, 0xA8}, Sprites: wideSprites(elevatorPattern, elevatorArt)})
}

func newElevators(settings []byte, _ Level) (Hazard, error) {
	var s struct {
		Elevators []struct {
			X      int  `json:"x"`
			Top    int  `json:"top"`
			Bottom int  `json:"bottom"`
			Colour *int `json:"colour"`
		} `json:"elevators"`
	}
	if err := Decode(settings, &s); err != nil {
		return nil, err
	}
	if n := len(s.Elevators); n == 0 || n > maxElevators {
		return nil, fmt.Errorf(`"elevators" has %d: there should be 1-%d`, n, maxElevators)
	}
	h := &elevators{}
	for i, o := range s.Elevators {
		e := elevator{clock: pixel.Clock(o.X), top: o.Top, bottom: o.Bottom, colour: elevatorColour}
		if last := pixel.TouchWidth - elevatorClocks; e.clock < 0 || e.clock > last {
			return nil, fmt.Errorf(`elevator %d: "x" is %d: it should be %d-%d`, i+1, o.X, clockPixel(0), clockPixel(last))
		}
		if last := screen.PlayHeight - elevatorHeight; e.top < elevatorHighest || e.bottom > last || e.top >= e.bottom {
			return nil, fmt.Errorf(`elevator %d: "top" is %d and "bottom" %d: they should be %d-%d, the top first`, i+1, e.top, e.bottom, elevatorHighest, last)
		}
		if o.Colour != nil {
			if *o.Colour < 2 || *o.Colour > 15 {
				return nil, fmt.Errorf(`elevator %d: "colour" is %d: it should be 2-15`, i+1, *o.Colour)
			}
			e.colour = byte(*o.Colour)
		}
		h.list = append(h.list, e)
	}
	return h, nil
}

func (h *elevators) Sprites() int { return 2 * len(h.list) }

// Start: at the top, not shown until the first tick, which comes as the hail's.
func (h *elevators) Start(w World) {
	h.began, h.out, h.woken, h.shown = false, false, waking{}, nil
	h.wait = max(w.Speed()-3, 1)
	for i := range h.list {
		h.list[i].y = h.list[i].top
	}
}

// Frame: what the last frame showed is what the player stands on in this one;
// and on their tick a step.
func (h *elevators) Frame(w World) {
	h.woken = waking{}
	h.shown = nil
	if h.out {
		for _, e := range h.list {
			h.shown = append(h.shown, Footing{Art: elevatorArt, X: clockPixel(e.clock), Y: e.y})
		}
	}
	h.began = true
	h.count(w, true)
}

// DeadFrame: they stand still, their ticks going on, but as in that game a
// bullet's touch sets them going, as the bullets (waking).
func (h *elevators) DeadFrame(w World, phase DeadPhase) {
	if h.began {
		on, _ := h.woken.dead(w, w.BulletTouches(), phase)
		h.count(w, on)
	}
}

// count is a frame of their ticks, with a step on the tick if they move.
func (h *elevators) count(w World, move bool) {
	if h.wait--; h.wait > 0 {
		return
	}
	h.wait = w.Speed()
	if !move {
		return
	}
	h.out = true
	for i := range h.list {
		e := &h.list[i]
		if e.y++; e.y > e.bottom {
			e.y = e.top
		}
	}
}

// Restart: what killed the player is over; the elevators stay where they are.
func (h *elevators) Restart(World) { h.woken = waking{} }

// Floor is where the last frame showed them.
func (h *elevators) Floor() []Footing { return h.shown }

func (h *elevators) Tick(World) {}

func (h *elevators) Touches(_, _ byte) bool { return false }

func (h *elevators) Draw(s []screen.Sprite) {
	for i, e := range h.list {
		for j := range 2 {
			sp := screen.Sprite{Y: hiddenY, Pattern: elevatorPattern}
			if h.out {
				sp = screen.Sprite{X: byte(clockPixel(e.clock) + 16*j), Y: byte(e.y - 1), Pattern: elevatorPattern + 4*byte(j), Colour: e.colour}
			}
			s[2*i+j] = sp
		}
	}
}
