package modern

import (
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"

	"jumpman/internal/cartridge"
	"jumpman/internal/game"
	"jumpman/internal/input"
	"jumpman/internal/screen"
)

func jumpman(t *testing.T) *cartridge.Cartridge {
	t.Helper()
	for _, c := range cartridge.Included() {
		if c.Modern == cartridge.ModernJumpman {
			return c
		}
	}
	t.Fatal("no cartridge has Jumpman's modern look")
	return nil
}

// All of Jumpman's levels, read from their pixels, are what the cartridge
// draws: its bombs, its ladders and ropes, and its girders, those behind
// ladders too. The one in odd has girders under a rope read a line off.
func TestReadPixels(t *testing.T) {
	odd := map[string]bool{"24": true}
	jumpman(t).EachLevel(func(where string, cl *cartridge.Level) {
		n, _, _ := strings.Cut(strings.TrimPrefix(where, "level "), ",")
		if cl.Shapes == nil || odd[n] {
			return
		}
		l := readPixels(cl.Shapes.Build())

		bombs := 0
		for _, b := range cl.Shapes.Bombs {
			if b.Hidden {
				continue
			}
			bombs++
			at, found := point{float64(b.X) + 3, float64(b.Y) + 3}, false
			for _, p := range l.Bombs {
				found = found || p == at
			}
			if !found {
				t.Errorf("%s: no bomb at %v", where, at)
			}
		}
		if len(l.Bombs) != bombs {
			t.Errorf("%s: %d bombs, want %d", where, len(l.Bombs), bombs)
		}

		erased := false
		for _, s := range cl.Shapes.Draw {
			erased = erased || s.Erase || s.Shape.Name == "girder-erase" || s.Shape.Name == "ladder-erase"
		}
		if erased {
			return
		}
		for _, s := range cl.Shapes.Draw {
			for _, p := range s.Places() {
				x, y := float64(p[0]), float64(p[1])
				found := false
				switch s.Shape.Name {
				case "girder", "girder-1", "girder-2":
					if p[0] < 0 || p[0]+5 >= screen.Width || p[1] < 0 || p[1]+pieceHeight > screen.PlayHeight {
						continue
					}
					found = true
					for dx := range pieceHeight {
						for dy := range pieceHeight {
							found = found && l.Solid[p[1]+dy][p[0]+dx]
						}
					}
				case "ladder":
					for _, d := range l.Ladders {
						found = found || d.Left == x+2 && d.Top <= max(y, 0) && d.Bottom >= min(y+8, screen.PlayHeight) &&
							math.Mod(y+5-d.Top-d.Rung, 8) == 0
					}
				case "rope-up", "rope-down":
					// Its first and last lines can be behind a girder.
					behind := func(y int) bool { return y >= 0 && y < screen.PlayHeight && (l.Solid[y][p[0]+1] || l.Solid[y][p[0]+2]) }
					top, bottom := p[1], p[1]+8
					for top < bottom && behind(top) {
						top++
					}
					for top < bottom && behind(bottom-1) {
						bottom--
					}
					for _, r := range l.Ropes {
						found = found || r.X == x+2 && r.Up == (s.Shape.Name == "rope-up") && r.Top <= max(float64(top), 0) && r.Bottom >= min(float64(bottom), screen.PlayHeight)
					}
				default:
					continue
				}
				if !found {
					t.Errorf("%s: no %s at %v, %v", where, s.Shape.Name, x, y)
				}
			}
		}
	})
}

// Jumpman's level 1 is shown from the first line that slides in, without a
// spark, and as the player has it once it's there.
func TestJumpmanSlidesIn(t *testing.T) {
	r := startLevel(t, jumpman(t), 1, new([2]input.Controller))
	var k Look
	shown := 0
	for f := range 350 {
		play(t, r, &k, 1)
		if Shows(r.Game) {
			shown++
		}
		if n := len(k.fx.chunks) + len(k.fx.waves); n > 0 {
			t.Fatalf("frame %d: %d pieces and waves as the level slides in", f, n)
		}
	}
	if shown < 340 {
		t.Errorf("shown for %d frames of 350", shown)
	}
	play(t, r, &k, 100)
	if len(k.level.Bombs) != 12 || len(k.level.Ladders) != 9 || len(k.level.Ropes) != 2 || k.power != 1 || !k.figure.Shown {
		t.Errorf("%d bombs, %d ladders, %d ropes, power %v, player %v; want 12, 9, 2, 1, true",
			len(k.level.Bombs), len(k.level.Ladders), len(k.level.Ropes), k.power, k.figure.Shown)
	}
	if want := lights[4]; k.theme.Girder != want || k.theme.Up != want || k.theme.Ladder != lights[10] || k.theme.Bomb != lights[13] {
		t.Errorf("the colours aren't the level's: %+v", k.theme)
	}
}

