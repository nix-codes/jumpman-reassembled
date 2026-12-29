package game

import (
	"strconv"

	"jumpman/internal/cartridge"
	"jumpman/internal/screen"
	"jumpman/internal/soundset"
)

// The Atari 800 Jumpman's game over (cartridge.Melt; GameOver $5FF4): the
// screen melts away with noise, then the final score and the total bonus show
// for as long as their tune, and the menu comes by itself. None of this is in
// the original.
const (
	meltPause   = 2  // frames from the end of the death tune
	meltColumns = 40 // of 6 pixels: a byte of the Atari's screen, 4 of its pixels
	meltWidth   = 6
	meltLeft    = 8 // the Atari's screen's left edge on ours
	meltRows    = screen.PlayHeight / 2
	meltShake   = 7 // most lines higher the screen is shown (GameDisplayList)
	meltAfter   = 3 // frames from the melt's end to the scores

	finalFrames = 321 // the scores' time, measured in Jumpman: their tune with the rests at its end
	finalWords  = 13  // $5A
	finalScoreY = 70  // the lines' tops; they're 16 pixels high
	finalBonusY = 102
	finalEnd    = 19 // the column the numbers end before
)

// meltFrame is the frame the melt's step n comes on, as measured in Jumpman:
// each takes its program 4.2 frames.
func meltFrame(n int) int { return (21*n + 3) / 5 }

// Over is what follows a player's last life or a won game, for what shows the
// game: one of these.
type Over struct {
	Melt  *Melt
	Final *FinalScores
	Tops  *TopScores
}

// Melt is the screen melting: how many lines each column has gone down, and how
// wide the columns are and where the first starts, in pixels.
type Melt struct {
	Down        [meltColumns]int
	Left, Width int
}

// FinalScores are a player's, and the colour the numbers have now.
type FinalScores struct {
	Score, Bonus int
	Colour       byte
}

// Over is what follows a game while it shows, else nil. The high scores that
// show in a scene are the same.
func (g *Game) Over() *Over { return g.over }

// meltedOver is a player's game over.
func (g *Game) meltedOver() {
	defer func() { g.over = nil }()
	g.waitFrames(meltPause)
	g.soundReset()
	g.meltScreen()
	g.finalScores()
	g.meltScores(false)
}

// meltScores is what follows a player's last screen, a game over's or a won
// game's: the high scores (tops.go), then it's the next player's turn, or the
// menu if nobody is left.
func (g *Game) meltScores(won bool) {
	if g.Tops != nil {
		g.topScores(won)
	}
	for _, p := range g.Players.All[:g.Players.Count] {
		if p.Lives != 0 {
			return // NEXT_PLAYER
		}
	}
	g.still = 0    // EnterMenu $23EB
	g.jump(g.hash) // SELECTION_MENU
}

// meltScreen melts the play area away (GameOverMelt $6000), the whole screen
// shaking. The status panel stays.
func (g *Game) meltScreen() {
	g.spriteListReset()
	g.updateSprites()
	pix := g.meltPicture()
	melt := &Melt{Left: meltLeft, Width: meltWidth}
	g.over = &Over{Melt: melt}
	backdrop := g.Screen.Backdrop & 0x0F
	for frame, step := 0, 0; ; frame++ {
		if frame == meltFrame(step) {
			c := int(g.meltColumn())
			over := meltStep(pix, c, backdrop)
			melt.step(c, over)
			if over {
				break
			}
			step++
		}
		g.Screen.Up = int(g.random7() & meltShake) // MeltVBI
		g.play(soundset.MeltStep)
		g.waitFrames(1)
	}
	g.Screen.Up = 0
	g.soundReset()
	g.waitFrames(meltAfter)
}

// meltPicture puts all the play area shows, but its sprites, in pixels.
func (g *Game) meltPicture() *screen.Bitmap {
	s := &g.Screen
	pix := new(screen.Bitmap)
	for y, line := range s.PlayLines() {
		for x := range screen.Width {
			l := line[x/8]
			c := l.Colour & 0x0F
			if l.Bits&(0x80>>(x%8)) != 0 {
				c = l.Colour >> 4
			}
			if s.Pixels != nil && s.Pixels[y][x] != 0 {
				c = s.Pixels[y][x]
				if s.PixelColours != nil {
					c = s.PixelColours[c]
				}
			}
			if c == 0 {
				c = s.Backdrop & 0x0F
			}
			pix[y][x] = c
		}
	}
	s.Pixels, s.PixelColours = pix, nil
	s.Overlay, s.OverlayBehind, s.Dots = nil, false, nil
	return pix
}

