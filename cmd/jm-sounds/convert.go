package main

import (
	"fmt"
	"math"
	"slices"

	"jumpman/internal/sound"
)

// The Coleco version of a sound: what each of the SN76489's channels
// plays in each frame, as the BIOS's sound driver numbers them (0 the
// noise, 1-3 the tones), turned into a song per channel used.
//
// Pure tones (AUDC $A0-$BF, $E0-$FF) become tones: POKEY's divides its
// 64 kHz by 2(AUDF+1), the SN76489's 3.58 MHz by 32 times its period, so
// the period is 3.5(AUDF+1), the same pitch to within half a period.
// POKEY's volume (0-15, in steps of the same size) becomes the chip's
// attenuation (2 dB steps) nearest the same loudness.
//
// The other distortions are noise: POKEY's sampled at the channel's rate,
// 64 kHz/(AUDF+1). The chip's noise can follow tone 3's rate, so where
// tone 3 is free it does, set to that rate and silent: the noise keeps
// POKEY's pitch. White noise for the 17-bit counter and the 5-bit
// counter's mixes, the chip's periodic noise for the 4-bit counter's
// buzz (3 steps louder, as it is high less often). Where tone 3 is
// taken, the nearest of the noise's three fixed rates.

// chState is what a channel plays in a frame.
type chState struct {
	On     bool
	Period uint16 // a tone's; for the noise, the control (bits 0-2)
	Att    uint8
}

// colecoSound is a sound for the chip: each channel's states, frame by
// frame (channel 0 the noise, 1-3 the tones).
type colecoSound struct {
	Frames [][4]chState
	Used   [4]bool
	Clock  bool // tone 3 runs silent, setting the noise's rate
}

func attenuation(vol uint8) uint8 {
	if vol == 0 {
		return 15
	}
	db := 20 * math.Log10(15/float64(vol))
	return uint8(min(15, math.Round(db/2)))
}

func pure(c uint8) bool { return c&0x20 != 0 && c&0x80 != 0 }

// convert makes the Coleco version of a JM sound's frames.
func convert(s jmSound, frames []pokeyFrame) colecoSound {
	var cs colecoSound
	// Tone channels go to the voices that play pure tones, in order;
	// the noise to any that play noise.
	toneOf := [4]int{}
	nextTone := 1
	noise := false
	for v := range 4 {
		if slices.Contains(s.Drop, v) {
			continue
		}
		hasTone, hasNoise := false, false
		for _, f := range frames {
			r := f[v]
			if r.C&0x0F == 0 || r.C&0x10 != 0 {
				continue
			}
			if pure(r.C) {
				hasTone = true
			} else {
				hasNoise = true
			}
		}
		if hasTone && nextTone <= 3 {
			toneOf[v] = nextTone
			cs.Used[nextTone] = true
			nextTone++
		}
		noise = noise || hasNoise
	}
	if noise {
		cs.Used[0] = true
		if !cs.Used[3] {
			cs.Clock = true
			cs.Used[3] = true
		}
	}

	for _, f := range frames {
		var st [4]chState
		for v, r := range f {
			if slices.Contains(s.Drop, v) {
				continue
			}
			vol := r.C & 0x0F
			if vol == 0 || r.C&0x10 != 0 {
				continue
			}
			if pure(r.C) {
				if toneOf[v] == 0 || r.F == 0 {
					continue // AUDF 0 is 32 kHz: silence
				}
				st[toneOf[v]] = chState{true, uint16(math.Round(3.5 * float64(int(r.F)+1))), attenuation(vol)}
				continue
			}
			ctrl := uint16(4) // white
			if r.C&0xE0 == 0xC0 {
				ctrl = 0 // the 4-bit counter alone: periodic
			}
			rate := 63921 / float64(int(r.F)+1) // POKEY's samples a second
			if cs.Clock {
				// The noise shifts once a period of tone 3; the
				// periodic noise repeats every 17 shifts, POKEY's
				// 4-bit counter every 15.
				n := 3579545 / 32 / rate
				if ctrl == 0 {
					n = n * 15 / 17
				}
				st[3] = chState{true, uint16(max(1, min(1023, math.Round(n)))), 15}
				ctrl |= 3
			} else {
				best := 0.0
				for k := range 3 {
					d := math.Abs(math.Log(rate / (3579545 / float64(int(512)<<k))))
					if k == 0 || d < best {
						best, ctrl = d, ctrl&4|uint16(k)
					}
				}
			}
			att := attenuation(vol)
			if ctrl&4 == 0 {
				// The periodic noise is high one shift in 17, POKEY's
				// buzz about half the time: 6.6 dB louder.
				att = uint8(max(0, int(att)-3))
			}
			st[0] = chState{true, ctrl, att}
		}
		cs.Frames = append(cs.Frames, st)
	}
	return cs
}

