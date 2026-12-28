package game

import (
	"strconv"
	"strings"
	"testing"

	"jumpman/internal/cartridge"
	"jumpman/internal/input"
	"jumpman/internal/screen"
)

// TestFaithfulKeyBombs: level 30 can be finished in one life on its first
// screen, all 12 bombs taken past its key, gold for the last 4 (level30.py's
// FINISH).
func TestFaithfulKeyBombs(t *testing.T) {
	finish(t, 30, ".4 r76 d100 r28 l64 R4 .56 u64 l148 L4 .56 d100 l64 r12 u148 r80 R4 .56 r12 R4 .56 r64 R4 .56 u100 l248 r28 "+
		"u64 r48 l64 L4 .56")
}

// TestFaithfulKey: and through the key, caught after 8 bombs, with 4 on the
// second screen, 2 of them fined (level30.py's FINISH).
func TestFaithfulKey(t *testing.T) {
	r, in := keyLevel(t, 4)
	g := r.Game
	untilAppeared(t, r)
	frames(t, r, 5)
	second := false
	for _, s := range strings.Fields(".4 u64 l28 L4 .56 l4 R4 .72 R4 .56 r100 u100 L4 .56 l200 u48 L4 .56 L4 .56 R4 .56 r48 l28 d100 l48 u4 d92 r8 " +
		"l12 .48 d8 l12 .16 l4 u4 r28 l16 .48 r4 l12 .16 l4 r12 .48 d16 r4 l12 r28 l16 .16 d12 l16 u4 r32 l12 d84 R4 " +
		".56 r4 R4 .56 r4 l28 R4 .56 r4 L4 .136 l12 u164 r28 l100 .48 r48") {
		n, _ := strconv.Atoi(s[1:])
		k := s[0] | 32
		in[0] = input.Controller{Left: k == 'l', Right: k == 'r', Up: k == 'u', Down: k == 'd', FireLeft: s[0] >= 'A' && s[0] < 'a'}
		for ; n > 0 && r.Outcome() == Playing; n-- {
			frames(t, r, 1)
			second = second || g.onSecond
		}
	}
	if p := g.Players.Cur(); r.Outcome() != Completed || !second || p.Lives != 4 || p.Score != 1856 || g.BombsLeft != 0 {
		t.Errorf("%v, second screen %v, %d lives, score %d, %d bombs left; want completed, true, 4, 1856, 0", r.Outcome(), second, p.Lives, p.Score, g.BombsLeft)
	}
}

// keyLevel is level 30 without its bullets.
func keyLevel(t *testing.T, lives byte) (*Runner, *[2]input.Controller) {
	t.Helper()
	in := new([2]input.Controller)
	return startLevel(t, keyCartridge(t), in, LevelPlay{Level: 30, Speed: 4, Lives: lives}), in
}

func keyCartridge(t *testing.T) *cartridge.Cartridge {
	t.Helper()
	c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	c.Levels[29].Bullets, c.Levels[29].Second.Bullets = 0, 0
	return c
}

// takeAt puts the player on the screen's bomb i.
func takeAt(t *testing.T, r *Runner, i int) {
	t.Helper()
	g := r.Game
	b, left := g.field.(*pixelField).shapes.Bombs[i], g.BombsLeft
	g.Jumpman.X, g.Jumpman.Y = byte(b.X-2), byte(b.Y-5)
	frames(t, r, 5)
	if g.BombsLeft != left-1 {
		t.Fatalf("bomb %d: %d left of %d", i+1, g.BombsLeft, left)
	}
}

// toKey puts the player on the key.
func toKey(t *testing.T, r *Runner) {
	t.Helper()
	h := r.Game.rules.(*cartridgeRules).hazards[0]
	s := make([]screen.Sprite, h.Sprites())
	h.Draw(s)
	r.Game.Jumpman.X, r.Game.Jumpman.Y = s[0].X, s[0].Y
	frames(t, r, 3)
}

// catchKey takes 8 bombs and the key, and waits for the second screen.
func catchKey(t *testing.T, r *Runner) {
	t.Helper()
	untilAppeared(t, r)
	for i := range 8 {
		takeAt(t, r, i)
	}
	if r.Game.onSecond {
		t.Fatal("the second screen comes without the key")
	}
	toKey(t, r)
	if !r.Game.onSecond {
		t.Fatal("the gold key doesn't open the second screen")
	}
	frames(t, r, screenFrames)
}

// TestSecondScreen: the key kills until 8 bombs are taken; then it opens the
// second screen, black while it's drawn, with the bombs left carried over, its
// own points a bomb and its own bullets.
func TestSecondScreen(t *testing.T) {
	r, _ := keyLevel(t, 4)
	untilAppeared(t, r)
	toKey(t, r)
	frames(t, r, 3) // a tick
	if r.Game.onSecond || !r.Game.Jumpman.Fall.Falling {
		t.Error("the key doesn't kill before 8 bombs")
	}

	in := new([2]input.Controller)
	c := keyCartridge(t)
	c.Levels[29].Second.Bullets = 4
	r = startLevel(t, c, in, LevelPlay{Level: 30, Speed: 4, Lives: 4})
	g := r.Game
	untilAppeared(t, r)
	for i := range 8 {
		takeAt(t, r, i)
	}
	toKey(t, r)
	p := g.field.(*pixelField)
	x, y := g.Jumpman.X, g.Jumpman.Y
	if !p.blank || p.shown[2] != 1 || p.shown[8] != 1 {
		t.Errorf("as it's drawn: blank %v, girders in %d, bombs in %d", p.blank, p.shown[2], p.shown[8])
	}
	frames(t, r, 20)
	if g.Jumpman.X != x || g.Jumpman.Y != y {
		t.Error("the player moves while it's drawn")
	}
	frames(t, r, 10)
	if p.blank || p.shown[2] == 1 || g.BombsLeft != 4 || g.Players.Cur().Score != 800 {
		t.Errorf("then: blank %v, girders in %d, %d bombs left, score %d; want false, seen, 4, 800", p.blank, p.shown[2], g.BombsLeft, g.Players.Cur().Score)
	}
	if b := g.rules.(*cartridgeRules).bullets; b == nil || g.cartLevel() != c.Levels[29].Second {
		t.Error("no bullets, or not the second screen's level")
	}
}

