package cartridge

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"slices"
	"strings"

	"jumpman/internal/data"
	"jumpman/internal/hazard"
	"jumpman/internal/pixel"
	"jumpman/internal/scene"
	"jumpman/internal/soundset"
)

// A cartridge file is JSON:
//
//	{
//	  "format": 1,
//	  "title": "MY CARTRIDGE",
//	  "year": 1984,
//	  "levels": [
//	    {
//	      "name": "NOTHING TO IT",
//	      "bonus": 1000,
//	      "backdrop": 13,
//	      "start": {"x": 123, "y": 125},
//	      "bullets": 1,
//	      "bullet_colour": 3,
//	      "weave": false,
//	      "map": ["...22 rows of 32 map characters..."],
//	      "events": [
//	        {"bomb": {"row": 1, "col": 13},
//	         "draw": [{"row": 2, "col": 19, "tiles": "  "}]}
//	      ],
//	      "hazards": [{"kind": "birds", "count": 3}]
//	    }
//	  ]
//	}
//
// "sounds" picks the cartridge's sound set (package soundset): "jm" for
// the Atari 800 Jumpman's sounds. Left out, it's "jmj", Jumpman
// Junior's. "opening" is how a new level comes on screen: "walk" (left
// out), Jumpman Junior's walk-in, or "wipe", the Atari 800 Jumpman's
// level sliding down in from the top. "game_over" is what a player's last
// life ends with: "scores" (left out), Jumpman Junior's total score and high
// scores, or "melt", the Atari 800 Jumpman's melting screen and final score,
// then the menu. "modern" gives the cartridge modern graphics and sound, for
// when they're switched on: "junior", those made for Jumpman Junior's levels, or
// "jumpman", for Jumpman's, in "shapes", with "sounds" "jm". Left out, it has
// none. Junior's know the hazards "bars", "birds", "fires", "hatchlings", "lifts",
// "stones", "teleporter" and "wind": a level with any other keeps the
// original's. So does its title screen, unless it has the tiles of Junior's, and its
// ending, unless it has the drawing of Junior's.
//
// "year", which can be left out, is when the game came out, 1950-2999. The
// cartridge menu shows it next to the title, which has 5 characters fewer then.
//
// "high_scores", with "melt", are the Atari 800 Jumpman's two lists, shown
// before the menu, as they are until someone plays: the best scores and the
// best total bonuses, 9 lines each, highest first. "letter" is that of the game
// in the "menu" ("letter" there too), if it was won or is a random one:
//
//	{"scores": [{"initials": "IM ", "points": 17025, "letter": "B"}, ...],
//	 "bonuses": [...]}
//
// "idle_title", true, brings the "title_screen" back when the joystick hasn't
// moved for 8,192 frames, 2 1/4 minutes, in the menu, in play or while initials
// are entered, as Jumpman: fire and the keypad don't count. A paused game stays.
//
// "edge_falls", "jump_up_passes_ladders", "jump_up_passes_ropes",
// "floor_bounces" and "wide_walk", true, give the player Jumpman's rules
// of movement (Rules); left out, they're Jumpman Junior's.
//
// "no_life_bonus", true, gives nothing for the lives left at a level's end, as
// Jumpman; left out, each gives 25 x the level's number. "no_end_pause",
// true, starts the end tune as the last bomb is taken and goes on to the next
// level when it's over and Jumpman's disk would have read it; left out, the tune comes 30 frames
// later, and takes 390 at least.
//
// "menu" is the cartridge's own selection menu, as the Atari 800 Jumpman's
// (Menu): games, each some of the levels ("random": levels at random from
// the first on, for ever) and its winning screen; left out, it's Jumpman
// Junior's. With one, the speed is 4 until the keys 1-8 change it in play:
//
//	{"title": "GAME OPTIONS", "games": [
//	  {"name": "BEGINNER", "first": 1, "last": 8,
//	   "win": {"life_bonus": 100, "towers": [{"x": 68, "floors": 8, "lit": true}, ...]}},
//	  {"name": "RANDOMIZER", "first": 12, "random": true}]}
//
// "lives" is the lives a game gives, {"start": 7, "extra_every": 10000, "icons": 6}
// for the Atari 800 Jumpman's: those it starts with, 1-9, the one in play counted,
// and the points, 1000-999999, from one extra life to the next. "icons",
// 1-11, is the most spare lives the status panel shows, a "+" after them for
// more; left out, 12 and no "+". Without "lives", they're Jumpman Junior's, 4
// and 7500.
//
// "atari_player" gives a level drawn in pixels the Atari 800 Jumpman's
// player, with all of its rules of movement, in place of the cartridge's
// (AtariPlayer): {"ladders": [27, 75], "ropes": []}, the player's X on
// each ladder and on each rope that carries them down. Its shapes then
// need "touch" (shapes.go). The level's bullets are Jumpman's too, and can
// be 4.
//
// A level has a "map" or, drawn in pixels, "shapes" (shapes.go), never
// both. The map is the play area in the characters of data.MapChars (as in
// internal/data/levels.go), with the bombs drawn as '*'. An event is what
// taking a bomb changes in the level: strokes of tiles drawn from row,
// col across, or down with "down": true. The columns at which ladders and
// wavy lines can be used aren't in the file: they're worked out from the
// map and the events' tiles. Hazards are by kind, with that kind's
// settings (package hazard).
//
// "bullet_colour" is the bullets' colour, 2-15 (white, 15, if left out),
// as Jumpman's levels each have theirs. "player_colours" are the
// player's two sprites' colours, 2-15 each: the head and hands, then the
// body (the outfit). Left out, they're Jumpman Junior's, white and dark
// yellow; [15, 15] is the Atari 800 Jumpman's all-white player. Set at
// the top of the file, next to "title", they're every level's that has
// none of its own. Read in, each level holds its outfit, so that it
// keeps it wherever it's played.
//
// Some settings change the level's rules, and can be left out: "weave":
// true makes the bullets weave as they fly, as level 7's do; "dark": true
// keeps the map off the screen, so the player sees only what's around
// them, and "hidden_bombs": n takes n bombs, picked at random, off the
// map as the level starts, both as on level 9. And "spell" makes a
// spelling level, as level 8 is:
//
//	"spell": {"word": "EPYX JUMPMAN", "panel": {"row": 6, "col": 15},
//	  "letters": [{"bomb": {"row": 1, "col": 3}, "letter": "E"}, ...]}
//
// Each bomb taken adds its letter to the panel, from the bottom up; at
// the end each letter in its place in the word, reading the panel
// downwards, is worth 250 points. The panel's top row starts at column
// col with a block, the letter after it.
//
// "bombs_needed": n ends the level when n bombs are taken, leaving the
// others to be taken for their points, as JM's level 7 ends at 12 of
// its 16. It can't be used with "hidden_bombs".
//
// "touch_draws" are drawings, strokes as in events, made in turn, one on
// each bomb touched, over and over, as level 6's centre climb turns wavy
// and dotted again:
//
//	"touch_draws": [[{"row": 1, "col": 15, "down": true, "tiles": "SSSS"}], [...]]
//
// "variants" makes one level of several, all of the same number, of which a
// game gets one by the lives left, the one in play counted, as the level before
// ended (or that it starts with, if it starts there), as JM's level 25 has three
// mazes:
//
//	{"variants": [{"lives_up_to": 3, "level": {"name": ...}},
//	              {"lives_up_to": 5, "level": {...}},
//	              {"level": {...}}]}
//
// The first with enough "lives_up_to" is it, however many lives are lost or won
// there. With several players it's the same for all: the one with the last turn
// on the level before picks, the first variant if they lost their last life on it.
// "lives_up_to" goes up from one to the next, and the last has none. Such a
// level has nothing else, and a variant has no variants.
//
// "bomb_points" is what each of the level's bombs is worth, 1-9999: 100 if
// left out.
//
// "second_screen" is another screen that the level can go on to, as JM's level
// 30 does, on a level with "atari_player" and a hazard that opens it (the
// "keys"):
//
//	"second_screen": {"bullets": 4, "bullet_colour": 10, "bomb_points": 500,
//	  "atari_player": {...}, "shapes": {...}, "hazards": [...]}
//
// As it opens, play stops for half a second, the screen black and the player
// spinning, while the bullets fly on; then it goes on from where they are, with
// the second screen's shapes and hazards. The bombs left carry over from the
// first screen: that many of the second's end the level, and so does losing a
// life there, as if they had been taken, unless it's the last life. The next
// turn on the level starts on its first screen.

