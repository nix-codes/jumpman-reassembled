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
//	{"art": {"x": 98, "y": 49, "first": 168, "colour": 11, "pixels": [".....#...", "....##...", ...]}}
//	{"colours": [{"first": 168, "count": 16, "colour": 6}, {"first": 184, "count": 8, "colour": 15, "background": 5}]}
//	{"slide": {"art": [168, 184], "lines": 22, "frames": 5}}
//	{"marquee": {"row": 23, "first": 208, "colour": 15, "frames": 1, "text": "FEATURING ... 30 LEVELS ..."}}
//	{"path": {"sprite": 4, "first": 224, "frames": 2, "patterns": [["################", ...], ...], "sprites": [[{"to": {"x": 83, "y": 53}, "colour": 6}, {"dx": 0, "dy": 2, "steps": 16, "frames": [4, 5]}, ...], ...]}}
//	{"demo": {"from": {"x": 36, "y": 90}, "speed": 3, "ladders": [60], "input": [{"stick": "right", "until": {"x": 60}}, {"stick": "down", "fire": true, "ticks": 16}, ...]}}
//	{"cycle": {"first": 168, "count": 16, "colours": [6, 4, 15, 12, 10, 1, 9, 11], "frames": 8}}
//	{"wait": 228}
//	{"key": {"ticks": 600}}
//	{"skip": true}
//	{"high_scores": {"frames": 371}}
//	{"again": true}
//
// A key step holds the scene, its animations going on, until a press (a
// fire button or a keypad digit, on either controller), or for its
// ticks if it has them (frames, 0 for no end); a press ends the scene,
// running out goes on to the next step. After a skip step a press ends
// the scene at any of its frames, as Jumpman's SELECT ends its title
// and attract demo wherever they are, for the game-select menu. (* and
// # do what they do anywhere.) The title then goes on to the menu, the
// ending to what comes after it.
//
// A high_scores step shows the cartridge's high scores ("high_scores" in its
// file) for its frames, on a screen of pixels of their own, which takes the
// player and the paths off, as Jumpman's do after its demo (ShowHighScores). An
// again step, the last, starts the scene again from its first, as there, until
// a press: it needs a skip step.
//
// Animations (birds, fires, dance, paths, demo, cycles) go on from the step that starts them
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
	Screen  *Screen  `json:"screen,omitempty"`
	Tiles   *Tiles   `json:"tiles,omitempty"`
	Text    *Text    `json:"text,omitempty"`
	Draw    []Stroke `json:"draw,omitempty"`
	Sound   string   `json:"sound,omitempty"`
	Walk    *Walk    `json:"walk,omitempty"`
	Birds   []Point  `json:"birds,omitempty"`
	Fires   []Point  `json:"fires,omitempty"`
	Dance   *Dance   `json:"dance,omitempty"`
	Art     *Art     `json:"art,omitempty"`
	Colours []Band   `json:"colours,omitempty"`
	Slide   *Slide   `json:"slide,omitempty"`
	Marquee *Marquee `json:"marquee,omitempty"`
	Path    *Path    `json:"path,omitempty"`
	Demo    *Demo    `json:"demo,omitempty"`
	Cycle   *Cycle   `json:"cycle,omitempty"`
	Shapes  *Shapes  `json:"shapes,omitempty"`
	Fill    *Fill    `json:"fill,omitempty"`
	Print   *Print   `json:"print,omitempty"`
	Hues    *Hues    `json:"hues,omitempty"`
	Letters Letters  `json:"letters,omitempty"`
	Ticker  *Ticker  `json:"ticker,omitempty"`
	Player  *Player  `json:"player,omitempty"`
	Poses   []Pose   `json:"poses,omitempty"`
	Jolt    *Jolt    `json:"jolt,omitempty"`
	Lower   *Lower   `json:"lower,omitempty"`
	Wait    int      `json:"wait,omitempty"`
	Key     *Key     `json:"key,omitempty"`
	Skip    bool     `json:"skip,omitempty"`
	Tops    *Tops    `json:"high_scores,omitempty"`
	Again   bool     `json:"again,omitempty"`
}

// Tops shows the cartridge's high scores for Frames frames.
type Tops struct {
	Frames int `json:"frames"`
}

