package modernsound

import (
	"maps"
	"math"
	"slices"
	"strings"
	"testing"

	"jumpman/internal/cartridge"
	"jumpman/internal/game"
	"jumpman/internal/input"
	"jumpman/internal/psg"
	"jumpman/internal/session"
	"jumpman/internal/sound"
	"jumpman/internal/soundset"
)

func jumpman(t *testing.T) *cartridge.Cartridge {
	t.Helper()
	for _, c := range cartridge.Included() {
		if c.Modern == cartridge.ModernJumpman {
			return c
		}
	}
	t.Fatal("no cartridge has Jumpman's modern look")
	return nil
}

// playJumpman plays a level of Jumpman's: a walk, a
// jump and a fall, and up a ladder's foot if he's on it by then.
func playJumpman(t *testing.T, level byte, frames int, each func(f int, g *game.Game)) {
	t.Helper()
	s, err := session.Parse("499-559:right,529-532:fire,599-659:left,629-632:fire,660-899:left,1105-1124:up")
	if err != nil {
		t.Fatal(err)
	}
	var in [2]input.Controller
	r, err := game.StartLevel(jumpman(t), psg.NewPSG(), &in, game.LevelPlay{Level: level, Speed: 3, Lives: 4})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Stop()
	for f := range frames {
		in[0] = s.At(f)
		if err := r.Frame(); err != nil {
			t.Fatal(err)
		}
		each(f, r.Game)
	}
}

// Jumpman's level 1 has modern sound all through, and each of the original's
// is heard once each time.
func TestJumpmanHits(t *testing.T) {
	t.Parallel()
	var w watcher
	hits := map[int]int{}
	whistled := false
	playJumpman(t, 1, 1300, func(f int, g *game.Game) {
		if f == 1100 { // on a ladder's foot, to climb a little
			g.Jumpman.X, g.Jumpman.Y = 147, 111
		}
		c := w.watch(g)
		if !c.Covered {
			t.Fatalf("frame %d has no modern sound: %v", f, areas(g))
		}
		whistled = whistled || c.Fall > 0
		for _, h := range c.Hits {
			hits[h.Kind]++
			if math.Abs(h.Pan) > 1 {
				t.Errorf("frame %d: sound %d is at %v", f, h.Kind, h.Pan)
			}
		}
	})
	want := map[int]int{jmAppear: 2, jmJump: 1, landing: 1, jmFall: 1, jmDeath: 1, jmTick: 2}
	for kind, n := range want {
		if hits[kind] != n {
			t.Errorf("sound %d was heard %d times, want %d", kind, hits[kind], n)
		}
	}
	if hits[jmWalk] < 5 || hits[jmClimb] < 2 || hits[jmBullet] == 0 || hits[jmThud] < 2 || !whistled {
		t.Errorf("%d steps, %d rungs, %d shots, %d thuds, whistled %v", hits[jmWalk], hits[jmClimb], hits[jmBullet], hits[jmThud], whistled)
	}
}

// The hazards' faint sounds and those heard all the time stay under the rest.
func TestJumpmanFaint(t *testing.T) {
	t.Parallel()
	level := func(kind int) float64 {
		l, _ := loudness(60, func(f int) cue {
			if f > 0 {
				return cue{}
			}
			return cue{Hits: []hit{{Kind: kind}}}
		})
		return l
	}
	step, bullet := level(jmWalk), level(jmBullet)
	for _, kind := range []int{jmRung, jmFork, jmHail, jmSword, jmSwoop, jmRoll, jmHome, jmLeave, jmBleep, jmBleep + 1} {
		if l := level(kind); l < step*0.8 || l > bullet*0.8 {
			t.Errorf("sound %d is %.3f loud, a step %.3f and a shot %.3f", kind, l, step, bullet)
		}
	}
}

