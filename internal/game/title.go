package game

import (
	"jumpman/internal/os7"
	"jumpman/internal/rom"
	"jumpman/internal/sym"
)

// Sounds, numbered as SOUND_TABLE numbers them for PlayIt.
const (
	soundTitle1 = 19 // the title tune, in three parts
	soundTitle2 = 20
	soundTitle3 = 21
)

// Player patterns.
const patternStanding = 0x0C

// Where the player walks across the title screen from.
const (
	titleWalkX = 0x37
	titleWalkY = 0x55
)

// START: the entry point. Empties the high-score table, sets 1 player
// and speed 3 for all, then the title screen: the title tune and the
// player walking across it 4 times. Then the selection menu.
func (g *Game) start() {
	g.soundReset()
	g.bios.Rand = 0x0033
	g.IdleCount = 0x0033
	g.HighScores = emptyHighScores()
	g.PlayerInitials = [4][3]byte{}
	g.NumPlayers = 1
	g.PlayerSpeeds = [4]byte{3, 3, 3, 3}

	g.titleScreen()
	g.loadSpritePatterns()
	g.initSprites()
	g.bios.PlayIt(soundTitle1)
	g.bios.PlayIt(soundTitle2)
	g.bios.PlayIt(soundTitle3)
	g.PlayerX, g.PlayerY = titleWalkX, titleWalkY
	g.setPlayerFrame(patternStanding)
	g.spriteListReset()
	g.addPlayer()
	g.updateSprites()
	g.waitFrames(228)
	for range 4 {
		g.PlayerX, g.PlayerY = titleWalkX, titleWalkY
		g.titleWalk(68)
	}
	g.selectionMenu()
}

// TITLE_WALK: walks the player n steps right (2 pixels every 2 frames),
// still answering * and #.
func (g *Game) titleWalk(n int) {
	for range n {
		g.StepCount++
		g.walkRight(&g.PlayerX)
		g.spriteListReset()
		g.addPlayer()
		g.updateSprites()
		g.delayFrames(2)
		g.keypadCommands()
	}
}

// SOUND_RESET: starts the BIOS sound driver on SOUND_TABLE's sounds, with
// 7 sound areas.
func (g *Game) soundReset() { g.bios.SoundInit(7, sym.SoundTable) }

// TITLE_SCREEN: draws the title screen: a text screen, the title's tiles
// and its 15 strings.
func (g *Game) titleScreen() {
	g.textScreen()
	g.bios.PutVRAM(os7.PatternTable, 0x80, 0x40, rom.Bytes(sym.TitleTiles, 0x40*8))
	g.printStrings(sym.TitleStrings, 15)
}

// PRINT_STRINGS: writes n strings to the name table from the list at
// list, whose entries are: the text's address (2 bytes), its name table
// position (2) and its length (1).
func (g *Game) printStrings(list int, n int) {
	for i := range n {
		e := list + i*5
		text, pos, length := rom.Word(e), rom.Word(e+2), int(rom.Byte(e+4))
		g.bios.PutVRAM(os7.NameTable, pos, length, rom.Bytes(text, length))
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
	g.bios.FillVRAM(0, 0x4000, 0)
	g.bios.Mode1()
	g.bios.LoadASCII()
	colours := g.bios.TableAddr[os7.ColourTable]
	g.bios.FillVRAM(colours, textColourGroups, textYellow)
	g.bios.FillVRAM(colours, whiteGroups, textWhite)
	g.setBackdrop(textBackdrop)
	// 16 KB, display and interrupt on, 16x16 sprites.
	g.bios.WriteRegister(1, 0xE2)
}

// SET_BACKDROP: sets the backdrop colour (VDP register 7), keeping a copy
// in Backdrop.
func (g *Game) setBackdrop(c byte) {
	g.Backdrop = c
	g.bios.WriteRegister(7, c)
}
