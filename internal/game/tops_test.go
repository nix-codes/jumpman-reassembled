package game

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"jumpman/internal/cartridge"
	"jumpman/internal/input"
)

// toTops starts game n and loses it, or wins it, with a score and a total bonus,
// to the first frame of the high scores.
func toTops(t *testing.T, n int, won bool, score, bonus int) menuGame {
	t.Helper()
	m := faithfulGame(t, n, 1)
	g := m.Game
	p := g.Players.Cur()
	end := m.inScores
	if won {
		m.GoToLevel(byte(g.picked.Last))
		m.run(1200)
		g.BombsLeft = 0
		end = func() bool { return m.shows("FINAL SCORE:") }
	} else {
		p.Lives = 1
		g.startFall()
	}
	m.until("scores", end)
	p.Score, p.TotalBonus = score, bonus
	m.until("high scores", m.inTops)
	return m
}

// TestTopsPicture: the lists, two new lines in them, are where and as Jumpman's
// own code shows them.
func TestTopsPicture(t *testing.T) {
	file, err := os.ReadFile("testdata/jm-high-scores.txt")
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, l := range strings.Split(strings.TrimSpace(string(file)), "\n") {
		if l[0] != ';' {
			want = append(want, l)
		}
	}
	m := toTops(t, 1, false, 14025, 5000)
	for i, w := range want {
		var got strings.Builder
		for clock := range 160 {
			c, ch := m.at(meltLeft+(6*clock+3)/4, topsY+i), byte('h')
			switch c {
			case 0:
				ch = '.'
			case topsWhite:
				ch = 'o'
			case topsNumbers:
				ch = 'n'
			case topsGreen:
				ch = 's'
			}
			if i < 8 || i >= 96 && i < 104 { // a heading's hue can be any
				ch = 'h'
				if c == 0 {
					ch = '.'
				}
			}
			got.WriteByte(ch)
		}
		if g := got.String(); g != w {
			t.Errorf("line %d:\n%s, want\n%s", i, g, w)
		}
	}
	// The man goes after 16 frames and is back after 32; the heading's hue changes.
	man := func() bool { return m.at(meltLeft+topsMarker*wideWidth+6, topsY+8*6+3) != 0 }
	hue := m.at(74, topsY+1)
	for frame := range 64 {
		if man() != (frame/16%2 == 0) {
			t.Fatalf("frame %d: the man shows: %v", frame, man())
		}
		if now := m.at(74, topsY+1); frame == 8 && now == hue {
			t.Errorf("the heading is %d still after 8 frames", now)
		}
		m.run(1)
	}
}

// TestTopsLetter: the game's letter is only for a won game, but a random game
// has its own always, as in Jumpman.
func TestTopsLetter(t *testing.T) {
	for _, tt := range []struct {
		game int
		won  bool
		want string
	}{{1, false, ""}, {5, false, "R"}, {1, true, "B"}, {2, true, "I"}, {3, true, "A"}, {4, true, "G"}} {
		m := toTops(t, tt.game, tt.won, 20000, 10)
		if got := m.Game.Tops.Scores[0]; got.Points != 20000 || got.Letter != tt.want {
			t.Errorf("game %d, won %v: %+v, want letter %q", tt.game, tt.won, got, tt.want)
		}
		if m.Game.Tops.Bonuses[8].Points != 2900 {
			t.Errorf("a bonus of 10 changed the other list")
		}
	}
}

// TestTopsEnter: entering the initials with the input the original was given,
// they change and go on in the frames measured there, go in both lists, and are
// saved; the fanfare's 353 frames later comes the menu.
func TestTopsEnter(t *testing.T) {
	m := toTops(t, 1, false, 14025, 5000)
	g := m.Game
	var saved *cartridge.HighScores
	savedAt := 0
	frame := 1 // JM's, whose first letter shows as the entry starts, on 1
	g.SaveTops = func(h *cartridge.HighScores) { saved, savedAt = h, frame }
	type held struct {
		from, to int
		in       input.Controller
	}
	up, down, fire := input.Controller{Up: true}, input.Controller{Down: true}, input.Controller{FireLeft: true}
	inputs := []held{{0, 60, up}, {80, 82, fire}, {140, 200, down}, {220, 222, fire}, {300, 302, fire}}
	changes := map[string]int{}
	order := []string{}
	for !m.inMenu() {
		if s := g.Tops.Scores[4].Initials; m.inTops() {
			if b := g.Tops.Bonuses[2].Initials; b != s {
				t.Fatalf("frame %d: %q in one list, %q in the other", frame, s, b)
			}
			if _, ok := changes[s]; !ok {
				changes[s], order = frame, append(order, s)
			}
		}
		m.in[0] = input.Controller{}
		for _, h := range inputs {
			if frame >= h.from && frame < h.to {
				m.in[0] = h.in
			}
		}
		m.run(1)
		if frame++; frame > 1000 {
			t.Fatal("no menu")
		}
	}
	want := []string{" __", "A__", "B__", "C__", "C _", "CZ_", "CY_", "CX_", "CW_", "CW "}
	if !reflect.DeepEqual(order, want) {
		t.Fatalf("initials %q, want %q", order, want)
	}
	// As the original's trace has them.
	for i, at := range []int{1, 17, 33, 49, 98, 146, 162, 178, 194, 238} {
		if got := changes[want[i]]; got < at-2 || got > at+2 {
			t.Errorf("%q on frame %d, want %d", want[i], got, at)
		}
	}
	if savedAt < 316 || savedAt > 320 {
		t.Errorf("saved on frame %d, want 318", savedAt)
	}
	if frame < 669 || frame > 677 {
		t.Errorf("the menu on frame %d, want 671-674", frame)
	}
	if saved == nil || saved.Scores[4] != (cartridge.HighScore{Initials: "CW ", Points: 14025}) || saved.Bonuses[2] != (cartridge.HighScore{Initials: "CW ", Points: 5000}) {
		t.Fatalf("saved %+v", saved)
	}
	if saved.Scores[3].Initials != "DOC" || saved.Scores[5].Initials != "PIG" || saved.Scores[8].Points != 12000 {
		t.Errorf("a tie goes below, and the last line out: %+v", saved.Scores)
	}
	if err := saved.Check(); err != nil {
		t.Error(err)
	}
	if g.Cartridge.HighScores.Scores[4].Initials != "PIG" {
		t.Error("the cartridge's own list has changed")
	}
}

// TestTopsHeldFire: fire held enters blanks, 17 frames each, as in Jumpman.
func TestTopsHeldFire(t *testing.T) {
	m := toTops(t, 5, false, 20000, 100)
	n := 0
	m.Game.SaveTops = func(h *cartridge.HighScores) { n = -n }
	m.in[0].FireRight = true
	for ; n >= 0 && n < 200; n++ {
		m.run(1)
	}
	if n > -48 || n < -54 {
		t.Errorf("saved after %d frames, want 51", -n)
	}
	if got := m.Game.Tops.Scores[0].Initials; got != "   " {
		t.Errorf("initials %q", got)
	}
}

// TestOnlyFaithfulTops: no other included cartridge has Jumpman's high scores.
func TestOnlyFaithfulTops(t *testing.T) {
	for _, c := range append(cartridge.Included(), cartridge.JumpmanJunior) {
		if has := c.HighScores != nil; has != (c.Title == "JM LEVELS FAITHFUL") {
			t.Errorf("%s: high scores %v", c.Title, has)
		}
	}
}
