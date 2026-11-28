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
)

// Cartridge is a set of levels, played in order, like a game of its own.
type Cartridge struct {
	Title  string
	Levels []data.Level

	// Original is set only on JumpmanJunior: its levels are the
	// original's, played with their own routines and quirks (the state
	// they carry over from level to level included). The levels of
	// other cartridges have no routines, and start clean.
	Original bool
}

// MaxLevels is how many levels a cartridge can have: the status panel
// shows the level in two digits.
const MaxLevels = 99

// JumpmanJunior is the built-in cartridge: the original game.
var JumpmanJunior = &Cartridge{Title: "JUMPMAN JUNIOR", Levels: data.Levels[:], Original: true}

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
