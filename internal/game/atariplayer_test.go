package game

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"jumpman/internal/cartridge"
	"jumpman/internal/data"
	"jumpman/internal/hazard"
	"jumpman/internal/input"
	"jumpman/internal/pixel"
	"jumpman/internal/rand"
	"jumpman/internal/screen"
)

// atariProbes are moves of the Atari 800 Jumpman's player as the original
// makes them, on the playfields of its levels 8 and 11, written by
// game-recomp's docs/level-tiles/trace/player.py --write; that compares
// the two on all the levels, at far more places.
type atariProbes struct {
	Cartridge json.RawMessage
	Probes    []struct {
		Level   byte // the cartridge's
		Name    string
		Hold    string   // what's held (h, or f with fire) and for how many frames; w: nothing
		Phase   byte     // the pictures' cycle as it starts
		Bounces []byte   // the random numbers of the bounces
		Moves   []string // clock, Y, whether falling, picture, and for how many frames; the last "dead" and the clock
	}
}

// atariHeld reads a step of a Hold.
func atariHeld(t *testing.T, s string) (in input.Controller, frames int) {
	t.Helper()
	i := strings.IndexAny(s, "0123456789")
	if _, err := fmt.Sscan(s[i:], &frames); err != nil {
		t.Fatal(err)
	}
	for _, c := range s[:i] {
		switch c {
		case 'f':
			in.FireLeft = true
		case 'u':
			in.Up = true
		case 'd':
			in.Down = true
		case 'l':
			in.Left = true
		case 'r':
			in.Right = true
		}
	}
	return in, frames
}

// atariBounce has the game's next random number send a bounce way (1-3).
func atariBounce(g *Game, way byte) {
	for s := rand.Rand(1); ; s++ {
		g.Rand = s
		if g.random7()&3 == way {
			g.Rand = s
			return
		}
	}
}

// TestAtariPlayer plays the probes and goes through the original's places,
// with its figure's pictures, each for as many frames, to the clock and
// the line.
func TestAtariPlayer(t *testing.T) {
	b, err := os.ReadFile("testdata/atari-player.json")
	if err != nil {
		t.Fatal(err)
	}
	var probes atariProbes
	if err := json.Unmarshal(b, &probes); err != nil {
		t.Fatal(err)
	}
	c, err := cartridge.Parse(probes.Cartridge)
	if err != nil {
		t.Fatal(err)
	}
	const speed = 4
	for level := byte(1); level <= 2; level++ {
		var pads [2]input.Controller
		r := startLevel(t, c, &pads, LevelPlay{Level: level, Speed: speed, Lives: 4})
		untilAppeared(t, r)
		g := r.Game
		g.BombsLeft = 9 // the level's only one is out of reach
		j := &g.Jumpman
		ticked := func() bool { return g.Clock.SpeedCountdown == speed }
		alive := *j
		for _, p := range probes.Probes {
			if p.Level != level {
				continue
			}
			var clock, y, falling, picture, n int
			if _, err := fmt.Sscan(p.Moves[0], &clock, &y, &falling, &picture, &n); err != nil {
				t.Fatal(err)
			}
			for pads[0] = (input.Controller{}); !ticked(); {
				*j = alive
				frames(t, r, 1)
			}
			*j = alive
			g.atariTo(clock, int8(y-int(j.Y)))
			j.Atari.Picture, j.Atari.Phase = byte(picture), p.Phase

			type place struct{ clock, y, falling, picture int }
			at := func() place {
				q := place{j.Atari.Clock, j.signedY(), 0, int(j.Atari.Picture)}
				if j.Fall.Falling {
					q.falling = 1
				}
				return q
			}
			was, stood := at(), 0
			got := []string{fmt.Sprint(was.clock, was.y, was.falling, was.picture, 0)}
			bounces := p.Bounces
			dead := false
			for _, s := range strings.Fields(p.Hold) {
				in, n := atariHeld(t, s)
				pads[0] = in
				for range n {
					if dead {
						break
					}
					next := len(bounces) > 0 && j.Fall.Falling && j.Atari.BounceStep == 0
					if next {
						atariBounce(g, bounces[0])
					}
					frames(t, r, 1)
					if next && j.Atari.BounceStep != 0 {
						bounces = bounces[1:]
					}
					stood++
					if j.Atari.Dead || j.Fall.Falling && j.signedY() >= atariBottomY {
						dead = true
					}
					if now := at(); now != was {
						if len(got) > 1 {
							got[len(got)-1] += fmt.Sprint(" ", stood)
						}
						got = append(got, fmt.Sprint(now.clock, now.y, now.falling, now.picture))
						was, stood = now, 0
					}
				}
			}
			want := slices.Clone(p.Moves)
			if strings.HasPrefix(want[len(want)-1], "dead") {
				if !dead {
					t.Errorf("level %d, %s, %s: alive at %v, want dead", level, p.Name, p.Hold, was)
				}
				want = want[:len(want)-1]
			}
			// The last place's time is up to when it was looked at.
			if len(got) > 1 {
				got[len(got)-1] += " 0"
			}
			want[len(want)-1] = want[len(want)-1][:strings.LastIndexByte(want[len(want)-1], ' ')] + " 0"
			for i := range max(len(got), len(want)) {
				if i >= len(got) || i >= len(want) || got[i] != want[i] {
					t.Errorf("level %d, %s, %s from %d,%d: at step %d\n%q, want\n%q", level, p.Name, p.Hold, clock, y, i,
						got[max(i-2, 0):min(i+3, len(got))], want[max(i-2, 0):min(i+3, len(want))])
					break
				}
			}
		}
	}
}

