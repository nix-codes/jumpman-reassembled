package main

import "testing"

func TestOverlayKeys(t *testing.T) {
	var o overlay
	o.show(12)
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

	o.show(3)
	o.press(keyDown)
	o.press(keyLeft) // only changes the level on its own line
	if got := o.press(keyOK); got != 0 || o.open || o.level != 3 {
		t.Fatalf("OK on resume: goTo %d, open %v, level %d", got, o.open, o.level)
	}

	o.show(0)
	if o.level != 1 {
		t.Fatalf("shown on the title (level 0): level %d, want 1", o.level)
	}
	o.press(keyClose)
	if o.open {
		t.Fatal("still open after close")
	}
}
