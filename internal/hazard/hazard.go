// Package hazard is the things a cartridge's levels can have besides
// their map: birds, the wind, and others to come. Each kind is
// registered by name, and a level file lists its hazards by kind, with
// that kind's settings:
//
//	"hazards": [{"kind": "birds", "count": 3}, {"kind": "wind"}]
//
// The game makes each level's hazards afresh as the level starts, and
// calls them at the points of play their interface has. They are new
// code, modelled on the original levels' routines, which only the
// built-in Jumpman Junior runs.
//
// To add a kind: write a type that implements Hazard (and any of the
// optional interfaces it needs), and Register it from an init function,
// with a function that reads its settings. HAZARDS.md, at the project's
// root, is the guide, with patrol.go as its example.
package hazard

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"

	"jumpman/internal/data"
	"jumpman/internal/pixel"
	"jumpman/internal/screen"
	"jumpman/internal/sound"
	"jumpman/internal/soundset"
)

// Hazard is a thing on a level: it moves on the game's ticks, shows
// sprites, and can kill the player.
type Hazard interface {
	// Sprites is how many sprites it shows: the slots Draw is given.
	Sprites() int
	// Start: the level starts, for a player's turn.
	Start(w World)
	// Tick: a game-speed tick of play (the player's speed setting sets
	// how often they come).
	Tick(w World)
	// Draw writes its sprites' attributes into s, Sprites() of them.
	Draw(s []screen.Sprite)
	// Touches reports whether it touches the player, at sprite
	// position x, y: the player falls.
	Touches(x, y byte) bool
}

// Restarter is a Hazard that does something when the player starts the
// level again, after losing a life.
type Restarter interface {
	Restart(w World)
}

// Quieter is a Hazard with sounds that go on until it ends them
// (soundset.Held): it ends them as the player's fall reaches the bottom,
// before the death tune, and with Rules.NoEndPause before a level's end tune.
type Quieter interface {
	Quiet(w World)
}

// BombToucher is a Hazard that does something when the player touches a
// bomb, before it's taken (and before its event is drawn).
type BombToucher interface {
	BombTouched(w World)
}

// BombTaker is a Hazard that does something when the player takes a
// bomb: the one at row, col of the map.
type BombTaker interface {
	BombTaken(w World, row, col int)
}

// Ladder is a Hazard whose sprites are ladders the player can climb, at
// columns (player X positions) that it gives as the level is read. While
// the level has one, the video chip's sprite collision flag counts as
// touching a ladder, as on level 3: so any two sprites touching do.
type Ladder interface {
	LadderColumns() []byte
}

// Floor is a Hazard whose pictures hold the player up as a girder does, on a
// level with the Atari's player: Floor is asked every frame, after Frame, for
// where the last frame showed them. A player whose body they touch they lift,
// as girders do.
type Floor interface {
	Floor() []Footing
}

// Footing is a picture to stand on, as World.TouchesPlayer's, with its
// top-left corner at screen X, Y.
type Footing struct {
	Art  []string
	X, Y int
}

// Carrier is a Hazard with a ladder that moves, on a level with the Atari's
// player. Carry is asked every frame, after Frame and before the player's
// move: whether they're on it, which counts as touching a ladder with their
// body, and how many colour clocks it takes them across in this frame. Column
// is the player's X on it, where they can climb it, once ok.
type Carrier interface {
	Carry() (on bool, clocks int)
	Column() (x int, ok bool)
}

// Pusher is a Hazard that can take the joystick from the player: as it's
// read, Push returns a direction (input.StickUp, StickRight, StickLeft,
// or a mix) to hold with fire, so the player jumps that way, or 0 to
// leave it to them. It's asked whenever the joystick is read: on each
// tick when the player isn't jumping or falling, and as a jump lands.
type Pusher interface {
	Push(w World) byte
}

// Freezer is a Hazard that can freeze the player: while Frozen, asked as
// Pusher's Push is and before it, the joystick does nothing. A jump goes on,
// and so do ropes, slopes and falls.
type Freezer interface {
	Frozen() bool
}

