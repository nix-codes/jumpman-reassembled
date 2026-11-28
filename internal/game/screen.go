package game

import (
	"jumpman/internal/data"
	"jumpman/internal/os7"
	"jumpman/internal/rom"
	"jumpman/internal/sym"
)

// VRAM layout of the play screen (Graphics II) and the text screens.
const (
	screenNames  = sym.ScreenNames // the play screen's name table
	levelMap     = sym.LevelMap    // the level's tile map, kept in VRAM
	textNames    = sym.TextNames   // the text screens' name table
	textColours  = sym.TextColours // their colour tables, one per player
	fallNoteAddr = sym.FallNote
	bombTile     = sym.BombTile
	playRows     = 22 // rows 0-21 are the play area, 22-23 the status panel
)

// nameTable is the name table the drawing routines write to: the BIOS's
// NAME_TABLE_ADDR, which the game points at the level map or the screen.
func (g *Game) nameTable() int { return g.bios.TableAddr[os7.NameTable] }

// setNameTable points the drawing routines at another name table
// (without moving the VDP's).
func (g *Game) setNameTable(addr int) { g.bios.TableAddr[os7.NameTable] = addr }

// PUT_TILE: writes tile at name table position pos.
func (g *Game) putTile(pos int, tile byte) { g.vdp.Write(g.nameTable()+pos, tile) }

// PUT_DIGIT: writes digit d at pos.
func (g *Game) putDigit(pos int, d byte) { g.putTile(pos, '0'+d) }

// READ_MAP_TILE: the tile at name table position pos of the level map.
func (g *Game) readMapTile(pos int) byte { return g.vdp.Read(levelMap + pos) }

// LOAD_GAME_TILES: sets up the play screen's tiles for a new game: the
// font in each third of the Graphics II screen, white on dark blue, the
// game's tiles $60-$7F, and the GET READY screens' colours.
func (g *Game) loadGameTiles() {
	g.levelScreen()
	patterns := g.bios.TableAddr[os7.PatternTable]
	for third := range 3 {
		g.bios.TableAddr[os7.PatternTable] = patterns + third*0x800
		g.bios.LoadASCII()
	}
	g.bios.TableAddr[os7.PatternTable] = patterns
	colours := g.bios.TableAddr[os7.ColourTable]
	for third := range 3 {
		// Characters $20-$5F: white on dark blue.
		g.bios.FillVRAM(colours+third*0x800+0x100, 0x200, 0xF4)
	}
	g.putTiles3(os7.PatternTable, data.TilePatterns())
	g.putTiles3(os7.ColourTable, data.TileColours())
	for third := range 3 {
		g.bios.FillVRAM(colours+third*0x800, 8, 0x11) // tile 0: black
	}
	for p := range 4 {
		g.bios.FillVRAM(textColours+p*0x40, 0x40, data.GetReadyColours[p])
	}
	g.clearNames()
}

// PUT_TILES_3: writes 32 entries of table (patterns or colours) from src
// to tiles $60-$7F in each third of the screen.
func (g *Game) putTiles3(table int, src []byte) {
	for third := range 3 {
		g.bios.PutVRAM(table, data.FirstTile+third*0x100, 0x20, src)
	}
}

// CLEAR_NAMES: fills the name table with tile 0.
func (g *Game) clearNames() { g.bios.FillVRAM(g.nameTable(), 24*32, 0) }

// GET_READY: with more than one player, before each turn: PLAYER n GET
// READY ! for 3 seconds, in the player's colours. Then sets up the play
// screen again (it runs on into LEVEL_SCREEN).
func (g *Game) getReady() {
	g.bios.Mode1()
	g.bios.InitTable(os7.NameTable, textNames)
	g.bios.WriteRegister(7, data.GetReadyColours[g.CurPlayer])
	g.bios.InitTable(os7.ColourTable, textColours+int(g.CurPlayer)*0x40)
	g.clearNames()
	g.bios.WriteVRAM(textNames+11*32+6, []byte(data.GetReadyText), len(data.GetReadyText))
	g.vdp.Write(textNames+11*32+14, '1'+g.CurPlayer)
	g.displayOn()
	g.delayFrames(180)
	g.levelScreen()
}