// Format is the version of the file format this package reads and writes.
const Format = 1

type file struct {
	Format   int    `json:"format"`
	Title    string `json:"title"`
	Year     int    `json:"year,omitempty"`
	Sounds   string `json:"sounds,omitempty"`
	Opening  string `json:"opening,omitempty"`
	GameOver string `json:"game_over,omitempty"`
	Modern   string `json:"modern,omitempty"`
	Rules
	// PlayerColours are the levels' "player_colours" where a level has
	// none of its own.
	PlayerColours []int `json:"player_colours,omitempty"`
	// TitleScreen and Ending are scenes (package scene).
	TitleScreen json.RawMessage `json:"title_screen,omitempty"`
	Ending      json.RawMessage `json:"ending,omitempty"`
	IdleTitle   bool            `json:"idle_title,omitempty"`
	Menu        *Menu           `json:"menu,omitempty"`
	Lives       *Lives          `json:"lives,omitempty"`
	HighScores  *HighScores     `json:"high_scores,omitempty"`
	Levels      []fileLevel     `json:"levels"`
}

type fileLevel struct {
	Name          string       `json:"name"`
	Bonus         int          `json:"bonus"`
	Backdrop      int          `json:"backdrop"`
	Start         point        `json:"start"`
	Bullets       int          `json:"bullets"`
	Weave         bool         `json:"weave,omitempty"`
	BulletColour  int          `json:"bullet_colour,omitempty"`
	PlayerColours []int        `json:"player_colours,omitempty"`
	Dark          bool         `json:"dark,omitempty"`
	Hidden        int          `json:"hidden_bombs,omitempty"`
	Needed        int          `json:"bombs_needed,omitempty"`
	Spell         *spell       `json:"spell,omitempty"`
	Touch         [][]stroke   `json:"touch_draws,omitempty"`
	Map           []string     `json:"map,omitempty"`
	Points        int          `json:"bomb_points,omitempty"`
	Shapes        *fileShapes  `json:"shapes,omitempty"`
	AtariPlayer   *AtariPlayer `json:"atari_player,omitempty"`
	Second        *fileSecond  `json:"second_screen,omitempty"`
	Events        []event      `json:"events,omitempty"`
	// Hazards are each a JSON object, read by package hazard.
	Hazards []json.RawMessage `json:"hazards,omitempty"`
	// Variants are instead of all the others.
	Variants []fileVariant `json:"variants,omitempty"`
}

// fileSecond is a level's second screen.
type fileSecond struct {
	Bullets      int               `json:"bullets"`
	BulletColour int               `json:"bullet_colour,omitempty"`
	Points       int               `json:"bomb_points,omitempty"`
	AtariPlayer  *AtariPlayer      `json:"atari_player,omitempty"`
	Shapes       *fileShapes       `json:"shapes,omitempty"`
	Hazards      []json.RawMessage `json:"hazards,omitempty"`
}

