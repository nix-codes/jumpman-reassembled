// Package romdata reads the game's data out of the original cartridge,
// in package data's types. It is the one place that knows how the ROM
// lays the data out. cmd/extract uses it to write package data, and the
// tests to check that package data still matches the ROM.
package romdata

import (
	"fmt"
	"strings"

	"jumpman/internal/data"
	"jumpman/internal/rom"
	"jumpman/internal/sound"
	"jumpman/internal/sym"
)

// Texts reads n entries of a PRINT_STRINGS list at list: the text's
// address (2 bytes), its name table position (2) and its length (1).
func Texts(list, n int) []data.Text {
	texts := make([]data.Text, n)
	for i := range texts {
		e := list + i*5
		text, pos, length := rom.Word(e), rom.Word(e+2), int(rom.Byte(e+4))
		texts[i] = data.Text{Row: pos / 32, Col: pos % 32, Chars: string(rom.Bytes(text, length))}
	}
	return texts
}

// Chars reads n characters at addr.
func Chars(addr, n int) string { return string(rom.Bytes(addr, n)) }

// TextLists are the PRINT_STRINGS lists, by their names in package data.
// MENU_HELP has two entries and the menu prints four: it runs on into
// KEYS_HELP, which OUT_OF_LIVES prints too. Here they are apart.
// Play is whether the list is shown on the play screen, where characters
// $60-$7F are the game's tiles rather than the font's lower case.
var TextLists = []struct {
	Name, Label string
	Play        bool
	Texts       []data.Text
}{
	{"TitleStrings", "TITLE_STRINGS", false, Texts(sym.TitleStrings, 15)},
	{"MenuHelp", "MENU_HELP", false, Texts(sym.MenuHelp, 2)},
	{"KeysHelp", "KEYS_HELP", false, Texts(sym.KeysHelp, 2)},
	{"StatusLabels", "STATUS_LABELS", true, Texts(sym.StatusLabels, 5)},
	{"PauseText", "PAUSE_TEXT", true, Texts(sym.PauseText, 1)},
	{"TotalScoreText", "TOTAL_SCORE_TEXT", false, Texts(sym.TotalScoreText, 1)},
	{"HighScoresText", "HIGH_SCORES_TEXT", false, Texts(sym.HighScoresText, 3)},
	{"LifeBonusText", "LIFE_BONUS_TEXT", true, Texts(sym.LifeBonusText, 1)},
	{"LetterBonusText", "LETTER_BONUS_TEXT", true, Texts(sym.LetterBonusText, 1)},
	{"EndingText", "ENDING_TEXT", true, Texts(sym.EndingText, 1)},
}

// Strings are the texts the game writes without a PRINT_STRINGS entry,
// by their names in package data.
var Strings = []struct {
	Name, Label string
	Chars       string
}{
	{"PlayersText", "PLAYERS_TEXT", Chars(sym.PlayersText, 25)},
	{"SpeedText", "SPEED_TEXT", Chars(sym.SpeedText, 23)},
	{"GetReadyText", "GET_READY_TEXT", Chars(sym.GetReadyText, 21)},
	{"InitialChars", "INITIAL_CHARS", Chars(sym.InitialChars, 32)},
}

// GetReadyColours reads GET_READY_COLOURS: per player, the GET READY
// screen's colours (VDP register 7).
func GetReadyColours() [4]byte {
	return [4]byte(rom.Bytes(sym.GetReadyColours, 4))
}

// Levels reads the 12 levels' per-level tables.
func Levels() [12]data.Level {
	var levels [12]data.Level
	names := Texts(sym.LevelNameStrings, 12)
	for i := range levels {
		levels[i] = data.Level{
			Name:     names[i],
			Bonus:    bcd(rom.Byte(sym.LevelBonuses+i)) * 100,
			Backdrop: rom.Byte(sym.LevelBackdrops + i),
			StartX:   rom.Byte(sym.PlayerStarts + i*2),
			StartY:   rom.Byte(sym.PlayerStarts + i*2 + 1),
			// BULLET_COUNTS has only 10 bytes: levels 11 and 12 read
			// the first two of LEVEL_SPRITE_LIST, both 0.
			Bullets: int(rom.Byte(sym.BulletCounts + i)),
			Sprites: data.SpriteRange{
				First: rom.Byte(sym.LevelSpriteList + i*2),
				Count: rom.Byte(sym.LevelSpriteList + i*2 + 1),
			},
			Map:           levelMap(rom.Word(sym.LevelLayouts + i*2)),
			Bombs:         bombs(i),
			LadderColumns: untilFF(rom.Word(sym.LadderColumns + i*2)),
			WavyColumns:   untilFF(rom.Word(sym.WavyColumns + i*2)),
			HitSprites:    hitSprites(rom.Word(sym.LevelHazards + i*2)),
		}
	}
	return levels
}