// The title has modern sound, tune and demo level; so has the menu a button goes to, and nothing of the title goes on
// there. There's no drone, and each sound is heard as often as it's played.
func TestJumpmanTitle(t *testing.T) {
	t.Parallel()
	var in [2]input.Controller
	r := game.Start(jumpman(t), psg.NewPSG(), &in)
	defer r.Stop()
	var w watcher
	hits, notes, tunes := map[int]int{}, [analogVoices]int{}, map[string]int{}
	hums := 0
	const press = 3500 // while the tune plays again
	for f := range press + 100 {
		in[0] = input.Controller{FireLeft: f >= press && f < press+8, Down: f >= press+40 && f < press+46}
		if err := r.Frame(); err != nil {
			t.Fatal(err)
		}
		c := w.watch(r.Game)
		if !c.Covered {
			t.Fatalf("frame %d has the original's sound: %v", f, areas(r.Game))
		}
		if c.Hum {
			hums++
		}
		if c.Drone || c.Chord != nil {
			t.Fatalf("frame %d has a drone or a chord", f)
		}
		tunes[w.jumpman.tune]++
		for _, h := range c.Hits {
			hits[h.Kind]++
		}
		for i, p := range c.Parts {
			if p.Start && f < 700 {
				notes[i]++
			}
			if p.Freq > 0 && i > 0 && r.Game.Page() != nil {
				t.Errorf("frame %d: the tune goes on in the menu", f)
			}
		}
	}
	if hums < 185 || hums > 192 {
		t.Errorf("the hum lasts %d frames, not 190", hums)
	}
	if want := (map[int]int{jmJump: 7, jmFall: 1, jmBullet: 2, jmWarble: 1}); !maps.Equal(hits, want) {
		t.Errorf("the demo's sounds are %v, want %v", hits, want)
	}
	for i, s := range soundset.JMSound("title") {
		want := 0
		for _, n := range s.Notes {
			if n.Kind == sound.Plain {
				want++
			}
		}
		if notes[i] != want {
			t.Errorf("part %d of the tune has %d notes, want %d", i, notes[i], want)
		}
	}
	if tunes["title"] < 1300 || tunes["menu"] < 15 || tunes["variant"] < 4 {
		t.Errorf("frames of each tune: %v", tunes)
	}
}

// What follows a game has modern sound, from the screen's melting to the next
// game, without a drone: the melting, and each tune in its turn.
func TestJumpmanOver(t *testing.T) {
	t.Parallel()
	var in [2]input.Controller
	r, err := game.StartLevel(jumpman(t), psg.NewPSG(), &in, game.LevelPlay{Level: 17, Speed: 3, Lives: 1, Game: true})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Stop()
	var w watcher
	melts, tunes, over := 0, []string{}, false
	loud := map[float64]bool{}
	for f := 0; f < 6000 && !slices.Contains(tunes, "level-start"); f++ {
		if r.Game.Over() == nil && !over {
			r.Game.Players.Cur().Score = 99999 // a new high score
		}
		in[0] = input.Controller{FireLeft: over && f%60 < 4} // for the initials
		if err := r.Frame(); err != nil {
			t.Fatal(err)
		}
		c := w.watch(r.Game)
		if r.Game.Over() == nil {
			if !over {
				continue
			}
			if r.Game.Page() != nil {
				break
			}
		}
		over = true
		if !c.Covered || c.Drone {
			t.Fatalf("frame %d: covered %v, drone %v: %v", f, c.Covered, c.Drone, areas(r.Game))
		}
		if c.Melt.Level > 0 {
			melts++
			loud[c.Melt.Level] = true
			if c.Melt.Freq == 0 || c.Melt.Level > 1 {
				t.Fatalf("frame %d: the melting is %+v", f, c.Melt)
			}
		}
		if n := w.jumpman.tune; n != "" && (len(tunes) == 0 || tunes[len(tunes)-1] != n) {
			tunes = append(tunes, n)
		}
	}
	if melts < 200 || len(loud) < 4 {
		t.Errorf("it melts for %d frames, in %d strengths", melts, len(loud))
	}
	if want := []string{"game-over", "initial", "high-score", "level-start"}; !slices.Equal(tunes, want) {
		t.Errorf("the tunes are %v, want %v", tunes, want)
	}
}

// A game that's won has modern sound for each of its players: their lives'
// points, and the winning tune with its chords, without a drone under it.
func TestJumpmanWon(t *testing.T) {
	t.Parallel()
	c := *jumpman(t)
	menu := *c.Menu
	menu.Games = slices.Clone(menu.Games)
	menu.Games[0].First, menu.Games[0].Last = 1, 1
	c.Menu = &menu
	var in [2]input.Controller
	r := game.Start(&c, psg.NewPSG(), &in)
	defer r.Stop()
	g := r.Game
	var w watcher
	played, wins, chords, points := 0, 0, 0, 0
	winning, tune := false, ""
	for f := 0; f < 20000 && !(wins == 2 && !winning); f++ {
		in[0] = input.Controller{}
		if p := g.Page(); f%40 >= 20 {
			switch {
			case p != nil && p.Kind == game.PlayersPage:
				in[0].Keys[2] = true
			case p != nil && p.Kind == game.GameMenuPage:
				in[0].Keys[1] = true
			case g.Scene() != nil:
				in[0].FireLeft = true
			}
		}
		if g.BombsLeft != 0 {
			if played++; played%500 == 0 {
				g.BombsLeft = 0
			}
		}
		if err := r.Frame(); err != nil {
			t.Fatal(err)
		}
		q := w.watch(g)
		if w.jumpman.tune == "bonus-line" && tune != "bonus-line" {
			points++
		}
		tune = w.jumpman.tune
		for i, p := range areas(g) {
			if song := w.jumpman.songs[p.song]; !q.Covered && (song.Name == "bonus-line" || song.Name == "game-end") {
				t.Fatalf("frame %d: area %d has the original's %s", f, i, song.Name)
			}
		}
		now := g.Winning() != nil
		if now && !winning {
			wins++
		}
		if winning = now; !now {
			continue
		}
		if !q.Covered || q.Drone {
			t.Fatalf("frame %d of the win: covered %v, drone %v", f, q.Covered, q.Drone)
		}
		if q.Chord != nil {
			chords++
		}
	}
	if want := len(jmTunes["game-end"].Chords); wins != 2 || chords < 2*(want-1) || chords > 2*want || points < 2 {
		t.Errorf("%d players won, with %d chords and %d lives' points", wins, chords, points)
	}
}

