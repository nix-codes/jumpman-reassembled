package cartridge

import (
	"bytes"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"jumpman/internal/data"
	"jumpman/internal/hazard"
	"jumpman/internal/scene"
	"jumpman/internal/soundset"
)

// sorted is a copy of b, sorted.
func sorted(b []byte) []byte {
	b = slices.Clone(b)
	slices.Sort(b)
	return b
}

// TestRoundTrip writes the original's 12 levels as a cartridge and reads
// it back: what a file holds comes back as it was, and the ladder and
// wavy-line columns worked out from the maps are the original's, for the
// levels whose climbing is all in their maps (all but 3 and 6).
func TestRoundTrip(t *testing.T) {
	b, err := Encode("ROUND TRIP", Levels(data.Levels[:]))
	if err != nil {
		t.Fatal(err)
	}
	c, err := Parse(b)
	if err != nil {
		t.Fatal(err)
	}
	for i, got := range c.Levels {
		want := data.Levels[i]
		if got.Name != want.Name || got.Bonus != want.Bonus || got.Backdrop != want.Backdrop ||
			got.StartX != want.StartX || got.StartY != want.StartY || got.Bullets != want.Bullets {
			t.Errorf("level %d: got %+v, want %+v", i+1, got, want)
		}
		if got.Map != want.Map {
			t.Errorf("level %d: the map differs", i+1)
		}
		key := func(b data.Bomb) int { return b.Pos() }
		gb, wb := slices.Clone(got.Bombs), slices.Clone(want.Bombs)
		slices.SortFunc(gb, func(x, y data.Bomb) int { return key(x) - key(y) })
		slices.SortFunc(wb, func(x, y data.Bomb) int { return key(x) - key(y) })
		if !reflect.DeepEqual(gb, wb) {
			t.Errorf("level %d: bombs %v, want %v", i+1, gb, wb)
		}
		// Level 3's ladders are sprites, which its routines move, and
		// level 6's routine draws its wavy lines as bombs are touched:
		// their columns aren't in the maps.
		if i+1 == 3 || i+1 == 6 {
			continue
		}
		if g, w := got.LadderColumns, sorted(want.LadderColumns); !slices.Equal(g, w) {
			t.Errorf("level %d: ladder columns %v, want %v", i+1, g, w)
		}
		if g, w := got.WavyColumns, sorted(want.WavyColumns); !slices.Equal(g, w) {
			t.Errorf("level %d: wavy columns %v, want %v", i+1, g, w)
		}
	}
}

// TestIncluded: the included cartridges read, Jumpman Junior Remade first, and the
// original isn't among them.
func TestIncluded(t *testing.T) {
	cs := Included()
	if cs[0].Title != "JUMPMAN JUNIOR" || len(cs) != 2 || Default().Title != cs[0].Title {
		t.Fatalf("got %d cartridges, the first %q", len(cs), cs[0].Title)
	}
	for _, c := range cs {
		if c.Original {
			t.Errorf("%s is marked as the original", c.Title)
		}
	}
}

// TestYears: the included cartridges have their games' years, which survive writing
// and reading; a year that can't be is an error, and so is a title too long for it.
func TestYears(t *testing.T) {
	years := map[string]int{"JUMPMAN JUNIOR": 1984, "JM LEVELS FAITHFUL": 1983}
	for _, c := range append(Included(), JumpmanJunior) {
		if c.Year == 0 || c.Year != years[c.Title] {
			t.Errorf("%s is of %d", c.Title, c.Year)
		}
		b, err := EncodeCartridge(c)
		if err != nil {
			t.Fatal(err)
		}
		if again, err := Parse(b); err != nil || again.Year != c.Year {
			t.Errorf("%s written and read: %v", c.Title, err)
		}
		for from, want := range map[string]string{`"year": 84`: `"year" is 84`, `"title": "A TITLE OF 24 CHARACTERS"`: "24 characters long: the most is 23"} {
			old := fmt.Sprintf(`"year": %d`, c.Year)
			if from[1] == 't' {
				old = fmt.Sprintf(`"title": %q`, c.Title)
			}
			if _, err := Parse(bytes.Replace(b, []byte(old), []byte(from), 1)); err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("%s with %s: %v", c.Title, from, err)
			}
		}
	}
}

