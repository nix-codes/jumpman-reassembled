package data_test

import (
	"fmt"
	"reflect"
	"slices"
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
	for slot := range data.CartridgeSprites {
		if slot%4 != 0 || slices.ContainsFunc(data.SpritePatterns[slot/4].Bytes(), func(b byte) bool { return b != 0 }) {
			t.Errorf("CartridgeSprites: slot $%02X isn't one of the original's empty ones", slot)
		}
	}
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

	frames := map[string][4]byte{
		"WALK_RIGHT_FRAMES": data.WalkRightFrames, "WALK_LEFT_FRAMES": data.WalkLeftFrames,
		"CLIMB_FRAMES": data.ClimbFrames, "TUMBLE_FRAMES": data.TumbleFrames, "LINE_FRAMES": data.LineFrames,
	}
	for label, f := range frames {
		check(t, label, f[:], romdata.Frames(label))
	}
	check(t, "JumpArc", data.JumpArc, romdata.Arc(sym.JumpArc))
	check(t, "FallArc", data.FallArc, romdata.Arc(sym.FallArc))
	check(t, "BulletHitbox", data.BulletHitbox, romdata.Hitbox(sym.BulletHitbox))
	var spots []data.YX
	for _, s := range data.L2HazardSpots {
		spots = append(spots, s[:]...)
	}
	check(t, "L2HazardSpots", spots, romdata.YXs(sym.L2HazardSpots, 32))
	check(t, "L3LadderYs", data.L3LadderYs[:], rom.Bytes(sym.L3LadderYs, 6))
	check(t, "L4DropYs", data.L4DropYs[:], romdata.L4DropYs())
	check(t, "WeaveTable", data.WeaveTable[:], romdata.Signed(sym.WeaveTable, 16))
	check(t, "L8Letters", data.L8Letters, string(rom.Bytes(sym.L8Letters, 12)))
	check(t, "L10MarkerSpots", data.L10MarkerSpots[:], romdata.YXs(sym.L10MarkerSpots, 8))
	check(t, "L12Gusts", data.L12Gusts[:], romdata.Gusts())
	check(t, "L12Flap", data.L12Flap[:], rom.Bytes(sym.L12Flap, 8))
	check(t, "EndingBirds", data.EndingBirds[:], romdata.YXs(sym.EndingBirds, 3))
	check(t, "EndingFires", data.EndingFires[:], romdata.YXs(sym.EndingFires, 2))
	check(t, "EndingMoves", data.EndingMoves, romdata.EndingMoves())

	// L9_INIT reads level 9's bomb positions at L9_BOMB_SPOTS: they are
	// its BOMB_LISTS entry, after the count.
	check(t, "L9_BOMB_SPOTS", sym.L9BombSpots, rom.Word(sym.BombLists+8*2)+1)

	check(t, "Sounds", data.Sounds[:], romdata.Sounds())
	check(t, "FallNoteTemplate", data.FallNoteTemplate, romdata.FallNoteTemplate())
	// The notes as the cartridge holds them, at each sound's address.
	for i, song := range data.Sounds {
		addr := rom.Word(sym.SoundTable + i*4)
		if i+1 == data.FallSound {
			check(t, "FallSound's address", addr, sym.FallNote)
			continue
		}
		var b []byte
		for _, n := range song.Notes {
			b = append(b, n.Bytes()...)
		}
		check(t, fmt.Sprintf("sound %d's bytes", i+1), b, rom.Bytes(addr, len(b)))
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
