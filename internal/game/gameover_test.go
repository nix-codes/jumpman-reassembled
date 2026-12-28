package game

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"jumpman/internal/cartridge"
	"jumpman/internal/input"
	"jumpman/internal/screen"
)

// faithfulGame starts the faithful cartridge's game n for players at its menu.
func faithfulGame(t *testing.T, n, players int) menuGame {
	t.Helper()
	for _, c := range cartridge.Included() {
		if c.GameOver == cartridge.Melt {
			m := startMenuGame(t, c)
			m.run(30)
			m.press(func(c *input.Controller) { c.FireLeft = true }) // the title
			m.run(30)
			m.key(n)
			m.key(players)
			m.alive()
			return m
		}
	}
	t.Fatal("no cartridge melts")
	return menuGame{}
}

// at is the colour at x, y of the screen's pixels.
func (m menuGame) at(x, y int) byte {
	if p := m.Game.Screen.Panel; p != nil && y >= screen.PlayHeight {
		return p[y-screen.PlayHeight][x]
	}
	if p := m.Game.Screen.Pixels; p != nil && y < screen.PlayHeight {
		return p[y][x]
	}
	return 0
}

// inScores is whether the final scores show: the F's stem.
func (m menuGame) inScores() bool {
	return m.at(22, finalScoreY+2) == finalWords && m.at(22, finalScoreY+15) == finalWords
}

// inTops is whether the high scores show: the T of TOP SCORES and the H of HIGH
// BONUS.
func (m menuGame) inTops() bool {
	const t, h = meltLeft + 5*wideWidth + 6, meltLeft + 5*wideWidth + 3
	bonus := topsY + 8*topsList
	return m.at(t, topsY) == 0 && m.at(t, topsY+1) != 0 && m.at(t, topsY+7) != 0 && m.at(t, topsY+8) == 0 &&
		m.at(h, bonus) == 0 && m.at(h, bonus+1) != 0 && m.at(h, bonus+7) != 0 && m.at(h, bonus+8) == 0
}

// inMenu is whether the cartridge's menu shows.
func (m menuGame) inMenu() bool {
	want := new(screen.Bitmap)
	c := m.Game.Cartridge.Menu
	tallText(want, centred(len(c.Title)), 16, c.Title, menuHeading)
	p := m.Game.Screen.Pixels
	return p != nil && bytes.Equal(p[20][80:176], want[20][80:176]) && bytes.Equal(p[26][80:176], want[26][80:176])
}

// TestOnlyFaithfulMelts: no other included cartridge has Jumpman's game over.
func TestOnlyFaithfulMelts(t *testing.T) {
	for _, c := range append(cartridge.Included(), cartridge.JumpmanJunior) {
		if melts := c.GameOver == cartridge.Melt; melts != (c.Title == "JM LEVELS FAITHFUL") {
			t.Errorf("%s: game over %v", c.Title, c.GameOver)
		}
	}
}

// TestGameOverMelts: the last life lost, the screen melts, in as many steps and
// frames as in Jumpman (measured: 306-364 to the scores), shaking and with
// noise; the scores show for their tune's 321, the high scores for 249, and the
// menu comes by itself.
func TestGameOverMelts(t *testing.T) {
	for _, tt := range []struct{ level, wait int }{{1, 0}, {1, 13}, {7, 0}, {10, 5}, {12, 0}, {15, 3}, {25, 0}, {30, 0}} {
		m := faithfulGame(t, 4, 1)
		g := m.Game
		if tt.level > 1 {
			m.GoToLevel(byte(tt.level))
			m.run(1200)
		}
		m.run(tt.wait)
		p := g.Players.Cur()
		p.Lives, p.Score, p.TotalBonus = 1, 50000, 0
		for i := range g.Tops.Scores {
			g.Tops.Scores[i].Points = 50000 // it's no new one
		}
		g.startFall()
		m.until("last life lost", func() bool { return p.Lives == 0 })
		panel := *g.names()
		up, noise, melting := map[int]bool{}, 0, 0
		filled := func() (n int) {
			for y := range screen.PlayHeight {
				for x := range screen.Width {
					if c := m.at(x, y); c != 0 && c != g.Screen.Backdrop {
						n++
					}
				}
			}
			return n
		}
		start := filled()
		for !m.inScores() {
			if melting++; melting > 600 {
				t.Fatalf("level %d: no scores", tt.level)
			}
			if !bytes.Equal(panel[22*32:], g.names()[22*32:]) {
				t.Fatalf("level %d: the panel changes %d frames into the melt", tt.level, melting)
			}
			up[g.Screen.Up] = true
			if g.Sound.Playing() {
				noise++
			}
			if melting == 170 && (filled() == 0 || filled() >= start) {
				t.Errorf("level %d: %d pixels left of %d half way", tt.level, filled(), start)
			}
			m.run(1)
		}
		if melting < 300 || melting > 375 {
			t.Errorf("level %d: %d frames to the scores", tt.level, melting)
		}
		if len(up) != 8 || !up[0] || !up[7] {
			t.Errorf("level %d: shown %v lines higher, want 0-7", tt.level, up)
		}
		if noise < melting-12 {
			t.Errorf("level %d: noise in %d of %d frames", tt.level, noise, melting)
		}
		if g.Screen.Up != 0 {
			t.Errorf("level %d: the scores are shown %d lines higher", tt.level, g.Screen.Up)
		}
		scores := 0
		for ; m.inScores(); scores++ {
			m.run(1)
		}
		if scores != finalFrames {
			t.Errorf("level %d: the scores show for %d frames, want %d", tt.level, scores, finalFrames)
		}
		tops := 0
		for ; m.inTops(); tops++ {
			m.run(1)
		}
		if tops != topsFrames {
			t.Errorf("level %d: the high scores show for %d frames, want %d", tt.level, tops, topsFrames)
		}
		m.run(2)
		if !m.inMenu() {
			t.Errorf("level %d: no menu after the high scores", tt.level)
		}
		// And a new game can be played.
		m.run(20)
		m.key(1)
		m.key(1)
		m.alive()
		if tt.level == 1 && g.Level != 1 || p.Lives != 7 || p.Score >= 50000 {
			t.Errorf("a new game: level %d, %d lives, score %d", g.Level, p.Lives, p.Score)
		}
	}
}

