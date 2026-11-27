package os7

// The BIOS font covers character codes $1D-$7C: $1D is the copyright
// sign, $1E-$1F the two halves of a trademark sign, then ASCII from the
// space. It's Coleco's, drawn in font_coleco.go.
const (
	fontFirst = 0x1D
	fontChars = 0x60
)

// Font is the font LoadASCII puts in the pattern table, indexed by
// character code: 8 rows each, one bit per pixel, the leftmost the
// highest.
var Font = encodeFont()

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

// encodeFont turns colecoFont's pixel rows into the bytes the video chip
// takes.
func encodeFont() (font [128][8]byte) {
	for c := fontFirst; c < fontFirst+fontChars; c++ {
		for y, row := range colecoFont[c] {
			for x, px := range row {
				if px == '#' {
					font[c][y] |= 0x80 >> x
				}
			}
		}
	}
	return font
}
