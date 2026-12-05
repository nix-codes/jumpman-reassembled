package hazard

import (
	"fmt"

	"jumpman/internal/data"
	"jumpman/internal/screen"
	"jumpman/internal/soundset"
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
	r      []robot
	toggle byte // flips each tick: the walking frames' second (RobotAnimToggle)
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
	frame byte // 1-6, as robotSprites numbers them
}

// leg is a table entry: a move, or with 0 steps the end of a group.
type leg struct{ dx, dy, steps byte }

const (
	maxRobots    = 4
	maxRobotLegs = 85 // a robot's table, waits included: 255 bytes
	robotMaxMove = 4
	robotPattern = 0xA4 // frame 1 of robotSprites; frame n is robotPattern + 4(n-1)
	robotRaise   = 2    // its frames are 12 lines tall, the player's 10:
	// drawn 2 lines up, it stands where the player would at its Y
	robotColour = 15
)

// releasedSound is a robot setting off: level 11's chaser's sound.
var releasedSound = soundset.Songs("robots/released", 37)

// robotHitbox: the player dies closer than this to a robot's position
// (the patrol's, 2 lines more above for its height).
var robotHitbox = data.Hitbox{Below: 8, Above: 10, Right: 6, Left: 6}

func init() {
	Register(Kind{Name: "robots", New: newRobots, Slots: []byte{0xA4, 0xA8, 0xAC, 0xB0, 0xB4, 0xB8}, Sprites: robotSprites, Sounds: []soundset.Event{releasedSound}})
}

// robotSprites are JM's robot (RobotShape): its 6 frames of 8x12, one
// column in from the left as the player is drawn, in slots $A4-$B8.
var robotSprites = map[byte]data.Sprite{
	0xA4: { // 1: right, legs apart (also idle)
		"....##..........",
		"...####.........",
		"..###...........",
		"..###...........",
		"...####.........",
		"....##..........",
		"....##..........",
		"...#..#.........",
		"..#....#........",
		".#......#.......",
		".#......#.......",
		".#......#.......",
		"................",
		"................",
		"................",
		"................",
	},
	0xA8: { // 2: right, legs together (also idle)
		"....##..........",
		"...####.........",
		"..###...........",
		"..###...........",
		"...####.........",
		"....##..........",
		"....##..........",
		"...#..#.........",
		"..#....#........",
		".#......#.......",
		"..#....#........",
		"...#..#.........",
		"................",
		"................",
		"................",
		"................",
	},
	0xAC: { // 3: left, legs apart (also idle)
		"....##..........",
		"...####.........",
		".....###........",
		".....###........",
		"...####.........",
		"....##..........",
		"....##..........",
		"....##..........",
		"...#..#.........",
		"..#....#........",
		"..#....#........",
		"..#....#........",
		"................",
		"................",
		"................",
		"................",
	},
	0xB0: { // 4: left, legs together (also idle)
		"....##..........",
		"...####.........",
		".....###........",
		".....###........",
		"...####.........",
		"....##..........",
		"....##..........",
		"....##..........",
		"...#..#.........",
		"..#....#........",
		"...#..#.........",
		"....##..........",
		"................",
		"................",
		"................",
		"................",
	},
	0xB4: { // 5: climbing, legs apart
		"....##..........",
		"...####.........",
		"..##..##........",
		"..##..##........",
		"...####.........",
		"....##..........",
		"....##..........",
		"....##..........",
		"....##..........",
		"...#..#.........",
		"..#....#........",
		".#......#.......",
		"................",
		"................",
		"................",
		"................",
	},
	0xB8: { // 6: climbing, legs together
		"....##..........",
		"...####.........",
		"..##..##........",
		"..##..##........",
		"...####.........",
		"....##..........",
		"....##..........",
		"....##..........",
		"....##..........",
		"....##..........",
		"...#..#.........",
		"..#....#........",
		"................",
		"................",
		"................",
		"................",
	},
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

// checkRobotPlace: a robot's sprite, drawn robotRaise lines up, stays on
// the screen (so never at Y 208). It can stand as high as the player, at
// Y 0: its sprite's Y is then 254, which the chip draws from line -1, its
// top line off the screen.
func checkRobotPlace(x, y int) error {
	if x < 0 || x > 255 || y < 0 || y > maxSpriteY+robotRaise {
		return fmt.Errorf("x %d, y %d: x should be 0-255 and y 0-%d", x, y, maxSpriteY+robotRaise)
	}
	return nil
}

func (h *robots) Sprites() int { return len(h.r) }

// Start: each robot at its start, waiting for the first bomb.
func (h *robots) Start(World) {
	for i := range h.r {
		r := &h.r[i]
		r.x, r.y = r.startX, r.startY
		r.next, r.steps, r.dx, r.dy, r.frame = 0, 0, 0, 0, 1
	}
	h.toggle = 0
}

// BombTaken: every waiting robot sets off on its next group.
func (h *robots) BombTaken(w World, _, _ int) {
	for i := range h.r {
		if r := &h.r[i]; r.steps == 0 {
			w.PlaySound(releasedSound)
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
// next one; a waiting one runs through frames 1-4. A step shows frames 1
// and 2 in turn going right, 3 and 4 going left, 5 and 6 straight up or
// down, as RobotHandler does.
func (h *robots) Tick(World) {
	h.toggle ^= 1
	for i := range h.r {
		r := &h.r[i]
		if r.steps == 0 {
			r.frame = r.frame&3 + 1
			continue
		}
		r.x += r.dx
		r.y += r.dy
		switch {
		case r.dx == 0:
			r.frame = 5
		case r.dx < 0x80:
			r.frame = 1
		default:
			r.frame = 3
		}
		r.frame += h.toggle
		if r.steps--; r.steps == 0 {
			r.nextLeg()
		}
	}
}

func (h *robots) Draw(s []screen.Sprite) {
	for i, r := range h.r {
		s[i] = screen.Sprite{Y: r.y - robotRaise, X: r.x, Pattern: robotPattern + 4*(r.frame-1), Colour: r.colour}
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

// RobotPath is a robot as a table walk takes it, for a Z80 version
// (cmd/coleco-export): where it starts, its colour, and its legs in
// order, each [dx, dy, steps] as bytes (-2 is $FE), a group ending with
// an entry of 0 steps.
type RobotPath struct {
	X, Y, Colour byte
	Legs         [][3]byte
}

// Robots are the robots of h, if it's a robots hazard.
func Robots(h Hazard) ([]RobotPath, bool) {
	rs, ok := h.(*robots)
	if !ok {
		return nil, false
	}
	var paths []RobotPath
	for _, r := range rs.r {
		p := RobotPath{X: r.startX, Y: r.startY, Colour: r.colour}
		for _, l := range r.legs {
			p.Legs = append(p.Legs, [3]byte{l.dx, l.dy, l.steps})
		}
		paths = append(paths, p)
	}
	return paths, true
}
