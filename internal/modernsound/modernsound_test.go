package modernsound

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"

	"jumpman/internal/cartridge"
	"jumpman/internal/data"
	"jumpman/internal/game"
	"jumpman/internal/input"
	"jumpman/internal/psg"
	"jumpman/internal/session"
	"jumpman/internal/sound"
)

// run plays a level with testdata/level1.txt's input, calling each after
// every frame.
func run(t *testing.T, level byte, frames int, chip *psg.PSG, each func(f int, g *game.Game)) {
	t.Helper()
	runOn(t, nil, level, frames, chip, each)
}

// runOn is run on a level of cart (the original if nil).
func runOn(t *testing.T, cart *cartridge.Cartridge, level byte, frames int, chip *psg.PSG, each func(f int, g *game.Game)) {
	t.Helper()
	s, err := session.Load("testdata/level1.txt")
	if err != nil {
		t.Fatal(err)
	}
	var in [2]input.Controller
	r, err := game.StartLevel(cart, chip, &in, game.LevelPlay{Level: level, Speed: 3, Lives: 4})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Stop()
	for f := range frames {
		in[0] = s.At(f)
		if err := r.Frame(); err != nil {
			t.Fatal(err)
		}
		chip.EndFrame()
		each(f, r.Game)
	}
}

// Every sound of the original's is heard, once each time.
func TestHits(t *testing.T) {
	t.Parallel()
	var w watcher
	hits := map[int]int{}
	run(t, 1, 1100, psg.NewPSG(), func(f int, g *game.Game) {
		c := w.watch(g)
		if !c.Covered {
			t.Fatalf("frame %d of level 1 has no modern sound", f)
		}
		for _, h := range c.Hits {
			hits[h.Kind]++
			if math.Abs(h.Pan) > 1 {
				t.Errorf("frame %d: sound %d is at %v", f, h.Kind, h.Pan)
			}
		}
	})
	want := map[int]int{songClimb: 16, songBomb: 3, songJump: 1, landing: 1, songBullet: 1, songFall: 1, songDeath: 1, songAppear: 2}
	for kind, n := range want {
		if hits[kind] != n {
			t.Errorf("sound %d was heard %d times, want %d", kind, hits[kind], n)
		}
	}
	if hits[songWalk] < 15 || hits[songBounce] == 0 {
		t.Errorf("%d steps and %d bounces", hits[songWalk], hits[songBounce])
	}
}

// A tune's parts are the original's, note for note, on the same frames, and
// the chords come with them.
func TestTuneNotes(t *testing.T) {
	t.Parallel()
	t.Run("level start", func(t *testing.T) { testTuneNotes(t, 11, 250) })
	t.Run("death", func(t *testing.T) { testTuneNotes(t, songDeath, 1100) })
}

func testTuneNotes(t *testing.T, tune, frames int) {
	type note struct {
		at   int
		freq float64
	}
	var want, got [2][]note
	for i := range want {
		at := 0
		for _, n := range data.Sounds[tune+i-1].Notes {
			if n.Kind == sound.Plain {
				want[i] = append(want[i], note{at, frequency(n.Tone)})
			}
			at += int(n.Length)
		}
	}
	var w watcher
	chords := map[int]int{} // when each came
	run(t, 1, frames, psg.NewPSG(), func(f int, g *game.Game) {
		c := w.watch(g)
		if w.tune != tune {
			return
		}
		for i, p := range c.Parts {
			if p.Start {
				got[i] = append(got[i], note{f, p.Freq})
			}
		}
		if c.Chord != nil {
			chords[c.Chord.At] = f
		}
	})
	if len(got[0]) < 2 {
		t.Fatal("the tune isn't heard")
	}
	// The tune starts between frames, or before the first: the second note
	// tells when, and the first is seen up to two frames later.
	start, first := got[0][1].at-want[0][1].at, got[0][0].at
	if first < start || first > start+2 {
		t.Errorf("the tune is first heard on frame %d, but starts on %d", first, start)
	}
	for i := range want {
		if len(got[i]) != len(want[i]) {
			t.Fatalf("part %d has %d notes, want %d", i, len(got[i]), len(want[i]))
		}
		for j, n := range want[i] {
			n.at += start
			if g := got[i][j]; g.freq != n.freq || g.at != max(n.at, first) {
				t.Errorf("part %d's note %d is %v, want %v", i, j, g, n)
			}
		}
	}
	for _, c := range tunes[tune].Chords {
		if at, ok := chords[c.At]; len(c.Notes) > 0 && (!ok || at != max(c.At+start, first)) {
			t.Errorf("the chord at %d came on frame %d, want %d", c.At, at, c.At+start)
		}
	}
}