type fileVariant struct {
	UpTo  int       `json:"lives_up_to,omitempty"`
	Level fileLevel `json:"level"`
}

// MarshalJSON leaves out what a level with variants hasn't.
func (fl fileLevel) MarshalJSON() ([]byte, error) {
	type plain fileLevel
	var v any = plain(fl)
	if fl.Variants != nil {
		v = struct {
			Variants []fileVariant `json:"variants"`
		}{fl.Variants}
	}
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	err := e.Encode(v)
	return b.Bytes(), err
}

// point is a sprite position.
type point struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type event struct {
	Bomb cell     `json:"bomb"`
	Draw []stroke `json:"draw"`
}

type cell struct {
	Row int `json:"row"`
	Col int `json:"col"`
}

type stroke struct {
	Row   int    `json:"row"`
	Col   int    `json:"col"`
	Down  bool   `json:"down,omitempty"`
	Tiles string `json:"tiles"`
}

// Limits of a cartridge's values.
const (
	maxTitle   = 28   // characters: the cartridge menu's width
	maxName    = 31   // characters: a row, less the block before the name
	maxBonus   = 9999 // the status panel's 4 digits
	maxBullets = 3    // the game's bullet sprites
	maxAtari   = 4    // and the Atari's
	maxStartY  = 175  // sprite Y: the bottom of the play area
	minAtariY  = -11  // the Atari's player can stand on the play area's top line
	maxBombs   = 255
	nameRow    = 22 // the row level names are shown on, centred
	nameBlock  = "\x75"
)

// Parse reads a cartridge from its JSON file's contents.
func Parse(b []byte) (*Cartridge, error) {
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	var f file
	if err := d.Decode(&f); err != nil {
		return nil, jsonError(b, err)
	}
	if _, err := d.Token(); err != io.EOF {
		return nil, errors.New("there's more after the cartridge's closing }")
	}
	if f.Format != Format {
		if f.Format == 0 {
			return nil, fmt.Errorf(`"format" is missing: it should be %d`, Format)
		}
		return nil, fmt.Errorf(`"format" is %d: this game reads format %d`, f.Format, Format)
	}
	most := maxTitle
	if f.Year != 0 {
		if f.Year < 1950 || f.Year > 2999 {
			return nil, fmt.Errorf(`"year" is %d: it should be 1950-2999`, f.Year)
		}
		most -= len(" 1984")
	}
	if err := checkText("title", f.Title, most); err != nil {
		return nil, err
	}
	if len(f.Levels) == 0 || len(f.Levels) > MaxLevels {
		return nil, fmt.Errorf("a cartridge has 1-%d levels, this one %d", MaxLevels, len(f.Levels))
	}
	sounds := f.Sounds
	if sounds == "" {
		sounds = soundset.Default
	}
	set, err := soundset.Lookup(sounds)
	if err != nil {
		return nil, fmt.Errorf(`"sounds": %w`, err)
	}
	c := &Cartridge{Title: f.Title, Year: f.Year, SoundSet: set, Rules: f.Rules}
	if f.Opening != "" {
		o, ok := openings[f.Opening]
		if !ok {
			return nil, fmt.Errorf(`"opening" is %q: it should be "walk" or "wipe"`, f.Opening)
		}
		c.Opening = o
	}
	if f.GameOver != "" {
		o, ok := gameOvers[f.GameOver]
		if !ok {
			return nil, fmt.Errorf(`"game_over" is %q: it should be "scores" or "melt"`, f.GameOver)
		}
		c.GameOver = o
	}
	if f.Modern != "" {
		m, ok := moderns[f.Modern]
		if !ok {
			return nil, fmt.Errorf(`"modern" is %q: it should be "junior" or "jumpman"`, f.Modern)
		}
		c.Modern = m
	}
	c.HighScores = f.HighScores
	if err := c.checkHighScores(); err != nil {
		return nil, fmt.Errorf(`"high_scores": %w`, err)
	}
	for _, s := range []struct {
		key  string
		raw  json.RawMessage
		into *scene.Scene
	}{{"title_screen", f.TitleScreen, &c.TitleScreen}, {"ending", f.Ending, &c.Ending}} {
		if s.raw == nil {
			continue
		}
		sc, err := scene.Parse(s.raw)
		if err != nil {
			return nil, fmt.Errorf(`"%s": %w`, s.key, err)
		}
		if sc.HasTops() && c.HighScores == nil {
			return nil, fmt.Errorf(`"%s": a high_scores step needs the cartridge's "high_scores"`, s.key)
		}
		*s.into = sc
	}
	if c.IdleTitle = f.IdleTitle; c.IdleTitle && c.TitleScreen == nil {
		return nil, errors.New(`"idle_title" needs a "title_screen"`)
	}
	if f.Menu != nil {
		if err := f.Menu.check(len(f.Levels)); err != nil {
			return nil, fmt.Errorf(`"menu": %w`, err)
		}
		if f.Ending != nil {
			return nil, errors.New(`a cartridge with a "menu" has no "ending": each of its games has a winning screen ("win")`)
		}
		c.Menu = f.Menu
	}
	if f.Lives != nil {
		if err := f.Lives.check(); err != nil {
			return nil, fmt.Errorf(`"lives": %w`, err)
		}
		c.Lives = f.Lives
	}
	outfit, err := playerColours(f.PlayerColours)
	if err != nil {
		return nil, err
	}
	for i, fl := range f.Levels {
		l, err := fl.read(outfit, c.StartLives())
		if err != nil {
			return nil, fmt.Errorf("level %d%w", i+1, err)
		}
		c.Levels = append(c.Levels, l)
	}
	return c, nil
}

