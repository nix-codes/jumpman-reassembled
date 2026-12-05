package hazard

import (
	"fmt"

	"jumpman/internal/data"
	"jumpman/internal/screen"
	"jumpman/internal/soundset"
)

// Stones are dropped from above the screen at the player's X. They fall
// 2 pixels a tick, bounce towards the player when they land on
// something, and fall on; out of the bottom of the play area they're
// dropped again. They kill on touch. Modelled on level 4, HELLSTONES.
//
//	{"kind": "stones", "count": 4}
//
// count is how many, 1-8 (4 if left out). They're parked off the screen
// as the player appears, at the start and after each death, and dropped
// on the next tick.
type stones struct {
	stones []stone
}

type stone struct {
	x, y   byte
	dir    byte // stoneFalling, stoneRight or stoneLeft
	step   byte // its step along data.FallArc, bouncing
	length byte // its bounce's length in steps
	dropY  byte // the Y above the screen it's dropped from
}

const (
	maxStones    = 8
	stoneFalling = 0
	stoneRight   = 1
	stoneLeft    = 2

	stonePattern = 0x04
	stoneColour  = 0x0F // white
	stoneBottom  = 0xA7 // from this Y a stone has fallen out of the play area
	aboveScreen  = 0xEA // and from this one it's above the screen, being dropped
)

// bounceSound is a stone's bounce (level 4's).
var bounceSound = soundset.Songs("stones/bounce", 26)

// stoneHitbox is level 4's (L4_HAZARDS).
var stoneHitbox = data.Hitbox{Below: 6, Above: 6, Right: 4, Left: 4}

func init() {
	Register(Kind{Name: "stones", New: newStones, Slots: []byte{stonePattern}, Sounds: []soundset.Event{bounceSound}})
}

func newStones(settings []byte, _ Level) (Hazard, error) {
	var s struct {
		Count *int `json:"count"`
	}
	if err := Decode(settings, &s); err != nil {
		return nil, err
	}
	n := 4
	if s.Count != nil {
		n = *s.Count
	}
	if n < 1 || n > maxStones {
		return nil, fmt.Errorf(`"count" is %d: it should be 1-%d`, n, maxStones)
	}
	return &stones{stones: make([]stone, n)}, nil
}

func (s *stones) Sprites() int { return len(s.stones) }

// Start: all parked, the first two of each four to bounce for 6 steps,
// the others for 7, each dropped from its own Y (L4_INIT, L4_DROP_YS).
func (s *stones) Start(w World) {
	for i := range s.stones {
		s.stones[i] = stone{
			dir:    stoneFalling,
			length: 6 + byte(i/2%2),
			dropY:  data.L4DropYs[i%4],
		}
	}
	s.Restart(w)
}

// Restart: all parked off the screen, as the player appears
// (PLAYER_START's HIDE_OBJECTS).
func (s *stones) Restart(World) {
	for i := range s.stones {
		s.stones[i].y = hiddenY
	}
}

// Tick: each stone: a parked one is dropped, then it moves, and while
// it's out of the bottom of the play area it's dropped again and moves
// again (L4_MOVE_DROPS).
func (s *stones) Tick(w World) {
	for i := range s.stones {
		st := &s.stones[i]
		if st.y == hiddenY {
			st.drop(w)
		}
		st.move(w)
		for st.y >= stoneBottom && st.y < aboveScreen {
			st.drop(w)
			st.move(w)
		}
	}
}

// drop: the stone above the top of the screen, at the player's X,
// falling (L4_DROP).
func (st *stone) drop(w World) {
	x, _ := w.Player()
	st.x, st.y, st.dir = x, st.dropY, stoneFalling
}

// move: bouncing, the stone takes its next step and 2 pixels sideways,
// and falls again once its bounce is done. Falling, it drops 2 pixels,
// or on landing starts a bounce towards the player, with a sound
// (L4_MOVE_DROP).
func (st *stone) move(w World) {
	if st.dir != stoneFalling {
		step := st.step
		st.step++
		if step != st.length {
			st.y += byte(data.FallArc[step])
			if st.dir == stoneRight {
				st.x += 2
			} else {
				st.x -= 2
			}
			return
		}
		st.dir = stoneFalling
	}
	if !w.Solid(st.x+4, st.y+6) {
		st.y += 2
		return
	}
	st.dir = stoneRight
	if x, _ := w.Player(); x < st.x {
		st.dir = stoneLeft
	}
	st.step = 0
	w.PlaySound(bounceSound)
}

func (s *stones) Draw(sp []screen.Sprite) {
	for i, st := range s.stones {
		sp[i] = screen.Sprite{Y: st.y, X: st.x, Pattern: stonePattern, Colour: stoneColour}
	}
}

func (s *stones) Touches(x, y byte) bool {
	for _, st := range s.stones {
		if Hits(stoneHitbox, x, y, screen.Sprite{Y: st.y, X: st.x}) {
			return true
		}
	}
	return false
}
