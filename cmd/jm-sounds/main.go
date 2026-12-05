// Command jm-sounds plays JM's sounds (the Atari 800 Jumpman's, from its
// disk) as the Atari plays them and as the ColecoVision would, adapted
// to its sound chip and its BIOS's sound driver, and writes both to WAV
// files with a page to listen to them side by side:
//
//	go run ./cmd/jm-sounds -atr ../game-recomp/jumpman.atr -out /tmp/jm-sounds
//
// then open index.html in the output directory. With -go it writes the
// converted sounds as Go source, the data of package soundset's JM set:
//
//	go run ./cmd/jm-sounds -atr ../game-recomp/jumpman.atr -go internal/soundset/jm_data.go
package main

import (
	"encoding/binary"
	"flag"
	"fmt"
	"html/template"
	"log"
	"os"
	"path/filepath"
	"strings"

	"jumpman/internal/psg"
	"jumpman/internal/sound"
)

const rate = 44100

type row struct {
	jmSound
	Seconds  string
	Bytes    int
	Channels string
	Notes    string
	// The Coleco-style version, if the sound has one.
	Styled     bool
	StyleAbout string
	StyleBytes int
	StyleNotes string
}

func main() {
	atr := flag.String("atr", "", "JM's disk image, jumpman.atr (required)")
	out := flag.String("out", "", "the directory to write the WAV files and index.html to (required)")
	only := flag.String("only", "", "only the sounds whose names contain this")
	goOut := flag.String("go", "", "write every sound, converted, as Go source to this file (internal/soundset/jm_data.go)")
	flag.Parse()
	if *atr == "" || *out == "" && *goOut == "" {
		flag.Usage()
		os.Exit(2)
	}
	d, err := loadDisk(*atr)
	if err != nil {
		log.Fatal(err)
	}
	if *goOut != "" {
		songs := map[string][]sound.Song{}
		for _, s := range catalog {
			frames, err := timeline(d, s)
			if err != nil {
				log.Fatalf("%s: %v", s.Name, err)
			}
			songs[s.Name] = convert(s, frames).songs()
		}
		if err := writeGo(*goOut, d, songs); err != nil {
			log.Fatal(err)
		}
		if *out == "" {
			return
		}
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		log.Fatal(err)
	}
	var rows []row
	for _, s := range catalog {
		if !strings.Contains(s.Name, *only) {
			continue
		}
		frames, err := timeline(d, s)
		if err != nil {
			log.Fatalf("%s: %v", s.Name, err)
		}
		// A few silent frames after the end, for the sound to die away.
		frames = append(frames, make([]pokeyFrame, 6)...)
		writeWAV(filepath.Join(*out, s.Name+"-atari.wav"), newPokey().render(frames, rate))

		cs := convert(s, frames)
		songs := cs.songs()
		writes := drive(songs, len(frames))
		if err := check(cs, writes); err != nil {
			log.Fatalf("%s: %v", s.Name, err)
		}
		writeWAV(filepath.Join(*out, s.Name+"-coleco.wav"), psg.Render(writes, rate))

		rows = append(rows, row{
			jmSound:  s,
			Seconds:  fmt.Sprintf("%.1f", float64(len(frames)-6)/60),
			Bytes:    size(songs),
			Channels: channels(cs),
			Notes:    listing(songs),
		})
		if st, ok := styled[s.Name]; ok {
			songs, err := st.Songs(d)
			if err != nil {
				log.Fatalf("%s: %v", s.Name, err)
			}
			samples := psg.Render(drive(songs, len(frames)+120), rate)
			writeWAV(filepath.Join(*out, s.Name+"-style.wav"), trim(samples))
			r := &rows[len(rows)-1]
			r.Styled, r.StyleAbout, r.StyleBytes, r.StyleNotes = true, st.About, size(songs), listing(songs)
		}
		fmt.Printf("%-16s %5s s  %4d bytes  %s\n", s.Name, rows[len(rows)-1].Seconds, size(songs), channels(cs))
	}
	f, err := os.Create(filepath.Join(*out, "index.html"))
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := page.Execute(f, rows); err != nil {
		log.Fatal(err)
	}
}

