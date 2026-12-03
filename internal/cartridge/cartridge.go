// Package cartridge is the game's levels as sets, cartridges: the
// built-in one, the original's 12 levels, and others read from JSON files
// (format.go), such as an editor would write.
package cartridge

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path"

	"jumpman/internal/data"
	"jumpman/internal/hazard"
	"jumpman/internal/pixel"
)

// Cartridge is a set of levels, played in order, like a game of its own.
type Cartridge struct {
	Title  string
	Levels []Level

	// Original is set only on JumpmanJunior: its levels are the
	// original's, played with their own routines and quirks (the state
	// they carry over from level to level included). The levels of
	// other cartridges have no routines, and start clean.
	Original bool
}

// Level is a level: the original's tables, and its hazards.
type Level struct {
	data.Level
	// Hazards are made afresh as the level starts. The original's
	// levels have none: their routines are in the game.
	Hazards []hazard.Config
	// Weave makes the bullets weave as they fly, as level 7's do.
	Weave bool
	// Dark keeps the map off the screen: the player sees only what's
	// around them, as on level 9.
	Dark bool
	// HiddenBombs bombs, picked at random, are taken off the map as the
	// level starts, as 8 of level 9's are. The level ends when the
	// others are taken.
	HiddenBombs int
	// TouchDraws are drawn in turn, one on each bomb touched, over and
	// over: level 6's centre climb, wavy then dotted again.
	TouchDraws []data.Drawing
	// SpriteLadders is set when a hazard's sprites are ladders
	// (hazard.Ladder): the sprite collision flag counts as touching one.
	SpriteLadders bool
	// Spell, if set, makes each bomb taken add its letter to a panel,
	// and pays for the letters in their places at the end, as on level
	// 8.
	Spell *Spell
	// Shapes, if set, is the level drawn in pixels: its playfield is
	// these shapes, not the map (which is then empty). Its bombs are
	// also in data.Level's, in the cells of their shapes' centres.
	Shapes *pixel.Level
}

// Spell is a spelling level's panel: each bomb taken adds its letter to
// the panel, from the bottom up, and at the end of the level each letter
// in its place in Word, reading the panel downwards, is worth 250
// points.
type Spell struct {
	Word    string
	Top     int          // the name table position of the panel's top row (its first column, before the letter)
	Letters map[int]byte // each bomb's letter, by its name table position
}

// Bottom is the position of the panel's bottom row: where the first
// letter goes.
func (s *Spell) Bottom() int { return s.Top + (len(s.Word)-1)*32 }

// HazardLevel is what the level's hazards are told of it.
func (l *Level) HazardLevel() hazard.Level {
	h := hazard.Level{Map: l.Map}
	for _, b := range l.Bombs {
		h.Bombs = append(h.Bombs, hazard.Cell{Row: b.Row, Col: b.Col})
	}
	return h
}

// MaxLevels is how many levels a cartridge can have: the status panel
// shows the level in two digits.
const MaxLevels = 99

// The sprites a level's hazards show: HazardSprites from FirstHazardSprite,
// the slots the original's levels use for their own (data.Level.Sprites).
const (
	FirstHazardSprite = 12
	HazardSprites     = 20
)

// JumpmanJunior is the built-in cartridge: the original game.
var JumpmanJunior = &Cartridge{Title: "JUMPMAN JUNIOR", Levels: Levels(data.Levels[:]), Original: true}

// Levels are levels without hazards.
func Levels(ls []data.Level) []Level {
	out := make([]Level, len(ls))
	for i, l := range ls {
		out[i] = Level{Level: l}
	}
	return out
}

// included are the cartridges that come with the game, as files.
//
//go:embed cartridges/*.json
var included embed.FS

// Included are the cartridges that come with the game: JumpmanJunior
// first, then those in cartridges/, by file name.
func Included() []*Cartridge {
	cs := []*Cartridge{JumpmanJunior}
	names, err := fs.Glob(included, "cartridges/*.json")
	if err != nil {
		panic(err)
	}
	for _, name := range names {
		b, err := included.ReadFile(name)
		if err != nil {
			panic(err)
		}
		c, err := Parse(b)
		if err != nil {
			panic(fmt.Sprintf("cartridge: the included %s: %v", path.Base(name), err))
		}
		cs = append(cs, c)
	}
	return cs
}

// Load reads the cartridge in the JSON file at path.
func Load(path string) (*Cartridge, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	c, err := Parse(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return c, nil
}
