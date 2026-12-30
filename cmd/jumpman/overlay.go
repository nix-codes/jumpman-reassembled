package main

import (
	"fmt"
	"image/color"

	"jumpman/internal/cartridge"
	"jumpman/internal/font"
	"jumpman/internal/modern"
	"jumpman/internal/screen"
)

// overlay is the debug menu (F10, with -debug): drawn by the frontend on
// top of the screen, not by the game, which waits while it's open.
type overlay struct {
	open  bool
	item  int  // the selected item: itemLevel or itemResume
	level byte // the level itemLevel shows, 1 to levels
	count byte // the cartridge's levels

	infinite bool // deaths take no lives; kept as the overlay closes
}

const (
	itemLevel = iota // LEVEL < n >: start a new game there
	itemLives        // INFINITE LIVES: on or off
	itemResume
	numItems
)

// menuKey is a key the overlay answers.
type menuKey int

const (
	keyUp menuKey = iota
	keyDown
	keyLeft
	keyRight
	keyOK
	keyClose
)

// show opens the overlay on the level being played, of cart.
func (o *overlay) show(level byte, cart *cartridge.Cartridge) {
	n := byte(len(cart.Levels))
	if level < 1 || level > n {
		level = 1
	}
	*o = overlay{open: true, item: itemLevel, level: level, count: n, infinite: o.infinite}
}

// press answers a key. It returns the level to start a new game at, or 0.
func (o *overlay) press(k menuKey) (goTo byte) {
	switch k {
	case keyUp:
		o.item = (o.item + numItems - 1) % numItems
	case keyDown:
		o.item = (o.item + 1) % numItems
	case keyLeft:
		if o.item == itemLevel {
			o.level = (o.level+o.count-2)%o.count + 1
		}
		o.switchLives()
	case keyRight:
		if o.item == itemLevel {
			o.level = o.level%o.count + 1
		}
		o.switchLives()
	case keyOK:
		if o.item == itemLives {
			o.switchLives()
			return 0
		}
		o.open = false
		if o.item == itemLevel {
			return o.level
		}
	case keyClose:
		o.open = false
	}
	return 0
}

// switchLives turns infinite lives on or off, on that item.
func (o *overlay) switchLives() {
	if o.item == itemLives {
		o.infinite = !o.infinite
	}
}

// The overlay's box, in 8x8 character cells, and its colours.
const (
	boxCol, boxRow   = 4, 7
	boxCols, boxRows = 24, 10
)

var (
	boxColour      = screen.Palette[1] // black
	borderColour   = screen.Palette[15]
	textColour     = screen.Palette[15]
	selectedColour = screen.Palette[11] // light yellow
)

const overlayTitle = "DEBUG"

var overlayHelp = [2]string{"N, P: NEXT, PREVIOUS", "F10: CLOSE"}

func (o *overlay) items() [numItems]string {
	lives := "OFF"
	if o.infinite {
		lives = "ON"
	}
	return [numItems]string{
		itemLevel:  "LEVEL   < " + levelText(o.level) + " >",
		itemLives:  "INFINITE LIVES " + lives,
		itemResume: "RESUME",
	}
}

// modern is the overlay for the modern graphics.
func (o *overlay) modern() *modern.Box {
	items := o.items()
	return &modern.Box{Title: overlayTitle, Items: items[:], Picked: o.item, Help: overlayHelp[:]}
}

// draw paints the overlay onto the screen's pixels.
func (o *overlay) draw(pix []byte) { drawBox(pix, o.modern()) }

// drawBox paints b onto the screen's pixels (RGBA, screen.Width wide): the
// screen dimmed, and the menu in a box over it.
func drawBox(pix []byte, b *modern.Box) {
	for i := 0; i < len(pix); i += 4 {
		pix[i], pix[i+1], pix[i+2] = pix[i]/3, pix[i+1]/3, pix[i+2]/3
	}
	x0, y0 := boxCol*8, boxRow*8
	w, h := boxCols*8, boxRows*8
	for y := y0 - 2; y < y0+h+2; y++ {
		for x := x0 - 2; x < x0+w+2; x++ {
			c := boxColour
			if x < x0-1 || x >= x0+w+1 || y < y0-1 || y >= y0+h+1 {
				c = borderColour
			}
			setPixel(pix, x, y, c)
		}
	}
	text(pix, boxCol+(boxCols-len(b.Title))/2, boxRow+1, b.Title, textColour)
	for i, s := range b.Items {
		c, mark := textColour, "  "
		if i == b.Picked {
			c, mark = selectedColour, "> "
		}
		text(pix, boxCol+1, boxRow+3+i, mark+s, c)
	}
	for i, s := range b.Help {
		text(pix, boxCol+1, boxRow+7+i, s, textColour)
	}
}

func levelText(n byte) string { return fmt.Sprintf("%2d", n) }

// text writes s at character cell col, row, in the game's font.
func text(pix []byte, col, row int, s string, c color.RGBA) {
	for i, ch := range []byte(s) {
		glyph := font.Font[ch&0x7F]
		for y := range 8 {
			for x := range 8 {
				if glyph[y]&(0x80>>x) != 0 {
					setPixel(pix, (col+i)*8+x, row*8+y, c)
				}
			}
		}
	}
}

func setPixel(pix []byte, x, y int, c color.RGBA) {
	if x < 0 || y < 0 || x >= screen.Width || y >= screen.Height {
		return
	}
	i := (y*screen.Width + x) * 4
	pix[i], pix[i+1], pix[i+2], pix[i+3] = c.R, c.G, c.B, 255
}
