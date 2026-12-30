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
	"slices"
	"strings"

	"jumpman/internal/data"
	"jumpman/internal/hazard"
	"jumpman/internal/pixel"
	"jumpman/internal/scene"
	"jumpman/internal/soundset"
)

// Cartridge is a set of levels, played in order, like a game of its own.
type Cartridge struct {
	Title  string
	Levels []Level
	// SoundSet is what the game's events sound like: soundset.JMJ, the
	// original's sounds, unless the cartridge picks another.
	SoundSet *soundset.Set
	// Opening is how a level comes on screen: WalkIn, Jumpman Junior's,
	// unless the cartridge picks another.
	Opening Opening
	// GameOver is what a player's last life ends with: Scores, Jumpman
	// Junior's, unless the cartridge picks another.
	GameOver GameOver
	// Modern is which modern look and sound the cartridge has, if any: none
	// unless it picks one. (The original has Junior's.) It's only for what
	// shows the game: the game plays the same.
	Modern Modern
	// HighScores are the lists shown after the game over Melt, and after a
	// won game, as they are before anyone has played, or nil for none.
	HighScores *HighScores
	// Rules are how the player moves where Jumpman's and Jumpman
	// Junior's differ.
	Rules Rules
	// Year is when the game its levels are from came out, or 0: the cartridge
	// menu shows it next to the title.
	Year int
	// TitleScreen and Ending are the cartridge's own title screen and
	// ending, or nil for none: the game starts at the selection menu,
	// and after the last level goes straight on. (The original, the
	// built-in cartridge, has its own, in code.)
	TitleScreen, Ending scene.Scene
	// IdleTitle is whether the title comes back by itself, as Jumpman's, when
	// the joystick hasn't moved for over 2 minutes, in the menu and in play.
	IdleTitle bool
	// Menu is the cartridge's own selection menu, or nil for Jumpman
	// Junior's. The games it offers end with their own winning screens, so
	// it has no Ending.
	Menu *Menu
	// Lives are the lives a game gives, or nil for Jumpman Junior's.
	Lives *Lives

	// Original is set only on JumpmanJunior: its levels are the
	// original's, played with their own routines and quirks (the state
	// they carry over from level to level included). The levels of
	// other cartridges have no routines, and start clean.
	Original bool
}

// Rules are the Atari 800 Jumpman's rules of movement a cartridge can
// have; each left false is Jumpman Junior's.
type Rules struct {
	// EdgeFalls makes a jump or a bounce off the screen's side fall out
	// of sight. Jumpman Junior's player comes in at the other side.
	EdgeFalls bool `json:"edge_falls,omitempty"`
	// JumpUpPassesLadders and JumpUpPassesRopes: a jump straight up
	// doesn't catch a ladder or a wavy line (JumpCheckGrab $3CBF); it
	// ends on one only at its arc's end. Jumpman Junior's player catches
	// them from any jump, and so can climb a wavy line by jumping.
	JumpUpPassesLadders bool `json:"jump_up_passes_ladders,omitempty"`
	JumpUpPassesRopes   bool `json:"jump_up_passes_ropes,omitempty"`
	// FloorBounces: a fall onto a pixel level's bottom floor bounces, as
	// on any girder, and ends sunk in it, at the bottom of the play area
	// (in JM the floor is a girder 6 lines above where falls end). A
	// bounce can carry the player over a bomb, which is taken. Jumpman
	// Junior's player lies dead on the floor where they land.
	FloorBounces bool `json:"floor_bounces,omitempty"`
	// WideWalk: the player walks 3 pixels a game tick (Jumpman's 2 colour
	// clocks), Jumpman Junior's 2. With it goes what Jumpman's walk
	// needs: a ladder or a rope is used from its column or a step either
	// side of it, a climb starting on the column at once; stepping off an
	// edge, the player still walks in the first tick, as they drop, and
	// can't jump; and on a pixel level the feet that hold them up, but in
	// a jump, are those of Jumpman's figure, apart walking and together
	// standing, and a ladder holds them by its rails too.
	WideWalk bool `json:"wide_walk,omitempty"`
	// NoLifeBonus: a level's end gives nothing for the lives left, as in
	// Jumpman, and never cuts its tune. Jumpman Junior gives 25 x the
	// level's number for each. (A level with AtariPlayer never gives it.)
	NoLifeBonus bool `json:"no_life_bonus,omitempty"`
	// NoEndPause: a level's end tune starts as the last bomb is taken, and
	// the next level comes when it's over and Jumpman's disk would have
	// read it, about a second. Jumpman
	// Junior waits 30 frames before it, and 390 from its start, however
	// short it is. (A level with AtariPlayer never waits.)
	NoEndPause bool `json:"no_end_pause,omitempty"`
}