// TestWideWalkOnlyFaithful: only the faithful cartridge has Jumpman's
// walk; Jumpman Junior and the others keep Jumpman Junior's.
func TestWideWalkOnlyFaithful(t *testing.T) {
	found := false
	for _, c := range append(Included(), JumpmanJunior) {
		faithful := c.Title == "JM LEVELS FAITHFUL"
		found = found || faithful
		if c.Rules.WideWalk != faithful {
			t.Errorf("%s: WideWalk is %v", c.Title, c.Rules.WideWalk)
		}
		if c.Original && c.Rules != (Rules{}) {
			t.Errorf("%s has rules: %+v", c.Title, c.Rules)
		}
	}
	if !found {
		t.Error("the faithful cartridge isn't included")
	}
}

// TestSoundSets: the faithful cartridge plays JM's sounds, the others
// JMJ's; and the events JM's set changes are events of the game or of a
// kind of hazard, so that none is misspelt.
func TestSoundSets(t *testing.T) {
	for _, c := range append(Included(), JumpmanJunior) {
		want := soundset.JMJ
		if c.Title == "JM LEVELS FAITHFUL" {
			want = soundset.JM
		}
		if c.SoundSet != want {
			t.Errorf("%s plays sound set %s, want %s", c.Title, c.SoundSet.Name, want.Name)
		}
	}
	events := map[string]bool{}
	for _, e := range soundset.Core {
		events[e.Name] = true
	}
	for _, e := range slices.Concat(soundset.Screens, soundset.Menus, soundset.Scenes, []soundset.Event{soundset.MeltStep}) {
		events[e.Name] = true
	}
	for _, kind := range hazard.Kinds() {
		for _, e := range (hazard.Config{Kind: kind}).Sounds() {
			events[e.Name] = true
		}
	}
	for name := range soundset.JM.Events {
		if !events[name] {
			t.Errorf("JM's set changes %q, which nothing plays", name)
		}
	}
}

// TestModern: the faithful cartridge asks for Jumpman's modern look and Jumpman
// Junior Remade for Junior's, the other for none; it survives
// writing and reading, and a misspelt one is an error.
func TestModern(t *testing.T) {
	for _, c := range append(Included(), JumpmanJunior) {
		want := NoModern
		if c.Title == "JM LEVELS FAITHFUL" {
			want = ModernJumpman
		}
		if c.Title == "JUMPMAN JUNIOR" && !c.Original {
			want = ModernJunior
		}
		b, err := EncodeCartridge(c)
		if err != nil {
			t.Fatal(err)
		}
		again, err := Parse(b)
		if err != nil {
			t.Fatal(err)
		}
		if c.Modern != want || again.Modern != want {
			t.Errorf("%s has the modern look %q, written and read %q, want %q", c.Title, c.Modern, again.Modern, want)
		}
	}
	_, err := Parse([]byte(strings.Replace(level1(t), `"title":`, `"modern": "jumpmen", "title":`, 1)))
	if want := `"modern" is "jumpmen"`; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("got %v, want an error with %q", err, want)
	}
}