// TestSecondScreenBombs: 500 a bomb there, and a fine takes points back.
func TestSecondScreenBombs(t *testing.T) {
	r, _ := keyLevel(t, 4)
	catchKey(t, r)
	for _, tt := range []struct{ bomb, score int }{{0, 1300}, {1, 1400}, {3, 1900}, {2, 2000}} {
		takeAt(t, r, tt.bomb)
		if s := r.Game.Players.Cur().Score; s != tt.score {
			t.Errorf("bomb %d: score %d, want %d", tt.bomb+1, s, tt.score)
		}
	}
	for n := 0; r.Outcome() == Playing && n < 600; n++ {
		frames(t, r, 1)
	}
	if r.Outcome() != Completed {
		t.Errorf("the 4 bombs taken: %v, want completed", r.Outcome())
	}
}

// TestSecondScreenDeath: a life lost there ends the level, and the last one the
// game.
func TestSecondScreenDeath(t *testing.T) {
	for lives, want := range map[byte]Outcome{4: Completed, 1: OutOfLives} {
		r, _ := keyLevel(t, lives)
		catchKey(t, r)
		r.Game.startFall()
		for n := 0; r.Outcome() == Playing && n < 2000; n++ {
			frames(t, r, 1)
		}
		if p := r.Game.Players.Cur(); r.Outcome() != want || p.Lives != lives-1 {
			t.Errorf("%d lives: %v with %d, want %v with %d", lives, r.Outcome(), p.Lives, want, lives-1)
		}
	}
}

// TestSecondScreenTurns: the next player starts on the first screen, with all
// its bombs, though the one before left from the second; so does the level after,
// and a game started again there.
func TestSecondScreenTurns(t *testing.T) {
	in := new([2]input.Controller)
	c := keyCartridge(t)
	c.Levels = append(c.Levels[:30:30], c.Levels[29])
	r := startLevel(t, c, in, LevelPlay{Level: 30, Speed: 4, Lives: 4, Game: true})
	g := r.Game
	g.Players.Count = 2
	for i := range 2 {
		g.Players.All[i] = Player{Speed: 4, Lives: 4}
	}
	fresh := func(level, player int) {
		t.Helper()
		for n := 0; int(g.Level) != level || int(g.Players.Current) != player; n++ {
			if n > 5000 {
				t.Fatalf("level %d, player %d never comes: at level %d, player %d", level, player+1, g.Level, g.Players.Current+1)
			}
			frames(t, r, 1)
		}
		untilAppeared(t, r)
		if g.onSecond || g.BombsLeft != 12 || len(g.field.(*pixelField).shapes.Bombs) != 12 || g.rules.secondScreen() {
			t.Errorf("level %d, player %d: second screen %v, %d bombs left", level, player+1, g.onSecond, g.BombsLeft)
		}
	}
	die := func() {
		t.Helper()
		for i := range 8 {
			takeAt(t, r, i)
		}
		if toKey(t, r); !g.onSecond {
			t.Fatal("no second screen")
		}
		frames(t, r, screenFrames)
		g.startFall()
	}
	fresh(30, 0)
	die()
	fresh(30, 1)
	die()
	fresh(31, 0)
	if g.Players.All[0].Lives != 3 || g.Players.All[1].Lives != 3 {
		t.Errorf("%d and %d lives, want 3 each", g.Players.All[0].Lives, g.Players.All[1].Lives)
	}
	die()
	in[0].Keys[input.KeyStar] = true
	frames(t, r, 5)
	in[0].Keys[input.KeyStar] = false
	frames(t, r, 300)
	if g.onSecond {
		t.Error("the game started again is still on the second screen")
	}
}

// TestFineLife: points taken back past an extra life don't give it again.
func TestFineLife(t *testing.T) {
	r, _ := keyLevel(t, 4)
	untilAppeared(t, r)
	p := r.Game.Players.Cur()
	p.Score = r.Game.Cartridge.ExtraLifeEvery() - 50
	r.Game.addScore(100)
	r.Game.takeScore(144)
	r.Game.addScore(500)
	if p.Lives != 5 {
		t.Errorf("%d lives, want 5", p.Lives)
	}
	p.Score = 2*r.Game.Cartridge.ExtraLifeEvery() - 50
	if r.Game.addScore(100); p.Lives != 6 {
		t.Errorf("%d lives at the next, want 6", p.Lives)
	}
}

// TestFineNewGame: a life got before points were taken back doesn't cost the
// next game its own.
func TestFineNewGame(t *testing.T) {
	r, _ := keyLevel(t, 4)
	untilAppeared(t, r)
	p := r.Game.Players.Cur()
	p.Score = r.Game.Cartridge.ExtraLifeEvery() - 50
	r.Game.addScore(100)
	r.Game.takeScore(144)
	r.Game.newGame()
	p = r.Game.Players.Cur()
	lives := p.Lives
	if r.Game.addScore(r.Game.Cartridge.ExtraLifeEvery()); p.Lives != lives+1 {
		t.Errorf("%d lives, want %d", p.Lives, lives+1)
	}
}