// Shooter is a Hazard that takes the fire button: while a level has one,
// fire never jumps (the stick still walks and climbs), and on each tick,
// before the hazards' Ticks, Shoot gets the joystick: its direction bits
// (input.StickUp, StickRight, StickDown, StickLeft) and whether fire is
// held. It's asked whatever the player is doing, falling too.
type Shooter interface {
	Shoot(w World, stick byte, fire bool)
}

// SideShooter is a Hazard that takes the fire button while the joystick is
// held to a side (World.Joystick, which it reads itself): fire doesn't jump
// that way then, and with the stick up, down or let go it does what it always does.
type SideShooter interface {
	ShootsAside()
}

// Dotter is a Hazard that shows dots besides its sprites, as the Atari's
// bullets are: over the playfield, under all the sprites.
type Dotter interface {
	Dots() []screen.Dot
}

// Jumper is a Hazard that does something when the player jumps: Jumped
// comes after the jump's first step, whatever they jump from, and for
// the jumps hazards make them take too.
type Jumper interface {
	Jumped(w World)
}

// BombHolder is a Hazard that holds bombs of its own, not the level's:
// Bombs are added to the bombs left as the level starts, and taken with
// World.DefuseBomb. A level drawn in pixels with one can have no
// "bombs".
type BombHolder interface {
	Bombs() int
}

// Framer is a Hazard that does something on every frame of play (60 a
// second), whatever the game's speed: animations, mostly.
type Framer interface {
	Frame(w World)
}

// LateFramer is a Hazard that does something at the end of every frame of play,
// after the player's move, on a level with the Atari's player. Not in the
// frame a death begins: what moves after the player there stands still by then.
type LateFramer interface {
	LateFrame(w World)
}

// DeadFramer is a Hazard that does something on every frame between a death
// and the next life, when nothing else moves. It's also called as the player
// appears in the level's first life, before any Frame, and on a level with
// the Atari's player while the tune of its end plays.
type DeadFramer interface {
	DeadFrame(w World, p DeadPhase)
}

// Waker is a DeadFramer whose touch on the dead player sets the Atari's bullets
// going too, as in that game: Wakes, asked after each DeadFrame, is whether it
// touched the player in it.
type Waker interface {
	Wakes() bool
}

// Opener is a Hazard that opens the level's second screen ("second_screen"),
// which it must have: Opened, asked before every frame of play, is whether it
// has, and OpensAfter how many of the level's bombs are taken by then at the least.
type Opener interface {
	Opened() bool
	OpensAfter() int
}

// DeadPhase is how far a DeadFrame is from the next life.
type DeadPhase int

const (
	Lying     DeadPhase = iota // the player lies dead
	Appearing                  // they appear at the start
	Alive                      // the frame the next life begins with
	Ended                      // the last bomb is taken, and the level's end plays its tune
)

// waking is what sets the Atari 800 Jumpman's hazards going while the player
// is dead: a touch makes the player's state falling there, not dead. Past a
// player lying dead that's until their next tick, every other frame, which
// puts it back; once one has touched a player appearing, until the life
// starts, and once one has touched the player after the last bomb, until the
// level's end is over. The zero value is a life's.
type waking struct {
	on    bool
	lying int // frames lying dead
}

// dead is a DeadFrame's, with whether something touches the player: whether
// the hazards go on this frame, and whether it has the player's tick.
func (k *waking) dead(w World, touch bool, p DeadPhase) (on, tick bool) {
	k.on = k.on || touch || p == Alive
	on = k.on
	switch p {
	case Ended:
		tick = w.PlayerMoves()
	case Lying:
		if k.lying++; k.lying%2 == 0 {
			k.on, tick = false, true
		}
	}
	return on, tick
}

// Level is what a hazard is told of its level as it's made: its
// playfield, and where its bombs are. A level drawn as a map has Map, the
// play area in data.MapChars, and Pixels nil. A level drawn in pixels has
// Pixels, its shapes and where they're stamped, and Map blank. Bombs are
// the map cells their tiles are in, or their shapes' centres are.
type Level struct {
	Map    [data.MapRows]string
	Pixels *pixel.Level
	Bombs  []Cell
}

// Cell is a place on the map.
type Cell struct {
	Row int `json:"row"`
	Col int `json:"col"`
}

// HasBomb reports whether the level has a bomb at c.
func (l Level) HasBomb(c Cell) bool { return slices.Contains(l.Bombs, c) }

