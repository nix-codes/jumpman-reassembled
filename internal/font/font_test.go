package font

import (
	"os"
	"strings"
	"testing"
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

// TestFontMatchesBIOS checks the font against the BIOS dump's, when
// there is one (JUMPMAN_BIOS, or coleco-bios.rom in the project's root).
func TestFontMatchesBIOS(t *testing.T) {
	path := os.Getenv("JUMPMAN_BIOS")
	if path == "" {
		path = "../../coleco-bios.rom"
	}
	dump, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		t.Skipf("no BIOS dump at %s", path)
	}
	if err != nil {
		t.Fatal(err)
	}
	for c := fontFirst; c < fontFirst+fontChars; c++ {
		want := dump[biosFont+(c-fontFirst)*8:][:8]
		if got := Font[c][:]; string(got) != string(want) {
			t.Errorf("%q is % X, the BIOS's % X", rune(c), got, want)
		}
	}
}