// Every tune's chords come in order, and start and end with it.
func TestChords(t *testing.T) {
	t.Parallel()
	for n, tune := range tunes {
		if tune.Synth != nil {
			continue // it has none
		}
		length := 0
		for part := range 2 {
			at := 0
			for _, note := range data.Sounds[n+part-1].Notes {
				at += int(note.Length)
			}
			length = max(length, at)
		}
		last := -1
		for _, c := range tune.Chords {
			if c.At <= last {
				t.Errorf("tune %d: a chord at %d after one at %d", n, c.At, last)
			}
			last = c.At
			if len(c.Notes) > 0 && c.At >= length {
				t.Errorf("tune %d: a chord at %d, after its end at %d", n, c.At, length)
			}
		}
		if tune.Chords[0].At != 0 {
			t.Errorf("tune %d starts without a chord", n)
		}
	}
}

// listen is the original's sound and what Sound makes of it.
func listen(t *testing.T, level byte, frames int, on func(f int) bool) (original, heard []byte) {
	t.Helper()
	return listenOn(t, nil, level, frames, on)
}

// listenOn is listen on a level of cart (the original if nil).
func listenOn(t *testing.T, cart *cartridge.Cartridge, level byte, frames int, on func(f int) bool) (original, heard []byte) {
	t.Helper()
	chip, alone := psg.NewPSG(), psg.NewPSG()
	s := New(psg.Stream{PSG: chip, Rate: Rate})
	runOn(t, cart, level, frames, chip, func(f int, g *game.Game) {
		s.Update(g, on(f))
		buf := make([]byte, frameSamples*4)
		s.Read(buf)
		heard = append(heard, buf...)
	})
	runOn(t, cart, level, frames, alone, func(int, *game.Game) {
		buf := make([]byte, frameSamples*4)
		psg.Stream{PSG: alone, Rate: Rate}.Read(buf)
		original = append(original, buf...)
	})
	return original, heard
}

func always(int) bool { return true }
func never(int) bool  { return false }

// Switched off, on every level, or in another cartridge, it's the original's,
// byte for byte.
func TestOriginal(t *testing.T) {
	t.Parallel()
	for level := byte(1); level <= 12; level++ {
		if want, got := listen(t, level, 700, never); !bytes.Equal(got, want) {
			t.Errorf("switched off, level %d doesn't sound as the original", level)
		}
	}
	plain, err := cartridge.Load("../cartridge/testdata/jm-levels-tiles.json") // has no modern look
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range append(cartridge.Included(), plain) {
		if c.ModernJunior() || c.Modern == cartridge.ModernJumpman { // which have modern sound on all their levels
			continue
		}
		if want, got := listenOn(t, c, 1, 700, always); !bytes.Equal(got, want) {
			t.Errorf("%s doesn't sound as it does without modern sound", c.Title)
		}
	}
}

// Switched off in the middle, the original's is back within a moment.
func TestSwitchOff(t *testing.T) {
	t.Parallel()
	want, got := listen(t, 1, 300, func(f int) bool { return f < 100 })
	from := 130 * frameSamples * 4
	if bytes.Equal(got[:from], want[:from]) {
		t.Error("switched on, it sounds as the original")
	}
	if !bytes.Equal(got[from:], want[from:]) {
		t.Error("switched off, it doesn't sound as the original")
	}
}

// It's neither too quiet nor distorted.
func TestLevels(t *testing.T) {
	t.Parallel()
	for _, level := range []byte{1, 4, 10, 11, 12} {
		testLevels(t, level)
	}
}

func testLevels(t *testing.T, level byte) {
	_, heard := listen(t, level, 1100, always)
	peak, sum := 0.0, 0.0
	for i := 0; i < len(heard); i += 2 {
		v := float64(int16(binary.LittleEndian.Uint16(heard[i:]))) / 32768
		peak = max(peak, math.Abs(v))
		sum += v * v
	}
	if peak < 0.3 || peak > 0.98 {
		t.Errorf("level %d: the loudest sample is %.2f", level, peak)
	}
	if rms := math.Sqrt(sum / float64(len(heard)/2)); rms < 0.03 || rms > 0.25 {
		t.Errorf("level %d: it's %.3f loud on average", level, rms)
	}
}

// Frames nobody hears are dropped, but not what starts in them.
func TestSkips(t *testing.T) {
	t.Parallel()
	s := New(psg.Stream{PSG: psg.NewPSG(), Rate: Rate})
	hits := 0
	var w watcher
	run(t, 1, 450, psg.NewPSG(), func(_ int, g *game.Game) {
		hits += len(w.watch(g).Hits)
		s.Update(g, true)
	})
	if len(s.frames) != maxFrames {
		t.Errorf("%d frames are waiting, want %d", len(s.frames), maxFrames)
	}
	kept := 0
	for _, c := range s.frames {
		kept += len(c.Hits)
	}
	if kept != hits || hits == 0 {
		t.Errorf("%d sounds are waiting, want %d", kept, hits)
	}
}
