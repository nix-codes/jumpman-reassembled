package cartridge

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"jumpman/internal/data"
	"jumpman/internal/pixel"
	"jumpman/internal/screen"
)

// A level drawn in pixels has "shapes" instead of "map" (never both):
//
//	"shapes": {
//	  "art": {
//	    "girder": {"pixels": ["2222", "2.2.", "2222"]},
//	    "ladder": {"column": "ladder", "pixels": ["4..............4", ...]},
//	    "bomb":   {"pixels": [".88.", "8888", ".88."]}
//	  },
//	  "draw": [{"shape": "girder", "x": 0, "y": 172, "count": 64, "dx": 4}],
//	  "bomb": "bomb",
//	  "bombs": [{"x": 20, "y": 160,
//	             "draw": [{"shape": "girder", "x": 40, "y": 100, "erase": true}]}]
//	}
//
// "art" names the level's shapes, pixel art a row at a time: a hex digit
// is a pixel's colour (0-F, the video chip's), '.' a pixel the shape
// leaves as it is. Colour means what it means on tiles: green (2) is
// stood on, dark blue (4) climbed, dark red (6) carries the player down,
// red (8) is a bomb, so only the bomb shape can have it. A shape with "column" "ladder" or "wavy" can be
// climbed, or carries the player down, where the player is centred on
// it, as the map's ladders and wavy lines.
//
// On a level with "atari_player", "touch" is the shape as the Atari 800's
// Jumpman has it, which is what its player touches (pixel.Touch): the same
// digits, but each a colour clock wide, a pixel and a half, and 2 lines
// high. A ladder there is ["44....44", "44....44", "44444444",
// "44....44"]. Every shape with a colour that means something, or that
// erases (0), needs it; one without is only seen.
//
// "draw" stamps shapes at pixel positions (x, y: the shape's top-left
// corner in screen pixels, the play area being 256 by 176), each "count"
// times (1 if left out), moving "dx", "dy" each time. "erase": true
// takes a shape off instead, setting its pixels to 0. The bombs are all
// drawn with the shape named by "bomb", each at its x, y, and taking one
// draws its own "draw": its event. A bomb with "hidden": true isn't drawn
// as the level starts: another bomb's event draws it, stamping the bomb
// shape at its x, y (as JM's level 8's bombs appear as it's built), and
// until then it can't be taken. Each hidden bomb is drawn by exactly one
// other bomb's event, and an event stamps the bomb shape only where a
// hidden bomb is, so no bomb is drawn twice.
// "bombs" can be empty only if a hazard holds the level's bombs (a
// hazard.BombHolder, as "runaways").
//
// "curtain", on a level with "atari_player", is stamps as "draw"'s, which are
// what's seen and touched as the level starts, instead of "draw" and the bombs.
// Those are behind it, and as the player moves what's around them shows for
// good, 24 pixels by 22 lines, as JM's level 25's mazes do (pixel.Level's
// Curtain):
//
//	"curtain": [{"shape": "curtain", "x": 8, "y": 0, "count": 40, "dx": 6}]
//
// "hide", on a level with "atari_player", is groups of the art's colours, hex
// digits, for the bombs to hide in turn, as in JM's level 28 (pixel.Level's
// Hide). Here the first bomb taken hides the red bombs, the next shows them again
// and hides the green, the third the bombs again; what's hidden is still there,
// and all of it shows as the player falls or is dead, until the next bomb:
//
//	"hide": ["8", "2"]
//
// The tile-only settings ("events", "spell", "touch_draws", "dark")
// can't be used on a level drawn in pixels yet. Hazards can: they're told
// the level in pixels (hazard.Level's Pixels) instead of its map.
type fileShapes struct {
	Art   map[string]fileShape `json:"art"`
	Draw  []fileStamp          `json:"draw"`
	Bomb  string               `json:"bomb"`
	Bombs []fileBomb           `json:"bombs"`
	// Colours shows a colour of the art as another, by hex digit: {"2":
	// "4"} draws green, still stood on, in dark blue.
	Colours map[string]string `json:"colours,omitempty"`
	// Cycle shows a colour of the art in each of a list of colours in
	// turn, the next every "frames" frames (1 if left out): {"colour":
	// "8", "shown": "ADC", "frames": 1} flashes the red bombs through
	// dark yellow, magenta and dark green.
	Cycle *fileCycle `json:"cycle,omitempty"`
	// WideFeet stands the player on green under any of the 6 pixels
	// of their outline's width, not only the middle 4 (pixel.Level's
	// WideFeet): "wide_feet": true.
	WideFeet bool `json:"wide_feet,omitempty"`
	// LadderRails has a ladder's rails hold the player too, not only its
	// rungs (pixel.Level's LadderRails): "ladder_rails": true.
	LadderRails bool `json:"ladder_rails,omitempty"`
	// Curtain hides the level until the player has been there.
	Curtain []fileStamp `json:"curtain,omitempty"`
	// Hide is what the bombs hide in turn.
	Hide []string `json:"hide,omitempty"`
}