// read is level, or with variants each of them, with the cartridge's outfit
// in any that has none, so that it keeps it played anywhere else; lives are
// those a game starts with, which pick the variant the level is. An error
// begins with the level's name, if it has one.
func (fl fileLevel) read(outfit [2]byte, lives int) (Level, error) {
	if fl.Variants != nil {
		return fl.variants(outfit, lives)
	}
	l, err := fl.level()
	if err != nil {
		if fl.Name != "" {
			return l, fmt.Errorf(" (%s): %w", fl.Name, err)
		}
		return l, fmt.Errorf(": %w", err)
	}
	if l.PlayerColours == [2]byte{} {
		l.PlayerColours = outfit
	}
	if l.Second != nil {
		l.Second.PlayerColours = l.PlayerColours
	}
	return l, nil
}

// variants reads a level's variants.
func (fl fileLevel) variants(outfit [2]byte, lives int) (Level, error) {
	if !reflect.DeepEqual(fl, fileLevel{Variants: fl.Variants}) {
		return Level{}, errors.New(`: a level with "variants" has nothing else: its settings are in each variant's "level"`)
	}
	if len(fl.Variants) < 2 {
		return Level{}, fmt.Errorf(`: "variants" has %d: it should have 2 or more`, len(fl.Variants))
	}
	var out []Variant
	below := 0
	for i, v := range fl.Variants {
		last := i == len(fl.Variants)-1
		switch {
		case v.Level.Variants != nil:
			return Level{}, fmt.Errorf(": variant %d has variants itself", i+1)
		case last && v.UpTo != 0:
			return Level{}, fmt.Errorf(`: variant %d, the last, has "lives_up_to": it should have none, being for all the lives left`, i+1)
		case !last && (v.UpTo <= below || v.UpTo > 255):
			return Level{}, fmt.Errorf(`: variant %d's "lives_up_to" is %d: it should be %d-255, more than the one before's`, i+1, v.UpTo, below+1)
		}
		below = v.UpTo
		l, err := v.Level.read(outfit, lives)
		if err != nil {
			return Level{}, fmt.Errorf(", variant %d%w", i+1, err)
		}
		out = append(out, Variant{UpTo: v.UpTo, Level: l})
	}
	l := *(&Level{Variants: out}).For(lives)
	l.Variants = out
	return l, nil
}

// jsonError adds the line to a JSON error that has an offset.
func jsonError(b []byte, err error) error {
	var offset int64
	var syntax *json.SyntaxError
	var typ *json.UnmarshalTypeError
	switch {
	case errors.As(err, &syntax):
		offset = syntax.Offset
	case errors.As(err, &typ):
		offset = typ.Offset
	default:
		return err
	}
	line := 1 + bytes.Count(b[:min(int(offset), len(b))], []byte("\n"))
	return fmt.Errorf("line %d: %w", line, err)
}

// checkText checks that s, the value of field, has 1 to max characters,
// all of them in the game's font: space to '_', which is capitals,
// digits and punctuation.
func checkText(field, s string, max int) error {
	if s == "" {
		return fmt.Errorf("%q is missing", field)
	}
	if len(s) > max {
		return fmt.Errorf("%q is %d characters long: the most is %d", field, len(s), max)
	}
	for i := range len(s) {
		if s[i] < ' ' || s[i] > '_' {
			return fmt.Errorf("%q has %q, which the game's font doesn't have (it has capitals, digits and punctuation)", field, s[i])
		}
	}
	return nil
}

// playerColours checks a "player_colours" and converts it: 0, 0 if
// it's left out.
func playerColours(cs []int) ([2]byte, error) {
	var out [2]byte
	if cs == nil {
		return out, nil
	}
	if len(cs) != 2 {
		return out, fmt.Errorf(`"player_colours" has %d colours: it should have 2, the head's and the body's`, len(cs))
	}
	for i, c := range cs {
		if c < 2 || c > 15 {
			return out, fmt.Errorf(`"player_colours" %d is %d: it should be 2-15`, i+1, c)
		}
		out[i] = byte(c)
	}
	return out, nil
}

