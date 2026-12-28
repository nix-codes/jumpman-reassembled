package game

import (
	"strings"
	"testing"

	"jumpman/internal/cartridge"
	"jumpman/internal/data"
	"jumpman/internal/input"
	"jumpman/internal/psg"
	"jumpman/internal/screen"
	"jumpman/internal/soundset"
)

// menuGame is a game on a cartridge with a menu of its own, and its player's
// hands.
type menuGame struct {
	*Runner
	t  *testing.T
	in *[2]input.Controller
}

// newMenuGame starts a cartridge of 4 levels the player stands in, with the games A (1-2), B
// (3-4) and R (at random from 3).
func newMenuGame(t *testing.T) menuGame {
	t.Helper()
	l := standingLevel()
	l.Bonus = 1000
	levels := cartridge.Levels([]data.Level{l, l, l, l})
	win := &cartridge.Win{LifeBonus: 100, Towers: []cartridge.Tower{{X: 68, Floors: 8, Lit: true}}}
	return startMenuGame(t, &cartridge.Cartridge{Title: "MENU", Levels: levels, SoundSet: soundset.JM, Menu: &cartridge.Menu{
		Title: "GAMES", Games: []cartridge.MenuGame{
			{Name: "A", First: 1, Last: 2, Win: win}, {Name: "B", First: 3, Last: 4, Win: win}, {Name: "R", First: 3, Random: true}}}})
}

func startMenuGame(t *testing.T, c *cartridge.Cartridge) menuGame {
	in := new([2]input.Controller)
	return menuGame{Start(c, psg.NewPSG(), in), t, in}
}

func (m menuGame) run(n int) {
	m.t.Helper()
	for range n {
		if err := m.Frame(); err != nil {
			m.t.Fatal(err)
		}
	}
}

// until runs until what is so.
func (m menuGame) until(what string, is func() bool) {
	m.t.Helper()
	for n := 0; !is(); n++ {
		if n == 6000 {
			m.t.Fatalf("no %s after %d frames: level %d", what, n, m.Game.Level)
		}
		m.run(1)
	}
}

// press holds what set sets for 10 frames, then nothing for 10.
func (m menuGame) press(set func(c *input.Controller)) {
	m.t.Helper()
	set(&m.in[0])
	m.run(10)
	m.in[0] = input.Controller{}
	m.run(10)
}

func (m menuGame) key(n int) {
	m.t.Helper()
	m.press(func(c *input.Controller) { c.Keys[n] = true })
}

func (m menuGame) alive() {
	m.t.Helper()
	m.until("play", func() bool { return m.Game.BombsLeft != 0 })
	m.run(700)
}

// win takes all the level's bombs, and waits for level.
func (m menuGame) win(level byte) {
	m.t.Helper()
	m.Game.BombsLeft = 0
	m.until("next level", func() bool { return m.Game.Level == level && m.Game.BombsLeft != 0 })
	m.run(700)
}

// shows is whether the text names show s.
func (m menuGame) shows(s string) bool { return strings.Contains(string(m.Game.names()[:]), s) }

// TestGameMenu: up and down pick a game and fire plays it, or its number; then
// the players' number; the first level is the game's, and the speed 4.
func TestGameMenu(t *testing.T) {
	down := func(c *input.Controller) { c.Down = true }
	up := func(c *input.Controller) { c.Up = true }
	fire := func(c *input.Controller) { c.FireLeft = true }
	for _, tt := range []struct {
		name  string
		pick  func(m menuGame)
		level byte
	}{
		{"down, down, fire", func(m menuGame) { m.press(down); m.press(down); m.press(fire) }, 3},
		{"fire first does nothing", func(m menuGame) { m.press(fire); m.press(down); m.press(fire) }, 1},
		{"round upwards", func(m menuGame) { m.press(down); m.press(up); m.press(fire) }, 3},
		{"2", func(m menuGame) { m.key(9); m.key(2) }, 3},
	} {
		m := newMenuGame(t)
		m.run(30)
		tt.pick(m)
		if m.Game.Level != 0 {
			t.Fatalf("%s: on level %d before the number of players", tt.name, m.Game.Level)
		}
		m.key(2)
		m.alive()
		g := m.Game
		if g.Level != tt.level || g.Players.Count != 2 || g.Players.All[1].Speed != 4 || g.Players.All[0].Lives != 4 {
			t.Errorf("%s: level %d, %d players, speed %d, want level %d, 2 and 4", tt.name, g.Level, g.Players.Count, g.Players.All[1].Speed, tt.level)
		}
	}
}

