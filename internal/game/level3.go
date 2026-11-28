package game

import (
	"jumpman/internal/data"
	"jumpman/internal/screen"
)

// Level 3, SREDDAL: two moving ladders, each three sprites (12-14 on the
// left, 15-17 on the right), sliding up and down 2 pixels a tick. The
// player climbs them like the level's other ladders: their columns are in
// LADDER_COLUMNS, and touching them counts through the sprite collision
// flag (SpriteLadders).

const (
	l3Ladder      = 12   // the left ladder's first sprite; the right's is 15
	l3LadderTop   = 0x0F // its last sprite's Y at the top of its travel
	l3LadderFoot  = 0xA7 // and at the bottom
	l3SpeedDown   = 2
	l3SpeedUp     = 0xFE // -2
	l3LadderParts = 3
)

// l3State is level 3's SPECIAL_STATE: bytes 0 and 1 are the ladders'
// speeds, +2 (down) or -2 (up). And the Y of each ladder's 3 sprites.
type l3State struct {
	speeds [2]byte
	ys     [2][l3LadderParts]byte
}

func (s *l3State) loadSprites(t *[32]screen.Sprite) {
	for i := range s.ys {
		for j := range s.ys[i] {
			s.ys[i][j] = t[l3Ladder+i*l3LadderParts+j].Y
		}
	}
}

func (s *l3State) drawSprites(t *[32]screen.Sprite) {
	for i := range s.ys {
		for j, y := range s.ys[i] {
			t[l3Ladder+i*l3LadderParts+j].Y = y
		}
	}
}

func (s *l3State) pack(b *[specialSize]byte)   { copy(b[0:2], s.speeds[:]) }
func (s *l3State) unpack(b *[specialSize]byte) { copy(s.speeds[:], b[0:2]) }

func (g *Game) l3() *l3State { return specialState[l3State](g) }

// L3_INIT: the ladder sprites at L3_LADDER_YS; the left ladder starts
// down, the right one up.
func l3Init(g *Game) {
	s := g.l3()
	for i := range 2 * l3LadderParts {
		s.ys[i/l3LadderParts][i%l3LadderParts] = data.L3LadderYs[i]
	}
	s.speeds = [2]byte{l3SpeedDown, l3SpeedUp}
}

// L3_REVERSE: on each bomb touched, both ladders turn round, except one
// at the end it's heading for, which turns there anyway.
func l3Reverse(g *Game) {
	for i := range 2 {
		speed, y := &g.l3().speeds[i], g.l3().ys[i][l3LadderParts-1]
		if *speed&0x80 == 0 { // going down
			if y != l3LadderTop {
				*speed = l3SpeedUp
			}
		} else if y != l3LadderFoot {
			*speed = l3SpeedDown
		}
	}
}

// L3_MOVE_LADDERS: each tick, both ladders move (MOVE_LADDER), turning
// round when their last sprite reaches the end of the travel.
func l3MoveLadders(g *Game) {
	for i := range 2 {
		speed, ys := &g.l3().speeds[i], &g.l3().ys[i]
		for j := range ys {
			ys[j] += *speed
		}
		y := ys[l3LadderParts-1]
		if *speed&0x80 == 0 {
			if y == l3LadderFoot {
				*speed = l3SpeedUp
			}
		} else if y == l3LadderTop {
			*speed = l3SpeedDown
		}
	}
}
