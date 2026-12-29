package main

import "testing"

func TestFade(t *testing.T) {
	var f fade
	if f.classic() != 1 {
		t.Errorf("at first %v of the original shows, want all", f.classic())
	}
	f.step(true)
	if f.at != 0 {
		t.Error("it went on with nothing drawn")
	}
	step := func(on bool) {
		f.drawn = true
		was := f.classic()
		f.step(on)
		if d := f.classic() - was; d > 0.1 || d < -0.1 {
			t.Errorf("a jump of %v in a frame", d)
		}
	}
	for range fadeFrames / 2 {
		step(true)
	}
	step(false) // F9 again, halfway: back from where it is
	if f.at != fadeFrames/2-1 {
		t.Errorf("turned round, it's at %d, want %d", f.at, fadeFrames/2-1)
	}
	for range fadeFrames {
		step(true)
	}
	if f.classic() != 0 {
		t.Errorf("at the end %v of the original shows, want none", f.classic())
	}
	for range fadeFrames {
		step(false)
	}
	if f.at != 0 {
		t.Errorf("faded back, it's at %d, want 0", f.at)
	}
}
