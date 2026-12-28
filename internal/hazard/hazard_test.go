package hazard

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"jumpman/internal/data"
	"jumpman/internal/input"
	"jumpman/internal/pixel"
	"jumpman/internal/screen"
	"jumpman/internal/sound"
	"jumpman/internal/soundset"
)

// fakeWorld is a World whose random numbers are a counter.
type fakeWorld struct {
	touching bool
	floor    byte // if not 0, the 8 lines from this Y are solid
	r        byte
	x, y     byte
	sounds   []int
	songs    map[int]*sound.Song
	score    int
	drawn    []drawnShape    // DrawShape's and EraseShape's, DrawOverlay's and EraseOverlay's
	behind   bool            // OverlayBehind's
	pix      map[[2]int]byte // Pixel's colours, 0 where not set
	defused  int
	field    func(x, y int) bool // whether something is drawn there, for TouchesField
	speed    int
	dx, dy   int // the joystick
	fire     bool
	still    bool // the player doesn't move in this frame
	lowered  [][5]int
	falling  bool
	shot     bool // a bullet touches the player
	shown    int  // ColourPlayer's
	picture  int
}

func (w *fakeWorld) Joystick() (dx, dy int, fire bool) { return w.dx, w.dy, w.fire }
func (w *fakeWorld) BulletTouches() bool               { return w.shot }
func (w *fakeWorld) HazardWakes() bool                 { return false }
func (w *fakeWorld) PlayerMoves() bool                 { return !w.still }
func (w *fakeWorld) PlayerFalling() bool               { return w.falling }
func (w *fakeWorld) ColourPlayer(c int)                { w.shown = c }
func (w *fakeWorld) LowerField(x, y, width, h, by int) {
	w.lowered = append(w.lowered, [5]int{x, y, width, h, by})
}

type drawnShape struct {
	name  string
	x, y  int
	erase bool
}

func (w *fakeWorld) DrawShape(name string, x, y int) {
	w.drawn = append(w.drawn, drawnShape{name: name, x: x, y: y})
}

func (w *fakeWorld) EraseShape(name string, x, y int) {
	w.drawn = append(w.drawn, drawnShape{name: name, x: x, y: y, erase: true})
}

func (w *fakeWorld) DrawOverlay(name string, x, y int)  { w.DrawShape(name, x, y) }
func (w *fakeWorld) EraseOverlay(name string, x, y int) { w.EraseShape(name, x, y) }
func (w *fakeWorld) OverlayBehind(behind bool)          { w.behind = behind }

func (w *fakeWorld) Pixel(x, y int) byte { return w.pix[[2]int{x, y}] }

func (w *fakeWorld) Random() byte        { w.r += 37; return w.r }
func (w *fakeWorld) Player() (x, y byte) { return w.x, w.y }

func (w *fakeWorld) PlayerPicture() int { return max(w.picture, 1) }

func (w *fakeWorld) PlayerAt() (x, y int) { return int(w.x), playerY(w.y) }

// TouchesPlayer: the player is one point, at their sprite position.
func (w *fakeWorld) TouchesPlayer(art []string, x, y int) bool {
	dx, dy := (int(w.x)-x)*2/3, int(w.y)-y
	return int(w.x) >= x && dy >= 0 && dy < len(art) && dx < len(art[dy]) && art[dy][dx] == '#'
}

// TouchesField: at the picture's left edge only.
func (w *fakeWorld) TouchesField(art []string, x, y int) bool {
	for dy := range art {
		if w.field != nil && w.field(x, y+dy) {
			return true
		}
	}
	return false
}

func (w *fakeWorld) Speed() int { return max(w.speed, 1) }

// PlaySound records JMJ's sounds for e, by number.
func (w *fakeWorld) PlaySound(e soundset.Event) { w.PlaySoundAt(e, 0) }

// PlaySoundAt records JMJ's sounds for e, by number; a sound made by
// code changes its own copy of its song, in songs.
func (w *fakeWorld) PlaySoundAt(e soundset.Event, height byte) {
	if w.songs == nil {
		w.songs = map[int]*sound.Song{}
	}
	e.JMJ(soundset.Context{
		Play: func(n int) { w.sounds = append(w.sounds, n) },
		Song: func(n int) *sound.Song {
			if w.songs[n] == nil {
				s := Sounds()[n-len(data.Sounds)-1]
				s.Notes = slices.Clone(s.Notes)
				w.songs[n] = &s
			}
			return w.songs[n]
		},
		Height: height,
	})
}

func (w *fakeWorld) MovePlayer(dx, dy int) { w.x += byte(dx); w.y += byte(dy) }
func (w *fakeWorld) PlacePlayer(x, y byte) { w.x, w.y = x, y }
func (w *fakeWorld) AddScore(points int)   { w.score += points }
func (w *fakeWorld) Score() int            { return w.score }
func (w *fakeWorld) TakeScore(points int)  { w.score -= points }
func (w *fakeWorld) DefuseBomb()           { w.defused++ }
func (w *fakeWorld) QuickRandom() byte     { return w.Random() }
func (w *fakeWorld) SpritesTouching() bool { return w.touching }
func (w *fakeWorld) Solid(x, y byte) bool  { return w.floor != 0 && y >= w.floor && y < w.floor+8 }

func mustNew(t *testing.T, object string) Hazard {
	t.Helper()
	c, _, err := Parse([]byte(object), Level{})
	if err != nil {
		t.Fatal(err)
	}
	h, err := c.New(Level{})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestParseErrors(t *testing.T) {
	for object, want := range map[string]string{
		`{"count": 3}`:                    `"kind" is missing`,
		`{"kind": "unicorns"}`:            `no hazard of kind "unicorns" (the kinds are [`,
		`{"kind": "birds", "count": 0}`:   `birds: "count" is 0: it should be 1-8`,
		`{"kind": "birds", "count": 9}`:   `"count" is 9`,
		`{"kind": "birds", "speed": 2}`:   `birds: json: unknown field "speed"`,
		`{"kind": "wind", "count": 1}`:    `wind: json: unknown field "count"`,
		`{"kind": "birds", "count": "3"}`: `cannot unmarshal string`,
	} {
		_, _, err := Parse([]byte(object), Level{})
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want an error with %q", object, err, want)
		}
	}
}

func TestParse(t *testing.T) {
	c, n, err := Parse([]byte(`{"kind": "birds"}`), Level{})
	if err != nil || c.Kind != "birds" || n != 3 {
		t.Fatalf("got %v, %d sprites, %v: want birds, 3 (the default), no error", c.Kind, n, err)
	}
	if _, n, _ := Parse([]byte(`{"kind": "birds", "count": 5}`), Level{}); n != 5 {
		t.Fatalf("5 birds show %d sprites", n)
	}
	if b, _ := c.MarshalJSON(); string(b) != `{"kind": "birds"}` {
		t.Fatalf("written back as %s", b)
	}
}

// TestBirds: placed at the left edge or above the top, they move right
// and down by the gust's steps, flap, are placed again when they leave
// the screen, and touch the player within level 12's hitbox.
func TestBirds(t *testing.T) {
	w := &fakeWorld{}
	b := mustNew(t, `{"kind": "birds", "count": 4}`).(*birds)
	b.Start(w)
	if b.gust > 3 || b.gustTicks < 30 || b.gustTicks > 157 {
		t.Fatalf("gust %d for %d ticks", b.gust, b.gustTicks)
	}
	for range 2000 {
		for _, p := range b.birds {
			atLeft := p.X == 0 && p.Y < 0xA0
			aboveTop := p.Y == birdTopY && p.X < 0xE0
			inside := p.Y < offBottom || p.Y >= comingIn
			if !atLeft && !aboveTop && !inside {
				t.Fatalf("a bird at %+v", p)
			}
		}
		before := append([]data.YX(nil), b.birds...)
		gust := data.L12Gusts[b.gust]
		ticks := b.gustTicks
		b.Tick(w)
		if ticks != 1 && data.L12Gusts[b.gust] != gust {
			t.Fatal("the gust changed before it ran out")
		}
		gust = data.L12Gusts[b.gust] // a new gust blows from its first tick
		for i, p := range b.birds {
			moved := p.X == before[i].X+gust.DX && p.Y == before[i].Y+gust.DY
			placed := p.X == 0 || p.Y == birdTopY
			if !moved && !placed {
				t.Fatalf("bird %d went from %+v to %+v with gust %+v", i, before[i], p, gust)
			}
		}
	}

	var s [4]screen.Sprite
	b.Draw(s[:])
	if s[0].Pattern != data.L12Flap[b.flap&7] || s[0].Colour != birdColour || s[0].X != b.birds[0].X {
		t.Fatalf("drawn as %+v", s[0])
	}
	b.birds = []data.YX{{Y: 100, X: 100}} // one bird, alone
	for _, tt := range []struct {
		x, y byte
		hit  bool
	}{
		{100, 100, true}, {110, 111, true}, {111, 100, false}, {100, 112, false},
		{96, 96, true}, {95, 100, false}, {100, 95, false},
	} {
		if got := b.Touches(tt.x, tt.y); got != tt.hit {
			t.Errorf("player at %d, %d, bird at 100, 100: touches %v, want %v", tt.x, tt.y, got, tt.hit)
		}
	}
}

// TestWind: the wind's sound as it starts, and the player pushed 2
// pixels right every other tick.
func TestWind(t *testing.T) {
	w := &fakeWorld{x: 50}
	h := mustNew(t, `{"kind": "wind"}`)
	h.Start(w)
	if len(w.sounds) != 2 {
		t.Fatalf("sounds %v", w.sounds)
	}
	for range 10 {
		h.Tick(w)
	}
	if w.x != 60 {
		t.Fatalf("pushed to %d after 10 ticks, want 60", w.x)
	}
	if h.Sprites() != 0 || h.Touches(w.x, w.y) {
		t.Fatal("the wind has sprites or touches")
	}
}