// PixelBomb is the cell of the bomb at x, y (its shape's top-left
// corner, as the level's "bombs" have it) on a level drawn in pixels: the
// cell BombTaken is told. ok is false if there's no bomb there, or if
// another bomb is in the same cell, so that the two couldn't be told
// apart.
func (l Level) PixelBomb(x, y int) (c Cell, ok bool) {
	if l.Pixels == nil {
		return c, false
	}
	i := slices.IndexFunc(l.Pixels.Bombs, func(b pixel.Bomb) bool { return b.X == x && b.Y == y })
	if i < 0 || i >= len(l.Bombs) {
		return c, false
	}
	c = l.Bombs[i]
	n := 0
	for _, o := range l.Bombs {
		if o == c {
			n++
		}
	}
	return c, n == 1
}

// Shape is the level's shape called name, on a level drawn in pixels;
// nil if there's none.
func (l Level) Shape(name string) *pixel.Shape {
	if l.Pixels == nil {
		return nil
	}
	for _, sh := range l.Pixels.Shapes {
		if sh.Name == name {
			return sh
		}
	}
	return nil
}

// World is what a hazard can see and do of the game.
type World interface {
	// Random is a random byte, from the game's random numbers: the
	// same input plays the same game. It steps them 7 times, as the
	// original's RANDOM_7 does; QuickRandom steps them once.
	Random() byte
	QuickRandom() byte
	// Player is where the player is, as a sprite position.
	Player() (x, y byte)
	// PlayerAt is Player, as numbers: a Y above the screen's top is
	// negative, and so is the X of an Atari player off its left edge.
	PlayerAt() (x, y int)
	// PlayerPicture is which of pixel.AtariFigure's pictures the player is
	// in, from 1: Jumpman Junior's player's as the nearest, 1 if none is.
	PlayerPicture() int
	// TouchesPlayer reports whether art, a picture with a # for each of its
	// pixels, a colour clock of the Atari's wide (a pixel and a half) and a
	// line high, touches the player with its top-left corner at screen x, y:
	// a pixel of the body, on a level with the Atari's player; their
	// outline's box, on others.
	TouchesPlayer(art []string, x, y int) bool
	// BulletTouches reports whether one of the level's bullets, as the last
	// frame showed them, touches the player: only on a level with the Atari's
	// player (AtariBullets).
	BulletTouches() bool
	// HazardWakes reports whether one of the level's hazards touches the dead
	// player and sets the bullets going (Waker).
	HazardWakes() bool
	// TouchesField reports whether art, a picture as TouchesPlayer's,
	// touches anything of the playfield, whatever its kind, with its
	// top-left corner at screen x, y. On a level with the Atari's player it
	// goes by the shapes' "touch", as they do.
	TouchesField(art []string, x, y int) bool
	// Joystick is the player's joystick: which way it points, -1, 0 or 1
	// across and down, and whether fire is held.
	Joystick() (dx, dy int, fire bool)
	// PlayerMoves reports whether the player moves in this frame, after the
	// hazards' Frame: on a game-speed tick, or while they fall on a step of
	// the fall, which has a pace of its own, or as a level with the Atari's
	// player ends (Ended) on every 9th: they stand still, but their ticks go on.
	PlayerMoves() bool
	// PlayerFalling reports whether the player is falling to their death.
	PlayerFalling() bool
	// ColourPlayer shows the whole player in colour c, 0-15, until it's
	// called again: 0 can't be seen. -1 gives them the level's own colours
	// back, which they start each level with.
	ColourPlayer(c int)
	// Speed is the player's speed: frames between game-speed ticks, 1-8.
	Speed() int
	// MovePlayer moves the player by dx, dy pixels (wrapping at the
	// screen's edges, as sprite positions do).
	MovePlayer(dx, dy int)
	// PlacePlayer puts the player at sprite position x, y.
	PlacePlayer(x, y byte)
	// SpritesTouching reports whether two sprites touched on the last
	// frame: the video chip's collision flag. Any two count, the
	// player's or not.
	SpritesTouching() bool
	// Solid reports whether the map is something to stand on (a girder
	// or a ladder: green or dark blue) at pixel x or x+1 of line y, as
	// sprite positions.
	Solid(x, y byte) bool
	// PlaySound plays event e's sounds, as the cartridge's sound set
	// has them. A kind's events have JMJ's sounds (soundset.Songs): the
	// original's (data.Sounds), or its own (AddSound).
	PlaySound(e soundset.Event)
	// PlaySoundAt plays event e's sounds, which follow height
	// (soundset.Context.Height).
	PlaySoundAt(e soundset.Event, height byte)
	// AddScore adds points to the player's score, and shows it.
	AddScore(points int)
	// Score is the player's score.
	Score() int
	// TakeScore takes points off the player's score, down to 0, and shows it.
	// Points that gave an extra life don't give it again.
	TakeScore(points int)
	// DrawShape stamps the level's shape name (its "art") at x, y,
	// the shape's top-left corner, into the playfield: on screen at
	// once, and touched as the level's own shapes are. Only on a level
	// drawn in pixels, with that shape (checked by the kind, as it's
	// made): otherwise it does nothing.
	DrawShape(name string, x, y int)
	// EraseShape takes the level's shape name off at x, y: its pixels
	// (all but its '.'s) set to 0, as a stamp's "erase" does. Like
	// DrawShape, only on a level drawn in pixels, with that shape.
	EraseShape(name string, x, y int)
	// DrawOverlay and EraseOverlay are DrawShape and EraseShape over the
	// playfield instead of in it: the shape stays where it is as the
	// playfield jolts, and nothing touches it (use TouchesPlayer).
	DrawOverlay(name string, x, y int)
	EraseOverlay(name string, x, y int)
	// OverlayBehind puts what DrawOverlay drew behind the playfield, or
	// over it again, as it is when a level starts.
	OverlayBehind(behind bool)
	// LowerField moves w pixels by h lines of the playfield, from screen x,
	// y, by lines down, over what's there, and leaves the lines at its top
	// empty. Only on a level drawn in pixels.
	LowerField(x, y, w, h, by int)
	// DefuseBomb counts one of a BombHolder's bombs as taken: the bomb's
	// sound, 100 points, and one bomb fewer left; the last ends the level.
	DefuseBomb()
	// Pixel is the colour of the playfield's pixel at screen x, y, on a
	// level drawn in pixels: what the player would touch there. 0 off
	// the play area, or on a level drawn in tiles.
	Pixel(x, y int) byte
}

