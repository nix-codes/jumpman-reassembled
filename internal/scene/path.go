package scene

import (
	"errors"
	"fmt"
	"strings"

	"jumpman/internal/data"
	"jumpman/internal/pixel"
	"jumpman/internal/soundset"
)

// Path moves sprites of their own along paths: each of Sprites is a
// sprite's path, a list of entries read in turn, the first a place. A
// step of the paths, a tick, comes every Frames frames: on a tick a
// sprite with steps left of a move takes one, else it reads its next
// entry, which takes the tick. A place puts the sprite at To in Colour
// (0, none, hides it); a move moves it DX, DY a tick for Steps ticks,
// showing Frames' patterns in turn, a pattern a tick, and a sound plays
// as an entry that has one is read. The paths go on, from the step that
// starts them, to the scene's end, a tick on every Frames-th frame of
// the steps that take frames; with Wait the step takes the frames
// until the paths have ended. A sprite at the end of its path stays.
//
// The sprites are Sprite, Sprite+1, and on, of PathSprites from
// FirstPathSprite, and their patterns are Patterns, 16 by 16, which take
// sprite patterns First, First+4, and on, until the scene's end. A path
// started on a sprite another path has takes it over.
//
// It's Jumpman's title animation (AnimVBI, DemoPart4): there sprites 3
// and 4 go along AnimPath3 and AnimPath4 a step every PlayerTick
// (PlayerDelay 1: every 2 frames), their patterns AnimGfx's. A path
// there is ANIM_MOVE dx, dy, steps, frame (the frame shown in turn with
// the next, by AnimFrameBase, flipped each tick: here "frames": [f,
// f+1]), ANIM_POS x, y, colour (here a place), and ANIM_SHAPE (the
// patterns, here the step's). AnimPosSound starts AnimSounds' sounds at
// places with certain Xs: here a place's own sound. The positions are
// the ColecoVision's, scaled from the Atari's as the other steps' are.
//
// With Clocks the Xs and DXs are the Atari's own, in colour clocks from its
// playfield's left edge, a pixel and a half each, for moves of an odd number of
// them. A place can then be off the screen: X -96 to 207, Y -64 to 191.
type Path struct {
	Clocks   bool          `json:"clocks,omitempty"`
	Sprite   int           `json:"sprite"`
	First    int           `json:"first"`
	Frames   int           `json:"frames"`
	Patterns []data.Sprite `json:"patterns"`
	Sprites  [][]PathEntry `json:"sprites"`
	Wait     bool          `json:"wait,omitempty"`
}

// PathEntry is an entry of a sprite's path: a place (To set) or a move
// (Steps set), and a sound to play as it's read.
type PathEntry struct {
	To     *Point `json:"to,omitempty"`
	Colour int    `json:"colour,omitempty"`
	DX     int    `json:"dx,omitempty"`
	DY     int    `json:"dy,omitempty"`
	Steps  int    `json:"steps,omitempty"`
	Frames []int  `json:"frames,omitempty"`
	Sound  string `json:"sound,omitempty"`
}

// The sprites paths have: sprites 4-11 (the levels' bullets', unused by
// the scenes' other steps).
const (
	FirstPathSprite = 4
	PathSprites     = 8
)

// PathSprite is a sprite going along its path.
type PathSprite struct {
	Path    []PathEntry
	Next    int // the next entry to read
	Steps   int // steps left of the move being made
	DX, DY  int
	Frames  []int
	X, Y    byte
	Clocks  bool // the path's: Clock is the X, and not X
	Clock   int
	Colour  int
	Pattern int // the pattern shown, an index in the path step's
}

// Done is whether the sprite is at its path's end.
func (s *PathSprite) Done() bool { return s.Steps == 0 && s.Next == len(s.Path) }

// Tick is tick t (from 0) of the sprite: a step of a move, or its next
// entry read. It returns the sound to play, if any.
func (s *PathSprite) Tick(t int) string {
	if s.Steps > 0 {
		s.Steps--
		s.X += byte(s.DX)
		s.Clock += s.DX
		s.Y += byte(s.DY)
		s.Pattern = s.Frames[t%len(s.Frames)]
		return ""
	}
	if s.Next == len(s.Path) {
		return ""
	}
	e := s.Path[s.Next]
	s.Next++
	if e.To != nil {
		s.X, s.Y, s.Colour = byte(e.To.X), byte(e.To.Y), e.Colour
		s.Clock = e.To.X
	} else {
		s.DX, s.DY, s.Steps, s.Frames = e.DX, e.DY, e.Steps, e.Frames
	}
	return e.Sound
}

