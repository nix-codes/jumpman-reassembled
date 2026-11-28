package font

import (
	"strings"
	"testing"

	"jumpman/internal/biosdump"
)

// TestFontRows checks every character's rows are 8 pixels of '#' and
// '.'.
func TestFontRows(t *testing.T) {
	for c := fontFirst; c < fontFirst+fontChars; c++ {
		for y, row := range colecoFont[c] {
			if len(row) != 8 || strings.Trim(row, "#.") != "" {
				t.Errorf("%q row %d is %q", rune(c), y, row)
			}
		}
	}
}

// biosFont is where the font is in the BIOS dump.
const biosFont = 0x158B

// TestFontMatchesBIOS checks the font against the BIOS dump's
// (biosdump.Read).
func TestFontMatchesBIOS(t *testing.T) {
	dump := biosdump.Read(t)
	for c := fontFirst; c < fontFirst+fontChars; c++ {
		want := dump[biosFont+(c-fontFirst)*8:][:8]
		if got := Font[c][:]; string(got) != string(want) {
			t.Errorf("%q is % X, the BIOS's % X", rune(c), got, want)
		}
	}
}
