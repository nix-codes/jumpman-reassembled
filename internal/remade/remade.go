// Package remade builds Jumpman Junior Remade: the original's levels as
// a cartridge, their routines replaced by hazards modelled on them
// (package hazard). cmd/remade writes it to
// internal/cartridge/cartridges/, and the tests check the file there is
// what it builds.
package remade

import (
	"encoding/json"
	"fmt"

	"jumpman/internal/cartridge"
	"jumpman/internal/data"
	"jumpman/internal/hazard"
	"jumpman/internal/scene"
	"jumpman/internal/soundset"
)

// Title is the cartridge's title, the original's, which isn't in the menu.
const Title = "JUMPMAN JUNIOR"

// Year is when the ColecoVision's came out, as its title screen has it. (On the
// Atari 800 and the Commodore 64 Jumpman Junior came out in 1983.)
const Year = 1984

// Path is where the file goes, from the project's root.
const Path = "internal/cartridge/cartridges/jumpman-junior-remade.json"

// remakes are the original's levels that have been remade, in order: the
// level, and its hazards as JSON values, for the original's level data.
var remakes = []struct {
	n       int
	hazards func(l data.Level) []any
	rules   func(l *cartridge.Level)
}{
	{1, nil, nil},
	{2, fires, nil},
	{3, lifts, nil},
	{4, stones, nil},
	{5, nil, nil},
	{6, bars, func(l *cartridge.Level) { l.TouchDraws = []data.Drawing{data.L6Wavy, data.L6Dotted} }}, // L6_BOMB_TOUCHED
	{7, nil, func(l *cartridge.Level) { l.Weave = true }},                                             // WEAVE_BULLETS
	{8, nil, spell},
	{9, nil, func(l *cartridge.Level) { l.Dark, l.HiddenBombs = true, 8 }}, // L9_INIT
	{10, teleporter, nil},
	{11, hatchlings, nil},
	{12, hurricane, nil},
}

// Levels are the cartridge's levels.
func Levels() ([]cartridge.Level, error) {
	var ls []cartridge.Level
	for _, r := range remakes {
		l := cartridge.Level{Level: data.Levels[r.n-1]}
		// What the original's routines did is the hazards' now.
		l.Sprites, l.HitSprites = data.SpriteRange{}, nil
		if r.rules != nil {
			r.rules(&l)
		}
		if r.hazards != nil {
			for _, v := range r.hazards(l.Level) {
				b, err := json.Marshal(v)
				if err != nil {
					return nil, err
				}
				c, _, err := hazard.Parse(b, l.HazardLevel())
				if err != nil {
					return nil, fmt.Errorf("level %d: %w", r.n, err)
				}
				l.Hazards = append(l.Hazards, c)
			}
		}
		ls = append(ls, l)
	}
	return ls, nil
}

// File is the cartridge's file.
func File() ([]byte, error) {
	ls, err := Levels()
	if err != nil {
		return nil, err
	}
	return cartridge.EncodeCartridge(&cartridge.Cartridge{Title: Title, Year: Year, Levels: ls, TitleScreen: TitleScreen(), Ending: Ending(), Modern: cartridge.ModernJunior})
}

// Ending is the original's ending as a scene (CONGRATULATIONS): its
// text and drawing on a blank screen of the play screen's tiles, the
// ending tune, the birds, the fires and the player's dance, for 560
// frames.
func Ending() scene.Scene {
	s := scene.Scene{{Screen: &scene.Screen{Mode: scene.ModeTiles, Backdrop: 4}}}
	for _, t := range data.EndingText {
		s = append(s, scene.Step{Text: &scene.Text{Row: t.Row, Col: t.Col, Chars: scene.TextOf([]byte(t.Chars))}})
	}
	var draw []scene.Stroke
	for _, st := range data.EndingScene {
		draw = append(draw, scene.Stroke(st))
	}
	s = append(s, scene.Step{Draw: draw}, scene.Step{Sound: soundset.Ending.Name})
	points := func(yx []data.YX) []scene.Point {
		var ps []scene.Point
		for _, p := range yx {
			ps = append(ps, scene.Point{X: int(p.X), Y: int(p.Y)})
		}
		return ps
	}
	dance := &scene.Dance{X: 0x7B, Y: 0x75}
	for _, m := range data.EndingMoves {
		dance.Moves = append(dance.Moves, scene.DanceStep{First: scene.DanceMoves[m.First], Ticks: int(m.Ticks), Then: scene.DanceMoves[m.Then]})
	}
	return append(s, scene.Step{Birds: points(data.EndingBirds[:])}, scene.Step{Fires: points(data.EndingFires[:])},
		scene.Step{Dance: dance}, scene.Step{Wait: 560})
}

