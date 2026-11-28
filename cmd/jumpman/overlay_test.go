package main

import (
	"testing"

	"jumpman/internal/cartridge"
)

func TestOverlayKeys(t *testing.T) {
	var o overlay
	orig := cartridge.JumpmanJunior
	o.show(12, orig)
	if got := o.press(keyRight); got != 0 || o.level != 1 {
		t.Fatalf("right from 12: level %d, goTo %d", o.level, got)
	}
	o.press(keyLeft)
	o.press(keyLeft)
	if o.level != 11 {
		t.Fatalf("left twice from 1: level %d, want 11", o.level)
	}
	if got := o.press(keyOK); got != 11 || o.open {
		t.Fatalf("OK on the level: goTo %d, open %v", got, o.open)
	}

	o.show(3, orig)
	o.press(keyDown)
	o.press(keyLeft) // only changes the level on its own line
	if got := o.press(keyOK); got != 0 || o.open || o.level != 3 {
		t.Fatalf("OK on resume: goTo %d, open %v, level %d", got, o.open, o.level)
	}

	o.show(0, orig)
	if o.level != 1 {
		t.Fatalf("shown on the title (level 0): level %d, want 1", o.level)
	}
	o.press(keyClose)
	if o.open {
		t.Fatal("still open after close")
	}

	// A cartridge of 2 levels: the level wraps at 2.
	two := &cartridge.Cartridge{Levels: orig.Levels[:2]}
	o.show(2, two)
	if o.press(keyRight); o.level != 1 {
		t.Fatalf("right from 2 of 2: level %d", o.level)
	}
	if o.press(keyLeft); o.level != 2 {
		t.Fatalf("left from 1 of 2: level %d", o.level)
	}
}

func TestLevelText(t *testing.T) {
	for n, want := range map[byte]string{1: " 1", 12: "12", 25: "25", 99: "99"} {
		if got := levelText(n); got != want {
			t.Errorf("levelText(%d) = %q, want %q", n, got, want)
		}
	}
}
