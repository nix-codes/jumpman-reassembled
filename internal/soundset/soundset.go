// Package soundset says which sounds the game makes for what happens in
// it. The game plays events (a jump, a bomb taken, a level's end), not
// sound numbers; a cartridge's sound set decides what each event sounds
// like.
//
// Every event has Jumpman Junior's sounds for it, the ones the original
// plays: JMJ's set changes none of them, so the game sounds, byte for
// byte, as the original. Another set gives the events it changes its own
// sounds, kept after JMJ's in the driver's table; the others keep JMJ's.
package soundset

import (
	"fmt"
	"maps"
	"math"
	"slices"

	"jumpman/internal/sound"
)

// An Event is something the game makes a sound for: a name, which sets
// look it up by, and JMJ's sounds for it.
type Event struct {
	Name string
	JMJ  Sounds
	// Uses are the songs of JMJ's table that JMJ's sounds may play, so
	// that a set's table can keep them (Table).
	Uses []int
}

// Sounds plays an event's sounds.
type Sounds func(c Context)

// Context is what an event's sounds can use of the game.
type Context struct {
	// Play starts sound n of JMJ's table: the original's (data.Sounds),
	// then the hazards' own, numbered from 1.
	Play func(n int)
	// Own starts the set's own sound i (from 0, Set.Songs).
	Own func(i int)
	// Random is the game's next random byte (rand.Next).
	Random func() byte
	// Song is JMJ's song n, and OwnSong the set's own song i, as the
	// game's table holds them: a sound made by code changes its notes as
	// it plays (Hold), as JMJ's falling whistle, sound 32, has its tone
	// set from the player's height.
	Song    func(n int) *sound.Song
	OwnSong func(i int) *sound.Song
	// Height is what the sound follows, for an event played with one:
	// the player's Y (Fall, FallStep), how far a bomb has fallen (the
	// bombs hazard's whistle).
	Height byte
	// Lasts, if not nil, is told how many frames the event's sounds last
	// if that's longer than they're heard: with the rests at their end.
	Lasts func(frames int)
}

// Held is a song for a sound made by code: one note, on channel at
// tone, played again each frame until Release, so that a change Hold
// makes to its tone is heard on the next frame (as JMJ's falling
// whistle, FALL_NOTE, is played).
func Held(area int, channel byte, tone uint16) sound.Song {
	return sound.Song{Area: area, Notes: []sound.Note{
		{Kind: sound.Plain, Channel: channel, Tone: tone, Length: 1},
		{Kind: sound.Repeat},
	}}
}

// Hold sets held song s's tone, and has it go on playing.
func Hold(s *sound.Song, tone uint16) {
	s.Notes[0].Tone = tone
	s.Notes[1].Kind = sound.Repeat
}

// Release ends held song s after its note.
func Release(s *sound.Song) { s.Notes[1].Kind = sound.End }

// PokeyTone is the tone (sound.Note's) closest to a pure tone of
// the Atari's POKEY at frequency divider audf and volume vol (0-15):
// the chip's period is 3.5(audf + 1), the same pitch to within half a
// period, and its attenuation, in 2 dB steps, the nearest the same
// loudness (as cmd/jm-sounds converts JM's sounds).
func PokeyTone(audf, vol byte) uint16 {
	period := (7*(uint16(audf)+1) + 1) / 2
	return uint16(PokeyAttenuation(vol))<<12 | period
}

// PokeyAttenuation is the chip's attenuation nearest POKEY's volume vol.
func PokeyAttenuation(vol byte) byte {
	if vol == 0 {
		return 15
	}
	db := 20 * math.Log10(15/float64(vol))
	return byte(min(15, math.Round(db/2)))
}

// Songs is an event whose sounds are songs of JMJ's table, started
// together.
func Songs(name string, songs ...int) Event {
	return Event{Name: name, Uses: songs, JMJ: func(c Context) {
		for _, n := range songs {
			c.Play(n)
		}
	}}
}

// A Set is a cartridge's sounds.
type Set struct {
	Name string
	// Songs are the set's own sounds, after JMJ's in the driver's table.
	// (Past JMJ's and the hazards', they take the table past the 62
	// sounds the BIOS can number: the Go driver doesn't mind, and a
	// cartridge's ROM numbers only the sounds it plays.)
	Songs []sound.Song
	// Areas is how many sound areas the driver gets: 7, JMJ's, if 0.
	Areas int
	// Events are the sounds of the events the set changes, by name.
	Events map[string]Sounds
	// TuneBeforeAppear makes the player appear once the level-start tune
	// is over, not while it plays.
	TuneBeforeAppear bool
}

// Play plays event e as the set has it: its own sounds, or JMJ's.
func (s *Set) Play(e Event, c Context) {
	if f, ok := s.Events[e.Name]; ok {
		f(c)
		return
	}
	e.JMJ(c)
}

// AreaCount is how many sound areas the driver gets for the set.
func (s *Set) AreaCount() int {
	if s.Areas == 0 {
		return 7
	}
	return s.Areas
}

// Changes reports whether the set has its own sounds for e.
func (s *Set) Changes(e Event) bool {
	_, ok := s.Events[e.Name]
	return ok
}

