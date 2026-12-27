package hazard

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"jumpman/internal/rand"
	"jumpman/internal/screen"
)

// bulletWorld is a world with the original's random numbers for its bullets.
type bulletWorld struct {
	fakeWorld
	random []byte
	at     [2]int
	touch  bool
	reads  int
}

// Random: the bullets drop every other one (bulletRandom).
func (w *bulletWorld) Random() byte {
	if w.reads++; w.reads%2 == 1 {
		return 0
	}
	r := w.random[0]
	w.random = w.random[1:]
	return r
}

func (w *bulletWorld) PlayerAt() (x, y int)                    { return w.at[0], w.at[1] }
func (w *bulletWorld) TouchesPlayer(_ []string, _, _ int) bool { return w.touch }

func (w *bulletWorld) put(x, y int) { w.at = [2]int{(x-48)*3/2 + 9, y - 33} }

// TestAtariBullets: four bullets are where the original's were on its level
// 24, frame by frame, the player put from place to place, given the random
// numbers it read. (The game-recomp project's trace/bullets.py --write.)
func TestAtariBullets(t *testing.T) {
	text, err := os.ReadFile("testdata/atari-bullets.json")
	if err != nil {
		t.Fatal(err)
	}
	var runs []struct {
		Speed  int
		Random []int
		Player [][3]int // frame, and the original's X and Y
		Moves  [][2]json.RawMessage
	}
	if err := json.Unmarshal(text, &runs); err != nil {
		t.Fatal(err)
	}
	fired, sounds := 0, 0
	for _, r := range runs {
		w := &bulletWorld{fakeWorld: fakeWorld{speed: r.Speed}}
		for _, n := range r.Random {
			w.random = append(w.random, byte(n))
		}
		b := NewAtariBullets(4, 0)
		b.Start(w)
		b.DeadFrame(w, Alive)
		n := 0
		for _, m := range r.Moves {
			var frame int
			var want [4]*[3]byte // state, x, y, or null while it's out
			if err := json.Unmarshal(m[0], &frame); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(m[1], &want); err != nil {
				t.Fatal(err)
			}
			for ; n < frame; n++ {
				for _, p := range r.Player {
					if p[0] <= max(n, r.Player[0][0]) {
						w.put(p[1], p[2])
					}
				}
				b.Frame(w)
				b.LateFrame(w)
			}
			for i, l := range b.list {
				if p := want[i]; (p == nil) != (l.state == bulletOut) || p != nil && *p != [3]byte{l.state, l.x, l.y} {
					t.Fatalf("speed %d, frame %d: bullet %d is %+v, want %v", r.Speed, frame, i+1, l, p)
				}
				if l.state == bulletFired {
					fired++
				}
			}
		}
		sounds += len(w.sounds)
	}
	if fired == 0 || sounds == 0 {
		t.Errorf("%d moments of one fired, %d sounds", fired, sounds)
	}
}

// TestAtariBulletsStart: the first tick is as far off as the original's, from
// each of the 5 places its count can be at as play starts: 0 is in the frame
// before the first of play.
func TestAtariBulletsStart(t *testing.T) {
	for speed, want := range map[int][5]int{1: {0, 1, 1, 1, 1}, 3: {0, 2, 1, 1, 1}, 4: {0, 3, 2, 1, 1}, 5: {0, 4, 3, 2, 1}, 8: {0, 7, 6, 5, 4}} {
		for at, n := range want {
			w := &bulletWorld{fakeWorld: fakeWorld{speed: speed}, random: append([]byte{byte(at)}, 1, 9, 0)}
			b := NewAtariBullets(1, 0)
			b.Start(w)
			b.DeadFrame(w, Appearing)
			b.DeadFrame(w, Alive)
			got := 0
			for ; !b.due; got++ {
				b.Frame(w)
			}
			if got != n {
				t.Errorf("speed %d, the count at %d: the first tick in frame %d, want %d", speed, at, got, n)
			}
		}
	}
}