type fileCycle struct {
	Colour string `json:"colour"`
	Shown  string `json:"shown"`
	Frames int    `json:"frames,omitempty"`
}

const maxCycle = 256 // colours in a cycle

type fileShape struct {
	Column string   `json:"column,omitempty"`
	Pixels []string `json:"pixels"`
	Touch  []string `json:"touch,omitempty"`
}

type fileStamp struct {
	Shape string `json:"shape"`
	X     int    `json:"x"`
	Y     int    `json:"y"`
	Count int    `json:"count,omitempty"`
	DX    int    `json:"dx,omitempty"`
	DY    int    `json:"dy,omitempty"`
	Erase bool   `json:"erase,omitempty"`
}

type fileBomb struct {
	X      int         `json:"x"`
	Y      int         `json:"y"`
	Hidden bool        `json:"hidden,omitempty"`
	Draw   []fileStamp `json:"draw,omitempty"`
}

const (
	maxShape = 256 // pixels across or down
	maxCount = 255
)

var columnNames = map[string]pixel.Column{"": pixel.NoColumn, "ladder": pixel.Ladder, "wavy": pixel.Wavy}

// level checks the shapes and converts them. The level's bombs (as
// data.Level has them, for their count) are in the tile cells of their
// shapes' centres.
func (fs *fileShapes) level(l *Level) error {
	if len(fs.Art) == 0 {
		return errors.New(`"art" has no shapes`)
	}
	if len(fs.Colours) > 0 {
		shown := new([16]byte)
		for c := range shown {
			shown[c] = byte(c)
		}
		for from, to := range fs.Colours {
			f, t := hexColour(from), hexColour(to)
			if f < 1 || t < 1 {
				return fmt.Errorf(`"colours": %q: %q should be colours, hex digits 1-F`, from, to)
			}
			shown[f] = byte(t)
		}
		l.Shapes.Shown = shown
	}
	if c := fs.Cycle; c != nil {
		cy := &pixel.Cycle{Frames: 1}
		if f := hexColour(c.Colour); f < 1 {
			return fmt.Errorf(`"cycle": "colour" is %q: it should be a colour, a hex digit 1-F`, c.Colour)
		} else {
			cy.Colour = byte(f)
		}
		if len(c.Shown) == 0 || len(c.Shown) > maxCycle {
			return fmt.Errorf(`"cycle": "shown" has %d colours: it should have 1-%d`, len(c.Shown), maxCycle)
		}
		for i := range len(c.Shown) {
			t := hexColour(c.Shown[i : i+1])
			if t < 1 {
				return fmt.Errorf(`"cycle": "shown" colour %d is %q: it should be a hex digit 1-F`, i+1, c.Shown[i:i+1])
			}
			cy.Shown = append(cy.Shown, byte(t))
		}
		if c.Frames < 0 || c.Frames > 255 {
			return fmt.Errorf(`"cycle": "frames" is %d: it should be 1-255`, c.Frames)
		} else if c.Frames != 0 {
			cy.Frames = c.Frames
		}
		l.Shapes.Cycle = cy
	}
	if err := hide(l.Shapes, fs); err != nil {
		return err
	}
	l.Shapes.WideFeet, l.Shapes.LadderRails = fs.WideFeet, fs.LadderRails
	shapes := map[string]*pixel.Shape{}
	names := make([]string, 0, len(fs.Art))
	for name := range fs.Art {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		sh, err := fs.Art[name].shape(name)
		if err != nil {
			return fmt.Errorf("shape %q: %w", name, err)
		}
		shapes[name] = sh
		l.Shapes.Shapes = append(l.Shapes.Shapes, sh)
	}
	stamps := func(where string, fss []fileStamp) ([]pixel.Stamp, error) {
		var out []pixel.Stamp
		for i, f := range fss {
			s, err := f.stamp(shapes)
			if err != nil {
				return nil, fmt.Errorf("%s, stamp %d: %w", where, i+1, err)
			}
			out = append(out, s)
		}
		return out, nil
	}
	var err error
	if l.Shapes.Draw, err = stamps(`"draw"`, fs.Draw); err != nil {
		return err
	}

	bomb, ok := shapes[fs.Bomb]
	switch {
	case fs.Bomb == "":
		return errors.New(`"bomb" is missing: it names the shape bombs are drawn with`)
	case !ok:
		return fmt.Errorf(`"bomb" is %q: there's no such shape in "art"`, fs.Bomb)
	case !slices.ContainsFunc(bomb.Rows, func(r []byte) bool { return slices.Contains(r, 8) }):
		return fmt.Errorf(`the bomb shape %q has no red (8) pixel: it couldn't be touched`, fs.Bomb)
	}
	for _, sh := range l.Shapes.Shapes {
		if sh != bomb && slices.ContainsFunc(sh.Rows, func(r []byte) bool { return slices.Contains(r, 8) }) {
			return fmt.Errorf(`shape %q has red (8) pixels: red is a bomb, and only the bomb shape %q can have it`, sh.Name, fs.Bomb)
		}
	}
	l.Shapes.Bomb = bomb
	if len(fs.Bombs) > maxBombs {
		return fmt.Errorf(`"bombs" has %d bombs: the most is %d`, len(fs.Bombs), maxBombs)
	}
	for i, fb := range fs.Bombs {
		if !inside(bomb, fb.X, fb.Y) {
			return fmt.Errorf("bomb %d at x %d, y %d: its shape goes outside the play area", i+1, fb.X, fb.Y)
		}
		for j := range i {
			o := fs.Bombs[j]
			if fb.X < o.X+bomb.Width() && o.X < fb.X+bomb.Width() && fb.Y < o.Y+bomb.Height() && o.Y < fb.Y+bomb.Height() {
				return fmt.Errorf("bomb %d at x %d, y %d overlaps bomb %d", i+1, fb.X, fb.Y, j+1)
			}
		}
		b := pixel.Bomb{X: fb.X, Y: fb.Y, Hidden: fb.Hidden}
		if b.Event, err = stamps(fmt.Sprintf("bomb %d", i+1), fb.Draw); err != nil {
			return err
		}
		l.Shapes.Bombs = append(l.Shapes.Bombs, b)
		cx, cy := fb.X+bomb.Width()/2, fb.Y+bomb.Height()/2
		l.Bombs = append(l.Bombs, data.Bomb{Row: cy / 8, Col: cx / 8})
	}
	if fs.Curtain != nil {
		if len(fs.Curtain) == 0 {
			return errors.New(`"curtain" is empty`)
		}
		if l.Shapes.Curtain, err = stamps(`"curtain"`, fs.Curtain); err != nil {
			return err
		}
		if slices.ContainsFunc(l.Shapes.Curtain, func(s pixel.Stamp) bool { return s.Shape == bomb }) {
			return errors.New(`"curtain" draws the bomb shape: bombs are behind it`)
		}
	}
	if err := hiddenBombs(l.Shapes); err != nil {
		return err
	}
	for r := range l.Map {
		l.Map[r] = strings.Repeat(" ", 32)
	}
	l.LadderColumns, l.WavyColumns = l.Shapes.Columns()
	return nil
}

