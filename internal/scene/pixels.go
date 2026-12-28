package scene

import (
	"errors"
	"fmt"
	"slices"

	"jumpman/internal/pixel"
	"jumpman/internal/screen"
)

// A pixels screen (ModePixels) has a colour for each of its 256 by 192
// pixels, as the levels drawn in pixels have, for the Atari 800 Jumpman's
// screens, which the tiles' two colours a line can't show. It has steps of
// its own, those here, the letters' (letters.go) and the player's (player.go), and none of the tiles' but
// path, sound, wait, key and skip:
//
//	{"screen": {"mode": "pixels", "backdrop": 1}}
//	{"hues": {"colour": "6", "shown": "D4FDAEC7", "frames": 8}}
//	{"shapes": {"art": {"girder": {"pixels": ["CCCCCC", "C..CC.", "CCCCCC"]}}, "draw": [{"shape": "girder", "x": 14, "y": 78, "count": 38, "dx": 6}]}}
//	{"fill": {"x": 0, "y": 174, "width": 256, "height": 1, "colour": 13}}
//	{"print": {"x": 26, "y": 176, "advance": 6, "colour": 14, "chars": "(C) 1983"}}

// Shapes draws a level's shapes on the play area, the screen's first 176
// lines: "art" and "draw" as a level's "shapes" have them (package
// cartridge), but that a colour is only a colour.
type Shapes struct {
	Art  map[string]pixel.FileShape `json:"art"`
	Draw []pixel.FileStamp          `json:"draw"`
}

// Stamps are what a shapes step draws, in order.
func (s Shapes) Stamps() ([]pixel.Stamp, error) {
	names := make([]string, 0, len(s.Art))
	for name := range s.Art {
		names = append(names, name)
	}
	slices.Sort(names)
	shapes := map[string]*pixel.Shape{}
	for _, name := range names {
		sh, err := s.Art[name].Shape(name)
		if err != nil {
			return nil, fmt.Errorf("shape %q: %w", name, err)
		}
		shapes[name] = sh
	}
	if len(s.Draw) == 0 {
		return nil, errors.New(`shapes has nothing to "draw"`)
	}
	var out []pixel.Stamp
	for i, f := range s.Draw {
		st, err := f.Stamp(shapes)
		if err != nil {
			return nil, fmt.Errorf("stamp %d: %w", i+1, err)
		}
		out = append(out, st)
	}
	return out, nil
}

// Fill draws a block of a colour; 0 clears it.
type Fill struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
	Colour int `json:"colour"`
}

func (f Fill) check() error {
	if f.Width < 1 || f.Height < 1 || f.X < 0 || f.Y < 0 || f.X+f.Width > screen.Width || f.Y+f.Height > screen.Height {
		return fmt.Errorf("a block %d by %d at %d, %d: it should be on the screen, %d by %d pixels", f.Width, f.Height, f.X, f.Y, screen.Width, screen.Height)
	}
	if f.Colour < 0 || f.Colour > 15 {
		return fmt.Errorf("colour %d: a colour is 1-15, or 0 to clear", f.Colour)
	}
	return nil
}

// Print writes text in the font at any pixel, over what's there: X, Y is
// the first character's top left, and each is Advance pixels right of the
// last: 8 (if left out), or fewer, down to 6, for narrow text, as ASCII's
// characters are 5 wide, or little more. With Letters it's in the screen's
// letters (letters.go), each as far from the last as they're wide.
type Print struct {
	X       int    `json:"x"`
	Y       int    `json:"y"`
	Advance int    `json:"advance,omitempty"`
	Letters bool   `json:"letters,omitempty"`
	Colour  int    `json:"colour"`
	Chars   string `json:"chars"`
}

// Step is how far apart the characters are.
func (p Print) Step() int {
	if p.Advance == 0 {
		return 8
	}
	return p.Advance
}