// JMJ is Jumpman Junior's set: every event as the original plays it.
var JMJ = &Set{Name: "jmj"}

// sets are the sets a cartridge can pick, by name.
var sets = map[string]*Set{JMJ.Name: JMJ, JM.Name: JM}

// Default is the set of a cartridge that doesn't pick one.
const Default = "jmj"

// Lookup returns the set called name.
func Lookup(name string) (*Set, error) {
	s, ok := sets[name]
	if !ok {
		return nil, fmt.Errorf("no sound set %q (there are %v)", name, slices.Sorted(maps.Keys(sets)))
	}
	return s, nil
}

// The events of the game itself, with JMJ's sounds. (Hazards and the
// original's own levels have theirs, by kind and level.)
var (
	Title      = Songs("title", 19, 20, 21)
	LevelStart = Songs("level-start", 11, 12)
	// LevelEnd is one of the four level-end tunes, picked at random: 1+2,
	// 3+4, 5+6 or 7+8.
	LevelEnd = Event{Name: "level-end", Uses: []int{1, 2, 3, 4, 5, 6, 7, 8}, JMJ: func(c Context) {
		tune := int(c.Random()&0x06) + 1
		c.Play(tune)
		c.Play(tune + 1)
	}}
	Death      = Songs("death", 9, 10)
	HighScores = Songs("high-scores", 13, 14)
	TableEnd   = Songs("table-end", 17, 18)
	Ending     = Songs("ending", 15, 16)
	KeyClick   = Songs("key-click", 25) // a key in the menu
	Initial    = Songs("initial", 25)   // a letter of a high score's initials
	Bullet     = Songs("bullet", 22, 23)
	BonusTick  = Songs("bonus-tick", 24)
	LifeBonus  = Songs("life-bonus", 27)
	ExtraLife  = Songs("extra-life", 28)
	Jump       = Songs("jump", 29)
	Land       = Songs("land", 30) // the bounce at the end of a fall
	BombTake   = Songs("bomb", 31)
	// Fall is the fall's start, played with the player's height. JMJ's
	// whistle, sound 32, is built and pitched by the game itself
	// (START_FALL, FALL_PITCH): a set's own fall can have a whistle of
	// its own, following FallStep and ended by FallEnd, which JMJ's
	// sounds leave alone.
	Fall = Songs("fall", 32)
	// FallStep is each step of the fall, bouncing or dropping, played
	// with the player's height before the step.
	FallStep = Event{Name: "fall-step", JMJ: func(Context) {}}
	// FallEnd is the fall reaching the bottom.
	FallEnd = Event{Name: "fall-end", JMJ: func(Context) {}}
	Appear  = Songs("appear", 33)
	Walk    = Songs("walk", 35) // on odd steps
	Climb   = Songs("climb", 36)
)

// The events of a level going on to its second screen, on cartridges with such a
// level only: as it begins, each frame until play goes on, and the end of that.
var (
	Screen     = Songs("screen", 34)
	ScreenStep = Event{Name: "screen-step", JMJ: func(Context) {}}
	ScreenEnd  = Event{Name: "screen-end", JMJ: func(Context) {}}
)

// Screens are those of a second screen.
var Screens = []Event{Screen, ScreenStep, ScreenEnd}

// The events of a cartridge's own menu and its winning screens: the menu
// opens, the next game is picked, and a life turns into points.
var (
	MenuOpen = Songs("menu-open", 25)
	MenuNext = Songs("menu-next", 25)
	WinLife  = Songs("win-life", 27)
)

// Menus are those of a cartridge with a menu of its own.
var Menus = []Event{MenuOpen, MenuNext, WinLife}

// MeltStep is each frame of the screen melting at the Atari 800 Jumpman's game
// over, on a cartridge that has it.
var MeltStep = Event{Name: "melt-step", JMJ: func(Context) {}}

// The events of a cartridge's own scenes, silent but in a set that has them: the
// Atari 800 Jumpman's demo level's (AnimSounds), but the bullet. The fall is only
// its start.
var (
	DemoHum    = Event{Name: "title-anim-1", JMJ: func(Context) {}}
	DemoWarble = Event{Name: "title-anim-2", JMJ: func(Context) {}}
	DemoFall   = Event{Name: "title-fall", JMJ: func(Context) {}}
)

// Scenes are those of scenes.
var Scenes = []Event{DemoHum, DemoWarble, DemoFall}

// Core are the events of the game itself, on any cartridge.
var Core = []Event{
	Title, LevelStart, LevelEnd, Death, HighScores, TableEnd, Ending, KeyClick, Initial,
	Bullet, BonusTick, LifeBonus, ExtraLife, Jump, Land, BombTake, Fall, FallStep, FallEnd, Appear, Walk, Climb,
}

// Named is the event of the game itself (Core), or of scenes, called name.
func Named(name string) (Event, bool) {
	for _, e := range slices.Concat(Core, Scenes) {
		if e.Name == name {
			return e, true
		}
	}
	return Event{}, false
}

// Names are the names of the events Named knows.
func Names() []string {
	var names []string
	for _, e := range slices.Concat(Core, Scenes) {
		names = append(names, e.Name)
	}
	return names
}
