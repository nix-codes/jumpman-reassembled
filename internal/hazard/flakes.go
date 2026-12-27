package hazard

import (
	"fmt"
	"strings"

	"jumpman/internal/pixel"
	"jumpman/internal/screen"
	"jumpman/internal/soundset"
)

// Flakes are snowflakes that fly in from the screen's sides and turn on the
// player as they come level with them. They don't kill: one that touches the
// player freezes them, for a while the joystick does nothing. Modelled on the
// Atari 800 Jumpman's level 22, FREEZE (FlakeHandler, FreezeHook).
//
//	{"kind": "flakes", "count": 2, "frames": 246, "colours": [13, 4, 15], "every": 8}
//
// count is how many, 1-4 (2 if left out). All of them, and the player while
// frozen, show in the same one of colours, 2-15 (white if left out), the next
// every so many frames (8 if left out). A freeze lasts frames, 1-250 (246 if
// left out), and until the player's next move.
//
// As in that game:
//   - they move every 4th frame, whatever the game's speed, 2 clocks (3 pixels)
//     across or 2 lines up or down;
//   - one comes in at a random height on a random side and flies straight
//     across, until it's on the player's column, or their line, exactly: then
//     it turns straight at them, each time;
//   - one that touches the player flies off upwards, drifting at random, and
//     freezes them for as long as it touches them, and the frames after it;
//   - one out at the top or bottom comes in again on the next move; past a
//     side it comes back from the other;
//   - a frozen player ends their jump, slides and is lifted, and falls, as
//     with the joystick let go. A flake that touches them falling thaws them;
//   - they stand still from a death until the next life starts, where they
//     are, but while a bullet touches the player (DeadFrame).
type flakes struct {
	colours []byte
	every   int
	frames  int
	flakes  []flake

	began   bool // play has started
	wait    int  // frames to the next step
	colour  int  // the one of colours that shows
	changes int  // frames to the next colour
	shot    bool // a bullet has touched the player since their last move: they fall from the next
	frozen  bool
	cold    int // frames since the freeze
	woken   waking
}

// flake is one of them, x and y as that game's sprites have them, a byte
// each, from a point 48 clocks left of the playfield and 32 lines above it.
type flake struct {
	state  flakeState
	x, y   byte
	dx, dy int8
	turn   int // of flakeArt
}

type flakeState int

const (
	flakeOut flakeState = iota
	flakeHoming
	flakeFliesOff
)

// The clocks the Atari's screen shows, and touches are seen on, from the
// playfield's left edge.
const (
	seenFrom = 34 - flakeOffX
	seenTo   = 222 - flakeOffX
)

const (
	maxFlakes    = 4
	flakePace    = 4 // frames a step
	flakeStep    = 2 // clocks or lines
	flakeLeft    = 0x08
	flakeRight   = 0xF8
	flakeTop     = 0x05 // above this line it's out
	flakeBottom  = 0xC4 // and from this one on
	flakeOffX    = 48   // the playfield's left edge
	flakeOffY    = 32   // and top
	flakeSounds  = 4    // the turn that sounds
	flakeFrames  = 246
	flakeEvery   = 8
	flakeColour  = 15
	flakePattern = 0xA4
)

// flakeArt is JM's snowflake (FlakeGfx), a character a colour clock wide and a
// line high, as it spins.
var flakeArt = [8][]string{
	{"........", "........", "..#..#..", "...##...", "...##...", "..#..#..", "........", "........"},
	{"........", ".#....#.", "..#..#..", "...##...", "...##...", "..#..#..", ".#....#.", "........"},
	{".....#..", ".#....#.", "#.#..#..", "...##...", "...##...", "..#..#.#", ".#....#.", "..#....."},
	{"....##..", ".#....#.", "#.#..#..", "#..##...", "...##..#", "..#..#.#", ".#....#.", "..##...."},
	{"....##..", ".#.#..#.", "#.#..#..", "#..##.#.", ".#.##..#", "..#..#.#", ".#..#.#.", "..##...."},
	{"....##..", ".#....#.", "#.#..#..", "#..##...", "...##..#", "..#..#.#", ".#....#.", "..##...."},
	{".....#..", ".#....#.", "#.#..#..", "...##...", "...##...", "..#..#.#", ".#....#.", "..#....."},
	{"........", ".#....#.", "..#..#..", "...##...", "...##...", "..#..#..", ".#....#.", "........"},
}