// sounds are the kinds' own sounds, numbered on from data.Sounds.
var sounds []sound.Song

// AddSound adds a kind's own sound to the game's table, after the
// original's, and returns its number for soundset.Songs. Call it as
// the package's variables are set up, so the numbers are the same every
// run. A sound goes in one of the driver's 7 areas, as the original's
// do; one in an area another sound of the same level uses cuts it off.
func AddSound(s sound.Song) int {
	sounds = append(sounds, s)
	return len(data.Sounds) + len(sounds)
}

// Sounds are the kinds' own sounds, in the order AddSound numbered
// them: the game appends them to its sound table.
func Sounds() []sound.Song { return sounds }

// Kind is a kind of hazard.
type Kind struct {
	Name string
	// New makes a hazard of this kind from its settings, for level:
	// decode them with Decode. It returns an error that says what's
	// wrong with them, if anything is.
	New func(settings []byte, level Level) (Hazard, error)
	// Slots are the sprite patterns its hazards draw with, numbered in
	// 4s: the original's, or its own.
	Slots []byte
	// Sprites are its own patterns, by slot: loaded over the original's
	// as a level with it starts. They go in slots $A4-$FC, where the
	// original keeps its levels' own sprites, so a level can't have it
	// and a kind that draws with the original's patterns there.
	Sprites map[byte]data.Sprite
	// Sounds are the sound events its hazards play: a cartridge's sound
	// table keeps the sounds they need.
	Sounds []soundset.Event
}

// Slots a kind's own sprites can go in: the original's levels' sprites,
// and the one slot it leaves empty ($A4). Below are the player's and the
// game's own, needed on every level.
const (
	FirstLevelSlot = 0xA4
	LastLevelSlot  = 0xFC
)

var kinds = map[string]Kind{}