// levelMap is the map DRAW_LAYOUT draws from layout: the common floor,
// then the level's own, on an empty map.
func levelMap(layout int) [data.MapRows]string {
	var names [24 * 32]byte
	Draw(sym.CommonLayout, names[:])
	Draw(layout, names[:])
	var m [data.MapRows]string
	for r := range m {
		row := make([]byte, 32)
		for c := range row {
			row[c] = mapChar(names[r*32+c])
		}
		m[r] = string(row)
	}
	for _, t := range names[data.MapRows*32:] {
		if t != 0 {
			panic("romdata: a layout draws below the play area")
		}
	}
	return m
}

// bombs reads level i's BOMB_LISTS entry: a count, then each bomb's name
// table position; and its BOMB_EVENTS entry, 0 for none, or the address
// of a list of a DRAW_COMMANDS list per bomb.
func bombs(i int) []data.Bomb {
	list := rom.Word(sym.BombLists + i*2)
	events := rom.Word(sym.BombEvents + i*2)
	bombs := make([]data.Bomb, rom.Byte(list))
	for b := range bombs {
		pos := rom.Word(list + 1 + b*2)
		bombs[b] = data.Bomb{Row: pos / 32, Col: pos % 32}
		if events != 0 {
			bombs[b].Event = Drawing(rom.Word(events + b*2))
		}
	}
	return bombs
}

// Drawings are the DRAW_COMMANDS lists the game draws besides the levels'
// layouts and bomb events, by their names in package data.
var Drawings = []struct {
	Name, Label string
	Drawing     data.Drawing
}{
	{"L6Wavy", "L6_WAVY", Drawing(sym.L6Wavy)},
	{"L6Dotted", "L6_DOTTED", Drawing(sym.L6Dotted)},
	{"EndingScene", "ENDING_SCENE", Drawing(sym.EndingScene)},
}

// Draw list commands (DRAW_COMMANDS): $00 and $01 are runs across and
// down: position (2 bytes), count (0 for 256) and tile. $FF ends the
// list. Any other byte is a tile, put at the position after the last one.
const (
	drawRunAcross = 0x00
	drawRunDown   = 0x01
	drawEnd       = 0xFF
)

// Drawing reads the DRAW_COMMANDS list at list as strokes. A run is a
// stroke; tiles after it are added to it if it runs across, or start a
// stroke of their own. An empty list is nil.
func Drawing(list int) data.Drawing {
	var d data.Drawing
	pos := -1
	for {
		cmd := rom.Byte(list)
		list++
		switch cmd {
		case drawEnd:
			return d
		case drawRunAcross, drawRunDown:
			pos = rom.Word(list)
			n, tile := int(rom.Byte(list+2)), rom.Byte(list+3)
			list += 4
			if n == 0 {
				n = 256
			}
			down := cmd == drawRunDown
			d = append(d, data.Stroke{Row: pos / 32, Col: pos % 32, Down: down,
				Tiles: strings.Repeat(string(mapChar(tile)), n)})
			if down {
				pos += n * 32
			} else {
				pos += n
			}
		default:
			if pos < 0 {
				panic("romdata: a draw list starts with a tile, not a run")
			}
			last := &d[len(d)-1]
			if last.Down || last.Row*32+last.Col+len(last.Tiles) != pos {
				d = append(d, data.Stroke{Row: pos / 32, Col: pos % 32})
				last = &d[len(d)-1]
			}
			last.Tiles += string(mapChar(cmd))
			pos++
		}
	}
}

// Draw draws the DRAW_COMMANDS list at list into names, a name table, as
// the original does.
func Draw(list int, names []byte) {
	pos := 0
	for {
		cmd := rom.Byte(list)
		list++
		switch cmd {
		case drawEnd:
			return
		case drawRunAcross, drawRunDown:
			pos = rom.Word(list)
			count, tile := rom.Byte(list+2), rom.Byte(list+3)
			list += 4
			step := 1
			if cmd == drawRunDown {
				step = 32
			}
			for {
				names[pos] = tile
				pos += step
				if count--; count == 0 {
					break
				}
			}
		default:
			names[pos] = cmd
			pos++
		}
	}
}

// mapChar is tile t's map character.
func mapChar(t byte) byte {
	c, ok := data.MapChar(t)
	if !ok {
		panic(fmt.Sprintf("romdata: tile $%02X has no map character", t))
	}
	return c
}

// NoLevelBackdrop reads the byte before LEVEL_BACKDROPS (see
// data.NoLevelBackdrop).
func NoLevelBackdrop() byte { return rom.Byte(sym.LevelBackdrops - 1) }

// bcd is the value of a BCD byte.
func bcd(b byte) int { return int(b>>4)*10 + int(b&0x0F) }

