package modernsound

import (
	"fmt"
	"reflect"
	"testing"

	"jumpman/internal/cartridge"
	"jumpman/internal/data"
	"jumpman/internal/game"
	"jumpman/internal/input"
	"jumpman/internal/psg"
	"jumpman/internal/session"
)

func remade(t *testing.T) *cartridge.Cartridge {
	t.Helper()
	for _, c := range cartridge.Included() {
		if c.Title == "JUMPMAN JUNIOR REMADE" {
			return c
		}
	}
	t.Fatal("Jumpman Junior Remade isn't included")
	return nil
}

// The recorded game, from the title through levels 1-4, sounds the
// same on Jumpman Junior Remade as on the original, on every frame.
func TestRemadeGame(t *testing.T) {
	t.Parallel()
	s, err := session.Load("../modern/testdata/game.txt")
	if err != nil {
		t.Fatal(err)
	}
	var in [2]input.Controller
	orig, again := game.Start(nil, psg.NewPSG(), &in), game.Start(remade(t), psg.NewPSG(), &in)
	defer orig.Stop()
	defer again.Stop()
	compare(t, orig, again, 21900, 8000, func(f int) { in[0] = s.At(f) })
}

// compare runs both and wants the same heard on every frame, modern sound on
// at least covered of them.
func compare(t *testing.T, orig, again *game.Runner, frames, covered int, before func(f int)) {
	t.Helper()
	var w, v watcher
	n, hits := 0, map[int]int{}
	for f := range frames {
		before(f)
		for _, r := range []*game.Runner{orig, again} {
			if err := r.Frame(); err != nil {
				t.Fatal(err)
			}
		}
		want, got := w.watch(orig.Game), v.watch(again.Game)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("frame %d, level %d: %+v, want %+v", f, orig.Game.Level, got, want)
		}
		if want.Covered {
			n++
		}
		for _, h := range want.Hits {
			hits[h.Kind]++
		}
	}
	if n < covered {
		t.Errorf("modern sound on %d frames, want %d at least", n, covered)
	}
	t.Logf("modern sound on %d frames, hits %v", n, hits)
}

// Each of its levels but the last sounds as the original's, he running about,
// jumping, and put on a bomb now and then; the last has its wind.
func TestRemadeLevels(t *testing.T) {
	t.Parallel()
	for n := byte(1); n <= 11; n++ {
		t.Run(fmt.Sprintf("level %d", n), func(t *testing.T) {
			t.Parallel()
			var in [2]input.Controller
			var rs [2]*game.Runner
			for i, c := range []*cartridge.Cartridge{nil, remade(t)} {
				r, err := game.StartLevel(c, psg.NewPSG(), &in, game.LevelPlay{Level: n, Speed: 3, Lives: 4})
				if err != nil {
					t.Fatal(err)
				}
				defer r.Stop()
				rs[i] = r
			}
			bombs := data.Levels[n-1].Bombs
			compare(t, rs[0], rs[1], 3000, 2500, func(f int) {
				since := f - 500
				if since < 0 {
					return
				}
				in[0] = input.Controller{Right: since/90%2 == 0, Left: since/90%2 == 1, Up: since%200 > 150, FireLeft: since%50 < 4}
				if i := since / 150; i < len(bombs)-1 && since%150 < 3 {
					for _, r := range rs {
						r.Game.Jumpman.X, r.Game.Jumpman.Y = byte(bombs[i].Col*8-1), byte(bombs[i].Row*8-3)
					}
				}
			})
		})
	}
	t.Run("level 12", func(t *testing.T) {
		t.Parallel()
		var w watcher
		blew := 0
		runOn(t, remade(t), 12, 900, psg.NewPSG(), func(f int, g *game.Game) {
			c := w.watch(g)
			if !c.Covered {
				t.Fatalf("frame %d has no modern sound", f)
			}
			if c.Wind.Level > 0 {
				blew++
			}
		})
		if blew < 600 {
			t.Errorf("the wind blows for %d frames", blew)
		}
	})
}
