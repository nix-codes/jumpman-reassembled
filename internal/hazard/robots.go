package hazard

import (
	"errors"
	"fmt"

	"jumpman/internal/data"
	"jumpman/internal/screen"
)

// Robots walk fixed paths, a group of legs at a time, and kill on touch.
// They show and idle from the start; each bomb taken releases every
// waiting robot's next group, and after its last group a robot goes back
// to its first. Modelled on Jumpman's level 2, ROBOTS I (RobotHandler).
//
//	{"kind": "robots", "robots": [
//	  {"x": 167, "y": 157, "groups": [[[2, 0, 6], [0, -2, 32]], [[-2, 0, 10]]]}
//	]}
//
// x and y are where a robot starts, as a sprite position. A leg is
// [dx, dy, steps]: the robot moves dx, dy pixels (each -4 to 4) on each
// of steps (1-255) game-speed ticks. colour is 2-15 (15, white, if left
// out).
//
// As in the original, a bomb taken while a robot is still walking a group
// doesn't wait for it: that robot stays on its path and is released by
// the next bomb taken after it stops. Robots keep their place when the
// player loses a life.
//
// The state is the original's, so a Z80 version is a table walk: each
// robot's legs are one table of 3-byte entries, a group ending with an
// entry of 0 steps (the original's PATH_WAIT), and the robot keeps its
// place in the table, the steps left of its leg and its position.
type robots struct {
	r     []robot
	step  byte // the animation's frame, 0-1
	clock byte // frames to the next one
}

type robot struct {
	// Its settings.
	startX, startY byte
	colour         byte
	legs           []leg // its groups, each ending with a wait

	// Its state, set by Start.
	x, y  byte
	next  byte // the entry in legs it reads next
	steps byte // ticks left on its leg; 0 = waiting for a bomb
	dx    byte // its leg's move, as bytes that wrap (-2 is $FE)
	dy    byte
}

// leg is a table entry: a move, or with 0 steps the end of a group.
type leg struct{ dx, dy, steps byte }

const (
	maxRobots    = 4
	maxRobotLegs = 85 // a robot's table, waits included: 255 bytes
	robotMaxMove = 4
	robotPattern = 0xE4 // its 2 frames: $E4, $E8, level 11's chaser grown (its
	// smaller frames float above the floor)
	robotFrames   = 8 // frames between animation steps
	robotColour   = 15
	soundReleased = 37 // the chaser's sound, as a robot sets off
)

// robotHitbox: the player dies closer than this to a robot (the patrol's).
var robotHitbox = data.Hitbox{Below: 8, Above: 8, Right: 6, Left: 6}

func init() {
	Register(Kind{Name: "robots", New: newRobots})
}