// TestAtariBounces: a bounce goes each way a third of the time. Traced over
// 3456 bounces of the original's: down 37%, right 31%, left 32%.
func TestAtariBounces(t *testing.T) {
	r := atariLevel11(t, new([2]input.Controller))
	g := r.Game
	const n = 6000
	var ways [4]int
	for range n {
		g.Jumpman.Fall.Falling = true
		g.Jumpman.Y, g.Jumpman.Atari.Body, g.Jumpman.Atari.BounceStep = 60, touchDotted, 0
		g.atariFall()
		ways[g.Jumpman.Atari.BouncePath]++
	}
	for way, k := range ways[1:] {
		if k < n*28/100 || k > n*39/100 {
			t.Errorf("%d of %d bounces go way %d, want about a third", k, n, way+1)
		}
	}
	if ways[0] != 0 {
		t.Errorf("%d bounces go nowhere", ways[0])
	}
}

// atariLevel11 is the faithful cartridge's level 11 with the player there, and no
// bullets.
func atariLevel11(t *testing.T, pads *[2]input.Controller) *Runner {
	t.Helper()
	c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	c.Levels[10].Bullets = 0
	r := startLevel(t, c, pads, LevelPlay{Level: 11, Speed: 3, Lives: 4})
	untilAppeared(t, r)
	return r
}

// TestAtariBullets: a bullet hits what the original's does: any of the
// body's pixels with its 2 clocks by 2 lines. The map is the original's,
// facing a ladder, by the bullet's place from the figure's top left.
func TestAtariBullets(t *testing.T) {
	const left, top = -4, -2
	hits := strings.Fields(`
		...............
		...##.###.##...
		...#########...
		....#######....
		.....#####.....
		......###......
		......###......
		.....#####.....
		.....#####.....
		....###.###....
		...###...###...
		...###...###...
		...............
		...............`)
	g := atariLevel11(t, new([2]input.Controller)).Game
	j := &g.Jumpman
	g.atariTo(76, 0)
	j.Y, j.Atari.Picture = 80, atariLadder
	b := &g.Bullets.list[0]
	for i, row := range hits {
		for k := range row {
			dx, dy := left+k, top+i
			b.X, b.Y = byte(atariX(j.Atari.Clock+dx-3)), byte(int(j.Y)+dy-5)
			for _, b.FromLeft = range []bool{false, true} {
				if b.FromLeft {
					b.X += 32
				}
				if got := g.atariHit(1); got != (row[k] == '#') {
					t.Errorf("a bullet %d,%d from the figure (from the left %v): hits %v", dx, dy, b.FromLeft, got)
				}
			}
		}
	}
}

