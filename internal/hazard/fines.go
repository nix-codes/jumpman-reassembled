package hazard

import (
	"fmt"
	"slices"

	"jumpman/internal/screen"
)

// Fines are bombs that take points back as they're taken. Modelled on the
// Atari 800 Jumpman's level 30, GRAND PUZZLE III (PenaltyBomb). Only on a level
// drawn in pixels, whose bombs are named by their x, y.
//
//	{"kind": "fines", "points": 400, "bombs": [{"x": 38, "y": 4}]}
//
// points is what each takes, 1-9999, after the bomb's own points are added. As
// that game's sum has it, the points over the last 256 (144 of 400) are all
// that goes when the score's own last 256 have as many: a player with 500
// is left with 100, one with 1500 with 1356. A score below 0 is 0.
type fines struct {
	bombs  []Cell
	points int
}

func init() { Register(Kind{Name: "fines", New: newFines}) }

func newFines(settings []byte, level Level) (Hazard, error) {
	var s struct {
		Points int      `json:"points"`
		Bombs  []bombAt `json:"bombs"`
	}
	if err := Decode(settings, &s); err != nil {
		return nil, err
	}
	if level.Pixels == nil {
		return nil, fmt.Errorf("fines are named by their pixels, on a level drawn in pixels: this one is a map")
	}
	if s.Points < 1 || s.Points > maxPoints {
		return nil, fmt.Errorf(`"points" is %d: it should be 1-%d`, s.Points, maxPoints)
	}
	if len(s.Bombs) == 0 {
		return nil, fmt.Errorf(`"bombs" is empty: no bomb takes points`)
	}
	h := &fines{points: s.Points}
	var err error
	h.bombs, err = pixelBombs(level, s.Bombs)
	return h, err
}

// BombTaken takes the points (the subtraction's low byte, and only if that
// borrows the next).
func (h *fines) BombTaken(w World, row, col int) {
	if !slices.Contains(h.bombs, Cell{Row: row, Col: col}) {
		return
	}
	take := h.points
	if low := take & 0xFF; w.Score()&0xFF >= low {
		take = low
	}
	w.TakeScore(take)
}

func (h *fines) Sprites() int           { return 0 }
func (h *fines) Start(World)            {}
func (h *fines) Tick(World)             {}
func (h *fines) Draw([]screen.Sprite)   {}
func (h *fines) Touches(_, _ byte) bool { return false }