// Opening is how a new level comes on screen.
type Opening int

const (
	// WalkIn is Jumpman Junior's: the level drawn at once, its name at
	// the bottom, and the player walking in along the bottom as its tune
	// starts.
	WalkIn Opening = iota
	// Wipe is the Atari 800 Jumpman's (LevelWipeIn $5590): the level
	// slides down in from the top as its tune plays, pushing the old
	// screen out at the bottom, with its name at the bottom; the player
	// appears after.
	Wipe
)

// openings are the openings' names in a cartridge file.
var openings = map[string]Opening{"walk": WalkIn, "wipe": Wipe}

// String is the opening's name in a cartridge file.
func (o Opening) String() string {
	for name, v := range openings {
		if v == o {
			return name
		}
	}
	return fmt.Sprintf("Opening(%d)", int(o))
}

// Modern is a modern look and sound, made for some cartridge's levels.
type Modern int

const (
	NoModern Modern = iota
	// ModernJunior is Jumpman Junior's own, for levels with a map and its kinds
	// of hazard. JumpmanJunior has it without asking.
	ModernJunior
	// ModernJumpman is Jumpman's Headquarters, for levels in pixels, with the
	// sound set "jm" on the ensemble.
	ModernJumpman
)

// moderns are their names in a cartridge file.
var moderns = map[string]Modern{"junior": ModernJunior, "jumpman": ModernJumpman}

// String is its name in a cartridge file, "" for none.
func (m Modern) String() string {
	for name, v := range moderns {
		if v == m {
			return name
		}
	}
	return ""
}

// ModernJunior reports whether c has the modern look and sound of Jumpman
// Junior's, as the original does.
func (c *Cartridge) ModernJunior() bool { return c.Original || c.Modern == ModernJunior }

// GameOver is what comes when a player has lost their last life.
type GameOver int

const (
	// Scores is Jumpman Junior's: the total score and the high scores, then
	// a wait for * or #.
	Scores GameOver = iota
	// Melt is the Atari 800 Jumpman's (GameOver $5FF4): the screen melts away
	// with noise, the final score and the total bonus show while a tune
	// plays, then the cartridge's HighScores, and the menu comes by itself. A
	// won game goes from its winning screen straight to the high scores.
	Melt
)

// gameOvers are the game overs' names in a cartridge file.
var gameOvers = map[string]GameOver{"scores": Scores, "melt": Melt}

// String is the game over's name in a cartridge file.
func (o GameOver) String() string {
	for name, v := range gameOvers {
		if v == o {
			return name
		}
	}
	return fmt.Sprintf("GameOver(%d)", int(o))
}

// SoundEvents are the sound events the cartridge's levels can play: the
// game's own, those of the kinds of hazard they have, and its scenes'.
func (c *Cartridge) SoundEvents() []soundset.Event {
	events := slices.Clone(soundset.Core)
	if c.Menu != nil {
		events = append(events, soundset.Menus...)
	}
	if c.GameOver == Melt {
		events = append(events, soundset.MeltStep)
	}
	for _, e := range soundset.Scenes {
		if c.TitleScreen.Plays(e.Name) || c.Ending.Plays(e.Name) {
			events = append(events, e)
		}
	}
	c.EachLevel(func(_ string, l *Level) {
		for _, h := range l.Hazards {
			events = append(events, h.Sounds()...)
		}
		if l.Second != nil {
			events = append(events, soundset.Screens...)
		}
	})
	return events
}

// SoundTable is the sound driver's table for the cartridge: its sound
// set's (soundset.Set.Table), with the sounds its levels can play.
func (c *Cartridge) SoundTable() soundset.Table {
	set := c.SoundSet
	if set == nil {
		set = soundset.JMJ
	}
	return set.Table(slices.Concat(data.Sounds[:], hazard.Sounds()), c.SoundEvents())
}

