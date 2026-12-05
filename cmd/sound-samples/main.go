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
	"jumpman/internal/game"
	"jumpman/internal/input"
	"jumpman/internal/psg"
	"jumpman/internal/session"
	"jumpman/internal/soundset"
)

const (
	rate     = 44100
	faithful = "internal/cartridge/cartridges/jm-levels-faithful.json"
	// appearWaits are the frame waits from PLAYER_APPEARS's start to
	// the first frame of play (as cmd/coleco-trace counts).
	appearWaits = 61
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
	write := func(file string, frames [][]byte) sample {
		writeWAV(filepath.Join(*out, file), psg.Render(frames, rate))
		return sample{File: file}
	}
	label := func(s sample, l string) sample { s.Label = l; return s }

	// The level's start, from its first frame, walking off at once.
	start := func(set *soundset.Set) [][]byte {
		r := play(set, "0-120:right", 0, 120)
		return r.frames
	}

	// A fall: level 1, walking left off the girder's end, to the
	// bottom and the death tune.
	fall := func(set *soundset.Set) [][]byte {
		r := play(set, "0-300:left", 0, 520)
		if r.fall < 0 {
			log.Fatal("the player didn't fall")
		}
		return window(r.frames, r.fall-30, r.fall+240)
	}
	// Level 3, standing still for 20 seconds as the bombs fall.
	bombs := func(set *soundset.Set) [][]byte {
		r := playLevel(3, set, "0-1200:none", 0, 1200)
		return window(r.frames, r.play, len(r.frames))
	}

	sections := []section{
		{
			Title: "The level-start tune in play",
			About: "Level 1 from its first frame: the tune as the player walks in, the player appearing, then walking right as play starts. JM's tune lasts 6 seconds: the player appears once it's over, with JM's tone, made by code: AUDF counting from 1 to 255, the pitch dropping, for about 0.7 s (JM's delay loop, estimated). JMJ's tune is short, and the player appears as JMJ has it.",
			Samples: []sample{
				label(write("start-jm.wav", start(soundset.JM)), "JM's sounds"),
				label(write("start-jmj.wav", start(soundset.JMJ)), "JMJ's sounds"),
			},
		},
		{
			Title: "A fall",
			About: "Level 1: walking left off the girder's end, half a second before the fall to the death tune. JM's, made by code: its fall sound as the fall starts, then a quiet whistle at the player's height (JM's AUDF4 = Y), lower as they fall, through the bounces, until the bottom. JMJ's: its whistle, which also follows the player's height, but only while dropping.",
			Samples: []sample{
				label(write("fall-jm.wav", fall(soundset.JM)), "JM's sounds"),
				label(write("fall-jmj.wav", fall(soundset.JMJ)), "JMJ's sounds"),
			},
		},
		{
			Title: "Level 3's falling bombs",
			About: "Level 3, standing still for 20 seconds from the start of play. Each falling bomb whistles, made by code: a quiet tone at the height of the last bomb moved (JM's AUDF3 = Y), until no bomb is falling or exploding; then the explosion. The bombs hazard's whistle was 16 notes, one for each 13 lines; it's now one sound whose tone the hazard sets, so it slides as JM's does. JM's set plays it on tone 2, where the step clicks can't cut it off; with JMJ's sounds it's the hazard's own, on tone 3.",
			Samples: []sample{
				label(write("bombs-jm.wav", bombs(soundset.JM)), "JM's sounds"),
				label(write("bombs-jmj.wav", bombs(soundset.JMJ)), "JMJ's sounds"),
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
	fall     int // the frame the player started to fall in, or -1
}

// play plays level 1 of the faithful cartridge: playLevel's level 1.
func play(set *soundset.Set, script string, bombsLeft, frames int) recording {
	return playLevel(1, set, script, bombsLeft, frames)
}

// playLevel plays a level of the faithful cartridge, with sound set
// set, as a game, with the script's input from the first frame of play,
// for that many frames of play. If bombsLeft isn't 0, taking that many
// ends the level. (A play to its end: tools/traces.txt of the ROM has
// level 1's,
// "0-33:right,34-79:up,80-114:left,115-161:up,162-230:right,231-279:up,280-376:right,377-700:left"
// with 2 bombs left.)
func playLevel(level byte, set *soundset.Set, script string, bombsLeft, frames int) recording {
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
	r, err := game.StartLevel(cart, chip, &in, game.LevelPlay{Level: level, Speed: 3, Lives: 4, Game: true})
	if err != nil {
		log.Fatal(err)
	}
	defer r.Stop()
	rec := recording{play: -1, lastBomb: -1, fall: -1}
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
		if rec.fall < 0 && r.Game.Jumpman.Fall.Falling {
			rec.fall = len(rec.frames)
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
