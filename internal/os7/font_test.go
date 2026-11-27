package os7

import (
	"strings"
	"testing"
)

// TestGlyphs checks our font draws every character the BIOS font has,
// each within its 8x8 cell, in only '#' and '.'.
func TestGlyphs(t *testing.T) {
	for c := fontFirst; c < fontFirst+fontChars; c++ {
		art, ok := glyphs[c]
		if !ok {
			t.Errorf("no glyph for %q", rune(c))
			continue
		}
		rows := strings.Fields(art)
		if len(rows) > 8 {
			t.Errorf("%q has %d rows", rune(c), len(rows))
		}
		for _, row := range rows {
			if len(row) != 5 && len(row) != 8 || strings.Trim(row, "#.") != "" {
				t.Errorf("%q has a bad row %q", rune(c), row)
			}
		}
	}
}
