// Command sound-samples records the game's sounds as it plays scripted
// input, and a few sounds on their own, as WAV files with a page to
// compare them: choices about a cartridge's sound set, heard side by
// side.
//
//	go run ./cmd/sound-samples -out build/sound-samples
//
// then open index.html in the output directory.
package main

import (
	"encoding/binary"
	"flag"
	"fmt"
	"html/template"
	"log"
	"os"
	"path/filepath"

	"jumpman/internal/cartridge"
	"jumpman/internal/data"
	"jumpman/internal/game"
	"jumpman/internal/input"
	"jumpman/internal/psg"
	"jumpman/internal/session"
	"jumpman/internal/sound"
	"jumpman/internal/soundset"
)

const (
	rate     = 44100
	faithful = "internal/cartridge/cartridges/jm-levels-faithful.json"
	// appearWaits are the frame waits from PLAYER_APPEARS's start to
	// the first frame of play (as cmd/coleco-trace counts).
	appearWaits = 61
	// levelOneEnd takes level 1's last two bombs (tools/traces.txt of the
	// ROM).
	levelOneEnd = "0-33:right,34-79:up,80-114:left,115-161:up,162-230:right,231-279:up,280-376:right,377-700:left"
)

// A section is a question, with recordings to answer it by ear.
type section struct {
	Title, About string
	Samples      []sample
}

type sample struct {
	Label, File string
}

func main() {
	out := flag.String("out", "", "the directory to write the WAV files and index.html to (required)")
	flag.Parse()
	if *out == "" {
		flag.Usage()
		os.Exit(2)
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		log.Fatal(err)
	}
	jmMoments := *soundset.JM
	jmMoments.JMMoments = true
	write := func(file string, frames [][]byte) sample {
		writeWAV(filepath.Join(*out, file), psg.Render(frames, rate))
		return sample{File: file}
	}
	label := func(s sample, l string) sample { s.Label = l; return s }

	// The level's end, both ways, from a second before the last bomb.
	levelEnd := func(set *soundset.Set) [][]byte {
		r := play(set, levelOneEnd, 2, 1300)
		return window(r.frames, r.lastBomb-60, r.lastBomb+520)
	}
	// Walking on level 1 from the first frame of play: flat, a slope
	// down (from about 1 s), flat again (from 2.5 s). Level 1 is the
	// same both ways.
	walk := func(set *soundset.Set, dir string) [][]byte {
		r := play(set, "0-300:"+dir, 0, 200)
		return window(r.frames, r.play, r.play+200)
	}
	// The level's start, from its first frame, walking off at once.
	start := func(set *soundset.Set) [][]byte {
		r := play(set, "0-200:right", 0, 120)
		return r.frames
	}

	sections := []section{
		{
			Title: "When the level-end tune starts",
			About: "Level 1's last bomb, about a second in, taken in a fall (the whistle is JMJ's: JM's set falls back to it until JM's own is made). JM's level-end tunes open with half a second of silence. At JMJ's moment the bomb's sound plays out, the tune starts half a second after the bomb, and it's heard a second after. At JM's moment the tune starts as the bomb is taken, cutting off its sound and the whistle, and it's heard half a second after. Then the life bonus. The tune is picked at random, so it may differ between the recordings.",
			Samples: []sample{
				label(write("level-end-jm-sounds-jmj-moment.wav", levelEnd(soundset.JM)), "JM's sounds, at JMJ's moment"),
				label(write("level-end-jm-sounds-jm-moment.wav", levelEnd(&jmMoments)), "JM's sounds, at JM's moment"),
				label(write("level-end-jmj.wav", levelEnd(soundset.JMJ)), "JMJ's sounds, as JMJ plays them (for reference)"),
			},
		},
		{
			Title: "Which steps click",
			About: "Walking left on level 1 from the first frame of play (the level-start tune ends under the first steps): flat ground, a slope down from about 1 s to 2.5 s, flat again. Both click every other step: JMJ on the odd ones, JM on the even ones (JM's climbing clicks on the odd ones, as JMJ's). On flat ground the clicks come at the same rate, a step apart. On the slope the player's steps along and down make the even steps rarer: JMJ's rule clicks as often as on the flat, JM's half as often.",
			Samples: []sample{
				label(write("walk-jmj-moment.wav", walk(soundset.JM, "left")), "JM's sounds, odd steps (JMJ's moment)"),
				label(write("walk-jm-moment.wav", walk(&jmMoments, "left")), "JM's sounds, even steps (JM's moment)"),
			},
		},
		{
			Title: "The level-start tune in play",
			About: "Level 1 from its first frame: the tune as the player walks in and appears, then walking right as play starts (about 5.3 seconds in). JM's tune lasts 6 seconds, so it goes on under the first steps; JMJ's is over by then.",
			Samples: []sample{
				label(write("start-jm.wav", start(soundset.JM)), "JM's sounds"),
				label(write("start-jmj.wav", start(soundset.JMJ)), "JMJ's sounds"),
			},
		},
		{
			Title: "Falls back to JMJ: the menu's key click",
			About: "Four keys, 15 frames apart, as the menu clicks. JM has no key click: its menu's sounds play as text appears. Its two are here as candidates.",
			Samples: []sample{
				label(write("click-jmj.wav", repeat(data.Sounds[25-1:25], 4, 15)), "JMJ's key click (the fallback)"),
				label(write("click-jm-menu.wav", repeat(soundset.JMSound("menu"), 4, 15)), "JM's menu sound"),
				label(write("click-jm-variant.wav", repeat(soundset.JMSound("variant"), 4, 15)), "JM's variant sound"),
			},
		},
		{
			Title: "Falls back to JMJ: the life bonus",
			About: "After the level-end tune, a sound for each life left, 30 frames apart (here 4). JM has no life bonus; the closest is the sound of each line of a variant's completion bonus.",
			Samples: []sample{
				label(write("life-bonus-jmj.wav", repeat(data.Sounds[27-1:27], 4, 30)), "JMJ's life bonus (the fallback)"),
				label(write("life-bonus-jm-bonus-line.wav", repeat(soundset.JMSound("bonus-line"), 4, 30)), "JM's bonus line"),
			},
		},
	}
	f, err := os.Create(filepath.Join(*out, "index.html"))
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := page.Execute(f, sections); err != nil {
		log.Fatal(err)
	}
	fmt.Println("wrote", filepath.Join(*out, "index.html"))
}

