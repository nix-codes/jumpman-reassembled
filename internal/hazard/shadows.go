package hazard

import (
	"fmt"

	"jumpman/internal/pixel"
	"jumpman/internal/screen"
)

// Shadows are look-alikes of the player: each bomb taken lets out one more,
// which goes the way the player has gone since their life began. They kill on
// touch. Modelled on the Atari 800 Jumpman's level 23, FOLLOW THE LEADER
// (RecordHandler, ShadowHandler).
//
//	{"kind": "shadows", "count": 3, "colour": 14}
//
// count is how many there can be, 1-4 (3 if left out), colour 2-15 (grey, 14,
// if left out).
//
// As in that game, there's no chance in it:
//   - on a tick of their own, as often as the game's, the player's place and
//     picture are noted if they've moved since the last, and each shadow
//     that's out goes on to the next note. So it's as far behind them as when
//     it came out, but for the ticks they've stood still: those bring it
//     nearer;
//   - there's room for 256 notes, then they're written over from the first: a
//     player who has made more moves than that before a bomb finds its shadow
//     somewhere on their last 256;
//   - they stand still while the player falls, and are gone once they lie dead.
//     The next life starts with none and a new trail;
//   - what a shadow's picture touches on the screen kills, to the pixel, by
//     the player's body (World.TouchesPlayer), looked at every frame.
type shadows struct {
	colour  byte
	shadows []shadow
	trail   [256]trailNote
	head    byte // the newest note

	out     bool // play has started
	ready   bool // the first tick, which does nothing else, has been
	release bool // a bomb has been taken since the last tick
	wait    int  // frames to the next step
	hit     bool // one has touched the player since the last tick
	woken   waking
}

type shadow struct {
	on   bool
	next byte      // the note it goes on to
	at   trailNote // the one it shows
}

// trailNote is where the player was, and their picture (pixel.AtariFigure).
type trailNote struct {
	clock, y int // the figure's top-left corner, in the Atari's colour clocks and in lines
	picture  int
}

const (
	maxShadows    = 4
	someShadows   = 3
	shadowColour  = 14
	shadowPattern = 0xA4
	noNote        = 0xFF // head, as a trail begins
)

// shadowArt is the player's figure without the line under the body, as that
// game's shadows are, by picture from 1.
var shadowArt = func() (art [len(pixel.AtariFigure)][]string) {
	for i := range pixel.AtariFigure {
		art[i] = pixel.AtariFigure[i][:10]
	}
	return art
}()

func init() {
	var slots []byte
	for i := range shadowArt {
		slots = append(slots, shadowPattern+4*byte(i))
	}
	Register(Kind{Name: "shadows", New: newShadows, Slots: slots, Sprites: clockSprites(shadowArt[:])})
}

func newShadows(settings []byte, _ Level) (Hazard, error) {
	var s struct {
		Count  *int `json:"count"`
		Colour *int `json:"colour"`
	}
	if err := Decode(settings, &s); err != nil {
		return nil, err
	}
	n, c := someShadows, shadowColour
	if s.Count != nil {
		n = *s.Count
	}
	if s.Colour != nil {
		c = *s.Colour
	}
	if n < 1 || n > maxShadows {
		return nil, fmt.Errorf(`"count" is %d: it should be 1-%d`, n, maxShadows)
	}
	if c < 2 || c > 15 {
		return nil, fmt.Errorf(`"colour" is %d: it should be 2-15`, c)
	}
	return &shadows{colour: byte(c), shadows: make([]shadow, n)}, nil
}

func (h *shadows) Sprites() int { return len(h.shadows) }

// Start: none is out. The first tick comes as the hail's.
func (h *shadows) Start(w World) {
	*h = shadows{colour: h.colour, shadows: h.shadows, head: noNote, wait: max(w.Speed()-3, 1)}
	for i := range h.trail {
		h.trail[i] = trailNote{clock: seenFrom - 8, picture: 1} // out of sight
	}
	h.clear()
}

// clear (ClearShadows).
func (h *shadows) clear() {
	clear(h.shadows)
	h.release = false
}

func (h *shadows) Restart(World) { h.hit, h.woken = false, waking{} }

// BombTaken (ReleaseShadow).
func (h *shadows) BombTaken(World, int, int) { h.release = true }

// Frame: a look at what touches, and on their tick a step.
func (h *shadows) Frame(w World) {
	h.out, h.woken = true, waking{}
	h.hit = h.hit || h.touch(w)
	alive := !h.hit && !w.PlayerFalling()
	if h.count(w, alive) && alive {
		h.step(w)
	}
}

// DeadFrame: they're gone on the first tick, unless a touch has the player
// falling again in that game (waking).
func (h *shadows) DeadFrame(w World, p DeadPhase) {
	if !h.out {
		return
	}
	touch := h.touch(w)
	on, _ := h.woken.dead(w, touch, p)
	alive := p == Alive && !touch
	switch tick := h.count(w, alive); {
	case tick && alive:
		h.step(w)
	case tick && !on:
		h.clear()
	}
}

// touch: whether what the last frame showed touches the player
// (DefaultFrameHook).
func (h *shadows) touch(w World) bool {
	for _, s := range h.shadows {
		if s.on && w.TouchesPlayer(seen(shadowArt[s.at.picture-1], s.at.clock), clockPixel(s.at.clock), s.at.y) {
			return true
		}
	}
	return false
}

// count is a frame of their ticks, and whether it has one. A player who isn't
// alive starts a new trail.
func (h *shadows) count(w World, alive bool) bool {
	if !alive {
		h.head = noNote
	}
	if h.wait--; h.wait > 0 {
		return false
	}
	h.wait = w.Speed()
	return true
}

// step notes where the player is, lets out the next shadow, and moves those
// that are out.
func (h *shadows) step(w World) {
	x, y := w.PlayerAt()
	now := trailNote{pixel.Clock(x - 1), y + 1, w.PlayerPicture()}
	if was := h.trail[h.head]; was.clock != now.clock || was.y != now.y {
		h.head++
		h.trail[h.head] = now
	}
	if !h.ready {
		h.ready = true
		return
	}
	for i := range h.shadows {
		s := &h.shadows[i]
		if h.release && !s.on {
			s.on, h.release = true, false
		}
		if s.on {
			s.at = h.trail[s.next]
			s.next++
		}
	}
	h.release = false
}

// Tick: a touch counts until the next tick's look at Touches.
func (h *shadows) Tick(World) { h.hit = false }

func (h *shadows) Touches(_, _ byte) bool { return h.hit }

func (h *shadows) Draw(s []screen.Sprite) {
	for i, sh := range h.shadows {
		s[i] = screen.Sprite{Y: hiddenY, Pattern: shadowPattern}
		x := clockPixel(sh.at.clock)
		if !sh.on || x <= -12 || x >= screen.Width {
			continue
		}
		s[i] = screen.Sprite{X: byte(x), Y: byte(sh.at.y - 1), Pattern: shadowPattern + 4*byte(sh.at.picture-1), Colour: h.colour}
		if x < 0 {
			s[i].X, s[i].Colour = byte(x+32), h.colour|screen.EarlyClock
		}
	}
}
