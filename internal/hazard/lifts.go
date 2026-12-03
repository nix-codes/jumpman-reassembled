package hazard

import (
	"fmt"

	"jumpman/internal/screen"
)

// Lifts are ladders that slide up and down 2 pixels a tick, turning at
// the ends of their travel, and turning round whenever a bomb is touched
// (unless they've just turned at an end). The player climbs them like the
// map's ladders. They don't harm. Modelled on level 3, SREDDAL.
//
//	{"kind": "lifts", "ladders": [
//	  {"x": 108, "y": 31, "down": true},
//	  {"x": 132, "y": 151}
//	], "top": 15, "foot": 167}
//
// Each ladder is 3 sprites, one above the other: x is their X, and y the
// lowest one's Y as it starts, which moves between top and foot (15 and
// 167 if left out); down says it starts going down. The player climbs
// one at X x+3.
type lifts struct {
	ladders   []lift
	top, foot byte
}

type lift struct {
	x, startY byte
	y         byte // the lowest sprite's Y
	startDown bool
	speed     byte // 2 down, $FE up
}

const (
	maxLifts    = 4
	liftParts   = 3 // sprites
	liftPattern = 0x08
	liftColour  = 0x04 // dark blue
	liftDown    = 2
	liftUp      = 0xFE
)

func init() {
	Register(Kind{Name: "lifts", New: newLifts, Slots: []byte{liftPattern}})
}

func newLifts(settings []byte, _ Level) (Hazard, error) {
	var s struct {
		Ladders []struct {
			X    int  `json:"x"`
			Y    int  `json:"y"`
			Down bool `json:"down"`
		} `json:"ladders"`
		Top  *int `json:"top"`
		Foot *int `json:"foot"`
	}
	if err := Decode(settings, &s); err != nil {
		return nil, err
	}
	top, foot := 15, 167
	if s.Top != nil {
		top = *s.Top
	}
	if s.Foot != nil {
		foot = *s.Foot
	}
	if top < 0 || foot > maxSpriteY || top >= foot || (foot-top)%2 != 0 {
		return nil, fmt.Errorf(`"top" %d and "foot" %d: they should be 0-%d, top above foot, an even number of lines apart`, top, foot, maxSpriteY)
	}
	if len(s.Ladders) == 0 || len(s.Ladders) > maxLifts {
		return nil, fmt.Errorf(`"ladders" should have 1-%d ladders`, maxLifts)
	}
	l := &lifts{top: byte(top), foot: byte(foot)}
	for i, ld := range s.Ladders {
		if ld.X < 0 || ld.X > 252 {
			return nil, fmt.Errorf("ladder %d: x is %d: it should be 0-252", i+1, ld.X)
		}
		if ld.Y < top || ld.Y > foot || (ld.Y-top)%2 != 0 {
			return nil, fmt.Errorf("ladder %d: y is %d: it should be between top and foot, an even number of lines from them", i+1, ld.Y)
		}
		l.ladders = append(l.ladders, lift{x: byte(ld.X), startY: byte(ld.Y), startDown: ld.Down})
	}
	return l, nil
}

func (l *lifts) Sprites() int { return len(l.ladders) * liftParts }

// LadderColumns: the player climbs a ladder at X x+3.
func (l *lifts) LadderColumns() []byte {
	var cs []byte
	for _, ld := range l.ladders {
		cs = append(cs, ld.x+3)
	}
	return cs
}

// Start: each ladder where it starts, going its way (L3_INIT).
func (l *lifts) Start(World) {
	for i := range l.ladders {
		ld := &l.ladders[i]
		ld.y, ld.speed = ld.startY, liftUp
		if ld.startDown {
			ld.speed = liftDown
		}
	}
}

// Tick: each ladder moves, turning round at the end of its travel
// (L3_MOVE_LADDERS).
func (l *lifts) Tick(World) {
	for i := range l.ladders {
		ld := &l.ladders[i]
		ld.y += ld.speed
		switch {
		case ld.speed == liftDown && ld.y == l.foot:
			ld.speed = liftUp
		case ld.speed == liftUp && ld.y == l.top:
			ld.speed = liftDown
		}
	}
}

// BombTouched: each ladder turns round, except one that has just turned
// at an end (L3_REVERSE).
func (l *lifts) BombTouched(World) {
	for i := range l.ladders {
		ld := &l.ladders[i]
		if ld.speed == liftDown {
			if ld.y != l.top {
				ld.speed = liftUp
			}
		} else if ld.y != l.foot {
			ld.speed = liftDown
		}
	}
}

func (l *lifts) Draw(s []screen.Sprite) {
	for i, ld := range l.ladders {
		for j := range liftParts {
			y := ld.y - byte(16*(liftParts-1-j))
			s[i*liftParts+j] = screen.Sprite{Y: y, X: ld.x, Pattern: liftPattern, Colour: liftColour}
		}
	}
}

func (l *lifts) Touches(x, y byte) bool { return false }
