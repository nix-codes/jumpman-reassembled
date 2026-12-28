package hazard

import (
	"fmt"
	"strings"

	"jumpman/internal/pixel"
	"jumpman/internal/screen"
)

// Slideladder is a ladder that slides from side to side, which the player can
// climb and which carries them along (Carrier), and marks that hang still in
// its way and kill. Only on a level with the Atari's player. Modelled on the
// Atari 800 Jumpman's level 19, LADDER CHALLENGE (LadderHandler, RideHandler).
// The ladders of Jumpman Junior's level 3 are the kind "lifts".
//
//	{"kind": "slideladder", "x": 122, "y": 34, "rungs": 13, "left": 83, "right": 161, "colour": 4,
//	 "marks": [{"x": 134, "y": 40}, {"x": 122, "y": 76}], "colours": [13, 4, 15], "every": 8}
//
// x, y is the ladder's top-left corner as it starts, to the right first, and
// left and right the x it turns at: a whole number of steps apart. A rung is
// 8 lines, and colour 2-15 (4, the ladders', if left out). A mark is 12 pixels
// by 2. They're white, and while the player is on the ladder they flash in
// colours, the next every so many frames (8 if left out).
//
// As in that game, there's no chance in it:
//   - the ladder shows from the first game-speed tick on, and from the next one
//     takes a step a tick, 2 of that game's colour clocks (3 pixels), by a
//     count of its own that goes on through the player's falls;
//   - a player whose body it touches is on a ladder, wherever they touch it,
//     and climbs it as any other within a step of its middle. On each of
//     their ticks they go with its last step: jumping too, and falling, when
//     they have more ticks than it has;
//   - but not in a frame a bullet or a mark touches them;
//   - it stands still from a death until the next life starts, where it is, and
//     once the last bomb is taken, but while a bullet or a mark touches the
//     player (DeadFrame).
type slideladder struct {
	startX, left, right int // in clocks
	y                   int
	colour              byte
	art                 []string // the whole ladder
	marks               []slideMark
	colours             []byte
	every               int

	began   bool // play has
	out     bool // shown
	x       int  // in clocks
	dx      int  // its next step
	step    int  // its last, 0 before the first
	wait    int  // frames to the next step
	hue     int  // the one of colours that comes up
	changes int  // frames to the next
	shown   byte // the marks' colour
	touched bool // the last frame showed it touching the player, and nothing deadly
	carried int  // the clocks it takes them this frame
	hit     bool // a mark has touched the player since the last tick
	dead    bool // one touched them in the last DeadFrame
	woken   waking
}

type slideMark struct{ x, y int } // in clocks and lines

const (
	slidePattern  = 0xA4 // two rungs, one, a mark
	slideClocks   = 8
	slideStep     = 2 // clocks
	slideRung     = 8
	maxRungs      = 20
	maxSlideMarks = 6
	markLines     = 2
	markColour    = 15
	slideColour   = 4
	slideEvery    = 8
)

var (
	// slideArt (RungGfx), a character a colour clock wide and a line high.
	slideArt = []string{"##....##", "##....##", "##....##", "##....##", "########", "########", "##....##", "##....##"}
	markArt  = []string{"########", "########"}
)

func init() {
	Register(Kind{Name: "slideladder", New: newSlideladder, Slots: []byte{0xA4, 0xA8, 0xAC},
		Sprites: clockSprites([][]string{append(slideArt[:slideRung:slideRung], slideArt...), slideArt, markArt})})
}

