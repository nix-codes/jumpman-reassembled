package scene

import (
	"errors"
	"fmt"

	"jumpman/internal/screen"
)

// A pixels screen's player is the Atari 800 Jumpman's, on what the shapes
// steps' "touch" has them touch, as on a level with "atari_player":
//
//	{"player": {"from": {"x": -9, "y": 55}, "first": 2, "speed": 3, "held": true, "input": [{"stick": "right", "fire": true, "until": {"x": 27}}], "wait": true}}
//	{"player": {"speed": 3, "ladders": [27], "behind": true, "input": [{"stick": "down", "until": {"y": 157}}]}}
//	{"jolt": {"lines": 4, "frames": 2}}
//	{"lower": {"x": 74, "y": 92, "width": 108, "height": 32, "by": 2, "times": 22, "frames": 5}}
//	{"poses": [{"picture": 4, "frames": 32}, {"picture": 8, "dx": 2, "frames": 16}]}

// Player plays the player with input of the scene's own, as a demo step does
// on tiles (Demo): it goes on from this step, over the steps that take frames,
// until another takes the player over; with Wait the step takes the frames
// until its input has ended. After it the joystick is let go.
//
// It's how Jumpman's title plays its (TitleDemo): StickState and TriggerState
// forced, until SprX+1 or SprY+1 is somewhere. An entry's ticks and places are
// the player's: X as Ladders has it, a pixel and a half a clock.
type Player struct {
	// From puts them there, standing. X is as a level's, but can be off the
	// left of the screen. The scene's first player step has it.
	From *Point `json:"from,omitempty"`
	// First is the frames to the first tick, if not Speed; only with From. The
	// ticks then come every Speed frames whatever step has the player.
	First   int   `json:"first,omitempty"`
	Speed   int   `json:"speed"`
	Ladders []int `json:"ladders,omitempty"`
	Ropes   []int `json:"ropes,omitempty"`
	// Held: while this step has them they don't fall for standing on nothing
	// (CanFall 0).
	Held bool `json:"held,omitempty"`
	// Behind: from this step on they're behind what's drawn (GPRIOR $14).
	Behind bool `json:"behind,omitempty"`
	// Silent: while this step has them their moves make no sound, as under a
	// tune that takes all of the Atari's channels.
	Silent bool        `json:"silent,omitempty"`
	Input  []DemoInput `json:"input"`
	Wait   bool        `json:"wait,omitempty"`
}

func (p Player) check(started bool) error {
	if p.From == nil && !started {
		return errors.New(`the first player step places the player: it has "from"`)
	}
	if f := p.From; f != nil && (f.X < -16 || f.X > 255 || f.Y < 0 || f.Y > 165) {
		return fmt.Errorf(`"from" is %d, %d: X is -16 to 255, Y 0-165`, f.X, f.Y)
	}
	if p.First < 0 || p.First > 255 || p.First != 0 && p.From == nil {
		return fmt.Errorf(`"first" is %d: 1-255 frames, in a step with "from"`, p.First)
	}
	return Demo{From: &Point{}, Speed: p.Speed, Ladders: p.Ladders, Wavy: p.Ropes, Input: p.Input}.check(true)
}

// Pose is one of the player's pictures, 1-21, held for Frames frames after a
// move of DX clocks. A poses step takes the player over: they no longer move
// by themselves, and keep the last pose. Its frames go by over the steps after
// it that take frames. It's Jumpman's title's dance (TitleDanceVBI).
type Pose struct {
	Picture int `json:"picture"`
	DX      int `json:"dx,omitempty"`
	Frames  int `json:"frames"`
}

func (p Pose) check() error {
	if p.Picture < 1 || p.Picture > 21 {
		return fmt.Errorf("picture %d: the player's are 1-21", p.Picture)
	}
	if p.DX < -160 || p.DX > 160 || p.Frames < 1 || p.Frames > 65535 {
		return fmt.Errorf("%d clocks, %d frames: -160 to 160 clocks, 1-65535 frames", p.DX, p.Frames)
	}
	return nil
}

// Jolt shows the screen Lines lines higher for the next Frames frames, the
// player staying where they are, and touching what that moves to them
// (GameDisplayList's first blank lines).
type Jolt struct {
	Lines  int `json:"lines"`
	Frames int `json:"frames"`
}

func (j Jolt) check() error {
	if j.Lines < 1 || j.Lines > 16 || j.Frames < 1 || j.Frames > 255 {
		return fmt.Errorf("%d lines for %d frames: 1-16 lines, 1-255 frames", j.Lines, j.Frames)
	}
	return nil
}

// Lower moves a block of the play area, what's touched with it, By lines down,
// Times times, each after Frames frames (TitleScrollBitmap). It leaves nothing
// where it was.
type Lower struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
	By     int `json:"by"`
	Times  int `json:"times"`
	Frames int `json:"frames"`
}

func (l Lower) check() error {
	if l.By < 1 || l.Times < 1 || l.Frames < 1 || l.Frames > 255 {
		return fmt.Errorf("%d lines, %d times, every %d frames: each is 1 or more, the frames 255 at most", l.By, l.Times, l.Frames)
	}
	if l.Width < 1 || l.Height < 1 || l.X < 0 || l.Y < 0 || l.X+l.Width > screen.Width || l.Y+l.Height+l.By*l.Times > screen.PlayHeight {
		return fmt.Errorf("a block %d by %d at %d, %d goes off the play area, %d by %d pixels", l.Width, l.Height, l.X, l.Y, screen.Width, screen.PlayHeight)
	}
	return nil
}

// checkPlayer checks a poses, jolt or lower step.
func (st Step) checkPlayer(started bool) error {
	switch {
	case st.Player != nil:
		return st.Player.check(started)
	case st.Poses != nil:
		if !started {
			return errors.New("poses come after a player step")
		}
		if len(st.Poses) == 0 {
			return errors.New("there are no poses")
		}
		for i, p := range st.Poses {
			if err := p.check(); err != nil {
				return fmt.Errorf("pose %d: %w", i+1, err)
			}
		}
	case st.Jolt != nil:
		return st.Jolt.check()
	case st.Lower != nil:
		return st.Lower.check()
	}
	return nil
}
