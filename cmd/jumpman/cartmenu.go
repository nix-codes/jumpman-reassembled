package main

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"

	"jumpman/internal/cartridge"
	"jumpman/internal/modern"
	"jumpman/internal/screen"
)

// cartMenu is the menu that picks the cartridge to play, shown at
// start-up and on Escape during play. The frontend draws it: the game
// isn't running while it's open.
type cartMenu struct {
	carts []*cartridge.Cartridge
	item  int // the cartridge selected
	top   int // the first cartridge shown, when they don't all fit

	// problem is why the last game stopped, if it stopped on an error:
	// shown in place of the project's name until a cartridge is picked.
	problem string
}

// The menu's layout, in 8x8 character cells: each cartridge takes three
// rows, its title, its number of levels and a gap.
const (
	cartTitleRow = 1 // or the problem's rows, 0-2
	cartAboutRow = 3
	cartListRow  = 6
	cartShown    = 3 // cartridges shown at once
	cartByRow    = 16
	cartHelpRow  = 21
)

var (
	dimColour     = screen.Palette[14] // grey
	problemColour = screen.Palette[9]  // light red
)

// problemLines is the first line of a game's error as the menu shows
// it: in capitals, as the font has them (others as '?'), wrapped at
// spaces into at most 3 rows of 32.
func problemLines(err string) []string {
	first, _, _ := strings.Cut(err, "\n")
	b := []byte(strings.ToUpper(first))
	for i, c := range b {
		if c < ' ' || c > '_' {
			b[i] = '?'
		}
	}
	var lines []string
	line := ""
	for _, word := range strings.Fields(string(b)) {
		for len(word) > 32 { // a word longer than a row is cut
			lines, line = appendLine(lines, line), ""
			lines, word = append(lines, word[:32]), word[32:]
		}
		if line != "" && len(line)+1+len(word) > 32 {
			lines, line = append(lines, line), ""
		}
		if line != "" {
			line += " "
		}
		line += word
	}
	lines = appendLine(lines, line)
	return lines[:min(len(lines), 3)]
}

// appendLine appends line to lines, unless it's empty.
func appendLine(lines []string, line string) []string {
	if line == "" {
		return lines
	}
	return append(lines, line)
}

// press answers a key. It returns the cartridge to play, or nil.
func (c *cartMenu) press(k menuKey) *cartridge.Cartridge {
	n := len(c.carts)
	switch k {
	case keyUp, keyLeft:
		c.item = (c.item + n - 1) % n
	case keyDown, keyRight:
		c.item = (c.item + 1) % n
	case keyOK:
		c.problem = ""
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

// projectName is the name of the whole, whose cartridges are the games:
// the window's title, and in capitals the menu's.
const projectName = "Jumpman Reassembled"

// cartAbout says what it is, under the name.
const cartAbout = "2 CLASSICS, 42 LEVELS, REBUILT"

// cartCredit says whose work it is, above the help.
var cartCredit = []string{"ORIGINAL GAMES BY RANDY GLOVER", "PORTED TO PC AND ENHANCED BY", "NICKY RAMONE, 2026"}

// cartHelp is the menu's help, whose first line says what F9 changes to: the
// modern graphics, or the original's if those show.
func cartHelp(modern bool) []string {
	f9 := "F9: MODERN GRAPHICS AND SOUND"
	if modern {
		f9 = "F9: ORIGINAL GRAPHICS AND SOUND"
	}
	return []string{f9, "ARROWS CHOOSE, ENTER PLAYS", "ESCAPE COMES BACK HERE"}
}

// levelsText is how many levels cart has.
func levelsText(cart *cartridge.Cartridge) string {
	if len(cart.Levels) == 1 {
		return "1 LEVEL"
	}
	return fmt.Sprintf("%d LEVELS", len(cart.Levels))
}

// yearText is the year of cart's game, or "".
func yearText(cart *cartridge.Cartridge) string {
	if cart.Year == 0 {
		return ""
	}
	return strconv.Itoa(cart.Year)
}

// modern is the menu for the modern graphics.
func (c *cartMenu) modern() modern.Carts {
	end := min(len(c.carts), c.top+cartShown)
	show := modern.Carts{Heading: strings.ToUpper(projectName), About: cartAbout, Picked: c.item - c.top, Above: c.top > 0, Below: end < len(c.carts), Credit: cartCredit, Help: cartHelp(true)}
	if c.problem != "" {
		show.Problem = problemLines(c.problem)
	}
	for _, cart := range c.carts[c.top:end] {
		show.Items = append(show.Items, modern.CartItem{Cart: cart, Name: cart.Title, Year: yearText(cart), Notes: levelsText(cart)})
	}
	return show
}

// draw paints the menu over the whole screen.
func (c *cartMenu) draw(pix []byte) {
	for i := 0; i < len(pix); i += 4 {
		pix[i], pix[i+1], pix[i+2], pix[i+3] = boxColour.R, boxColour.G, boxColour.B, 255
	}
	if c.problem != "" {
		for i, line := range problemLines(c.problem) {
			text(pix, 0, i, line, problemColour)
		}
	} else {
		centre(pix, cartTitleRow, strings.ToUpper(projectName), selectedColour)
	}
	centre(pix, cartAboutRow, cartAbout, textColour)
	for i := c.top; i < min(len(c.carts), c.top+cartShown); i++ {
		row := cartListRow + 3*(i-c.top)
		colour, mark := textColour, "  "
		if i == c.item {
			colour, mark = selectedColour, "> "
		}
		cart := c.carts[i]
		text(pix, 1, row, mark+cart.Title, colour)
		text(pix, 1+len(mark)+len(cart.Title)+1, row, yearText(cart), dimColour)
		text(pix, 3, row+1, levelsText(cart), dimColour)
	}
	if c.top > 0 {
		text(pix, 30, cartListRow, "^", dimColour)
	}
	if c.top+cartShown < len(c.carts) {
		text(pix, 30, cartListRow+3*cartShown-3, "v", dimColour)
	}
	for i, line := range cartCredit {
		centre(pix, cartByRow+i, line, textColour)
	}
	for i, line := range cartHelp(false) {
		colour := dimColour
		if i == 0 {
			colour = textColour
		}
		centre(pix, cartHelpRow+i, line, colour)
	}
}

// centre writes s centred on row.
func centre(pix []byte, row int, s string, c color.RGBA) {
	text(pix, (32-len(s))/2, row, s, c)
}