// Key holds the scene until a press, or for Ticks frames (0: until a
// press).
type Key struct {
	Ticks int `json:"ticks"`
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
//
// "pixels" has a colour for each pixel, and steps of its own (pixels.go).
// With KeepPlayer its player (player.go) stays as they are, in a jump too, and
// goes on in what's drawn on it, in front of it again; without, the screen
// takes them off.
type Screen struct {
	Mode       string `json:"mode"`
	Backdrop   int    `json:"backdrop"` // a colour, 1-15
	KeepPlayer bool   `json:"keep_player,omitempty"`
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

// Art draws a picture: Pixels, rows of '#' (set) and '.' (clear), its
// top left at pixel X, Y, in Colour on the backdrop, as Jumpman's title
// draws its pictures (DrawBitmap). Hidden draws it in colour 0, so that
// it's in place but not seen, for a later step to show (Jumpman's
// DrawTitleHidden).
//
// The screen being tiles, the picture is cut into the 8x8 cells its set
// pixels touch (Cells), which become characters First, First+1, and on,
// in reading order; a cell's other pixels are clear, whatever was
// there. Colours are per group of 8 characters, so First is a multiple
// of 8 and the groups the picture's characters are in take its colour.
type Art struct {
	X      int      `json:"x"`
	Y      int      `json:"y"`
	First  int      `json:"first"`
	Colour int      `json:"colour"`
	Hidden bool     `json:"hidden,omitempty"`
	Pixels []string `json:"pixels"`
}

// Band sets the colours of characters First to First+Count-1, whole
// groups of 8: their set pixels Colour, their clear ones Background, 0
// being none (the backdrop shows through). A colours step is a list of
// bands, set at once.
//
// It's Jumpman's title's colour bands (TitleDLI1-5): there, interrupts
// partway down the screen change the colour registers, so that a colour
// of the 4-colour screen is one colour above a line and another below,
// and the background too. The ColecoVision's Graphics I screen has no
// colours by line, only by character, a colour and a background for
// each group of 8 characters: a band is the groups of the characters
// drawn in it, an art step's picture on characters of its own, cut
// where the band changes. Showing a hidden picture (ShowTitleColors
// after DrawTitleHidden) is a band giving its characters their colour.
type Band struct {
	First      int `json:"first"`
	Count      int `json:"count"`
	Colour     int `json:"colour"`
	Background int `json:"background,omitempty"`
}

func (b Band) check() error {
	if b.First%8 != 0 || b.Count%8 != 0 || b.Count == 0 {
		return fmt.Errorf("characters from %d, %d of them: whole colour groups, from a multiple of 8, a multiple of 8 of them", b.First, b.Count)
	}
	if b.First < 0 || b.First+b.Count > 256 {
		return fmt.Errorf("characters from %d, %d of them: there are 256, 0-255", b.First, b.Count)
	}
	if b.Colour < 0 || b.Colour > 15 || b.Background < 0 || b.Background > 15 {
		return fmt.Errorf("colour %d on %d: a colour is 0 (none) to 15", b.Colour, b.Background)
	}
	return nil
}

// Slide moves pictures down the screen a line at a time: Lines lines,
// a line every Frames frames, the animations going on meanwhile. Art
// names the pictures, art steps before it, by their first characters;
// they go together, each on its own characters, as the art step drew
// it, from where it is (after any slide before).
//
// It's Jumpman's title's slide (TitleScrollBitmap, ScrollBitmapStep):
// there a block of the bitmap screen, 16 lines of 18 bytes from line
// 47, is copied down a line every 5 frames, 22 times, and the line it
// left cleared, so that what was drawn in it slides down to lines
// 69-84. On the ColecoVision's tiles a picture moves a pixel by
// redrawing it: each step, the cells it takes a line lower get its
// characters again, from the first, and the cells it has left are
// cleared to character 0, as the screen starts. Lower down it can take
// more cells, so more characters, than where it was drawn (a 16-line
// picture takes 2 rows of cells on a cell's edge, 3 off it): a new
// colour group takes the colours of its first.
type Slide struct {
	Art    []int `json:"art"`
	Lines  int   `json:"lines"`
	Frames int   `json:"frames"`
}

// Marquee scrolls Text through a row of the screen from the right, a
// pixel left every Frames frames, the animations going on meanwhile:
// from the row empty until Text's last character has come in whole at
// the right, 8 pixels a character, so for len(Text)*8*Frames frames.
// The text stays where it ended: spaces at its end take it off the
// screen.
//
// It's Jumpman's title's marquee (TitleMarquee, ScrollTitleStep):
// there the bottom line is fine scrolled (HSCROL) a colour clock a
// frame, a character every 8 frames, and the line moved a character
// left when the fine scroll runs out, MarqueeText's next character
// coming in on the right, the 100 of them once (20 spaces at the end),
// before the title goes on to its demo. The ColecoVision's tiles
// can't scroll by the pixel, so the row's 32 cells become characters
// First to First+31, in that order, and each step their patterns are
// drawn again, the text a pixel further left: the text's characters
// as the font has them when the step starts. A colour is per group of
// 8 characters, so the marquee is one colour, Colour, on the backdrop
// (Jumpman's has its numbers and words in a colour of their own).
type Marquee struct {
	Row    int    `json:"row"`
	First  int    `json:"first"`
	Colour int    `json:"colour"`
	Frames int    `json:"frames"`
	Text   string `json:"text"`
}

// MarqueeCells is how many characters a marquee takes: a row's.
const MarqueeCells = Cols

func (m Marquee) check(arts map[int]Art) error {
	chars, err := Chars(m.Text)
	if err != nil {
		return err
	}
	if len(chars) == 0 {
		return errors.New("the marquee has no text")
	}
	if m.Row < 0 || m.Row >= Rows {
		return fmt.Errorf("row %d: the screen's rows are 0-%d", m.Row, Rows-1)
	}
	if m.First%8 != 0 || m.First < 0 || m.First+MarqueeCells > 256 {
		return fmt.Errorf("first character %d: a multiple of 8, the first of a colour group, and %d characters from it within 0-255", m.First, MarqueeCells)
	}
	if m.Colour < 1 || m.Colour > 15 {
		return fmt.Errorf("colour %d: a colour is 1-15", m.Colour)
	}
	if m.Frames < 1 || m.Frames > 255 {
		return fmt.Errorf("a pixel every %d frames: 1-255", m.Frames)
	}
	if n := len(chars) * 8 * m.Frames; n > 65535 {
		return fmt.Errorf("%d characters, a pixel every %d frames, is %d frames: at most 65535", len(chars), m.Frames, n)
	}
	for g, a := range arts {
		if g < m.First+MarqueeCells && m.First < g+len(a.Cells()) {
			return fmt.Errorf("characters %d-%d, into character %d's picture's", m.First, m.First+MarqueeCells-1, g)
		}
	}
	return nil
}

// Patterns are the marquee's row's patterns, a cell's 8 bytes after
// another's, when it's moved n pixels: the text starts just right of
// the screen, and its characters' patterns are font's (8 bytes each,
// by character code).
func (m Marquee) Patterns(font []byte, n int) []byte {
	chars, _ := Chars(m.Text) // checked
	out := make([]byte, MarqueeCells*8)
	for c := range MarqueeCells {
		for px := range 8 {
			x := c*8 + px - Cols*8 + n // in the text
			if x < 0 || x >= len(chars)*8 {
				continue
			}
			glyph := font[int(chars[x/8])*8:]
			for r := range 8 {
				if glyph[r]&(0x80>>(x%8)) != 0 {
					out[c*8+r] |= 0x80 >> px
				}
			}
		}
	}
	return out
}

// Pixels is how many pixels a marquee moves: its text's, 8 a character.
func (m Marquee) Pixels() int {
	chars, _ := Chars(m.Text)
	return len(chars) * 8
}

// Down is the picture n lines lower.
func (a Art) Down(n int) Art {
	a.Y += n
	return a
}

// MostCells is the most cells the picture takes on its way n lines down.
func (a Art) MostCells(n int) int {
	most := 0
	for i := range n + 1 {
		most = max(most, len(a.Down(i).Cells()))
	}
	return most
}

// Cell is a screen cell a picture takes: its place, in characters, and
// its pattern.
type Cell struct {
	Row, Col int
	Pattern  [8]byte
}

// Cells are the cells a picture's set pixels touch, in reading order.
// The picture is assumed checked: its pixels are '#' and '.'.
func (a Art) Cells() []Cell {
	var cells []Cell
	at := map[[2]int]int{} // row, col: index in cells
	for py, line := range a.Pixels {
		for px := range len(line) {
			if line[px] != '#' {
				continue
			}
			x, y := a.X+px, a.Y+py
			k := [2]int{y / 8, x / 8}
			i, ok := at[k]
			if !ok {
				i = len(cells)
				at[k] = i
				cells = append(cells, Cell{Row: k[0], Col: k[1]})
			}
			cells[i].Pattern[y%8] |= 0x80 >> (x % 8)
		}
	}
	slices.SortStableFunc(cells, func(a, b Cell) int {
		if a.Row != b.Row {
			return a.Row - b.Row
		}
		return a.Col - b.Col
	})
	return cells
}

// check checks a picture: its pixels, that it's on the screen, and its
// characters.
func (a Art) check() error {
	if len(a.Pixels) == 0 || a.Pixels[0] == "" {
		return errors.New("the picture has no pixels")
	}
	set := false
	for r, line := range a.Pixels {
		if len(line) != len(a.Pixels[0]) {
			return fmt.Errorf("picture row %d is %d pixels, row 0 %d: the rows are all as wide", r, len(line), len(a.Pixels[0]))
		}
		if strings.Trim(line, "#.") != "" {
			return fmt.Errorf("picture row %d, %q: a pixel is '#' or '.'", r, line)
		}
		set = set || strings.Contains(line, "#")
	}
	if !set {
		return errors.New("the picture has no set pixels")
	}
	w, h := len(a.Pixels[0]), len(a.Pixels)
	if a.X < 0 || a.Y < 0 || a.X+w > Cols*8 || a.Y+h > Rows*8 {
		return fmt.Errorf("a picture %d by %d at %d, %d goes off the screen, %d by %d pixels", w, h, a.X, a.Y, Cols*8, Rows*8)
	}
	if a.Colour < 1 || a.Colour > 15 {
		return fmt.Errorf("colour %d: a colour is 1-15", a.Colour)
	}
	if a.First%8 != 0 {
		return fmt.Errorf("first character %d: a multiple of 8, the first of a colour group", a.First)
	}
	if n := len(a.Cells()); a.First < 0 || a.First+n > 256 {
		return fmt.Errorf("the picture takes %d characters, from %d: there are 256, 0-255", n, a.First)
	}
	return nil
}

// Screen modes.
const (
	ModeText   = "text"
	ModeTiles  = "tiles"
	ModePixels = "pixels"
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

// HasTops is whether a step shows the high scores.
func (s Scene) HasTops() bool {
	return slices.ContainsFunc(s, func(st Step) bool { return st.Tops != nil })
}

// Plays is whether the scene plays the sound event called name.
func (s Scene) Plays(name string) bool {
	for _, st := range s {
		if st.Sound == name {
			return true
		}
		if st.Path != nil {
			for _, path := range st.Path.Sprites {
				if slices.ContainsFunc(path, func(e PathEntry) bool { return e.Sound == name }) {
					return true
				}
			}
		}
	}
	return false
}

// Check reports the first step that's wrong.
func (s Scene) Check() error {
	if len(s) == 0 {
		return errors.New("a scene has at least one step")
	}
	screen, demo, dance, skip, player, waits := false, false, false, false, false, false
	mode := ""            // the screen's
	var letters Letters   // and its letters
	arts := map[int]Art{} // the pictures drawn so far, by first character, where they are
	for i, st := range s {
		if err := st.check(screen, arts); err != nil {
			return fmt.Errorf("step %d: %w", i+1, err)
		}
		if st.Screen != nil {
			if st.Screen.KeepPlayer && (!player || st.Screen.Mode != ModePixels) {
				return fmt.Errorf(`step %d: "keep_player" is for a screen of mode %q after a player step`, i+1, ModePixels)
			}
			mode, player, letters = st.Screen.Mode, st.Screen.KeepPlayer, nil
		}
		if st.Tops != nil {
			mode, player, letters = ModePixels, false, nil
		}
		if st.Again && (i != len(s)-1 || !skip || !waits) {
			return fmt.Errorf("step %d: again is the last step, with a skip step and a wait before it", i+1)
		}
		waits = waits || st.Wait > 0 || st.Tops != nil
		if err := st.checkPixels(mode, letters); err != nil {
			return fmt.Errorf("step %d: %w", i+1, err)
		}
		if err := st.checkPlayer(player); err != nil {
			return fmt.Errorf("step %d: %w", i+1, err)
		}
		player = player || st.Player != nil
		if st.Letters != nil {
			letters = st.Letters
		}
		if st.Demo != nil {
			if err := st.Demo.check(demo); err != nil {
				return fmt.Errorf("step %d: %w", i+1, err)
			}
			demo = true
		}
		dance = dance || st.Dance != nil
		if demo && dance {
			return fmt.Errorf("step %d: a scene has a dance or a demo, not both: they're both the player", i+1)
		}
		if st.Skip && skip {
			return fmt.Errorf("step %d: a second skip step: a press already ends the scene", i+1)
		}
		skip = skip || st.Skip
		screen = screen || st.Screen != nil
		if st.Art != nil {
			arts[st.Art.First] = *st.Art
		}
		if st.Slide != nil {
			for _, f := range st.Slide.Art {
				arts[f] = arts[f].Down(st.Slide.Lines)
			}
		}
	}
	return nil
}

// check checks a slide: its pictures drawn before it, and on the
// screen and in their characters all the way down, not taking another
// picture's.
func (sl Slide) check(arts map[int]Art) error {
	if len(sl.Art) == 0 {
		return errors.New("the slide has no pictures")
	}
	if sl.Lines < 1 || sl.Lines > Rows*8-1 || sl.Frames < 1 || sl.Frames > 255 {
		return fmt.Errorf("%d lines, a line every %d frames: 1-%d lines, 1-255 frames", sl.Lines, sl.Frames, Rows*8-1)
	}
	for i, f := range sl.Art {
		a, ok := arts[f]
		if !ok {
			return fmt.Errorf("picture %d: no art step before it starts at character %d", i+1, f)
		}
		if slices.Contains(sl.Art[:i], f) {
			return fmt.Errorf("picture %d: character %d's picture is in the slide twice", i+1, f)
		}
		if y := a.Y + len(a.Pixels) + sl.Lines; y > Rows*8 {
			return fmt.Errorf("character %d's picture, %d lines at line %d, slid %d lines goes off the screen, %d lines", f, len(a.Pixels), a.Y, sl.Lines, Rows*8)
		}
		n := a.MostCells(sl.Lines)
		if f+n > 256 {
			return fmt.Errorf("character %d's picture takes up to %d characters on its way down: there are 256, 0-255", f, n)
		}
		for g, b := range arts {
			if g != f && g < f+n && f < g+len(b.Cells()) {
				return fmt.Errorf("character %d's picture takes up to %d characters on its way down, into character %d's picture's", f, n, g)
			}
		}
	}
	return nil
}

func (st Step) check(screen bool, arts map[int]Art) error {
	set := 0
	for _, b := range []bool{st.Screen != nil, st.Tiles != nil, st.Text != nil, st.Draw != nil, st.Sound != "", st.Walk != nil,
		st.Birds != nil, st.Fires != nil, st.Dance != nil, st.Art != nil, st.Colours != nil, st.Slide != nil, st.Marquee != nil, st.Path != nil,
		st.Demo != nil, st.Cycle != nil, st.Shapes != nil, st.Fill != nil, st.Print != nil, st.Hues != nil, st.Letters != nil, st.Ticker != nil,
		st.Player != nil, st.Poses != nil, st.Jolt != nil, st.Lower != nil, st.Wait != 0, st.Key != nil, st.Skip, st.Tops != nil, st.Again} {
		if b {
			set++
		}
	}
	if set != 1 {
		return fmt.Errorf("a step is one of screen, tiles, text, draw, sound, walk, birds, fires, dance, art, colours, slide, marquee, shapes, fill, print, hues, letters, ticker, player, poses, jolt, lower, path, demo, cycle, wait, key, skip, high_scores or again: this one has %d", set)
	}
	if st.Screen == nil && !st.Skip && !screen {
		return errors.New("the first step that draws or shows something comes after a screen step")
	}
	switch {
	case st.Screen != nil:
		if st.Screen.Mode != ModeText && st.Screen.Mode != ModeTiles && st.Screen.Mode != ModePixels {
			return fmt.Errorf("screen mode %q: the modes are %q, %q and %q", st.Screen.Mode, ModeText, ModeTiles, ModePixels)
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
	case st.Art != nil:
		return st.Art.check()
	case st.Slide != nil:
		return st.Slide.check(arts)
	case st.Marquee != nil:
		return st.Marquee.check(arts)
	case st.Path != nil:
		return st.Path.check()
	case st.Cycle != nil:
		return st.Cycle.check()
	case st.Colours != nil:
		if len(st.Colours) == 0 {
			return errors.New("colours has no bands")
		}
		for i, b := range st.Colours {
			if err := b.check(); err != nil {
				return fmt.Errorf("band %d: %w", i+1, err)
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
	case st.Key != nil && (st.Key.Ticks < 0 || st.Key.Ticks > 65535):
		return fmt.Errorf("key for %d ticks: frames, 1-65535, or 0 for until a press", st.Key.Ticks)
	case st.Tops != nil && (st.Tops.Frames < 1 || st.Tops.Frames > 65535):
		return fmt.Errorf("high_scores for %d frames: 1-65535", st.Tops.Frames)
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