// hide sets l's Hide from fs, whose groups are of different colours, none of
// them the cycling one, which would show itself again.
func hide(l *pixel.Level, fs *fileShapes) error {
	if fs.Hide == nil {
		return nil
	}
	if len(fs.Hide) < 2 {
		return fmt.Errorf(`"hide" has %d groups of colours: it should have 2 or more`, len(fs.Hide))
	}
	used := map[byte]bool{}
	for i, digits := range fs.Hide {
		if digits == "" {
			return fmt.Errorf(`"hide": group %d is empty`, i+1)
		}
		var group []byte
		for _, d := range digits {
			c := hexColour(string(d))
			switch {
			case c < 1:
				return fmt.Errorf(`"hide": group %d is %q: it should be colours, hex digits 1-F`, i+1, digits)
			case used[byte(c)]:
				return fmt.Errorf(`"hide" has colour %c twice`, d)
			case l.Cycle != nil && l.Cycle.Colour == byte(c):
				return fmt.Errorf(`"hide" has colour %c, which "cycle" shows`, d)
			}
			used[byte(c)] = true
			group = append(group, byte(c))
		}
		l.Hide = append(l.Hide, group)
	}
	return nil
}

// hiddenBombs checks that each hidden bomb is drawn by exactly one other
// bomb's event, and that events stamp the bomb shape only on hidden
// bombs: a bomb drawn again after it's taken could be taken twice.
func hiddenBombs(l *pixel.Level) error {
	drawnBy := make([]int, len(l.Bombs))
	for i, b := range l.Bombs {
		for _, s := range b.Event {
			if s.Shape != l.Bomb || s.Erase {
				continue
			}
			for _, p := range s.Places() {
				j := slices.IndexFunc(l.Bombs, func(o pixel.Bomb) bool { return o.X == p[0] && o.Y == p[1] })
				switch {
				case j < 0 || !l.Bombs[j].Hidden:
					return fmt.Errorf("bomb %d draws the bomb shape at x %d, y %d, where there's no hidden bomb", i+1, p[0], p[1])
				case j == i:
					return fmt.Errorf("bomb %d draws itself", i+1)
				case drawnBy[j] != 0:
					return fmt.Errorf("hidden bomb %d is drawn by bombs %d and %d: once only", j+1, drawnBy[j], i+1)
				}
				drawnBy[j] = i + 1
			}
		}
	}
	for j, b := range l.Bombs {
		if b.Hidden && drawnBy[j] == 0 {
			return fmt.Errorf("bomb %d is hidden, and no bomb's \"draw\" draws it: it could never be taken", j+1)
		}
	}
	return nil
}

