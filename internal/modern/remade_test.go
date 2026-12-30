package modern

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"jumpman/internal/cartridge"
	"jumpman/internal/data"
	"jumpman/internal/game"
	"jumpman/internal/hazard"
	"jumpman/internal/input"
	"jumpman/internal/psg"
	"jumpman/internal/screen"
	"jumpman/internal/session"
)

func remade(t *testing.T) *cartridge.Cartridge {
	t.Helper()
	for _, c := range cartridge.Included() {
		if c.Title == "JUMPMAN JUNIOR REMADE" {
			return c
		}
	}
	t.Fatal("Jumpman Junior Remade isn't included")
	return nil
}

// differs is the first thing k shows that o doesn't show the same, of those
// that don't go by chance (as sparks do), or "".
func (k *Look) differs(o *Look) string {
	a, b := reflect.ValueOf(k).Elem(), reflect.ValueOf(o).Elem()
	for _, name := range strings.Fields(`theme names shown level bombs calm power hurt figure step bullet trail
		fires ladders bars stones letters portals egg chaser birds gust wind blown dark revealed bombAt burn built page`) {
		x, y := a.FieldByName(name), b.FieldByName(name)
		if name == "page" { // each game's own
			if x.IsNil() != y.IsNil() {
				return name
			}
			if x.IsNil() {
				continue
			}
			p, q := *k.page, *o.page
			if *p.Page != *q.Page {
				return "the page's kind"
			}
			p.Page, q.Page = nil, nil
			if !reflect.DeepEqual(p, q) {
				return name
			}
			continue
		}
		// They're unexported: read where they are.
		at := func(v reflect.Value) any { return reflect.NewAt(v.Type(), v.Addr().UnsafePointer()).Elem().Interface() }
		i, j := at(x), at(y)
		if name == "fires" { // each flickers by chance
			i, j = unseeded(k.fires), unseeded(o.fires)
		}
		if !reflect.DeepEqual(i, j) {
			return fmt.Sprintf("%s: %.300s, want %.300s", name, fmt.Sprintf("%+v", i), fmt.Sprintf("%+v", j))
		}
	}
	return ""
}

func unseeded(fs []fire) []fire {
	fs = slices.Clone(fs)
	for i := range fs {
		fs[i].seed = 0
	}
	return fs
}

// The recorded game, from the title through levels 1-4, looks
// the same on Jumpman Junior Remade as on the original, on every frame.
func TestRemadeGame(t *testing.T) {
	t.Parallel()
	s, err := session.Load("testdata/game.txt")
	if err != nil {
		t.Fatal(err)
	}
	var in [2]input.Controller
	orig, again := game.Start(nil, psg.NewPSG(), &in), game.Start(remade(t), psg.NewPSG(), &in)
	t.Cleanup(orig.Stop)
	t.Cleanup(again.Stop)
	var want, got Look
	levels, kinds := map[byte]int{}, map[game.PageKind]bool{}
	for f := range 21900 {
		in[0] = s.At(f)
		play(t, orig, &want, 1)
		play(t, again, &got, 1)
		if a, b := Shows(again.Game), Shows(orig.Game); a != b {
			t.Fatalf("frame %d: shown %v, want %v", f, a, b)
		}
		if d := got.differs(&want); d != "" {
			t.Fatalf("frame %d, level %d: %s", f, orig.Game.Level, d)
		}
		if p := orig.Game.Page(); p != nil {
			kinds[p.Kind] = true
		} else if Shows(orig.Game) {
			levels[orig.Game.Level]++
		}
	}
	t.Logf("levels %v, pages %v", levels, kinds)
	for n := byte(1); n <= 4; n++ {
		if levels[n] < 1000 {
			t.Errorf("level %d is played for %d frames", n, levels[n])
		}
	}
	if !kinds[game.TitlePage] || !kinds[game.MenuPage] || !kinds[game.HighScoresPage] {
		t.Errorf("only pages %v show", kinds)
	}
}

// bothLevels plays a level of the original and one of cart in step, he running about,
// jumping, and put on a bomb now and then.
func bothLevels(t *testing.T, n byte, cart *cartridge.Cartridge, m byte, frames int, each func(f int, orig, other *game.Game)) {
	t.Helper()
	var in [2]input.Controller
	a, b := startLevel(t, nil, n, &in), startLevel(t, cart, m, &in)
	bombs := data.Levels[n-1].Bombs
	for f := range frames {
		if since := f - 500; since >= 0 {
			in[0] = input.Controller{Right: since/90%2 == 0, Left: since/90%2 == 1, Up: since%200 > 150, FireLeft: since%50 < 4}
			if i := since / 150; i < len(bombs)-1 && since%150 < 3 {
				for _, g := range []*game.Game{a.Game, b.Game} {
					g.Jumpman.X, g.Jumpman.Y = byte(bombs[i].Col*8-1), byte(bombs[i].Row*8-3)
				}
			}
		}
		for _, r := range []*game.Runner{a, b} {
			if err := r.Frame(); err != nil {
				t.Fatal(err)
			}
		}
		each(f, a.Game, b.Game)
	}
}

