package modern

import (
	"math"
	"testing"

	"jumpman/internal/cartridge"
	"jumpman/internal/data"
	"jumpman/internal/game"
	"jumpman/internal/input"
	"jumpman/internal/psg"
	"jumpman/internal/session"
)

// startLevel is a level play of level n of cart (the original if nil).
func startLevel(t *testing.T, cart *cartridge.Cartridge, n byte, controllers *[2]input.Controller) *game.Runner {
	t.Helper()
	r, err := game.StartLevel(cart, psg.NewPSG(), controllers, game.LevelPlay{Level: n, Speed: 3, Lives: 4})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Stop)
	return r
}

func play(t *testing.T, r *game.Runner, k *Look, frames int) {
	t.Helper()
	for range frames {
		if err := r.Frame(); err != nil {
			t.Fatal(err)
		}
		k.Update(r.Game)
	}
}

// Level 1, as it's read from the screen, is what its map says.
func TestReadLevel(t *testing.T) {
	var k Look
	play(t, startLevel(t, nil, 1, new([2]input.Controller)), &k, 560)
	l := k.level
	want := data.Levels[0]
	if len(l.Bombs) != len(want.Bombs) {
		t.Errorf("%d bombs, want %d", len(l.Bombs), len(want.Bombs))
	}
	if len(l.Ladders) != 5 { // the middle one, two at the top, two at the bottom
		t.Errorf("%d ladders, want 5: %v", len(l.Ladders), l.Ladders)
	}
	// The player climbs in the middle of the ladders and ropes.
	for _, d := range l.Ladders {
		found := false
		for _, x := range want.LadderColumns {
			found = found || math.Abs(d.Left+railGap/2-float64(x)-5) <= 1
		}
		if !found {
			t.Errorf("ladder at %v isn't at one of the columns %v", d.Left, want.LadderColumns)
		}
	}
	up, down := 0, 0
	for _, r := range l.Ropes {
		if r.Up {
			up++
			continue
		}
		down++
		if x := byte(r.X - 5); x != want.WavyColumns[0] && x != want.WavyColumns[1] {
			t.Errorf("wavy line at %v isn't at one of the columns %v", r.X, want.WavyColumns)
		}
	}
	if up != 2 || down != 2 {
		t.Errorf("%d ropes up and %d down, want 2 and 2", up, down)
	}
	// Straightened, the girders stay on what the player stands on.
	for _, g := range l.Girders {
		for x := g.Top[0].X + 0.5; x < g.Top[len(g.Top)-1].X; x++ {
			y := g.at(x)
			if l.solid(point{x, y - 2.01}) && !l.solid(point{x, y - 8}) || !l.solid(point{x, y + 1.99}) {
				t.Errorf("girder from %v: its top at x %v is %v, off the pixels", g.Top[0], x, y)
			}
		}
	}
}

// The figure is where the game has the player, a step behind at most, and
// taking a bomb is noticed.
func TestFollowsGame(t *testing.T) {
	s, err := session.Parse("560-655:up\n656-670:left\n900:none")
	if err != nil {
		t.Fatal(err)
	}
	var in [2]input.Controller
	r := startLevel(t, nil, 1, &in)
	var k Look
	poses := map[pose]bool{}
	for f := range 700 {
		in[0] = s.At(f)
		play(t, r, &k, 1)
		if f < 330 { // walking in, or appearing
			continue
		}
		poses[k.figure.Pose] = true
		want := feet(point{float64(r.Game.Jumpman.X), float64(r.Game.Jumpman.Y) + 1})
		if d := k.figure.At.sub(want).len(); d > 2.9 {
			t.Fatalf("frame %d: the figure is at %v, %.1f pixels from the player's %v", f, k.figure.At, d, want)
		}
	}
	if !poses[climbing] || !poses[running] {
		t.Errorf("poses %v, want climbing and running among them", poses)
	}
	if n := len(k.level.Bombs); n != 11 || k.bombs != 12 {
		t.Errorf("%d of %d bombs left, want 11 of 12", n, k.bombs)
	}
	if len(k.fx.chunks) == 0 {
		t.Error("the girder the bomb took didn't break up")
	}
}

