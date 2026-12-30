package modern

import (
	"math"
	"testing"

	"jumpman/internal/cartridge"
	"jumpman/internal/data"
	"jumpman/internal/game"
	"jumpman/internal/input"
	"jumpman/internal/psg"
)

// press holds key n for a few frames, then lets it go.
func press(t *testing.T, r *game.Runner, k *Look, in *[2]input.Controller, n int) {
	t.Helper()
	in[0].Keys[n] = true
	play(t, r, k, 8)
	in[0] = input.Controller{}
	play(t, r, k, 40)
}

// until plays until the page of kind shows.
func until(t *testing.T, r *game.Runner, k *Look, kind game.PageKind, frames int) {
	t.Helper()
	for range frames {
		play(t, r, k, 1)
		if p := r.Game.Page(); p != nil && p.Kind == kind {
			if !Shows(r.Game) || k.page == nil || k.page.Kind != kind {
				t.Fatalf("page %d isn't shown", kind)
			}
			return
		}
	}
	t.Fatalf("no page %d", kind)
}

// A pause's line names the keyboard's key, and nothing else on the panel changes.
func TestPauseHelp(t *testing.T) {
	r := startLevel(t, nil, 1, new([2]input.Controller))
	var k Look
	play(t, r, &k, 500)
	names := r.Game.Screen.Names()
	if withPauseHelp(names) != names {
		t.Error("it's paused before it is")
	}
	r.Game.PauseKey()
	play(t, r, &k, 20)
	names = r.Game.Screen.Names()
	got := withPauseHelp(names)
	if s := string(got[23*columns+2:][:len(pauseHelp)]); s != pauseHelp || len(pauseHelp) != len(data.PauseText[0].Chars) {
		t.Errorf("the panel says %q", s)
	}
	if string(got[:23*columns+2]) != string(names[:23*columns+2]) || got == names {
		t.Error("more than that changes")
	}
}

// Junior's screens, from its title to the high scores, show what the original's
// say, and a level between them is shown as ever.
func TestPages(t *testing.T) {
	t.Parallel()
	var k Look
	in := new([2]input.Controller)
	r := game.Start(nil, psg.NewPSG(), in)
	t.Cleanup(r.Stop)
	g := r.Game

	until(t, r, &k, game.TitlePage, 5)
	for f := range 700 {
		play(t, r, &k, 1)
		if k.page == nil || k.page.Kind != game.TitlePage {
			break
		}
		if at := k.figure.At; k.figure.Shown && (at.Y != juniorSignTop || math.Abs(at.X-float64(g.Jumpman.X)-5) > 4) || k.figure.Coming {
			t.Fatalf("frame %d: he's at %v, the game has him at %d", f, at, g.Jumpman.X)
		}
	}

	until(t, r, &k, game.MenuPage, 400)
	play(t, r, &k, 30)
	if q, a := k.page.asked(0); q != "NUMBER OF PLAYERS (1-4)" || a != 0 {
		t.Errorf("asked %q, answered %q", q, a)
	}
	press(t, r, &k, in, 2)
	if _, a := k.page.asked(0); a != '2' || !k.page.Men[0].Shown || k.page.Men[1].Shown || k.page.Men[0].Pose != standing {
		t.Errorf("answered %q; the men: %v, %v", a, k.page.Men[0].Shown, k.page.Men[1].Shown)
	}
	press(t, r, &k, in, 5)
	if q, a := k.page.asked(1); q != "PLAYER #1  SPEED (1-8)" && q != "PLAYER #1 SPEED (1-8)" || a != '5' || k.page.Men[0].Pose != running || !k.page.Men[1].Shown {
		t.Errorf("asked %q, answered %q", q, a)
	}
	press(t, r, &k, in, 1)
	play(t, r, &k, 20)
	if g.Page() != nil || k.page != nil || !k.shown || len(k.level.Bombs) == 0 {
		t.Fatal("no level after the menu")
	}

	until(t, r, &k, game.GetReadyPage, 1000)
	if n := k.page.ready(); n != 0 || k.page.Players.Count != 2 {
		t.Errorf("player %d of %d is to get ready", n+1, k.page.Players.Count)
	}
	for f := 0; g.Page() != nil; f++ {
		if f > 400 {
			t.Fatal("GET READY stays")
		}
		play(t, r, &k, 1)
	}
	play(t, r, &k, 5)
	if k.page != nil || len(k.level.Bombs) == 0 {
		t.Fatal("no level after GET READY")
	}

	g.Players.All[0].Lives, g.Players.All[0].Score = 1, 12300
	in[0].Left = true
	until(t, r, &k, game.TotalScorePage, 3000)
	in[0] = input.Controller{}
	until(t, r, &k, game.HighScoresPage, 600)
	play(t, r, &k, 10)
	if n := k.page.added(); n != 0 || !k.page.Men[0].Shown || k.page.Cursor != scoresFirst*columns+scoresName {
		t.Errorf("the new line is %d, the cursor at %d", n, k.page.Cursor)
	}
	in[0].FireLeft = true
	play(t, r, &k, 4)
	in[0] = input.Controller{}
	play(t, r, &k, 20)
	if k.page.Cursor != scoresFirst*columns+scoresName+1 {
		t.Errorf("after a letter the cursor is at %d", k.page.Cursor)
	}
}

// The ending, the original's and the remade, has its building, fires, birds and dancer where the game has them.
func TestEnding(t *testing.T) {
	t.Parallel()
	t.Run("original", func(t *testing.T) { t.Parallel(); testEnding(t, nil) })
	t.Run("remade", func(t *testing.T) { t.Parallel(); testEnding(t, remade(t)) })
}