// shape checks a shape's pixel art.
func (f fileShape) shape(name string) (*pixel.Shape, error) {
	col, ok := columnNames[f.Column]
	if !ok {
		return nil, fmt.Errorf(`"column" is %q: it should be "ladder" or "wavy", or left out`, f.Column)
	}
	if len(f.Pixels) == 0 || len(f.Pixels[0]) == 0 {
		return nil, errors.New(`"pixels" is empty`)
	}
	sh := &pixel.Shape{Name: name, Column: col}
	var err error
	if sh.Rows, err = pixelRows(f.Pixels); err != nil {
		return nil, err
	}
	if sh.Touch, err = pixelRows(f.Touch); err != nil {
		return nil, fmt.Errorf(`"touch": %w`, err)
	}
	return sh, nil
}

// pixelRows checks rows of pixels and converts them.
func pixelRows(rows []string) (out [][]byte, err error) {
	if len(rows) > maxShape || len(rows) > 0 && len(rows[0]) > maxShape {
		return nil, fmt.Errorf("it's %d by %d pixels: the most is %d by %d", len(rows[0]), len(rows), maxShape, maxShape)
	}
	for r, row := range rows {
		if len(row) != len(rows[0]) {
			return nil, fmt.Errorf("row %d is %d pixels wide, row 1 %d: they should all be the same", r+1, len(row), len(rows[0]))
		}
		pixels := make([]byte, len(row))
		for c := range len(row) {
			switch ch := row[c]; {
			case ch == '.':
				pixels[c] = pixel.Clear
			case ch >= '0' && ch <= '9':
				pixels[c] = ch - '0'
			case ch >= 'A' && ch <= 'F':
				pixels[c] = ch - 'A' + 10
			default:
				return nil, fmt.Errorf("row %d, pixel %d: %q isn't a colour (0-9, A-F) or '.'", r+1, c+1, ch)
			}
		}
		out = append(out, pixels)
	}
	return out, nil
}

// check checks the player's columns, and that the level's shapes say what
// this player touches.
func (p *AtariPlayer) check(l *pixel.Level) error {
	for _, x := range slices.Concat(p.Ladders, p.Ropes) {
		if x < 0 || x > 255 || x%3 != 0 {
			return fmt.Errorf("a ladder or rope at X %d: it should be 0-255, a whole number of the player's 3-pixel steps", x)
		}
	}
	means := func(row []byte) bool {
		return slices.ContainsFunc(row, func(c byte) bool { return c <= 8 && c%2 == 0 })
	}
	for _, sh := range l.Shapes {
		if sh.Touch == nil && slices.ContainsFunc(sh.Rows, means) {
			return fmt.Errorf(`shape %q has colours the player touches (0, 2, 4, 6 or 8), so it needs "touch"`, sh.Name)
		}
	}
	if !slices.ContainsFunc(l.Bomb.Touch, func(r []byte) bool { return slices.Contains(r, 8) }) {
		return fmt.Errorf(`the bomb shape %q has no red (8) in its "touch": it couldn't be taken`, l.Bomb.Name)
	}
	return nil
}

