package game

import (
	"slices"
	"testing"

	"jumpman/internal/cartridge"
	"jumpman/internal/data"
	"jumpman/internal/hazard"
	"jumpman/internal/input"
	"jumpman/internal/psg"
	"jumpman/internal/screen"
)

// trap is a hazard for the tests: one sprite, which touches the player
// from its 100th tick on. It counts the calls it gets.
type trap struct{ starts, restarts, ticks int }

var traps []*trap // the traps made, newest last

func init() {
	hazard.Register(hazard.Kind{Name: "test-trap", New: func([]byte, hazard.Level) (hazard.Hazard, error) {
		t := &trap{}
		traps = append(traps, t)
		return t, nil
	}})
}

const trapPattern = 0x44

func (t *trap) Sprites() int           { return 1 }
func (t *trap) Start(hazard.World)     { t.starts++ }
func (t *trap) Restart(hazard.World)   { t.restarts++; t.ticks = 0 }
func (t *trap) Tick(hazard.World)      { t.ticks++ }
func (t *trap) Touches(x, y byte) bool { return t.ticks >= 100 }
func (t *trap) Draw(s []screen.Sprite) {
	s[0] = screen.Sprite{Y: 40, X: 50, Pattern: trapPattern, Colour: 0x0F}
}

// standingLevel is a level the player stands in, its one bomb out of
// reach.
func standingLevel() data.Level {
	l := quickLevel("STAND")
	l.Bombs = []data.Bomb{{Row: 1, Col: 1}}
	return l
}

// playLevel starts a new game on level 1 of cart, past the title.
func playLevel(t *testing.T, cart *cartridge.Cartridge) *Runner {
	t.Helper()
	r := Start(cart, psg.NewPSG(), new([2]input.Controller))
	for range 100 {
		if err := r.Frame(); err != nil {
			t.Fatal(err)
		}
	}
	r.GoToLevel(1)
	return r
}

// TestHazardHooks: a level's hazards are made as it starts, called on
// the game's ticks, drawn on screen, and kill the player on touch; after
// the death they're restarted, not made again.
func TestHazardHooks(t *testing.T) {
	c, _, err := hazard.Parse([]byte(`{"kind": "test-trap"}`), hazard.Level{})
	if err != nil {
		t.Fatal(err)
	}
	l := cartridge.Level{Level: standingLevel(), Hazards: []hazard.Config{c}}
	l.Sprites = data.SpriteRange{First: cartridge.FirstHazardSprite, Count: 1}
	traps = nil
	r := playLevel(t, &cartridge.Cartridge{Title: "TRAP", Levels: []cartridge.Level{l}})
	g := r.Game
	shown := false
	for range 3000 {
		if err := r.Frame(); err != nil {
			t.Fatal(err)
		}
		if slices.ContainsFunc(g.Screen.Sprites[:], func(s screen.Sprite) bool {
			return s.Pattern == trapPattern && s.X == 50 && s.Y == 40
		}) {
			shown = true
		}
	}
	if len(traps) != 1 {
		t.Fatalf("%d traps made, want 1", len(traps))
	}
	tr := traps[0]
	if tr.starts != 1 || tr.restarts < 2 {
		t.Fatalf("started %d times, restarted %d: want 1, and a restart after each death", tr.starts, tr.restarts)
	}
	if lives := g.Players.All[0].Lives; lives >= 4 {
		t.Fatalf("%d lives: the trap killed nobody", lives)
	}
	if !shown {
		t.Fatal("the trap's sprite was never on screen")
	}
}

