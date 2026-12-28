package hazard

import (
	"errors"
	"fmt"

	"jumpman/internal/pixel"
	"jumpman/internal/screen"
)

// Guards stand still, turning to face the player, and kill on touch. They're
// behind the playfield: what's drawn of it hides them, though they kill there
// too. Modelled on the Atari 800 Jumpman's level 25, MYSTERY MAZE, with 5 lives
// or more (GuardHandler), where they lurk behind its curtain ("curtain", in
// package cartridge's shapes.go).
//
//	{"kind": "guards", "right": "guard-right", "left": "guard-left",
//	 "guards": [{"x": 74, "y": 160}]}
//
// right and left are the level's shapes they're drawn as, looking that way, in
// colours that mean nothing to the player; x, y each one's top-left corner.
// A guard looks left while the player's left edge is left of its own.
//
// As in that game, they're over the playfield, for all to see, while the player
// appears after a death (its StartLife puts the sprites in front).
type guards struct {
	sides [2]guardSide // right, left
	at    []guardAt
	shown int // the side drawn, -1 before play starts
	hit   bool
}

type guardSide struct {
	shape string
	art   []string // as World.TouchesPlayer takes it
}

type guardAt struct {
	X int `json:"x"`
	Y int `json:"y"`
}

const maxGuards = 8

func init() { Register(Kind{Name: "guards", New: newGuards}) }

func newGuards(settings []byte, level Level) (Hazard, error) {
	var s struct {
		Right  string    `json:"right"`
		Left   string    `json:"left"`
		Guards []guardAt `json:"guards"`
	}
	if err := Decode(settings, &s); err != nil {
		return nil, err
	}
	if level.Pixels == nil {
		return nil, errors.New("guards are behind a playfield drawn in pixels: the level needs shapes")
	}
	if len(s.Guards) < 1 || len(s.Guards) > maxGuards {
		return nil, fmt.Errorf(`"guards" has %d: it should have 1-%d`, len(s.Guards), maxGuards)
	}
	h := &guards{at: s.Guards, shown: -1}
	for i, side := range []struct{ key, name string }{{`"right"`, s.Right}, {`"left"`, s.Left}} {
		sh, err := gateShape(level, side.key, side.name)
		if err != nil {
			return nil, err
		}
		for k, g := range s.Guards {
			if g.X < 0 || g.Y < 0 || g.X+sh.Width() > screen.Width || g.Y+sh.Height() > screen.PlayHeight {
				return nil, fmt.Errorf("guard %d at x %d, y %d goes outside the play area", k+1, g.X, g.Y)
			}
			if (g.X-pixel.TouchLeft)%3 != 0 {
				return nil, fmt.Errorf(`guard %d's "x" is %d: it should be %d and a whole number of 3-pixel steps`, k+1, g.X, pixel.TouchLeft)
			}
		}
		h.sides[i] = guardSide{side.name, clockArt(sh, s.Guards[0].X)}
	}
	return h, nil
}

func (h *guards) Sprites() int { return 0 }

func (h *guards) Draw([]screen.Sprite) {}

func (h *guards) Start(w World) {
	h.shown, h.hit = -1, false
	w.OverlayBehind(true)
}

func (h *guards) Restart(World) { h.hit = false }

// Frame: a look at whether what the last frame showed touches the player, and
// the way to face. The first puts them there.
func (h *guards) Frame(w World) {
	for _, g := range h.at {
		h.hit = h.hit || h.shown >= 0 && w.TouchesPlayer(h.sides[h.shown].art, g.X, g.Y)
	}
	side := 0
	if x, _ := w.PlayerAt(); x-1 < h.at[0].X {
		side = 1
	}
	if side == h.shown {
		return
	}
	for _, g := range h.at {
		if h.shown >= 0 {
			w.EraseOverlay(h.sides[h.shown].shape, g.X, g.Y)
		}
		w.DrawOverlay(h.sides[side].shape, g.X, g.Y)
	}
	h.shown = side
}

func (h *guards) DeadFrame(w World, p DeadPhase) {
	switch p {
	case Appearing:
		w.OverlayBehind(false)
	case Alive:
		w.OverlayBehind(true)
	}
}

// Tick: a touch counts until the next tick's look at Touches.
func (h *guards) Tick(World) { h.hit = false }

func (h *guards) Touches(_, _ byte) bool { return h.hit }
