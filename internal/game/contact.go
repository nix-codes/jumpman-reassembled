package game

import (
	"jumpman/internal/data"
)

// How the game knows what the player touches. Each frame FindNearTiles
// reads the map tiles around the player (head, body and feet rows, two
// columns each) into the tile field's Near, and FindContact overlays each tile's
// pattern on the player's outline. Where the player covers drawn pixels
// the tile's foreground colour counts, where they cover blank pixels its
// background colour: green, dark blue, dark red and red stand for dotted
// lines, ladders, wavy lines and bombs. So collisions are exact to the
// pixel, against what is drawn.

// PIXEL_TO_TILE: the name table position of the pixel at (x, y+1) (the
// sprite is drawn a line below its Y), and the pixel's offsets in that
// tile.
func pixelToTile(x, y byte) (pos uint16, dx, dy byte) {
	y++
	return uint16(y>>3)*32 + uint16(x>>3), x & 7, y & 7
}

// TILE_TO_PIXEL: the sprite position (X, Y) of the top-left corner of
// the tile at pos.
func tileToPixel(pos int) (x, y byte) {
	return byte(pos%32) * 8, byte(pos/32)*8 - 1
}

// OFF_PLAY_AREA: whether pos is below the play area (past row 21), or
// past the end of the name table's 16-bit range wrapping round.
func offPlayArea(pos uint16) bool { return pos > playRows*32-1 }

// FIND_NEAR_TILES: fills Near with the tiles around the player, from
// the level map: 3 rows (head, body, feet) of up to 2 columns. The second
// column is left out (zeroed) when the player fits in the first.
func (t *tileField) findNearTiles() {
	pos, dx, dy := pixelToTile(t.g.Jumpman.X+2, t.g.Jumpman.Y)
	t.nearTileRow(0, pos, dx, dy)
	t.nearTileRow(2, pos+32, dx, 0xFE-dy)
	t.nearTileRow(4, pos+64, dx, 8)
}

// FIND_NEAR_TILES.row: entries i and i+1, for the tile at pos and the one
// to its right.
func (t *tileField) nearTileRow(i int, pos uint16, dx, dy byte) {
	t.nearTile(i, pos, dx, dy)
	pos++
	if dx <= 2 || pos&0x1F == 0 { // fits in one column, or at the right edge
		t.Near[i+1] = nearTile{}
		return
	}
	t.nearTile(i+1, pos, 2-dx, dy)
}

// FIND_NEAR_TILES.entry: entry i, for the tile at pos with the player's
// offsets dx, dy; zeroed off the play area (CLEAR_NEAR_ENTRY).
func (t *tileField) nearTile(i int, pos uint16, dx, dy byte) {
	if offPlayArea(pos) {
		t.Near[i] = nearTile{}
		return
	}
	t.Near[i] = nearTile{Pos: pos, DX: dx, DY: dy, Tile: t.read(int(pos))}
}

// REVEAL_NEAR_TILES: copies the map tiles around the player (4 wide, 3
// high) to the screen. Only BLACKOUT (level 9) shows it: its map isn't on
// the screen otherwise. A tile off the play area doesn't move the
// position on, so the rest of that row lands one column further left.
func (t *tileField) revealNearTiles() {
	pos := t.Near[0].Pos - 1
	for range 3 {
		for range 4 {
			if !offPlayArea(pos) {
				t.g.putTile(int(pos), t.read(int(pos)))
				pos++
			}
		}
		pos += 28
	}
}

// FIND_CONTACT: rebuilds Contact from the near tiles. The head and body
// rows count in full; of the feet row only its lowest pixel row, which
// decides whether the player stands on something (a green girder or
// dotted line underfoot). The feet tiles are only tested when the body
// row ends at offset $F8.
func (t *tileField) findContact() {
	g := t.g
	g.Jumpman.Contact = 0
	var feet contact // SCRATCH
	t.contactRow(0, &feet)
	feet = 0 // the head row's lowest line doesn't count
	t.contactRow(2, &feet)
	if g.Scratch2 == 0xF8 {
		feet = 0xF8
		t.contactRow(4, &feet)
	}
	if feet&touchDotted != 0 {
		g.Jumpman.Contact |= standing
	}
}

// CONTACT_ROW: tests the two near tiles from i against the player's
// outline, a pixel row at a time. Contacts go into Contact, except the
// last row's, which go into feet.
func (tf *tileField) contactRow(i int, feet *contact) {
	g := tf.g
	for _, t := range tf.Near[i : i+2] {
		if t.Pos == 0 {
			continue
		}
		g.Scratch2 = t.DY
		if t.Tile < 0x60 {
			continue // not one of the game's tiles
		}
		// Which of the tile's pixel rows the player covers, and after how
		// many the outline changes shape (maskRows).
		row := tileRow(int(t.Tile-data.FirstTile) * 8)
		var rows, maskRows byte
		switch {
		case t.DY&0x80 != 0: // the player's top is above this tile
			rows, maskRows = -t.DY, -t.DY-1
		case t.DY == 8:
			rows, maskRows = 0, 1
		default:
			row += tileRow(t.DY)
			rows, maskRows = 8-t.DY, 9
		}
		// The player's outline across the tile: 6 pixels wide.
		var mask byte
		if t.DX&0x80 != 0 {
			mask = ^(0xFF >> -t.DX)
		} else {
			mask = 0xFC >> t.DX
		}
		for range rows {
			g.Jumpman.Contact |= g.contactPixels(&row, &mask, &maskRows)
		}
		*feet |= g.contactPixels(&row, &mask, &maskRows)
	}
}

// tileRow is a pixel row of the tiles, taken as one run of rows
// (data.TileRowAt): rows past a tile's last run on into the next tile's.
type tileRow int

// CONTACT_PIXELS: tests one pixel row (TestRowPixels), first reshaping
// the outline when maskRows runs out, and moves to the next row.
func (g *Game) contactPixels(row *tileRow, mask *byte, maskRows *byte) contact {
	if *maskRows--; *maskRows == 0 {
		*mask = g.reshapeMask(*mask)
	}
	return testRowPixels(row, *mask)
}

// RESHAPE_MASK: the outline's shape for the feet, unless falling: pushed
// out to the side it touches, or 4 pixels wide in the middle.
func (g *Game) reshapeMask(mask byte) byte {
	switch {
	case g.Jumpman.Fall.Falling:
		return mask
	case mask&0x80 != 0:
		return mask << 1
	case mask&0x01 != 0:
		return mask >> 1
	}
	return 0x3C
}

// TEST_ROW_PIXELS: the contacts of the outline mask on one pixel row:
// the foreground colour's where it covers drawn pixels, the background
// colour's (unless black) where it covers blank ones. Moves row on.
func testRowPixels(row *tileRow, mask byte) contact {
	r := data.TileRowAt(int(*row))
	pattern, colour := r.Pattern, r.Colour
	*row++
	var c contact
	if colour&0x0F != 1 && ^pattern&mask != 0 {
		c |= colourContact(colour & 0x0F)
	}
	if pattern&mask != 0 {
		c |= colourContact(colour >> 4)
	}
	return c
}

// COLOUR_TO_BIT: the contact a colour stands for.
func colourContact(colour byte) contact {
	switch colour {
	case 2: // green
		return touchDotted
	case 4: // dark blue
		return touchLadder
	case 6: // dark red
		return touchWavy
	case 8: // red
		return touchBomb
	}
	return 0
}
