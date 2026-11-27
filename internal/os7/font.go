package os7

import (
	"fmt"

	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

// The BIOS font covers character codes $1D-$7C: $1D is the copyright
// sign, $1E-$1F the two halves of a trademark sign, then ASCII from the
// space.
const (
	fontFirst = 0x1D
	fontChars = 0x60
)

// Font is the font LoadASCII puts in the pattern table, indexed by
// character code. By default it's a stand-in drawn from Go's basic font
// (the BIOS's font is Coleco's); UseBIOSFont swaps in the real one.
var Font = standInFont()

// biosFont is where the font is in the BIOS dump.
const biosFont = 0x158B

// UseBIOSFont takes the font from an 8 KB BIOS dump.
func UseBIOSFont(dump []byte) error {
	if len(dump) != 0x2000 {
		return fmt.Errorf("BIOS dump is %d bytes, want 8192", len(dump))
	}
	for c := fontFirst; c < fontFirst+fontChars; c++ {
		copy(Font[c][:], dump[biosFont+(c-fontFirst)*8:])
	}
	return nil
}

// LoadASCII ($1F7F) puts the font in the pattern table at the
// characters' codes, and a blank pattern at 0.
func (b *BIOS) LoadASCII() {
	var src []byte
	for c := fontFirst; c < fontFirst+fontChars; c++ {
		src = append(src, Font[c][:]...)
	}
	b.PutVRAM(PatternTable, fontFirst, fontChars, src)
	b.PutVRAM(PatternTable, 0, 1, Font[' '][:])
}

// standInFont squeezes Go's 7x13 basic font into 8x8 cells by keeping
// the capital letters' rows and dropping one near the bottom, as
// coleco-reveng's stand-in does, and draws the three symbols by hand.
func standInFont() (font [128][8]byte) {
	f := basicfont.Face7x13
	const capTop, skip = 2, 9 // first row of a capital; row dropped to fit 9 into 8
	for r := rune(0x20); r < fontFirst+fontChars; r++ {
		dr, mask, mp, _, ok := f.Glyph(fixed.P(0, f.Ascent), r)
		if !ok {
			continue
		}
		for row := range 8 {
			y := capTop + row
			if y >= skip {
				y++
			}
			var bits byte
			for x := range 8 {
				px, py := x-dr.Min.X, y-dr.Min.Y
				if px < 0 || py < 0 || px >= dr.Dx() || py >= dr.Dy() {
					continue
				}
				if _, _, _, a := mask.At(mp.X+px, mp.Y+py).RGBA(); a > 0x8000 {
					bits |= 0x80 >> x
				}
			}
			font[r][row] = bits
		}
	}
	font[0x1D] = [8]byte{0x3C, 0x42, 0x99, 0xA1, 0xA1, 0x99, 0x42, 0x3C} // (C)
	font[0x1E] = [8]byte{0x00, 0x7C, 0x10, 0x10, 0x10, 0x00, 0x00, 0x00} // T of TM
	font[0x1F] = [8]byte{0x00, 0x44, 0x6C, 0x54, 0x44, 0x00, 0x00, 0x00} // M of TM
	return font
}
