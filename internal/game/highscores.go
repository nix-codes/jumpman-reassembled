package game

import (
	"jumpman/internal/os7"
	"jumpman/internal/rom"
	"jumpman/internal/sym"
)

const (
	soundHighScores1 = 13
	soundHighScores2 = 14
	soundTableEnd1   = 17
	soundTableEnd2   = 18
	cursorSprite     = 1    // the box round the letter being entered
	arrowTiles       = 0x62 // $62 $63: the arrow at the new entry
)

// emptyHighScores is the table START sets up: every entry unused.
func emptyHighScores() (t [20]highScore) {
	for i := range t {
		t[i] = highScore{Initials: [3]byte{0xFF, 0xFF, 0xFF}, Score: -1}
	}
	return t
}

// HIGH_SCORES: when a player is out of lives: their total score, then the
// table. If the score makes the table, it goes in, and the player enters
// 3 letters: up and down step through INITIAL_CHARS, fire enters a
// letter. Each player's letters are kept as the starting point for next
// time.
func (g *Game) highScores() {
	g.bios.Mode1()
	g.bios.InitTable(os7.NameTable, textNames)
	g.setBackdrop(0x0C)
	g.bios.InitTable(os7.ColourTable, textColours+0x40)
	g.clearNames()
	g.displayOn()
	g.printStrings(sym.TotalScoreText, 1)
	g.drawScoreAt(11*32 + 20)
	g.bios.PlayIt(soundHighScores1)
	g.bios.PlayIt(soundHighScores2)
	g.waitFrames(280)

	g.setBackdrop(0x0D)
	g.bios.InitTable(os7.ColourTable, textColours+0xC0)
	g.clearNames()
	g.printStrings(sym.HighScoresText, 3)

	// Find the score's place: before the first entry that is unused or
	// lower. An equal score goes after.
	score := g.PlayerScores[g.CurPlayer]
	place := 0
	for ; place < len(g.HighScores); place++ {
		if e := g.HighScores[place]; e.Score < 0 || e.Score < score {
			break
		}
	}
	if place < len(g.HighScores) {
		copy(g.HighScores[place+1:], g.HighScores[place:len(g.HighScores)-1])
		g.HighScores[place] = highScore{Initials: [3]byte{' ', ' ', ' '}, Score: score}
	}

	// The table, from row 2: "nn. ABC 123456", up to the first unused
	// entry.
	pos := 2*32 + 9
	for i, e := range g.HighScores {
		if e.Score < 0 {
			break
		}
		g.drawBCDA(pos, i+1)
		g.putTile(pos+2, '.')
		for j, c := range e.Initials {
			g.putTile(pos+4+j, c)
		}
		g.drawNumber(pos+8, e.Score, 6)
		pos += 32
	}

	if place < len(g.HighScores) {
		g.enterInitials(place)
	}

	// HIGH_SCORES.end
	g.delay30()
	g.bios.PlayIt(soundTableEnd1)
	g.bios.PlayIt(soundTableEnd2)
	g.waitFrames(320)
}

// HIGH_SCORES.enter_initials: the player enters the letters of the new
// entry at place.
func (g *Game) enterInitials(place int) {
	row := 2*32 + place*32
	g.putTile(row+24, arrowTiles)
	g.putTile(row+25, arrowTiles+1)
	g.spriteListReset()
	g.addSprite(cursorSprite)
	entry := &g.HighScores[place]
	initials := &g.PlayerInitials[g.CurPlayer]
	for i := range 3 {
		pos := row + 13 + i
		g.putInitial(&entry.Initials[i], pos, initials[i])
		x, y := tileToPixel(pos)
		g.SpriteAttrs[cursorSprite].Y, g.SpriteAttrs[cursorSprite].X = y-1, x-1
		g.updateSprites()
		for {
			g.delay1()
			g.keypadCommands()
			g.idleTick()
			stick, fire := g.bios.Decoder(0, false)
			if fire != 0 {
				break
			}
			switch {
			case stick&os7.StickUp != 0:
				initials[i]++
			case stick&os7.StickDown != 0:
				initials[i]--
			default:
				continue
			}
			g.putInitial(&entry.Initials[i], pos, initials[i])
			g.idleReset()
			g.delayFrames(12)
		}
		// HIGH_SCORES.fire
		g.bios.PlayIt(soundKeyClick)
		g.idleReset()
		for {
			g.delay6()
			if _, fire := g.bios.Decoder(0, false); fire == 0 {
				break
			}
		}
	}
	g.spriteListReset()
	g.updateSprites()
}

// PUT_INITIAL: the letter INITIAL_CHARS[n] (of 32), into the entry at c
// and on the screen at pos.
func (g *Game) putInitial(c *byte, pos int, n byte) {
	*c = rom.Byte(sym.InitialChars + int(n&0x1F))
	g.putTile(pos, *c)
}
