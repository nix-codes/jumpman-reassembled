package remade

import (
	"bytes"
	"os"
	"testing"

	"jumpman/internal/cartridge"
	"jumpman/internal/data"
)

// TestFileUpToDate: the file in the cartridges is what this package
// builds. If not: go run ./cmd/remade.
func TestFileUpToDate(t *testing.T) {
	want, err := File()
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("../../" + Path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("%s isn't what package remade builds: run go run ./cmd/remade", Path)
	}
}

// TestLevels: Jumpman Junior Remade has the original's 12 levels, in
// order, each as a file holds it, with no sprites but its hazards'.
func TestLevels(t *testing.T) {
	ls, err := Levels()
	if err != nil {
		t.Fatal(err)
	}
	if len(ls) != len(data.Levels) {
		t.Fatalf("%d levels, want the original's %d", len(ls), len(data.Levels))
	}
	for i, r := range remakes {
		if r.n != i+1 {
			t.Fatalf("level %d is the original's %d", i+1, r.n)
		}
	}
	for i, r := range remakes {
		got, want := ls[i], data.Levels[r.n-1]
		if got.Name != want.Name || got.Map != want.Map || len(got.Bombs) != len(want.Bombs) || got.Bonus != want.Bonus {
			t.Errorf("level %d isn't the original's level %d", i+1, r.n)
		}
		if got.Level.Hazards != nil || got.Sprites != (data.SpriteRange{}) {
			t.Errorf("level %d keeps the original's sprites or hazards", r.n)
		}
	}
}

// TestIncluded: the cartridge as the game reads it has the hazards'
// sprites.
func TestIncluded(t *testing.T) {
	for _, c := range cartridge.Included() {
		if c.Title != Title {
			continue
		}
		for _, l := range c.Levels {
			if l.Name == data.Levels[11].Name && l.Sprites != (data.SpriteRange{First: cartridge.FirstHazardSprite, Count: 3}) {
				t.Fatalf("Hurricane's sprites: %+v", l.Sprites)
			}
		}
		return
	}
	t.Fatal("not included")
}
