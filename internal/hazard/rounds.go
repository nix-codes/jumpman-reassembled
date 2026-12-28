package hazard

import (
	"encoding/json"
	"fmt"

	"jumpman/internal/pixel"
	"jumpman/internal/screen"
)

// rounds are things that go round on paths without forks, a step every
// game-speed tick by a count of their own, as the Atari 800 Jumpman's levels
// 16 and 18 have them (PlatformHandler, BallHandler): platforms and balls.
type rounds struct {
	net *pathNet
	p   []rounder

	began   bool // play has
	out     bool // shown
	wait    int  // frames to the next step
	picture int  // 0-3, the next each step
	woken   waking
}

type rounder struct {
	startX, startY int // in clocks and lines
	colour         byte
	start          int // the step its path starts at

	pathWalker      // in clocks and lines
	turned     bool // it read its path on the last tick, and no frame without a tick has passed
}

// roundStart is one's settings.
type roundStart struct {
	X      int    `json:"x"`
	Y      int    `json:"y"`
	Colour *int   `json:"colour"`
	Path   string `json:"path"`
}

const (
	maxRounds   = 4
	roundColour = 15
)

// newRounds are the things called name (and an s) in the settings, each so
// many clocks wide and lines high: they stay on the play area.
func newRounds(name string, starts []roundStart, paths map[string][]json.RawMessage, clocks, lines int) (rounds, error) {
	if len(starts) == 0 || len(starts) > maxRounds {
		return rounds{}, fmt.Errorf(`"%ss" has %d: there should be 1-%d`, name, len(starts), maxRounds)
	}
	net, err := parsePaths(paths, nil)
	if err != nil {
		return rounds{}, err
	}
	place := func(clock, y int) error {
		if clock < 0 || clock > pixel.TouchWidth-clocks || y < 0 || y > screen.PlayHeight-lines {
			return fmt.Errorf("x %d, y %d: x should be %d-%d and y 0-%d", clockPixel(clock), y,
				clockPixel(0), clockPixel(pixel.TouchWidth-clocks), screen.PlayHeight-lines)
		}
		return nil
	}
	r := rounds{net: net}
	for i, s := range starts {
		c := roundColour
		if s.Colour != nil {
			if c = *s.Colour; c < 2 || c > 15 {
				return rounds{}, fmt.Errorf(`%s %d: "colour" is %d: it should be 2-15`, name, i+1, c)
			}
		}
		clock := pixel.Clock(s.X)
		if err := net.check(s.Path, clock, s.Y, place); err != nil {
			return rounds{}, fmt.Errorf("%s %d: %w", name, i+1, err)
		}
		r.p = append(r.p, rounder{startX: clock, startY: s.Y, colour: byte(c), start: net.start[s.Path]})
	}
	return r, nil
}

// start: at their places (LevelInit), not shown until the first tick, which
// comes as the hail's.
func (r *rounds) start(w World) {
	r.began, r.out, r.picture, r.woken = false, false, 2, waking{}
	r.wait = max(w.Speed()-3, 1)
	for i := range r.p {
		o := &r.p[i]
		o.pathWalker = pathWalker{x: o.startX, y: o.startY, at: o.start}
		o.turned = false
	}
}

// count is a frame of their ticks, with a step on the tick if they move:
// whether one read its path.
func (r *rounds) count(w World, move bool) (turned bool) {
	r.wait--
	tick := r.wait <= 0
	if tick {
		r.wait = w.Speed()
	}
	if !move {
		return false
	}
	if !tick {
		for i := range r.p {
			r.p[i].turned = false
		}
		return false
	}
	r.out = true
	r.picture = (r.picture + 1) & 3
	for i := range r.p {
		if r.p[i].stride(r.net) {
			r.p[i].turned, turned = true, true
		}
	}
	return turned
}