// Left is the screen's column of the sprite's first, in a path in clocks as the
// shapes' (package pixel) have a clock's.
func (s *PathSprite) Left() int {
	if !s.Clocks {
		return int(s.X)
	}
	return (3*s.Clock+1)>>1 + pixel.TouchLeft
}

// Ticks is how many ticks the path takes to end: its longest sprite's.
func (p Path) Ticks() int {
	most := 0
	for _, path := range p.Sprites {
		n := 0
		for _, e := range path {
			n += 1 + e.Steps
		}
		most = max(most, n)
	}
	return most
}

func (p Path) check() error {
	if len(p.Sprites) == 0 {
		return errors.New("the path has no sprites")
	}
	if p.Sprite < FirstPathSprite || p.Sprite+len(p.Sprites) > FirstPathSprite+PathSprites {
		return fmt.Errorf("%d sprites from sprite %d: paths have sprites %d-%d", len(p.Sprites), p.Sprite, FirstPathSprite, FirstPathSprite+PathSprites-1)
	}
	if p.Frames < 1 || p.Frames > 255 {
		return fmt.Errorf("a tick every %d frames: 1-255", p.Frames)
	}
	if len(p.Patterns) == 0 {
		return errors.New("the path has no patterns")
	}
	if p.First%4 != 0 || p.First < 0 || p.First+4*len(p.Patterns) > 256 {
		return fmt.Errorf("%d patterns from sprite pattern %d: a multiple of 4, and 4 a pattern within 0-255", len(p.Patterns), p.First)
	}
	for i, sp := range p.Patterns {
		for r, row := range sp {
			if len(row) != 16 || strings.Trim(row, "#.") != "" {
				return fmt.Errorf("pattern %d, row %d, %q: 16 pixels, '#' or '.'", i, r, row)
			}
		}
	}
	for i, path := range p.Sprites {
		if err := p.checkSprite(path); err != nil {
			return fmt.Errorf("sprite %d: %w", p.Sprite+i, err)
		}
	}
	if n := p.Ticks() * p.Frames; p.Wait && n > 65535 {
		return fmt.Errorf("the path takes %d frames: a step waits at most 65535", n)
	}
	return nil
}

// checkSprite checks a sprite's path: its entries, and that it's never
// at Y 208, which ends the video chip's sprite list.
func (p Path) checkSprite(path []PathEntry) error {
	if len(path) == 0 || path[0].To == nil {
		return errors.New("a path starts with a place")
	}
	for i, e := range path {
		if err := p.checkEntry(e); err != nil {
			return fmt.Errorf("entry %d: %w", i+1, err)
		}
	}
	s := PathSprite{Path: path}
	for t := 0; !s.Done(); t++ {
		s.Tick(t)
		if s.Y == 208 {
			return fmt.Errorf("entry %d takes the sprite to Y 208, which ends the video chip's sprite list", s.Next)
		}
	}
	return nil
}

func (p Path) checkEntry(e PathEntry) error {
	if e.Sound != "" {
		if _, ok := soundset.Named(e.Sound); !ok {
			return fmt.Errorf("sound %q: there are %s", e.Sound, strings.Join(soundset.Names(), ", "))
		}
	}
	if e.To != nil {
		if e.Steps != 0 || e.DX != 0 || e.DY != 0 || e.Frames != nil {
			return errors.New("a place (to) has no dx, dy, steps or frames")
		}
		if x, y := e.To.X, e.To.Y; p.Clocks && (x < -96 || x > 207 || y < -64 || y > 191) {
			return fmt.Errorf("place at clock %d, line %d: X is -96 to 207, Y -64 to 191", x, y)
		}
		if err := points("place", []Point{*e.To}, 1); err != nil && !p.Clocks {
			return err
		}
		if e.Colour < 0 || e.Colour > 15 {
			return fmt.Errorf("colour %d: a colour is 0 (none) to 15", e.Colour)
		}
		return nil
	}
	if e.Colour != 0 {
		return errors.New("a move has no colour: a place sets it")
	}
	if e.Steps < 1 || e.Steps > 255 {
		return fmt.Errorf("%d steps: a move is 1-255 (a place has \"to\")", e.Steps)
	}
	if e.DX < -128 || e.DX > 127 || e.DY < -128 || e.DY > 127 {
		return fmt.Errorf("a move of %d, %d: each -128 to 127 a step", e.DX, e.DY)
	}
	if len(e.Frames) == 0 {
		return errors.New("a move has frames, the patterns shown in turn")
	}
	for _, f := range e.Frames {
		if f < 0 || f >= len(p.Patterns) {
			return fmt.Errorf("frame %d: the patterns are 0-%d", f, len(p.Patterns)-1)
		}
	}
	return nil
}
