package main

import (
	"fmt"
	"strings"
	"testing"

	"jumpman/internal/cartridge"
)

// TestCartMenuTexts: the cartridge menu's lines fit the original's 32
// characters, what it says of the games is so, and its help says what F9
// changes to.
func TestCartMenuTexts(t *testing.T) {
	lines := append([]string{strings.ToUpper(projectName), cartAbout}, cartHelp(false)...)
	lines = append(lines, cartCredit...)
	for _, s := range append(lines, cartHelp(true)...) {
		if len(s) > 32 {
			t.Errorf("%q has %d characters", s, len(s))
		}
	}
	levels := 0
	carts := cartridge.Included()
	for _, c := range carts {
		levels += len(c.Levels)
	}
	if want := fmt.Sprintf("%d LEVELS", levels); len(carts) != 2 || !strings.Contains(cartAbout, want) {
		t.Errorf("%q, of %d cartridges with %s", cartAbout, len(carts), want)
	}
	if s := cartHelp(false)[0]; !strings.Contains(s, "F9: MODERN") {
		t.Errorf("over the original's graphics: %q", s)
	}
	if s := cartHelp(true)[0]; !strings.Contains(s, "F9: ORIGINAL") {
		t.Errorf("over the modern graphics: %q", s)
	}
}