// Taking a bomb of level 1's top left corner cuts the girder beside it, the
// one under it the ladder: what falls is what the game took.
func TestJumpmanBombs(t *testing.T) {
	for _, c := range []struct {
		bomb            int
		chunks, ladders int
	}{
		{0, 15, 9},  // 3 pieces of girder
		{4, 10, 10}, // 2 of ladder, in two now
		{6, 0, 9},   // nothing
	} {
		cart := jumpman(t)
		r := startLevel(t, cart, 1, new([2]input.Controller))
		var k Look
		play(t, r, &k, 450)
		b := cart.Levels[0].Shapes.Bombs[c.bomb]
		r.Game.Jumpman.X, r.Game.Jumpman.Y = byte(b.X-2), byte(b.Y-2)
		most := 0
		for range 12 {
			play(t, r, &k, 1)
			most = max(most, len(k.fx.chunks))
		}
		if len(k.level.Bombs) != 11 || k.bombAt != (point{float64(b.X) + 3, float64(b.Y) + 3}) {
			t.Errorf("bomb %d: %d left, the last taken at %v", c.bomb, len(k.level.Bombs), k.bombAt)
		}
		if most != c.chunks || len(k.level.Ladders) != c.ladders {
			t.Errorf("bomb %d: %d pieces fell and there are %d ladders, want %d and %d", c.bomb, most, len(k.level.Ladders), c.chunks, c.ladders)
		}
	}
}

// The first level and the last have the modern look, and the other cartridges
// none.
func TestJumpmanShows(t *testing.T) {
	for _, c := range cartridge.Included() {
		for _, n := range []byte{1, byte(len(c.Levels))} {
			r := startLevel(t, c, n, new([2]input.Controller))
			var k Look
			play(t, r, &k, 450)
			if got, want := Shows(r.Game), c.ModernJunior() || c.Modern == cartridge.ModernJumpman; got != want {
				t.Errorf("%s's level %d: shows %v", c.Title, n, got)
			}
		}
	}
}

// The look goes by what's in a level, not by its number or the cartridge's
// title: with the levels the other way round and another title each is the same.
func TestJumpmanShuffled(t *testing.T) {
	cart := jumpman(t)
	other := *cart
	other.Title = "SHUFFLED"
	other.Levels = slices.Clone(cart.Levels)
	slices.Reverse(other.Levels)
	for i := range cart.Levels {
		var looks [2]Look
		for n, r := range []*game.Runner{
			startLevel(t, cart, byte(i+1), new([2]input.Controller)),
			startLevel(t, &other, byte(len(cart.Levels)-i), new([2]input.Controller)),
		} {
			play(t, r, &looks[n], 450)
			if !Shows(r.Game) {
				t.Errorf("level %d isn't shown", i+1)
			}
		}
		if a, b := &looks[0], &looks[1]; !reflect.DeepEqual(a.theme, b.theme) || !reflect.DeepEqual(a.level, b.level) {
			t.Errorf("level %d looks different in another place", i+1)
		}
	}
}

// Falling to his death, Jumpman shakes the screen once at each girder he
// hits, where he hits it, on levels with Junior's player (1) and with the
// Atari's (11 and 12), whose bounces the original's screen jolts at.
func TestJumpmanBounces(t *testing.T) {
	const strength = 0.8 // of a bounce's wave, and of no other here
	for _, n := range []byte{1, 11, 12} {
		hits, shakes, jolts, y, rising, up := 0, 0, 0, 0, false, false
		playWith(t, n, 1100, 0, new([2]input.Controller), func(f int, g *game.Game, k *Look) {
			j := &g.Jumpman
			if f == 500 {
				j.X, j.Y = 60, map[byte]byte{1: 40, 11: 16, 12: 16}[n] // in the air
			}
			if j.Fall.Falling && f > 500 {
				if up := y - int(j.Y); up > 0 && up < 8 && !rising { // a bounce, and not his next life
					hits++
				}
				if int(j.Y) != y {
					rising = int(j.Y) < y
				}
			}
			y = int(j.Y)
			if g.Screen.Up > 0 && !up {
				jolts++
			}
			up = g.Screen.Up > 0
			for _, w := range k.fx.waves {
				if w.Strength != strength || w.Age > 1 {
					continue
				}
				shakes++
				if d := w.At.sub(k.figure.At).len(); d > 3 {
					t.Errorf("level %d, frame %d: he bounces %.1f pixels from where he is", n, f, d)
				}
				if k.fx.shake < 1.4 {
					t.Errorf("level %d, frame %d: the screen shakes by %.2f", n, f, k.fx.shake)
				}
			}
		})
		if hits < 2 || shakes != hits {
			t.Errorf("level %d: he hits %d girders, and the screen shakes %d times, want as many and at least 2", n, hits, shakes)
		}
		if n > 10 && jolts != hits || n <= 10 && jolts != 0 {
			t.Errorf("level %d: the original's screen jolts %d times, he hits %d girders", n, jolts, hits)
		}
	}
}
