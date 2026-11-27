package data_test

import (
	"fmt"
	"reflect"
	"testing"

	"jumpman/internal/data"
	"jumpman/internal/data/romdata"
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