// LEVEL_SCREEN: sets up the play screen: Graphics II, and the level's
// backdrop colour.
func (g *Game) levelScreen() {
	g.bios.Mode1()
	g.bios.WriteRegister(0, 0x02) // Graphics II
	g.bios.InitTable(os7.PatternTable, g.bios.TableAddr[os7.PatternTable])
	g.bios.InitTable(os7.ColourTable, g.bios.TableAddr[os7.ColourTable])
	if g.Level == 0 {
		g.setBackdrop(data.NoLevelBackdrop)
	} else {
		g.setBackdrop(g.level().Backdrop)
	}
}

// DISPLAY_ON: display on, frame interrupt on, 16x16 sprites.
func (g *Game) displayOn() { g.bios.WriteRegister(1, 0xE2) }

// SHOW_LEVEL_NAME: prints the level's name at the bottom of the screen.
func (g *Game) showLevelName() {
	g.printTexts([]data.Text{g.level().Name})
}

// DRAW_STATUS: draws the status panel (rows 22-23): labels, player
// number, speed, score, bonus, level and lives.
func (g *Game) drawStatus() {
	g.bios.FillVRAM(g.nameTable()+22*32, 2*32, ' ')
	g.printTexts(data.StatusLabels)
	g.drawPlayerNum()
	g.drawSpeed()
	g.drawScore()
	g.drawBonus()
	g.drawLevelNum()
	g.drawLives()
}

// PUT_TILE_BOTH: puts tile at pos in both the level map and the screen.
func (g *Game) putTileBoth(pos int, tile byte) {
	g.setNameTable(levelMap)
	g.putTile(pos, tile)
	g.setNameTable(screenNames)
	g.putTile(pos, tile)
}

// DRAW_COMMANDS_BOTH: draws d into both the level map and the screen:
// how bomb events change the level.
func (g *Game) drawCommandsBoth(d data.Drawing) {
	g.setNameTable(levelMap)
	g.drawCommands(d)
	g.setNameTable(screenNames)
	g.drawCommands(d)
}

// DRAW_LEVEL: builds the level's map in VRAM at LEVEL_MAP, then copies it
// to the screen row by row. Level 9 (BLACKOUT) isn't copied: it stays
// dark, apart from what RevealNearTiles shows around the player.
func (g *Game) drawLevel() {
	g.levelScreen()
	g.clearNames()
	g.bios.InitTable(os7.NameTable, levelMap)
	g.clearNames()
	g.drawLayout()
	g.placeBombs()
	g.bios.InitTable(os7.NameTable, screenNames)
	g.displayOn()
	if g.Level == 9 {
		return
	}
	// The original copies through NEAR_TILES, as a 32-byte buffer.
	var row [32]byte
	for r := range playRows {
		g.bios.ReadVRAM(levelMap+r*32, row[:], 32)
		g.bios.WriteVRAM(screenNames+r*32, row[:], 32)
	}
}

// DRAW_LAYOUT: draws the level's map (the floor under every level, then
// the level's own layout) into the empty name table.
func (g *Game) drawLayout() {
	for r, row := range g.level().Map {
		for c := range len(row) {
			g.putTile(r*32+c, data.MapTile(row[c]))
		}
	}
}

// DRAW_COMMANDS: draws d into the name table, a stroke at a time.
func (g *Game) drawCommands(d data.Drawing) {
	for _, s := range d {
		pos, step := s.Row*32+s.Col, 1
		if s.Down {
			step = 32
		}
		for i := range len(s.Tiles) {
			g.putTile(pos, data.MapTile(s.Tiles[i]))
			pos += step
		}
	}
}

// PLACE_BOMBS: puts the level's bombs on the map and sets BombsLeft.
func (g *Game) placeBombs() {
	g.BombsLeft = byte(len(g.level().Bombs))
	for _, b := range g.level().Bombs {
		g.putTile(b.Pos(), bombTile)
	}
}

// level is the current level's data.
func (g *Game) level() *data.Level { return &data.Levels[g.Level-1] }

// LEVEL_ENTRY: the current level's word in the table at table.
func (g *Game) levelEntry(table int) int {
	return rom.Word(table + (int(g.Level)-1)*2)
}
