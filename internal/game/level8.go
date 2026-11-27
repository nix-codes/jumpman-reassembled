package game

import (
	"jumpman/internal/data"
	"jumpman/internal/rom"
	"jumpman/internal/sym"
)

// Level 8: each bomb taken adds its letter (L8_LETTERS, "EPYX JUMPMAN")
// to a panel in the middle of the screen, from the bottom up. At the end
// of the level each letter in its place, reading the panel downwards,
// is worth 250 points: so the bombs pay best taken in reverse order.
// SpecialState[0]-[1] is the panel's next free position (a word).

const (
	l8PanelBottom = 17*32 + 15 // the panel's first position
	l8PanelTop    = 6*32 + 16  // its top letter
	l8Letters     = 12
	l8Bullet      = 0x75 // the tile before each letter
	l8Tick        = 0x62 // the mark by each letter that scores
	l8LetterPrize = 250
)

func (g *Game) l8PanelPos() int { return int(g.SpecialState[0]) | int(g.SpecialState[1])<<8 }

func (g *Game) setL8PanelPos(pos int) {
	g.SpecialState[0], g.SpecialState[1] = byte(pos), byte(pos>>8)
}

// L8_INIT: the panel starts at the bottom.
func l8Init(g *Game) { g.setL8PanelPos(l8PanelBottom) }

// L8_ADD_LETTER: on each bomb taken: tile $75 and the bomb's letter at
// the panel position, which moves a row up.
func l8AddLetter(g *Game, bomb byte) {
	pos := g.l8PanelPos()
	g.putTileBoth(pos, l8Bullet)
	g.putTileBoth(pos+1, rom.Byte(sym.L8Letters+int(bomb)))
	g.setL8PanelPos((pos - 32) & 0xFFFF)
}

// L8_LETTER_BONUS: at the end of level 8, before the life bonus: shows
// EACH LETTER=250, then reads the panel from the top, and for each
// letter in its place in EPYX JUMPMAN marks it while it adds 250 points.
func (g *Game) l8LetterBonus() {
	g.clearBonus()
	g.printTexts(data.LetterBonusText)
	g.delay30()
	for i := range l8Letters {
		pos := screenNames + l8PanelTop + i*32
		if g.vdp.Read(pos) != rom.Byte(sym.L8Letters+i) {
			continue
		}
		g.vdp.Write(pos+1, l8Tick)
		g.lifeBonusStep(l8LetterPrize)
		g.vdp.Write(pos+1, 0)
	}
}