// Each of its levels but the last, whose birds fly as they like, looks as the
// original's: also in another place, on a cartridge of another title.
func TestRemadeLevels(t *testing.T) {
	t.Parallel()
	other := *remade(t)
	other.Title, other.Levels = "SHUFFLED", slices.Clone(other.Levels)
	slices.Reverse(other.Levels)
	for n := byte(1); n <= 11; n++ {
		t.Run(fmt.Sprintf("level %d", n), func(t *testing.T) {
			t.Parallel()
			var want, got Look
			left, taken, shown := byte(0), 0, 0
			bothLevels(t, n, &other, 13-n, 3000, func(f int, a, b *game.Game) {
				want.Update(a)
				got.Update(b)
				if d := got.differs(&want); d != "" {
					t.Fatalf("frame %d: %s", f, d)
				}
				if Shows(b) {
					shown++
				}
				if a.BombsLeft < left {
					taken++
				}
				left = a.BombsLeft
			})
			if taken < 3 || shown < 2500 {
				t.Errorf("%d bombs taken, %d frames shown", taken, shown)
			}
		})
	}
}

// Hurricane has its three birds where the screen has them, and its wind.
func TestRemadeHurricane(t *testing.T) {
	t.Parallel()
	var k Look
	r := startLevel(t, remade(t), 12, new([2]input.Controller))
	blew := false
	for f := range 1500 {
		play(t, r, &k, 1)
		if !Shows(r.Game) {
			continue
		}
		if n := len(spritesOf(&r.Game.Screen, firstBirdPattern, lastBirdPattern)); len(k.birds) != n {
			t.Fatalf("frame %d: %d birds, the screen has %d", f, len(k.birds), n)
		}
		blew = blew || k.wind.X > 0.5
	}
	if !blew {
		t.Error("there's no wind")
	}
}

// mixed is a cartridge of Jumpman Junior Remade's level n with these hazards.
func mixed(t *testing.T, n int, hazards ...string) *cartridge.Cartridge {
	t.Helper()
	c := *remade(t)
	l := c.Levels[n-1]
	l.Hazards, l.Sprites = nil, data.SpriteRange{First: cartridge.FirstHazardSprite}
	for _, h := range hazards {
		p, sprites, err := hazard.Parse([]byte(h), l.HazardLevel())
		if err != nil {
			t.Fatal(err)
		}
		l.Hazards = append(l.Hazards, p)
		l.Sprites.Count += byte(sprites)
	}
	c.Levels = []cartridge.Level{l}
	return &c
}

// More stones than the original's, after another hazard and with bullets about, are
// all seen, and none is taken for a bullet, nor a bullet for one.
func TestStonesAndBullets(t *testing.T) {
	t.Parallel()
	r := startLevel(t, mixed(t, 1, `{"kind": "birds", "count": 2}`, `{"kind": "stones", "count": 8}`), 1, new([2]input.Controller))
	var k Look
	most, shot := 0, 0
	for f := range 1200 {
		play(t, r, &k, 1)
		if !Shows(r.Game) {
			continue
		}
		dots, stones := 0, 0
		for _, a := range r.Game.Screen.Sprites {
			if a.Y == screen.SpriteListEnd {
				break
			}
			if _, shown := stoneAt(a); shown {
				dots++
			}
		}
		for _, s := range k.stones {
			if s.Shown {
				stones++
			}
		}
		most = max(most, stones)
		if k.bullet[0].Shown {
			stones++
			shot++
		}
		if k.bullet[1].Shown || k.bullet[2].Shown || stones != dots {
			t.Fatalf("frame %d: %d stones and bullets, the screen has %d; bullets %v %v", f, stones, dots, k.bullet[1].Shown, k.bullet[2].Shown)
		}
	}
	if most != 8 || shot < 100 {
		t.Errorf("%d stones at most, a bullet on %d frames", most, shot)
	}
}

// A wind without birds blows; and a level with a hazard the look has no
// picture of keeps the original's, or it wouldn't be seen.
func TestOtherHazards(t *testing.T) {
	t.Parallel()
	var k Look
	r := startLevel(t, mixed(t, 1, `{"kind": "wind"}`), 1, new([2]input.Controller))
	play(t, r, &k, 700)
	if !Shows(r.Game) || k.wind.X < 1 || k.wind.Y != 0 {
		t.Errorf("shown %v, the wind is %v", Shows(r.Game), k.wind)
	}
	r = startLevel(t, mixed(t, 1, `{"kind": "patrol", "from": 40, "to": 80, "y": 60}`), 1, new([2]input.Controller))
	play(t, r, &k, 700)
	if Shows(r.Game) {
		t.Error("a level with a patrol is shown")
	}
}