// TestGameWon: a game ends with its last level: 100 points a life, the
// winning screen, the high scores; then # goes back to the menu.
func TestGameWon(t *testing.T) {
	m := newMenuGame(t)
	m.run(30)
	m.key(1)
	m.key(1)
	m.alive()
	m.win(2)
	g := m.Game
	p := &g.Players.All[0]
	p.Lives = 3
	score, bonus := p.Score, p.TotalBonus
	if bonus == 0 {
		t.Error("level 1's bonus isn't in the total")
	}
	g.BombsLeft = 0
	m.until("winning screen", func() bool { return m.shows("FINAL SCORE:") })
	if last := p.TotalBonus - bonus - 300; last <= 0 || p.Score < score+last+300 {
		t.Errorf("score %d after %d, total bonus %d after %d: want level 2's bonus and 300 more", p.Score, score, p.TotalBonus, bonus)
	}
	m.run(60)
	if m.Game.Screen.Pixels == nil || m.Game.Screen.Pixels[screen.PlayHeight-1][68] != towerColour {
		t.Error("no tower")
	}
	m.until("high scores", func() bool { return !m.shows("FINAL SCORE:") })
	for range 60 { // enters the initials
		m.press(func(c *input.Controller) { c.FireLeft = true })
	}
	if p.Lives != 0 || g.Level != 2 {
		t.Errorf("%d lives, level %d, want the game over on 2", p.Lives, g.Level)
	}
	m.key(input.KeyHash)
	m.key(2)
	m.key(1)
	m.alive()
	if g.Level != 3 || p.Score != 0 || p.TotalBonus != 0 {
		t.Errorf("level %d, score %d, total bonus %d in a new game, want 3, 0, 0", g.Level, p.Score, p.TotalBonus)
	}
}

// TestGameWonTwo: both players win, one after the other, but not one who is
// out of lives.
func TestGameWonTwo(t *testing.T) {
	for _, lives := range []byte{4, 0} {
		m := newMenuGame(t)
		m.run(30)
		m.key(2)
		m.key(2)
		m.alive()
		g := m.Game
		g.Level, g.Players.Current, g.Players.All[0].Lives = 4, 1, lives // the last turn
		g.BombsLeft = 0
		wins := map[byte]bool{}
		for i := range 9000 {
			m.in[0].FireLeft = i%40 < 20 // enters the initials
			m.run(1)
			if m.shows("FINAL SCORE:") {
				wins[g.Players.Current] = true
			}
		}
		if !wins[1] || wins[0] != (lives != 0) || g.Players.All[0].Lives != 0 || g.Players.All[1].Lives != 0 {
			t.Errorf("player 1 with %d lives: winners %v, lives %d and %d after", lives, wins, g.Players.All[0].Lives, g.Players.All[1].Lives)
		}
	}
}

// TestRandomGame starts at its first level and goes on at any, the
// cartridge's last too.
func TestRandomGame(t *testing.T) {
	m := newMenuGame(t)
	m.run(30)
	m.key(3)
	m.key(1)
	m.alive()
	if m.Game.Level != 3 {
		t.Fatalf("starts on level %d, want 3", m.Game.Level)
	}
	seen := map[byte]bool{}
	for range 30 {
		m.Game.BombsLeft = 0
		m.until("next level", func() bool { return m.Game.BombsLeft != 0 })
		m.run(500)
		seen[m.Game.Level] = true
	}
	if len(seen) != 4 {
		t.Errorf("levels %v in 30, want all 4", seen)
	}
}