// TestFires: the fires' moves are checked against the level's bombs; the
// fires start hidden, move to a bomb's places when it's taken (with a
// sound), hide where it has fewer, and animate every 4 frames.
func TestFires(t *testing.T) {
	level := Level{Bombs: []Cell{{1, 3}, {5, 12}}}
	for object, want := range map[string]string{
		`{"kind": "fires"}`: `"moves" is missing`,
		`{"kind": "fires", "moves": [{"bomb": {"row": 2, "col": 3}, "to": [{"x": 1, "y": 1}]}]}`:   `move 1: there's no bomb at row 2, column 3`,
		`{"kind": "fires", "moves": [{"bomb": {"row": 1, "col": 3}, "to": [{"x": 1, "y": 200}]}]}`: `x should be 0-255 and y 0-191`,
		`{"kind": "fires", "moves": [{"bomb": {"row": 1, "col": 3}, "to": []}]}`:                   `there should be 1-8`,
	} {
		_, _, err := Parse([]byte(object), level)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want an error with %q", object, err, want)
		}
	}
	c, n, err := Parse([]byte(`{"kind": "fires", "moves": [
		{"bomb": {"row": 1, "col": 3}, "to": [{"x": 39, "y": 9}, {"x": 51, "y": 41}]},
		{"bomb": {"row": 5, "col": 12}, "to": [{"x": 80, "y": 70}]}]}`), level)
	if err != nil || n != 2 {
		t.Fatalf("%d sprites, %v", n, err)
	}
	h, _ := c.New(level)
	f := h.(*fires)
	w := &fakeWorld{}
	f.Start(w)
	on := func() []point {
		var ps []point
		for _, p := range f.at {
			if p.Y != hiddenY {
				ps = append(ps, p)
			}
		}
		return ps
	}
	if len(on()) != 0 {
		t.Fatalf("fires at %v at the start", on())
	}
	f.BombTaken(w, 1, 3)
	if !reflect.DeepEqual(on(), []point{{39, 9}, {51, 41}}) || len(w.sounds) != 2 {
		t.Fatalf("after the first bomb: fires at %v, sounds %v", on(), w.sounds)
	}
	if !f.Touches(39, 9) || f.Touches(39, 60) {
		t.Fatal("touches wrong")
	}
	f.BombTaken(w, 5, 12)
	if !reflect.DeepEqual(on(), []point{{80, 70}}) {
		t.Fatalf("after the second bomb: fires at %v", on())
	}
	var s [2]screen.Sprite
	for i := range 8 {
		f.Draw(s[:])
		if want := byte(firePattern + 4*(i/4)); s[0].Pattern != want {
			t.Fatalf("frame %d: pattern %#x, want %#x", i, s[0].Pattern, want)
		}
		f.Frame(w)
	}
}

// TestTeleporter: hidden until its first step, then 8 steps of 15 frames
// in each place in turn; a bomb touched takes the player to it.
func TestTeleporter(t *testing.T) {
	for object, want := range map[string]string{
		`{"kind": "teleporter"}`:                                `"spots" should have 1-16 places`,
		`{"kind": "teleporter", "spots": [{"x": 300, "y": 5}]}`: `spot 1 is x 300, y 5`,
	} {
		if _, _, err := Parse([]byte(object), Level{}); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want an error with %q", object, err, want)
		}
	}
	h := mustNew(t, `{"kind": "teleporter", "spots": [{"x": 10, "y": 20}, {"x": 30, "y": 40}]}`)
	w := &fakeWorld{x: 100, y: 100}
	h.Start(w)
	var s [1]screen.Sprite
	frames := func(n int) {
		for range n {
			h.(Framer).Frame(w)
		}
	}
	frames(14)
	if h.Draw(s[:]); s[0].Y != hiddenY {
		t.Fatalf("before its first step: %+v", s[0])
	}
	frames(1)
	if h.Draw(s[:]); s[0].X != 10 || s[0].Y != 20 || s[0].Pattern != markerPattern || s[0].Colour != 2 {
		t.Fatalf("at its first step: %+v", s[0])
	}
	frames(15 * 8)
	if h.Draw(s[:]); s[0].X != 30 || s[0].Y != 40 {
		t.Fatalf("8 steps on: %+v", s[0])
	}
	h.(BombToucher).BombTouched(w)
	if w.x != 30 || w.y != 40 || len(w.sounds) != 1 {
		t.Fatalf("teleported to %d, %d, sounds %v", w.x, w.y, w.sounds)
	}
	frames(15 * 8)
	if h.Draw(s[:]); s[0].X != 10 {
		t.Fatalf("back to the first place: %+v", s[0])
	}
}

// TestStones: dropped at the player's X, they fall 2 pixels a tick, land
// on something solid and bounce towards the player along FALL_ARC, then
// fall again; out of the bottom they're dropped again; a death parks
// them.
func TestStones(t *testing.T) {
	if _, _, err := Parse([]byte(`{"kind": "stones", "count": 9}`), Level{}); err == nil {
		t.Fatal("9 stones accepted")
	}
	w := &fakeWorld{x: 100, y: 157, floor: 120}
	h := mustNew(t, `{"kind": "stones", "count": 1}`)
	s := h.(*stones)
	h.Start(w)
	if s.stones[0].y != hiddenY {
		t.Fatalf("starts at %d", s.stones[0].y)
	}
	h.Tick(w) // dropped and moved
	st := &s.stones[0]
	if st.x != 100 || st.y != data.L4DropYs[0]+2 {
		t.Fatalf("dropped to %d, %d", st.x, st.y)
	}
	w.x = 50 // the player is to the left
	for st.dir == stoneFalling {
		h.Tick(w)
	}
	if st.y+6 < w.floor || st.y+6 > w.floor+2 || st.dir != stoneLeft || len(w.sounds) != 1 {
		t.Fatalf("landed at y %d, going %d, sounds %v", st.y, st.dir, w.sounds)
	}
	x := st.x
	for range st.length {
		h.Tick(w)
	}
	if st.x != x-2*st.length || st.dir != stoneLeft {
		t.Fatalf("bounced to x %d (from %d), going %d", st.x, x, st.dir)
	}
	if !h.Touches(st.x, st.y) || h.Touches(st.x+4, st.y) || !h.Touches(st.x+3, st.y+5) {
		t.Fatal("touches wrong")
	}
	h.(Restarter).Restart(w)
	if st.y != hiddenY {
		t.Fatal("not parked after a death")
	}
	w.floor = 0 // nothing to land on: it falls out, and is dropped again
	for range 200 {
		h.Tick(w)
		if st.y >= stoneBottom && st.y < aboveScreen {
			t.Fatalf("left at y %d, out of the play area", st.y)
		}
	}
}

// TestLifts: the ladders' settings are checked; they move 2 pixels a
// tick between top and foot, turn round on a bomb touched unless they've
// just turned at an end, and are climbed at x+3.
func TestLifts(t *testing.T) {
	for object, want := range map[string]string{
		`{"kind": "lifts"}`: `"ladders" should have 1-4 ladders`,
		`{"kind": "lifts", "ladders": [{"x": 10, "y": 16}]}`:              `ladder 1: y is 16`,
		`{"kind": "lifts", "ladders": [{"x": 10, "y": 15}], "foot": 100}`: `"top" 15 and "foot" 100`,
		`{"kind": "lifts", "ladders": [{"x": 300, "y": 15}]}`:             `ladder 1: x is 300`,
	} {
		if _, _, err := Parse([]byte(object), Level{}); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want an error with %q", object, err, want)
		}
	}
	h := mustNew(t, `{"kind": "lifts", "ladders": [{"x": 108, "y": 31, "down": true}, {"x": 132, "y": 151}], "top": 15, "foot": 167}`)
	l := h.(*lifts)
	if cs := l.LadderColumns(); !slices.Equal(cs, []byte{111, 135}) || h.Sprites() != 6 {
		t.Fatalf("columns %v, %d sprites", cs, h.Sprites())
	}
	w := &fakeWorld{}
	h.Start(w)
	h.Tick(w)
	if l.ladders[0].y != 33 || l.ladders[1].y != 149 {
		t.Fatalf("after a tick: %d, %d", l.ladders[0].y, l.ladders[1].y)
	}
	var s [6]screen.Sprite
	h.Draw(s[:])
	if s[0].Y != 1 || s[1].Y != 17 || s[2].Y != 33 || s[3].X != 132 || s[5].Y != 149 {
		t.Fatalf("drawn as %+v", s)
	}
	for range 200 {
		h.Tick(w)
		for _, ld := range l.ladders {
			if ld.y < 15 || ld.y > 167 {
				t.Fatalf("a ladder at %d, outside its travel", ld.y)
			}
		}
	}
	l.ladders[0].y, l.ladders[0].speed = 99, liftDown
	l.ladders[1].y, l.ladders[1].speed = 15, liftDown // just turned at the top: keeps going
	h.(BombToucher).BombTouched(w)
	if l.ladders[0].speed != liftUp || l.ladders[1].speed != liftDown {
		t.Fatalf("after a bomb: speeds %#x, %#x", l.ladders[0].speed, l.ladders[1].speed)
	}
}

// TestBars: parked until bombs send them out one by one, at the left
// edge, ±2 a tick, in a colour 2-14; while sprites touch, the player
// moves with the bar of their band.
func TestBars(t *testing.T) {
	for object, want := range map[string]string{
		`{"kind": "bars"}`:            `"ys" should have 1-8 bars`,
		`{"kind": "bars", "ys": [4]}`: `bar 1: y is 4`,
	} {
		if _, _, err := Parse([]byte(object), Level{}); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want an error with %q", object, err, want)
		}
	}
	h := mustNew(t, `{"kind": "bars", "ys": [13, 37]}`)
	b := h.(*bars)
	w := &fakeWorld{x: 100, y: 30, touching: true}
	h.Start(w)
	var s [2]screen.Sprite
	h.Draw(s[:])
	if s[0].Colour != screen.EarlyClock || s[1].Colour != screen.EarlyClock {
		t.Fatalf("parked bars drawn as %+v", s)
	}
	h.Tick(w)
	if w.x != 100 {
		t.Fatal("shoved with no bar out")
	}
	bt := h.(BombToucher)
	bt.BombTouched(w)
	bt.BombTouched(w)
	bt.BombTouched(w) // all out: nothing more
	if b.out != 2 {
		t.Fatalf("%d bars out", b.out)
	}
	for i := range 2 {
		if (b.speeds[i] != barRight && b.speeds[i] != barLeft) || b.colour[i] < 2 || b.colour[i] > 14 {
			t.Fatalf("bar %d: speed %#x, colour %d", i, b.speeds[i], b.colour[i])
		}
	}
	h.Tick(w) // the player, at Y 30, is in the second bar's band
	if want := 100 + int(int8(b.speeds[1])); int(w.x) != want {
		t.Fatalf("shoved to %d, want %d", w.x, want)
	}
	if b.x[0] != b.speeds[0] || b.x[1] != b.speeds[1] {
		t.Fatalf("bars at %v", b.x)
	}
	w.touching = false
	h.Tick(w)
	if want := 100 + int(int8(b.speeds[1])); int(w.x) != want {
		t.Fatal("shoved with no sprites touching")
	}
	if h.Touches(b.x[0], 13) {
		t.Fatal("a bar kills")
	}
}

