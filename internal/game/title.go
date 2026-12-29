package game

import (
	"jumpman/internal/data"
	"jumpman/internal/font"
	"jumpman/internal/soundset"
)

// Player patterns.
const patternStanding = 0x0C

// Where the player walks across the title screen from.
const (
	titleWalkX = 0x37
	titleWalkY = 0x55
)

// randSeed is what START sets the random number to. (At 0 it would stay
// 0.)
const randSeed = 0x0033

// START: the entry point. Empties the high-score table, sets 1 player
// and speed 3 for all, then the title screen: the title tune and the
// player walking across it 4 times. Then the selection menu. A
// cartridge other than the original has its own title screen, or none.
func (g *Game) start() {
	g.soundReset()
	g.Rand = randSeed
	g.Clock.Idle = 0x0033
	g.HighScores = emptyHighScores()
	g.Players.setAll(func(p *Player) { p.Initials = [3]byte{} })
	g.Players.Count = 1
	g.Players.setAll(func(p *Player) { p.Speed = 3 })

	switch {
	case g.Cartridge.TitleScreen != nil:
		g.ownTitle()
	case !g.Cartridge.Original:
		g.loadSpritePatterns() // as the title does
		g.initSprites()
		g.selectionMenu()
	}
	g.titleScreen()
	g.loadSpritePatterns()
	g.initSprites()
	g.play(soundset.Title)
	g.Jumpman.X, g.Jumpman.Y = titleWalkX, titleWalkY
	g.setPlayerFrame(patternStanding)
	g.spriteListReset()
	g.addPlayer()
	g.updateSprites()
	g.waitFrames(228)
	for range 4 {
		g.Jumpman.X, g.Jumpman.Y = titleWalkX, titleWalkY
		g.titleWalk(68)
	}
	g.selectionMenu()
}

// TITLE_WALK: walks the player n steps right (2 pixels every 2 frames),
// still answering * and #.
func (g *Game) titleWalk(n int) {
	for range n {
		g.titleStep()
	}
}

// titleStep is a step of TITLE_WALK's.
func (g *Game) titleStep() {
	g.Jumpman.Steps++
	g.walkRight(&g.Jumpman.X)
	g.spriteListReset()
	g.addPlayer()
	g.updateSprites()
	g.delayFrames(2)
	g.keypadCommands()
}

// SOUND_RESET: starts the BIOS sound driver on SOUND_TABLE's sounds, with
// 7 sound areas (or as many as the sound set asks for).
func (g *Game) soundReset() { g.Sound.Init(g.SoundSet.AreaCount(), g.Sounds) }

// TITLE_SCREEN: draws the title screen: a text screen, the title's tiles
// and its 15 strings.
func (g *Game) titleScreen() {
	g.textScreen()
	copy(g.Screen.Patterns[0][0x80*8:], data.TitleTileBytes()[:0x40*8])
	g.printTexts(data.TitleStrings)
	g.page = &Page{Kind: TitlePage}
}

// PRINT_STRINGS: writes texts to the name table.
func (g *Game) printTexts(texts []data.Text) {
	for _, t := range texts {
		copy(g.names()[t.Pos():], t.Chars)
	}
}

// Text screen colours: the colour table's groups of 8 characters.
const (
	textColourGroups = 0x15 // groups the text screen sets: characters $00-$A7
	whiteGroups      = 0x10 // the first 16, characters $00-$7F, white
	textWhite        = 0xF0 // white on the backdrop
	textYellow       = 0xA0 // dark yellow on the backdrop: the title's graphics
	textBackdrop     = 0xF4 // backdrop dark blue
)

// TEXT_SCREEN: clears VRAM and sets up a text screen: Graphics I, the
// BIOS font, white text and yellow graphics on dark blue.
func (g *Game) textScreen() {
	g.clearScreen()
	g.field, g.page = nil, nil
	g.Screen.Reset()
	font.LoadASCII(&g.Screen.Patterns[0])
	colours := g.Screen.Colours[0][:] // a byte for each 8 characters
	g.fill(colours[:textColourGroups], textYellow)
	g.fill(colours[:whiteGroups], textWhite)
	g.setBackdrop(textBackdrop)
	g.displayOn()
}

// SET_BACKDROP: sets the screen's backdrop colour, keeping a copy
// in Backdrop.
func (g *Game) setBackdrop(c byte) {
	g.Backdrop = c
	g.Screen.Backdrop = c
}