// TestOpenings: the faithful cartridge opens its levels as the Atari
// 800 Jumpman does, the others with the walk-in; "opening" survives
// writing and reading, and a misspelt one is an error. So does "game_over".
func TestOpenings(t *testing.T) {
	for _, c := range append(Included(), JumpmanJunior) {
		want := WalkIn
		if c.Title == "JM LEVELS FAITHFUL" {
			want = Wipe
		}
		if c.Opening != want {
			t.Errorf("%s opens with %v, want %v", c.Title, c.Opening, want)
		}
		b, err := EncodeCartridge(c)
		if err != nil {
			t.Fatal(err)
		}
		again, err := Parse(b)
		if err != nil {
			t.Fatal(err)
		}
		if again.Opening != c.Opening {
			t.Errorf("%s written and read: opening %v, want %v", c.Title, again.Opening, c.Opening)
		}
		if again.GameOver != c.GameOver {
			t.Errorf("%s written and read: game over %v, want %v", c.Title, again.GameOver, c.GameOver)
		}
	}
	_, err := Parse([]byte(strings.Replace(level1(t), `"title":`, `"opening": "slide", "title":`, 1)))
	if want := `"opening" is "slide"`; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("got %v, want an error with %q", err, want)
	}
	_, err = Parse([]byte(strings.Replace(level1(t), `"title":`, `"game_over": "fade", "title":`, 1)))
	if want := `"game_over" is "fade"`; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("got %v, want an error with %q", err, want)
	}
}

// TestHazardErrors: a level's hazards are checked as the file is read.
func TestHazardErrors(t *testing.T) {
	good := level1(t)
	with := func(hazards string) error {
		_, err := Parse([]byte(strings.Replace(good, `"events": [`, `"hazards": [`+hazards+`],
      "events": [`, 1)))
		return err
	}
	if err := with(`{"kind": "birds", "count": 8}, {"kind": "wind"}`); err != nil {
		t.Fatal(err)
	}
	for hazards, want := range map[string]string{
		`{"kind": "birds"}, {"kind": "bats"}`: `level 1 (NOTHING TO IT): hazard 2: there's no hazard of kind "bats"`,
		`{"kind": "birds", "count": 12}`:      `hazard 1: birds: "count" is 12`,
		`{"kind": "birds", "count": 8}, {"kind": "birds", "count": 8}, {"kind": "birds", "count": 5}`: `the hazards show 21 sprites: the most is 20`,
	} {
		if err := with(hazards); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want an error with %q", hazards, err, want)
		}
	}
}

