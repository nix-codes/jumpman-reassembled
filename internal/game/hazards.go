package game

import (
	"jumpman/internal/cartridge"
	"jumpman/internal/hazard"
	"jumpman/internal/screen"
)

// The hazards of a cartridge's levels (package hazard), on cartridges
// other than the original. They're made afresh each time a level starts,
// and called at the points where the original's levels have routines:
// the start, each game-speed tick, a death. Their sprites are drawn into
// slots from cartridge.FirstHazardSprite, which the level's Sprites
// range adds to the display list.

// newHazards makes the level's hazards, as it starts, and returns what
// draws their sprites.
func (g *Game) newHazards() spriteOwner {
	g.hazards = g.hazards[:0]
	g.weaveSteps = [3]byte{}
	g.touchDraw = 0
	l := &g.Cartridge.Levels[g.Level-1]
	for _, c := range l.Hazards {
		h, err := c.New(l.HazardLevel())
		if err != nil {
			panic(err) // checked when the cartridge was read
		}
		g.hazards = append(g.hazards, h)
	}
	return hazardSprites{g}
}

// startHazards: the level starts.
func (g *Game) startHazards() {
	for _, h := range g.hazards {
		h.Start(world{g})
	}
}

// hideBombs: as the level starts, its hidden_bombs bombs, picked at
// random, are taken off the map, as L9_INIT takes 8 of level 9's 16.
func (g *Game) hideBombs() {
	n := g.cartLevel().HiddenBombs
	g.hiddenUncounted = byte(n)
	bombs := g.level().Bombs
	hidden := make([]bool, len(bombs))
	mask := lowBits(byte(len(bombs)))
	for range n {
		i := g.random7() & mask
		for int(i) >= len(bombs) || hidden[i] {
			i = g.random7() & mask
		}
		hidden[i] = true
	}
	for i, h := range hidden {
		if h {
			g.putTileBoth(bombs[i].Pos(), 0)
		}
	}
}

// touchDrawing: on a level with touch_draws, a bomb touched draws the
// next of them (as L6_BOMB_TOUCHED turns level 6's centre climb wavy or
// dotted).
func (g *Game) touchDrawing() {
	ds := g.cartLevel().TouchDraws
	if len(ds) == 0 {
		return
	}
	g.drawCommandsBoth(ds[g.touchDraw])
	g.touchDraw = (g.touchDraw + 1) % len(ds)
}

// startSpell: a spelling level's panel starts at the bottom (L8_INIT).
func (g *Game) startSpell() {
	if s := g.cartLevel().Spell; s != nil {
		g.panelPos = uint16(s.Bottom())
	}
}

// spellBomb: on a spelling level, the bomb taken at pos adds its letter
// (L8_ADD_LETTER).
func (g *Game) spellBomb(pos int) {
	if s := g.cartLevel().Spell; s != nil {
		g.addLetter(&g.panelPos, s.Letters[pos])
	}
}

// tickHazards: a game-speed tick. Weaving bullets weave first, as level
// 7's do.
func (g *Game) tickHazards() {
	if !g.Cartridge.Original && g.Cartridge.Levels[g.Level-1].Weave {
		g.weave(&g.weaveSteps)
	}
	for _, h := range g.hazards {
		h.Tick(world{g})
	}
}

// restartHazards: the player starts again after a death.
func (g *Game) restartHazards() {
	for _, h := range g.hazards {
		if r, ok := h.(hazard.Restarter); ok {
			r.Restart(world{g})
		}
	}
}

// frameHazards: a frame of play.
func (g *Game) frameHazards() {
	for _, h := range g.hazards {
		if f, ok := h.(hazard.Framer); ok {
			f.Frame(world{g})
		}
	}
}

// bombTouchedHazards: the player has touched a bomb.
func (g *Game) bombTouchedHazards() {
	for _, h := range g.hazards {
		if b, ok := h.(hazard.BombToucher); ok {
			b.BombTouched(world{g})
		}
	}
}

// bombTakenHazards: the player has taken the bomb at row, col.
func (g *Game) bombTakenHazards(row, col int) {
	for _, h := range g.hazards {
		if b, ok := h.(hazard.BombTaker); ok {
			b.BombTaken(world{g}, row, col)
		}
	}
}

// hazardHits reports whether a hazard touches the player.
func (g *Game) hazardHits() bool {
	for _, h := range g.hazards {
		if h.Touches(g.Jumpman.X, g.Jumpman.Y) {
			return true
		}
	}
	return false
}

// hazardSprites draws the hazards into their slots. They keep their own
// state, so there's nothing to take from the slots.
type hazardSprites struct{ g *Game }

func (h hazardSprites) loadSprites(*[32]screen.Sprite) {}

func (h hazardSprites) drawSprites(t *[32]screen.Sprite) {
	slot := cartridge.FirstHazardSprite
	for _, hz := range h.g.hazards {
		n := hz.Sprites()
		hz.Draw(t[slot : slot+n])
		slot += n
	}
}

// world is the game as the hazards see it.
type world struct{ g *Game }

func (w world) Random() byte          { return w.g.random7() }
func (w world) QuickRandom() byte     { return w.g.Rand.Next() }
func (w world) SpritesTouching() bool { return w.g.VDPStatus&0x20 != 0 }
func (w world) Player() (x, y byte)   { return w.g.Jumpman.X, w.g.Jumpman.Y }
func (w world) PlaySound(n int)       { w.g.Sound.Play(n) }
func (w world) PlacePlayer(x, y byte) { w.g.Jumpman.X, w.g.Jumpman.Y = x, y }
func (w world) Solid(x, y byte) bool  { return w.g.solid(x, y) }
func (w world) MovePlayer(dx, dy int) {
	w.g.Jumpman.X += byte(dx)
	w.g.Jumpman.Y += byte(dy)
}