// A recording is what the sound chip was sent in each frame of a play
// from the level's start, and where things happened in it.
type recording struct {
	frames   [][]byte
	play     int // the first frame of play
	lastBomb int // the frame the last bomb was taken in, or -1
}

// play plays level 1 of the faithful cartridge, with sound set set, as a
// game, with the script's input from the first frame of play, for that
// many frames of play. If bombsLeft isn't 0, taking that many ends the
// level.
func play(set *soundset.Set, script string, bombsLeft, frames int) recording {
	cart, err := cartridge.Load(faithful)
	if err != nil {
		log.Fatal(err)
	}
	cart.SoundSet = set
	s, err := session.Parse(script)
	if err != nil {
		log.Fatal(err)
	}
	var in [2]input.Controller
	chip := &chipLog{}
	r, err := game.StartLevel(cart, chip, &in, game.LevelPlay{Level: 1, Speed: 3, Lives: 4, Game: true})
	if err != nil {
		log.Fatal(err)
	}
	defer r.Stop()
	rec := recording{play: -1, lastBomb: -1}
	r.At = func(c game.Checkpoint) {
		if c == game.PlayerAppears && rec.play < 0 {
			rec.play = len(rec.frames) + appearWaits
			if bombsLeft != 0 {
				r.Game.BombsLeft = byte(bombsLeft)
			}
		}
	}
	r.AfterWait = func() {
		rec.frames = append(rec.frames, chip.sent)
		chip.sent = nil
		if rec.play >= 0 && len(rec.frames) >= rec.play {
			in[0] = s.At(len(rec.frames) - rec.play)
		}
		if rec.lastBomb < 0 && rec.play >= 0 && r.Game.BombsLeft == 0 {
			rec.lastBomb = len(rec.frames)
		}
	}
	for rec.play < 0 || len(rec.frames) < rec.play+frames {
		if err := r.Frame(); err != nil {
			log.Fatal(err)
		}
	}
	if bombsLeft != 0 && rec.lastBomb < 0 {
		log.Fatal("the script didn't take the last bomb")
	}
	return rec
}