// level1 is a valid level's file text, for TestErrors to break.
func level1(t *testing.T) string {
	b, err := Encode("TEST", Levels(data.Levels[:1]))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestErrors: a broken file is refused with a message saying what's
// wrong.
func TestErrors(t *testing.T) {
	good := level1(t)
	if _, err := Parse([]byte(good)); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name, old, new, want string
	}{
		{"bad json", `"format": 1,`, `"format": 1`, "line 3"},
		{"unknown field", `"bonus"`, `"bonnus"`, `unknown field "bonnus"`},
		{"format", `"format": 1`, `"format": 2`, "format 1"},
		{"title screen", `"title": "TEST",`, `"title": "TEST", "title_screen": [{"wait": 5}],`, `"title_screen": step 1: the first step that draws`},
		{"ending", `"title": "TEST",`, `"title": "TEST", "ending": [],`, `"ending": a scene has at least one step`},
		{"no format", `"format": 1,`, ``, `"format" is missing`},
		{"lower case", `"NOTHING TO IT"`, `"Nothing"`, `level 1 (Nothing): "name" has 'o'`},
		{"bonus", `"bonus": 1000`, `"bonus": 10000`, `"bonus" is 10000`},
		{"backdrop", `"backdrop": 13`, `"backdrop": 16`, `"backdrop" is 16`},
		{"bullets", `"bullets": 1`, `"bullets": 4`, `"bullets" is 4`},
		{"start", `"y": 125`, `"y": 200`, `"start" is x 123, y 200`},
		{"short row", `"___#####___##########___#####___"`, `"___"`, "map row 21 is 3 characters long"},
		{"bad char", `"___#####___##########___#####___"`, `"___#####___#######x##___#####___"`, `map row 21, column 18: 'x'`},
		{"status char", `"___#####___##########___#####___"`, `"___#####___#######J##___#####___"`, `'J' isn't a map character`},
		{"event bomb", `"row": 1,
            "col": 13`, `"row": 1,
            "col": 12`, "event 1: there's no bomb at row 1, column 12"},
		{"weave without bullets", `"bullets": 1`, `"bullets": 0, "weave": true`, `"weave" is set, but the level has no bullets`},
		{"bullet colour without bullets", `"bullets": 1`, `"bullets": 0, "bullet_colour": 3`, `"bullet_colour" is set, but the level has no bullets`},
		{"bullet colour", `"bullets": 1`, `"bullets": 1, "bullet_colour": 1`, `"bullet_colour" is 1: it should be 2-15`},
		{"player colours count", `"bullets": 1`, `"bullets": 1, "player_colours": [15]`, `"player_colours" has 1 colours: it should have 2`},
		{"player colour", `"bullets": 1`, `"bullets": 1, "player_colours": [15, 1]`, `"player_colours" 2 is 1: it should be 2-15`},
		{"hidden bombs", `"bullets": 1`, `"bullets": 1, "hidden_bombs": 12`, `"hidden_bombs" is 12: it should be less than the level's 12 bombs`},
		{"bombs needed", `"bullets": 1`, `"bullets": 1, "bombs_needed": 13`, `"bombs_needed" is 13: it should be 1-12, the level's bombs`},
		{"bombs needed and hidden", `"bullets": 1`, `"bullets": 1, "bombs_needed": 5, "hidden_bombs": 2`, `"bombs_needed" can't be used with "hidden_bombs"`},
		{"touch draws", `"bullets": 1`, `"bullets": 1, "touch_draws": [[{"row": 21, "col": 0, "down": true, "tiles": "SS"}]]`, `"touch_draws": drawing 1, stroke 1: from row 21, column 0 it goes outside the map`},
		{"event outside", `"row": 2,
              "col": 19,`, `"row": 2,
              "col": 31,`, "event 1, stroke 1: from row 2, column 31 it goes outside the map"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !strings.Contains(good, tt.old) {
				t.Fatalf("the test's file has no %q", tt.old)
			}
			_, err := Parse([]byte(strings.Replace(good, tt.old, tt.new, 1)))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("got %v, want an error with %q", err, tt.want)
			}
		})
	}
	noBombs := strings.ReplaceAll(good, "*", " ")
	if _, err := Parse([]byte(noBombs)); err == nil || !strings.Contains(err.Error(), "no bombs") {
		t.Errorf("no bombs: got %v", err)
	}
}

// TestSpell: a spelling level reads back as written, and its panel is
// checked against the level's bombs.
func TestSpell(t *testing.T) {
	l := Levels(data.Levels[:1])
	s := &Spell{Word: "NOTHING TO I", Top: 6*32 + 15, Letters: map[int]byte{}}
	for i, b := range l[0].Bombs {
		s.Letters[b.Pos()] = s.Word[i]
	}
	l[0].Spell = s
	b, err := Encode("SPELL", l)
	if err != nil {
		t.Fatal(err)
	}
	c, err := Parse(b)
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Levels[0].Spell; !reflect.DeepEqual(got, s) || got.Bottom() != 17*32+15 {
		t.Fatalf("read back as %+v", got)
	}
	good := string(b)
	for _, tt := range []struct{ old, new, want string }{
		{`"word": "NOTHING TO I"`, `"word": "NOTHING TO"`, `the word has 10 letters, the level 12 bombs`},
		{`"word": "NOTHING TO I"`, `"word": "NOTHING TO X"`, `can't spell "NOTHING TO X"`},
		{`"row": 6,`, `"row": 11,`, `a panel of 12 rows from row 11`},
		{`"letter": "N"`, `"letter": "NN"`, `letter 1 is "NN"`},
		{`"letter": "N"`, `"letter": "n"`, `letter 1 is "n"`},
	} {
		if !strings.Contains(good, tt.old) {
			t.Fatalf("no %q in %s", tt.old, good)
		}
		_, err := Parse([]byte(strings.Replace(good, tt.old, tt.new, 1)))
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: got %v, want an error with %q", tt.new, err, tt.want)
		}
	}
}

