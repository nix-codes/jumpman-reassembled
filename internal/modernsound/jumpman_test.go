package modernsound

import (
	"maps"
	"math"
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

// The title has modern sound, tune and demo level, but for the demo's hum and
// warble; so has the menu a button goes to, and nothing of the title goes on
// there. There's no drone, and each sound is heard as often as it's played.
func TestJumpmanTitle(t *testing.T) {
	t.Parallel()
	var in [2]input.Controller
	r := game.Start(jumpman(t), psg.NewPSG(), &in)
	defer r.Stop()
	var w watcher
	hits, notes, tunes := map[int]int{}, [analogVoices]int{}, map[string]int{}
	bare := 0
	const press = 3500 // while the tune plays again
	for f := range press + 100 {
		in[0] = input.Controller{FireLeft: f >= press && f < press+8, Down: f >= press+40 && f < press+46}
		if err := r.Frame(); err != nil {
			t.Fatal(err)
		}
		c := w.watch(r.Game)
		if !c.Covered {
			bare++
			continue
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
	if bare < 200 || bare > 230 { // the hum's 190 and the warble's 32
		t.Errorf("%d frames have the original's sound", bare)
	}
	if want := (map[int]int{jmJump: 7, jmFall: 1, jmBullet: 2}); !maps.Equal(hits, want) {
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

// A game over has the original's sound from the screen's melting to the next
// game, its silences too.
func TestJumpmanOver(t *testing.T) {
	t.Parallel()
	var in [2]input.Controller
	r, err := game.StartLevel(jumpman(t), psg.NewPSG(), &in, game.LevelPlay{Level: 17, Speed: 3, Lives: 1, Game: true})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Stop()
	var w watcher
	over, again := 0, 0
	for f := 0; f < 6000 && again == 0; f++ {
		if err := r.Frame(); err != nil {
			t.Fatal(err)
		}
		c := w.watch(r.Game)
		switch {
		case !c.Covered:
			over++
		case over > 0:
			again = f
			if w.jumpman.tune != "level-start" {
				t.Errorf("frame %d has modern sound, %d after the game's over: %v", f, over, areas(r.Game))
			}
		}
	}
	if over < 300 || again == 0 {
		t.Errorf("the game was over for %d frames, the next started on %d", over, again)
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
		most := 0.16
		if name == "menu" || name == "variant" { // high up, where the Atari's are further off
			most = 0.32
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
			if tune.Beat == 0 || len(tune.Chords) > 0 {
				t.Errorf("%s: %+v", name, tune)
			}
			continue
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
	for kind := jmWalk; kind <= jmDeath; kind++ {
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