func (p Print) check(l Letters) error {
	if p.Letters {
		return p.checkLetters(l)
	}
	chars, err := Chars(p.Chars)
	if err != nil {
		return err
	}
	if len(chars) == 0 {
		return errors.New("print has no characters")
	}
	if i := slices.IndexFunc(chars, func(c byte) bool { return c >= 0x80 }); i >= 0 {
		return fmt.Errorf("character $%02X isn't in the font", chars[i])
	}
	if p.Step() < 6 || p.Step() > 8 {
		return fmt.Errorf(`"advance" is %d: it should be 6-8`, p.Advance)
	}
	if p.X < 0 || p.Y < 0 || p.X+len(chars)*p.Step() > screen.Width || p.Y+8 > screen.Height {
		return fmt.Errorf("%d characters from %d, %d go off the screen, %d by %d pixels", len(chars), p.X, p.Y, screen.Width, screen.Height)
	}
	if p.Colour < 1 || p.Colour > 15 {
		return fmt.Errorf("colour %d: a colour is 1-15", p.Colour)
	}
	return nil
}

func (p Print) checkLetters(l Letters) error {
	if p.Chars == "" {
		return errors.New("print has no characters")
	}
	if p.Advance != 0 {
		return errors.New(`"advance" is for the font: letters are as far apart as they're wide`)
	}
	if err := l.has(p.Chars); err != nil {
		return err
	}
	if w, h := l.Size(); p.X < 0 || p.Y < 0 || p.X+len(p.Chars)*w > screen.Width || p.Y+h > screen.Height {
		return fmt.Errorf("%d letters from %d, %d go off the screen, %d by %d pixels", len(p.Chars), p.X, p.Y, screen.Width, screen.Height)
	}
	if p.Colour < 1 || p.Colour > 15 {
		return fmt.Errorf("colour %d: a colour is 1-15", p.Colour)
	}
	return nil
}

// Hues shows what's drawn in Colour, before or after, in each of Shown's
// colours in turn, hex digits, the next every Frames frames, to the scene's
// end: the Atari 800 Jumpman's cycling colour (CycleColor).
type Hues struct {
	Colour string `json:"colour"`
	Shown  string `json:"shown"`
	Frames int    `json:"frames"`
}

func (h Hues) check() error {
	if pixel.HexColour(h.Colour) < 1 {
		return fmt.Errorf(`"colour" is %q: it should be a hex digit 1-F`, h.Colour)
	}
	if h.Shown == "" {
		return errors.New(`"shown" has no colours`)
	}
	for i := range len(h.Shown) {
		if pixel.HexColour(h.Shown[i:i+1]) < 1 {
			return fmt.Errorf(`"shown" colour %d is %q: it should be a hex digit 1-F`, i+1, h.Shown[i:i+1])
		}
	}
	if h.Frames < 1 || h.Frames > 255 {
		return fmt.Errorf("a colour every %d frames: 1-255", h.Frames)
	}
	return nil
}

// checkPixels checks that a step is one its screen has, and, if it's a
// pixels screen's own, the step; l are the letters the screen has.
func (st Step) checkPixels(mode string, l Letters) error {
	own := st.Shapes != nil || st.Fill != nil || st.Print != nil || st.Hues != nil || st.Letters != nil || st.Ticker != nil ||
		st.Player != nil || st.Poses != nil || st.Jolt != nil || st.Lower != nil
	any := st.Screen != nil || st.Path != nil || st.Sound != "" || st.Wait != 0 || st.Key != nil || st.Skip || st.Tops != nil || st.Again
	switch {
	case own && mode != ModePixels:
		return fmt.Errorf("shapes, fill, print, hues, letters, ticker, player, poses, jolt and lower are for a screen of mode %q", ModePixels)
	case !own && !any && mode == ModePixels:
		return fmt.Errorf("a screen of mode %q has only the steps shapes, fill, print, hues, letters, ticker, player, poses, jolt, lower, path, sound, wait, key, skip, high_scores and again", ModePixels)
	case st.Shapes != nil:
		_, err := st.Shapes.Stamps()
		return err
	case st.Fill != nil:
		return st.Fill.check()
	case st.Print != nil:
		return st.Print.check(l)
	case st.Hues != nil:
		return st.Hues.check()
	case st.Letters != nil:
		if len(st.Letters) == 0 {
			return errors.New("letters has none")
		}
		return st.Letters.check()
	case st.Ticker != nil:
		return st.Ticker.check(l)
	}
	return nil
}
