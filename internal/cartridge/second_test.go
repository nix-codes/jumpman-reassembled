package cartridge

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// secondTest is a file with only the faithful cartridge's level 30, changed.
func secondTest(t *testing.T, change func(level, second map[string]any)) []byte {
	t.Helper()
	b, err := included.ReadFile("cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	var file map[string]any
	if err := json.Unmarshal(b, &file); err != nil {
		t.Fatal(err)
	}
	level := file["levels"].([]any)[29].(map[string]any)
	change(level, level["second_screen"].(map[string]any))
	file["levels"] = []any{level}
	delete(file, "menu") // its games are of all 30 levels
	if b, err = json.Marshal(file); err != nil {
		t.Fatal(err)
	}
	return b
}

// TestSecondScreen: a level's second screen has its own bombs, points and
// bullets, and survives writing and reading.
func TestSecondScreen(t *testing.T) {
	c, err := Parse(secondTest(t, func(_, _ map[string]any) {}))
	if err != nil {
		t.Fatal(err)
	}
	l := c.Levels[0]
	if l.Second == nil {
		t.Fatal("no second screen")
	}
	if s := l.Second; len(l.Bombs) != 12 || len(s.Bombs) != 8 || l.Bullets != 2 || s.Bullets != 4 || s.BombPoints != 500 || l.BombPoints != 0 || s.Second != nil {
		t.Errorf("%d and %d bombs, %d and %d bullets, %d and %d points", len(l.Bombs), len(s.Bombs), l.Bullets, s.Bullets, l.BombPoints, s.BombPoints)
	}
	b, err := Encode(c.Title, c.Levels)
	if err != nil {
		t.Fatal(err)
	}
	back, err := Parse(b)
	if err != nil {
		t.Fatal(err)
	}
	if b2, _ := Encode(back.Title, back.Levels); !reflect.DeepEqual(back.Levels[0].Second.Bombs, l.Second.Bombs) || string(b2) != string(b) {
		t.Error("the second screen changes as it's written and read")
	}
}

func TestSecondScreenErrors(t *testing.T) {
	type m = map[string]any
	for _, tt := range []struct {
		want   string
		change func(level, second m)
	}{
		{`opens the level's "second_screen", which is missing`, func(l, _ m) { delete(l, "second_screen") }},
		{`no hazard opens it`, func(l, _ m) { delete(l, "hazards") }},
		{`takes "atari_player", on both screens`, func(_, s m) { delete(s, "atari_player") }},
		{`"second_screen": `, func(_, s m) { s["bullets"] = 5 }},
		{`"bomb_points" is 10000`, func(_, s m) { s["bomb_points"] = 10000 }},
		{`"second_screen" has 8 bombs, but 9 can be left`, func(l, _ m) { l["hazards"].([]any)[0].(m)["after"] = 3 }},
		{`keys`, func(l, s m) { s["hazards"] = l["hazards"] }},
	} {
		if _, err := Parse(secondTest(t, tt.change)); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("got %v, want an error with %q", err, tt.want)
		}
	}
}