// stamp checks a stamp: its shape is in shapes, and each copy inside the
// play area.
func (f fileStamp) stamp(shapes map[string]*pixel.Shape) (pixel.Stamp, error) {
	sh, ok := shapes[f.Shape]
	if !ok {
		return pixel.Stamp{}, fmt.Errorf("there's no shape %q in \"art\"", f.Shape)
	}
	count := f.Count
	if count == 0 {
		count = 1
	}
	if count < 0 || count > maxCount {
		return pixel.Stamp{}, fmt.Errorf(`"count" is %d: it should be 1-%d`, f.Count, maxCount)
	}
	s := pixel.Stamp{Shape: sh, X: f.X, Y: f.Y, Count: count, DX: f.DX, DY: f.DY, Erase: f.Erase}
	for i, p := range s.Places() {
		if !inside(sh, p[0], p[1]) {
			return s, fmt.Errorf("copy %d of %q, at x %d, y %d, goes outside the play area", i+1, f.Shape, p[0], p[1])
		}
	}
	return s, nil
}

// inside reports whether sh at x, y is inside the play area.
func inside(sh *pixel.Shape, x, y int) bool {
	return x >= 0 && y >= 0 && x+sh.Width() <= screen.Width && y+sh.Height() <= screen.PlayHeight
}

// hexColour is the colour the hex digit s names, -1 if it isn't one.
func hexColour(s string) int {
	if len(s) != 1 {
		return -1
	}
	return strings.Index("0123456789ABCDEF", strings.ToUpper(s))
}

// encodeRows is rows of pixels as the file has them.
func encodeRows(rows [][]byte) (out []string) {
	for _, row := range rows {
		var b strings.Builder
		for _, c := range row {
			if c == pixel.Clear {
				b.WriteByte('.')
			} else {
				b.WriteByte("0123456789ABCDEF"[c])
			}
		}
		out = append(out, b.String())
	}
	return out
}

// encodeShapes is l's shapes as the file has them.
func encodeShapes(l *pixel.Level) *fileShapes {
	fs := &fileShapes{Art: map[string]fileShape{}, Bomb: l.Bomb.Name, WideFeet: l.WideFeet, LadderRails: l.LadderRails}
	if l.Shown != nil {
		fs.Colours = map[string]string{}
		for c, to := range l.Shown {
			if int(to) != c {
				fs.Colours[string("0123456789ABCDEF"[c])] = string("0123456789ABCDEF"[to])
			}
		}
	}
	if c := l.Cycle; c != nil {
		fc := &fileCycle{Colour: string("0123456789ABCDEF"[c.Colour])}
		for _, t := range c.Shown {
			fc.Shown += string("0123456789ABCDEF"[t])
		}
		if c.Frames != 1 {
			fc.Frames = c.Frames
		}
		fs.Cycle = fc
	}
	for _, group := range l.Hide {
		digits := ""
		for _, c := range group {
			digits += string("0123456789ABCDEF"[c])
		}
		fs.Hide = append(fs.Hide, digits)
	}
	for _, sh := range l.Shapes {
		f := fileShape{}
		for name, c := range columnNames {
			if c == sh.Column {
				f.Column = name
			}
		}
		f.Pixels, f.Touch = encodeRows(sh.Rows), encodeRows(sh.Touch)
		fs.Art[sh.Name] = f
	}
	stamps := func(ss []pixel.Stamp) []fileStamp {
		var out []fileStamp
		for _, s := range ss {
			f := fileStamp{Shape: s.Shape.Name, X: s.X, Y: s.Y, Erase: s.Erase}
			if s.Count != 1 {
				f.Count, f.DX, f.DY = s.Count, s.DX, s.DY
			}
			out = append(out, f)
		}
		return out
	}
	fs.Draw, fs.Curtain = stamps(l.Draw), stamps(l.Curtain)
	for _, b := range l.Bombs {
		fs.Bombs = append(fs.Bombs, fileBomb{X: b.X, Y: b.Y, Hidden: b.Hidden, Draw: stamps(b.Event)})
	}
	return fs
}