// TestScenesRoundTrip: a cartridge's title screen and ending are
// written to its file and read back the same.
func TestScenesRoundTrip(t *testing.T) {
	title := scene.Scene{{Screen: &scene.Screen{Mode: scene.ModeText, Backdrop: 4}}, {Text: &scene.Text{Row: 1, Col: 2, Chars: "{9C}HI"}}, {Wait: 9}}
	ending := scene.Scene{{Screen: &scene.Screen{Mode: scene.ModeText, Backdrop: 1}}, {Sound: "ending"}}
	b, err := EncodeCartridge(&Cartridge{Title: "SCENES", Levels: Levels(data.Levels[:1]), TitleScreen: title, Ending: ending})
	if err != nil {
		t.Fatal(err)
	}
	c, err := Parse(b)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(c.TitleScreen, title) || !reflect.DeepEqual(c.Ending, ending) {
		t.Fatalf("read back %+v and %+v", c.TitleScreen, c.Ending)
	}
}

// TestPlayerColoursRoundTrip: the levels' "player_colours" are written
// and read back: an outfit all the levels share once, at the top, and
// a level's own where they differ; left out, they're 0, 0 (the
// original's).
func TestPlayerColoursRoundTrip(t *testing.T) {
	for _, tt := range []struct {
		name    string
		outfits [][2]byte
		top     bool
	}{
		{"none", [][2]byte{{}, {}}, false},
		{"shared", [][2]byte{{15, 7}, {15, 7}}, true},
		{"one level's", [][2]byte{{15, 15}, {}}, false},
		{"different", [][2]byte{{15, 7}, {15, 9}}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			levels := Levels(data.Levels[:2])
			for i, o := range tt.outfits {
				levels[i].PlayerColours = o
			}
			b, err := Encode("ROUND TRIP", levels)
			if err != nil {
				t.Fatal(err)
			}
			if got := bytes.Contains(b, []byte("\n  \"player_colours\"")); got != tt.top {
				t.Errorf("written at the top: %v, want %v\n%s", got, tt.top, b)
			}
			c, err := Parse(b)
			if err != nil {
				t.Fatal(err)
			}
			for i, o := range tt.outfits {
				if got := c.Levels[i].PlayerColours; got != o {
					t.Errorf("level %d's player colours are %v, want %v", i+1, got, o)
				}
			}
		})
	}
}

// TestCartridgePlayerColours: the cartridge's "player_colours" go into
// each level that has none of its own; a level's own stay.
func TestCartridgePlayerColours(t *testing.T) {
	b, err := Encode("OUTFITS", Levels(data.Levels[:2]))
	if err != nil {
		t.Fatal(err)
	}
	f := strings.Replace(string(b), `"title": "OUTFITS",`, `"title": "OUTFITS", "player_colours": [15, 7],`, 1)
	f = strings.Replace(f, `"bonus": 2000`, `"bonus": 2000, "player_colours": [15, 9]`, 1)
	c, err := Parse([]byte(f))
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Levels[0].PlayerColours; got != [2]byte{15, 7} {
		t.Errorf("level 1's player colours are %v, want the cartridge's [15 7]", got)
	}
	if got := c.Levels[1].PlayerColours; got != [2]byte{15, 9} {
		t.Errorf("level 2's player colours are %v, want its own [15 9]", got)
	}
	if _, err := Parse([]byte(strings.Replace(string(b), `"title": "OUTFITS",`, `"title": "OUTFITS", "player_colours": [15, 16],`, 1))); err == nil || !strings.Contains(err.Error(), `"player_colours" 2 is 16`) {
		t.Errorf("a bad cartridge outfit: %v", err)
	}
}