// window is frames from to to, the chip's state at from set up: what was
// sent before it is sent in its first frame, with the volumes, so that
// the sounds then playing go on.
func window(frames [][]byte, from, to int) [][]byte {
	from, to = max(from, 0), min(to, len(frames))
	var before []byte
	for _, f := range frames[:from] {
		before = append(before, f...)
	}
	w := [][]byte{append(before, frames[from]...)}
	return append(w, frames[from+1:to]...)
}

// repeat plays songs (together, each in its own area) n times, every
// frames frames, through the BIOS's driver, and returns what it sends
// the chip each frame, with a second after.
func repeat(songs []sound.Song, n, every int) [][]byte {
	table := make([]sound.Song, len(songs))
	for i, s := range songs {
		s.Area = i
		table[i] = s
	}
	chip := &chipLog{}
	d := sound.Driver{PSG: chip}
	d.Init(len(table), table)
	var frames [][]byte
	for f := range n*every + 60 {
		if f%every == 0 && f < n*every {
			for i := range table {
				d.Play(i + 1)
			}
		}
		d.Send()
		d.Tick()
		frames = append(frames, chip.sent)
		chip.sent = nil
	}
	return frames
}

// chipLog is a sound chip that keeps what it's sent.
type chipLog struct{ sent []byte }

func (c *chipLog) Out(b byte) { c.sent = append(c.sent, b) }

func writeWAV(path string, samples []int16) {
	b := make([]byte, 44+2*len(samples))
	copy(b, "RIFF")
	binary.LittleEndian.PutUint32(b[4:], uint32(36+2*len(samples)))
	copy(b[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(b[16:], 16)
	binary.LittleEndian.PutUint16(b[20:], 1) // PCM
	binary.LittleEndian.PutUint16(b[22:], 1) // mono
	binary.LittleEndian.PutUint32(b[24:], rate)
	binary.LittleEndian.PutUint32(b[28:], rate*2)
	binary.LittleEndian.PutUint16(b[32:], 2)
	binary.LittleEndian.PutUint16(b[34:], 16)
	copy(b[36:], "data")
	binary.LittleEndian.PutUint32(b[40:], uint32(2*len(samples)))
	for i, s := range samples {
		binary.LittleEndian.PutUint16(b[44+2*i:], uint16(s))
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		log.Fatal(err)
	}
}

var page = template.Must(template.New("page").Parse(`<!DOCTYPE html>
<html><head><meta charset="utf-8"><title>Sound samples</title>
<style>
body { font-family: sans-serif; max-width: 52em; margin: 2em auto; padding: 0 1em; }
h2 { margin-top: 2em; }
.row { display: flex; align-items: center; gap: 1em; margin: .5em 0; }
.row span { width: 22em; }
</style></head><body>
<h1>Sound samples</h1>
<p>The faithful cartridge (level 1) played by the Go game, and sounds on their own, as the ColecoVision's chip plays them.</p>
{{range .}}
<h2>{{.Title}}</h2>
<p>{{.About}}</p>
{{range .Samples}}<div class="row"><span>{{.Label}}</span><audio controls preload="none" src="{{.File}}"></audio></div>
{{end}}{{end}}
<script>
// One sound at a time.
document.addEventListener('play', e => {
  for (const a of document.querySelectorAll('audio')) if (a !== e.target) a.pause();
}, true);
</script>
</body></html>
`))
