package cartridge

import (
	"strings"
	"testing"

	"jumpman/internal/data"
)

// TestLives: a cartridge's lives survive writing and reading, pick the variant
// a level is, and what's wrong with them is said.
func TestLives(t *testing.T) {
	ls := Levels(data.Levels[:2])
	few, many := ls[0], ls[1]
	few.Bonus, many.Bonus = 1000, 2000
	read := func(l *Lives) (*Cartridge, error) {
		b, err := EncodeCartridge(&Cartridge{Title: "LIVES", Lives: l, Levels: []Level{{Variants: []Variant{{UpTo: 5, Level: few}, {Level: many}}}}})
		if err != nil {
			t.Fatal(err)
		}
		return Parse(b)
	}
	for _, tt := range []struct {
		lives        *Lives
		start, every int
		bonus        int
	}{
		{nil, 4, 7500, 1000},
		{&Lives{Start: 7, ExtraEvery: 10000}, 7, 10000, 2000},
		{&Lives{Start: 7, ExtraEvery: 10000, Icons: 6}, 7, 10000, 2000},
	} {
		c, err := read(tt.lives)
		if err != nil {
			t.Fatal(err)
		}
		if c.StartLives() != tt.start || c.ExtraLifeEvery() != tt.every || int(c.Levels[0].Bonus) != tt.bonus {
			t.Errorf("%+v: %d lives, one every %d, bonus %d", tt.lives, c.StartLives(), c.ExtraLifeEvery(), c.Levels[0].Bonus)
		}
		most, plus := c.LifeIcons()
		if own := tt.lives != nil && tt.lives.Icons == 6; plus != own || own && most != 6 || !own && most != 12 {
			t.Errorf("%+v: %d icons, plus %v", tt.lives, most, plus)
		}
	}
	for _, tt := range []struct {
		lives Lives
		want  string
	}{
		{Lives{Start: 0, ExtraEvery: 10000}, `"lives": "start" is 0: it should be 1-9`},
		{Lives{Start: 10, ExtraEvery: 10000}, `"lives": "start" is 10`},
		{Lives{Start: 7}, `"lives": "extra_every" is 0: it should be 1000-999999`},
		{Lives{Start: 7, ExtraEvery: 10000, Icons: 12}, `"lives": "icons" is 12: it should be 1-11`},
	} {
		if _, err := read(&tt.lives); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%+v: %v, want %s", tt.lives, err, tt.want)
		}
	}
}