func testEnding(t *testing.T, cart *cartridge.Cartridge) {
	var k Look
	in := new([2]input.Controller)
	r := game.Start(cart, psg.NewPSG(), in)
	t.Cleanup(r.Stop)
	r.Game.DebugLevel = 12
	until(t, r, &k, game.MenuPage, 1200)
	play(t, r, &k, 30)
	press(t, r, &k, in, 1)
	press(t, r, &k, in, 3)
	play(t, r, &k, 500)
	r.Game.BombsLeft = 0
	until(t, r, &k, game.EndingPage, 3000)
	play(t, r, &k, 3)
	if n, l := len(k.level.Girders), len(k.level.Ladders); n < 2 || l != 4 {
		t.Errorf("%d girders and %d ladders", n, l)
	}
	for f := 0; r.Game.Page() != nil; f++ {
		if f > 700 {
			t.Fatal("it stays")
		}
		if d := k.figure.At.X - float64(r.Game.Jumpman.X) - 5; f > 2 && (len(k.fires) != 2 || math.Abs(d) > 6 || k.figure.Coming || k.hurt > 0) {
			t.Fatalf("frame %d: %d fires, he's %v off", f, len(k.fires), d)
		}
		if f == 100 && len(k.birds) != 3 {
			t.Errorf("%d birds", len(k.birds))
		}
		play(t, r, &k, 1)
	}
}

// Jumpman's menu shows the game that's picked, and then asks for the players.
func TestGameMenu(t *testing.T) {
	t.Parallel()
	var k Look
	in := new([2]input.Controller)
	r := game.Start(jumpman(t), psg.NewPSG(), in)
	t.Cleanup(r.Stop)
	play(t, r, &k, 100)
	in[0].FireLeft = true
	until(t, r, &k, game.GameMenuPage, 20)
	in[0] = input.Controller{}
	play(t, r, &k, 20)
	if k.page.Picked != -1 || !k.theme.Headquarters || len(k.page.Games.Games) != 5 {
		t.Errorf("the menu starts with game %d", k.page.Picked)
	}
	for want := range 2 {
		in[0].Down = true
		play(t, r, &k, 4)
		in[0] = input.Controller{}
		play(t, r, &k, 30)
		if k.page.Picked != want || math.Abs(k.page.Bar-float64(want)) > 0.05 {
			t.Errorf("game %d is picked, the bar is at %v, want %d", k.page.Picked, k.page.Bar, want)
		}
	}
	in[0].FireLeft = true
	until(t, r, &k, game.PlayersPage, 20)
	in[0] = input.Controller{}
	play(t, r, &k, 20)
	press(t, r, &k, in, 2)
	until(t, r, &k, game.GetReadyPage, 1500)
	if !k.theme.Headquarters {
		t.Error("GET READY isn't at Headquarters")
	}
}

// The cartridge menu's man goes to the one picked, over its game's backdrop,
// and a game that starts leaves nothing of it.
func TestCarts(t *testing.T) {
	t.Parallel()
	var k Look
	show := Carts{Heading: "CHOOSE"}
	there := 0
	for i, c := range cartridge.Included() {
		show.Items = append(show.Items, CartItem{Cart: c, Name: c.Title})
		switch c.Modern {
		case cartridge.ModernJumpman:
			there = i
		case cartridge.ModernJunior:
			show.Picked = i
		}
	}
	k.UpdateCarts(show)
	if k.theme.Headquarters || k.carts.Turn != 0 {
		t.Error("it doesn't start with Junior's backdrop")
	}
	show.Picked = there
	k.UpdateCarts(show)
	if !k.theme.Headquarters || k.carts.Turn == 0 || k.carts.last {
		t.Error("the backdrop doesn't change")
	}
	for range 60 {
		k.UpdateCarts(show)
	}
	if d := k.carts.Man.At.Y - cartY(float64(there)) - 6; math.Abs(d) > 0.1 || k.carts.Turn != 0 {
		t.Errorf("he's %v away, the backdrop %v", d, k.carts.Turn)
	}
	r := game.Start(nil, psg.NewPSG(), new([2]input.Controller))
	t.Cleanup(r.Stop)
	play(t, r, &k, 10)
	if k.carts != nil || k.page == nil || k.theme.Headquarters {
		t.Error("the title doesn't take its place")
	}
}

// The other cartridges' screens stay the original's, as their levels do.
func TestPagesNotShown(t *testing.T) {
	t.Parallel()
	plain, err := cartridge.Load("../cartridge/testdata/jm-levels-tiles.json") // has no modern look
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range append(cartridge.Included(), plain) {
		if c.ModernJunior() || c.Modern == cartridge.ModernJumpman {
			continue
		}
		var k Look
		r := game.Start(c, psg.NewPSG(), new([2]input.Controller))
		t.Cleanup(r.Stop)
		play(t, r, &k, 60)
		if Shows(r.Game) {
			t.Errorf("%s: it's shown", c.Title)
		}
	}
}

// The lettering on the title: E, P with its hole, Y and X, which touch.
func TestLogo(t *testing.T) {
	ls := logo()
	if len(ls) < 3 || len(ls) > 5 {
		t.Errorf("%d outlines", len(ls))
	}
	for _, ps := range ls {
		if len(ps) < 4 || len(ps) > 40 {
			t.Errorf("an outline of %d points", len(ps))
		}
	}
}