func newSlideladder(settings []byte, _ Level) (Hazard, error) {
	var s struct {
		X      int  `json:"x"`
		Y      int  `json:"y"`
		Rungs  int  `json:"rungs"`
		Left   int  `json:"left"`
		Right  int  `json:"right"`
		Colour *int `json:"colour"`
		Marks  []struct {
			X int `json:"x"`
			Y int `json:"y"`
		} `json:"marks"`
		Colours []int `json:"colours"`
		Every   *int  `json:"every"`
	}
	if err := Decode(settings, &s); err != nil {
		return nil, err
	}
	if s.Rungs < 1 || s.Rungs > maxRungs {
		return nil, fmt.Errorf(`"rungs" is %d: it should be 1-%d`, s.Rungs, maxRungs)
	}
	if bottom := screen.PlayHeight - s.Rungs*slideRung; s.Y < 0 || s.Y > bottom {
		return nil, fmt.Errorf(`"y" is %d: it should be 0-%d`, s.Y, bottom)
	}
	least, most := clockPixel(0), clockPixel(pixel.TouchWidth-slideClocks)
	h := &slideladder{startX: pixel.Clock(s.X), left: pixel.Clock(s.Left), right: pixel.Clock(s.Right), y: s.Y,
		colour: slideColour, colours: []byte{markColour}, every: slideEvery}
	if s.Left < least || s.Right > most || s.X < s.Left || s.X >= s.Right ||
		(h.startX-h.left)%slideStep != 0 || (h.right-h.startX)%slideStep != 0 {
		return nil, fmt.Errorf(`"left" is %d, "x" %d and "right" %d: they should go up from %d to %d, 3 pixels a step`, s.Left, s.X, s.Right, least, most)
	}
	if s.Colour != nil {
		if *s.Colour < 2 || *s.Colour > 15 {
			return nil, fmt.Errorf(`"colour" is %d: it should be 2-15`, *s.Colour)
		}
		h.colour = byte(*s.Colour)
	}
	if s.Every != nil {
		if h.every = *s.Every; h.every < 1 || h.every > 255 {
			return nil, fmt.Errorf(`"every" is %d: it should be 1-255 frames`, h.every)
		}
	}
	if len(s.Marks) > maxSlideMarks {
		return nil, fmt.Errorf(`"marks" has %d: the most is %d`, len(s.Marks), maxSlideMarks)
	}
	for i, m := range s.Marks {
		if bottom := screen.PlayHeight - markLines; m.X < least || m.X > most || m.Y < 0 || m.Y > bottom {
			return nil, fmt.Errorf("mark %d: x %d, y %d: x should be %d-%d and y 0-%d", i+1, m.X, m.Y, least, most, bottom)
		}
		h.marks = append(h.marks, slideMark{pixel.Clock(m.X), m.Y})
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
	h.art = strings.Split(strings.Repeat(strings.Join(slideArt, "\n")+"\n", s.Rungs), "\n")[:s.Rungs*slideRung]
	return h, nil
}

// Sprites: one for two rungs, and one for a mark.
func (h *slideladder) Sprites() int { return len(h.marks) + (len(h.art)/slideRung+1)/2 }

// Start: nothing is there until the first tick, which comes as the hail's.
func (h *slideladder) Start(w World) {
	h.began, h.out, h.hit, h.dead, h.touched, h.woken = false, false, false, false, false, waking{}
	h.x, h.dx, h.step, h.carried = h.startX, slideStep, 0, 0
	h.hue, h.changes, h.shown = 0, h.every, markColour
	h.wait = max(w.Speed()-3, 1)
}

// Restart: what killed the player is over; the ladder stays where it is.
func (h *slideladder) Restart(World) { h.hit, h.dead, h.woken = false, false, waking{} }

// Frame: a look at what touches, on the ladder's tick a step, and then on the
// player's what it does to them.
func (h *slideladder) Frame(w World) {
	h.woken, h.began = waking{}, true
	marked := h.markTouches(w)
	h.hit = h.hit || marked
	shot := marked || w.BulletTouches()
	on := h.out && w.TouchesPlayer(h.art, clockPixel(h.x), h.y)
	h.count(w, true)
	h.touched, h.carried = on && !shot, 0
	if shot || !w.PlayerMoves() {
		return
	}
	h.shown = markColour
	if on {
		h.carried, h.shown = h.step, h.colours[h.hue]
	}
}

// DeadFrame: it stands still, its ticks going on, but as in that game a touch
// of a mark or a bullet sets it going, from the next frame on (waking).
func (h *slideladder) DeadFrame(w World, p DeadPhase) {
	h.touched, h.carried = false, 0
	if !h.began {
		return
	}
	h.count(w, h.woken.on || p == Alive)
	h.dead = h.markTouches(w)
	h.woken.dead(w, h.dead || w.BulletTouches(), p)
	if p == Lying {
		h.shown = markColour
	}
}

// Wakes: a mark's touch sets the bullets going too (RideHandler).
func (h *slideladder) Wakes() bool { return h.dead }

func (h *slideladder) markTouches(w World) bool {
	if h.out {
		for _, m := range h.marks {
			if w.TouchesPlayer(markArt, clockPixel(m.x), m.y) {
				return true
			}
		}
	}
	return false
}

// count is a frame of its ticks and colours, with a step on the tick if it
// moves: the first only shows it.
func (h *slideladder) count(w World, move bool) {
	if h.changes--; h.changes == 0 {
		h.changes, h.hue = h.every, (h.hue+1)%len(h.colours)
	}
	if h.wait--; h.wait > 0 {
		return
	}
	h.wait = w.Speed()
	switch {
	case !move:
	case !h.out:
		h.out = true
	default:
		h.step = h.dx
		if h.x += h.step; h.x == h.left || h.x == h.right {
			h.dx = -h.dx
		}
	}
}

// Carry (RideHandler): what the last frame showed counts.
func (h *slideladder) Carry() (on bool, clocks int) { return h.touched, h.carried }

// Column: there's nothing to climb before its first step (LadderX+4).
func (h *slideladder) Column() (x int, ok bool) { return clockPixel(h.x) + 1, h.step != 0 }

// Tick: a touch counts until the next tick's look at Touches.
func (h *slideladder) Tick(World) { h.hit = false }

func (h *slideladder) Touches(_, _ byte) bool { return h.hit }

func (h *slideladder) Draw(s []screen.Sprite) {
	for i := range s {
		s[i] = screen.Sprite{Y: hiddenY, Pattern: slidePattern}
	}
	if !h.out {
		return
	}
	for i, m := range h.marks { // over the ladder
		s[i] = screen.Sprite{X: byte(clockPixel(m.x)), Y: byte(m.y - 1), Pattern: slidePattern + 8, Colour: h.shown}
	}
	s = s[len(h.marks):]
	for i := range s {
		s[i] = screen.Sprite{X: byte(clockPixel(h.x)), Y: byte(h.y + 2*slideRung*i - 1), Pattern: slidePattern, Colour: h.colour}
	}
	if len(h.art)%(2*slideRung) != 0 {
		s[len(s)-1].Pattern += 4
	}
}
