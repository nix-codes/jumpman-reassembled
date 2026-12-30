package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
)

// settings are what the game remembers from one run to the next, in
// jumpman/settings.json in the user's configuration directory.
type settings struct {
	// Graphics is what F9 left on, the sound included: graphicsModern or
	// graphicsOriginal.
	Graphics string `json:"graphics"`
}

const (
	graphicsModern   = "modern"
	graphicsOriginal = "original"
)

func settingsPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "jumpman", "settings.json"), nil
}

// lastModern reports whether the modern graphics were on last time. They are
// the first time, and if the settings can't be read.
func lastModern() bool {
	modern, err := loadModern()
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Printf("starting with the modern graphics: %v", err)
	}
	return modern || err != nil
}

func loadModern() (bool, error) {
	path, err := settingsPath()
	if err != nil {
		return false, err
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	var s settings
	if err := json.Unmarshal(b, &s); err != nil {
		return false, fmt.Errorf("%s: %w", path, err)
	}
	if s.Graphics != graphicsModern && s.Graphics != graphicsOriginal {
		return false, fmt.Errorf(`%s: "graphics" is %q: it should be %q or %q`, path, s.Graphics, graphicsModern, graphicsOriginal)
	}
	return s.Graphics == graphicsModern, nil
}

// saveModern remembers whether the modern graphics are on.
func saveModern(on bool) error {
	path, err := settingsPath()
	if err != nil {
		return err
	}
	s := settings{Graphics: graphicsOriginal}
	if on {
		s.Graphics = graphicsModern
	}
	return saveJSON(path, s)
}
