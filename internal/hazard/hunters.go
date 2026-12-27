package hazard

import (
	"encoding/json"
	"fmt"

	"jumpman/internal/data"
	"jumpman/internal/screen"
	"jumpman/internal/soundset"
)

// Hunters walk a network of paths (paths.go), and at its forks turn
// towards the player: which way depends on the quarter of the screen the
// player is in. They kill on touch. Modelled on the Atari 800 Jumpman's
// level 12, ROBOTS II (RobotHandler, QuarterHandler).
//
//	{"kind": "hunters", "middle": {"x": 123, "y": 83},
//	 "hunters": [{"x": 62, "y": 32, "colour": 14, "path": "2D80"}],
//	 "paths": {"2D80": [[3, 0, 12], {"when": "bottom left", "go": "2E80"}, ...]}}
//
// x, y is the top-left corner a hunter starts at, "path" the path it starts
// on, colour 2-15 (15, white, if left out). "middle" is where the quarters
// meet: a player whose sprite position is at x or right of it is in a right
// one, at y or below it in a bottom one. The conditions of a path's "when"
// are "top left", "top right", "bottom left" and "bottom right".
//
// As in that game, there's no chance in it:
//   - they take a step every 4 frames, whatever the game's speed, on through
//     the player's falls, and stand still from a death until the next life
//     starts, where they are, but while they touch the player (DeadFrame);
//   - reading a path's next move takes a step's time;
//   - they show as play starts, not while the player first appears;
//   - a fork taken whistles;
//   - what a hunter's picture touches on the screen kills, to the pixel, by
//     the player's body (World.TouchesPlayer), looked at every frame.
type hunters struct {
	middleX, middleY int
	net              *pathNet
	h                []hunter

	out    bool // shown
	wait   int  // frames to the next step
	toggle int  // flips each step: the walk's second picture (RobotAnimToggle)
	hit    bool // one has touched the player since the last tick
	woken  bool // walking though the player is dead
}

type hunter struct {
	startX, startY int
	colour         byte
	start          int // the step its path starts at

	pathWalker
	picture int // 0-5, of hunterArt
}

const (
	maxHunters    = 4
	hunterEvery   = 4 // frames a step (DividerHandler)
	hunterPattern = 0xA4
	hunterWidth   = 12
	hunterHeight  = 10
	hunterColour  = 15
)

// quarters are the conditions, right 1 more and bottom 2.
var quarters = []string{"top left", "top right", "bottom left", "bottom right"}

// hunterWhistle is a fork taken: JMJ's teleport; JM's set has JM's falling
// whistle (BranchSoundData).
var hunterWhistle = soundset.Songs("hunters/fork", 34)

func init() {
	Register(Kind{Name: "hunters", New: newHunters, Slots: []byte{0xA4, 0xA8, 0xAC, 0xB0, 0xB4, 0xB8},
		Sprites: hunterSprites, Sounds: []soundset.Event{hunterWhistle}})
}

// hunterArt is JM's robot (RobotGfx), its pictures 1-6, a character a colour
// clock wide and a line high: going right, left, and up or down, two each.
var hunterArt = [6][]string{
	{"........", ".####...", ".#####..", "..#.....", "..#.....", "..#.....", ".####...", "######..", "#######.", "..##..##"},
	{"........", "........", ".####...", ".#####..", "..#.....", "..#.....", ".####...", "######..", "#######.", "##..##.."},
	{"........", "...####.", "..#####.", ".....#..", ".....#..", ".....#..", "...####.", "..######", ".#######", "##..##.."},
	{"........", "........", "...####.", "..#####.", ".....#..", ".....#..", "...####.", "..######", ".#######", "..##..##"},
	{"........", "..####..", ".######.", "...##...", "...##...", "...##...", "..####..", ".######.", "########", "##....##"},
	{"........", "........", "..####..", ".######.", "...##...", "...##...", "..####..", ".######.", "##....##", "##....##"},
}

var hunterSprites = clockSprites(hunterArt[:])

// clockSprites are pictures of 8 clocks as sprites from hunterPattern on, a
// clock a pixel and a half: 1 and 2 pixels in turn, mirrored in the middle,
// so that a picture and its mirror image stay so.
func clockSprites(pictures [][]string) map[byte]data.Sprite {
	at := [9]int{0, 1, 3, 4, 6, 8, 9, 11, 12}
	sprites := map[byte]data.Sprite{}
	for i, art := range pictures {
		var s data.Sprite
		for y := range s {
			line := []byte("................")
			if y < len(art) {
				for c := range art[y] {
					for x := at[c]; x < at[c+1]; x++ {
						line[x] = art[y][c]
					}
				}
			}
			s[y] = string(line)
		}
		sprites[hunterPattern+4*byte(i)] = s
	}
	return sprites
}