// Tiles reads TILE_SHAPES and TILE_COLOURS: the game's 32 tiles.
func Tiles() [32]data.Tile {
	var tiles [32]data.Tile
	for t := range tiles {
		for r := range 8 {
			c := rom.Byte(sym.TileColours + t*8 + r)
			tiles[t][r] = data.TileRow{
				Pixels: pixels(rom.Byte(sym.TileShapes + t*8 + r)),
				Fg:     data.Colour(c >> 4),
				Bg:     data.Colour(c & 0x0F),
			}
		}
	}
	return tiles
}

// TileOverrun reads the 2 rows FIND_CONTACT reads past the last tile's.
// It reads a row's pattern at TILE_SHAPES+i and its colours 256 bytes on,
// so past the tiles it reads TILE_COLOURS' first bytes as the patterns,
// and the bytes after TILE_COLOURS (SPRITE_LADDERS's code) as the colours.
func TileOverrun() [2]data.RawRow {
	var rows [2]data.RawRow
	for i := range rows {
		at := sym.TileShapes + 32*8 + i
		rows[i] = data.RawRow{Pattern: rom.Byte(at), Colour: rom.Byte(at + 0x100)}
	}
	return rows
}

// SpritePatterns reads SPRITE_PATTERNS: 64 16×16 sprites, each four 8×8
// blocks (top left, bottom left, top right, bottom right).
func SpritePatterns() [64]data.Sprite {
	var sprites [64]data.Sprite
	for s := range sprites {
		at := sym.SpritePatterns + s*32
		for r := range 16 {
			sprites[s][r] = pixels(rom.Byte(at+r)) + pixels(rom.Byte(at+16+r))
		}
	}
	return sprites
}

// TitleTiles reads TITLE_TILES: the title screen's 64 tiles.
func TitleTiles() [64]data.Pattern {
	var tiles [64]data.Pattern
	for t := range tiles {
		for r := range 8 {
			tiles[t][r] = pixels(rom.Byte(sym.TitleTiles + t*8 + r))
		}
	}
	return tiles
}

// InitialSprites reads INITIAL_SPRITES: the starting attributes of
// sprites 1-31. The table has only 30 entries: INIT_SPRITES gives sprite
// 31 the 4 bytes after it, the start of LOAD_SPRITE_PATTERNS's code.
func InitialSprites() [31]data.SpriteAttr {
	var sprites [31]data.SpriteAttr
	for i := range sprites {
		a := rom.Bytes(sym.InitialSprites+i*4, 4)
		sprites[i] = data.SpriteAttr{Y: a[0], X: a[1], Pattern: a[2], Colour: a[3]}
	}
	return sprites
}

// pixels is a byte as 8 pixels of pixel art.
func pixels(b byte) string {
	s := []byte("........")
	for i := range 8 {
		if b&(0x80>>i) != 0 {
			s[i] = '#'
		}
	}
	return string(s)
}

// untilFF reads the bytes at addr up to the $FF that ends them.
func untilFF(addr int) []byte {
	var b []byte
	for ; rom.Byte(addr) != 0xFF; addr++ {
		b = append(b, rom.Byte(addr))
	}
	return b
}

// hitSprites reads a LEVEL_HAZARDS entry: 0 for none, or the address of the
// sprite count, the first sprite's offset in SPRITE_ATTRS, and the
// hitbox.
func hitSprites(addr int) *data.HitSprites {
	if addr == 0 {
		return nil
	}
	offset := rom.Byte(addr + 1)
	if offset%4 != 0 {
		panic("romdata: a hazard's sprite offset isn't a sprite's")
	}
	return &data.HitSprites{
		Sprites: data.SpriteRange{First: offset / 4, Count: rom.Byte(addr)},
		Hitbox:  Hitbox(addr + 2),
	}
}

// Hitbox reads a hitbox at addr: below, above, right, left.
func Hitbox(addr int) data.Hitbox {
	b := rom.Bytes(addr, 4)
	return data.Hitbox{Below: b[0], Above: b[1], Right: b[2], Left: b[3]}
}

// Arc reads a list of Y steps at addr, up to the $FF that ends it.
func Arc(addr int) []int8 {
	var arc []int8
	for _, b := range untilFF(addr) {
		arc = append(arc, int8(b))
	}
	return arc
}

// Signed reads n signed bytes at addr.
func Signed(addr, n int) []int8 {
	s := make([]int8, n)
	for i, b := range rom.Bytes(addr, n) {
		s[i] = int8(b)
	}
	return s
}

// YXs reads n Y, X pairs at addr.
func YXs(addr, n int) []data.YX {
	yx := make([]data.YX, n)
	for i := range yx {
		yx[i] = data.YX{Y: rom.Byte(addr + i*2), X: rom.Byte(addr + i*2 + 1)}
	}
	return yx
}

