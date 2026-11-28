package main

import (
	"fmt"
	"image/color"

	"jumpman/internal/cartridge"
	"jumpman/internal/screen"
)

// cartMenu is the menu that picks the cartridge to play, shown at
// start-up and on Escape during play. The frontend draws it: the game
// isn't running while it's open.
type cartMenu struct {
	carts []*cartridge.Cartridge
	item  int // the cartridge selected
	top   int // the first cartridge shown, when they don't all fit
}

// The menu's layout, in 8x8 character cells: each cartridge takes three
// rows, its title, its number of levels and a gap.
const (
	cartTitleRow = 3
	cartListRow  = 6
	cartShown    = 5 // cartridges shown at once
	cartHelpRow  = 21
)

var dimColour = screen.Palette[14] // grey

// press answers a key. It returns the cartridge to play, or nil.
func (c *cartMenu) press(k menuKey) *cartridge.Cartridge {
	n := len(c.carts)
	switch k {
	case keyUp, keyLeft:
		c.item = (c.item + n - 1) % n
	case keyDown, keyRight:
		c.item = (c.item + 1) % n
	case keyOK:
		return c.carts[c.item]
	}
	if c.item < c.top {
		c.top = c.item
	}
	if c.item >= c.top+cartShown {
		c.top = c.item - cartShown + 1
	}
	return nil
}

// draw paints the menu over the whole screen.
func (c *cartMenu) draw(pix []byte) {
	for i := 0; i < len(pix); i += 4 {
		pix[i], pix[i+1], pix[i+2], pix[i+3] = boxColour.R, boxColour.G, boxColour.B, 255
	}
	centre(pix, cartTitleRow, "CHOOSE A CARTRIDGE", textColour)
	for i := c.top; i < min(len(c.carts), c.top+cartShown); i++ {
		row := cartListRow + 3*(i-c.top)
		colour, mark := textColour, "  "
		if i == c.item {
			colour, mark = selectedColour, "> "
		}
		cart := c.carts[i]
		text(pix, 1, row, mark+cart.Title, colour)
		levels := fmt.Sprintf("%d LEVELS", len(cart.Levels))
		if len(cart.Levels) == 1 {
			levels = "1 LEVEL"
		}
		text(pix, 3, row+1, levels, dimColour)
	}
	if c.top > 0 {
		text(pix, 30, cartListRow, "^", dimColour)
	}
	if c.top+cartShown < len(c.carts) {
		text(pix, 30, cartListRow+3*cartShown-3, "v", dimColour)
	}
	centre(pix, cartHelpRow, "ARROWS CHOOSE, ENTER PLAYS", textColour)
	centre(pix, cartHelpRow+1, "ESCAPE COMES BACK HERE", dimColour)
}

// centre writes s centred on row.
func centre(pix []byte, row int, s string, c color.RGBA) {
	text(pix, (32-len(s))/2, row, s, c)
}
