package game

import (
	"jumpman/internal/data"
	"jumpman/internal/input"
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
	g.textNamesScreen(1) // in player 2's colours
	g.setBackdrop(0x0C)
	g.clearNames()
	g.displayOn()
	g.printTexts(data.TotalScoreText)
	g.drawScoreAt(11*32 + 20)
	g.Sound.Play(soundHighScores1)
	g.Sound.Play(soundHighScores2)
	g.waitFrames(280)

	g.setBackdrop(0x0D)
	g.Screen.ColourSet = 3 // player 4's
	g.clearNames()
	g.printTexts(data.HighScoresText)

	// Find the score's place: before the first entry that is unused or
	// lower. An equal score goes after.
	score := g.Players.Cur().Score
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
	g.Sound.Play(soundTableEnd1)
	g.Sound.Play(soundTableEnd2)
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
	initials := &g.Players.Cur().Initials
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
			stick, fire := g.Input[0].Decode(false)
			if fire != 0 {
				break
			}
			switch {
			case stick&input.StickUp != 0:
				initials[i]++
			case stick&input.StickDown != 0:
				initials[i]--
			default:
				continue
			}
			g.putInitial(&entry.Initials[i], pos, initials[i])
			g.idleReset()
			g.delayFrames(12)
		}
		// HIGH_SCORES.fire
		g.Sound.Play(soundKeyClick)
		g.idleReset()
		for {
			g.delay6()
			if _, fire := g.Input[0].Decode(false); fire == 0 {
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
	*c = data.InitialChars[n&0x1F]
	g.putTile(pos, *c)
}
