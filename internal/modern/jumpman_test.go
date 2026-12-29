package modern

import (
	"math"
	"strings"
	"testing"

	"jumpman/internal/cartridge"
	"jumpman/internal/input"
	"jumpman/internal/screen"
)

func jumpman(t *testing.T) *cartridge.Cartridge {
	t.Helper()
	for _, c := range cartridge.Included() {
		if c.Title == jumpmanTitle {
			return c
		}
	}
	t.Fatalf("no cartridge %q", jumpmanTitle)
	return nil
}

// All of Jumpman's levels, read from their pixels, are what the cartridge
// draws: its bombs, its ladders and ropes, and its girders, those behind
// ladders too. The levels in odd have places it doesn't read yet, where
// shapes overlap or are heaped up: to be seen to as they get the modern look.
func TestReadPixels(t *testing.T) {
	odd := map[string]bool{"13": true, "21": true, "22": true, "24": true, "25": true, "29": true}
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
					for _, r := range l.Ropes {
						found = found || r.X == x+2 && r.Up == (s.Shape.Name == "rope-up") && r.Top <= max(y, 0) && r.Bottom >= min(y+8, screen.PlayHeight)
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

// Only the levels done have the modern look, and the other cartridges none.
func TestJumpmanShows(t *testing.T) {
	for _, c := range cartridge.Included() {
		for _, n := range []byte{jumpmanLevels, jumpmanLevels + 1} {
			if c.Original && n > lastLevel || !c.Original && int(n) > len(c.Levels) {
				continue
			}
			r := startLevel(t, c, n, new([2]input.Controller))
			var k Look
			play(t, r, &k, 450)
			if got, want := Shows(r.Game), c.Original || c.Title == jumpmanTitle && n <= jumpmanLevels; got != want {
				t.Errorf("%s's level %d: shows %v", c.Title, n, got)
			}
		}
	}
}
