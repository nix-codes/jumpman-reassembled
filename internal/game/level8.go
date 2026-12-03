package game

import (
	"jumpman/internal/data"
)

// Level 8: each bomb taken adds its letter (L8_LETTERS, "EPYX JUMPMAN")
// to a panel in the middle of the screen, from the bottom up. At the end
// of the level each letter in its place, reading the panel downwards,
// is worth 250 points: so the bombs pay best taken in reverse order.

const (
	l8PanelBottom = 17*32 + 15 // the panel's first position
	l8PanelTop    = 6*32 + 16  // its top letter
	l8Letters     = 12
	l8Bullet      = 0x75 // the tile before each letter
	l8Tick        = 0x62 // the mark by each letter that scores
	l8LetterPrize = 250
)

// l8State is level 8's SPECIAL_STATE: bytes 0-1 are the panel's next
// free position (a word).
type l8State struct{ panelPos uint16 }

func (s *l8State) pack(b *[specialSize]byte) { b[0], b[1] = byte(s.panelPos), byte(s.panelPos>>8) }
func (s *l8State) unpack(b *[specialSize]byte) {
	s.panelPos = uint16(b[0]) | uint16(b[1])<<8
}

func (g *Game) l8() *l8State { return specialState[l8State](g) }

// L8_INIT: the panel starts at the bottom.
func l8Init(g *Game) { g.l8().panelPos = l8PanelBottom }

// L8_ADD_LETTER: on each bomb taken: tile $75 and the bomb's letter at
// the panel position, which moves a row up.
func l8AddLetter(g *Game, bomb byte) { g.addLetter(&g.l8().panelPos, data.L8Letters[bomb]) }

// L8_ADD_LETTER, for level 8 and other cartridges' spelling levels: tile
// $75 and letter at *panelPos, which moves a row up.
func (g *Game) addLetter(panelPos *uint16, letter byte) {
	pos := int(*panelPos)
	g.tiles().putBoth(pos, l8Bullet)
	g.tiles().putBoth(pos+1, letter)
	*panelPos -= 32
}

// L8_LETTER_BONUS: at the end of level 8, before the life bonus: shows
// EACH LETTER=250, then reads the panel from the top, and for each
// letter in its place in EPYX JUMPMAN marks it while it adds 250 points.
func (g *Game) l8LetterBonus() { g.letterBonus(data.L8Letters, l8PanelTop) }

// L8_LETTER_BONUS, for level 8 and other cartridges' spelling levels:
// the panel read from its top letter, at top, against word.
func (g *Game) letterBonus(word string, top int) {
	g.clearBonus()
	g.printTexts(data.LetterBonusText)
	g.delay30()
	for i := range len(word) {
		names, pos := &g.Screen.PlayNames, top+i*32
		if names[pos] != word[i] {
			continue
		}
		names[pos+1] = l8Tick
		g.lifeBonusStep(l8LetterPrize)
		names[pos+1] = 0
	}
}