// TestFinalScoresPicture: the scores are where Jumpman's own code shows them.
func TestFinalScoresPicture(t *testing.T) {
	file, err := os.ReadFile("testdata/jm-game-over.txt")
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, l := range strings.Split(strings.TrimSpace(string(file)), "\n") {
		if l[0] != ';' {
			want = append(want, l)
		}
	}
	m := faithfulGame(t, 1, 1)
	p := m.Game.Players.Cur()
	p.Lives, p.Score, p.TotalBonus = 1, 0, 0
	m.Game.startFall()
	m.until("scores", m.inScores)
	for i, w := range want {
		for _, line := range []int{0, 1} { // of ours to each two there
			var got strings.Builder
			for clock := range 160 {
				switch m.at(meltLeft+(6*clock+3)/4, finalScoreY+2*i+line) {
				case 0:
					got.WriteByte('.')
				case finalWords:
					got.WriteByte('o')
				default:
					got.WriteByte('#')
				}
			}
			// The first number hue is that of the words.
			if g := strings.ReplaceAll(got.String(), "#", "o"); g != strings.ReplaceAll(w, "#", "o") {
				t.Errorf("line %d:\n%s, want\n%s", 2*i+line, g, w)
			}
		}
	}
	first := m.at(meltLeft+146*3/2, finalScoreY+2)
	for range 8 {
		m.run(1)
	}
	if now := m.at(meltLeft+146*3/2, finalScoreY+2); now == first || now == 0 {
		t.Errorf("the number's colour is %d after 8 frames of %d", now, first)
	}
}

// TestGameOverTwo: with two players the first to go has their own game over, and
// the other plays on; the menu comes after the second's. Both see the high scores.
func TestGameOverTwo(t *testing.T) {
	m := faithfulGame(t, 1, 2)
	g := m.Game
	for i := range 2 {
		m.until("their turn", func() bool { return int(g.Players.Current) == i && g.BombsLeft != 0 && g.panelShown })
		m.run(700)
		g.Players.All[i].Lives, g.Players.All[i].Score = 1, 1000*(i+1)
		g.startFall()
		m.until("scores", m.inScores)
		if int(g.Players.Current) != i {
			t.Fatalf("the scores are player %d's, want %d's", g.Players.Current+1, i+1)
		}
		m.until("the end of them", func() bool { return !m.inScores() })
		if !m.inTops() {
			t.Fatalf("no high scores after player %d's scores", i+1)
		}
		m.until("the end of the high scores", func() bool { return !m.inTops() })
		m.run(2)
		if m.inMenu() != (i == 1) {
			t.Fatalf("after player %d's scores: menu %v", i+1, m.inMenu())
		}
	}
}

// TestWonGameDoesNotMelt: from the winning screen straight to the high scores,
// then the menu.
func TestWonGameDoesNotMelt(t *testing.T) {
	m := faithfulGame(t, 1, 1)
	g := m.Game
	m.GoToLevel(8)
	m.run(1200)
	g.BombsLeft = 0
	m.until("winning screen", func() bool { return m.shows("FINAL SCORE:") })
	m.until("the end of it", func() bool { return !m.shows("FINAL SCORE:") })
	if !m.inTops() {
		t.Error("no high scores after the winning screen")
	}
	m.until("the end of the high scores", func() bool { return !m.inTops() })
	m.run(2)
	if !m.inMenu() {
		t.Error("no menu after the high scores")
	}
}

// TestMeltKeys: # goes to the menu from the melt and from the scores.
func TestMeltKeys(t *testing.T) {
	for _, when := range []int{100, 450} {
		m := faithfulGame(t, 1, 1)
		g := m.Game
		g.Players.Cur().Lives = 1
		g.startFall()
		m.until("last life lost", func() bool { return g.Players.Cur().Lives == 0 })
		m.run(when)
		m.key(input.KeyHash)
		if !m.inMenu() || g.Screen.Up != 0 {
			t.Errorf("# after %d frames: menu %v, %d lines higher", when, m.inMenu(), g.Screen.Up)
		}
	}
}