// TestAtariBomb: the line under the body doesn't take a bomb, the body does.
func TestAtariBomb(t *testing.T) {
	g := atariLevel11(t, new([2]input.Controller)).Game
	p := g.atariField()
	p.touch = new(pixel.Touch)
	at := g.Jumpman.Atari.Clock + 3
	for _, line := range []int{10, 9} {
		for x := range 2 {
			p.touch[g.Jumpman.signedY()+1+line][at+x] = 8
		}
		g.Jumpman.Atari.BombWait = 0x80
		p.look(false)
		if got := g.Jumpman.Contact&touchBomb != 0; got != (line == 9) {
			t.Errorf("a bomb at the figure's line %d: taken %v", line, got)
		}
	}
	// Not again within 6 frames of the last, while on one.
	g.Jumpman.Atari.BombWait = 0
	for i := 1; i <= 6; i++ {
		p.look(false)
		if got := g.Jumpman.Contact&touchBomb != 0; got != (i == 6) {
			t.Errorf("%d frames after a bomb: another taken %v", i, got)
		}
	}
}

// TestAtariPlayerOnlyFaithful: the faithful cartridge's levels 1-10 keep
// Jumpman Junior's player with the cartridge's rules, and so does every
// other cartridge.
func TestAtariPlayerOnlyFaithful(t *testing.T) {
	files, err := filepath.Glob("../cartridge/cartridges/*.json")
	if err != nil || len(files) == 0 {
		t.Fatal("no cartridges: ", err)
	}
	for _, f := range files {
		c, err := cartridge.Load(f)
		if err != nil {
			t.Fatal(err)
		}
		for i, l := range c.Levels {
			want := filepath.Base(f) == "jm-levels-faithful.json" && i+1 >= 11
			if got := l.AtariPlayer != nil; got != want {
				t.Errorf("%s, level %d: the Atari's player %v, want %v", f, i+1, got, want)
			}
		}
	}
}

// TestAtariEdges: past the playfield's edges the figure is still drawn, and
// off the screen it's nowhere for the rest of the game.
func TestAtariEdges(t *testing.T) {
	g := atariLevel11(t, new([2]input.Controller)).Game
	s := &g.SpriteAttrs[playerSprite1]
	for _, tt := range []struct {
		clock    int
		x        byte
		spriteX  byte
		fromLeft bool
	}{
		{100, 159, 159, false}, {-6, 0, 0, false}, {-8, offScreenX, 29, true}, {158, 246, 246, false}, {160, offScreenX, 249, false},
	} {
		g.atariTo(tt.clock, 0)
		g.atariDraw()
		if g.Jumpman.X != tt.x || s.X != tt.spriteX || s.Colour&earlyClock != 0 != tt.fromLeft {
			t.Errorf("clock %d: X %d, sprite %d (from the left %v), want %+v", tt.clock, g.Jumpman.X, s.X, s.Colour&earlyClock != 0, tt)
		}
	}
}

// TestAtariBounceLeft: a life lost in a bounce leaves its steps to the next
// fall, but down, whichever way it went: a fall starts with BouncePath 0.
func TestAtariBounceLeft(t *testing.T) {
	g := atariLevel11(t, new([2]input.Controller)).Game
	j := &g.Jumpman
	for way := byte(1); way <= 3; way++ {
		j.Atari.BouncePath, j.Atari.BounceStep = way, 3
		j.Y = 60
		g.atariStart()
		if j.Atari.BounceStep != 3 {
			t.Errorf("bounce %d: a new life starts at its step %d, want 3", way, j.Atari.BounceStep)
		}
		j.Fall.Falling, j.Atari.Body = true, 0
		clock, y := j.Atari.Clock, j.Y
		for range 7 { // steps 3-9: 2 up, 2 lines down each of the other 6
			g.atariFall()
		}
		if j.Atari.BounceStep != 0 || j.Atari.Clock != clock || j.Y != y+10 {
			t.Errorf("bounce %d: the next fall goes on to step %d, %d clocks aside and %d lines down, want 0, 0 and 10",
				way, j.Atari.BounceStep, j.Atari.Clock-clock, int(j.Y)-int(y))
		}
	}
}

