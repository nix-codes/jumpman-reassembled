package game

import (
	"jumpman/internal/data"
	"jumpman/internal/os7"
)

// VRAM layout of the play screen (Graphics II) and the text screens.
const (
	screenNames = 0x1800       // the play screen's name table (SCREEN_NAMES)
	textNames   = 0x1C00       // the text screens' name table (TEXT_NAMES)
	textColours = 0x1F00       // their colour tables, one per player (TEXT_COLOURS)
	bombTile    = 0x74         // BOMB_TILE: '*' in the level maps
	playRows    = data.MapRows // rows 0-21 are the play area, 22-23 the status panel
)

// nameTable is the name table the drawing routines write to: the BIOS's
// NAME_TABLE_ADDR.
func (g *Game) nameTable() int { return g.bios.TableAddr[os7.NameTable] }

// PUT_TILE: writes tile at name table position pos.
func (g *Game) putTile(pos int, tile byte) { g.vdp.Write(g.nameTable()+pos, tile) }

// PUT_DIGIT: writes digit d at pos.
func (g *Game) putDigit(pos int, d byte) { g.putTile(pos, '0'+d) }

// tileMap is the level's map: the tile at each name table position, the
// status panel's rows left empty. The original keeps it in VRAM
// (LEVEL_MAP), where the screen's drawing routines can draw into it.
type tileMap [24 * 32]byte

// READ_MAP_TILE: the tile at name table position pos of the level map.
// Level 4's drops read it below the screen, as they fall off it (pos up
// to 1023): the original then reads the VRAM after the map, which nothing
// writes to, so those positions read 0.
func (g *Game) readMapTile(pos int) byte {
	if pos >= len(g.Map) {
		return 0
	}
	return g.Map[pos]
}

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
	g.bios.WriteRegister(7, data.GetReadyColours[g.Players.Current])
	g.bios.InitTable(os7.ColourTable, textColours+int(g.Players.Current)*0x40)
	g.clearNames()
	g.bios.WriteVRAM(textNames+11*32+6, []byte(data.GetReadyText), len(data.GetReadyText))
	g.vdp.Write(textNames+11*32+14, '1'+g.Players.Current)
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
	g.Map[pos] = tile
	g.putTile(pos, tile)
}

// DRAW_COMMANDS_BOTH: draws d into both the level map and the screen:
// how bomb events change the level.
func (g *Game) drawCommandsBoth(d data.Drawing) {
	drawStrokes(d, func(pos int, tile byte) { g.Map[pos] = tile })
	g.drawCommands(d)
}

// DRAW_LEVEL: builds the level's map, then copies it to the screen.
// Level 9 (BLACKOUT) isn't copied: it stays dark, apart from what
// RevealNearTiles shows around the player.
func (g *Game) drawLevel() {
	g.levelScreen()
	g.clearNames()
	g.Map = new(tileMap)
	g.drawLayout()
	g.placeBombs()
	g.displayOn()
	if g.Level == 9 {
		return
	}
	g.vdp.Copy(screenNames, g.Map[:playRows*32])
}

// DRAW_LAYOUT: draws the level's map (the floor under every level, then
// the level's own layout) into the empty map.
func (g *Game) drawLayout() {
	for r, row := range g.level().Map {
		for c := range len(row) {
			g.Map[r*32+c] = data.MapTile(row[c])
		}
	}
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

// PLACE_BOMBS: puts the level's bombs on the map and sets BombsLeft.
func (g *Game) placeBombs() {
	g.BombsLeft = byte(len(g.level().Bombs))
	for _, b := range g.level().Bombs {
		g.Map[b.Pos()] = bombTile
	}
}

// level is the current level's data.
func (g *Game) level() *data.Level { return &data.Levels[g.Level-1] }