// meltColumn picks a column at random (MeltPickColumn).
func (g *Game) meltColumn() byte {
	for {
		if c := g.random7() & 0x3F; c < meltColumns {
			return c
		}
	}
}

// meltSteps are the columns that go down a row in a step, from the one picked.
var meltSteps = [...]int{0, meltColumns - 1, 1, 0}

// step counts what meltStep did.
func (m *Melt) step(c int, over bool) {
	for _, dc := range meltSteps {
		m.Down[(c+dc)%meltColumns] += 2
	}
	if !over {
		for i := range m.Down {
			m.Down[i] += 2
		}
	}
}

// meltStep is a step of the melt: column c goes down two rows, those beside it
// one (the first and the last are beside each other, as there). Then, if the
// rows it looks at near the bottom are empty, it's over; or else all go down one.
func meltStep(pix *screen.Bitmap, c int, backdrop byte) (over bool) {
	for _, dc := range meltSteps {
		col := (c + dc) % meltColumns
		from, to := meltLeft+col*meltWidth, meltLeft+(col+1)*meltWidth
		if col == 0 { // the edges go with the columns next to them
			from = 0
		}
		if col == meltColumns-1 {
			to = screen.Width
		}
		meltDown(pix, from, to, backdrop)
	}
	over = true
	for _, line := range pix[(meltRows-4)*2 : (meltRows-2)*2] { // the Atari's rows 85 and 86
		for _, p := range line {
			over = over && p == backdrop
		}
	}
	if !over {
		meltDown(pix, 0, screen.Width, backdrop)
	}
	return over
}

// meltDown moves the pixels from x from to to down a row.
func meltDown(pix *screen.Bitmap, from, to int, backdrop byte) {
	for y := screen.PlayHeight - 1; y >= 2; y-- {
		copy(pix[y][from:to], pix[y-2][from:to])
	}
	for y := range 2 {
		for x := from; x < to; x++ {
			pix[y][x] = backdrop
		}
	}
}

// finalScores shows the player's score and total bonus, the numbers in the
// cycling colour, while the tune plays (GameOverScreen $5300).
func (g *Game) finalScores() {
	pix := g.pixelScreen()
	p := g.Players.Cur()
	wideText(pix, 1, finalScoreY, "FINAL SCORE:", finalWords)
	wideText(pix, 1, finalBonusY, "TOTAL BONUS:", finalWords)
	score, bonus := strconv.Itoa(p.Score), strconv.Itoa(p.TotalBonus)
	g.play(soundset.HighScores)
	final := &FinalScores{Score: p.Score, Bonus: p.TotalBonus}
	g.over = &Over{Final: final}
	for frame := range finalFrames {
		hue := cycleHues[frame/cycleFrames%len(cycleHues)][0]
		final.Colour = hue
		wideText(pix, finalEnd-len(score), finalScoreY, score, hue)
		wideText(pix, finalEnd-len(bonus), finalBonusY, bonus, hue)
		g.waitFrames(1)
	}
}

const wideWidth = 12 // pixels a character: 8 of the Atari's colour clocks, 20 characters a line

// wideText draws s in Jumpman's letters, as large as there (ANTIC's mode 7),
// from column col of the line whose top is y.
func wideText(pix *screen.Bitmap, col, y int, s string, colour byte) {
	wideLine(pix[:], col, y, 2, s, colour)
}

// wideLine is wideText with each line of the letters height high: 2 is mode 7, 1
// mode 6.
func wideLine(pix [][screen.Width]byte, col, y, height int, s string, colour byte) {
	for i := range len(s) {
		for row, bits := range wideFont[s[i]] {
			for x := range wideWidth {
				if bits&(0x80>>(x*8/wideWidth)) != 0 {
					px := meltLeft + (col+i)*wideWidth + x
					for line := range height {
						pix[y+height*row+line][px] = colour
					}
				}
			}
		}
	}
}