// level checks a level of the file and converts it.
func (fl fileLevel) level() (l Level, err error) {
	if err := checkText("name", fl.Name, maxName); err != nil {
		return l, err
	}
	bullets := maxBullets
	if fl.AtariPlayer != nil {
		bullets = maxAtari
	}
	switch {
	case fl.Bonus < 0 || fl.Bonus > maxBonus:
		return l, fmt.Errorf(`"bonus" is %d: it should be 0-%d`, fl.Bonus, maxBonus)
	case fl.Backdrop < 0 || fl.Backdrop > 15:
		return l, fmt.Errorf(`"backdrop" is %d: it should be a colour, 0-15`, fl.Backdrop)
	case fl.Bullets < 0 || fl.Bullets > bullets:
		return l, fmt.Errorf(`"bullets" is %d: it should be 0-%d`, fl.Bullets, bullets)
	case fl.AtariPlayer != nil && (fl.Start.X < 0 || fl.Start.X > 255 || fl.Start.X%3 != 0 || fl.Start.Y < minAtariY || fl.Start.Y > maxStartY):
		return l, fmt.Errorf(`"start" is x %d, y %d: with "atari_player" x should be 0-255, a whole number of 3-pixel steps, and y %d to %d`,
			fl.Start.X, fl.Start.Y, minAtariY, maxStartY)
	case fl.AtariPlayer == nil && (fl.Start.X < 0 || fl.Start.X > 255 || fl.Start.Y < 0 || fl.Start.Y > maxStartY):
		return l, fmt.Errorf(`"start" is x %d, y %d: x should be 0-255 and y 0-%d`, fl.Start.X, fl.Start.Y, maxStartY)
	}
	chars := []byte(nameBlock + fl.Name)
	l.Name = data.Text{Row: nameRow, Col: (32 - len(chars)) / 2, Chars: string(chars)}
	l.Bonus, l.Backdrop, l.Bullets = fl.Bonus, byte(fl.Backdrop), fl.Bullets
	l.StartX, l.StartY = byte(fl.Start.X), byte(fl.Start.Y)
	if fl.Weave && fl.Bullets == 0 {
		return l, errors.New(`"weave" is set, but the level has no bullets`)
	}
	if fl.Weave && fl.AtariPlayer != nil {
		return l, errors.New(`"weave" can't be used with "atari_player", whose bullets don't`)
	}
	switch {
	case fl.BulletColour != 0 && fl.Bullets == 0:
		return l, errors.New(`"bullet_colour" is set, but the level has no bullets`)
	case fl.BulletColour != 0 && (fl.BulletColour < 2 || fl.BulletColour > 15):
		return l, fmt.Errorf(`"bullet_colour" is %d: it should be 2-15`, fl.BulletColour)
	}
	if fl.Points < 0 || fl.Points > maxBonus {
		return l, fmt.Errorf(`"bomb_points" is %d: it should be 1-%d`, fl.Points, maxBonus)
	}
	l.BombPoints = fl.Points
	if fl.Second != nil && fl.Shapes == nil {
		return l, errors.New(`"second_screen" takes a level drawn in pixels ("shapes")`)
	}
	l.Weave, l.Dark, l.BulletColour = fl.Weave, fl.Dark, byte(fl.BulletColour)
	if l.PlayerColours, err = playerColours(fl.PlayerColours); err != nil {
		return l, err
	}

	switch {
	case fl.AtariPlayer != nil && fl.Shapes == nil:
		return l, errors.New(`"atari_player" is set, but the level isn't drawn in pixels ("shapes")`)
	case fl.Shapes != nil && fl.Map != nil:
		return l, errors.New(`the level has both "map" and "shapes": it should have one`)
	case fl.Shapes != nil:
		return fl.shapesLevel(l)
	case fl.Map == nil:
		return l, errors.New(`the level has no "map" or "shapes"`)
	}
	if len(fl.Map) != data.MapRows {
		return l, fmt.Errorf(`"map" has %d rows: it should have %d`, len(fl.Map), data.MapRows)
	}
	for r, row := range fl.Map {
		if len(row) != 32 {
			return l, fmt.Errorf("map row %d is %d characters long: it should be 32", r, len(row))
		}
		var clean strings.Builder
		for c := range len(row) {
			ch := row[c]
			if ch == bomb {
				l.Bombs = append(l.Bombs, data.Bomb{Row: r, Col: c})
				ch = ' '
			} else if !isMapChar(ch) {
				return l, fmt.Errorf("map row %d, column %d: %q isn't a map character", r, c, ch)
			}
			clean.WriteByte(ch)
		}
		l.Map[r] = clean.String()
	}
	if len(l.Bombs) == 0 {
		return l, errors.New("the map has no bombs ('*'): the level could never end")
	}
	if len(l.Bombs) > maxBombs {
		return l, fmt.Errorf("the map has %d bombs: the most is %d", len(l.Bombs), maxBombs)
	}

	for i, e := range fl.Events {
		b := slices.IndexFunc(l.Bombs, func(b data.Bomb) bool { return b.Row == e.Bomb.Row && b.Col == e.Bomb.Col })
		if b < 0 {
			return l, fmt.Errorf("event %d: there's no bomb at row %d, column %d", i+1, e.Bomb.Row, e.Bomb.Col)
		}
		if l.Bombs[b].Event != nil {
			return l, fmt.Errorf("event %d: the bomb at row %d, column %d already has an event", i+1, e.Bomb.Row, e.Bomb.Col)
		}
		if len(e.Draw) == 0 {
			return l, fmt.Errorf(`event %d: "draw" is empty`, i+1)
		}
		for j, s := range e.Draw {
			if err := s.check(); err != nil {
				return l, fmt.Errorf("event %d, stroke %d: %w", i+1, j+1, err)
			}
			l.Bombs[b].Event = append(l.Bombs[b].Event, data.Stroke(s))
		}
	}
	if fl.Hidden < 0 || fl.Hidden >= len(l.Bombs) {
		return l, fmt.Errorf(`"hidden_bombs" is %d: it should be less than the level's %d bombs`, fl.Hidden, len(l.Bombs))
	}
	l.HiddenBombs = fl.Hidden
	if err := fl.needed(&l); err != nil {
		return l, err
	}
	if fl.Spell != nil {
		s, err := fl.Spell.check(l.Bombs)
		if err != nil {
			return l, fmt.Errorf(`"spell": %w`, err)
		}
		l.Spell = s
	}
	for i, d := range fl.Touch {
		if len(d) == 0 {
			return l, fmt.Errorf(`"touch_draws": drawing %d is empty`, i+1)
		}
		var drawing data.Drawing
		for j, s := range d {
			if err := s.check(); err != nil {
				return l, fmt.Errorf(`"touch_draws": drawing %d, stroke %d: %w`, i+1, j+1, err)
			}
			drawing = append(drawing, data.Stroke(s))
		}
		l.TouchDraws = append(l.TouchDraws, drawing)
	}
	l.LadderColumns, l.WavyColumns = columns(l.Level, l.TouchDraws)

	if err := fl.hazards(&l); err != nil {
		return l, err
	}
	return l, nil
}

const bomb = '*'