// TestHatchlings: nothing until a bomb is taken; then a hatch where it
// was, whose chaser comes out after 4 steps of 15 frames and creeps
// towards the player, killing on touch; a death takes them away.
func TestHatchlings(t *testing.T) {
	h := mustNew(t, `{"kind": "hatchlings"}`)
	hl := h.(*hatchlings)
	w := &fakeWorld{x: 100, y: 100}
	h.Start(w)
	frames := func(n int) {
		for range n {
			h.(Framer).Frame(w)
		}
	}
	frames(100)
	h.Tick(w)
	if hl.hatch.Y != hiddenY || hl.chaser.Y != hiddenY || h.Touches(w.x, w.y) {
		t.Fatal("something before a bomb is taken")
	}
	h.(BombTaker).BombTaken(w, 5, 10)
	if hl.hatch != (point{X: 79, Y: 37}) {
		t.Fatalf("hatch at %+v, want 79, 37", hl.hatch)
	}
	frames(15 * 3)
	if hl.chaser.Y != hiddenY {
		t.Fatal("out after 3 steps")
	}
	frames(15)
	if hl.chaser != hl.hatch {
		t.Fatalf("chaser at %+v after 4 steps", hl.chaser)
	}
	for range 10 {
		h.Tick(w)
	}
	if hl.chaser != (point{X: 89, Y: 47}) {
		t.Fatalf("chaser at %+v after 10 ticks", hl.chaser)
	}
	if !h.Touches(byte(hl.chaser.X), byte(hl.chaser.Y)) || h.Touches(byte(hl.hatch.X), byte(hl.hatch.Y)) {
		t.Fatal("touches wrong")
	}
	frames(15)
	if len(w.sounds) != 1 {
		t.Fatalf("sounds %v", w.sounds)
	}
	h.(Restarter).Restart(w)
	if hl.hatch.Y != hiddenY || hl.chaser.Y != hiddenY {
		t.Fatal("still there after a death")
	}
}

// TestPatrol: the example kind of HAZARDS.md. Its settings are checked;
// it paces its beat at its speed, turning at the ends, animates every 8
// frames, kills within its hitbox, and starts its beat again after a
// death.
func TestPatrol(t *testing.T) {
	for object, want := range map[string]string{
		`{"kind": "patrol", "from": 40, "to": 40, "y": 100}`:              `"from" 40 and "to" 40`,
		`{"kind": "patrol", "from": 40, "to": 80, "y": 200}`:              `"y" is 200`,
		`{"kind": "patrol", "from": 40, "to": 80, "y": 100, "speed": 5}`:  `"speed" is 5`,
		`{"kind": "patrol", "from": 40, "to": 80, "y": 100, "colour": 1}`: `"colour" is 1`,
		`{"kind": "patrol", "from": 40, "to": 80, "y": 100, "size": 1}`:   `unknown field "size"`,
	} {
		if _, _, err := Parse([]byte(object), Level{}); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want an error with %q", object, err, want)
		}
	}
	h := mustNew(t, `{"kind": "patrol", "from": 40, "to": 50, "y": 100, "speed": 3}`)
	p := h.(*patrol)
	w := &fakeWorld{}
	h.Start(w)
	var xs []byte
	for range 8 {
		h.Tick(w)
		xs = append(xs, p.x)
	}
	if want := []byte{43, 46, 49, 50, 47, 44, 41, 40}; !slices.Equal(xs, want) {
		t.Fatalf("paced %v, want %v", xs, want)
	}
	var s [1]screen.Sprite
	for i := range 16 {
		h.Draw(s[:])
		if want := byte(patrolPattern + 4*(i/8)); s[0].Pattern != want || s[0].Colour != 15 || s[0].Y != 100 {
			t.Fatalf("frame %d: drawn as %+v", i, s[0])
		}
		h.(Framer).Frame(w)
	}
	if !h.Touches(p.x, 100) || !h.Touches(p.x+5, 107) || h.Touches(p.x+6, 100) || h.Touches(p.x, 108) {
		t.Fatal("touches wrong")
	}
	h.Tick(w)
	h.(Restarter).Restart(w)
	if p.x != 40 || !p.forward {
		t.Fatalf("after a death: at %d, forward %v", p.x, p.forward)
	}
}

// TestRobots: idle from the start; each bomb releases every waiting
// robot's next group, but not a robot still walking; after the last group
// a robot starts its first again; they kill on touch, and keep their
// place when the player dies.
func TestRobots(t *testing.T) {
	for object, want := range map[string]string{
		`{"kind": "robots", "robots": []}`: `"robots" has 0`,
		`{"kind": "robots", "robots": [{"x": 10, "y": 10, "groups": [[[2, 0, 1]]]}, {"x": 10, "y": 10, "groups": [[[2, 0, 1]]]}, {"x": 10, "y": 10, "groups": [[[2, 0, 1]]]}, {"x": 10, "y": 10, "groups": [[[2, 0, 1]]]}, {"x": 10, "y": 10, "groups": [[[2, 0, 1]]]}]}`: `"robots" has 5`,
		`{"kind": "robots", "robots": [{"x": 10, "y": 200, "groups": [[[2, 0, 1]]]}]}`:               `robot 1: it starts at x 10, y 200`,
		`{"kind": "robots", "robots": [{"x": 10, "y": 10}]}`:                                         `robot 1: "groups" is missing`,
		`{"kind": "robots", "robots": [{"x": 10, "y": 10, "groups": [[[2, 0, 1]], []]}]}`:            `robot 1: group 2 has no legs`,
		`{"kind": "robots", "robots": [{"x": 10, "y": 10, "groups": [[[5, 0, 1]]]}]}`:                `group 1, leg 1: it moves 5, 0`,
		`{"kind": "robots", "robots": [{"x": 10, "y": 10, "groups": [[[0, 0, 1]]]}]}`:                `it moves 0, 0`,
		`{"kind": "robots", "robots": [{"x": 10, "y": 10, "groups": [[[2, 0, 0]]]}]}`:                `0 steps`,
		`{"kind": "robots", "robots": [{"x": 10, "y": 10, "groups": [[[2, 0, 1], [-4, 0, 4]]]}]}`:    `group 1, leg 2 goes to x -4, y 10`,
		`{"kind": "robots", "robots": [{"x": 10, "y": 206, "groups": [[[0, -2, 1]], [[0, 2, 2]]]}]}`: `robot 1: it starts at x 10, y 206`,
		`{"kind": "robots", "robots": [{"x": 10, "y": 186, "groups": [[[0, 2, 11]]]}]}`:              `goes to x 10, y 194`,
		`{"kind": "robots", "robots": [{"x": 10, "y": 1, "groups": [[[0, -2, 1]]]}]}`:                `goes to x 10, y -1`,
		`{"kind": "robots", "robots": [{"x": 10, "y": 10, "colour": 1, "groups": [[[2, 0, 1]]]}]}`:   `robot 1: "colour" is 1`,
		`{"kind": "robots", "robots": [{"x": 10, "y": 10, "groups": [[[2, 0, 1]]], "speed": 1}]}`:    `unknown field "speed"`,
	} {
		if _, _, err := Parse([]byte(object), Level{}); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want an error with %q", object, err, want)
		}
	}
	h := mustNew(t, `{"kind": "robots", "robots": [
		{"x": 100, "y": 50, "groups": [[[2, 0, 2], [0, -4, 1]], [[-2, 0, 2], [0, 4, 1]]]},
		{"x": 20, "y": 90, "colour": 9, "groups": [[[2, 2, 6]]]}]}`)
	r := h.(*robots)
	if h.Sprites() != 2 {
		t.Fatalf("%d sprites", h.Sprites())
	}
	w := &fakeWorld{}
	h.Start(w)
	at := func() [2][2]byte { return [2][2]byte{{r.r[0].x, r.r[0].y}, {r.r[1].x, r.r[1].y}} }
	ticks := func(n int) {
		for range n {
			h.Tick(w)
		}
	}
	ticks(10)
	if want := [2][2]byte{{100, 50}, {20, 90}}; at() != want {
		t.Fatalf("idle: at %v, want %v", at(), want)
	}
	h.(BombTaker).BombTaken(w, 1, 1)
	if len(w.sounds) != 2 {
		t.Fatalf("sounds %v as they set off", w.sounds)
	}
	ticks(3) // robot 1's group done; robot 2 walking
	if want := [2][2]byte{{104, 46}, {26, 96}}; at() != want {
		t.Fatalf("after the first group: at %v, want %v", at(), want)
	}
	h.(BombTaker).BombTaken(w, 1, 1) // robot 2 still walking: only robot 1 goes
	ticks(10)
	if want := [2][2]byte{{100, 50}, {32, 102}}; at() != want {
		t.Fatalf("after the second group: at %v, want %v", at(), want)
	}
	h.(BombTaker).BombTaken(w, 1, 1) // robot 1 back to its first group, robot 2 its only one
	ticks(3)
	if want := [2][2]byte{{104, 46}, {38, 108}}; at() != want {
		t.Fatalf("round again: at %v, want %v", at(), want)
	}
	var s [2]screen.Sprite
	h.Draw(s[:]) // drawn 2 lines up; robot 1 last went up (frame 5), robot 2 right (1)
	if s[0] != (screen.Sprite{Y: 44, X: 104, Pattern: robotPattern + 16, Colour: 15}) ||
		s[1] != (screen.Sprite{Y: 106, X: 38, Pattern: robotPattern, Colour: 9}) {
		t.Fatalf("drawn as %+v", s)
	}
	if !h.Touches(104, 46) || !h.Touches(109, 53) || h.Touches(110, 46) || !h.Touches(38, 108) || h.Touches(60, 60) {
		t.Fatal("touches wrong")
	}
	if _, ok := h.(Restarter); ok {
		t.Fatal("robots go back to their start after a death")
	}
	h.Start(w)
	if want := [2][2]byte{{100, 50}, {20, 90}}; at() != want || r.r[0].next != 0 || r.r[0].steps != 0 {
		t.Fatalf("started again: at %v, next %d", at(), r.r[0].next)
	}
}

// TestRobotFrames: as RobotHandler, waiting robots run through frames
// 1-4, walking ones show 1-2 going right, 3-4 left, 5-6 up or down, the
// second of each on every other tick.
func TestRobotFrames(t *testing.T) {
	h := mustNew(t, `{"kind": "robots", "robots": [{"x": 50, "y": 50, "groups": [[[2, 0, 2], [-2, 0, 2], [0, 2, 2]]]}]}`)
	w := &fakeWorld{}
	h.Start(w)
	var s [1]screen.Sprite
	var frames []byte
	for i := range 11 {
		if i == 4 {
			h.(BombTaker).BombTaken(w, 1, 1)
		}
		h.Tick(w)
		h.Draw(s[:])
		frames = append(frames, (s[0].Pattern-robotPattern)/4+1)
	}
	if want := []byte{2, 3, 4, 1, 2, 1, 4, 3, 6, 5, 2}; !slices.Equal(frames, want) {
		t.Fatalf("frames %v, want %v", frames, want)
	}
	for slot := range kinds["robots"].Sprites {
		if !slices.Contains(kinds["robots"].Slots, slot) {
			t.Fatalf("its sprite in $%02X isn't one of its slots", slot)
		}
	}
	// As high as the player stands, Y 0: its sprite at 254, which the chip
	// draws a line higher, from line -1.
	h = mustNew(t, `{"kind": "robots", "robots": [{"x": 50, "y": 0, "groups": [[[2, 0, 2]]]}]}`)
	h.Start(w)
	if h.Draw(s[:]); s[0].Y != 254 {
		t.Fatalf("at Y 0, its sprite's Y is %d, want 254", s[0].Y)
	}
	if len(kinds["robots"].Sprites) != 6 {
		t.Fatalf("%d frames", len(kinds["robots"].Sprites))
	}
}