// TestSpeedKeys: 1 to 8 in play are the speed from the next life on, only in a
// game picked from a cartridge's own menu.
func TestSpeedKeys(t *testing.T) {
	m := newMenuGame(t)
	m.run(30)
	m.key(1)
	m.key(1)
	m.alive()
	g := m.Game
	m.key(7)
	if g.Players.Cur().Speed != 4 || g.names()[speedPos] != '7' {
		t.Errorf("speed %d, the panel's %c, want 4 until the next life, and 7", g.Players.Cur().Speed, g.names()[speedPos])
	}
	g.startFall()
	m.run(900)
	if g.Players.Cur().Speed != 7 || g.Players.Cur().Lives != 3 {
		t.Errorf("speed %d, %d lives, want 7 and 3", g.Players.Cur().Speed, g.Players.Cur().Lives)
	}
	// The key that ends a pause isn't a speed.
	m.key(0)
	m.key(8)
	if g.Players.Cur().NextSpeed != 0 {
		t.Errorf("speed %d asked for by ending a pause", g.Players.Cur().NextSpeed)
	}
	// While the player dies, for the next life; and as a level opens.
	g.startFall()
	m.until("death", func() bool { return !g.Jumpman.Fall.Falling })
	m.run(20)
	m.key(2)
	m.run(900)
	if g.Players.Cur().Speed != 2 {
		t.Errorf("speed %d after 2 as they died", g.Players.Cur().Speed)
	}
	g.BombsLeft = 0
	m.until("level 2", func() bool { return g.Level == 2 && g.BombsLeft != 0 })
	m.key(6)
	m.run(900)
	if g.Players.Cur().Speed != 6 || g.names()[speedPos] != '6' {
		t.Errorf("speed %d, the panel's %c, after 6 as the level opened", g.Players.Cur().Speed, g.names()[speedPos])
	}

	// The answer to the number of players, held, isn't one either.
	m = newMenuGame(t)
	m.run(30)
	m.key(1)
	m.in[0].Keys[1] = true
	m.run(800)
	m.in[0] = input.Controller{}
	if m.Game.Players.Cur().Speed != 4 {
		t.Errorf("speed %d with the players' key held, want 4", m.Game.Players.Cur().Speed)
	}

	r := Start(nil, psg.NewPSG(), m.in)
	r.GoToLevel(1)
	m = menuGame{r, t, m.in}
	m.run(700)
	m.key(7)
	if c := m.Game.names()[speedPos]; c != '3' || m.Game.Players.Cur().NextSpeed != 0 {
		t.Errorf("Jumpman Junior's speed is %c after 7, want 3", c)
	}
}

// TestFaithfulMenu: the faithful cartridge offers JM's games, which between
// them have each of its levels, and is the only one with a menu.
func TestFaithfulMenu(t *testing.T) {
	for _, c := range cartridge.Included() {
		if c.Title != "JM LEVELS FAITHFUL" {
			if c.Menu != nil {
				t.Errorf("%s has a menu of its own", c.Title)
			}
			continue
		}
		var got []string
		next := 1
		for i, mg := range c.Menu.Games {
			got = append(got, mg.Name)
			if i < 3 {
				if mg.First != next {
					t.Errorf("%s starts at %d, want %d", mg.Name, mg.First, next)
				}
				next = mg.Last + 1
			}
		}
		if s := strings.Join(got, ","); s != "BEGINNER,INTERMEDIATE,ADVANCED,GRAND LOOP,RANDOMIZER" || next != len(c.Levels)+1 {
			t.Errorf("games %s, up to level %d", s, next-1)
		}
		// The random game gives any of level 25's mazes.
		g := New(c, psg.NewPSG(), new([2]input.Controller))
		g.Rand, g.Level = randSeed, 25
		mazes := map[*cartridge.Level]bool{}
		for range 100 {
			mazes[c.Levels[24].For(int(g.randomVariant()))] = true
		}
		if len(mazes) != 3 {
			t.Errorf("%d of level 25's mazes at random, want 3", len(mazes))
		}
		// Through the debug tools to the last level: its first game's win.
		m := startMenuGame(t, c)
		m.run(30)
		m.GoToLevel(30)
		m.run(1200)
		m.Game.BombsLeft = 0
		m.until("winning screen", func() bool { return m.shows("FINAL SCORE:") })
	}
}