// check plays what the driver sent the chip and compares the chip's
// registers, frame by frame, with what the conversion meant it to play.
func check(cs colecoSound, writes [][]byte) error {
	chip := psg.NewPSG()
	for i, w := range writes {
		for _, b := range w {
			chip.Out(b)
		}
		chip.EndFrame()
		var want [4]chState
		if i < len(cs.Frames) {
			want = cs.Frames[i]
		}
		r := chip.Registers()
		for ch := 1; ch <= 3; ch++ {
			if w := want[ch]; w.On && (r.Volume[ch-1] != w.Att || r.Period[ch-1] != w.Period) {
				return fmt.Errorf("frame %d: tone %d plays period %d at %d, not %d at %d", i, ch, r.Period[ch-1], r.Volume[ch-1], w.Period, w.Att)
			} else if !w.On && r.Volume[ch-1] != 15 {
				return fmt.Errorf("frame %d: tone %d isn't silent", i, ch)
			}
		}
		if w := want[0]; w.On && (r.Volume[3] != w.Att || uint16(r.Noise) != w.Period) {
			return fmt.Errorf("frame %d: noise %d at %d, not %d at %d", i, r.Noise, r.Volume[3], w.Period, w.Att)
		} else if !w.On && r.Volume[3] != 15 {
			return fmt.Errorf("frame %d: the noise isn't silent", i)
		}
	}
	return nil
}

func channels(cs colecoSound) string {
	var s []string
	for ch, name := range []string{"noise", "tone 1", "tone 2", "tone 3"} {
		if cs.Used[ch] {
			if ch == 3 && cs.Clock {
				name += " (the noise's rate)"
			}
			s = append(s, name)
		}
	}
	return strings.Join(s, ", ")
}

// listing is the songs as the cartridge's source would hold them.
func listing(songs []sound.Song) string {
	var b strings.Builder
	for i, s := range songs {
		fmt.Fprintf(&b, "; song %d, area %d\n", i+1, s.Area)
		for _, n := range s.Notes {
			var hex []string
			for _, x := range n.Bytes() {
				hex = append(hex, fmt.Sprintf("$%02X", x))
			}
			fmt.Fprintf(&b, "\tDB %s\n", strings.Join(hex, ","))
		}
	}
	return b.String()
}

// trim cuts the silence at the end, keeping a tenth of a second.
func trim(samples []int16) []int16 {
	end := len(samples)
	for end > 0 && samples[end-1] > -40 && samples[end-1] < 40 {
		end--
	}
	return samples[:min(len(samples), end+rate/10)]
}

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
<html><head><meta charset="utf-8"><title>JM's sounds on the ColecoVision</title>
<style>
body { font: 15px system-ui, sans-serif; margin: 2em; color: #222; }
table { border-collapse: collapse; }
td, th { padding: .4em .8em; border-bottom: 1px solid #ddd; text-align: left; vertical-align: top; }
th { background: #f4f4f4; }
.where { color: #666; font-size: 13px; }
audio { height: 32px; width: 230px; }
pre { font-size: 12px; margin: .3em 0; }
details summary { cursor: pointer; color: #666; font-size: 13px; }
h2 { margin-top: 1.5em; }
</style></head><body>
<h1>JM's sounds: Atari and ColecoVision</h1>
<p>Each sound as the Atari's POKEY plays it, and adapted to the ColecoVision's SN76489,
played through the BIOS's sound driver as a cartridge would play it.
A few have a third, <b>Coleco-style</b> version: rewritten as a ColecoVision programmer might
have written them with the BIOS's driver (notes that fade, slides, noise drums), not faithful.</p>
<table>
<tr><th>Sound</th><th>Atari (POKEY)</th><th>ColecoVision (SN76489)</th><th>Coleco-style</th><th>Length</th><th>Coleco channels</th></tr>
{{range .}}
<tr>
<td><b>{{.Title}}</b>{{if .Tune}} ♪{{end}}<div class="where">{{.Where}}</div>
<details><summary>notes ({{.Bytes}} bytes)</summary><pre>{{.Notes}}</pre></details></td>
<td><audio controls preload="none" src="{{.Name}}-atari.wav"></audio></td>
<td><audio controls preload="none" src="{{.Name}}-coleco.wav"></audio></td>
<td>{{if .Styled}}<audio controls preload="none" src="{{.Name}}-style.wav"></audio>
<div class="where">{{.StyleAbout}}</div>
<details><summary>notes ({{.StyleBytes}} bytes)</summary><pre>{{.StyleNotes}}</pre></details>{{end}}</td>
<td>{{.Seconds}} s</td>
<td class="where">{{.Channels}}</td>
</tr>
{{end}}
</table>
<script>
// One sound at a time.
document.addEventListener('play', e => {
  for (const a of document.querySelectorAll('audio')) if (a !== e.target) a.pause();
}, true);
</script>
</body></html>
`))
