package game

import (
	"jumpman/internal/cartridge"
	"jumpman/internal/data"
	"jumpman/internal/font"
	"jumpman/internal/screen"
)

const (
	bombTile = 0x74         // BOMB_TILE: '*' in the level maps
	playRows = data.MapRows // rows 0-21 are the play area, 22-23 the status panel
)

// The game draws into its Screen, as the original draws into the video
// chip's VRAM through the BIOS.

// names is the name table on show, which the drawing routines write to:
// the original's NAME_TABLE_ADDR.
func (g *Game) names() *screen.Names { return g.Screen.Names() }

// fill sets b to v: the BIOS's FILL_VRAM ($1F82), which then reads the
// video chip's status, clearing its flags.
func (g *Game) fill(b []byte, v byte) {
	for i := range b {
		b[i] = v
	}
	g.Screen.ReadStatus()
}

// clearScreen empties all of VRAM (FILL_VRAM from $0000, $4000 bytes).
func (g *Game) clearScreen() {
	g.Screen.Clear()
	g.Screen.ReadStatus()
}

// PUT_TILE: writes tile at name table position pos.
func (g *Game) putTile(pos int, tile byte) { g.names()[pos] = tile }

// PUT_DIGIT: writes digit d at pos.
func (g *Game) putDigit(pos int, d byte) { g.putTile(pos, '0'+d) }

// LOAD_GAME_TILES: sets up the play screen's tiles for a new game: the
// font in each third of the Graphics II screen, white on dark blue, the
// game's tiles $60-$7F, and the GET READY screens' colours.
func (g *Game) loadGameTiles() {
	g.levelScreen()
	s := &g.Screen
	for third := range 3 {
		font.LoadASCII(&s.Patterns[third])
	}
	for third := range 3 {
		// Characters $20-$5F: white on dark blue.
		g.fill(s.Colours[third][0x20*8:0x60*8], 0xF4)
	}
	putTiles3(&s.Patterns, data.TilePatterns())
	putTiles3(&s.Colours, data.TileColours())
	for third := range 3 {
		g.fill(s.Colours[third].Tile(0), 0x11) // tile 0: black
	}
	for p := range 4 {
		g.fill(s.TextColours[p][:], data.GetReadyColours[p])
	}
	g.clearNames()
}

// PUT_TILES_3: writes 32 tiles' patterns or colours from src to tiles
// $60-$7F in each third of the screen.
func putTiles3(tables *[3]screen.Table, src []byte) {
	for third := range tables {
		copy(tables[third][data.FirstTile*8:], src[:0x20*8])
	}
}

// CLEAR_NAMES: fills the name table with tile 0.
func (g *Game) clearNames() { g.fill(g.names()[:], 0) }

// GET_READY: with more than one player, before each turn: PLAYER n GET
// READY ! for 3 seconds, in the player's colours. Then sets up the play
// screen again (it runs on into LEVEL_SCREEN).
func (g *Game) getReady() {
	p := g.Players.Current
	g.textNamesScreen(int(p))
	g.Screen.Backdrop = data.GetReadyColours[p] // not kept in BACKDROP
	g.clearNames()
	copy(g.names()[11*32+6:], data.GetReadyText)
	g.names()[11*32+14] = '1' + p
	g.page = &Page{Kind: GetReadyPage}
	g.displayOn()
	g.delayFrames(180)
	g.levelScreen()
}

// textNamesScreen sets up a text screen on the text name table, in
// player p's colours (MODE_1, then the name and colour tables moved).
func (g *Game) textNamesScreen(p int) {
	g.Screen.Reset()
	g.Screen.UseTextNames = true
	g.page = nil
	g.Screen.ColourSet = p
}

// LEVEL_SCREEN: sets up the play screen: Graphics II, and the level's
// backdrop colour.
func (g *Game) levelScreen() {
	g.page = nil
	g.Screen.Reset()
	g.Screen.Mode = screen.Play
	if g.Level == 0 {
		g.setBackdrop(data.NoLevelBackdrop)
	} else {
		g.setBackdrop(g.level().Backdrop)
	}
}

// DISPLAY_ON: display on, frame interrupt on, 16x16 sprites.
func (g *Game) displayOn() {
	g.Screen.On, g.Screen.Interrupts, g.Screen.BigSprites = true, true, true
}

// SHOW_LEVEL_NAME: prints the level's name at the bottom of the screen.
func (g *Game) showLevelName() {
	g.printTexts([]data.Text{g.level().Name})
}

// DRAW_STATUS: draws the status panel (rows 22-23): labels, player
// number, speed, score, bonus, level and lives.
func (g *Game) drawStatus() {
	g.fill(g.names()[22*32:24*32], ' ')
	g.printTexts(data.StatusLabels)
	g.drawPlayerNum()
	g.drawSpeed()
	g.drawScore()
	g.drawBonus()
	g.drawLevelNum()
	g.drawLives()
}

// DRAW_LEVEL: builds the level's playfield, then shows it.
// Level 9 (BLACKOUT) isn't copied: it stays dark, apart from what
// RevealNearTiles shows around the player.
func (g *Game) drawLevel() {
	g.levelScreen()
	g.clearNames()
	g.field = g.newPlayfield()
	g.field.build()
	g.displayOn()
	if g.rules.dark() {
		return
	}
	g.field.show()
}

// DRAW_COMMANDS: draws d into the name table, a stroke at a time.
func (g *Game) drawCommands(d data.Drawing) { drawStrokes(d, g.putTile) }

// drawStrokes draws d with put, a tile at a time.
func drawStrokes(d data.Drawing, put func(pos int, tile byte)) {
	for _, s := range d {
		pos, step := s.Row*32+s.Col, 1
		if s.Down {
			step = 32
		}
		for i := range len(s.Tiles) {
			put(pos, data.MapTile(s.Tiles[i]))
			pos += step
		}
	}
}

// level is the current level's data.
func (g *Game) level() *data.Level { return &g.cartLevel().Level }

// cartLevel is the current level as the cartridge has it, with its
// settings (none on the original's levels): the variant the players have of
// it, if it has any, and its second screen while it's on that.
func (g *Game) cartLevel() *cartridge.Level {
	l := g.Cartridge.Levels[g.Level-1].For(int(g.variantLives))
	if g.onSecond && l.Second != nil {
		return l.Second
	}
	return l
}

// ShownLevel is the current level as the cartridge has it, for what shows the
// game: the variant of it that's played, or its second screen.
func (g *Game) ShownLevel() *cartridge.Level { return g.cartLevel() }

// lastLevel is the cartridge's last level.
func (g *Game) lastLevel() byte { return byte(len(g.Cartridge.Levels)) }
