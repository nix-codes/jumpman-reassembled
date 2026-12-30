package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"

	"jumpman/internal/cartridge"
	"jumpman/internal/game"
)

// The file a cartridge's high scores are kept in between runs, for one that has
// them (cartridge.HighScores). It's in the user's configuration directory, by
// the cartridge's title: jumpman/jumpman-scores.json.

// scoresPath is the file of the cartridge with this title.
func scoresPath(title string) (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	words := strings.FieldsFunc(strings.ToLower(title), func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < '0' || r > '9')
	})
	return filepath.Join(dir, "jumpman", strings.Join(append(words, "scores"), "-")+".json"), nil
}

// oldTitles are titles cartridges had before, by the one they have now: their
// high scores were kept under those.
var oldTitles = map[string]string{"JUMPMAN": "JM LEVELS FAITHFUL"}

// moveScores renames the file title's scores were kept in under its old title, if
// there's one, to path, unless there's one there.
func moveScores(title, path string) error {
	old, ok := oldTitles[title]
	if !ok {
		return nil
	}
	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	from, err := scoresPath(old)
	if err != nil {
		return err
	}
	if err := os.Rename(from, path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// keepScores gives the game the high scores kept, if there are any, and keeps
// those it saves. A file that can't be read is put aside, not written over.
func keepScores(g *game.Game) {
	if g.Tops == nil {
		return
	}
	path, err := scoresPath(g.Cartridge.Title)
	if err != nil {
		log.Printf("the high scores won't be kept: %v", err)
		return
	}
	if err := moveScores(g.Cartridge.Title, path); err != nil {
		log.Printf("the high scores kept before are left where they were: %v", err)
	}
	switch h, err := loadScores(path); {
	case err == nil:
		g.Tops = h
	case errors.Is(err, fs.ErrNotExist):
	default:
		log.Printf("the high scores start afresh: %v", err)
		if err := os.Rename(path, path+".bad"); err != nil {
			log.Printf("the high scores won't be kept: %v", err)
			return
		}
	}
	g.SaveTops = func(h *cartridge.HighScores) {
		if err := saveScores(path, h); err != nil {
			log.Printf("saving the high scores: %v", err)
		}
	}
}

func loadScores(path string) (*cartridge.HighScores, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	h := new(cartridge.HighScores)
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(h); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if err := h.Check(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return h, nil
}

func saveScores(path string, h *cartridge.HighScores) error { return saveJSON(path, h) }

// saveJSON writes v to the file whole or, if it can't, leaves the one there.
func saveJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path+".new", append(b, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(path+".new", path)
}
