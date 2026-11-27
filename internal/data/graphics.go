package data

import "sync"

// The game's graphics: its tiles, the title's tiles and the sprites,
// drawn as pixel art, '#' for a pixel in the foreground colour and '.'
// for one in the background (or, for sprites, transparent). The video
// chip takes them as bytes, a pixel row a byte, the leftmost pixel the
// highest bit: the functions here turn them into that.

// Colour is one of the video chip's 16 colours. The game tells what the
// player touches by the colours of the tiles (FIND_CONTACT): green is
// what they can stand on, dark blue a ladder, dark red a wavy line and
// red a bomb.
type Colour byte

const (
	Transparent Colour = iota
	Black
	Green
	LightGreen
	DarkBlue
	LightBlue
	DarkRed
	Cyan
	Red
	LightRed
	DarkYellow
	LightYellow
	DarkGreen
	Magenta
	Grey
	White
)

// FirstTile is the first of the game's tiles: below it are the font's
// characters.
const FirstTile = 0x60

// Tile is one of the game's tiles ($60-$7F) on the play screen: 8 rows.
type Tile [8]TileRow

// TileRow is a row of a tile: 8 pixels, and its colours (Graphics II
// mode colours each row).
type TileRow struct {
	Pixels string
	Fg, Bg Colour
}

// Byte is the row's pixels as the video chip takes them.
func (r TileRow) Byte() byte { return pixelByte(r.Pixels) }

// ColourByte is the row's colours as the video chip takes them.
func (r TileRow) ColourByte() byte { return byte(r.Fg)<<4 | byte(r.Bg) }

// RawRow is a pixel row as bytes: its pattern and its colours.
type RawRow struct{ Pattern, Colour byte }

// tileRows are all the tiles' rows in a row, then TileOverrun.
var tileRows = sync.OnceValue(func() []RawRow {
	var rows []RawRow
	for _, t := range Tiles {
		for _, r := range t {
			rows = append(rows, RawRow{r.Byte(), r.ColourByte()})
		}
	}
	return append(rows, TileOverrun[:]...)
})

// TileRowAt is row i of the tiles taken as one run of rows: row i%8 of
// tile FirstTile+i/8. FIND_CONTACT reads rows this way, and can read up
// to 2 rows past the last tile's (TileOverrun).
func TileRowAt(i int) RawRow { return tileRows()[i] }

// TilePatterns are the tiles' patterns as the video chip takes them,
// 8 bytes a tile (TILE_SHAPES).
func TilePatterns() []byte {
	b := make([]byte, 0, len(Tiles)*8)
	for _, r := range tileRows()[:len(Tiles)*8] {
		b = append(b, r.Pattern)
	}
	return b
}

// TileColours are the tiles' colours as the video chip takes them, a
// byte a row (TILE_COLOURS).
func TileColours() []byte {
	b := make([]byte, 0, len(Tiles)*8)
	for _, r := range tileRows()[:len(Tiles)*8] {
		b = append(b, r.Colour)
	}
	return b
}

// Sprite is a 16×16 sprite pattern: 16 rows of 16 pixels.
type Sprite [16]string

// Bytes are the sprite as the video chip takes it: four 8×8 blocks,
// top left, bottom left, top right, bottom right.
func (s Sprite) Bytes() []byte {
	b := make([]byte, 0, 32)
	for _, half := range []int{0, 8} {
		for _, row := range s {
			b = append(b, pixelByte(row[half:half+8]))
		}
	}
	return b
}

// SpritePatternBytes are all of SpritePatterns as the video chip takes
// them (SPRITE_PATTERNS).
func SpritePatternBytes() []byte {
	var b []byte
	for _, s := range SpritePatterns {
		b = append(b, s.Bytes()...)
	}
	return b
}

// Pattern is an 8×8 tile pattern: 8 rows of 8 pixels.
type Pattern [8]string

// Bytes are the pattern as the video chip takes it.
func (p Pattern) Bytes() []byte {
	b := make([]byte, 8)
	for i, row := range p {
		b[i] = pixelByte(row)
	}
	return b
}

// TitleTileBytes are TitleTiles as the video chip takes them
// (TITLE_TILES).
func TitleTileBytes() []byte {
	var b []byte
	for _, p := range TitleTiles {
		b = append(b, p.Bytes()...)
	}
	return b
}

// SpriteAttr is a sprite's attributes: its position, its pattern (in 8×8
// units: a 16×16 sprite's is a multiple of 4) and its colour.
type SpriteAttr struct {
	Y, X, Pattern, Colour byte
}

// pixelByte turns 8 pixels of pixel art into a byte.
func pixelByte(pixels string) byte {
	if len(pixels) != 8 {
		panic("data: a pixel row isn't 8 pixels: " + pixels)
	}
	var b byte
	for i := range 8 {
		switch pixels[i] {
		case '#':
			b |= 0x80 >> i
		case '.':
		default:
			panic("data: a pixel isn't '#' or '.': " + pixels)
		}
	}
	return b
}