// Gusts reads L12_GUSTS: X step, Y step for each of the four.
func Gusts() []data.Gust {
	g := make([]data.Gust, 4)
	for i := range g {
		g[i] = data.Gust{DX: rom.Byte(sym.L12Gusts + i*2), DY: rom.Byte(sym.L12Gusts + i*2 + 1)}
	}
	return g
}

// danceMoves are the routines ENDING_MOVES names, by address.
var danceMoves = map[int]data.DanceMove{
	sym.DanceJumpRight:   data.DanceJumpRight,
	sym.DanceJumpLeft:    data.DanceJumpLeft,
	sym.JumpStep:         data.DanceJumpStep,
	sym.WalkRight:        data.DanceWalkRight,
	sym.WalkLeft:         data.DanceWalkLeft,
	sym.DanceBounceRight: data.DanceBounceRight,
	sym.DanceBounceLeft:  data.DanceBounceLeft,
	sym.DanceBounceDown:  data.DanceBounceDown,
	sym.BounceStep:       data.DanceBounceStep,
	sym.DanceFaceLadder:  data.DanceFaceLadder,
	sym.DanceHold:        data.DanceHold,
}

// EndingMovesLen is how many steps ENDING_MOVES has.
const EndingMovesLen = 12

// EndingMoves reads ENDING_MOVES: per step, the routine for its first
// tick (2 bytes), its length in ticks (1), and the routine for the
// others (2).
func EndingMoves() []data.DanceStep {
	steps := make([]data.DanceStep, EndingMovesLen)
	for i := range steps {
		at := sym.EndingMoves + i*5
		first, ok1 := danceMoves[rom.Word(at)]
		then, ok2 := danceMoves[rom.Word(at+3)]
		if !ok1 || !ok2 {
			panic(fmt.Sprintf("romdata: ENDING_MOVES step %d names a routine that isn't a dance move", i))
		}
		steps[i] = data.DanceStep{First: first, Ticks: rom.Byte(at + 2), Then: then}
	}
	return steps
}

// Frames reads one of the player's 4-frame animation tables, by label.
func Frames(label string) []byte {
	addr := map[string]int{
		"WALK_RIGHT_FRAMES": sym.WalkRightFrames, "WALK_LEFT_FRAMES": sym.WalkLeftFrames,
		"CLIMB_FRAMES": sym.ClimbFrames, "TUMBLE_FRAMES": sym.TumbleFrames, "LINE_FRAMES": sym.LineFrames,
	}[label]
	return rom.Bytes(addr, 4)
}

// L4DropYs reads L4_DROP_YS, which lists the objects from the last, in
// the objects' order.
func L4DropYs() []byte {
	b := rom.Bytes(sym.L4DropYs, 4)
	return []byte{b[3], b[2], b[1], b[0]}
}

// SoundCount is how many sounds SOUND_TABLE has.
const SoundCount = 39

// Sounds reads SOUND_TABLE: per sound, the address of its notes and its
// sound area's. Sound 32 is FALL_NOTE, which the game builds in RAM: its
// notes are left out (see FallNoteTemplate).
func Sounds() []sound.Song {
	songs := make([]sound.Song, SoundCount)
	for i := range songs {
		at, area := rom.Word(sym.SoundTable+i*4), rom.Word(sym.SoundTable+i*4+2)
		if (area-sym.SoundArea1)%sound.AreaSize != 0 {
			panic("romdata: a sound's area isn't one of the sound areas")
		}
		songs[i].Area = (area - sym.SoundArea1) / sound.AreaSize
		if at != sym.FallNote {
			songs[i].Notes = Notes(at)
		}
	}
	return songs
}

// FallNoteTemplate reads FALL_NOTE_TEMPLATE, what START_FALL copies into
// FALL_NOTE.
func FallNoteTemplate() []sound.Note { return Notes(sym.FallNoteTemplate) }

// Notes reads the notes of a sound at addr, up to its end or repeat. It
// checks each note's bytes come back from it as they were.
func Notes(addr int) []sound.Note {
	var notes []sound.Note
	for {
		b := rom.Bytes(addr, min(8, rom.Base+0x4000-addr))
		n, size, ok := sound.DecodeNote(b)
		if !ok {
			panic(fmt.Sprintf("romdata: the note at $%04X has a header the driver doesn't play", addr))
		}
		if got := n.Bytes(); string(got) != string(b[:size]) {
			panic(fmt.Sprintf("romdata: the note at $%04X is % X, but reads back as % X", addr, b[:size], got))
		}
		notes = append(notes, n)
		addr += size
		if n.Kind == sound.End || n.Kind == sound.Repeat {
			return notes
		}
	}
}
