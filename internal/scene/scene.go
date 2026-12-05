// Package scene is a cartridge's own screens, its title and its ending,
// as scripts: steps run in order, read from the cartridge's file.
//
// A step either sets something up at once (a screen, tiles, text, a
// sound, an animation started), or takes frames (a wait, a walk). In
// the file a step is an object with one key, the step's name:
//
//	{"screen": {"mode": "text", "backdrop": 4}}
//	{"tiles": {"first": 128, "patterns": [["########", ...], ...]}}
//	{"text": {"row": 13, "col": 7, "chars": "{9C} JUMPMAN JUNIOR {9C}"}}
//	{"draw": [{"row": 16, "col": 3, "tiles": "====="}]}
//	{"sound": "title"}
//	{"walk": {"x": 55, "y": 85, "steps": 68}}
//	{"birds": [{"x": 208, "y": 24}, {"x": 224, "y": 16}, {"x": 228, "y": 36}]}
//	{"fires": [{"x": 27, "y": 69}, {"x": 219, "y": 69}]}
//	{"dance": {"x": 123, "y": 117, "moves": [{"first": "jump-right", "ticks": 16, "then": "jump-step"}, ...]}}
//	{"wait": 228}
//
// Animations (birds, fires, dance) go on from the step that starts them
// to the scene's end, a frame of each on each frame of a wait; then
// their sprites go.
//
// Text is the screen's characters: the font's for printable ASCII, and
// any character code as two hex digits in braces ({9C}).
package scene

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"jumpman/internal/data"
	"jumpman/internal/soundset"
)

// Scene is a screen's steps.
type Scene []Step

// Step is one step of a scene: exactly one field is set.
type Step struct {
	Screen *Screen  `json:"screen,omitempty"`
	Tiles  *Tiles   `json:"tiles,omitempty"`
	Text   *Text    `json:"text,omitempty"`
	Draw   []Stroke `json:"draw,omitempty"`
	Sound  string   `json:"sound,omitempty"`
	Walk   *Walk    `json:"walk,omitempty"`
	Birds  []Point  `json:"birds,omitempty"`
	Fires  []Point  `json:"fires,omitempty"`
	Dance  *Dance   `json:"dance,omitempty"`
	Wait   int      `json:"wait,omitempty"`
}

// Screen clears the screen and sets it up in a mode, with its backdrop
// colour.
//
// "text" is Jumpman Junior's title's (TEXT_SCREEN): Graphics I, the
// BIOS's font, characters $00-$7F white and $80-$A7 dark yellow; the
// game's sprite patterns loaded, its sprites at their start.
//
// "tiles" is its ending's: the play screen's characters (the font and
// the game's tiles, which draw draws), in player 1's colours, blank.
type Screen struct {
	Mode     string `json:"mode"`
	Backdrop int    `json:"backdrop"` // a colour, 1-15
}

// Tiles sets the patterns of characters from First on, a pattern being
// 8 rows of 8 pixels, '#' set, '.' clear.
type Tiles struct {
	First    int         `json:"first"`
	Patterns [][8]string `json:"patterns"`
}

// Text writes characters on the screen from a row and column, rightward.
type Text struct {
	Row   int    `json:"row"`
	Col   int    `json:"col"`
	Chars string `json:"chars"`
}

// Walk shows the player standing at X, Y (a sprite position), then
// walking Steps steps right: 2 pixels every 2 frames, as on Jumpman
// Junior's title.
type Walk struct {
	X     int `json:"x"`
	Y     int `json:"y"`
	Steps int `json:"steps"`
}

// Stroke draws tiles, in a level map's characters (data.MapChars),
// from a row and column, rightward, or downward if Down is set.
type Stroke struct {
	Row   int    `json:"row"`
	Col   int    `json:"col"`
	Down  bool   `json:"down,omitempty"`
	Tiles string `json:"tiles"`
}

// Point is a sprite position.
type Point struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// Birds starts Jumpman Junior's ending's three birds (level 12's)
// flying left from their places, a pixel and a flap every 3 frames.
// Fires starts its two fires (level 2's), red, flickering every 3
// frames.
const (
	BirdCount = 3
	FireCount = 2
)

// Dance starts the player dancing from X, Y: each step of Moves runs its
// first move on its first tick and its other move on the others, a tick
// every 4 frames, as in Jumpman Junior's ending.
type Dance struct {
	X     int         `json:"x"`
	Y     int         `json:"y"`
	Moves []DanceStep `json:"moves"`
}