// songs writes each channel's frames as a song for the BIOS's driver:
// a note for each run of frames alike (at most 255 frames), rests (at
// most 31) for the silences, the trailing silence left out. Song i plays
// in area i.
func (cs colecoSound) songs() []sound.Song {
	var songs []sound.Song
	for ch := range 4 {
		if !cs.Used[ch] {
			continue
		}
		var notes []sound.Note
		last := len(cs.Frames)
		for last > 0 && !cs.Frames[last-1][ch].On {
			last--
		}
		for i := 0; i < last; {
			st := cs.Frames[i][ch]
			n := 1
			limit := 255
			if !st.On {
				limit = 31
			}
			for i+n < last && n < limit && cs.Frames[i+n][ch] == st {
				n++
			}
			if !st.On {
				notes = append(notes, sound.Note{Kind: sound.Rest, Channel: byte(ch), Length: byte(n)})
			} else {
				tone := st.Period
				if ch == 0 {
					tone = st.Period << 8
				}
				tone |= uint16(st.Att) << 12
				notes = append(notes, sound.Note{Kind: sound.Plain, Channel: byte(ch), Tone: tone, Length: byte(n)})
			}
			i += n
		}
		notes = append(notes, sound.Note{Kind: sound.End, Channel: byte(ch)})
		songs = append(songs, sound.Song{Area: len(songs), Notes: notes})
	}
	return songs
}

// chipWrites is what the driver sends the chip, frame by frame.
type chipWrites struct {
	frames [][]byte
	cur    []byte
}

func (w *chipWrites) Out(b byte) { w.cur = append(w.cur, b) }

// drive plays the songs together through the BIOS's driver, as a
// cartridge would (its frame: PLAY_SONGS, then SOUND_MAN), for n frames,
// and returns what it sends the chip each frame. The driver gets the
// notes as a cartridge holds them, written as bytes and read back.
func drive(songs []sound.Song, n int) [][]byte {
	songs = slices.Clone(songs)
	for i, s := range songs {
		var notes []sound.Note
		for _, note := range s.Notes {
			b := note.Bytes()
			got, size, ok := sound.DecodeNote(b)
			if !ok || size != len(b) {
				panic(fmt.Sprintf("note % X doesn't read back", b))
			}
			notes = append(notes, got)
		}
		songs[i].Notes = notes
	}
	w := &chipWrites{}
	d := sound.Driver{PSG: w}
	d.Init(len(songs), songs)
	for i := range songs {
		d.Play(i + 1)
	}
	w.cur = nil // Init's silencing
	for range n {
		d.Send()
		d.Tick()
		w.frames = append(w.frames, w.cur)
		w.cur = nil
	}
	return w.frames
}

// size is the bytes the songs take in a cartridge.
func size(songs []sound.Song) int {
	n := 0
	for _, s := range songs {
		for _, note := range s.Notes {
			n += len(note.Bytes())
		}
	}
	return n
}