// needed checks "bombs_needed" against the level's bombs.
func (fl fileLevel) needed(l *Level) error {
	switch {
	case fl.Needed == 0:
		return nil
	case fl.Needed < 0 || fl.Needed > len(l.Bombs):
		return fmt.Errorf(`"bombs_needed" is %d: it should be 1-%d, the level's bombs`, fl.Needed, len(l.Bombs))
	case fl.Hidden != 0:
		return errors.New(`"bombs_needed" can't be used with "hidden_bombs"`)
	}
	l.BombsNeeded = fl.Needed
	return nil
}

// hazards reads the level's hazards, after its playfield: some kinds add
// ladder columns, and they show sprites.
func (fl fileLevel) hazards(l *Level) error {
	sprites := 0
	for i, raw := range fl.Hazards {
		c, n, err := hazard.Parse(raw, l.HazardLevel())
		if err != nil {
			return fmt.Errorf("hazard %d: %w", i+1, err)
		}
		l.Hazards = append(l.Hazards, c)
		sprites += n
		h, _ := c.New(l.HazardLevel())
		if ld, ok := h.(hazard.Ladder); ok {
			l.LadderColumns = append(l.LadderColumns, ld.LadderColumns()...)
			l.SpriteLadders = true
		}
		if _, ok := h.(hazard.Floor); ok && l.AtariPlayer == nil {
			return fmt.Errorf(`hazard %d (%s) is something to stand on: that takes "atari_player"`, i+1, c.Kind)
		}
		if _, ok := h.(hazard.Carrier); ok && l.AtariPlayer == nil {
			return fmt.Errorf(`hazard %d (%s) carries the player: that takes "atari_player"`, i+1, c.Kind)
		}
	}
	if err := hazard.CheckSprites(l.Hazards); err != nil {
		return err
	}
	slices.Sort(l.LadderColumns)
	l.LadderColumns = slices.Compact(l.LadderColumns)
	if sprites > HazardSprites {
		return fmt.Errorf("the hazards show %d sprites: the most is %d", sprites, HazardSprites)
	}
	if sprites > 0 {
		l.Sprites = data.SpriteRange{First: FirstHazardSprite, Count: byte(sprites)}
	}
	return nil
}

// spell is a spelling level's panel, as the file has it: the word, the
// panel's top row (the column before the letters), and each bomb's
// letter.
type spell struct {
	Word    string   `json:"word"`
	Panel   cell     `json:"panel"`
	Letters []letter `json:"letters"`
}

type letter struct {
	Bomb   cell   `json:"bomb"`
	Letter string `json:"letter"`
}

// check checks a spell against the level's bombs: a letter for each, the
// word made of the same letters, and the panel in the play area.
func (s *spell) check(bombs []data.Bomb) (*Spell, error) {
	if err := checkText("word", s.Word, data.MapRows); err != nil {
		return nil, err
	}
	if len(s.Word) != len(bombs) {
		return nil, fmt.Errorf("the word has %d letters, the level %d bombs: there should be one for each", len(s.Word), len(bombs))
	}
	if s.Panel.Row < 0 || s.Panel.Row+len(s.Word) > data.MapRows || s.Panel.Col < 0 || s.Panel.Col > 30 {
		return nil, fmt.Errorf("a panel of %d rows from row %d, column %d goes outside the map", len(s.Word), s.Panel.Row, s.Panel.Col)
	}
	out := &Spell{Word: s.Word, Top: s.Panel.Row*32 + s.Panel.Col, Letters: map[int]byte{}}
	var have []byte
	for i, l := range s.Letters {
		if len(l.Letter) != 1 || checkText("letter", l.Letter, 1) != nil {
			return nil, fmt.Errorf("letter %d is %q: it should be one character of the game's font", i+1, l.Letter)
		}
		pos := l.Bomb.Row*32 + l.Bomb.Col
		if !slices.ContainsFunc(bombs, func(b data.Bomb) bool { return b.Pos() == pos }) {
			return nil, fmt.Errorf("letter %d: there's no bomb at row %d, column %d", i+1, l.Bomb.Row, l.Bomb.Col)
		}
		if _, ok := out.Letters[pos]; ok {
			return nil, fmt.Errorf("letter %d: the bomb at row %d, column %d already has a letter", i+1, l.Bomb.Row, l.Bomb.Col)
		}
		out.Letters[pos] = l.Letter[0]
		have = append(have, l.Letter[0])
	}
	if len(have) != len(bombs) {
		return nil, fmt.Errorf("%d bombs have letters, of the level's %d", len(have), len(bombs))
	}
	want := []byte(s.Word)
	slices.Sort(have)
	slices.Sort(want)
	if !slices.Equal(have, want) {
		return nil, fmt.Errorf("the bombs' letters %q can't spell %q", have, s.Word)
	}
	return out, nil
}

