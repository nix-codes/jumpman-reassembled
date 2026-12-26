package game

import "jumpman/internal/data"

// A level's playfield is its background: what's drawn behind the
// sprites, and what the player touches there. The rest of the game asks
// it what it needs through playfield, and doesn't know how it's made.
//
//   - tileField: the original's way, a map of tiles on the 8×8 grid.
//     The original's levels, and cartridge levels with a "map".
//   - pixelField: shapes stamped at any pixel, a colour per pixel
//     (pixelfield.go), for cartridge levels with "shapes".
//
// Colour is what things mean, on any playfield: green is what the player
// stands on (and the dotted lines), dark blue ladders, dark red wavy
// lines and red bombs (contact.go).
type playfield interface {
	// build draws the level, its layout then its bombs, into the
	// playfield, as the level starts (DRAW_LAYOUT, PLACE_BOMBS). It sets
	// BombsLeft.
	build()
	// show puts the playfield on the screen. Levels that stay dark
	// (level 9) don't.
	show()
	// look sets the player's Contact from what they touch, as each frame
	// of play starts (FIND_NEAR_TILES, FIND_CONTACT). With reveal, as
	// in play, what's around them is put on the screen again
	// (REVEAL_NEAR_TILES), which only shows on a dark level.
	look(reveal bool)
	// takeBomb takes the bomb the player touches off the playfield and
	// the screen, and returns its index in the level's bombs.
	takeBomb() int
	// removeBomb takes bomb i off the playfield and the screen, as a
	// level hides some of its bombs as it starts.
	removeBomb(i int)
	// drawEvent draws bomb i's event: how taking it changes the level.
	drawEvent(i int)
	// solid reports whether the pixel at sprite position (x, y), or the
	// one to its right, is green or dark blue: what a falling object
	// lands on.
	solid(x, y byte) bool
	// ladderFoot reports whether the player, on a ladder, is at its
	// foot: climbing down stops there.
	ladderFoot() bool
	// fallEnds reports whether a falling player's fall ends where they
	// are, a life lost: they lie there dead.
	fallEnds() bool
	// bottom is the Y at which a fall ends with nothing under the player,
	// at the bottom of the play area.
	bottom() byte
	// ladderColumns and wavyColumns are the sprite X positions at which
	// the player is on a ladder's or a wavy line's column.
	ladderColumns() []byte
	wavyColumns() []byte
}

// newPlayfield is the current level's playfield, empty.
func (g *Game) newPlayfield() playfield {
	if s := g.cartLevel().Shapes; s != nil {
		return &pixelField{g: g, level: g.level(), shapes: s, atari: g.cartLevel().AtariPlayer}
	}
	return &tileField{g: g, level: g.level()}
}

// tiles is the level's tile map, for the original's own level routines,
// which only ever play on one. Any other playfield is a mistake.
func (g *Game) tiles() *tileField {
	t, ok := g.field.(*tileField)
	if !ok {
		panic("game: the level's playfield isn't a tile map")
	}
	return t
}

// levelMap is the level's tile map, nil if there's none.
func (g *Game) levelMap() *tileMap {
	if t, ok := g.field.(*tileField); ok {
		return &t.Map
	}
	return nil
}

// tileField is a playfield made of tiles: the level's map, as the
// original keeps it in VRAM (LEVEL_MAP), where the screen's drawing
// routines can draw into it, and the tiles around the player.
type tileField struct {
	g     *Game
	level *data.Level
	Map   tileMap
	Near  [6]nearTile // NEAR_TILES: the tiles around the player
}

// tileMap is the tile at each name table position, the status panel's
// rows left empty.
type tileMap [24 * 32]byte

func (t *tileField) build() {
	t.drawLayout()
	t.placeBombs()
}

// ladderFoot: as the original, standing at the bottom floor's height.
// Its ladders end there or cross a girder (a '{}' row), which the player
// doesn't stand on.
func (t *tileField) ladderFoot() bool {
	return t.g.Jumpman.Contact.has(standing) && t.g.Jumpman.Y == ladderFoot
}

// fallEnds: as the original, only at the bottom of the screen (BOTTOM_Y),
// whatever is there: its levels' floor lines ('_') are drawn so the player
// lies on them.
func (t *tileField) fallEnds() bool { return t.g.Jumpman.Y == bottomY }

func (t *tileField) bottom() byte { return bottomY }

func (t *tileField) show() { copy(t.g.Screen.PlayNames[:], t.Map[:playRows*32]) }

func (t *tileField) look(reveal bool) {
	t.findNearTiles()
	if reveal {
		t.revealNearTiles()
	}
	t.findContact()
}

// takeBomb: the bomb is in the head or body rows of the near tiles. Not
// finding it, or not finding it in the level's bombs, the original jumps
// to $0000.
func (t *tileField) takeBomb() int {
	pos := -1
	for _, n := range t.Near[:4] {
		if n.Tile == bombTile {
			pos = int(n.Pos)
			break
		}
	}
	if pos < 0 {
		t.g.reset()
	}
	t.putBoth(pos, 0)
	for i, b := range t.level.Bombs {
		if b.Pos() == pos {
			return i
		}
	}
	t.g.reset()
	return -1
}

func (t *tileField) removeBomb(i int) { t.putBoth(t.level.Bombs[i].Pos(), 0) }

func (t *tileField) drawEvent(i int) { t.drawBoth(t.level.Bombs[i].Event) }

// solid: L4_LANDED's test, the map's pixels at x and x+1 of line y,
// tested the way FindContact tests the player.
func (t *tileField) solid(x, y byte) bool {
	pos, dx, dy := pixelToTile(x, y)
	tile := t.read(int(pos))
	if tile < data.FirstTile {
		return false // not one of the game's tiles
	}
	// The row's offset is a byte, as in the original, so it would wrap
	// round for tiles past the game's 32.
	row := tileRow((tile-data.FirstTile)*8 + dy)
	return testRowPixels(&row, 0xC0>>dx)&(touchDotted|touchLadder) != 0
}

func (t *tileField) ladderColumns() []byte { return t.level.LadderColumns }
func (t *tileField) wavyColumns() []byte   { return t.level.WavyColumns }

// READ_MAP_TILE: the tile at name table position pos of the map. Level
// 4's drops read it below the screen, as they fall off it (pos up to
// 1023): the original then reads the VRAM after the map, which nothing
// writes to, so those positions read 0.
func (t *tileField) read(pos int) byte {
	if pos >= len(t.Map) {
		return 0
	}
	return t.Map[pos]
}

// PUT_TILE_BOTH: puts tile at pos in both the map and the screen.
func (t *tileField) putBoth(pos int, tile byte) {
	t.Map[pos] = tile
	t.g.putTile(pos, tile)
}

// DRAW_COMMANDS_BOTH: draws d into both the map and the screen: how bomb
// events change the level.
func (t *tileField) drawBoth(d data.Drawing) {
	drawStrokes(d, func(pos int, tile byte) { t.Map[pos] = tile })
	t.g.drawCommands(d)
}

// DRAW_LAYOUT: draws the level's map (the floor under every level, then
// the level's own layout) into the empty map.
func (t *tileField) drawLayout() {
	for r, row := range t.level.Map {
		for c := range len(row) {
			t.Map[r*32+c] = data.MapTile(row[c])
		}
	}
}

// PLACE_BOMBS: puts the level's bombs on the map and sets BombsLeft.
func (t *tileField) placeBombs() {
	t.g.BombsLeft = byte(len(t.level.Bombs))
	for _, b := range t.level.Bombs {
		t.Map[b.Pos()] = bombTile
	}
}
