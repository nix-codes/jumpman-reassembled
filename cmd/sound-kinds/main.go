// Command sound-kinds records Jumpman Junior with the original's sound and
// with each kind of modern one (package modernsound), from the same play, as
// WAV files with a page to compare them by ear. They're made equally loud.
//
//	go run ./cmd/sound-kinds -out build/sound-kinds
//
// then open index.html in the output directory.
package main

import (
	"encoding/binary"
	"flag"
	"fmt"
	"html/template"
	"log"
	"math"
	"os"
	"path/filepath"
	"sync"

	"jumpman/internal/game"
	"jumpman/internal/input"
	"jumpman/internal/modernsound"
	"jumpman/internal/psg"
	"jumpman/internal/session"
	"jumpman/internal/sound"
)

const frameBytes = modernsound.Rate / 60 * 4

// A scene is some of a level's play.
type scene struct {
	File, Title, About string
	Level              byte
	Script             string
	From, To           int // the frames heard
	Do                 func(f int, g *game.Game)
	EndTune            int // the level-end tune it's to have, or 0
}

// The input of internal/modernsound/testdata/level1.txt: two bombs, a jump,
// a shot and a fall.
const levelOne = "330-425:up\n426-446:left\n447-500:right\n495-498:fire\n501-560:right\n561-640:left\n600-603:fire"

func scenes() []scene {
	at := func(from int, x, y byte) func(int, *game.Game) {
		return func(f int, g *game.Game) {
			if f == from {
				g.Jumpman.X, g.Jumpman.Y = x, y
			}
		}
	}
	all := []scene{
		{File: "1-walk-in", Title: "The level starts", About: "The tune as he walks in, and him appearing.", Level: 1, To: 330},
		{File: "2-level-1", Title: "Playing level 1", About: "Climbing, two bombs, a jump, a shot, a fall and the death tune.", Level: 1, Script: levelOne, From: 250, To: 1150},
	}
	for i, tune := range []int{1, 3, 5, 7} {
		all = append(all, scene{File: fmt.Sprintf("%d-level-end-%d", 3+i, i+1), Title: fmt.Sprintf("The level ends, tune %d of 4", i+1), Level: 1, EndTune: tune})
	}
	return append(all,
		scene{File: "7-hellstones", Title: "Level 4's hellstones", Level: 4, From: 300, To: 660},
		scene{File: "8-teleport", Title: "Level 10's teleport", Level: 10, From: 350, To: 460, Do: at(380, 0x18, 0x04)},
		scene{File: "9-chaser", Title: "Level 11's chaser", Level: 11, From: 310, To: 640, Do: at(320, 0x18, 0x04)},
		scene{File: "10-wind", Title: "Level 12's wind", Level: 12, From: 300, To: 800},
	)
}

type silence struct{}

func (silence) Read(b []byte) (int, error) { clear(b); return len(b), nil }

// ends has the level end on frame f, with a tune picked at random.
func ends(at int) func(int, *game.Game) {
	return func(f int, g *game.Game) {
		if f == at {
			g.BombsLeft = 0
		}
	}
}

// songOn reports whether song n is playing.
func songOn(g *game.Game, n int) bool {
	ram, _ := g.Sound.RAM(sound.Layout{Songs: make([]uint16, len(g.Sounds))})
	for i := 0; i+sound.AreaSize <= len(ram); i += sound.AreaSize {
		if ram[i] != 0xFF && int(ram[i]&0x3F) == n {
			return true
		}
	}
	return false
}

// play plays a scene, calling each after every frame until it says to stop.
func play(s scene, each func(f int, g *game.Game, chip *psg.PSG) bool) {
	script, err := session.Parse(s.Script)
	if err != nil {
		log.Fatal(err)
	}
	var in [2]input.Controller
	chip := psg.NewPSG()
	r, err := game.StartLevel(nil, chip, &in, game.LevelPlay{Level: s.Level, Speed: 3, Lives: 4, Game: s.EndTune != 0})
	if err != nil {
		log.Fatal(err)
	}
	defer r.Stop()
	for f := range s.To {
		in[0] = script.At(f)
		if s.Do != nil {
			s.Do(f, r.Game)
		}
		if err := r.Frame(); err != nil {
			log.Fatal(err)
		}
		chip.EndFrame()
		if !each(f, r.Game, chip) {
			return
		}
	}
}

// record plays a scene and gives its sound: the original's, then each
// kind's.
func record(s scene) [][]byte {
	var kinds []*modernsound.Sound
	for _, k := range allKinds() {
		m := modernsound.New(silence{})
		m.Choose(k)
		kinds = append(kinds, m)
	}
	sounds := make([][]byte, 1+len(kinds))
	play(s, func(f int, g *game.Game, chip *psg.PSG) bool {
		buf := make([]byte, frameBytes)
		psg.Stream{PSG: chip, Rate: modernsound.Rate}.Read(buf)
		sounds[0] = append(sounds[0], buf...)
		for i, k := range kinds {
			k.Update(g, true)
			buf := make([]byte, frameBytes)
			k.Read(buf)
			sounds[1+i] = append(sounds[1+i], buf...)
		}
		return true
	})
	for i := range sounds {
		sounds[i] = sounds[i][s.From*frameBytes:]
	}
	return sounds
}