// shapesLevel converts the rest of a level drawn in pixels: its shapes,
// hidden bombs, bullets and hazards (told the level in pixels). The
// tile-only settings are refused.
func (fl fileLevel) shapesLevel(l Level) (Level, error) {
	for _, f := range []struct {
		name string
		set  bool
	}{
		{"events", fl.Events != nil}, {"spell", fl.Spell != nil}, {"touch_draws", fl.Touch != nil},
		{"dark", fl.Dark},
	} {
		if f.set {
			return l, fmt.Errorf(`%q can't be used with "shapes" yet (bomb events are in "shapes", in each bomb's "draw")`, f.name)
		}
	}
	l.Shapes = new(pixel.Level)
	if err := fl.Shapes.level(&l); err != nil {
		return l, fmt.Errorf(`"shapes": %w`, err)
	}
	if l.Shapes.Curtain != nil && fl.AtariPlayer == nil {
		return l, errors.New(`"shapes": "curtain" takes "atari_player", whose moves show what's behind it`)
	}
	if l.Shapes.Hide != nil && fl.AtariPlayer == nil {
		return l, errors.New(`"shapes": "hide" takes "atari_player"`)
	}
	if p := fl.AtariPlayer; p != nil {
		if err := p.check(l.Shapes); err != nil {
			return l, fmt.Errorf(`"atari_player": %w`, err)
		}
		l.AtariPlayer = p
	}
	if fl.Hidden < 0 || fl.Hidden > 0 && fl.Hidden >= len(l.Bombs) {
		return l, fmt.Errorf(`"hidden_bombs" is %d: it should be less than the level's %d bombs`, fl.Hidden, len(l.Bombs))
	}
	l.HiddenBombs = fl.Hidden
	if err := fl.needed(&l); err != nil {
		return l, err
	}
	if err := fl.hazards(&l); err != nil {
		return l, err
	}
	if len(l.Bombs) == 0 && !slices.ContainsFunc(l.Hazards, func(c hazard.Config) bool {
		h, _ := c.New(l.HazardLevel())
		_, ok := h.(hazard.BombHolder)
		return ok
	}) {
		return l, errors.New(`"shapes": "bombs" is empty, and no hazard holds bombs: the level could never end`)
	}
	return l, fl.second(&l)
}

// second reads the level's second screen, after its hazards: one of them must
// open it, and it must have the bombs that can be left by then.
func (fl fileLevel) second(l *Level) error {
	var opener hazard.Opener
	for _, c := range l.Hazards {
		h, _ := c.New(l.HazardLevel())
		if o, ok := h.(hazard.Opener); ok {
			opener = o
			if fl.Second == nil {
				return fmt.Errorf(`the hazard %s opens the level's "second_screen", which is missing`, c.Kind)
			}
		}
	}
	s := fl.Second
	switch {
	case s == nil:
		return nil
	case opener == nil:
		return errors.New(`"second_screen" is set, but no hazard opens it`)
	case fl.AtariPlayer == nil || s.AtariPlayer == nil:
		return errors.New(`"second_screen" takes "atari_player", on both screens`)
	case fl.Hidden != 0:
		return errors.New(`"second_screen" can't be used with "hidden_bombs"`)
	}
	l2, err := fileLevel{Name: fl.Name, Bonus: fl.Bonus, Backdrop: fl.Backdrop, Start: fl.Start, Bullets: s.Bullets, BulletColour: s.BulletColour,
		Points: s.Points, AtariPlayer: s.AtariPlayer, Shapes: s.Shapes, Hazards: s.Hazards}.level()
	if err != nil {
		return fmt.Errorf(`"second_screen": %w`, err)
	}
	left := len(l.Bombs)
	if l.BombsNeeded != 0 {
		left = l.BombsNeeded
	}
	for _, c := range slices.Concat(l.Hazards, l2.Hazards) {
		h, _ := c.New(l2.HazardLevel())
		if _, ok := h.(hazard.BombHolder); ok {
			return fmt.Errorf(`"second_screen" can't be used with the hazard %s, which holds bombs`, c.Kind)
		}
	}
	if left -= opener.OpensAfter(); left > len(l2.Bombs) {
		return fmt.Errorf(`"second_screen" has %d bombs, but %d can be left as it opens: the level could never end`, len(l2.Bombs), left)
	}
	l.Second = &l2
	return nil
}

// isMapChar reports whether c can be in a map: a space, or one of the
// MapChars that are level tiles (not J | < - %, the status panel's).
func isMapChar(c byte) bool {
	return c == ' ' || c != bomb && strings.IndexByte(data.MapChars, c) >= 0 && strings.IndexByte("J|<-%", c) < 0
}

// check checks that a stroke's tiles are map characters, and inside the
// play area.
func (s stroke) check() error {
	if s.Tiles == "" {
		return errors.New(`"tiles" is empty`)
	}
	for i := range len(s.Tiles) {
		if !isMapChar(s.Tiles[i]) {
			return fmt.Errorf("%q isn't a map character (bombs can't be drawn)", s.Tiles[i])
		}
	}
	endRow, endCol := s.Row, s.Col+len(s.Tiles)-1
	if s.Down {
		endRow, endCol = s.Row+len(s.Tiles)-1, s.Col
	}
	if s.Row < 0 || s.Col < 0 || endRow >= data.MapRows || endCol >= 32 {
		return fmt.Errorf("from row %d, column %d it goes outside the map", s.Row, s.Col)
	}
	return nil
}

// Map characters for the columns the player can climb at.
const (
	ladderLefts = "[{"  // a ladder's left half, and where it crosses a girder
	wavyLines   = "SZ'" // a wavy line, where it crosses a girder, its foot
)

// columns works out the player X positions at which the level's ladders
// can be climbed, and its wavy lines carry the player down, from the
// tiles of its map, its events and more: a ladder whose left half is in column
// c at 8c+3, a wavy line in column c at 8c-1.
func columns(l data.Level, more []data.Drawing) (ladders, wavy []byte) {
	add := func(ch byte, c int) {
		switch {
		case strings.IndexByte(ladderLefts, ch) >= 0:
			ladders = append(ladders, byte(8*c+3))
		case strings.IndexByte(wavyLines, ch) >= 0:
			wavy = append(wavy, byte(8*c-1))
		}
	}
	for _, row := range l.Map {
		for c := range len(row) {
			add(row[c], c)
		}
	}
	drawings := slices.Clone(more)
	for _, b := range l.Bombs {
		drawings = append(drawings, b.Event)
	}
	for _, d := range drawings {
		for _, s := range d {
			for i := range len(s.Tiles) {
				c := s.Col
				if !s.Down {
					c += i
				}
				add(s.Tiles[i], c)
			}
		}
	}
	slices.Sort(ladders)
	slices.Sort(wavy)
	return slices.Compact(ladders), slices.Compact(wavy)
}

