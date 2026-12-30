package game

import (
	"slices"

	"jumpman/internal/cartridge"
)

// JuniorLevel is what's on a level of Jumpman Junior's kind that its modern
// look and sound treat in a way of its own, for what shows the game. On the
// original it goes by the level's number, as its routines do; on a cartridge by the
// level's hazards and settings.
type JuniorLevel struct {
	Stones      []int // the hellstones' places in SpriteAttrs
	Chaser      int   // the hatchlings' chaser's, or -1
	Bullets     bool  // there are any
	Weave       bool  // and they weave
	Birds, Wind bool
	Dark        bool
	Bombs       int // those on its map as it starts, the hidden ones left out
}

// juniorHazards are the kinds of hazard modelled on Jumpman Junior's.
var juniorHazards = []string{"bars", "birds", "fires", "hatchlings", "lifts", "stones", "teleporter", "wind"}

// Junior is what's on the level that's played, or nil if there's none, if its
// cartridge doesn't have Junior's modern look, or if the level has what that isn't
// made for, which wouldn't be seen: other hazards, or a playfield in pixels.
func (g *Game) Junior() *JuniorLevel {
	if !g.Cartridge.ModernJunior() || g.Level < 1 || g.Level > g.lastLevel() {
		return nil
	}
	l := g.cartLevel()
	j := &JuniorLevel{Chaser: -1, Bullets: l.Bullets != 0, Weave: l.Weave, Dark: l.Dark, Bombs: len(l.Bombs) - l.HiddenBombs}
	if g.Cartridge.Original {
		switch g.Level {
		case 4:
			for i := range l4Drops {
				j.Stones = append(j.Stones, l4FirstSprite+i)
			}
		case 7:
			j.Weave = true
		case 9:
			j.Dark, j.Bombs = true, len(l.Bombs)-l9Removed
		case 11:
			j.Chaser = l11ChaserSprite
		case 12:
			j.Birds, j.Wind = true, true
		}
		return j
	}
	if l.Shapes != nil {
		return nil
	}
	slot := cartridge.FirstHazardSprite
	for _, c := range l.Hazards {
		if !slices.Contains(juniorHazards, c.Kind) {
			return nil
		}
		h, err := c.New(l.HazardLevel())
		if err != nil {
			return nil // it was checked as the cartridge was read
		}
		n := h.Sprites()
		switch c.Kind {
		case "stones":
			for i := range n {
				j.Stones = append(j.Stones, slot+i)
			}
		case "hatchlings":
			j.Chaser = slot + 1 // after the hatch
		case "birds":
			j.Birds = true
		case "wind":
			j.Wind = true
		}
		slot += n
	}
	return j
}
