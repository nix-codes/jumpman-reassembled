package cartridge

import (
	"reflect"
	"strings"
	"testing"

	"jumpman/internal/data"
)

func testMenu() *Menu {
	return &Menu{Title: "GAMES", Games: []MenuGame{
		{Name: "ALL", First: 1, Last: 2, Win: &Win{LifeBonus: 250, Towers: []Tower{{X: 68, Floors: 8, Lit: true}}}},
		{Name: "ANY", First: 2, Random: true},
	}}
}

// TestMenu: a menu survives writing and reading, and what's wrong with one is
// said.
func TestMenu(t *testing.T) {
	encode := func(m *Menu) []byte {
		b, err := EncodeCartridge(&Cartridge{Title: "MENU", Levels: Levels(data.Levels[:2]), Menu: m})
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	c, err := Parse(encode(testMenu()))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(c.Menu, testMenu()) {
		t.Fatalf("read back %+v", c.Menu)
	}
	for _, tt := range []struct {
		change func(m *Menu)
		want   string
	}{
		{func(m *Menu) { m.Games = nil }, "1-5 games, this one 0"},
		{func(m *Menu) { m.Games[0].First = 3 }, `"menu": game 1 (ALL): "first" is 3: the cartridge has levels 1-2`},
		{func(m *Menu) { m.Games[0].Last = 3 }, `"last" is 3: it should be 1-2`},
		{func(m *Menu) { m.Games[0].Win = nil }, `"win" is missing`},
		{func(m *Menu) { m.Games[1].Last = 2 }, `a "random" game has no end`},
		{func(m *Menu) { m.Games[0].Win.LifeBonus = 1000 }, `"life_bonus" is 1000`},
		{func(m *Menu) { m.Games[0].Win.Towers[0].X = 240 }, `tower 1: "x" is 240`},
		{func(m *Menu) { m.Games[0].Win.Towers[0].Floors = 15 }, `tower 1: "floors" is 15`},
	} {
		m := testMenu()
		tt.change(m)
		if _, err := Parse(encode(m)); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("error %v, want %q in it", err, tt.want)
		}
	}
}