// Register adds a kind. Call it from an init function.
func Register(k Kind) {
	if _, ok := kinds[k.Name]; ok {
		panic("hazard: " + k.Name + " registered twice")
	}
	for slot := range k.Sprites {
		if slot%4 != 0 || slot < FirstLevelSlot || slot > LastLevelSlot || !slices.Contains(k.Slots, slot) {
			panic(fmt.Sprintf("hazard: %s's sprite in slot $%02X: it should be one of its Slots, $%02X-$%02X in 4s", k.Name, slot, FirstLevelSlot, LastLevelSlot))
		}
	}
	kinds[k.Name] = k
}

// Kinds are the names of the registered kinds, sorted.
func Kinds() []string {
	names := make([]string, 0, len(kinds))
	for name := range kinds {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// Config is a hazard as a level file has it: its kind and settings, the
// JSON object.
type Config struct {
	Kind string
	JSON json.RawMessage
}

// Parse reads a hazard's JSON object, checks its settings for level, and
// returns it, with how many sprites it shows.
func Parse(object []byte, level Level) (Config, int, error) {
	var head struct {
		Kind string `json:"kind"`
	}
	if err := json.Unmarshal(object, &head); err != nil {
		return Config{}, 0, err
	}
	if head.Kind == "" {
		return Config{}, 0, errors.New(`"kind" is missing`)
	}
	c := Config{Kind: head.Kind, JSON: slices.Clone(object)}
	h, err := c.New(level)
	if err != nil {
		return Config{}, 0, err
	}
	return c, h.Sprites(), nil
}

// New makes the hazard for level, with its starting state.
func (c Config) New(level Level) (Hazard, error) {
	k, ok := kinds[c.Kind]
	if !ok {
		return nil, fmt.Errorf("there's no hazard of kind %q (the kinds are %v)", c.Kind, Kinds())
	}
	h, err := k.New(c.JSON, level)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", c.Kind, err)
	}
	return h, nil
}

// Sprites are the hazard's own sprite patterns, by slot, loaded as its
// level starts.
func (c Config) Sprites() map[byte]data.Sprite { return kinds[c.Kind].Sprites }

// Sounds are the sound events the hazard plays.
func (c Config) Sounds() []soundset.Event { return kinds[c.Kind].Sounds }

// CheckSprites reports a level's hazards whose own sprites would replace
// patterns another kind of them draws with.
func CheckSprites(hazards []Config) error {
	for i, c := range hazards {
		for j, o := range hazards {
			if o.Kind == c.Kind {
				continue
			}
			for _, slot := range kinds[o.Kind].Slots {
				if _, ok := c.Sprites()[slot]; ok {
					return fmt.Errorf("hazard %d (%s) has its own sprite in slot $%02X, which hazard %d (%s) draws with: a level can't have both", i+1, c.Kind, slot, j+1, o.Kind)
				}
			}
		}
	}
	return nil
}

// MarshalJSON writes the hazard's object, as it was read.
func (c Config) MarshalJSON() ([]byte, error) { return c.JSON, nil }

// Decode reads a hazard's settings into v, a pointer to a struct with
// JSON field tags. A field that v doesn't have is an error, except
// "kind".
func Decode(settings []byte, v any) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(settings, &fields); err != nil {
		return err
	}
	delete(fields, "kind")
	rest, err := json.Marshal(fields)
	if err != nil {
		return err
	}
	d := json.NewDecoder(bytes.NewReader(rest))
	d.DisallowUnknownFields()
	return d.Decode(v)
}

// Hits reports whether a player at sprite position x, y is within
// hitbox of sprite s: closer than Below if the player is below it (or
// level), Above if above, and so on. A sprite with the early clock bit
// set, drawn off the left edge, doesn't hit. (The original's HIT_TEST,
// for one sprite.)
func Hits(hitbox data.Hitbox, x, y byte, s screen.Sprite) bool {
	if s.Colour&screen.EarlyClock != 0 {
		return false
	}
	if y >= s.Y {
		if y-s.Y >= hitbox.Below {
			return false
		}
	} else if s.Y-y >= hitbox.Above {
		return false
	}
	if x >= s.X {
		return x-s.X < hitbox.Right
	}
	return s.X-x < hitbox.Left
}