// Level is a level: the original's tables, and its hazards.
type Level struct {
	data.Level
	// Hazards are made afresh as the level starts. The original's
	// levels have none: their routines are in the game.
	Hazards []hazard.Config
	// Weave makes the bullets weave as they fly, as level 7's do.
	Weave bool
	// BulletColour is the bullets' colour, 2-15; 0 leaves them white,
	// as the original's are.
	BulletColour byte
	// PlayerColours are the player's sprites' colours, 2-15: the head
	// and hands, then the body. 0, 0 leaves them the original's.
	PlayerColours [2]byte
	// Dark keeps the map off the screen: the player sees only what's
	// around them, as on level 9.
	Dark bool
	// HiddenBombs bombs, picked at random, are taken off the map as the
	// level starts, as 8 of level 9's are. The level ends when the
	// others are taken.
	HiddenBombs int
	// BombsNeeded, if set, is how many bombs end the level: the others
	// are there to be taken for their points, as JM's level 7's top
	// four are (LVL_BOMBS_LEFT 12 of 16). 0 is all of them.
	BombsNeeded int
	// BombPoints is what each bomb is worth; 0 is 100.
	BombPoints int
	// Second, if set, is the screen the level can go on to (hazard.Opener),
	// its name, bonus, backdrop, start and outfit this one's: the bombs left
	// carry over to it, and a life lost there ends the level. Both have
	// AtariPlayer.
	Second *Level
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
	// AtariPlayer, if set, has the Atari 800 Jumpman's player on the
	// level, which must be drawn in pixels.
	AtariPlayer *AtariPlayer
	// Variants, if set, are what the level can be, by the lives the
	// game comes to it with (For), as JM's level 25 has three mazes. The rest is
	// then the one a new game's lives give (Cartridge.StartLives): what those who
	// don't ask for a variant see.
	Variants []Variant
}

// Variant is one of a level's, for a game that comes to it with up to UpTo lives,
// the one in play counted; 0 is any number.
type Variant struct {
	UpTo  int
	Level Level
}

// Lives are how many lives a game gives: Start, the one in play counted, and
// another each time the score passes a multiple of ExtraEvery. Icons is how many
// spare lives the status panel shows, a "+" after them if there are more; with 0
// it's Jumpman Junior's, 12 and no "+".
type Lives struct {
	Start      int `json:"start"`
	ExtraEvery int `json:"extra_every"`
	Icons      int `json:"icons,omitempty"`
}

// PanelLives is the panel's places for spare lives.
const PanelLives = 12

// Jumpman Junior's.
var juniorLives = Lives{Start: 4, ExtraEvery: 7500}

// check says what's wrong with a cartridge's lives.
func (l *Lives) check() error {
	if l.Start < 1 || l.Start > 9 {
		return fmt.Errorf(`"start" is %d: it should be 1-9`, l.Start)
	}
	if l.ExtraEvery < 1000 || l.ExtraEvery > 999999 {
		return fmt.Errorf(`"extra_every" is %d: it should be 1000-999999`, l.ExtraEvery)
	}
	if l.Icons < 0 || l.Icons >= PanelLives {
		return fmt.Errorf(`"icons" is %d: it should be 1-%d, or left out`, l.Icons, PanelLives-1)
	}
	return nil
}

func (c *Cartridge) lives() Lives {
	if c.Lives == nil {
		return juniorLives
	}
	return *c.Lives
}

// StartLives is how many lives a game starts with, the one in play counted.
func (c *Cartridge) StartLives() int { return c.lives().Start }

// ExtraLifeEvery is the points from one extra life to the next.
func (c *Cartridge) ExtraLifeEvery() int { return c.lives().ExtraEvery }

// LifeIcons is the most spare lives the status panel shows, and whether a "+"
// after them says there are more.
func (c *Cartridge) LifeIcons() (most int, plus bool) {
	if n := c.lives().Icons; n > 0 {
		return n, true
	}
	return PanelLives, false
}

// For is the level as a game that comes to it with lives, the one in play
// counted, has it: l itself unless it has variants. With 0, the last player to
// play the level before having lost it, it's the first.
func (l *Level) For(lives int) *Level {
	for i := range l.Variants {
		if v := &l.Variants[i]; v.UpTo == 0 || lives <= v.UpTo {
			return &v.Level
		}
	}
	return l
}