// TestCheckSprites: a kind's own sprites can't share a level with a kind
// drawing with the original's patterns in their slots.
func TestCheckSprites(t *testing.T) {
	cfg := func(object string) Config {
		c, _, err := Parse([]byte(object), Level{Bombs: []Cell{{Row: 1, Col: 3}}})
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	robots := cfg(`{"kind": "robots", "robots": [{"x": 10, "y": 10, "groups": [[[2, 0, 1]]]}]}`)
	fires := cfg(`{"kind": "fires", "moves": [{"bomb": {"row": 1, "col": 3}, "to": [{"x": 39, "y": 9}]}]}`)
	patrol := cfg(`{"kind": "patrol", "from": 40, "to": 80, "y": 100}`)
	if err := CheckSprites([]Config{patrol, robots, fires}); err == nil || !strings.Contains(err.Error(), "hazard 2 (robots) has its own sprite in slot $A8, which hazard 3 (fires) draws with") {
		t.Fatalf("robots and fires: %v", err)
	}
	if err := CheckSprites([]Config{robots, patrol, robots}); err != nil {
		t.Fatalf("robots and a patrol: %v", err)
	}
}

// TestBombs: the settings are checked; a bomb starts in range, falls 3
// lines a tick through girders, whistling, explodes at the bottom after
// 65 ticks with its bang, shows its 5 explosion frames every other frame
// and is freed; it kills on its pixels and not beside them.
func TestBombs(t *testing.T) {
	for object, want := range map[string]string{
		`{"kind": "bombs", "count": 5}`:            `"count" is 5: it should be 1-4`,
		`{"kind": "bombs", "from": 100, "to": 50}`: `"to" is 50`,
		`{"kind": "bombs", "bottom": 190}`:         `"bottom" is 190`,
		`{"kind": "bombs", "from": 9, "speed": 2}`: `unknown field "speed"`,
	} {
		_, _, err := Parse([]byte(object), Level{})
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", object, err, want)
		}
	}
	w := &lcgWorld{fakeWorld: fakeWorld{floor: 100}}
	h := mustNew(t, `{"kind": "bombs", "count": 1, "from": 60, "to": 70, "bottom": 161}`)
	bs := h.(*bombs)
	if h.Sprites() != 1 {
		t.Fatalf("%d sprites", h.Sprites())
	}
	h.Start(w)
	var b *bomb
	for range 1000 {
		h.Tick(w)
		for i := range bs.b {
			if bs.b[i].state == bombFalling {
				b = &bs.b[i]
			}
		}
		if b != nil {
			break
		}
	}
	if b == nil {
		t.Fatal("no bomb started in 1000 ticks")
	}
	if b.x < 60 || b.x > 70 || b.y != 161-195+3+256 { // it moves on the tick it starts, as JM's
		t.Fatalf("started at %d, %d", b.x, b.y)
	}
	x := b.x
	w.sounds = nil
	sp := make([]screen.Sprite, 1)
	ticks := 0
	// The whistle is played on each tick, its tone JM's AUDF3 = Y (4 on,
	// 3 a tick, the first move before the loop), volume 2: the chip's
	// period 3.5(Y+1), attenuation 9.
	whistle := func() sound.Note { return w.songs[soundBombWhistle].Notes[0] }
	for b.state == bombFalling {
		y := b.y
		h.Tick(w)
		ticks++
		if b.state == bombFalling {
			jmY := 4 + 3*ticks
			if tone := whistle().Tone; tone != 0x9000|uint16((7*(jmY+1)+1)/2) {
				t.Fatalf("tick %d: the whistle's tone %#04x, for JM's Y %d", ticks, tone, jmY)
			}
		}
		h.Draw(sp)
		for _, s := range sp {
			if s.Y == 208 {
				t.Fatal("a sprite at Y 208")
			}
		}
		if b.state == bombFalling && b.y != y+3 {
			t.Fatalf("fell from %d to %d", y, b.y)
		}
	}
	if ticks != 65 || b.y != 161 || b.state != bombExplodes {
		t.Fatalf("exploded after %d ticks at %d, state %d", ticks, b.y, b.state)
	}
	if len(w.sounds) != 64 || slices.ContainsFunc(w.sounds, func(n int) bool { return n != soundBombWhistle }) || whistle().Tone != 0x92B2 {
		t.Fatalf("whistles %v, the last at %#04x", w.sounds, whistle().Tone)
	}
	if !h.Touches(x, 161) || !h.Touches(x+5, 161+7) || h.Touches(x+6, 161) || h.Touches(x, 161-10) || !h.Touches(x-6, 161) {
		t.Fatal("the falling bomb touches wrong")
	}
	w.sounds = nil
	for f := byte(5); f <= 9; f++ {
		h.(Framer).Frame(w)
		h.(Framer).Frame(w)
		if b.frame != f {
			t.Fatalf("frame %d, want %d", b.frame, f)
		}
	}
	if b.x != x-4 || len(w.sounds) != 1 || w.sounds[0] != soundBombExplode {
		t.Fatalf("exploding at x %d (from %d), sounds %v", b.x, x, w.sounds)
	}
	h.Draw(sp)
	if s := sp[0]; s.Pattern != bombPattern+4*8 || s.Colour != 13 {
		t.Fatalf("explosion frame 9 drawn as %+v", s)
	}
	// Frame 9 is columns 2-13 and lines 3-7 of the explosion's sprite.
	if !h.Touches(x-4+12, 161) || h.Touches(x-4+13, 161) || !h.Touches(x-4-5, 161+3) || h.Touches(x-4-6, 161) {
		t.Fatal("the explosion touches wrong")
	}
	h.(Framer).Frame(w)
	h.(Framer).Frame(w)
	if b.state != bombFree || h.Touches(x, 161) {
		t.Fatalf("not freed: state %d", b.state)
	}
	// The whistle goes on through the explosion, and ends on the tick
	// that finds no bomb falling or exploding.
	if w.songs[soundBombWhistle].Notes[1].Kind != sound.Repeat {
		t.Fatal("the whistle ended before the bomb was freed")
	}
	h.Tick(w)
	if b.state == bombFree && w.songs[soundBombWhistle].Notes[1].Kind != sound.End {
		t.Fatal("the whistle goes on with no bomb falling")
	}
	if soundBombWhistle != len(data.Sounds)+1 || soundBombExplode != len(data.Sounds)+2 {
		t.Fatalf("the whistle %d, the bang %d: want the first own sounds", soundBombWhistle, soundBombExplode)
	}
}

// lcgWorld is a fakeWorld whose random numbers are less regular: the
// fakeWorld's step by 37, so after a 0 in the low 3 bits comes a 5.
type lcgWorld struct {
	fakeWorld
	seed uint16
}

func (w *lcgWorld) Random() byte { w.seed = w.seed*25173 + 13849; return byte(w.seed >> 8) }

func TestBlocks(t *testing.T) {
	if _, _, err := Parse([]byte(`{"kind": "blocks", "count": 5}`), Level{}); err == nil || !strings.Contains(err.Error(), `"count" is 5: it should be 1-4`) {
		t.Errorf("count 5: %v", err)
	}
	h := mustNew(t, `{"kind": "blocks"}`)
	bs := h.(*blocks)
	if h.Sprites() != 4 {
		t.Fatalf("%d sprites, want 4", h.Sprites())
	}
	w := &fakeWorld{x: 100, y: 120}
	h.Start(w)
	h.Tick(w)
	for i, b := range bs.b {
		onEdge := b.y == 0xF8 || b.x == 0xFE || (b.x == 0x18 && b.fromLeft)
		if !onEdge || b.fired {
			t.Errorf("block %d starts at %d,%d (fired %v): want just off an edge, creeping", i, b.x, b.y, b.fired)
		}
	}

	// Level with the player, a block fires at 3 pixels a tick, and is
	// gone, and starts again, off the screen.
	bs.b[0] = block{x: 50, y: 120, dir: blockUp}
	h.Tick(w)
	if b := bs.b[0]; !b.fired || b.dir != blockRight || b.x != 53 {
		t.Errorf("level with the player: %+v, want fired right, at X 53", b)
	}
	if len(w.sounds) == 0 {
		t.Error("no sound as it fired")
	}
	for range 100 {
		h.Tick(w)
		if !bs.b[0].fired {
			break
		}
	}
	if bs.b[0].fired {
		t.Error("the fired block never started again")
	}

	// Never a kill; a push while one touches the player, up 2 times in 4.
	h.(Restarter).Restart(w)
	if bs.b[0].y != hiddenY {
		t.Error("not parked after Restart")
	}
	p := h.(Pusher)
	if d := p.Push(w); d != 0 {
		t.Errorf("parked blocks push %d", d)
	}
	bs.b[1] = block{x: 100, y: 120}
	if h.Touches(100, 120) {
		t.Error("a block kills")
	}
	count := map[byte]int{}
	for range 400 {
		count[p.Push(w)]++
	}
	if count[0] != 0 || count[input.StickUp] != 200 || count[input.StickRight] != 100 || count[input.StickLeft] != 100 {
		t.Errorf("pushes %v: want up 200, right 100, left 100", count)
	}
	// The edges of the touch: the block's columns 3-6, lines 3-6
	// against the player's columns 1-7, lines 0-9.
	for _, c := range []struct {
		dx, dy int
		touch  bool
	}{{5, 0, true}, {6, 0, false}, {-4, 0, true}, {-5, 0, false}, {0, 6, true}, {0, 7, false}, {0, -6, true}, {0, -7, false}} {
		w.x, w.y = byte(100+c.dx), byte(120+c.dy)
		if got := p.Push(w) != 0; got != c.touch {
			t.Errorf("player %+d,%+d from the block: pushed %v, want %v", c.dx, c.dy, got, c.touch)
		}
	}

	// The colour: the next of 8 every 8 frames, all the blocks alike.
	h.Start(w)
	var s [4]screen.Sprite
	var seen []byte
	for range 64 {
		h.Draw(s[:])
		if s[0].Colour != s[3].Colour {
			t.Fatal("the blocks' colours differ")
		}
		if len(seen) == 0 || seen[len(seen)-1] != s[0].Colour {
			seen = append(seen, s[0].Colour)
		}
		h.(Framer).Frame(w)
	}
	if !slices.Equal(seen, blockColours[:]) {
		t.Errorf("colours %v, want %v", seen, blockColours)
	}
}