// TestAtariBulletsDead: past a player lying dead they stand still, but for a
// touch until the player's tick, every other frame; the next life begins
// without them.
func TestAtariBulletsDead(t *testing.T) {
	w := &bulletWorld{fakeWorld: fakeWorld{speed: 1}, random: []byte{0}}
	w.put(100, 100)
	b := NewAtariBullets(2, 13)
	b.Start(w)
	b.out = true
	b.list[0] = atariBullet{state: bulletFired, x: 60, y: 50, dy: 3}
	b.list[1] = atariBullet{state: bulletFired, x: 0xFA, y: 0x47, dx: -3}
	lines := func(n int, p DeadPhase) (ys []byte) {
		for range n {
			b.DeadFrame(w, p)
			ys = append(ys, b.list[0].y)
		}
		return ys
	}
	if ys := lines(4, Lying); !slices.Equal(ys, []byte{50, 50, 50, 50}) {
		t.Errorf("untouched: %d", ys)
	}
	w.touch = true
	if ys := lines(4, Lying); !slices.Equal(ys, []byte{53, 53, 56, 56}) {
		t.Errorf("touched: %d", ys)
	}
	if got, want := b.Dots(), []screen.Dot{{X: 26, Y: 24, Width: 3, Height: 2, Colour: 13}, {X: 302, Y: 39, Width: 3, Height: 2, Colour: 13}}; !slices.Equal(got, want) {
		t.Errorf("they show as %v, want %v", got, want)
	}
	b.Restart(w)
	if b.TouchPlayer(w) || len(b.Dots()) != 0 {
		t.Error("some are left as the next life begins")
	}
	// After the last bomb a touch sets them going for good.
	b.list[0] = atariBullet{state: bulletFired, x: 60, y: 50, dy: 3}
	b.list[1] = atariBullet{state: bulletFired, x: 60, y: 50, dy: 3}
	lines(1, Ended)
	w.touch = false
	if ys := lines(3, Ended); !slices.Equal(ys, []byte{56, 59, 62}) {
		t.Errorf("after the last bomb: %d", ys)
	}
}

// TestAtariBulletsEdge: a bullet touches the player only where the original's
// chip looks for it, up to clock $DD: its second clock, at $DE, doesn't count.
func TestAtariBulletsEdge(t *testing.T) {
	w := &bulletWorld{touch: true}
	b := NewAtariBullets(1, 0)
	for _, tt := range []struct {
		x    byte
		want bool
	}{{0x20, false}, {0x21, true}, {0xDD, true}, {0xDE, false}} {
		if b.list[0] = (atariBullet{state: bulletFired, x: tt.x, y: 80}); b.TouchPlayer(w) != tt.want {
			t.Errorf("at X $%02X: touches %v", tt.x, !tt.want)
		}
	}
}

// randomWorld has the game's own random numbers (World.Random).
type randomWorld struct {
	fakeWorld
	rand rand.Rand
}

func (w *randomWorld) Random() (r byte) {
	for range 7 {
		r = w.rand.Next()
	}
	return r
}

// TestAtariBulletsChance: with the game's random numbers a bullet comes in at
// the top, the right and the left a third each, in either half of it, and
// drifts each way a quarter, whatever the others were.
func TestAtariBulletsChance(t *testing.T) {
	const n = 48000
	w := &randomWorld{rand: 1}
	var got [3][2][4]int
	for range n {
		var l atariBullet
		l.comeIn(w)
		side, half := 0, l.x/128
		if l.y != 5 || l.x == 5 || l.x == 0xFA { // the top's are seldom there
			side, half = 1, l.y/101
			if l.x == 5 {
				side = 2
			}
		}
		way := slices.Index([][2]int8{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}, [2]int8{l.dx, l.dy})
		got[side][half][way]++
	}
	for side := range got {
		for half := range got[side] {
			for way, k := range got[side][half] {
				if k < n/24*85/100 || k > n/24*115/100 {
					t.Errorf("side %d, half %d, way %d: %d of %d, want a 24th", side, half, way, k, n)
				}
			}
		}
	}
}
