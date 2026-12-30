package modernsound

import (
	"fmt"
	"reflect"
	"slices"
	"testing"

	"jumpman/internal/cartridge"
	"jumpman/internal/game"
	"jumpman/internal/input"
	"jumpman/internal/psg"
)

// cues are what's heard on a level: he runs about, jumping and firing, at the
// hazards too, and is put on a bomb now and then, all but the last; on a level with a second screen
// on the key to that too.
func cues(t *testing.T, cart *cartridge.Cartridge, level byte) []cue {
	t.Helper()
	var in [2]input.Controller
	r, err := game.StartLevel(cart, psg.NewPSG(), &in, game.LevelPlay{Level: level, Speed: 3, Lives: 7})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Stop()
	l := cart.Levels[level-1].For(7)
	bombs := l.Shapes.Bombs
	taken := len(bombs) - 1
	if l.Second != nil {
		taken = 8 // the key comes then
	}
	var w watcher
	var heard []cue
	for f := range 4000 {
		if since := f - 500; since >= 0 {
			in[0] = input.Controller{Right: since/90%2 == 0, Left: since/90%2 == 1, FireLeft: since%30 < 4, FireRight: since%30 < 4}
			j := &r.Game.Jumpman
			for _, d := range w.jumpman.foes { // at one that's level with him, as a dragon
				if dx, dy := d.x-int(j.X), d.y-int(j.Y); d.shown && max(dy, -dy) < 14 && max(dx, -dx) < 90 {
					in[0] = input.Controller{Left: dx < 0 && f%4 >= 2, Right: dx > 0 && f%4 >= 2, FireLeft: f%4 >= 2}
					break
				}
			}
			if n := since / 100; n < taken {
				if b := bombs[n]; since%100 < 4 {
					j.X, j.Y = byte(b.X-2), byte(b.Y-2)
				}
			} else if foes := w.jumpman.foes; l.Second != nil && r.Game.ShownLevel() == l && len(foes) > 0 && foes[0].shown {
				j.X, j.Y = byte(foes[0].x-1), byte(foes[0].y-2)
			}
		}
		if err := r.Frame(); err != nil {
			t.Fatal(err)
		}
		heard = append(heard, w.watch(r.Game))
	}
	return heard
}

// What a level sounds as goes by what's in it, not by its number or the
// cartridge's title: with the levels the other way round and another title
// each sounds the same.
func TestJumpmanShuffled(t *testing.T) {
	t.Parallel()
	cart := jumpman(t)
	other := *cart
	other.Title = "SHUFFLED"
	other.Levels = slices.Clone(cart.Levels)
	slices.Reverse(other.Levels)
	for i := range cart.Levels {
		t.Run(fmt.Sprintf("level %d", i+1), func(t *testing.T) {
			t.Parallel()
			want, got := cues(t, cart, byte(i+1)), cues(t, &other, byte(len(cart.Levels)-i))
			for f := range want {
				if !reflect.DeepEqual(got[f], want[f]) {
					t.Fatalf("level %d at frame %d: %+v, in its own place %+v", i+1, f, got[f], want[f])
				}
			}
			if !want[600].Covered {
				t.Errorf("level %d has no modern sound", i+1)
			}
		})
	}
}