// TestAtariBonus: the bonus loses 100 every 256 frames of play, and none of
// a fall's, the death's and the next life's entry's (BonusTimerOn): traced,
// it comes off at the same frames of play as the original's.
func TestAtariBonus(t *testing.T) {
	r := atariLevel11(t, new([2]input.Controller))
	g := r.Game
	j := &g.Jumpman
	bonus := g.Bonus
	untilLess := func() (n int) {
		for was := g.Bonus; g.Bonus == was; n++ {
			if n == 1000 {
				t.Fatal("the bonus stands still in play")
			}
			frames(t, r, 1)
		}
		return n
	}
	untilLess()
	if n := untilLess(); n != 256 || g.Bonus != bonus-200 {
		t.Errorf("100 comes off after %d frames, want 256; the bonus is %d, was %d", n, g.Bonus, bonus)
	}

	frames(t, r, 200)
	left := g.Players.Cur().Lives
	g.startFall()
	falling := 0
	for ; !j.Atari.Moving; falling++ {
		frames(t, r, 1)
	}
	count := j.Atari.BonusFrames
	for range 300 {
		frames(t, r, 1)
		if !j.Atari.Moving {
			break
		}
		if j.Atari.BonusFrames != count {
			t.Fatalf("the fall counts for the bonus: %d frames, then %d", count, j.Atari.BonusFrames)
		}
	}
	for i := 0; j.Atari.BonusFrames == count; i++ {
		if i == 1000 {
			t.Fatal("no play after the fall")
		}
		frames(t, r, 1)
	}
	if g.Players.Cur().Lives != left-1 || g.Bonus != bonus-200 {
		t.Errorf("%d lives, bonus %d after the fall, want %d and %d", g.Players.Cur().Lives, g.Bonus, left-1, bonus-200)
	}
	if n := untilLess(); n != 256-int(count)-1 {
		t.Errorf("100 comes off %d frames into the new life, want the %d left before the fall", n, 256-int(count)-1)
	}
}

// TestAtariSecondLife: a life after a death starts without the line under
// the body, so on level 12, where nothing touches the body at the start,
// its first tick drops the player 2 lines and the next lifts them again. In
// the original so: Y 63, 65, 63 there; the first life stands still, and so do
// all on level 11, where they start on a ladder.
func TestAtariSecondLife(t *testing.T) {
	c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	for level, want := range map[byte][2]string{11: {"-1", "-1"}, 12: {"63", "63 65 63"}} {
		if l := &c.Levels[level-1]; level == 12 {
			l.Hazards, l.Sprites = nil, data.SpriteRange{}
		} else {
			l.Bullets = 0 // its runaways, its only bombs, don't kill
		}
		var pads [2]input.Controller
		r := startLevel(t, c, &pads, LevelPlay{Level: level, Speed: 4, Lives: 4})
		g := r.Game
		for life, want := range want {
			untilAppeared(t, r)
			var ys []string
			for range 200 {
				if y := fmt.Sprint(g.Jumpman.signedY()); len(ys) == 0 || ys[len(ys)-1] != y {
					ys = append(ys, y)
				}
				frames(t, r, 1)
			}
			if got := strings.Join(ys, " "); got != want {
				t.Errorf("level %d, life %d: the player starts at Y %s, want %s", level, life+1, got, want)
			}
			g.startFall()
		}
	}
}

// TestAtariNextLife: a new life's first tick comes speed-2 frames into it, or
// with it, whenever the death was; as measured in the original at these
// speeds. Level 12's first tick shows, by its drop of 2 lines.
func TestAtariNextLife(t *testing.T) {
	c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	c.Levels[11].Hazards, c.Levels[11].Sprites = nil, data.SpriteRange{}
	for speed, want := range map[byte]int{1: 1, 2: 1, 3: 1, 4: 2, 5: 3, 8: 6} {
		for late := range 8 {
			r := startLevel(t, c, new([2]input.Controller), LevelPlay{Level: 12, Speed: speed, Lives: 4})
			g := r.Game
			untilAppeared(t, r)
			frames(t, r, 100+late)
			g.startFall()
			untilAppeared(t, r)
			n := 0
			for was := g.Clock.Frames; g.Jumpman.signedY() == 63; {
				if frames(t, r, 1); g.Clock.Frames != was {
					n++
				}
				if n > 50 {
					t.Fatal("no first tick")
				}
			}
			if n != want {
				t.Errorf("speed %d, the death %d later: the first tick comes %d frames in, want %d", speed, late, n, want)
			}
		}
	}
}