// TitleScreen is the original's title screen as a scene (START,
// TITLE_SCREEN): a text screen with the title's 64 tiles from $80 and
// its strings, the title tune, the player standing at $37, $55 for 228
// frames, then walking 68 steps right from there 4 times.
func TitleScreen() scene.Scene {
	const x, y = 0x37, 0x55
	s := scene.Scene{{Screen: &scene.Screen{Mode: scene.ModeText, Backdrop: 4}}}
	tiles := &scene.Tiles{First: 0x80}
	b := data.TitleTileBytes()
	for i := 0; i < len(b); i += 8 {
		tiles.Patterns = append(tiles.Patterns, scene.PatternOf(b[i:i+8]))
	}
	s = append(s, scene.Step{Tiles: tiles})
	for _, t := range data.TitleStrings {
		s = append(s, scene.Step{Text: &scene.Text{Row: t.Row, Col: t.Col, Chars: scene.TextOf([]byte(t.Chars))}})
	}
	s = append(s, scene.Step{Sound: soundset.Title.Name},
		scene.Step{Walk: &scene.Walk{X: x, Y: y}},
		scene.Step{Wait: 228})
	for range 4 {
		s = append(s, scene.Step{Walk: &scene.Walk{X: x, Y: y, Steps: 68}})
	}
	return s
}

type cell struct {
	Row int `json:"row"`
	Col int `json:"col"`
}

type point struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// fires: level 2's two fires, moved by each bomb to its places in
// L2_HAZARD_SPOTS (the bombs in their order in BOMB_LISTS). A Y of
// HIDDEN_Y hides a fire: it's left out.
func fires(l data.Level) []any {
	type move struct {
		Bomb cell    `json:"bomb"`
		To   []point `json:"to"`
	}
	v := struct {
		Kind  string `json:"kind"`
		Moves []move `json:"moves"`
	}{Kind: "fires"}
	for i, b := range l.Bombs {
		m := move{Bomb: cell{b.Row, b.Col}}
		for _, p := range data.L2HazardSpots[i] {
			if p.Y != 0xDF {
				m.To = append(m.To, point{int(p.X), int(p.Y)})
			}
		}
		v.Moves = append(v.Moves, m)
	}
	return []any{v}
}

// spell: level 8's letters, EPYX JUMPMAN (L8_LETTERS, by bomb), on the
// panel from row 6, column 15 down.
func spell(l *cartridge.Level) {
	s := &cartridge.Spell{Word: data.L8Letters, Top: 6*32 + 15, Letters: map[int]byte{}}
	for i, b := range l.Bombs {
		s.Letters[b.Pos()] = data.L8Letters[i]
	}
	l.Spell = s
}

// lifts: level 3's two ladders, from their sprites' X (INITIAL_SPRITES
// 12 and 15) and their lowest sprites' Ys in L3_LADDER_YS; the left one
// starts down.
func lifts(data.Level) []any {
	type ladder struct {
		X    int  `json:"x"`
		Y    int  `json:"y"`
		Down bool `json:"down,omitempty"`
	}
	return []any{struct {
		Kind    string   `json:"kind"`
		Ladders []ladder `json:"ladders"`
	}{"lifts", []ladder{
		{int(data.InitialSprites[11].X), int(data.L3LadderYs[2]), true},
		{int(data.InitialSprites[14].X), int(data.L3LadderYs[5]), false},
	}}}
}

// bars: level 6's six bars, at their sprites' Ys (INITIAL_SPRITES
// 20-25).
func bars(data.Level) []any {
	v := struct {
		Kind string `json:"kind"`
		Ys   []int  `json:"ys"`
	}{Kind: "bars"}
	for _, s := range data.InitialSprites[19:25] {
		v.Ys = append(v.Ys, int(s.Y))
	}
	return []any{v}
}

// stones: level 4's four falling objects.
func stones(data.Level) []any {
	return []any{struct {
		Kind  string `json:"kind"`
		Count int    `json:"count"`
	}{"stones", 4}}
}

// teleporter: level 10's marker, in its places in L10_MARKER_SPOTS.
func teleporter(data.Level) []any {
	v := struct {
		Kind  string  `json:"kind"`
		Spots []point `json:"spots"`
	}{Kind: "teleporter"}
	for _, p := range data.L10MarkerSpots {
		v.Spots = append(v.Spots, point{int(p.X), int(p.Y)})
	}
	return []any{v}
}

// hatchlings: level 11's hatch and chaser.
func hatchlings(data.Level) []any {
	return []any{struct {
		Kind string `json:"kind"`
	}{"hatchlings"}}
}

// hurricane: level 12's birds and wind.
func hurricane(data.Level) []any {
	return []any{
		struct {
			Kind  string `json:"kind"`
			Count int    `json:"count"`
		}{"birds", 3},
		struct {
			Kind string `json:"kind"`
		}{"wind"},
	}
}
