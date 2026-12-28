package main

import (
	"os"
	"path/filepath"
	"testing"

	"jumpman/internal/cartridge"
	"jumpman/internal/game"
	"jumpman/internal/input"
	"jumpman/internal/psg"
)

// TestKeepScores: the high scores are there in the next run; a damaged file is
// put aside; a cartridge without them has no file.
func TestKeepScores(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("AppData", dir)
	t.Setenv("HOME", dir)
	start := func(c *cartridge.Cartridge) *game.Game {
		g := game.New(c, psg.NewPSG(), new([2]input.Controller))
		keepScores(g)
		return g
	}
	for _, c := range cartridge.Included() {
		g := start(c)
		if c.HighScores == nil {
			if g.SaveTops != nil {
				t.Errorf("%s keeps high scores", c.Title)
			}
			continue
		}
		path, err := scoresPath(c.Title)
		if err != nil {
			t.Fatal(err)
		}
		if name := filepath.Base(path); name != "jm-levels-faithful-scores.json" {
			t.Errorf("the file is %s", name)
		}
		h := g.Tops.Clone()
		h.Scores[0] = cartridge.HighScore{Initials: "ME ", Points: 99999, Letter: "G"}
		g.SaveTops(h)
		if got := start(c).Tops.Scores[0]; got != h.Scores[0] {
			t.Errorf("the next run has %+v", got)
		}
		if err := os.WriteFile(path, []byte("{"), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := start(c); got.Tops.Scores[0].Initials != "IM " || got.SaveTops == nil {
			t.Errorf("after a damaged file: %+v", got.Tops.Scores[0])
		}
		if b, err := os.ReadFile(path + ".bad"); err != nil || string(b) != "{" {
			t.Errorf("the damaged file isn't kept: %q, %v", b, err)
		}
	}
}
