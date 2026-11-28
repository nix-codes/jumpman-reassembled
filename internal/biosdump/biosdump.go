// Package biosdump finds the ColecoVision BIOS dump for the tests that
// check the port against it: the comparison tests and the font's. The
// dump is Coleco's, so it isn't in git (see PLAN.md).
package biosdump

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// Read returns the BIOS dump: the file JUMPMAN_BIOS names, or
// coleco-bios.rom in the project's root. Without one the test is
// skipped, or fails if JUMPMAN_REQUIRE_BIOS is 1, as make test sets it:
// so the tests that need the dump can't pass by being skipped.
func Read(t testing.TB) []byte {
	t.Helper()
	path := os.Getenv("JUMPMAN_BIOS")
	if path == "" {
		root, err := projectRoot()
		if err != nil {
			t.Fatal(err)
		}
		path = filepath.Join(root, "coleco-bios.rom")
	}
	dump, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		msg := "no BIOS dump at " + path + ": put it there, or set JUMPMAN_BIOS"
		if os.Getenv("JUMPMAN_REQUIRE_BIOS") == "1" {
			t.Fatal(msg + " (JUMPMAN_REQUIRE_BIOS is 1)")
		}
		t.Skip(msg)
	}
	if err != nil {
		t.Fatal(err)
	}
	return dump
}

// projectRoot is the directory with go.mod, from the test's directory up.
func projectRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("biosdump: no go.mod above the test's directory")
		}
		dir = parent
	}
}