// TestRemadeHurricane: Jumpman Junior Remade's level 3, the original's
// Hurricane rebuilt with the birds and wind hazards: the birds fly on
// screen and the wind pushes the player. With the birds alone, the
// player standing still isn't moved, and is killed by them. (Movement is
// only looked at before the first hit: a hit bounces the player.)
func TestRemadeHurricane(t *testing.T) {
	hurricane := remadeLevel(t, 12)
	birdsOnly := hurricane
	birdsOnly.Hazards = hurricane.Hazards[:1]

	for _, tt := range []struct {
		name  string
		level cartridge.Level
	}{{"birds and wind", hurricane}, {"birds alone", birdsOnly}} {
		t.Run(tt.name, func(t *testing.T) {
			r := playLevel(t, &cartridge.Cartridge{Title: "HURRICANE", Levels: []cartridge.Level{tt.level}})
			g := r.Game
			birdsSeen, pushed, moved := 0, false, false
			for range 20000 {
				if err := r.Frame(); err != nil {
					t.Fatal(err)
				}
				for _, s := range g.Screen.Sprites {
					if s.Colour == 0x0E && slices.Contains(data.L12Flap[:], s.Pattern) {
						birdsSeen++
					}
				}
				// In play (not walking in along the bottom), before the first hit.
				playing := g.field != nil && g.Jumpman.Y == g.level().StartY
				if playing && g.Players.All[0].Lives == 4 && !g.Jumpman.Fall.Falling && g.Jumpman.X != g.level().StartX {
					moved = true
					if g.Jumpman.X > g.level().StartX+20 {
						pushed = true
					}
				}
			}
			if birdsSeen < 1000 {
				t.Fatalf("birds on screen %d times", birdsSeen)
			}
			wind := len(tt.level.Hazards) == 2
			if wind != pushed {
				t.Fatalf("with wind %v, the player pushed %v", wind, pushed)
			}
			if !wind {
				if moved {
					t.Fatal("without wind, the player moved")
				}
				if lives := g.Players.All[0].Lives; lives == 4 {
					t.Fatal("standing among the birds, the player never lost a life")
				}
			}
		})
	}
}

// TestPatrolInPlay: HAZARDS.md's example kind, on a level, pacing across
// the player's start, kills the player standing there.
func TestPatrolInPlay(t *testing.T) {
	l := standingLevel() // starts at 123, 157
	c, n, err := hazard.Parse([]byte(`{"kind": "patrol", "from": 40, "to": 200, "y": 157}`), hazard.Level{})
	if err != nil {
		t.Fatal(err)
	}
	cl := cartridge.Level{Level: l, Hazards: []hazard.Config{c}}
	cl.Sprites = data.SpriteRange{First: cartridge.FirstHazardSprite, Count: byte(n)}
	r := playLevel(t, &cartridge.Cartridge{Title: "PATROL", Levels: []cartridge.Level{cl}})
	for range 3000 {
		if err := r.Frame(); err != nil {
			t.Fatal(err)
		}
	}
	if lives := r.Game.Players.All[0].Lives; lives >= 4 {
		t.Fatalf("%d lives: the patrol killed nobody", lives)
	}
}

// TestRobotsInPlay: a robot idling at the player's start kills them, and
// stays there after the death. Its sprites are loaded as its level starts,
// and the next level, without robots, has the original's back.
func TestRobotsInPlay(t *testing.T) {
	l := standingLevel() // starts at 123, 157
	c, n, err := hazard.Parse([]byte(`{"kind": "robots", "robots": [{"x": 123, "y": 157, "groups": [[[2, 0, 4]]]}]}`), hazard.Level{})
	if err != nil {
		t.Fatal(err)
	}
	cl := cartridge.Level{Level: l, Hazards: []hazard.Config{c}}
	cl.Sprites = data.SpriteRange{First: cartridge.FirstHazardSprite, Count: byte(n)}
	plain := cartridge.Level{Level: standingLevel()}
	r := playLevel(t, &cartridge.Cartridge{Title: "ROBOTS", Levels: []cartridge.Level{cl, plain}})
	for range 800 {
		if err := r.Frame(); err != nil {
			t.Fatal(err)
		}
	}
	if lives := r.Game.Players.All[0].Lives; lives >= 4 {
		t.Fatalf("%d lives: the robot killed nobody", lives)
	}
	s := r.Game.SpriteAttrs[cartridge.FirstHazardSprite]
	if s.X != 123 || s.Y != 155 { // drawn 2 lines up, for its height
		t.Fatalf("the robot is drawn at %d, %d, not where it waited", s.X, s.Y)
	}
	for slot, sp := range c.Sprites() {
		if got := r.Game.Screen.SpritePatterns[int(slot)*8 : int(slot)*8+32]; !slices.Equal(got, sp.Bytes()) {
			t.Fatalf("the robot's sprite in $%02X isn't loaded: %x", slot, got)
		}
	}
	// The ending (its birds) has the original's patterns back.
	r.Game.rules.ending()
	if !slices.Equal(r.Game.Screen.SpritePatterns[:], data.SpritePatternBytes()) {
		t.Fatal("the ending doesn't have the original's sprite patterns back")
	}
	// So does the next level, started with the last one's in VRAM.
	r.Game.rules.start()
	r.Game.Cartridge.Levels[0] = plain
	r.Game.rules = r.Game.newRules()
	r.Game.rules.start()
	if !slices.Equal(r.Game.Screen.SpritePatterns[:], data.SpritePatternBytes()) {
		t.Fatal("the next level doesn't have the original's sprite patterns back")
	}
}