// TestAtariBodyTouches: a hazard's picture touches the body's 10 lines, not
// the line under it.
func TestAtariBodyTouches(t *testing.T) {
	j := &Jumpman{Y: 63}
	j.Atari.Clock, j.Atari.Picture = 76, 1
	for y := -2; y < 14; y++ {
		for x := -2; x < 10; x++ {
			want := x >= 0 && x < 8 && y >= 0 && y < 10 && atariPictures[0][y][x] == '#'
			if got := j.atariBodyTouches([]string{".#"}, 76+x-1, 64+y); got != want {
				t.Errorf("a pixel at %d, %d of the picture touches: %v, want %v", x, y, got, want)
			}
		}
	}
}

// TestAtariLevelEnd: with the last bomb gone everything stands still for as
// long as the tune, but a hazard that touches the player sets them all going
// until it's over. The player stays where they are, and loses no life. The
// tunes' frames are the original's, measured.
func TestAtariLevelEnd(t *testing.T) {
	c, err := cartridge.Load("../cartridge/cartridges/jm-levels-faithful.json")
	if err != nil {
		t.Fatal(err)
	}
	c.Levels[10].Bullets = 0
	for _, level := range []byte{12, 13, 14} {
		for _, touched := range []bool{false, true} {
			r := startLevel(t, c, new([2]input.Controller), LevelPlay{Level: level, Speed: 4, Lives: 4, Game: true})
			untilAppeared(t, r)
			frames(t, r, 100)
			g := r.Game
			hazards := func() []screen.Sprite {
				h := g.rules.(*cartridgeRules).hazards[0]
				at := make([]screen.Sprite, h.Sprites())
				h.Draw(at)
				for i := range at { // the hail's colours go on
					at[i].Colour = 0
				}
				return at
			}
			g.Jumpman.X, g.Jumpman.Y = 123, 100 // in the air, off them all
			g.atariPlace()
			g.BombsLeft = 0
			for i := 0; g.Jumpman.Atari.EndTick == 0; i++ {
				if i == 5 {
					t.Fatalf("level %d doesn't end", level)
				}
				frames(t, r, 1)
			}
			if touched {
				g.rules.(*cartridgeRules).hazards[0].(hazard.DeadFramer).DeadFrame(touching{world{g}}, hazard.Ended)
			}
			was, x, y, n := hazards(), g.Jumpman.X, g.Jumpman.Y, 0
			moved, tune := 0, g.soundLasts+1 // a frame of it has gone
			for ; g.Jumpman.Atari.EndTick != 0; n++ {
				if now := hazards(); !slices.Equal(now, was) {
					was = now
					moved++
				}
				frames(t, r, 1)
			}
			// A step each 4 frames at speed 4.
			if touched && moved < n/4-3 || !touched && moved != 0 {
				t.Errorf("level %d, touched %v: the hazards moved %d times in %d frames", level, touched, moved, n)
			}
			// A stone's bounce at its end is waited for too.
			if n != tune && !(touched && level == 13 && n > tune && n <= tune+4) || !slices.Contains([]int{205, 353, 293, 401, 289, 365}, tune) {
				t.Errorf("level %d's end is %d frames, the tune %d", level, n, tune)
			}
			// Then the next level, with no life bonus (ends.py).
			score, opens := g.Players.Cur().Score, 0
			r.At = func(c Checkpoint) {
				if c == LevelOpens {
					opens = n
				}
			}
			for n = 1; n < 10 && opens == 0; n++ {
				frames(t, r, 1)
			}
			if want := c.Levels[level-1].Bonus; opens != 2 || score != want || g.Players.Cur().Score != want {
				t.Errorf("level %d: the next opens %d frames after the tune, the score %d, then %d; want 2 and the bonus, %d", level, opens, score, g.Players.Cur().Score, want)
			}
			if g.Jumpman.X != x || g.Jumpman.Y != y || g.Players.Cur().Lives != 4 {
				t.Errorf("level %d, touched %v: the player went from %d,%d to %d,%d, with %d lives", level, touched, x, y, g.Jumpman.X, g.Jumpman.Y, g.Players.Cur().Lives)
			}
		}
	}
}

// touching is a world whose player everything touches.
type touching struct{ world }

func (touching) TouchesPlayer([]string, int, int) bool { return true }