// Running, a foot goes back while it's on the ground, about as fast as the
// body goes forwards, and forwards while it's up.
func TestRunsForwards(t *testing.T) {
	const steps = 120
	at := func(i int) joints { return jointsOf(running, -2*math.Pi*(float64(i)+0.5)/steps, 0, 0) }
	for foot := range 2 {
		ground := 0.0
		for i := range steps {
			a, b := at(i).Feet[foot], at(i + 1).Feet[foot]
			switch {
			case a.Y == 0 && b.Y == 0:
				if b.X >= a.X {
					t.Fatalf("foot %d goes forwards on the ground, at step %d", foot, i)
				}
				ground += a.X - b.X
			case a.Y > 0 && b.Y > 0 && b.X <= a.X:
				t.Fatalf("foot %d goes back in the air, at step %d", foot, i)
			}
		}
		if math.Abs(ground-stride/2) > 0.3 {
			t.Errorf("foot %d goes back %.1f pixels on the ground, while the body goes %.1f", foot, ground, stride/2)
		}
	}
}

// He appears from the feet up, over the second the original takes,
// on each level: level 2 starts at the very top of the screen.
func TestAppears(t *testing.T) {
	for _, n := range []byte{1, 2, 3} {
		r := startLevel(t, nil, n, new([2]input.Controller))
		var k Look
		frames, last := 0, 0.0
		for range 560 {
			play(t, r, &k, 1)
			f := &k.figure
			if !f.Shown || !f.Coming {
				if frames > 0 && f.Appear != 1 {
					t.Fatalf("level %d: %v of him is there after he appeared", n, f.Appear)
				}
				continue
			}
			if f.Appear < last || f.Appear > last+0.02 {
				t.Fatalf("level %d: frame %d of appearing: %v of him is there, after %v", n, frames, f.Appear, last)
			}
			last = f.Appear
			frames++
		}
		if frames < 55 || frames > 62 || last < 0.9 {
			t.Errorf("level %d: he appeared over %d frames, up to %v, want about 60 and 1", n, frames, last)
		}
	}
}

// The scarf of a dead player comes to rest on the floor.
func TestScarfRests(t *testing.T) {
	s, err := session.Parse("540-700:left\n2000:none") // off the girder's end
	if err != nil {
		t.Fatal(err)
	}
	var in [2]input.Controller
	r := startLevel(t, nil, 1, &in)
	var k Look
	dead := 0
	for f := range 1100 {
		in[0] = s.At(f)
		was := k.figure.Scarf
		play(t, r, &k, 1)
		if k.figure.Pose != lying {
			if dead > 0 {
				break
			}
			continue
		}
		if dead++; dead < 90 {
			continue
		}
		for i, p := range k.figure.Scarf {
			if d := p.sub(was[i]).len(); d > 0.02 {
				t.Fatalf("dead for %d frames, the scarf's point %d still moves %.3f pixels a frame", dead, i, d)
			}
			if p.Y > k.figure.At.Y {
				t.Fatalf("the scarf's point %d is under the floor", i)
			}
		}
	}
	if dead < 150 {
		t.Errorf("the player lay dead for %d frames, want 150 or more", dead)
	}
}

// Only the original's first three levels have the modern look.
func TestShows(t *testing.T) {
	shows := func(cart *cartridge.Cartridge, n byte) bool {
		var k Look
		r := startLevel(t, cart, n, new([2]input.Controller))
		play(t, r, &k, 560)
		return Shows(r.Game)
	}
	if !shows(nil, 1) {
		t.Error("level 1 isn't shown")
	}
	if !shows(nil, 2) {
		t.Error("level 2 isn't shown")
	}
	if !shows(nil, 3) {
		t.Error("level 3 isn't shown")
	}
	if shows(nil, 4) {
		t.Error("level 4 is shown")
	}
	for _, c := range cartridge.Included() {
		if !c.Original && shows(c, 1) {
			t.Error("another cartridge's level 1 is shown")
		}
	}
}