// gun is a hazard for the tests that shoots (hazard.Shooter): it counts
// the ticks fire is held with the stick right, and scores 25 the first
// time.
type gun struct{ fired int }

func init() {
	hazard.Register(hazard.Kind{Name: "test-gun", New: func([]byte, hazard.Level) (hazard.Hazard, error) {
		return &gun{}, nil
	}})
}

func (g *gun) Sprites() int           { return 0 }
func (g *gun) Start(hazard.World)     {}
func (g *gun) Tick(hazard.World)      {}
func (g *gun) Touches(x, y byte) bool { return false }
func (g *gun) Draw([]screen.Sprite)   {}
func (g *gun) Shoot(w hazard.World, stick byte, fire bool) {
	if fire && stick == input.StickRight {
		if g.fired++; g.fired == 1 {
			w.AddScore(25)
		}
	}
}

// TestShooterInPlay: on a level with a hazard that shoots, fire with
// right walks the player right instead of jumping, and the hazard gets
// the joystick on each tick and can score. Without one, it jumps.
func TestShooterInPlay(t *testing.T) {
	for _, shooting := range []bool{true, false} {
		l := cartridge.Level{Level: standingLevel()}
		var g *gun
		if shooting {
			c, _, err := hazard.Parse([]byte(`{"kind": "test-gun"}`), hazard.Level{})
			if err != nil {
				t.Fatal(err)
			}
			l.Hazards = []hazard.Config{c}
		}
		in := new([2]input.Controller)
		r := Start(&cartridge.Cartridge{Title: "GUN", Levels: []cartridge.Level{l}}, psg.NewPSG(), in)
		frames(t, r, 100)
		r.GoToLevel(1)
		untilAppeared(t, r)
		if shooting {
			g = r.Game.rules.(*cartridgeRules).hazards[0].(*gun)
		}
		x0, y0, score := r.Game.Jumpman.X, r.Game.Jumpman.Y, r.Game.Players.Cur().Score
		in[0] = input.Controller{Right: true, FireLeft: true}
		jumped := false
		for range 60 {
			frames(t, r, 1)
			jumped = jumped || r.Game.Jumpman.Y != y0
		}
		if jumped != !shooting {
			t.Fatalf("with a shooter %v, the player jumped %v", shooting, jumped)
		}
		if !shooting {
			continue
		}
		if r.Game.Jumpman.X <= x0 {
			t.Fatalf("the player didn't walk right: X %d, from %d", r.Game.Jumpman.X, x0)
		}
		if g.fired < 10 {
			t.Fatalf("the gun saw fire with right on %d ticks", g.fired)
		}
		if got := r.Game.Players.Cur().Score - score; got != 25 {
			t.Fatalf("the gun scored %d, want 25", got)
		}
	}
}