// Its tunes have the original's notes, to the nearest true one, and their
// chords come in order, and start and end with them.
func TestJumpmanTunes(t *testing.T) {
	t.Parallel()
	for name, tune := range jmTunes {
		songs := soundset.JMSound(name)
		parts := 2
		if tune.Synth != nil {
			parts = len(tune.Synth)
		}
		if len(songs) != parts {
			t.Fatalf("%s has %d parts", name, len(songs))
		}
		most := 0.18
		if parts == 1 { // high up, where the Atari's are further off
			most = 0.51
		}
		var first, end int
		mean := make([]float64, parts)
		for i, s := range songs {
			at, n := 0, 0
			for _, note := range s.Notes {
				if f := frequency(note.Tone); note.Kind == sound.Plain && f > 0 {
					if off := math.Abs(12 * math.Log2(inTune(f)/f)); off > most {
						t.Errorf("%s: %.1f Hz is %.2f semitones off", name, f, off)
					}
					if n == 0 && i == 0 {
						first = at
					}
					mean[i] += math.Log2(f) * float64(note.Length)
					n += int(note.Length)
				}
				at += int(note.Length)
			}
			mean[i] /= float64(n)
			end = max(end, at)
		}
		if name == "level-start" || strings.HasPrefix(name, "level-end") {
			if mean[tune.High] < mean[1-tune.High] {
				t.Errorf("%s: the melody is the lower part", name)
			}
		}
		if tune.Synth != nil {
			if tune.Beat == 0 {
				t.Errorf("%s: %+v", name, tune)
			}
			if len(tune.Chords) == 0 {
				continue
			}
		}
		last := -1
		for i, c := range tune.Chords {
			if c.At <= last || (len(c.Notes) == 0) != (i == len(tune.Chords)-1) {
				t.Errorf("%s: chord %d is at %d, after one at %d, with notes %v", name, i, c.At, last, c.Notes)
			}
			last = c.At
		}
		if at := tune.Chords[0].At; at != first {
			t.Errorf("%s: the first chord is at %d, the tune starts at %d", name, at, first)
		}
		if last < end-2 || last > end+4 {
			t.Errorf("%s: the last chord goes at %d, the tune ends at %d", name, last, end)
		}
	}
}

// Its effects are as loud next to each other as they should be, and end.
func TestJumpmanLoudness(t *testing.T) {
	t.Parallel()
	loud := map[int]float64{}
	hum, peak := loudness(60, func(int) cue { return cue{Hum: true} })
	melts, top := loudness(60, func(f int) cue { return cue{Melt: melt{Freq: 300 * float64(1+f%7), Level: 0.1 + 0.05*float64(f%9)}} })
	for name, l := range map[string]float64{"hum": hum, "melting": melts} {
		if l < 0.02 || l > 0.2 || max(peak, top) > 0.95 {
			t.Errorf("the %s is %.3f loud, the loudest sample %.2f", name, l, max(peak, top))
		}
	}
	if l, _ := loudness(120, func(f int) cue { return cue{Hum: f == 0, Melt: melt{300, 1 - float64(min(f, 1))}} }); l == 0 {
		t.Error("neither is heard for a frame")
	}
	for kind := jmWalk; kind <= jmDeath; kind++ {
		if kind == jmHum { // it's no hit
			continue
		}
		l, peak := loudness(60, func(f int) cue {
			if f > 0 {
				return cue{}
			}
			return cue{Hits: []hit{{Kind: kind, Pan: 0.5}}}
		})
		loud[kind] = l
		if !(peak <= 0.95) || l < 0.01 { // nor NaN
			t.Errorf("sound %d is %.3f loud, its loudest sample %.2f", kind, l, peak)
		}
	}
	for _, kind := range []int{jmJump, jmFall, jmThud, jmBullet, jmBomb, jmRobot, jmExplode, jmSqueak,
		jmSaucer, jmGirder, jmFlame, jmScare, jmDragon, jmFreeze, jmGunman} {
		if loud[kind] < loud[jmWalk]*1.5 || loud[kind] > loud[jmBomb]*1.05 {
			t.Errorf("sound %d is %.3f loud, a step %.3f", kind, loud[kind], loud[jmWalk])
		}
	}
}