// EachLevel calls f with each level a player can meet, a level's variants each
// in place of it and a second screen after its first, and what to call it:
// "level 3", "level 25, variant 2", "level 30, second screen".
func (c *Cartridge) EachLevel(each func(where string, l *Level)) {
	f := func(where string, l *Level) {
		each(where, l)
		if l.Second != nil {
			each(where+", second screen", l.Second)
		}
	}
	for i := range c.Levels {
		l, where := &c.Levels[i], fmt.Sprintf("level %d", i+1)
		if len(l.Variants) == 0 {
			f(where, l)
		}
		for k := range l.Variants {
			f(fmt.Sprintf("%s, variant %d", where, k+1), &l.Variants[k].Level)
		}
	}
}

// AtariPlayer is what a level tells the Atari 800 Jumpman's player: the
// player's X at its ladders (LVL_LADDER_X) and at the ropes that carry them
// down (LVL_SLIDE_X), each used from a step either side too. That player
// has all of that game's rules of movement, its walk, jumps, climbs, ropes
// and falls, whatever the cartridge's Rules, and touches the shapes as that
// game has them (pixel.Touch). The level's bullets are that game's too
// (hazard.AtariBullets), up to 4.
type AtariPlayer struct {
	Ladders []int `json:"ladders"`
	Ropes   []int `json:"ropes"`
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
	h := hazard.Level{Map: l.Map, Pixels: l.Shapes}
	for _, b := range l.Bombs {
		h.Bombs = append(h.Bombs, hazard.Cell{Row: b.Row, Col: b.Col})
	}
	return h
}

// Hardware is how the level, if it's drawn in pixels, measures against
// the ColecoVision's limits (pixel.Check): ok is false for a tile map,
// which is the original's own tiles. The sprites that could share a line
// are the player, the bullets and the hazards'.
func (l *Level) Hardware() (r pixel.Report, ok bool) {
	if l.Shapes == nil {
		return r, false
	}
	return pixel.Check(l.Shapes, 1+l.Bullets+int(l.Sprites.Count)), true
}

// Report is the cartridge's hardware report: each level drawn in pixels,
// how it measures against the ColecoVision's limits. It warns, and
// refuses nothing.
func (c *Cartridge) Report() string {
	var b strings.Builder
	c.EachLevel(func(where string, l *Level) {
		r, ok := l.Hardware()
		if !ok {
			return
		}
		fmt.Fprintf(&b, "%s, %s:\n", where, strings.TrimPrefix(l.Name.Chars, nameBlock))
		for _, line := range strings.Split(strings.TrimSuffix(r.String(), "\n"), "\n") {
			fmt.Fprintf(&b, "  %s\n", line)
		}
	})
	if b.Len() == 0 {
		return "no level is drawn in pixels: the tile maps are the original's own tiles\n"
	}
	return b.String()
}

// Warnings are the limits the cartridge's levels drawn in pixels go
// past, a line each, saying which level.
func (c *Cartridge) Warnings() []string {
	var out []string
	c.EachLevel(func(where string, l *Level) {
		if r, ok := l.Hardware(); ok {
			for _, w := range r.Warnings() {
				out = append(out, fmt.Sprintf("%s: %s", where, w))
			}
		}
	})
	return out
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

// JumpmanJunior is the original game, with its own routines for its levels. The
// player isn't offered it: Jumpman Junior Remade, the same as a file, is what's
// played (Default), under the same title. It's the reference the tests compare that and the engine with.
var JumpmanJunior = &Cartridge{Title: "JUMPMAN JUNIOR", Year: 1984, Levels: Levels(data.Levels[:]), SoundSet: soundset.JMJ, Original: true}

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

// defaultFile is Default's file: Jumpman Junior Remade.
const defaultFile = "cartridges/jumpman-junior-remade.json"

// Default is the cartridge played without the menu when none is named.
func Default() *Cartridge { return includedFile(defaultFile) }

// Included are the cartridges that come with the game, those in cartridges/:
// by file name, which puts Jumpman before Jumpman Junior.
func Included() []*Cartridge {
	var cs []*Cartridge
	names, err := fs.Glob(included, "cartridges/*.json")
	if err != nil {
		panic(err)
	}
	for _, name := range names {
		cs = append(cs, includedFile(name))
	}
	return cs
}

// includedFile is the cartridge in the included file name.
func includedFile(name string) *Cartridge {
	b, err := included.ReadFile(name)
	if err != nil {
		panic(err)
	}
	c, err := Parse(b)
	if err != nil {
		panic(fmt.Sprintf("cartridge: the included %s: %v", path.Base(name), err))
	}
	return c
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
