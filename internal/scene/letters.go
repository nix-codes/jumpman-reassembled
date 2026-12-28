package scene

import (
	"errors"
	"fmt"
	"slices"

	"jumpman/internal/screen"
)

// A pixels screen can have letters of its own, wider than the font's, to print
// and to scroll by, as the Atari 800 Jumpman's title has on its bottom line:
//
//	{"letters": {"H": ["##.##", "#####", "##.##"], "I": [".###.", "..#..", ".###."]}}
//	{"print": {"x": 38, "y": 184, "letters": true, "colour": 10, "chars": "HI"}}
//	{"ticker": {"x": 8, "y": 184, "width": 240, "dx": 3, "frames": 2, "text": [{"chars": "HI ", "colour": 10}, {"chars": "HI", "colour": 6}]}}

// Letters are a letters step's: each character's rows, # a pixel and . none,
// all of one size, till the next letters or screen step. A space needn't be
// there: it's blank.
type Letters map[string][]string

// Size is the letters' width and height.
func (l Letters) Size() (width, height int) {
	for _, rows := range l {
		return len(rows[0]), len(rows)
	}
	return 0, 0
}

func (l Letters) check() error {
	names := make([]string, 0, len(l))
	for name := range l {
		names = append(names, name)
	}
	slices.Sort(names)
	width, height := 0, 0
	for i, name := range names {
		if len(name) != 1 || name[0] < ' ' || name[0] > '~' {
			return fmt.Errorf("letter %q: it should be one character", name)
		}
		rows := l[name]
		if i == 0 && len(rows) > 0 {
			width, height = len(rows[0]), len(rows)
		}
		if width < 1 || width > 32 || height < 1 || height > 32 {
			return fmt.Errorf("letter %q is %d by %d pixels: 1-32 each way", name, width, height)
		}
		if len(rows) != height {
			return fmt.Errorf("letter %q has %d rows, and the first %d: they're all of one size", name, len(rows), height)
		}
		for y, row := range rows {
			if len(row) != width {
				return fmt.Errorf("letter %q, row %d is %d pixels, and the first letter's %d", name, y, len(row), width)
			}
			for x := range len(row) {
				if row[x] != '#' && row[x] != '.' {
					return fmt.Errorf("letter %q, row %d, %q: a pixel is # or .", name, y, row)
				}
			}
		}
	}
	return nil
}

// has checks that there are letters, and one for each of chars.
func (l Letters) has(chars string) error {
	if len(l) == 0 {
		return errors.New("there's no letters step before it on its screen")
	}
	for i := range len(chars) {
		if c := chars[i : i+1]; c != " " && l[c] == nil {
			return fmt.Errorf("there's no letter %q", c)
		}
	}
	return nil
}

// Set is whether character c's pixel x, y is set.
func (l Letters) Set(c byte, x, y int) bool {
	rows := l[string(rune(c))]
	return rows != nil && rows[y][x] == '#'
}

// Ticker scrolls its text, in the screen's letters, leftwards through a window
// Width pixels wide at X, Y, and as high as they are, till its last letter has
// come in whole at the right; the scene's animations go on. On its nth frame
// the text has come n*DX/Frames whole pixels in.
// Spaces at its end take it out at the left.
//
// It's Jumpman's title's marquee (TitleMarquee, ScrollTitleStep), which moves a
// colour clock a frame: 3 pixels in 2 frames.
type Ticker struct {
	X      int         `json:"x"`
	Y      int         `json:"y"`
	Width  int         `json:"width"`
	DX     int         `json:"dx"`
	Frames int         `json:"frames"`
	Text   []TickerRun `json:"text"`
}

// TickerRun is a part of a ticker's text in a colour.
type TickerRun struct {
	Chars  string `json:"chars"`
	Colour int    `json:"colour"`
}

func (t Ticker) check(l Letters) error {
	n := 0
	for i, r := range t.Text {
		if r.Chars == "" {
			return fmt.Errorf("part %d of the text has no characters", i+1)
		}
		if err := l.has(r.Chars); err != nil {
			return err
		}
		if r.Colour < 1 || r.Colour > 15 {
			return fmt.Errorf("colour %d: a colour is 1-15", r.Colour)
		}
		n += len(r.Chars)
	}
	if n == 0 {
		return errors.New("the ticker has no text")
	}
	if _, h := l.Size(); t.Width < 1 || t.X < 0 || t.Y < 0 || t.X+t.Width > screen.Width || t.Y+h > screen.Height {
		return fmt.Errorf("a window %d by %d at %d, %d: it should be on the screen, %d by %d pixels", t.Width, h, t.X, t.Y, screen.Width, screen.Height)
	}
	if t.DX < 1 || t.DX > 255 || t.Frames < 1 || t.Frames > 255 {
		return fmt.Errorf("%d pixels every %d frames: 1-255 each", t.DX, t.Frames)
	}
	if f := t.Length(l); f > 65535 {
		return fmt.Errorf("the ticker is %d frames: at most 65535", f)
	}
	return nil
}

// Length is how many frames the ticker takes.
func (t Ticker) Length(l Letters) int {
	w, _ := l.Size()
	n := 0
	for _, r := range t.Text {
		n += len(r.Chars) * w
	}
	return (n*t.Frames + t.DX - 1) / t.DX
}

// In is how many pixels of the text have come in on the ticker's nth frame, from 1.
func (t Ticker) In(n int) int { return n * t.DX / t.Frames }