// DanceStep is a step of a dance: Ticks ticks, the first First, the
// others Then, moves named in DanceMoves.
type DanceStep struct {
	First string `json:"first"`
	Ticks int    `json:"ticks"`
	Then  string `json:"then"`
}

// DanceMoves are the moves a dance has, in data.DanceMove's order.
var DanceMoves = []string{
	"jump-right", "jump-left", "jump-step", // start a jump, or a step of it
	"walk-right", "walk-left",
	"bounce-right", "bounce-left", "bounce-down", "bounce-step", // a fall's bounce, or a step of it
	"face-ladder", // the player stands facing away
	"hold",        // nothing: the pose holds
}

// Screen modes.
const (
	ModeText  = "text"
	ModeTiles = "tiles"
)

// The screen's size, in characters.
const (
	Rows = 24
	Cols = 32
)

// Parse reads a scene from its JSON, and checks its steps.
func Parse(b []byte) (Scene, error) {
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	var s Scene
	if err := d.Decode(&s); err != nil {
		return nil, err
	}
	return s, s.Check()
}

// Check reports the first step that's wrong.
func (s Scene) Check() error {
	if len(s) == 0 {
		return errors.New("a scene has at least one step")
	}
	screen := false
	for i, st := range s {
		if err := st.check(screen); err != nil {
			return fmt.Errorf("step %d: %w", i+1, err)
		}
		screen = screen || st.Screen != nil
	}
	return nil
}

func (st Step) check(screen bool) error {
	set := 0
	for _, b := range []bool{st.Screen != nil, st.Tiles != nil, st.Text != nil, st.Draw != nil, st.Sound != "", st.Walk != nil,
		st.Birds != nil, st.Fires != nil, st.Dance != nil, st.Wait != 0} {
		if b {
			set++
		}
	}
	if set != 1 {
		return fmt.Errorf("a step is one of screen, tiles, text, draw, sound, walk, birds, fires, dance or wait: this one has %d", set)
	}
	if st.Screen == nil && !screen {
		return errors.New("the first step that draws or shows something comes after a screen step")
	}
	switch {
	case st.Screen != nil:
		if st.Screen.Mode != ModeText && st.Screen.Mode != ModeTiles {
			return fmt.Errorf("screen mode %q: the modes are %q and %q", st.Screen.Mode, ModeText, ModeTiles)
		}
		if st.Screen.Backdrop < 1 || st.Screen.Backdrop > 15 {
			return fmt.Errorf("backdrop %d: a colour is 1-15", st.Screen.Backdrop)
		}
	case st.Tiles != nil:
		t := st.Tiles
		if t.First < 0 || t.First+len(t.Patterns) > 256 || len(t.Patterns) == 0 {
			return fmt.Errorf("tiles from %d, %d of them: there are 256 characters, 0-255", t.First, len(t.Patterns))
		}
		for i, p := range t.Patterns {
			if _, err := PatternBytes(p); err != nil {
				return fmt.Errorf("tile %d: %w", t.First+i, err)
			}
		}
	case st.Text != nil:
		t := st.Text
		chars, err := Chars(t.Chars)
		if err != nil {
			return err
		}
		if t.Row < 0 || t.Row >= Rows || t.Col < 0 || t.Col+len(chars) > Cols || len(chars) == 0 {
			return fmt.Errorf("text at row %d, column %d, %d characters: the screen is %d rows of %d", t.Row, t.Col, len(chars), Rows, Cols)
		}
	case st.Draw != nil:
		if len(st.Draw) == 0 {
			return errors.New("draw has no strokes")
		}
		for i, s := range st.Draw {
			if err := s.check(); err != nil {
				return fmt.Errorf("stroke %d: %w", i+1, err)
			}
		}
	case st.Birds != nil:
		return points("birds", st.Birds, BirdCount)
	case st.Fires != nil:
		return points("fires", st.Fires, FireCount)
	case st.Dance != nil:
		d := st.Dance
		if err := points("dance", []Point{{d.X, d.Y}}, 1); err != nil {
			return err
		}
		if len(d.Moves) == 0 {
			return errors.New("the dance has no moves")
		}
		for i, m := range d.Moves {
			if m.Ticks < 1 || m.Ticks > 255 {
				return fmt.Errorf("dance step %d: %d ticks: 1-255", i+1, m.Ticks)
			}
			for _, name := range []string{m.First, m.Then} {
				if !slices.Contains(DanceMoves, name) {
					return fmt.Errorf("dance step %d: move %q: the moves are %s", i+1, name, strings.Join(DanceMoves, ", "))
				}
			}
		}
	case st.Sound != "":
		if _, ok := soundset.Named(st.Sound); !ok {
			return fmt.Errorf("sound %q: there are %s", st.Sound, strings.Join(soundset.Names(), ", "))
		}
	case st.Walk != nil:
		w := st.Walk
		if w.X < 0 || w.X > 255 || w.Y < 0 || w.Y > 191 || w.Steps < 0 || w.Steps > 255 {
			return fmt.Errorf("walk from %d, %d, %d steps: X is 0-255, Y 0-191, the steps 0-255", w.X, w.Y, w.Steps)
		}
	case st.Wait < 0 || st.Wait > 65535:
		return fmt.Errorf("wait %d: frames, 1-65535", st.Wait)
	}
	return nil
}

