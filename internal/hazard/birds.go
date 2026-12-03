package hazard

import (
	"fmt"

	"jumpman/internal/data"
	"jumpman/internal/screen"
)

// Birds fly with the gusts of a wind, always right and down, and come
// back at the left or top edge when they leave the screen. They kill on
// touch. Modelled on level 12, Hurricane.
//
//	{"kind": "birds", "count": 3}
//
// count is how many, 1-8 (3 if left out).
type birds struct {
	birds     []data.YX // their sprite positions
	gust      byte      // the gust blowing, an index in data.L12Gusts
	gustTicks byte      // the ticks left of it
	flap      byte      // the step of their flap, in data.L12Flap
}

const (
	maxBirds   = 8
	birdColour = 0x0E // grey
	noGust     = 0xFF // before the first gust

	// Sprite Ys: a bird is placed at birdTopY, above the top of the
	// screen, to come in from there. Moving down to offBottom or more
	// (but less than comingIn, from where it's still coming in) it has
	// left the bottom.
	birdTopY  = 0xEC
	offBottom = 0xAC
	comingIn  = 0xDE
)

// birdHitbox is level 12's (L12_HAZARDS).
var birdHitbox = data.Hitbox{Below: 12, Above: 5, Right: 11, Left: 5}

func init() {
	Register(Kind{Name: "birds", New: newBirds, Slots: data.L12Flap[:]})
}

func newBirds(settings []byte, _ Level) (Hazard, error) {
	s := struct {
		Count *int `json:"count"`
	}{}
	if err := Decode(settings, &s); err != nil {
		return nil, err
	}
	n := 3
	if s.Count != nil {
		n = *s.Count
	}
	if n < 1 || n > maxBirds {
		return nil, fmt.Errorf(`"count" is %d: it should be 1-%d`, n, maxBirds)
	}
	return &birds{birds: make([]data.YX, n), gust: noGust}, nil
}

func (b *birds) Sprites() int { return len(b.birds) }

// Start: the first gust, and the birds placed (L12_INIT).
func (b *birds) Start(w World) {
	b.newGust(w)
	b.Restart(w)
}

// Restart: the birds placed again (L12_PLACE_BIRDS).
func (b *birds) Restart(w World) {
	for i := range b.birds {
		b.place(w, i)
	}
}

// Tick: the birds move by the gust's steps, flapping, and any that
// leaves the screen is placed again. A new gust when this one runs out
// (L12_WIND).
func (b *birds) Tick(w World) {
	b.gustTicks--
	if b.gustTicks == 0 {
		b.newGust(w)
	}
	gust := data.L12Gusts[b.gust]
	b.flap++
	for i := range b.birds {
		p := &b.birds[i]
		y := p.Y + gust.DY
		if y >= offBottom && y < comingIn { // off the bottom
			b.place(w, i)
			continue
		}
		x := int(p.X) + int(gust.DX)
		if x > 0xFF { // off the right edge
			b.place(w, i)
			continue
		}
		p.X, p.Y = byte(x), y
	}
}

// place puts bird i at X 0 and a random Y in the top 160 lines, or
// above the top at a random X (L12_PLACE_BIRD).
func (b *birds) place(w World, i int) {
	p := &b.birds[i]
	if w.Random()&1 != 0 {
		p.X, p.Y = 0, randomBelow(w, 0xA0)
		return
	}
	p.X, p.Y = randomBelow(w, 0xE0), birdTopY
}

// randomBelow is a random number below n.
func randomBelow(w World, n byte) byte {
	for {
		if r := w.Random(); r < n {
			return r
		}
	}
}

// newGust: a gust lasting 30-157 ticks, in a different one of the four
// directions (L12_NEW_GUST).
func (b *birds) newGust(w World) {
	b.gustTicks = w.Random()&0x7F + 0x1E
	gust := w.Random() & 3
	for gust == b.gust {
		gust = w.Random() & 3
	}
	b.gust = gust
}

func (b *birds) Draw(s []screen.Sprite) {
	pattern := data.L12Flap[b.flap&7]
	for i, p := range b.birds {
		s[i] = screen.Sprite{Y: p.Y, X: p.X, Pattern: pattern, Colour: birdColour}
	}
}

func (b *birds) Touches(x, y byte) bool {
	for _, p := range b.birds {
		if Hits(birdHitbox, x, y, screen.Sprite{Y: p.Y, X: p.X}) {
			return true
		}
	}
	return false
}
