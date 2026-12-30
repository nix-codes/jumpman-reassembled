package main

import (
	"os"
	"testing"
)

// TestLastModern: the game starts in the modern graphics the first time, then in
// those of the last time; a damaged file counts as none, and is mended by the
// next change.
func TestLastModern(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("AppData", dir)
	t.Setenv("HOME", dir)
	if !lastModern() {
		t.Error("the first time isn't modern")
	}
	change := func(on bool) {
		t.Helper()
		if err := saveModern(on); err != nil {
			t.Fatal(err)
		}
		if lastModern() != on {
			t.Errorf("modern %v isn't remembered", on)
		}
	}
	change(false)
	change(true)
	path, err := settingsPath()
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"{", "{}", `{"graphics": "both"}`} {
		if err := os.WriteFile(path, []byte(bad), 0o644); err != nil {
			t.Fatal(err)
		}
		if !lastModern() {
			t.Errorf("%s: not modern", bad)
		}
		change(false)
	}
}