func TestVampires(t *testing.T) {
	for _, c := range []struct{ json, want string }{
		{`{"kind": "vampires", "vampires": []}`, `"vampires" has 0: there should be 1-4`},
		{`{"kind": "vampires", "vampires": [{"x": 10, "y": 161, "wake": 1}]}`, `vampire 1: it hangs at x 10, y 161`},
		{`{"kind": "vampires", "vampires": [{"x": 10, "y": 9, "wake": 0}]}`, `vampire 1: "wake" is 0`},
		{`{"kind": "vampires", "colour": 1, "vampires": [{"x": 10, "y": 9, "wake": 1}]}`, `"colour" is 1: it should be 2-15`},
	} {
		if _, _, err := Parse([]byte(c.json), Level{}); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", c.json, err, c.want)
		}
	}
	h := mustNew(t, `{"kind": "vampires", "vampires": [{"x": 111, "y": 9, "wake": 2}, {"x": 123, "y": 7, "wake": 3}]}`)
	vs := h.(*vampires)
	if h.Sprites() != 2 {
		t.Fatalf("%d sprites, want 2", h.Sprites())
	}
	w := &fakeWorld{x: 51, y: 87}
	h.Start(w)
	f := h.(Framer)
	frames := func(n int) {
		for range n {
			f.Frame(w)
		}
	}
	// Asleep, they don't move; the second bomb wakes the first only.
	frames(70)
	h.(BombTaker).BombTaken(w, 0, 0)
	frames(70)
	if v := vs.v[0]; v.x != 111 || v.y != 9 || v.frame != 1 {
		t.Fatalf("asleep: %+v, want still at 111,9, frame 1", v)
	}
	h.(BombTaker).BombTaken(w, 0, 0)
	frames(7)
	if v := vs.v[0]; v.x != 111 || v.y != 11 || v.frame != 2 {
		t.Errorf("awake: %+v, want a step down to 111,11, frame 2", v)
	}
	if v := vs.v[1]; v.awake || v.y != 7 {
		t.Errorf("the second woke at 2 bombs: %+v", v)
	}
	if len(w.sounds) != 0 {
		t.Error("a squeak flying down, not level with the player")
	}
	// Down to the player's Y, then across at them with a squeak, 3
	// pixels a step.
	frames(7 * 38) // Y 11 + 2*38 = 87
	if v := vs.v[0]; v.y != 87 || v.x != 111 {
		t.Fatalf("%+v, want at 111,87", v)
	}
	frames(7)
	if v := vs.v[0]; v.dx != -3 || v.dy != 0 || v.x != 108 || len(w.sounds) != 1 {
		t.Errorf("level with the player: %+v, %d sounds; want turned left, at 108, a squeak", v, len(w.sounds))
	}
	// Within 1 pixel across: up or down at them.
	vs.v[0].x, vs.v[0].y = 52, 40
	frames(7)
	if v := vs.v[0]; v.dx != 0 || v.dy != 2 || v.y != 42 {
		t.Errorf("above the player, 1 pixel across: %+v, want flying down", v)
	}
	vs.v[0].x, vs.v[0].y = 49, 140
	frames(7)
	if v := vs.v[0]; v.dx != 0 || v.dy != 2 || v.y != 142 {
		t.Errorf("2 pixels across: %+v, want its course (down) kept", v)
	}
	// Off the bottom, back at the top flying down; up past the top too.
	vs.v[0].x, vs.v[0].y, vs.v[0].dx, vs.v[0].dy = 200, 159, 0, 2
	frames(7)
	if v := vs.v[0]; v.y != -33 || v.dy != 2 {
		t.Errorf("off the bottom: %+v, want at Y -33 flying down", v)
	}
	vs.v[0].y, vs.v[0].dy = -33, -2
	frames(7)
	if v := vs.v[0]; v.y != -33 || v.dy != 2 {
		t.Errorf("up past the top: %+v, want at Y -33 flying down", v)
	}
	// Across, off the edges over JM's 256 clocks.
	vs.v[0].x, vs.v[0].y, vs.v[0].dx, vs.v[0].dy = 318, 30, 3, 0
	frames(7)
	if v := vs.v[0]; v.x != -63 {
		t.Errorf("off the right: X %d, want -63", v.x)
	}
	s := make([]screen.Sprite, 2)
	for _, c := range []struct {
		x         int
		sx, sy, c byte
	}{{-63, 0, hiddenY, 14}, {-10, 22, 30, 14 | screen.EarlyClock}, {255, 255, 30, 14}, {256, 0, hiddenY, 14}} {
		vs.v[0].x = c.x
		h.Draw(s)
		if s[0].Y != c.sy || (c.sy != hiddenY && (s[0].X != c.sx || s[0].Colour != c.c)) {
			t.Errorf("drawn at X %d: %+v", c.x, s[0])
		}
	}
	vs.v[0].x, vs.v[0].y = 100, -20
	h.Draw(s)
	if s[0].Y != 236 {
		t.Errorf("above the top: Y %d, want 236", s[0].Y)
	}
	// The touch: frame 1's pixels (columns 1-8 of the sprite) against the
	// player's columns 1-7, lines 0-9; asleep too.
	h = mustNew(t, `{"kind": "vampires", "vampires": [{"x": 123, "y": 7, "wake": 1}]}`)
	h.Start(w)
	v := h.(*vampires).v[0] // asleep: its lowest pixels, line 6, at X 127-128
	for _, c := range []struct {
		x, y byte
		want bool
	}{{123, 7, true}, {123, 13, true}, {123, 14, false}, {119, 13, false}, {120, 13, true}, {127, 13, true}, {128, 13, false}} {
		if got := h.Touches(c.x, c.y); got != c.want {
			t.Errorf("vampire at %d,%d, player at %d,%d: touches %v, want %v", v.x, v.y, c.x, c.y, got, c.want)
		}
	}
}

func TestSaucers(t *testing.T) {
	for _, c := range []struct{ json, want string }{
		{`{"kind": "saucers", "count": 5}`, `"count" is 5: it should be 1-4`},
		{`{"kind": "saucers", "count": 1, "colours": [7, 4]}`, `"colours" has 2: there should be one for each of the 1 saucers`},
		{`{"kind": "saucers", "colours": [7, 1]}`, `"colours": saucer 2's is 1: it should be 2-15`},
		{`{"kind": "saucers", "shot_colour": 16}`, `"shot_colour" is 16: it should be 2-15`},
	} {
		if _, _, err := Parse([]byte(c.json), Level{}); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", c.json, err, c.want)
		}
	}
	if n := mustNew(t, `{"kind": "saucers"}`).Sprites(); n != 6 {
		t.Fatalf("%d sprites, want 2 saucers and 4 shots", n)
	}
	h := mustNew(t, `{"kind": "saucers", "count": 1, "colours": [7]}`)
	ss := h.(*saucers)
	v := &ss.s[0]
	w := &fakeWorld{x: 51, y: 87}
	h.Start(w)
	sh := h.(Shooter)

	// Set up on the first tick, off the screen; at the top on the next.
	h.Tick(w)
	if v.state != 0 || v.x != 1 || v.frame != 1 {
		t.Fatalf("set up: %+v, want X 1, frame 1, to appear", *v)
	}
	h.Tick(w)
	if v.state != 1 || v.y != 0 {
		t.Fatalf("appeared: %+v, want flying from Y 0", *v)
	}
	// Flying down past $C4: on from Y 2; up past the top, the same.
	for _, c := range []struct{ y, dy byte }{{0xC2, 2}, {0, 0xFE}} {
		w.r = 0 // the next random is 37: no new course
		v.x, v.y, v.dx, v.dy = 100, c.y, 0, c.dy
		h.Tick(w)
		if v.y != 2 || v.dy != 2 {
			t.Errorf("from Y %d by %d: %+v, want Y 2, flying down", c.y, int8(c.dy), *v)
		}
	}

	// A shot to the right from the player's middle, 3 clocks a tick;
	// the next 6 ticks later; at most 4.
	sh.Shoot(w, input.StickRight, true)
	if s := ss.shots[0]; !s.on || s.x != (2*(51+63)+1)/3+3+3 || s.y != 87+33+4 || ss.cooldown != 6 || len(w.sounds) != 2 {
		t.Fatalf("fired: %+v, cooldown %d, %d sounds", s, ss.cooldown, len(w.sounds))
	}
	for range 5 {
		sh.Shoot(w, input.StickRight, true)
	}
	if ss.shots[1].on {
		t.Fatal("a second shot within 6 ticks")
	}
	sh.Shoot(w, input.StickRight, true)
	if !ss.shots[1].on || ss.shots[0].x != 82+18 {
		t.Fatalf("6 ticks on: %+v", ss.shots)
	}
	for range 30 {
		sh.Shoot(w, input.StickRight, true)
	}
	for i, s := range ss.shots {
		if !s.on {
			t.Fatalf("shot %d not fired", i+1)
		}
	}
	// Without a direction, or without fire, nothing fires; the first
	// shot goes on to X 249 and is gone past it.
	for range 10 {
		sh.Shoot(w, 0, true)
		sh.Shoot(w, input.StickUp, false)
	}
	if s := ss.shots[0]; s.on {
		t.Fatalf("the first shot is still on, at %d", s.x)
	}
	if !ss.shots[3].on {
		t.Fatal("the last shot is gone already")
	}
	// Fire with up and left: a diagonal, from the free slot.
	sh.Shoot(w, input.StickUp|input.StickLeft, true)
	if s := ss.shots[0]; !s.on || s.dx != 0xFD || s.dy != 0xFD {
		t.Fatalf("up and left: %+v", s)
	}

	// A flying saucer on a shot is hit; on the next tick it scores 25
	// and falls; then it falls 3 lines a tick, flashing and whistling.
	ss.shots = [maxShots]shot{{on: true, x: 82, y: 124}}
	w.r, w.sounds = 0, nil
	v.state, v.x, v.y, v.dx, v.dy = 1, 82, 124-5, 0, 0
	h.Tick(w)
	if v.state != 2 {
		t.Fatalf("on a shot: %+v, want hit", *v)
	}
	h.Tick(w)
	if v.state != 3 || w.score != 25 || v.frame != 3 || len(w.sounds) != 1 {
		t.Fatalf("hit: %+v, score %d, %d sounds", *v, w.score, len(w.sounds))
	}
	ss.cycle = 2
	y := v.y
	h.Tick(w)
	if v.y != y+3 || v.colour != blockColours[2] || v.frame < 3 || v.frame > 6 {
		t.Fatalf("falling: %+v", *v)
	}
	if song := w.songs[soundSaucerWhistle]; song == nil || song.Notes[1].Kind != sound.Repeat {
		t.Fatal("no whistle falling")
	}
	// Past $C8, gone; the whistle stops; the colour stays.
	v.y = 0xC6
	h.Tick(w)
	if v.state != 0 || v.x != 0 || v.colour != blockColours[2] {
		t.Fatalf("past the bottom: %+v", *v)
	}
	if w.songs[soundSaucerWhistle].Notes[1].Kind != sound.End {
		t.Fatal("the whistle goes on")
	}
	// A falling saucer isn't hit again.
	v.state, v.x, v.y = 3, 82, 119
	ss.hits()
	if v.state != 3 {
		t.Fatalf("falling, on a shot: %+v", *v)
	}

	// It kills on touch: its row 5 (all 8 pixels) on the player's figure.
	v.state, v.frame = 1, 1
	v.x, v.y = 78, 87+33-5 // sprite X 54: pixels 55-62, the player's 52-58
	if !h.Touches(51, 87) {
		t.Error("over the player: no touch")
	}
	if h.Touches(51, 60) || h.Touches(10, 87) {
		t.Error("a touch away from the saucer")
	}

	// Drawn: the saucer at its sprite position; a shot off the left by
	// less than 32 pixels with the early clock; free shots parked.
	ss.shots = [maxShots]shot{{on: true, x: 30, y: 60}}
	s := make([]screen.Sprite, 5)
	h.Draw(s)
	if s[0].X != 54 || s[0].Y != 82 || s[0].Pattern != saucerPattern || s[0].Colour != blockColours[2] {
		t.Errorf("saucer drawn %+v", s[0])
	}
	if s[1].X != 32-18 || s[1].Y != 27 || s[1].Colour != 13|screen.EarlyClock || s[2].Y != hiddenY {
		t.Errorf("shots drawn %+v", s[1:])
	}
}