func allKinds() []modernsound.Kind {
	ks := []modernsound.Kind{modernsound.Ensemble}
	for k := ks[0].Next(); k != ks[0]; k = k.Next() {
		ks = append(ks, k)
	}
	return ks
}

// endTune is record for a level-end tune: the level is ended on one frame
// after another until the game picks it.
func endTune(s scene) [][]byte {
	for at := 330; at < 430; at++ {
		s.Do, s.To = ends(at), at+200
		started := -1
		play(s, func(f int, g *game.Game, _ *psg.PSG) bool {
			for _, n := range []int{1, 3, 5, 7} {
				if songOn(g, n) {
					if n == s.EndTune {
						started = f
					}
					return false
				}
			}
			return true
		})
		if started >= 0 {
			s.From, s.To = started, started+400
			return record(s)
		}
	}
	log.Fatalf("the game doesn't pick tune %d", s.EndTune)
	return nil
}

// level makes sounds equally loud, as loud as they go without clipping.
func level(sounds [][]byte) {
	gains, top := make([]float64, len(sounds)), 0.0
	for i, b := range sounds {
		sum, peak := 0.0, 0.0
		for j := 0; j < len(b); j += 2 {
			v := float64(int16(binary.LittleEndian.Uint16(b[j:]))) / 32768
			sum, peak = sum+v*v, max(peak, math.Abs(v))
		}
		gains[i] = 1 / math.Sqrt(max(sum/float64(len(b)/2), 1e-12))
		top = max(top, peak*gains[i])
	}
	for i, b := range sounds {
		for j := 0; j < len(b); j += 2 {
			v := float64(int16(binary.LittleEndian.Uint16(b[j:]))) * gains[i] / top * 0.95
			binary.LittleEndian.PutUint16(b[j:], uint16(int16(v)))
		}
	}
}

func wav(sound []byte) []byte {
	le := binary.LittleEndian
	b := append([]byte("RIFF"), le.AppendUint32(nil, uint32(36+len(sound)))...)
	b = append(b, "WAVEfmt \x10\x00\x00\x00\x01\x00\x02\x00"...)
	b = le.AppendUint32(b, modernsound.Rate)
	b = le.AppendUint32(b, modernsound.Rate*4)
	b = append(b, "\x04\x00\x10\x00data"...)
	return append(le.AppendUint32(b, uint32(len(sound))), sound...)
}

type section struct {
	Title, About string
	Samples      []sample
}

type sample struct{ Label, File string }

func main() {
	out := flag.String("out", "build/sound-kinds", "the directory to write the WAV files and index.html to")
	flag.Parse()
	if err := os.MkdirAll(*out, 0o755); err != nil {
		log.Fatal(err)
	}
	names := []string{"original"}
	for _, k := range allKinds() {
		names = append(names, k.String())
	}
	all := scenes()
	sections := make([]section, len(all))
	var wg sync.WaitGroup
	for i, s := range all {
		wg.Go(func() {
			var sounds [][]byte
			if s.EndTune != 0 {
				sounds = endTune(s)
			} else {
				sounds = record(s)
			}
			level(sounds)
			sec := section{Title: s.Title, About: s.About}
			for i, b := range sounds {
				file := s.File + "-" + names[i] + ".wav"
				if err := os.WriteFile(filepath.Join(*out, file), wav(b), 0o644); err != nil {
					log.Fatal(err)
				}
				sec.Samples = append(sec.Samples, sample{names[i], file})
			}
			sections[i] = sec
		})
	}
	wg.Wait()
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

var page = template.Must(template.New("page").Parse(`<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><title>Jumpman Junior's sounds</title>
<style>
body { font: 16px/1.5 sans-serif; max-width: 46em; margin: 2em auto; padding: 0 1em; color: #222; background: #fff; }
h2 { margin: 1.6em 0 0; font-size: 1.15em; }
p { margin: .2em 0 .6em; }
.row { display: flex; align-items: center; gap: 1em; margin: .3em 0; }
.row span { width: 6em; }
audio { flex: 1; height: 36px; }
</style></head><body>
<h1>Jumpman Junior's sounds</h1>
<p><b>original</b>: the ColecoVision's. <b>ensemble</b>: the modern sound so far. <b>sid</b>: one hard sawtooth a voice, dry, as a Commodore 64's. <b>saws</b>: three sawtooths a voice, wide. <b>sync</b>: sawtooths torn by hard sync. The last three play only the original's notes. All are equally loud.</p>
{{range .}}<h2>{{.Title}}</h2>
{{if .About}}<p>{{.About}}</p>{{end}}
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