// Level 2's fires burn where the game has them: none until a bomb is taken,
// then at that bomb's places, from the same frame. The ones before go out.
func TestFires(t *testing.T) {
	s, err := session.Parse("560-600:left\n601-720:right\n2000:none") // two bombs
	if err != nil {
		t.Fatal(err)
	}
	var in [2]input.Controller
	r := startLevel(t, nil, 2, &in)
	var k Look
	var seen [][2]data.YX
	for f := range 900 {
		in[0] = s.At(f)
		play(t, r, &k, 1)
		if !Shows(r.Game) {
			continue
		}
		var lit []point
		for _, f := range k.fires {
			if f.Lit {
				lit = append(lit, f.Base)
			}
		}
		if len(lit) == 0 {
			continue
		}
		found := false
		for _, spots := range data.L2HazardSpots {
			want := map[point]bool{}
			for _, p := range spots {
				if p.Y < 192 { // not hidden
					want[point{float64(p.X) + 5, float64(p.Y) + 11}] = true
				}
			}
			same := len(lit) == len(want)
			for _, p := range lit {
				same = same && want[p]
			}
			if same {
				found = true
				if len(seen) == 0 || seen[len(seen)-1] != spots {
					seen = append(seen, spots)
				}
			}
		}
		if !found {
			t.Fatalf("frame %d: fires at %v, no bomb's places", f, lit)
		}
	}
	if len(seen) == 0 || seen[0] != data.L2HazardSpots[1] {
		t.Errorf("fires at %v, want first those of bomb 1", seen)
	}
}

// A player who runs into a fire burns as they fall; one who falls off a
// girder doesn't.
func TestBurns(t *testing.T) {
	for _, c := range []struct {
		script string
		burns  bool
	}{
		{"560-600:left\n601-900:right\n2000:none", true}, // the bomb, then its fire
		{"560-900:right\n2000:none", false},              // off the end
	} {
		s, err := session.Parse(c.script)
		if err != nil {
			t.Fatal(err)
		}
		var in [2]input.Controller
		r := startLevel(t, nil, 2, &in)
		var k Look
		fell, burnt := false, false
		for f := range 800 {
			in[0] = s.At(f)
			play(t, r, &k, 1)
			fell = fell || k.figure.Pose == tumbling
			burnt = burnt || k.burn > 0
		}
		if !fell || burnt != c.burns {
			t.Errorf("%q: fell %v, burnt %v, want true and %v", c.script, fell, burnt, c.burns)
		}
	}
}

// Level 3's moving ladders are where the game has them, a step behind at
// most, at the columns the player climbs at. They glide, and turn round when
// a bomb is taken. The other levels have none.
func TestMovingLadders(t *testing.T) {
	for _, n := range []byte{1, 2} {
		var k Look
		play(t, startLevel(t, nil, n, new([2]input.Controller)), &k, 560)
		if len(k.ladders) != 0 {
			t.Errorf("level %d has moving ladders: %v", n, k.ladders)
		}
	}

	s, err := session.Parse("560-640:right\n2000:none") // a bomb
	if err != nil {
		t.Fatal(err)
	}
	var in [2]input.Controller
	r := startLevel(t, nil, 3, &in)
	var k Look
	play(t, r, &k, 330)
	bombs, turned := len(k.level.Bombs), false
	for f := 330; f < 760; f++ {
		in[0] = s.At(f)
		was := append([]movingLadder(nil), k.ladders...)
		play(t, r, &k, 1)
		taken := len(k.level.Bombs) < bombs
		bombs = len(k.level.Bombs)
		if len(k.ladders) != 2 || len(was) != 2 {
			t.Fatalf("frame %d: %d moving ladders, want 2", f, len(k.ladders))
		}
		game := spriteLadders(&r.Game.Screen)
		for i, m := range k.ladders {
			if x := byte(m.Left - 1); x != data.Levels[2].LadderColumns[2+i] && x != data.Levels[2].LadderColumns[3-i] {
				t.Fatalf("a moving ladder at %v, not at a column", m.Left)
			}
			for _, g := range game {
				if g.Left == m.Left && (math.Abs(g.Top-m.Top) > 2 || g.Bottom-g.Top != 48 || math.Abs(m.Bottom-m.Top-48) > 0.01) {
					t.Fatalf("frame %d: ladder drawn at %v, the game's is at %v", f, m.ladder, g)
				}
			}
			if d := math.Abs(m.Top - was[i].Top); d > 1.01 {
				t.Fatalf("frame %d: a ladder jumps %.2f pixels", f, d)
			}
		}
		if taken {
			turned = true
			ways := [2]float64{k.ladders[0].Way, k.ladders[1].Way}
			play(t, r, &k, 6)
			f += 6
			if k.ladders[0].Way != -ways[0] || k.ladders[1].Way != -ways[1] {
				t.Errorf("the ladders didn't turn round at a bomb: %v", ways)
			}
		}
	}
	if !turned {
		t.Error("no bomb was taken")
	}
}