// rungLevel is a level drawn in pixels with a 12x8 ladder shape, its
// start at x 122 (column 123) from y 74, and three bombs: two that
// will give rungs and one that won't.
func rungLevel() Level {
	ladder := &pixel.Shape{Name: "ladder", Column: pixel.Ladder, Rows: make([][]byte, 8)}
	for r := range ladder.Rows {
		ladder.Rows[r] = make([]byte, 12)
	}
	girder := &pixel.Shape{Name: "girder", Rows: [][]byte{{2, 2, 2, 2}}}
	l := Level{Pixels: &pixel.Level{
		Shapes: []*pixel.Shape{girder, ladder},
		Draw:   []pixel.Stamp{{Shape: ladder, X: 122, Y: 74, Count: 2, DY: 8}},
		Bombs:  []pixel.Bomb{{X: 14, Y: 76}, {X: 101, Y: 78}, {X: 236, Y: 76}},
	}}
	for _, b := range l.Pixels.Bombs {
		l.Bombs = append(l.Bombs, Cell{Row: (b.Y + 3) / 8, Col: (b.X + 3) / 8})
	}
	return l
}

const rungsJSON = `{"kind": "rungs", "shape": "ladder", "x": 122, "y": 66, "count": 2, "dy": -8, "player_y": 71, "colour": 10,
	"carry": [{"x": 14, "y": 76}, {"x": 101, "y": 78}]}`

// TestRungs: a carry bomb gives a rung, drawn on the player; carried to
// the column at the next piece's Y, the piece is drawn and the rung
// goes; the pieces go up in turn; another bomb gives nothing; a death
// loses the rung.
func TestRungs(t *testing.T) {
	lv := rungLevel()
	for _, c := range []struct{ json, want string }{
		{`{"kind": "rungs", "shape": "girder", "x": 122, "y": 66, "count": 1, "player_y": 71, "carry": [{"x": 14, "y": 76}]}`, `"shape" "girder" isn't a ladder`},
		{`{"kind": "rungs", "shape": "rope", "x": 122, "y": 66, "count": 1, "player_y": 71, "carry": [{"x": 14, "y": 76}]}`, `"shape" is "rope": the level has no such shape`},
		{`{"kind": "rungs", "shape": "ladder", "x": 100, "y": 66, "count": 1, "player_y": 71, "carry": [{"x": 14, "y": 76}]}`, `the ladder's column, X 101, isn't one of the level's ladders'`},
		{`{"kind": "rungs", "shape": "ladder", "x": 122, "y": 66, "count": 0, "player_y": 71, "carry": [{"x": 14, "y": 76}]}`, `"count" is 0`},
		{`{"kind": "rungs", "shape": "ladder", "x": 122, "y": 10, "count": 3, "dy": -8, "player_y": 15, "carry": [{"x": 14, "y": 76}]}`, `piece 3 at x 122, y -6 goes outside the play area`},
		{`{"kind": "rungs", "shape": "ladder", "x": 122, "y": 66, "count": 1, "player_y": 71, "carry": [{"x": 15, "y": 76}]}`, `carry bomb 1: there's no bomb at x 15, y 76`},
		{`{"kind": "rungs", "shape": "ladder", "x": 122, "y": 66, "count": 1, "player_y": 71, "carry": []}`, `"carry" is empty`},
		{`{"kind": "rungs", "shape": "ladder", "x": 122, "y": 66, "count": 1, "player_y": 71, "colour": 1, "carry": [{"x": 14, "y": 76}]}`, `"colour" is 1`},
	} {
		if _, _, err := Parse([]byte(c.json), lv); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", c.json, err, c.want)
		}
	}
	if _, _, err := Parse([]byte(rungsJSON), Level{}); err == nil || !strings.Contains(err.Error(), "a level drawn in pixels") {
		t.Errorf("on a map: %v, want refused", err)
	}
	c, n, err := Parse([]byte(rungsJSON), lv)
	if err != nil || n != 1 {
		t.Fatalf("%v, %d sprites", err, n)
	}
	h, _ := c.New(lv)
	w := &fakeWorld{x: 51, y: 87}
	h.Start(w)
	f, taker := h.(Framer), h.(BombTaker)
	s := make([]screen.Sprite, 1)
	shown := func() bool { h.Draw(s); return s[0].Y != hiddenY }

	// The third bomb gives nothing; the first a rung, on the player.
	taker.BombTaken(w, lv.Bombs[2].Row, lv.Bombs[2].Col)
	if f.Frame(w); shown() {
		t.Fatal("a rung from a bomb that isn't a carry bomb")
	}
	taker.BombTaken(w, lv.Bombs[0].Row, lv.Bombs[0].Col)
	w.x, w.y = 60, 100
	f.Frame(w)
	if !shown() || s[0] != (screen.Sprite{X: 60, Y: 100, Pattern: rungPattern, Colour: 10}) {
		t.Fatalf("carried rung %+v, want on the player at 60,100", s[0])
	}
	// At the column, not at the piece's Y; off the column at its Y:
	// nothing. At both: the first piece.
	for _, p := range [][2]byte{{123, 73}, {121, 71}} {
		w.x, w.y = p[0], p[1]
		if f.Frame(w); len(w.drawn) != 0 {
			t.Fatalf("a piece drawn from %d,%d", p[0], p[1])
		}
	}
	w.x, w.y = 123, 71
	f.Frame(w)
	if !reflect.DeepEqual(w.drawn, []drawnShape{{name: "ladder", x: 122, y: 66}}) || shown() || !reflect.DeepEqual(w.sounds, []int{24}) {
		t.Fatalf("drawn %v, rung shown %v, sounds %v: want the first piece at 122,66, the rung gone, a tick", w.drawn, shown(), w.sounds)
	}
	// Not carrying, nothing more is drawn there.
	w.y = 63
	if f.Frame(w); len(w.drawn) != 1 {
		t.Fatal("a piece drawn without a rung")
	}
	// A death loses the rung; the next carry builds the second piece.
	taker.BombTaken(w, lv.Bombs[1].Row, lv.Bombs[1].Col)
	h.(Quieter).Quiet(w)
	h.(Restarter).Restart(w)
	if f.Frame(w); shown() || len(w.drawn) != 1 {
		t.Fatal("the rung kept through a death")
	}
	taker.BombTaken(w, lv.Bombs[1].Row, lv.Bombs[1].Col)
	f.Frame(w)
	if !reflect.DeepEqual(w.drawn[1:], []drawnShape{{name: "ladder", x: 122, y: 58}}) {
		t.Fatalf("drawn %v, want the second piece at 122,58", w.drawn)
	}
	// All built: carrying on draws nothing more.
	taker.BombTaken(w, lv.Bombs[0].Row, lv.Bombs[0].Col)
	w.y = 55
	if f.Frame(w); len(w.drawn) != 2 {
		t.Fatal("a piece past the last")
	}
}

// TestPrizes: a prize bomb adds its points and shows the "500" (two
// sprites) 9 lines above the player for 64 frames, in the cycling
// colours; another bomb doesn't.
func TestPrizes(t *testing.T) {
	lv := rungLevel()
	for _, c := range []struct{ json, want string }{
		{`{"kind": "prizes", "bombs": []}`, `"bombs" is empty`},
		{`{"kind": "prizes", "bombs": [{"x": 1, "y": 2}]}`, `bomb 1: there's no bomb at x 1, y 2`},
		{`{"kind": "prizes", "bombs": [{"x": 14, "y": 76}, {"x": 14, "y": 76}]}`, `bomb 2 at x 14, y 76 is listed twice`},
		{`{"kind": "prizes", "points": -1, "bombs": [{"x": 14, "y": 76}]}`, `"points" is -1: it should be 0-9999`},
	} {
		if _, _, err := Parse([]byte(c.json), lv); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", c.json, err, c.want)
		}
	}
	if _, _, err := Parse([]byte(`{"kind": "prizes", "bombs": [{"x": 14, "y": 76}]}`), Level{}); err == nil {
		t.Error("prizes on a map: not refused")
	}
	c, n, err := Parse([]byte(`{"kind": "prizes", "bombs": [{"x": 14, "y": 76}]}`), lv)
	if err != nil || n != 2 {
		t.Fatalf("%v, %d sprites", err, n)
	}
	h, _ := c.New(lv)
	w := &fakeWorld{x: 51, y: 87}
	h.Start(w)
	f, taker := h.(Framer), h.(BombTaker)
	s := make([]screen.Sprite, 2)
	taker.BombTaken(w, lv.Bombs[1].Row, lv.Bombs[1].Col)
	if h.Draw(s); w.score != 0 || s[0].Y != hiddenY || s[1].Y != hiddenY {
		t.Fatalf("not a prize: score %d, sprites %+v", w.score, s)
	}
	taker.BombTaken(w, lv.Bombs[0].Row, lv.Bombs[0].Col)
	w.x, w.y = 70, 40 // it stays where it started
	f.Frame(w)
	h.Draw(s)
	want := []screen.Sprite{{X: 51, Y: 78, Pattern: 0xA8, Colour: 13}, {X: 51, Y: 94, Pattern: 0xAC, Colour: 13}}
	if w.score != 400 || !reflect.DeepEqual(s, want) {
		t.Fatalf("score %d, sprites %+v: want 400, %+v", w.score, s, want)
	}
	for range 7 {
		f.Frame(w)
	}
	if h.Draw(s); s[0].Colour != 5 || s[1].Colour != 5 {
		t.Errorf("after 8 frames colour %d, want 5, the next cycling colour", s[0].Colour)
	}
	for range 56 {
		f.Frame(w)
	}
	if h.Draw(s); s[0].Y == hiddenY {
		t.Error("gone within 64 frames")
	}
	f.Frame(w)
	if h.Draw(s); s[0].Y != hiddenY || s[1].Y != hiddenY {
		t.Errorf("still shown after 65 frames: %+v", s)
	}
}