// points checks a step's sprite positions: want of them.
func points(step string, ps []Point, want int) error {
	if len(ps) != want {
		return fmt.Errorf("%s: %d places, want %d", step, len(ps), want)
	}
	for _, p := range ps {
		if p.X < 0 || p.X > 255 || p.Y < 0 || p.Y > 191 {
			return fmt.Errorf("%s at %d, %d: X is 0-255, Y 0-191", step, p.X, p.Y)
		}
	}
	return nil
}

// check checks that a stroke's tiles are map characters, on the screen.
func (s Stroke) check() error {
	if s.Tiles == "" {
		return errors.New(`"tiles" is empty`)
	}
	for i := range len(s.Tiles) {
		if s.Tiles[i] != ' ' && strings.IndexByte(data.MapChars, s.Tiles[i]) < 0 {
			return fmt.Errorf("%q isn't a map character", s.Tiles[i])
		}
	}
	endRow, endCol := s.Row, s.Col+len(s.Tiles)-1
	if s.Down {
		endRow, endCol = s.Row+len(s.Tiles)-1, s.Col
	}
	if s.Row < 0 || s.Col < 0 || endRow >= Rows || endCol >= Cols {
		return fmt.Errorf("from row %d, column %d it goes off the screen", s.Row, s.Col)
	}
	return nil
}

// Chars are text's character codes: {XX} is code XX, in hex.
func Chars(text string) ([]byte, error) {
	var b []byte
	for i := 0; i < len(text); i++ {
		c := text[i]
		switch {
		case c == '{':
			end := strings.IndexByte(text[i:], '}')
			if end != 3 {
				return nil, fmt.Errorf("text %q: a { starts a character code, two hex digits and }", text)
			}
			n, err := strconv.ParseUint(text[i+1:i+3], 16, 8)
			if err != nil {
				return nil, fmt.Errorf("text %q: %q isn't a character code in hex", text, text[i:i+4])
			}
			b = append(b, byte(n))
			i += 3
		case c < 0x20 || c > 0x7E:
			return nil, fmt.Errorf("text %q: write character $%02X as {%02X}", text, c, c)
		default:
			b = append(b, c)
		}
	}
	return b, nil
}

// TextOf is chars as a step's text: {XX} for those that aren't printable
// ASCII, or are {.
func TextOf(chars []byte) string {
	var b strings.Builder
	for _, c := range chars {
		if c < 0x20 || c > 0x7E || c == '{' {
			fmt.Fprintf(&b, "{%02X}", c)
		} else {
			b.WriteByte(c)
		}
	}
	return b.String()
}

// PatternBytes is a pattern as the video chip takes it.
func PatternBytes(p [8]string) ([]byte, error) {
	b := make([]byte, 8)
	for r, row := range p {
		if len(row) != 8 {
			return nil, fmt.Errorf("row %d, %q, isn't 8 pixels", r, row)
		}
		for i := range 8 {
			switch row[i] {
			case '#':
				b[r] |= 0x80 >> i
			case '.':
			default:
				return nil, fmt.Errorf("row %d, %q: a pixel is '#' or '.'", r, row)
			}
		}
	}
	return b, nil
}

// PatternOf is pattern bytes b as a step's pattern.
func PatternOf(b []byte) [8]string {
	var p [8]string
	for r := range 8 {
		var row [8]byte
		for i := range 8 {
			row[i] = '.'
			if b[r]&(0x80>>i) != 0 {
				row[i] = '#'
			}
		}
		p[r] = string(row[:])
	}
	return p
}
