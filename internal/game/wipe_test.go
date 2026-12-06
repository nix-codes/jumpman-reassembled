package game

import (
	"hash/fnv"
	"testing"

	"jumpman/internal/cartridge"
	"jumpman/internal/data"
	"jumpman/internal/input"
	"jumpman/internal/screen"
)

// playHashes is a hash of each line of the play area as shown, without
// the sprites.
type playHashes [screen.PlayHeight]uint64

func seePlay(g *Game) (h playHashes) {
	s := g.Screen // a copy, its sprites hidden
	s.Sprites[0].Y = screen.SpriteListEnd
	pix := make([]byte, screen.Width*screen.Height*4)
	s.Render(pix)
	for y := range h {
		f := fnv.New64a()
		f.Write(pix[y*screen.Width*4 : (y+1)*screen.Width*4])
		h[y] = f.Sum64()
	}
	return h
}

// wipeRun plays a quick level, then the faithful cartridge's first, on
// as a game, opened with opening. It returns the play area seen at each
// frame of level 2 up to the player appearing on it, and the last
// frame of level 1 before.
func wipeRun(t *testing.T, opening cartridge.Opening) (before playHashes, level2 []playHashes) {
	t.Helper()
	var faithful *cartridge.Cartridge
	for _, c := range cartridge.Included() {
		if c.Title == "JM LEVELS FAITHFUL" {
			faithful = c
		}
	}
	if faithful == nil || faithful.Opening != cartridge.Wipe {
		t.Fatal("the faithful cartridge, with Jumpman's opening, is wanted")
	}
	cart := &cartridge.Cartridge{
		Title:    "WIPE",
		Levels:   append(cartridge.Levels([]data.Level{quickLevel("A")}), faithful.Levels[0]),
		SoundSet: faithful.SoundSet,
		Opening:  opening,
	}
	r := startLevel(t, cart, new([2]input.Controller), LevelPlay{Level: 1, Speed: 3, Lives: 4, Game: true})
	g := r.Game
	appeared := 0
	r.At = func(c Checkpoint) {
		if c == PlayerAppears {
			appeared++
		}
	}
	for n := 0; appeared < 2; n++ {
		if n > 3000 {
			t.Fatal("the player didn't appear on level 2")
		}
		frames(t, r, 1)
		if g.Level == 1 {
			before = seePlay(g)
		} else {
			level2 = append(level2, seePlay(g))
			if opening == cartridge.Wipe && appeared < 2 && g.Screen.Sprites[0].Y != screen.SpriteListEnd {
				t.Fatalf("level 2, frame %d: sprites on show before the player appears", len(level2))
			}
		}
	}
	return before, level2
}

// TestLevelWipe: with Jumpman's opening, the new level slides in from
// the top, its bottom line first, 2 lines every 4 frames, pushing the old
// screen down and out, until it's all on: then it's what the walk-in
// opening shows (the wipe's tiles put back), and the player appears.
func TestLevelWipe(t *testing.T) {
	old, frames := wipeRun(t, cartridge.Wipe)
	_, walked := wipeRun(t, cartridge.WalkIn)
	level := walked[len(walked)-1]
	if got := frames[len(frames)-1]; got != level {
		t.Fatal("after the wipe, the screen isn't the level as the walk-in shows it")
	}
	if old == level {
		t.Fatal("level 1's screen and level 2's are the same: nothing to see")
	}
	shows := func(h playHashes, in int) bool {
		for y := range h {
			want := old[max(0, y-in)]
			if y < in {
				want = level[screen.PlayHeight-in+y]
			}
			if h[y] != want {
				return false
			}
		}
		return true
	}
	steps := wipeSteps * wipeFrames
	if len(frames) < steps {
		t.Fatalf("level 2 opened in %d frames, want at least the wipe's %d", len(frames), steps)
	}
	for i, h := range frames {
		in := min(screen.PlayHeight, 2*(i/4+1))
		if !shows(h, in) {
			t.Fatalf("level 2, frame %d: not %d lines of the level on top of the old screen", i, in)
		}
	}
}

// TestFirstLevelWipeBlack: the game's first level, with the display off
// before it, wipes in over black, not the stray backdrop (light red)
// LEVEL_SCREEN leaves before any level.
func TestFirstLevelWipeBlack(t *testing.T) {
	var faithful *cartridge.Cartridge
	for _, c := range cartridge.Included() {
		if c.Title == "JM LEVELS FAITHFUL" {
			faithful = c
		}
	}
	r := startLevel(t, faithful, new([2]input.Controller), LevelPlay{Level: 1, Speed: 3, Lives: 4, Game: true})
	g := r.Game
	black := screen.Palette[1]
	pix := make([]byte, screen.Width*screen.Height*4)
	for f := 1; f <= wipeSteps*wipeFrames/2; f++ {
		frames(t, r, 1)
		s := g.Screen
		s.Sprites[0].Y = screen.SpriteListEnd
		s.Render(pix)
		for x := range screen.Width {
			i := ((screen.PlayHeight-1)*screen.Width + x) * 4
			if pix[i] != black.R || pix[i+1] != black.G || pix[i+2] != black.B {
				t.Fatalf("frame %d: the play area's bottom line at x=%d is %v, want black", f, x, pix[i:i+3])
			}
		}
	}
}
