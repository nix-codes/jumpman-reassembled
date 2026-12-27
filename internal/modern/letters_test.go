package modern

import (
	"testing"

	"jumpman/internal/data"
	"jumpman/internal/game"
	"jumpman/internal/input"
	"jumpman/internal/psg"
)

// Level 8's letters: each bomb taken lights its own, from the bottom up,
// and at the level's end those in their places turn gold.
func TestLetters(t *testing.T) {
	r, err := game.StartLevel(nil, psg.NewPSG(), new([2]input.Controller), game.LevelPlay{Level: 8, Speed: 3, Lives: 4, Game: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Stop)
	var k Look
	play(t, r, &k, 600)
	if len(k.letters) != 0 {
		t.Fatalf("letters before any bomb is taken: %v", k.letters)
	}
	put := func(bomb int) {
		b := data.Levels[7].Bombs[bomb]
		r.Game.Jumpman.X, r.Game.Jumpman.Y = byte(b.Col*8), byte(b.Row*8-4)
	}
	// The last letter first, in its place, then the first, out of it.
	want := ""
	for _, bomb := range []int{11, 0} {
		want = string(data.L8Letters[bomb]) + want // the panel reads downwards
		put(bomb)
		if want == "EN" {
			r.Game.BombsLeft = 1 // it ends the level
		}
		for range 6 {
			play(t, r, &k, 1)
		}
		got := ""
		for _, l := range k.letters {
			got += string(l.Char)
			if l.Gold != 0 {
				t.Errorf("letter %c is gold already", l.Char)
			}
		}
		if got != want {
			t.Fatalf("the panel reads %q, want %q", got, want)
		}
	}
	gold := map[byte]bool{}
	marked := 0
	for range 1100 {
		play(t, r, &k, 1)
		for _, l := range k.letters {
			if l.Gold == 1 {
				gold[l.Char] = true
			}
			if l.Marked {
				marked++
			}
		}
	}
	if marked == 0 || !gold['N'] || gold['E'] {
		t.Errorf("gold letters %v, marked for %d frames, want N only", gold, marked)
	}
	if r.Game.Level != 9 || len(k.letters) != 0 {
		t.Errorf("letters %v on level %d, want none, on level 9", k.letters, r.Game.Level)
	}
}
