package modernsound

import (
	"slices"
	"testing"

	"jumpman/internal/cartridge"
	"jumpman/internal/data"
	"jumpman/internal/game"
	"jumpman/internal/input"
	"jumpman/internal/psg"
	"jumpman/internal/sound"
)

// playPages plays Junior from its title, through the menu and a level lost at
// once, to the high scores and a new initial, for as long as each says to go on.
func playPages(t *testing.T, each func(f int, g *game.Game) bool) {
	t.Helper()
	var in [2]input.Controller
	r := game.Start(cartridge.Default(), psg.NewPSG(), &in)
	defer r.Stop()
	g := r.Game
	for f := range 12000 {
		in[0] = input.Controller{}
		if p := g.Page(); p != nil && f > 900 && f%40 < 8 {
			switch p.Kind {
			case game.TitlePage:
				in[0].Keys[input.KeyHash] = true
			case game.MenuPage:
				in[0].Keys[1] = true
			case game.HighScoresPage:
				in[0].FireLeft = true
			}
		}
		if g.InGame() && g.Page() == nil {
			g.Players.Cur().Lives, g.Players.Cur().Score = 1, 50000
			in[0].Right, in[0].FireLeft = f%300 < 280, f%50 < 5
		}
		if err := r.Frame(); err != nil {
			t.Fatal(err)
		}
		if !each(f, g) {
			return
		}
	}
	t.Fatalf("it goes on for ever: level %d, page %+v, bombs %d, x %d y %d", g.Level, g.Page(), g.BombsLeft, g.Jumpman.X, g.Jumpman.Y)
}

// Junior's own screens have modern sound: every note of theirs, in order, and no
// drone. The title's opening is held.
func TestPages(t *testing.T) {
	t.Parallel()
	var w watcher
	var heard []int
	notes := map[int]*[analogVoices]int{}
	held := 0
	last := 0
	playPages(t, func(f int, g *game.Game) bool {
		c := w.watch(g)
		if !isPage(g) {
			last = 0
			return !slices.Contains(heard, 17)
		}
		if !c.Covered || c.Drone {
			t.Fatalf("frame %d: covered %v, drone %v: %v", f, c.Covered, c.Drone, areas(g))
		}
		if len(c.Synth) > 0 && &c.Synth[0] == &opening[0] {
			held++
		}
		if w.tune != last && w.tune != 0 {
			heard = append(heard, w.tune)
		}
		if last = w.tune; last == 0 {
			return !slices.Contains(heard, 17)
		}
		if notes[last] == nil {
			notes[last] = new([analogVoices]int)
		}
		for i, p := range c.Parts {
			if p.Start {
				notes[last][i]++
			}
		}
		return true
	})
	if want := []int{titleTune, 25, 25, 13, 25, 25, 25, 17}; !slices.Equal(heard, want) {
		t.Errorf("the sounds are %v, want %v", heard, want)
	}
	if held < openingEnds-2 || held > openingEnds {
		t.Errorf("the opening is held for %d frames, want %d", held, openingEnds)
	}
	for _, n := range []int{titleTune, 13, 17} {
		for i := range pageTunes[n].Synth {
			got := notes[n][i]
			want := 0
			for _, x := range data.Sounds[n+i-1].Notes {
				if x.Kind == sound.Plain {
					want++
				}
			}
			if got != want {
				t.Errorf("part %d of tune %d has %d notes, want %d", i, n, got, want)
			}
		}
	}
}

// CONGRATULATIONS has its tune, with its chords, on the synth.
func TestEndingTune(t *testing.T) {
	t.Parallel()
	var in [2]input.Controller
	r, err := game.StartLevel(cartridge.Default(), psg.NewPSG(), &in, game.LevelPlay{Level: 12, Speed: 3, Lives: 4, Game: true})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Stop()
	var w watcher
	chords, frames := 0, 0
	for f := range 4000 {
		if f == 400 {
			r.Game.BombsLeft = 0
		}
		if err := r.Frame(); err != nil {
			t.Fatal(err)
		}
		c := w.watch(r.Game)
		if p := r.Game.Page(); p == nil || p.Kind != game.EndingPage {
			if frames > 0 {
				break
			}
			continue
		}
		frames++
		if !c.Covered || c.Drone {
			t.Fatalf("frame %d: covered %v, drone %v: %v", f, c.Covered, c.Drone, areas(r.Game))
		}
		if c.Chord != nil {
			chords++
		}
	}
	if want := len(pageTunes[15].Chords); frames < 500 || chords < want-1 || chords > want {
		t.Errorf("the ending has %d frames and %d chords, want %d", frames, chords, want)
	}
}

// The tunes' chords come in order, and end with them.
func TestPageChords(t *testing.T) {
	t.Parallel()
	for n, tune := range pageTunes {
		end, last := 0, -1
		for _, x := range data.Sounds[n-1].Notes {
			end += int(x.Length)
		}
		for i, c := range tune.Chords {
			if c.At <= last || (len(c.Notes) == 0) != (i == len(tune.Chords)-1) || c.At > end {
				t.Errorf("tune %d: chord %d is at %d, after one at %d, with notes %v", n, i, c.At, last, c.Notes)
			}
			last = c.At
		}
	}
}

// The title's opening builds up: each of its three notes is there from when it
// joins, about as strong as the others, and each step is louder.
func TestOpening(t *testing.T) {
	t.Parallel()
	freqs := []float64{440, 554.37, 659.26}
	joins := []int{4, 68, 132, openingEnds}
	b := newBand()
	left, right := heard(b, openingEnds, func(f int) cue {
		c := cue{Synth: opening, At: f}
		for i := range freqs {
			if f >= joins[i] {
				c.Parts[i] = part{freqs[i], f == joins[i]}
			}
		}
		return c
	})
	was := 0.0
	for step := range freqs {
		from, to := (joins[step]+4)*frameSamples, (joins[step+1]-2)*frameSamples
		l, r := left[from:to], right[from:to]
		for i, f := range freqs {
			// In stretches: its sawtooths, a little apart, cancel out over a longer one.
			const stretch = 12 * frameSamples
			most := 0.0
			for from := 0; from+stretch <= len(l); from += stretch {
				most = max(most, at(l[from:from+stretch], f), at(r[from:from+stretch], f))
			}
			if i <= step && most < 0.04 || i > step && most > 0.015 {
				t.Errorf("step %d: note %d is %.3f strong", step+1, i+1, most)
			}
		}
		loud := rms(l) + rms(r)
		if loud < was*1.2 {
			t.Errorf("step %d is %.3f loud, the one before %.3f", step+1, loud, was)
		}
		was = loud
	}
}
