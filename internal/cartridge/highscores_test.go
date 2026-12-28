package cartridge

import (
	"reflect"
	"strings"
	"testing"

	"jumpman/internal/data"
)

func testHighScores() *HighScores {
	h := &HighScores{}
	for i := range HighScoreLines {
		h.Scores = append(h.Scores, HighScore{Initials: "A Z", Points: 900 - i, Letter: "B"})
		h.Bonuses = append(h.Bonuses, HighScore{Initials: "___", Points: 100})
	}
	return h
}

// TestHighScores: the lists and the games' letters survive writing and reading,
// and what's wrong with them is said.
func TestHighScores(t *testing.T) {
	encode := func(h *HighScores, over GameOver, letter string) []byte {
		m := testMenu()
		m.Games[1].Letter = letter
		b, err := EncodeCartridge(&Cartridge{Title: "TOPS", Levels: Levels(data.Levels[:2]), Menu: m, GameOver: over, HighScores: h})
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	c, err := Parse(encode(testHighScores(), Melt, "R"))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(c.HighScores, testHighScores()) || c.Menu.Games[1].Letter != "R" {
		t.Fatalf("read back %+v", c.HighScores)
	}
	for _, tt := range []struct {
		change func(h *HighScores)
		over   GameOver
		letter string
		want   string
	}{
		{func(h *HighScores) {}, Scores, "R", `"high_scores": they need "game_over": "melt"`},
		{func(h *HighScores) {}, Melt, "RR", `"letter" is "RR"`},
		{func(h *HighScores) { h.Scores = h.Scores[1:] }, Melt, "R", `"scores": a list has 9 lines, this one 8`},
		{func(h *HighScores) { h.Bonuses[2].Initials = "a z" }, Melt, "R", `"bonuses": line 3: "initials" is "a z"`},
		{func(h *HighScores) { h.Scores[0].Points = 1000000 }, Melt, "R", `line 1: "points" is 1000000`},
		{func(h *HighScores) { h.Scores[4].Points = 899 }, Melt, "R", `line 5: 899 is more than the line before`},
		{func(h *HighScores) { h.Scores[4].Letter = "b" }, Melt, "R", `line 5: "letter" is "b"`},
	} {
		h := testHighScores()
		tt.change(h)
		if _, err := Parse(encode(h, tt.over, tt.letter)); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("error %v, want %q in it", err, tt.want)
		}
	}
}