func newRobots(settings []byte, _ Level) (Hazard, error) {
	var s struct {
		Robots []struct {
			X      int        `json:"x"`
			Y      int        `json:"y"`
			Colour *int       `json:"colour"`
			Groups [][][3]int `json:"groups"`
		} `json:"robots"`
	}
	if err := Decode(settings, &s); err != nil {
		return nil, err
	}
	if len(s.Robots) == 0 || len(s.Robots) > maxRobots {
		return nil, fmt.Errorf(`"robots" has %d: there should be 1-%d`, len(s.Robots), maxRobots)
	}
	h := &robots{}
	for i, sr := range s.Robots {
		r := robot{colour: robotColour}
		if sr.Colour != nil {
			r.colour = byte(*sr.Colour)
			if *sr.Colour < 2 || *sr.Colour > 15 {
				return nil, fmt.Errorf(`robot %d: "colour" is %d: it should be 2-15`, i+1, *sr.Colour)
			}
		}
		if err := checkRobotPlace(sr.X, sr.Y); err != nil {
			return nil, fmt.Errorf("robot %d: it starts at %w", i+1, err)
		}
		r.startX, r.startY = byte(sr.X), byte(sr.Y)
		if len(sr.Groups) == 0 {
			return nil, fmt.Errorf(`robot %d: "groups" is missing: without them it never moves`, i+1)
		}
		// Walk the path as it will be walked, every group once, so that
		// a robot never leaves the screen or lands on Y 208.
		x, y := sr.X, sr.Y
		for g, group := range sr.Groups {
			if len(group) == 0 {
				return nil, fmt.Errorf("robot %d: group %d has no legs", i+1, g+1)
			}
			for l, lg := range group {
				dx, dy, n := lg[0], lg[1], lg[2]
				where := fmt.Sprintf("robot %d: group %d, leg %d", i+1, g+1, l+1)
				if dx < -robotMaxMove || dx > robotMaxMove || dy < -robotMaxMove || dy > robotMaxMove || dx == 0 && dy == 0 {
					return nil, fmt.Errorf("%s: it moves %d, %d: each should be -%d to %d, not both 0", where, dx, dy, robotMaxMove, robotMaxMove)
				}
				if n < 1 || n > 255 {
					return nil, fmt.Errorf("%s: %d steps: it should be 1-255", where, n)
				}
				for range n {
					x, y = x+dx, y+dy
					if err := checkRobotPlace(x, y); err != nil {
						return nil, fmt.Errorf("%s goes to %w", where, err)
					}
				}
				r.legs = append(r.legs, leg{byte(dx), byte(dy), byte(n)})
			}
			r.legs = append(r.legs, leg{})
		}
		if len(r.legs) > maxRobotLegs {
			return nil, fmt.Errorf("robot %d: %d legs and groups: there should be at most %d", i+1, len(r.legs), maxRobotLegs)
		}
		h.r = append(h.r, r)
	}
	return h, nil
}

// checkRobotPlace: a robot's sprite stays on the screen, and off Y 208.
func checkRobotPlace(x, y int) error {
	switch {
	case x < 0 || x > 255 || y < 0 || y > maxSpriteY:
		return fmt.Errorf("x %d, y %d: x should be 0-255 and y 0-%d", x, y, maxSpriteY)
	case y == 0xD0:
		return errors.New("y 208, which hides the sprites after it")
	}
	return nil
}

func (h *robots) Sprites() int { return len(h.r) }

// Start: each robot at its start, waiting for the first bomb.
func (h *robots) Start(World) {
	for i := range h.r {
		r := &h.r[i]
		r.x, r.y = r.startX, r.startY
		r.next, r.steps, r.dx, r.dy = 0, 0, 0, 0
	}
	h.step, h.clock = 0, robotFrames
}

// BombTaken: every waiting robot sets off on its next group.
func (h *robots) BombTaken(w World, _, _ int) {
	for i := range h.r {
		if r := &h.r[i]; r.steps == 0 {
			w.PlaySound(soundReleased)
			r.nextLeg()
		}
	}
}

// nextLeg reads the robot's next entry, going back to the first after the
// last; an end of group leaves it waiting.
func (r *robot) nextLeg() {
	l := r.legs[r.next]
	if r.next++; int(r.next) == len(r.legs) {
		r.next = 0
	}
	r.dx, r.dy, r.steps = l.dx, l.dy, l.steps
}

// Tick: each walking robot takes a step, and at its leg's end reads the
// next one.
func (h *robots) Tick(World) {
	for i := range h.r {
		r := &h.r[i]
		if r.steps == 0 {
			continue
		}
		r.x += r.dx
		r.y += r.dy
		if r.steps--; r.steps == 0 {
			r.nextLeg()
		}
	}
}

// Frame: the animation, a step every 8 frames whatever the game's speed,
// walking or waiting.
func (h *robots) Frame(World) {
	if h.clock--; h.clock == 0 {
		h.clock = robotFrames
		h.step ^= 1
	}
}

func (h *robots) Draw(s []screen.Sprite) {
	for i, r := range h.r {
		s[i] = screen.Sprite{Y: r.y, X: r.x, Pattern: robotPattern + 4*h.step, Colour: r.colour}
	}
}

func (h *robots) Touches(x, y byte) bool {
	for _, r := range h.r {
		if Hits(robotHitbox, x, y, screen.Sprite{Y: r.y, X: r.x}) {
			return true
		}
	}
	return false
}
