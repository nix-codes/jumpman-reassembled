package data_test

import (
	"fmt"
	"reflect"
	"testing"

	"jumpman/internal/data"
	"jumpman/internal/data/romdata"
	"jumpman/internal/rom"
	"jumpman/internal/sym"
)

// TestMatchesROM checks package data against the original cartridge,
// read through package romdata.
func TestMatchesROM(t *testing.T) {
	texts := map[string][]data.Text{
		"TitleStrings":    data.TitleStrings,
		"MenuHelp":        data.MenuHelp,
		"KeysHelp":        data.KeysHelp,
		"StatusLabels":    data.StatusLabels,
		"PauseText":       data.PauseText,
		"TotalScoreText":  data.TotalScoreText,
		"HighScoresText":  data.HighScoresText,
		"LifeBonusText":   data.LifeBonusText,
		"LetterBonusText": data.LetterBonusText,
		"EndingText":      data.EndingText,
	}
	for _, l := range romdata.TextLists {
		check(t, l.Name, texts[l.Name], l.Texts)
		delete(texts, l.Name)
	}
	for name := range texts {
		t.Errorf("%s isn't checked against the ROM", name)
	}

	strings := map[string]string{
		"PlayersText":  data.PlayersText,
		"SpeedText":    data.SpeedText,
		"GetReadyText": data.GetReadyText,
		"InitialChars": data.InitialChars,
	}
	for _, s := range romdata.Strings {
		check(t, s.Name, strings[s.Name], s.Chars)
		delete(strings, s.Name)
	}
	for name := range strings {
		t.Errorf("%s isn't checked against the ROM", name)
	}

	check(t, "NoLevelBackdrop", byte(data.NoLevelBackdrop), romdata.NoLevelBackdrop())
	check(t, "GetReadyColours", data.GetReadyColours, romdata.GetReadyColours())
	check(t, "Tiles", data.Tiles, romdata.Tiles())
	check(t, "TileOverrun", data.TileOverrun, romdata.TileOverrun())
	check(t, "SpritePatterns", data.SpritePatterns, romdata.SpritePatterns())
	check(t, "TitleTiles", data.TitleTiles, romdata.TitleTiles())
	check(t, "InitialSprites", data.InitialSprites, romdata.InitialSprites())

	// The graphics as the video chip takes them.
	check(t, "TilePatterns()", data.TilePatterns(), rom.Bytes(sym.TileShapes, 32*8))
	check(t, "TileColours()", data.TileColours(), rom.Bytes(sym.TileColours, 32*8))
	check(t, "SpritePatternBytes()", data.SpritePatternBytes(), rom.Bytes(sym.SpritePatterns, 64*32))
	check(t, "TitleTileBytes()", data.TitleTileBytes(), rom.Bytes(sym.TitleTiles, 64*8))
	for i := range 32*8 + 2 {
		want := data.RawRow{Pattern: rom.Byte(sym.TileShapes + i), Colour: rom.Byte(sym.TileShapes + 0x100 + i)}
		check(t, fmt.Sprintf("TileRowAt(%d)", i), data.TileRowAt(i), want)
	}

	drawings := map[string]data.Drawing{
		"L6Wavy":      data.L6Wavy,
		"L6Dotted":    data.L6Dotted,
		"EndingScene": data.EndingScene,
	}
	for _, d := range romdata.Drawings {
		check(t, d.Name, drawings[d.Name], d.Drawing)
		delete(drawings, d.Name)
	}
	for name := range drawings {
		t.Errorf("%s isn't checked against the ROM", name)
	}

	levels := romdata.Levels()
	for i := range levels {
		check(t, fmt.Sprintf("Levels[%d]", i), data.Levels[i], levels[i])
	}
}

func check(t *testing.T, name string, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s is\n%#v\nthe ROM has\n%#v", name, got, want)
	}
}
