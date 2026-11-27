// Package romdata reads the game's data out of the original cartridge,
// in package data's types. It is the one place that knows how the ROM
// lays the data out. cmd/extract uses it to write package data, and the
// tests to check that package data still matches the ROM.
package romdata

import (
	"jumpman/internal/data"
	"jumpman/internal/rom"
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
		}
	}
	return levels
}

// NoLevelBackdrop reads the byte before LEVEL_BACKDROPS (see
// data.NoLevelBackdrop).
func NoLevelBackdrop() byte { return rom.Byte(sym.LevelBackdrops - 1) }

// bcd is the value of a BCD byte.
func bcd(b byte) int { return int(b>>4)*10 + int(b&0x0F) }
