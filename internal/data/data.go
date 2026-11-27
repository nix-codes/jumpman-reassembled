// Package data is the game's data: its text, levels, graphics and sounds,
// as Go values. It was read out of the original cartridge once (by
// cmd/extract, through package romdata), and the tests check it still
// matches, so the game itself doesn't need the ROM.
//
// Each value's comment names the table of the original it comes from.
package data

// Text is a line of text at a place on the screen: an entry of one of the
// original's PRINT_STRINGS lists. Its characters are tile numbers: the
// font's are ASCII, and a few lines include the game's own tiles (such as
// $75, the block before each level's name).
type Text struct {
	Row, Col int
	Chars    string
}

// Pos is the text's name table position.
func (t Text) Pos() int { return t.Row*32 + t.Col }

// Level is one of the 12 levels: the data of the original's per-level
// tables.
type Level struct {
	Name     Text // LEVEL_NAME_STRINGS: shown below the level as it opens
	Bonus    int  // LEVEL_BONUSES: the starting bonus, in points
	Backdrop byte // LEVEL_BACKDROPS: the backdrop colour

	// StartX, StartY are where the player appears (PLAYER_STARTS), as a
	// sprite position.
	StartX, StartY byte

	Bullets int // BULLET_COUNTS: how many bullets fly at the player

	// Sprites are the level's own sprites, which the display list shows
	// each frame (LEVEL_SPRITE_LIST): Count sprites from First.
	Sprites SpriteRange
}

// NoLevelBackdrop is the backdrop colour LEVEL_SCREEN sets when no level
// has been played yet (LEVEL is 0, at the first PLAY_AGAIN): it reads the
// byte before LEVEL_BACKDROPS, the RET ending PUT_TILES_3. The level's own
// backdrop replaces it before the screen is shown.
const NoLevelBackdrop = 0xC9

// SpriteRange is Count sprites, numbered from First.
type SpriteRange struct {
	First, Count byte
}