// Encode writes levels as a cartridge file, titled title. Only what the
// file holds is kept: the original's levels' routines and sprites
// aren't.
func Encode(title string, levels []Level) ([]byte, error) {
	return EncodeCartridge(&Cartridge{Title: title, Levels: levels})
}

// startY is the level's start's Y: above the top, negative.
func startY(l Level) int {
	if y := int(l.StartY); y <= maxStartY {
		return y
	}
	return int(l.StartY) - 256
}

// EncodeCartridge writes c as a cartridge file: its title, its scenes
// and its levels. Its sound set is written if it isn't the default.
func EncodeCartridge(c *Cartridge) ([]byte, error) {
	f := file{Format: Format, Title: c.Title, Year: c.Year, Rules: c.Rules, Menu: c.Menu, Lives: c.Lives, HighScores: c.HighScores, IdleTitle: c.IdleTitle, Modern: c.Modern.String()}
	if c.SoundSet != nil && c.SoundSet.Name != soundset.Default {
		f.Sounds = c.SoundSet.Name
	}
	if c.Opening != WalkIn {
		f.Opening = c.Opening.String()
	}
	if c.GameOver != Scores {
		f.GameOver = c.GameOver.String()
	}
	for _, s := range []struct {
		sc   scene.Scene
		into *json.RawMessage
	}{{c.TitleScreen, &f.TitleScreen}, {c.Ending, &f.Ending}} {
		if s.sc == nil {
			continue
		}
		var b bytes.Buffer
		e := json.NewEncoder(&b)
		e.SetEscapeHTML(false)
		if err := e.Encode(s.sc); err != nil {
			return nil, err
		}
		*s.into = bytes.TrimSpace(b.Bytes())
	}
	// An outfit all the levels share is written once, as the
	// cartridge's.
	var outfit [2]byte
	if len(c.Levels) > 0 {
		outfit = c.Levels[0].PlayerColours
		c.EachLevel(func(_ string, l *Level) {
			if l.PlayerColours != outfit {
				outfit = [2]byte{}
			}
		})
	}
	if outfit != [2]byte{} {
		f.PlayerColours = []int{int(outfit[0]), int(outfit[1])}
	}
	for i := range c.Levels {
		f.Levels = append(f.Levels, encodeLevel(&c.Levels[i], outfit))
	}
	var buf bytes.Buffer
	e := json.NewEncoder(&buf)
	e.SetEscapeHTML(false)
	e.SetIndent("", "  ")
	if err := e.Encode(f); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// encodeLevel is l as the file has it, its outfit left out if it's outfit, the
// cartridge's.
func encodeLevel(l *Level, outfit [2]byte) fileLevel {
	if l.Variants != nil {
		var fl fileLevel
		for i := range l.Variants {
			v := &l.Variants[i]
			fl.Variants = append(fl.Variants, fileVariant{UpTo: v.UpTo, Level: encodeLevel(&v.Level, outfit)})
		}
		return fl
	}
	fl := fileLevel{
		Name:         strings.TrimPrefix(l.Name.Chars, nameBlock),
		Bonus:        l.Bonus,
		Backdrop:     int(l.Backdrop),
		Start:        point{X: int(l.StartX), Y: startY(*l)},
		Bullets:      l.Bullets,
		Weave:        l.Weave,
		BulletColour: int(l.BulletColour),
		Dark:         l.Dark,
		Hidden:       l.HiddenBombs,
		Needed:       l.BombsNeeded,
		Points:       l.BombPoints,
	}
	if o := l.PlayerColours; o != [2]byte{} && o != outfit {
		fl.PlayerColours = []int{int(o[0]), int(o[1])}
	}
	for _, d := range l.TouchDraws {
		var fd []stroke
		for _, s := range d {
			fd = append(fd, stroke(s))
		}
		fl.Touch = append(fl.Touch, fd)
	}
	if s := l.Spell; s != nil {
		fs := &spell{Word: s.Word, Panel: cell{Row: s.Top / 32, Col: s.Top % 32}}
		for _, b := range l.Bombs {
			fs.Letters = append(fs.Letters, letter{Bomb: cell{b.Row, b.Col}, Letter: string(s.Letters[b.Pos()])})
		}
		fl.Spell = fs
	}
	for _, h := range l.Hazards {
		fl.Hazards = append(fl.Hazards, h.JSON)
	}
	if l.Shapes != nil {
		fl.Shapes, fl.AtariPlayer = encodeShapes(l.Shapes), l.AtariPlayer
		if l.Second != nil {
			s := encodeLevel(l.Second, l.Second.PlayerColours)
			fl.Second = &fileSecond{Bullets: s.Bullets, BulletColour: s.BulletColour, Points: s.Points, AtariPlayer: s.AtariPlayer, Shapes: s.Shapes, Hazards: s.Hazards}
		}
		return fl
	}
	rows := make([][]byte, len(l.Map))
	for r, row := range l.Map {
		rows[r] = []byte(row)
	}
	for _, b := range l.Bombs {
		rows[b.Row][b.Col] = bomb
		if len(b.Event) == 0 {
			continue
		}
		e := event{Bomb: cell{Row: b.Row, Col: b.Col}}
		for _, s := range b.Event {
			e.Draw = append(e.Draw, stroke(s))
		}
		fl.Events = append(fl.Events, e)
	}
	for _, row := range rows {
		fl.Map = append(fl.Map, string(row))
	}
	return fl
}
