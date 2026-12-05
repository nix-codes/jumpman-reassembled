package main

import (
	"fmt"

	"jumpman/internal/sound"
)

// Coleco-style versions: a few sounds rewritten as a ColecoVision
// programmer might have written them with the BIOS's driver, rather than
// copied from POKEY: notes that fade (the driver's volume sweeps), slides
// (its frequency sweeps), noise in short fading bursts, a third part.
// They're for comparing by ear, not faithful.
var styled = map[string]struct {
	About string
	Songs func(d disk) ([]sound.Song, error)
}{
	"level-start": {"Melody and bass as plucked notes that fade, with a noise drum on each beat", styleLevelStart},
	"jump":        {"One smooth slide up and back down, fading on the way down", styleJump},
	"fall":        {"A whistle sliding down, as the fall itself sounds", styleFall},
	"bullet":      {"A quick falling \"pew\" on a tone, over a fading burst of noise", styleBullet},
}

// jmNote is a note of JM's sound data: AUDF for some frames, at a volume
// (0 for a rest).
type jmNote struct {
	F, Frames, Vol uint8
}

// jmNotes reads a voice's notes from JM's sound data.
func jmNotes(d disk, v voice) ([]jmNote, error) {
	m, err := d.memory(v.Block)
	if err != nil {
		return nil, err
	}
	var notes []jmNote
	vol := uint8(0)
	for p := v.Addr; ; {
		switch op := m[p]; op {
		case 0x00:
			return notes, nil
		case 0x01:
			vol = m[p+1] & 0x0F
			p += 2
		case 0x02:
			p += 2
		case 0x03:
			p += 3
		default:
			notes = append(notes, jmNote{op, m[p+1], vol})
			p += 2
		}
		if len(notes) > 500 {
			return nil, fmt.Errorf("%s $%04X doesn't end", v.Block, v.Addr)
		}
	}
}

func period(f uint8) uint16 { return uint16(3.5*float64(int(f)+1) + 0.5) }

func rests(ch byte, n int) []sound.Note {
	var notes []sound.Note
	for ; n > 0; n -= 31 {
		notes = append(notes, sound.Note{Kind: sound.Rest, Channel: ch, Length: byte(min(n, 31))})
	}
	return notes
}

// pluck is a note that starts a step louder than att and fades by up to
// 6 steps over its length (fewer if it would pass silent, where the
// attenuation would wrap round to loud).
func pluck(ch byte, p uint16, att uint8, frames int) sound.Note {
	start := max(0, int(att)-1)
	steps := min(6, 15-start)
	every := max(1, min(15, frames/(steps+1)))
	return sound.Note{
		Kind: sound.VolSwept, Channel: ch, Tone: uint16(start)<<12 | p, Length: byte(frames),
		VolSweep:  byte(0x10 | (steps + 1)), // +1 attenuation, steps times (the count runs out at steps+1)
		VolTiming: byte(every<<4 | every),
	}
}

// plucked is a JM voice played on channel ch as plucked notes.
func plucked(d disk, v voice, ch byte) ([]sound.Note, int, error) {
	jm, err := jmNotes(d, v)
	if err != nil {
		return nil, 0, err
	}
	var notes []sound.Note
	total := 0
	for _, n := range jm {
		frames := max(1, int(n.Frames))
		total += frames
		if n.Vol == 0 {
			notes = append(notes, rests(ch, frames)...)
			continue
		}
		notes = append(notes, pluck(ch, period(n.F), attenuation(n.Vol), frames))
	}
	return append(notes, sound.Note{Kind: sound.End}), total, nil
}

func styleLevelStart(d disk) ([]sound.Song, error) {
	melody, frames, err := plucked(d, main1(0x5100, 0x10), 1)
	if err != nil {
		return nil, err
	}
	bass, _, err := plucked(d, main1(0x514B, 0x10), 2)
	if err != nil {
		return nil, err
	}
	// The drum: a low thump on the first and third beats of 4, a hiss on
	// the others, each beat 24 frames (the bass's notes).
	var drum []sound.Note
	for beat := 0; beat*24 < frames-12; beat++ {
		ctrl := uint16(0x4) // white, the highest rate
		att := uint16(5)
		if beat%2 == 0 {
			ctrl, att = 0x6, 3 // white, the lowest rate
		}
		drum = append(drum, sound.Note{
			Kind: sound.VolSwept, Channel: 0, Tone: att<<12 | ctrl<<8, Length: 8,
			VolSweep: 0x25, VolTiming: 0x22, // +2 every 2 frames, 4 times
		})
		drum = append(drum, rests(0, 16)...)
	}
	drum = append(drum, sound.Note{Kind: sound.End})
	return []sound.Song{{Area: 0, Notes: melody}, {Area: 1, Notes: bass}, {Area: 2, Notes: drum}}, nil
}

func styleJump(d disk) ([]sound.Song, error) {
	low, high := period(0x79), period(0x3C) // C4 and C5, JM's jump's ends
	step := -int((low - high) / 12)
	return []sound.Song{{Area: 0, Notes: []sound.Note{
		{Kind: sound.FreqSwept, Channel: 1, Tone: 4<<12 | low, Length: 13, FreqSweep: 0x11, FreqStep: int8(step)},
		{Kind: sound.BothSwept, Channel: 1, Tone: 4<<12 | uint16(int(low)+12*step), Length: 13, FreqSweep: 0x11, FreqStep: int8(-step),
			VolSweep: 0x17, VolTiming: 0x22},
		{Kind: sound.End},
	}}}, nil
}

func styleFall(d disk) ([]sound.Song, error) {
	// From about 1.2 kHz down to about 270 Hz, in 4 steps a frame's
	// worth, over a second.
	return []sound.Song{{Area: 0, Notes: []sound.Note{
		{Kind: sound.FreqSwept, Channel: 1, Tone: 4<<12 | 90, Length: 60, FreqSweep: 0x11, FreqStep: 6},
		{Kind: sound.BothSwept, Channel: 1, Tone: 4<<12 | 444, Length: 12, FreqSweep: 0x11, FreqStep: 2,
			VolSweep: 0x16, VolTiming: 0x22},
		{Kind: sound.End},
	}}}, nil
}

func styleBullet(d disk) ([]sound.Song, error) {
	return []sound.Song{
		{Area: 0, Notes: []sound.Note{
			{Kind: sound.BothSwept, Channel: 1, Tone: 3<<12 | 40, Length: 12, FreqSweep: 0x11, FreqStep: 22,
				VolSweep: 0x1A, VolTiming: 0x11},
			{Kind: sound.End},
		}},
		{Area: 1, Notes: []sound.Note{
			// White noise at the middle rate, fading over 20 frames.
			{Kind: sound.VolSwept, Channel: 0, Tone: 4<<12 | 0x5<<8, Length: 20,
				VolSweep: 0x1B, VolTiming: 0x22},
			{Kind: sound.End},
		}},
	}, nil
}
