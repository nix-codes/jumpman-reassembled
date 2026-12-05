package scene

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Demo plays the player with input of the scene's own: the game's own
// movement (walking, climbing, jumping, falling, as in play) on what
// the screen shows, the joystick held as Input says, an entry at a
// time. An entry holds a stick direction (Stick, "" none) and the fire
// button (Fire) for Ticks ticks, or until the player is at Until's X
// and/or Y, whichever comes first; a tick, when the player moves, comes
// every Speed frames (the game's speed). After the last entry the
// joystick is let go, and the player stays where the game's movement
// leaves them, to the scene's end. A fall to the bottom ends the input:
// the player lies there.
//
// From puts the player there, standing, first (the first demo step of
// a scene has it); without it the player goes on from where an earlier
// demo step left them, the new step's input taking over. The demo goes
// on, from the step that starts it, to the scene's end, a frame of it
// on each frame of the steps that take frames; with Wait the step takes
// the frames until its input has ended.
//
// The player touches the game's tiles (draw steps' map characters) in
// the play area, rows 0-21, as the screen has them on each frame, so
// what's drawn after the demo starts counts. Ladders and Wavy are the
// sprite Xs at which the player is on a ladder's or a wavy line's
// column, as a level's ladder and wavy columns are. Bombs are only
// drawn: the demo player doesn't take them, and nothing hits them.
//
// It's Jumpman's attract demo. Its title (TitleDemo) puts the player at
// a place and forces StickState and TriggerState, waiting on the
// player's position (SprX+1, SprY+1) before forcing the next, as the
// player walks across the title and down onto the demo level that
// DemoScript draws; then DemoInputVBI replays DemoInput, records of
// (frames, stick, trigger), on PlayerTick, until the player is home
// (DemoPart4 waits for it at 92, 38). Here a record is an entry with
// Ticks, a wait on the position an entry with Until; PlayerDelay N is
// Speed N+1.
type Demo struct {
	From    *Point      `json:"from,omitempty"`
	Speed   int         `json:"speed"`
	Ladders []int       `json:"ladders,omitempty"`
	Wavy    []int       `json:"wavy,omitempty"`
	Input   []DemoInput `json:"input"`
	Wait    bool        `json:"wait,omitempty"`
}

// DemoInput is an entry of a demo's input: the joystick as it's held,
// and for how long, Ticks ticks or until the player is at Until (or
// both: until then, Ticks at most).
type DemoInput struct {
	Stick string `json:"stick,omitempty"`
	Fire  bool   `json:"fire,omitempty"`
	Ticks int    `json:"ticks,omitempty"`
	Until *Until `json:"until,omitempty"`
}

// Until is a position a demo waits for: the player's sprite X, Y, or
// both.
type Until struct {
	X *int `json:"x,omitempty"`
	Y *int `json:"y,omitempty"`
}

// At is whether a player at x, y is there.
func (u Until) At(x, y byte) bool {
	return (u.X == nil || *u.X == int(x)) && (u.Y == nil || *u.Y == int(y))
}

// Sticks are the stick directions an entry can hold, and their
// direction bits (package input's: up 1, right 2, down 4, left 8).
var Sticks = map[string]byte{
	"":   0,
	"up": 1, "up-right": 3, "right": 2, "down-right": 6,
	"down": 4, "down-left": 12, "left": 8, "up-left": 9,
}

// StickNames are Sticks' names, sorted, for messages.
func StickNames() []string {
	var names []string
	for n := range Sticks {
		if n != "" {
			names = append(names, fmt.Sprintf("%q", n))
		}
	}
	slices.Sort(names)
	return names
}

func (d Demo) check(started bool) error {
	if d.From == nil && !started {
		return errors.New(`the first demo step places the player: it has "from"`)
	}
	if d.From != nil {
		if err := points("demo", []Point{*d.From}, 1); err != nil {
			return err
		}
	}
	if d.Speed < 1 || d.Speed > 255 {
		return fmt.Errorf("a tick every %d frames: 1-255", d.Speed)
	}
	for _, xs := range [][]int{d.Ladders, d.Wavy} {
		for _, x := range xs {
			if x < 0 || x > 255 {
				return fmt.Errorf("column at X %d: 0-255", x)
			}
		}
	}
	if len(d.Input) == 0 {
		return errors.New("the demo has no input")
	}
	for i, e := range d.Input {
		if err := e.check(); err != nil {
			return fmt.Errorf("input %d: %w", i+1, err)
		}
	}
	return nil
}

func (e DemoInput) check() error {
	if _, ok := Sticks[e.Stick]; !ok {
		return fmt.Errorf("stick %q: the directions are %s, or none", e.Stick, strings.Join(StickNames(), ", "))
	}
	if e.Ticks < 0 || e.Ticks > 65535 {
		return fmt.Errorf("%d ticks: 1-65535", e.Ticks)
	}
	if e.Until == nil {
		if e.Ticks == 0 {
			return errors.New(`an entry lasts "ticks" ticks, or "until" the player is somewhere`)
		}
		return nil
	}
	u := e.Until
	if u.X == nil && u.Y == nil {
		return errors.New(`"until" has an X, a Y, or both`)
	}
	if (u.X != nil && (*u.X < 0 || *u.X > 255)) || (u.Y != nil && (*u.Y < 0 || *u.Y > 255)) {
		return errors.New(`"until" is a sprite position: X and Y 0-255`)
	}
	return nil
}

// Cycle steps the colour of characters First to First+Count-1, whole
// groups of 8, through Colours, the next every Frames frames, round
// and round, on Background (0, none: the backdrop), from the step to
// the scene's end, a step of it on each Frames-th frame of the steps
// that take frames. A cycle ends any earlier cycle whose groups it
// meets.
//
// It's Jumpman's cycling colour (CycleColor), a colour register that
// BonusCountdown steps through CycleColors' 8 hues ($54, $94, $0F, $66,
// $18, $07, $F6, and the $AD after the table) on frames where
// FrameCount AND CycleMask (7) is 0, every 8 frames; its title shows
// it as playfield colours 2 and 3 from line 47 (TitleDLI, the logo's
// colour 3), and the demo's DemoFlashVBI flashes another (SplitPF3)
// on and off every 30 frames. The ColecoVision has colours by group of
// characters, not by register: a cycling register is a cycle on the
// groups of the characters drawn in its colour (an art step's picture
// on characters of its own), the hues the ColecoVision's colours
// nearest them, and a flash a cycle of the colour and 0.
type Cycle struct {
	First      int   `json:"first"`
	Count      int   `json:"count"`
	Colours    []int `json:"colours"`
	Background int   `json:"background,omitempty"`
	Frames     int   `json:"frames"`
}

func (c Cycle) check() error {
	if err := (Band{First: c.First, Count: c.Count, Background: c.Background}).check(); err != nil {
		return err
	}
	if len(c.Colours) == 0 {
		return errors.New("the cycle has no colours")
	}
	for _, col := range c.Colours {
		if col < 0 || col > 15 {
			return fmt.Errorf("colour %d: a colour is 0 (none) to 15", col)
		}
	}
	if c.Frames < 1 || c.Frames > 255 {
		return fmt.Errorf("a colour every %d frames: 1-255", c.Frames)
	}
	return nil
}

// Overlaps is whether the cycle's groups and o's meet.
func (c Cycle) Overlaps(o Cycle) bool {
	return c.First < o.First+o.Count && o.First < c.First+c.Count
}
