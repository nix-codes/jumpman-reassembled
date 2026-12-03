package hazard

// This file is the worked example in HAZARDS.md: a small kind written to
// show how a hazard is put together. It's a real kind, tested like the
// others.

import (
	"fmt"

	"jumpman/internal/data"
	"jumpman/internal/screen"
)

// Patrol is a guard that paces back and forth between two X positions
// at one height, and kills on touch. It isn't from the original game.
//
//	{"kind": "patrol", "from": 40, "to": 200, "y": 157, "speed": 1, "colour": 15}
//
// from and to are the ends of its beat, as sprite Xs; y is its sprite
// Y; speed is pixels a tick, 1-4 (1 if left out); colour is 2-15 (15,
// white, if left out). It starts at from, heading for to.
type patrol struct {
	// Its settings.
	from, to, y byte
	speed       byte
	colour      byte

	// Its state, set by Start: the game makes a new patrol each time
	// its level starts, but Start must set everything all the same.
	x       byte
	forward bool // heading for to
	step    byte // its animation's frame, 0-3
	clock   byte // frames to the next one
}

const (
	patrolPattern = 0xDC // its 4 frames: $DC, $E0, $E4, $E8 (level 11's chaser)
	patrolFrames  = 8    // frames between animation steps
)

// patrolHitbox: the player dies closer than this to it.
var patrolHitbox = data.Hitbox{Below: 8, Above: 8, Right: 6, Left: 6}

// init registers the kind: its name in level files, and the function
// that reads its settings.
func init() {
	Register(Kind{Name: "patrol", New: newPatrol, Slots: []byte{0xDC, 0xE0, 0xE4, 0xE8}})
}

// newPatrol reads and checks the settings. Pointers tell a setting left
// out from one set to 0, for the defaults.
func newPatrol(settings []byte, _ Level) (Hazard, error) {
	var s struct {
		From   int  `json:"from"`
		To     int  `json:"to"`
		Y      int  `json:"y"`
		Speed  *int `json:"speed"`
		Colour *int `json:"colour"`
	}
	if err := Decode(settings, &s); err != nil {
		return nil, err
	}
	speed, colour := 1, 15
	if s.Speed != nil {
		speed = *s.Speed
	}
	if s.Colour != nil {
		colour = *s.Colour
	}
	switch {
	case s.From < 0 || s.From > 255 || s.To < 0 || s.To > 255 || s.From == s.To:
		return nil, fmt.Errorf(`"from" %d and "to" %d: they should be different, 0-255`, s.From, s.To)
	case s.Y < 0 || s.Y > maxSpriteY:
		return nil, fmt.Errorf(`"y" is %d: it should be 0-%d`, s.Y, maxSpriteY)
	case speed < 1 || speed > 4:
		return nil, fmt.Errorf(`"speed" is %d: it should be 1-4`, speed)
	case colour < 2 || colour > 15:
		return nil, fmt.Errorf(`"colour" is %d: it should be 2-15`, colour)
	}
	return &patrol{
		from: byte(s.From), to: byte(s.To), y: byte(s.Y),
		speed: byte(speed), colour: byte(colour),
	}, nil
}

// Sprites: one.
func (p *patrol) Sprites() int { return 1 }

// Start: at the start of its beat.
func (p *patrol) Start(World) {
	p.x, p.forward = p.from, true
	p.step, p.clock = 0, patrolFrames
}

// Restart: after a death, back to the start of its beat, so the player
// doesn't appear next to it.
func (p *patrol) Restart(w World) { p.Start(w) }

// Tick: speed pixels along its beat, turning at the ends.
func (p *patrol) Tick(World) {
	target := p.to
	if !p.forward {
		target = p.from
	}
	for range p.speed {
		switch {
		case p.x < target:
			p.x++
		case p.x > target:
			p.x--
		}
	}
	if p.x == target {
		p.forward = !p.forward
	}
}

// Frame: its animation, a step every 8 frames whatever the game's speed.
func (p *patrol) Frame(World) {
	if p.clock--; p.clock == 0 {
		p.clock = patrolFrames
		p.step = (p.step + 1) & 3
	}
}

// Draw: its sprite.
func (p *patrol) Draw(s []screen.Sprite) {
	s[0] = screen.Sprite{Y: p.y, X: p.x, Pattern: patrolPattern + 4*p.step, Colour: p.colour}
}

// Touches: within its hitbox.
func (p *patrol) Touches(x, y byte) bool {
	return Hits(patrolHitbox, x, y, screen.Sprite{Y: p.y, X: p.x})
}
