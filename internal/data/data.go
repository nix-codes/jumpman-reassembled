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

	// Map is the level's layout, a row a string in MapChars: the floor
	// every level has (COMMON_LAYOUT), then the level's own
	// (LEVEL_LAYOUTS).
	Map [MapRows]string

	// Bombs are the level's bombs (BOMB_LISTS), in order: some levels'
	// routines tell them apart by it.
	Bombs []Bomb

	// LadderColumns are the player X positions at which the level's
	// ladders can be climbed (LADDER_COLUMNS), and WavyColumns those at
	// which its wavy lines carry the player down (WAVY_COLUMNS).
	LadderColumns, WavyColumns []byte

	// HitSprites are the level's sprites that kill on touch
	// (LEVEL_HAZARDS), or nil. (A cartridge's hazards, package hazard,
	// are something else: they test hits themselves.)
	HitSprites *HitSprites
}

// HitSprites are sprites that kill on touch, and the box around each in
// which the player is hit.
type HitSprites struct {
	Sprites SpriteRange
	Hitbox  Hitbox
}

// Hitbox is how far from a sprite the player is hit: by how many pixels
// less than these the player is below, above, right or left of it.
type Hitbox struct {
	Below, Above, Right, Left byte
}

// YX is a sprite position, Y first as the original's tables have it.
type YX struct{ Y, X byte }

// Gust is one of level 12's winds: how far the birds move each tick.
type Gust struct{ DX, DY byte }

// DanceStep is a step of the player's dance in the ending: a move for its
// first tick, then one for each of the others, Ticks in all.
type DanceStep struct {
	First DanceMove
	Ticks byte
	Then  DanceMove
}

// DanceMove is what the player does on a tick of the ending's dance.
type DanceMove int

const (
	DanceJumpRight   DanceMove = iota // start a jump right (DANCE_JUMP_RIGHT)
	DanceJumpLeft                     // start a jump left (DANCE_JUMP_LEFT)
	DanceJumpStep                     // a step of the jump (JUMP_STEP)
	DanceWalkRight                    // 2 pixels right (WALK_RIGHT)
	DanceWalkLeft                     // 2 pixels left (WALK_LEFT)
	DanceBounceRight                  // start a bounce right (DANCE_BOUNCE_RIGHT)
	DanceBounceLeft                   // start a bounce left (DANCE_BOUNCE_LEFT)
	DanceBounceDown                   // start a bounce straight down (DANCE_BOUNCE_DOWN)
	DanceBounceStep                   // a step of the bounce (BOUNCE_STEP)
	DanceFaceLadder                   // turn to face the ladder (DANCE_FACE_LADDER)
	DanceHold                         // hold the pose (DANCE_HOLD)
)

// NoLevelBackdrop is the backdrop colour LEVEL_SCREEN sets when no level
// has been played yet (LEVEL is 0, at the first PLAY_AGAIN): it reads the
// byte before LEVEL_BACKDROPS, the RET ending PUT_TILES_3. The level's own
// backdrop replaces it before the screen is shown.
const NoLevelBackdrop = 0xC9

// SpriteRange is Count sprites, numbered from First.
type SpriteRange struct {
	First, Count byte
}

// The level maps are drawn in characters, one a tile: a space is tile 0
// (empty), and tile $60+i is MapChars[i]. They try to look like the tiles:
//
//	J | < - %    the lives' man, the status panel's bar, arrows, the
//	             block before a level's name (not on maps)
//	# = ^ v ` o  green girders: whole, the top 6 rows, top half, bottom
//	             half, the top 2 rows, the bottom 6 rows
//	_ ,          the floor and a green line along the bottom of a tile
//	y T          a girder with a stem under it, right and in the middle
//	1-8          the pieces of sloping girders ($78-$7F)
//	[ ] { }      a ladder's left and right halves, and where it crosses
//	             a girder
//	S Z '        dark red wavy lines: the line, where it crosses a girder,
//	             and its foot
//	:            a green dotted line
//	*            a bomb
const MapChars = "J|<-=,^v`o#Z[]{}y_:S*%'T12345678"

// MapRows is how many rows a level map has: the play area. The status
// panel is below it.
const MapRows = 22

// MapTile is the tile that the map character c stands for.
func MapTile(c byte) byte {
	if c == ' ' {
		return 0
	}
	for i := range len(MapChars) {
		if MapChars[i] == c {
			return FirstTile + byte(i)
		}
	}
	panic("data: no tile for map character " + string(c))
}

// MapChar is the map character for tile t, and false if it has none.
func MapChar(t byte) (byte, bool) {
	switch {
	case t == 0:
		return ' ', true
	case t >= FirstTile && int(t-FirstTile) < len(MapChars):
		return MapChars[t-FirstTile], true
	}
	return 0, false
}

// Bomb is one of a level's bombs: where it is, and what taking it changes
// in the level (BOMB_EVENTS), if anything.
type Bomb struct {
	Row, Col int
	Event    Drawing
}

// Pos is the bomb's name table position.
func (b Bomb) Pos() int { return b.Row*32 + b.Col }

// Drawing is a change drawn over a level or a screen: strokes of tiles,
// drawn in order (the original's DRAW_COMMANDS lists).
type Drawing []Stroke

// Stroke is a line of tiles in map characters, from Row, Col across, or
// down when Down is set.
type Stroke struct {
	Row, Col int
	Down     bool
	Tiles    string
}