// wideFont is what the game over and the high scores need of Jumpman's Font
// ($3E00). Its " is a chequered block, its ! a man running.
var wideFont = map[byte][8]byte{
	'!': {0x00, 0x0C, 0x19, 0x3E, 0x58, 0x1E, 0x22, 0x43},
	'"': {0xAA, 0x55, 0xAA, 0x55, 0xAA, 0x55, 0xAA, 0x55},
	'.': {0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x18, 0x18},
	'0': {0x00, 0x3C, 0x66, 0x66, 0x66, 0x66, 0x66, 0x3C},
	'1': {0x00, 0x18, 0x38, 0x18, 0x18, 0x18, 0x18, 0x7E},
	'2': {0x00, 0x3C, 0x66, 0x06, 0x0C, 0x18, 0x30, 0x7E},
	'3': {0x00, 0x3C, 0x66, 0x06, 0x1C, 0x06, 0x66, 0x3C},
	'4': {0x00, 0x0C, 0x1C, 0x3C, 0x6C, 0x7E, 0x0C, 0x0C},
	'5': {0x00, 0x7E, 0x60, 0x60, 0x7C, 0x06, 0x06, 0x7C},
	'6': {0x00, 0x3C, 0x66, 0x60, 0x7C, 0x66, 0x66, 0x3C},
	'7': {0x00, 0x7E, 0x06, 0x0C, 0x18, 0x30, 0x30, 0x30},
	'8': {0x00, 0x3C, 0x66, 0x66, 0x3C, 0x66, 0x66, 0x3C},
	'9': {0x00, 0x3C, 0x66, 0x66, 0x3E, 0x06, 0x66, 0x3C},
	':': {0x00, 0x00, 0x18, 0x18, 0x00, 0x18, 0x18, 0x00},
	'A': {0x00, 0x18, 0x3C, 0x66, 0x66, 0x7E, 0x66, 0x66},
	'B': {0x00, 0x7C, 0x66, 0x66, 0x7C, 0x66, 0x66, 0x7C},
	'C': {0x00, 0x3C, 0x66, 0x60, 0x60, 0x60, 0x66, 0x3C},
	'D': {0x00, 0x7C, 0x66, 0x66, 0x66, 0x66, 0x66, 0x7C},
	'E': {0x00, 0x7E, 0x60, 0x60, 0x78, 0x60, 0x60, 0x7E},
	'F': {0x00, 0x7E, 0x60, 0x60, 0x78, 0x60, 0x60, 0x60},
	'G': {0x00, 0x3C, 0x66, 0x60, 0x60, 0x6E, 0x66, 0x3C},
	'H': {0x00, 0x66, 0x66, 0x66, 0x7E, 0x66, 0x66, 0x66},
	'I': {0x00, 0x3C, 0x18, 0x18, 0x18, 0x18, 0x18, 0x3C},
	'J': {0x00, 0x06, 0x06, 0x06, 0x06, 0x66, 0x66, 0x3C},
	'K': {0x00, 0x66, 0x6C, 0x78, 0x70, 0x78, 0x6C, 0x66},
	'L': {0x00, 0x60, 0x60, 0x60, 0x60, 0x60, 0x60, 0x7E},
	'M': {0x00, 0x63, 0x77, 0x7F, 0x6B, 0x63, 0x63, 0x63},
	'N': {0x00, 0x66, 0x66, 0x76, 0x7E, 0x6E, 0x66, 0x66},
	'O': {0x00, 0x3C, 0x66, 0x66, 0x66, 0x66, 0x66, 0x3C},
	'P': {0x00, 0x7C, 0x66, 0x66, 0x7C, 0x60, 0x60, 0x60},
	'Q': {0x00, 0x3C, 0x66, 0x66, 0x66, 0x66, 0x6C, 0x36},
	'R': {0x00, 0x7C, 0x66, 0x66, 0x7C, 0x6C, 0x66, 0x66},
	'S': {0x00, 0x3C, 0x66, 0x60, 0x3C, 0x06, 0x66, 0x3C},
	'T': {0x00, 0x7E, 0x18, 0x18, 0x18, 0x18, 0x18, 0x18},
	'U': {0x00, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66, 0x3C},
	'V': {0x00, 0x66, 0x66, 0x66, 0x66, 0x66, 0x3C, 0x18},
	'W': {0x00, 0x63, 0x63, 0x63, 0x6B, 0x7F, 0x77, 0x63},
	'X': {0x00, 0x66, 0x66, 0x3C, 0x3C, 0x3C, 0x66, 0x66},
	'Y': {0x00, 0x66, 0x66, 0x66, 0x3C, 0x18, 0x18, 0x18},
	'Z': {0x00, 0x7E, 0x06, 0x0C, 0x18, 0x30, 0x60, 0x7E},
	'_': {0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x7E},
}

// melts is whether the cartridge has Jumpman's game over.
func (g *Game) melts() bool { return g.Cartridge.GameOver == cartridge.Melt }
