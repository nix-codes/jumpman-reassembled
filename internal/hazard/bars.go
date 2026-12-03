package hazard

import (
	"errors"
	"fmt"

	"jumpman/internal/screen"
)

// Bars slide across the screen, each at its own height. They start
// parked off the left edge; each bomb touched sends the next one out, at
// the left edge, 2 pixels a tick left or right at random, in a random
// colour. They don't kill: they shove. While the player touches a sprite
// (any: the video chip's collision flag), the bar whose band the player
// is in moves them with it. Modelled on level 6, WALLS.
//
//	{"kind": "bars", "ys": [13, 37, 61, 85, 109, 133]}
//
// ys are the bars' sprite Ys (1-8 bars), in the order they come out. A
// bar's band is the 24 lines from 8 above it.
type bars struct {
	ys     []byte
	x      []byte
	speeds []byte // +2 or -2; 0 while parked
	colour []byte
	out    int // bars out
}

const (
	maxBars    = 8
	barPattern = 0xC8
	barRight   = 2
	barLeft    = 0xFE
	bandAbove  = 8  // a bar's band starts this many lines above it
	bandLines  = 24 // and is this many lines high
)

func init() {
	Register(Kind{Name: "bars", New: newBars, Slots: []byte{barPattern}})
}

func newBars(settings []byte, _ Level) (Hazard, error) {
	var s struct {
		Ys []int `json:"ys"`
	}
	if err := Decode(settings, &s); err != nil {
		return nil, err
	}
	if len(s.Ys) == 0 || len(s.Ys) > maxBars {
		return nil, errors.New(`"ys" should have 1-8 bars`)
	}
	b := &bars{}
	for i, y := range s.Ys {
		if y < bandAbove || y > maxSpriteY {
			return nil, fmt.Errorf("bar %d: y is %d: it should be %d-%d", i+1, y, bandAbove, maxSpriteY)
		}
		b.ys = append(b.ys, byte(y))
	}
	n := len(b.ys)
	b.x, b.speeds, b.colour = make([]byte, n), make([]byte, n), make([]byte, n)
	return b, nil
}

func (b *bars) Sprites() int { return len(b.ys) }

// Start: no bars out, all parked off the left edge (L6_INIT).
func (b *bars) Start(World) {
	b.out = 0
	clear(b.x)
	clear(b.speeds)
	clear(b.colour)
}

// BombTouched: the next bar, until all are out, comes out at the left
// edge with a random speed and colour, 2-14 (L6_BOMB_TOUCHED).
func (b *bars) BombTouched(w World) {
	if b.out == len(b.ys) {
		return
	}
	n := b.out
	b.out++
	b.speeds[n] = barRight
	if w.QuickRandom()&1 != 0 {
		b.speeds[n] = barLeft
	}
	b.x[n] = 0
	colour := w.Random()&0x0F + 2
	for colour >= 0x0F {
		colour = w.Random()&0x0F + 2
	}
	b.colour[n] = colour
}

// Tick: the bars out move. While sprites touch, the player moves with
// the bar of the band they're in (L6_MOVE_BARS).
func (b *bars) Tick(w World) {
	if b.out == 0 {
		return
	}
	for i := range b.out {
		b.x[i] += b.speeds[i]
	}
	if !w.SpritesTouching() {
		return
	}
	_, y := w.Player()
	for i, by := range b.ys {
		if y >= by-bandAbove && y < by-bandAbove+bandLines {
			w.MovePlayer(int(int8(b.speeds[i])), 0)
			return
		}
	}
}

// Draw: a parked bar is off the left edge, its early clock bit set.
func (b *bars) Draw(s []screen.Sprite) {
	for i, y := range b.ys {
		c := b.colour[i]
		if i >= b.out {
			c = screen.EarlyClock
		}
		s[i] = screen.Sprite{Y: y, X: b.x[i], Pattern: barPattern, Colour: c}
	}
}

func (b *bars) Touches(x, y byte) bool { return false }