// pieceLevel is a level drawn in pixels with JMJ's 6x6 girder pieces
// and two bombs.
func pieceLevel() Level {
	girder := &pixel.Shape{Name: "girder", Rows: make([][]byte, 6)}
	for r := range girder.Rows {
		girder.Rows[r] = []byte{2, 2, 2, 2, 2, 2}
	}
	small := &pixel.Shape{Name: "small", Rows: [][]byte{{2, 2, 2, 2}}}
	l := Level{Pixels: &pixel.Level{
		Shapes: []*pixel.Shape{girder, small},
		Bombs:  []pixel.Bomb{{X: 14, Y: 36}, {X: 98, Y: 36}},
	}}
	for _, b := range l.Pixels.Bombs {
		l.Bombs = append(l.Bombs, Cell{Row: (b.Y + 3) / 8, Col: (b.X + 3) / 8})
	}
	return l
}

const piecesJSON = `{"kind": "pieces", "colour": 14,
	"drops": [{"bomb": {"x": 14, "y": 36}, "shape": "girder", "x": 32, "y": 42}]}`

// TestPieces: taking the drop's bomb takes the piece out and it falls 4
// lines a tick; meeting green it goes 6 lower, the girder there erased
// and drawn where it was, with the clunk; for 24 frames it goes through
// green; at the bottom it's gone. It kills on touch.
func TestPieces(t *testing.T) {
	lv := pieceLevel()
	for _, c := range []struct{ json, want string }{
		{`{"kind": "pieces", "drops": []}`, `"drops" is empty`},
		{`{"kind": "pieces", "drops": [{"shape": "girder", "x": 32, "y": 42}]}`, `drop 1: "bomb" is missing`},
		{`{"kind": "pieces", "drops": [{"bomb": {"x": 15, "y": 36}, "shape": "girder", "x": 32, "y": 42}]}`, `drop 1: there's no bomb at x 15, y 36`},
		{`{"kind": "pieces", "drops": [{"bomb": {"x": 14, "y": 36}, "shape": "beam", "x": 32, "y": 42}]}`, `"shape" is "beam": the level has no such shape`},
		{`{"kind": "pieces", "drops": [{"bomb": {"x": 14, "y": 36}, "shape": "small", "x": 32, "y": 42}]}`, `"shape" "small" is 4x1: a piece is 6x6`},
		{`{"kind": "pieces", "drops": [{"bomb": {"x": 14, "y": 36}, "shape": "girder", "x": 33, "y": 42}]}`, `"x" is 33: it should be even`},
		{`{"kind": "pieces", "drops": [{"bomb": {"x": 14, "y": 36}, "shape": "girder", "x": 32, "y": 42, "from": 170}]}`, `"from" is 170`},
		{`{"kind": "pieces", "colour": 1, "drops": [{"bomb": {"x": 14, "y": 36}, "shape": "girder", "x": 32, "y": 42}]}`, `"colour" is 1`},
		{`{"kind": "pieces", "drops": [{"bomb": {"x": 14, "y": 36}, "shape": "girder", "x": 32, "y": 42}, {"bomb": {"x": 14, "y": 36}, "shape": "girder", "x": 44, "y": 42}]}`, `drop 2: the bomb at x 14, y 36 already drops a piece`},
	} {
		if _, _, err := Parse([]byte(c.json), lv); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", c.json, err, c.want)
		}
	}
	if _, _, err := Parse([]byte(piecesJSON), Level{}); err == nil || !strings.Contains(err.Error(), "a level drawn in pixels") {
		t.Errorf("on a map: %v, want refused", err)
	}
	c, n, err := Parse([]byte(piecesJSON), lv)
	if err != nil || n != 1 {
		t.Fatalf("%v, %d sprites", err, n)
	}
	h, _ := c.New(lv)
	// A girder 32 lines lower, lines 74-79.
	w := &fakeWorld{pix: map[[2]int]byte{}}
	for x := range 256 {
		for y := 74; y < 80; y++ {
			w.pix[[2]int{x, y}] = 2
		}
	}
	h.Start(w)
	f, taker := h.(Framer), h.(BombTaker)
	s := make([]screen.Sprite, 1)
	draw := func() screen.Sprite { h.Draw(s); return s[0] }

	taker.BombTaken(w, lv.Bombs[1].Row, lv.Bombs[1].Col)
	if h.Tick(w); draw().Y != hiddenY || len(w.drawn) != 0 {
		t.Fatal("a bomb without a drop dropped a piece")
	}
	taker.BombTaken(w, lv.Bombs[0].Row, lv.Bombs[0].Col)
	h.Tick(w)
	if !reflect.DeepEqual(w.drawn, []drawnShape{{name: "girder", x: 32, y: 42, erase: true}}) {
		t.Fatalf("drawn %+v, want the piece erased at 32,42", w.drawn)
	}
	if got := draw(); got != (screen.Sprite{X: 32, Y: 45, Pattern: piecePattern, Colour: 14}) {
		t.Fatalf("sprite %+v, want at 32,46 (Y 45), fallen once", got)
	}
	for range 6 {
		h.Tick(w)
	}
	if got := draw().Y; got != 69 {
		t.Fatalf("Y %d, want 69: at line 70, on the girder", got)
	}
	w.drawn = nil
	h.Tick(w)
	want := []drawnShape{{name: "girder", x: 32, y: 76, erase: true}, {name: "girder", x: 32, y: 70}}
	if !reflect.DeepEqual(w.drawn, want) || draw().Y != 75 || !reflect.DeepEqual(w.sounds, []int{26}) {
		t.Fatalf("drawn %+v, Y %d, sounds %v: want the girder erased at line 76 and drawn at 70, Y 75, the clunk", w.drawn, draw().Y, w.sounds)
	}
	if !h.Touches(30, 70) || h.Touches(30, 60) || h.Touches(40, 70) {
		t.Error("touches wrong: the piece at 32, line 76")
	}
	// Through green for 24 frames: the girder's pixels are still there
	// in the fake world.
	for range 23 {
		f.Frame(w)
	}
	w.drawn = nil
	h.Tick(w)
	if len(w.drawn) != 0 || draw().Y != 79 {
		t.Fatalf("during the cooldown: drawn %+v, Y %d", w.drawn, draw().Y)
	}
	// After it, a girder at lines 86-91 is met from line 84: 2 lines
	// higher.
	f.Frame(w)
	for x := range 256 {
		for y := 86; y < 92; y++ {
			w.pix[[2]int{x, y}] = 2
		}
	}
	h.Tick(w)
	if h.Tick(w); !reflect.DeepEqual(w.drawn, []drawnShape{{name: "girder", x: 32, y: 90, erase: true}, {name: "girder", x: 32, y: 84}}) {
		t.Fatalf("after the cooldown: drawn %+v, want a push through at line 84", w.drawn)
	}
	// Off green, to the bottom: from line 90, 4 a tick, gone at 168.
	w.pix = nil
	for range 30 {
		f.Frame(w)
	}
	for range 19 {
		h.Tick(w)
	}
	if got := draw().Y; got != 165 {
		t.Fatalf("Y %d, want 165: at line 166", got)
	}
	if h.Tick(w); draw().Y != hiddenY || h.Touches(32, 160) {
		t.Fatal("not gone at the bottom")
	}
}

// TestFlames: a jump starts a flame the next frame, with its sound; it
// waits for the jump's next step, then burns the hole under where the
// player was, centred on their feet, and is gone, without killing. A jump
// while it burns starts no other.
func TestFlames(t *testing.T) {
	lv := pieceLevel()
	hole := &pixel.Shape{Name: "burn"}
	for range 6 {
		hole.Rows = append(hole.Rows, make([]byte, 9))
	}
	lv.Pixels.Shapes = append(lv.Pixels.Shapes, hole)
	for _, c := range []struct{ json, want string }{
		{`{"kind": "flames"}`, `"shape" is missing`},
		{`{"kind": "flames", "shape": "hole"}`, `the level has no such shape`},
		{`{"kind": "flames", "shape": "burn", "colours": [13, 9]}`, `"colours" has 2`},
		{`{"kind": "flames", "shape": "burn", "colours": [13, 9, 1, 9, 13]}`, `"colours" has 1: they`},
	} {
		if _, _, err := Parse([]byte(c.json), lv); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", c.json, err, c.want)
		}
	}
	const json = `{"kind": "flames", "shape": "burn"}`
	if _, _, err := Parse([]byte(json), Level{}); err == nil || !strings.Contains(err.Error(), "a level drawn in pixels") {
		t.Errorf("on a map: %v, want refused", err)
	}
	c, n, err := Parse([]byte(json), lv)
	if err != nil || n != 2 {
		t.Fatalf("%v, %d sprites", err, n)
	}
	h, _ := c.New(lv)
	w := &fakeWorld{x: 123, y: 3} // a step up from Y 5, on a girder at line 16
	h.Start(w)
	f, j := h.(Framer), h.(Jumper)
	s := make([]screen.Sprite, 2)
	h.Tick(w)
	f.Frame(w)
	if h.Draw(s); s[0].Y != hiddenY || s[1].Y != hiddenY || len(w.sounds) != 0 {
		t.Fatal("a flame without a jump")
	}
	j.Jumped(w)
	f.Frame(w)
	want := []screen.Sprite{{X: 116, Y: 15, Pattern: 0xA4, Colour: 13}, {X: 132, Y: 15, Pattern: 0xA8, Colour: 13}}
	if h.Draw(s); !reflect.DeepEqual(s, want) || !reflect.DeepEqual(w.sounds, []int{22}) {
		t.Fatalf("the flame %+v, sounds %v, want %+v and its sound", s, w.sounds, want)
	}
	w.x, w.y = 130, 1
	for range 3 {
		f.Frame(w) // still the jump's first step
	}
	h.Tick(w)
	j.Jumped(w) // ignored: one's burning
	f.Frame(w)
	h.Tick(w)
	for range 6 {
		f.Frame(w)
	}
	if len(w.drawn) != 0 {
		t.Fatalf("burnt at 7: %+v", w.drawn)
	}
	f.Frame(w)
	if !reflect.DeepEqual(w.drawn, []drawnShape{{name: "burn", x: 123, y: 16, erase: true}}) {
		t.Fatalf("burnt %+v, want the hole at 123,16", w.drawn)
	}
	if h.Draw(s); s[0].Pattern != 0xB4 || s[0].X != 116 || s[0].Colour != 10 {
		t.Errorf("as it burns, %+v, want the third picture where it started", s[0])
	}
	if h.Touches(123, 5) {
		t.Error("it kills")
	}
	for range 11 {
		f.Frame(w)
	}
	if h.Draw(s); s[0].Pattern != 0xA4 || s[0].Y != 15 {
		t.Errorf("at 19, %+v, want the first picture again", s[0])
	}
	f.Frame(w)
	if h.Draw(s); s[0].Y != hiddenY || s[1].Y != hiddenY || len(w.sounds) != 1 {
		t.Error("not gone at 20")
	}
	// At the left edge, drawn with the early clock.
	w.x = 5
	j.Jumped(w)
	f.Frame(w)
	if h.Draw(s); s[0].X != 30 || s[0].Colour != 13|screen.EarlyClock || s[1].X != 14 || s[1].Colour != 13 {
		t.Errorf("at the left edge: %+v", s)
	}
}