func newHunters(settings []byte, _ Level) (Hazard, error) {
	var s struct {
		Middle *struct {
			X int `json:"x"`
			Y int `json:"y"`
		} `json:"middle"`
		Hunters []struct {
			X      int    `json:"x"`
			Y      int    `json:"y"`
			Colour *int   `json:"colour"`
			Path   string `json:"path"`
		} `json:"hunters"`
		Paths map[string][]json.RawMessage `json:"paths"`
	}
	if err := Decode(settings, &s); err != nil {
		return nil, err
	}
	if s.Middle == nil {
		return nil, fmt.Errorf(`"middle" is missing: where the screen's quarters meet`)
	}
	if len(s.Hunters) == 0 || len(s.Hunters) > maxHunters {
		return nil, fmt.Errorf(`"hunters" has %d: there should be 1-%d`, len(s.Hunters), maxHunters)
	}
	net, err := parsePaths(s.Paths, quarters)
	if err != nil {
		return nil, err
	}
	h := &hunters{middleX: s.Middle.X, middleY: s.Middle.Y, net: net}
	for i, sh := range s.Hunters {
		c := hunterColour
		if sh.Colour != nil {
			if c = *sh.Colour; c < 2 || c > 15 {
				return nil, fmt.Errorf(`hunter %d: "colour" is %d: it should be 2-15`, i+1, c)
			}
		}
		if err := net.check(sh.Path, sh.X, sh.Y, hunterPlace); err != nil {
			return nil, fmt.Errorf("hunter %d: %w", i+1, err)
		}
		h.h = append(h.h, hunter{startX: sh.X, startY: sh.Y, colour: byte(c), start: net.start[sh.Path]})
	}
	return h, nil
}

// hunterPlace: a hunter stays on the play area.
func hunterPlace(x, y int) error {
	if x < 0 || x > screen.Width-hunterWidth || y < 0 || y > screen.PlayHeight-hunterHeight {
		return fmt.Errorf("x %d, y %d: x should be 0-%d and y 0-%d", x, y, screen.Width-hunterWidth, screen.PlayHeight-hunterHeight)
	}
	return nil
}

func (h *hunters) Sprites() int { return len(h.h) }

// Start is RobotSetup, and the first of its steps, which reads the first
// moves: the next is hunterEvery frames into play.
func (h *hunters) Start(World) {
	h.out, h.hit, h.woken = false, false, false
	h.toggle, h.wait = 1, hunterEvery+1
	for i := range h.h {
		o := &h.h[i]
		o.pathWalker = pathWalker{x: o.startX, y: o.startY, at: o.start}
		o.picture = 0
		o.step(h.net, func(int) bool { return false })
	}
}

// Restart: what killed the player is over; the hunters stay where they are.
func (h *hunters) Restart(World) { h.hit, h.woken = false, false }

// Frame: a look at what touches, and every 4th frame a step.
func (h *hunters) Frame(w World) {
	h.hit = h.hit || h.touch(w)
	h.out = true
	h.count(w, true)
}

// DeadFrame: they stand still, but as in that game a touch sets them
// walking (it makes the player's state falling, not dead): past a player
// lying dead for as long as they touch, and once they've touched one
// appearing until the life starts. Their count of 4 goes on, and a step that
// falls on the frame the life begins with is walked.
func (h *hunters) DeadFrame(w World, p DeadPhase) {
	if !h.out {
		return
	}
	h.woken = h.touch(w) || h.woken && p != Lying || p == Alive
	h.count(w, h.woken)
}

// touch: whether what the last frame showed touches the player
// (DefaultFrameHook).
func (h *hunters) touch(w World) bool {
	for _, o := range h.h {
		if h.out && w.TouchesPlayer(hunterArt[o.picture], o.x, o.y) {
			return true
		}
	}
	return false
}

// count is a frame of their count, with a step at its end if they walk
// (DividerHandler, RobotHandler).
func (h *hunters) count(w World, walk bool) {
	if h.wait--; h.wait > 0 {
		return
	}
	h.wait = hunterEvery
	if walk {
		h.walk(w)
	}
}

// walk is a step of each, by the player's quarter.
func (h *hunters) walk(w World) {
	quarter := 0
	x, y := w.PlayerAt()
	if x >= h.middleX {
		quarter++
	}
	if y >= h.middleY {
		quarter += 2
	}
	h.toggle ^= 1
	for i := range h.h {
		if h.h[i].walk(h.net, h.toggle, func(when int) bool { return when == quarter }) > 0 {
			w.PlaySound(hunterWhistle)
		}
	}
}

// walk is a step of o on net, toggle (0 or 1) being the walk's picture and
// holds whether a fork's condition does. It returns the forks taken.
func (o *hunter) walk(net *pathNet, toggle int, holds func(when int) bool) (forks int) {
	moved, forks := o.step(net, holds)
	if moved {
		o.picture = toggle
		switch {
		case o.dx == 0:
			o.picture += 4
		case o.dx < 0:
			o.picture += 2
		}
	}
	return forks
}

// Tick: a touch counts until the next tick's look at Touches.
func (h *hunters) Tick(World) { h.hit = false }

func (h *hunters) Touches(_, _ byte) bool { return h.hit }

func (h *hunters) Draw(s []screen.Sprite) {
	for i, o := range h.h {
		s[i] = screen.Sprite{Y: hiddenY, Pattern: hunterPattern}
		if h.out {
			s[i] = screen.Sprite{X: byte(o.x), Y: byte(o.y - 1), Pattern: hunterPattern + 4*byte(o.picture), Colour: o.colour}
		}
	}
}
