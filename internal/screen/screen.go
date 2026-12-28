// Package screen is what the game shows: the tables of the ColecoVision's
// TMS9918A video chip, as the game lays them out in the chip's 16 KB, and
// which of them are on show. It draws them as the chip does, and works out
// the chip's status flags (sprite collisions, a fifth sprite on a line),
// which the game reads back: its play depends on them, as it depends on
// the chip showing at most four sprites on a line.
//
// Adapted from coleco-reveng's internal/coleco/vdp.go.
package screen

// Width and Height are the screen's size in pixels.
const (
	Width  = 256
	Height = 192
)

// Table is 256 tiles of 8 rows: their patterns (a bit per pixel, the
// leftmost the highest), or their colours (a byte per row: foreground in
// the high nibble, background in the low one).
type Table [256 * 8]byte

// Tile is tile n's 8 rows.
func (t *Table) Tile(n int) []byte { return t[n*8 : n*8+8] }

// Names is a name table: the tile at each of the 32x24 places.
type Names [24 * 32]byte

// Sprite is an entry of the sprite attribute table. Y is one line above
// where the sprite is drawn, and Y SpriteListEnd ends the table. Colour
// bit 7 is the early clock: the sprite is drawn 32 pixels left of X.
type Sprite struct {
	Y, X, Pattern, Colour byte
}

// SpriteListEnd is the Y that ends the sprite attribute table.
const SpriteListEnd = 0xD0

// EarlyClock is the Colour bit that draws a sprite 32 pixels left.
const EarlyClock = 0x80

// Mode is a screen mode.
type Mode int

const (
	// Text is Graphics I: one set of 256 tiles, and a colour byte for
	// each group of 8 (the colour table's first 32 bytes).
	Text Mode = iota
	// Play is Graphics II: each third of the screen (8 rows of tiles) has
	// its own 256 tiles, with a colour byte for each row of each.
	Play
)

// Screen is the video chip's tables and settings.
//
// The tables are at fixed places in the chip's VRAM (see VRAM), which
// the modes share: the text screens use the first third's patterns, and
// the title's colours are the first 32 bytes of Colours[0].
type Screen struct {
	Patterns    [3]Table    // $0000: the tiles' patterns, per third
	PlayNames   Names       // $1800: the play screen's, and the title's and menu's
	Sprites     [32]Sprite  // $1B00: the sprite attribute table
	TextNames   Names       // $1C00: GET READY's, the high scores' and the ending's
	TextColours [4][64]byte // $1F00: their colours, one set per player (32 bytes used)
	Colours     [3]Table    // $2000: the tiles' colours, per third
	// SpritePatterns are the sprites' patterns ($3800), 8x8 each: a
	// 16x16 sprite is 4 of them, from a multiple of 4 (top left, bottom
	// left, top right, bottom right).
	SpritePatterns Table

	Mode Mode
	// UseTextNames shows TextNames instead of PlayNames.
	UseTextNames bool
	// ColourSet is the colours a text screen shows: TextColours[ColourSet],
	// or for -1, Colours[0]'s first 32 bytes.
	ColourSet int

	On         bool // the display is on (off, only the backdrop shows)
	Interrupts bool // the frame interrupt is on
	BigSprites bool // sprites are 16x16 (else 8x8)
	Backdrop   byte // the colour behind everything, and of colour 0

	// Pixels, when set, is drawn over the play screen's tiles: a colour
	// per pixel of the play area, 0 letting the tile beneath show. The
	// chip has nothing like it: it's for levels drawn in pixels, which
	// aren't bound by its 2 colours per row of a tile (see package
	// pixel). Only the PC shows them.
	Pixels *Bitmap
	// PixelColours, if set, is the colour each of Pixels' colours is
	// shown in.
	PixelColours *[16]byte
	// Panel, when set, is the lines below Pixels, where the status panel is,
	// drawn over its tiles in the same way.
	Panel *PanelBitmap
	// Overlay, when set, is drawn over Pixels, in its colours, and stays
	// where it is when they're shown higher (Up), as the sprites do; they
	// are over it. With OverlayBehind it shows only where Pixels is 0.
	Overlay       *Bitmap
	OverlayBehind bool
	// Dots are drawn over all that and under the sprites, however many are on
	// a line, and stay where they are as the sprites do: the Atari 800
	// Jumpman's bullets. Only the PC shows them.
	Dots []Dot
	// Up is how many lines higher than usual the tiles and Pixels are shown,
	// the sprites staying where they are: the Atari 800 Jumpman's jolt.
	// Only the PC shows it.
	Up int

	// SpritesBehind shows the sprites only where Pixels is 0.
	SpritesBehind bool

	status byte
}

// PlayHeight is the play area's height in pixels: the 22 rows of tiles
// above the status panel.
const PlayHeight = 22 * 8

// Dot is a block of a colour with its top-left corner at X, Y, partly or
// wholly off the play area if need be.
type Dot struct {
	X, Y, Width, Height int
	Colour              byte
}

// Bitmap is a colour (0-15) for each pixel of the play area.
type Bitmap [PlayHeight][Width]byte

// PanelBitmap is a colour for each pixel below the play area.
type PanelBitmap [Height - PlayHeight][Width]byte

// Status register flags.
const (
	StatusFrame     = 0x80 // set at the end of each frame
	StatusFifth     = 0x40 // a line had a fifth sprite; its number in bits 0-4
	StatusCollision = 0x20 // two sprites' pixels overlapped
)

// Reset is the BIOS's MODE_1 ($1F85): a text screen, display and
// interrupt off, 8x8 sprites, a black backdrop, and the tables the play
// screen and the title use.
func (s *Screen) Reset() {
	s.Mode = Text
	s.UseTextNames = false
	s.ColourSet = -1
	s.On, s.Interrupts, s.BigSprites = false, false, false
	s.Backdrop = 0
	s.Pixels, s.Panel, s.PixelColours, s.Up = nil, nil, nil, 0
	s.Overlay, s.OverlayBehind, s.Dots = nil, false, nil
	s.SpritesBehind = false
}

// Clear empties all the tables.
func (s *Screen) Clear() {
	s.Patterns, s.Colours = [3]Table{}, [3]Table{}
	s.PlayNames, s.TextNames = Names{}, Names{}
	s.Sprites = [32]Sprite{}
	s.TextColours = [4][64]byte{}
	s.SpritePatterns = Table{}
}

// Names is the name table on show.
func (s *Screen) Names() *Names {
	if s.UseTextNames {
		return &s.TextNames
	}
	return &s.PlayNames
}

// ReadStatus returns the status register and clears its flags, as reading
// it on the chip does.
func (s *Screen) ReadStatus() byte {
	st := s.status
	s.status &^= StatusFrame | StatusCollision | StatusFifth
	return st
}

// EndFrame is the end of the displayed frame: it sets the frame flag and
// the sprite flags for what the frame showed. It reports whether the chip
// raises its interrupt.
func (s *Screen) EndFrame() bool {
	ss := s.shownSprites()
	if s.spritesCollide(ss) {
		s.status |= StatusCollision
	}
	if _, fifth := s.spriteLines(ss); fifth >= 0 && s.status&StatusFifth == 0 {
		s.status = s.status&^0x1F | StatusFifth | byte(fifth)
	}
	s.status |= StatusFrame
	return s.Interrupts
}