// runWorld is a fakeWorld whose random bytes are given, then 0.
type runWorld struct {
	*fakeWorld
	rs []byte
}

func (w *runWorld) Random() byte {
	if len(w.rs) == 0 {
		return 0
	}
	b := w.rs[0]
	w.rs = w.rs[1:]
	return b
}

// pick is the random bytes that pick JM's square col, row.
func pick(col, row int) []byte { return []byte{byte(col << 5), byte(row << 1)} }

func runLevel() Level {
	lv := pieceLevel()
	c := byte(pixel.Clear)
	sitting := &pixel.Shape{Name: "sitting", Rows: [][]byte{{c, 10, 10, c}, {10, c, c, 10}}}
	red := &pixel.Shape{Name: "red", Rows: [][]byte{{8, 8}}}
	lv.Pixels.Shapes = append(lv.Pixels.Shapes, sitting, red)
	return lv
}

// Spots A (14,6), B (53,6) and C (14,36) are in squares (1,1), (2,1)
// and (1,2).
const runJSON = `{"kind": "runaways", "shape": "sitting", "count": 2,
	"spots": [{"x": 14, "y": 6}, {"x": 53, "y": 6}, {"x": 14, "y": 36}]}`

func TestRunaways(t *testing.T) {
	lv := runLevel()
	for _, c := range []struct{ json, want string }{
		{`{"kind": "runaways", "count": 1, "spots": [{"x": 14, "y": 6}]}`, `"shape" is missing`},
		{`{"kind": "runaways", "shape": "red", "count": 1, "spots": [{"x": 14, "y": 6}]}`, `not green (2)`},
		{`{"kind": "runaways", "shape": "sitting", "count": 1}`, `"spots" is missing`},
		{`{"kind": "runaways", "shape": "sitting", "count": 2, "spots": [{"x": 14, "y": 6}]}`, `"count" is 2: it should be 1-1`},
		{`{"kind": "runaways", "shape": "sitting", "count": 1, "spots": [{"x": 14, "y": 6}, {"x": 20, "y": 10}]}`, `spots 1 and 2 are in the same square`},
		{`{"kind": "runaways", "shape": "sitting", "count": 1, "spots": [{"x": 254, "y": 6}]}`, `goes outside the play area`},
		{`{"kind": "runaways", "shape": "sitting", "count": 1, "colour": 1, "spots": [{"x": 14, "y": 6}]}`, `"colour" is 1`},
	} {
		if _, _, err := Parse([]byte(c.json), lv); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", c.json, err, c.want)
		}
	}
	if _, _, err := Parse([]byte(runJSON), Level{}); err == nil || !strings.Contains(err.Error(), "a level drawn in pixels") {
		t.Errorf("on a map: %v, want refused", err)
	}
	c, n, err := Parse([]byte(runJSON), lv)
	if err != nil || n != 2 {
		t.Fatalf("%v, %d sprites", err, n)
	}
	h, _ := c.New(lv)
	if b, ok := h.(BombHolder); !ok || b.Bombs() != 2 {
		t.Fatalf("holds %v bombs, want 2", h)
	}
	start := func(rs ...byte) (*runWorld, Framer) {
		// Square (0,0) has no spot, (2,1) none free once B is taken.
		w := &runWorld{&fakeWorld{x: 200, y: 150}, append(append(pick(0, 0), pick(1, 1)...), append(pick(1, 1), pick(1, 2)...)...)}
		h.Start(w)
		if want := []drawnShape{{name: "sitting", x: 14, y: 6}, {name: "sitting", x: 14, y: 36}}; !slices.Equal(w.drawn, want) {
			t.Fatalf("placed %v, want %v", w.drawn, want)
		}
		w.drawn, w.rs = nil, rs
		return w, h.(Framer)
	}
	s := make([]screen.Sprite, 2)

	// A runs right (direction 1), 3 pixels a tick, and sits down on B
	// after 13 ticks.
	w, _ := start(append(pick(1, 1), 1)...)
	h.Tick(w)
	if want := []drawnShape{{name: "sitting", x: 14, y: 6, erase: true}}; !slices.Equal(w.drawn, want) {
		t.Fatalf("started: %v, want %v", w.drawn, want)
	}
	h.Draw(s)
	if s[0].X != 17 || s[0].Y != 5 || s[0].Pattern != runPattern || s[0].Colour != 10 || s[1].Y != hiddenY {
		t.Fatalf("running: sprites %+v", s)
	}
	for range 12 {
		h.Tick(w)
	}
	if want := (drawnShape{name: "sitting", x: 53, y: 6}); w.drawn[len(w.drawn)-1] != want {
		t.Fatalf("after 13 ticks: %v, want B drawn", w.drawn)
	}
	if h.Draw(s); s[0].Y != hiddenY {
		t.Fatalf("sat down, still shown: %+v", s[0])
	}

	// A runs down (direction 2); the player on it catches it: defused,
	// and the next catch waits 5 frames.
	w, f := start(append(pick(1, 1), 2, 0, 0, 0, 0)...)
	h.Tick(w)
	w.x, w.y = 12, 7
	f.Frame(w)
	if w.defused != 1 {
		t.Fatalf("on the runner: %d defused, want 1", w.defused)
	}
	if h.Draw(s); s[0].Y != hiddenY {
		t.Fatalf("caught, still shown: %+v", s[0])
	}

	// As far to the sides as in JM: its steps put a runner's corner 3k - 1
	// pixels from the player's X, and those from -4 to 8 touch, seen from
	// JM's sprite -3 to 9.
	for d := -10; d <= 14; d += 3 {
		w, f := start(append(pick(1, 1), 2, 0, 0, 0, 0)...)
		h.Tick(w) // at 14,8
		w.x, w.y = byte(14-d), 7
		f.Frame(w)
		if got, want := w.defused == 1, d >= -4 && d <= 8; got != want {
			t.Errorf("a runner %d pixels from the player's X is caught: %v, want %v", d, got, want)
		}
	}

	// Nothing in the picked square: the bomb in the player's square,
	// C's, runs, scared, with its sound.
	w, _ = start(append(pick(0, 0), 0)...)
	w.x, w.y = 20, 40
	h.Tick(w)
	if want := []drawnShape{{name: "sitting", x: 14, y: 36, erase: true}}; !slices.Equal(w.drawn, want) || len(w.sounds) == 0 {
		t.Fatalf("scared: %v, sounds %v", w.drawn, w.sounds)
	}

	// Up off the top (y -32, JM's sprite Y 0), it comes back in there,
	// going down: 19 ticks up from y 6, one back to -32, one down.
	w, _ = start(append(pick(1, 1), 0)...)
	for range 21 {
		h.Tick(w)
	}
	if h.Draw(s); s[0].Y != 256-31 {
		t.Fatalf("up past the top: sprite Y %d, want %d (y -30)", s[0].Y, 256-31)
	}
}

// TestRunawaysSitting: a sitting bomb the player touches is defused at once,
// whether none, one or two others run and just after one is caught, and no
// bomb starts running in that frame. While they still touch another they wait
// 6 frames for it; once they've touched none, they don't.
func TestRunawaysSitting(t *testing.T) {
	// D and E, in squares (2,2) and (3,2), touch the player at 81,37 both.
	const json = `{"kind": "runaways", "shape": "sitting", "count": 5,
		"spots": [{"x": 14, "y": 6}, {"x": 53, "y": 6}, {"x": 14, "y": 36}, {"x": 78, "y": 36}, {"x": 80, "y": 36}]}`
	lv := runLevel()
	c, _, err := Parse([]byte(json), lv)
	if err != nil {
		t.Fatal(err)
	}
	hz, _ := c.New(lv)
	h := hz.(*runaways)
	start := func(running int) *runWorld {
		w := &runWorld{&fakeWorld{x: 200, y: 150}, nil}
		for _, p := range [][]byte{pick(1, 1), pick(2, 1), pick(1, 2), pick(2, 2), pick(3, 2)} {
			w.rs = append(w.rs, p...)
		}
		h.Start(w)
		for i := range running {
			w.rs = append(pick(1+i, 1), 0) // A, B: up
			h.Tick(w)
		}
		h.Frame(w) // away from them all
		w.drawn = nil
		return w
	}
	for running := range 3 {
		w := start(running)
		w.x, w.y = 16, 36 // on C
		h.Frame(w)
		if want := []drawnShape{{name: "sitting", x: 14, y: 36, erase: true}}; w.defused != 1 || !slices.Equal(w.drawn, want) || h.running() != running {
			t.Errorf("%d running: %d defused, %v, %d running after", running, w.defused, w.drawn, h.running())
		}
		w.rs = append(pick(2, 2), 0)
		if h.Tick(w); h.running() != running {
			t.Errorf("%d running: one starts in the frame a sitting bomb is taken", running)
		}
		h.Frame(w)
		w.rs = append(pick(2, 2), 0)
		if h.Tick(w); w.defused != 1 || h.running() != min(running+1, maxRunners) {
			t.Errorf("%d running: %d defused and %d running a frame later", running, w.defused, h.running())
		}
	}

	// A caught, C the frame after.
	w := start(1)
	w.x, w.y = byte(h.run[0].x-2), byte(h.run[0].y-1)
	h.Frame(w)
	w.x, w.y = 16, 36
	if h.Frame(w); w.defused != 2 || h.running() != 0 {
		t.Errorf("after a catch: %d defused, want 2, %d running", w.defused, h.running())
	}

	w = start(0)
	w.x, w.y = 81, 37
	var at []int
	for i := range 10 {
		n := w.defused
		if h.Frame(w); w.defused != n {
			at = append(at, i)
		}
	}
	if !slices.Equal(at, []int{0, 6}) {
		t.Errorf("on two at once: taken in frames %v, want 0 and 6", at)
	}
}