// A flake's sounds as it spins, homing in and flying off, and a freeze's: JMJ
// has none, and these are its nearest; JM's set has JM's.
var (
	flakeHomes  = soundset.Songs("flakes/home", 34)
	flakeLeaves = soundset.Songs("flakes/leave", 34)
	flakeFreeze = soundset.Songs("flakes/freeze", 26)
)

func init() {
	var slots []byte
	for i := range flakeArt {
		slots = append(slots, flakePattern+4*byte(i))
	}
	Register(Kind{Name: "flakes", New: newFlakes, Slots: slots, Sprites: clockSprites(flakeArt[:]),
		Sounds: []soundset.Event{flakeHomes, flakeLeaves, flakeFreeze}})
}

func newFlakes(settings []byte, _ Level) (Hazard, error) {
	var s struct {
		Count   *int  `json:"count"`
		Frames  *int  `json:"frames"`
		Colours []int `json:"colours"`
		Every   *int  `json:"every"`
	}
	if err := Decode(settings, &s); err != nil {
		return nil, err
	}
	or := func(v *int, left int) int {
		if v == nil {
			return left
		}
		return *v
	}
	n := or(s.Count, 2)
	if n < 1 || n > maxFlakes {
		return nil, fmt.Errorf(`"count" is %d: it should be 1-%d`, n, maxFlakes)
	}
	h := &flakes{flakes: make([]flake, n), frames: or(s.Frames, flakeFrames), every: or(s.Every, flakeEvery), colours: []byte{flakeColour}}
	if h.frames < 1 || h.frames > 250 {
		return nil, fmt.Errorf(`"frames" is %d: it should be 1-250`, h.frames)
	}
	if h.every < 1 || h.every > 255 {
		return nil, fmt.Errorf(`"every" is %d: it should be 1-255 frames`, h.every)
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

func (h *flakes) Sprites() int { return len(h.flakes) }

// Start: none is there until the first step, the third frame of play's: that
// game counts one before it.
func (h *flakes) Start(World) {
	clear(h.flakes)
	h.began, h.shot, h.frozen, h.cold, h.woken = false, false, false, 0, waking{}
	h.wait, h.colour, h.changes = flakePace-1, 0, h.every
}

// Restart: the flakes stay where they are; the player starts free.
func (h *flakes) Restart(w World) {
	h.shot, h.woken = false, waking{}
	h.thaw(w)
}

// Frame: a look at what touches, and on their pace a step.
func (h *flakes) Frame(w World) {
	h.woken, h.began = waking{}, true
	h.shot = h.shot || w.BulletTouches()
	h.freeze(w, !h.shot && !w.PlayerFalling(), w.PlayerMoves())
	h.shot = h.shot && !w.PlayerMoves()
	h.count(w, true)
}

// DeadFrame: they stand still, and so does their pace, but as in that game a
// bullet's touch sets them going (waking). One that touches the player flies
// off, and thaws them, or as the next life begins freezes them.
func (h *flakes) DeadFrame(w World, p DeadPhase) {
	if !h.began {
		return
	}
	on, tick := h.woken.dead(w, w.BulletTouches(), p)
	h.freeze(w, p == Alive && !w.BulletTouches(), tick)
	h.count(w, on)
}

// freeze (FreezeHook): the first flake that touches the player, as the last
// frame showed them, flies off, and freezes them if they're alive; and a
// freeze's time goes by.
func (h *flakes) freeze(w World, alive, tick bool) {
	for i := range h.flakes {
		f := &h.flakes[i]
		if f.state == flakeOut || !w.TouchesPlayer(f.seen(), clockPixel(f.clock()), f.line()) {
			continue
		}
		f.state = flakeFliesOff
		if !alive {
			h.thaw(w)
			return
		}
		h.frozen, h.cold = true, 0
		w.PlaySound(flakeFreeze)
		break
	}
	if !h.frozen {
		return
	}
	if h.cold++; h.cold >= h.frames && tick {
		h.thaw(w)
		return
	}
	w.ColourPlayer(int(h.colours[h.colour]))
}

func (h *flakes) thaw(w World) {
	if h.frozen {
		h.frozen = false
		w.ColourPlayer(-1)
	}
}

// Frozen: the joystick is let go.
func (h *flakes) Frozen() bool { return h.frozen }

// count is a frame of their pace and colours, with a step on the pace if they
// fly: standing still, their pace does too.
func (h *flakes) count(w World, fly bool) {
	if h.changes--; h.changes == 0 {
		h.changes, h.colour = h.every, (h.colour+1)%len(h.colours)
	}
	if !fly {
		return
	}
	if h.wait--; h.wait > 0 {
		return
	}
	h.wait = flakePace
	for i := range h.flakes {
		h.flakes[i].step(w)
	}
}

// step (FlakeHandler): one that's out comes in, and moves at once.
func (f *flake) step(w World) {
	switch f.state {
	case flakeOut:
		f.enter(w)
		f.home(w)
	case flakeHoming:
		f.home(w)
	default:
		f.dx, f.dy = 2*int8(w.Random()&3)-4, -flakeStep
	}
	f.x += byte(f.dx)
	y := f.y + byte(f.dy)
	if y >= flakeBottom || y < flakeTop {
		f.state = flakeOut
		return
	}
	f.y = y
	if f.turn = (f.turn + 1) % len(flakeArt); f.turn != flakeSounds {
		return
	}
	if f.state == flakeFliesOff {
		w.PlaySound(flakeLeaves)
	} else {
		w.PlaySound(flakeHomes)
	}
}

// enter (EnterFlake): at an even line, on either side.
func (f *flake) enter(w World) {
	f.y = 0
	for f.y < 0x10 || f.y >= 0xC2 {
		f.y = w.Random() << 1
	}
	f.state, f.x, f.dx, f.dy = flakeHoming, flakeLeft, flakeStep, 0
	if w.Random()&0x10 != 0 {
		f.x, f.dx = flakeRight, -flakeStep
	}
}

// home (HomeIn): on the player's column it turns up or down at them, else on
// their line to the side they're on.
func (f *flake) home(w World) {
	px, py := w.PlayerAt()
	x, y := byte(pixel.Clock(px-1)+flakeOffX), byte(py+1+flakeOffY)
	switch {
	case f.x == x:
		f.dx, f.dy = 0, -flakeStep
		if f.y < y {
			f.dy = flakeStep
		}
	case f.y == y:
		f.dx, f.dy = -flakeStep, 0
		if f.x < x {
			f.dx = flakeStep
		}
	}
}

// clock and line are its top-left corner on the playfield.
func (f *flake) clock() int { return int(f.x) - flakeOffX }
func (f *flake) line() int  { return int(f.y) - flakeOffY }

// seen is its picture without what's past the screen's edges, which touches
// nothing: a player falls and jumps out there too.
func (f *flake) seen() []string { return seen(flakeArt[f.turn], f.clock()) }

// seen is art, 8 clocks wide, at clock, without what's past the edges of the
// Atari's screen.
func seen(art []string, clock int) []string {
	left, right := max(seenFrom-clock, 0), min(seenTo-clock, 8)
	if left == 0 && right == 8 {
		return art
	}
	cut := make([]string, len(art))
	for i, row := range art {
		if left < right {
			cut[i] = strings.Repeat(".", left) + row[left:right]
		}
	}
	return cut
}

func (h *flakes) Tick(World) {}

// Touches: they don't kill.
func (h *flakes) Touches(_, _ byte) bool { return false }

func (h *flakes) Draw(s []screen.Sprite) {
	for i, f := range h.flakes {
		s[i] = screen.Sprite{Y: hiddenY, Pattern: flakePattern}
		x := clockPixel(f.clock())
		if f.state == flakeOut || x <= -12 || x >= screen.Width {
			continue
		}
		s[i] = screen.Sprite{X: byte(x), Y: byte(f.line() - 1), Pattern: flakePattern + 4*byte(f.turn), Colour: h.colours[h.colour]}
		if x < 0 {
			s[i].X, s[i].Colour = byte(x+32), s[i].Colour|screen.EarlyClock
		}
	}
}
