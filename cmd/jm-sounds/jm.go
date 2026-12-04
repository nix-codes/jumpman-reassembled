package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// disk is JM's disk image (jumpman.atr): 16 bytes of header, then
// 128-byte sectors from sector 1.
type disk []byte

func loadDisk(path string) (disk, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(b) < 16 || b[0] != 0x96 || b[1] != 0x02 {
		return nil, fmt.Errorf("%s isn't an ATR disk image", path)
	}
	return disk(b), nil
}

func (d disk) sectors(first, n int) []byte {
	o := 16 + (first-1)*128
	return d[o : o+n*128]
}

// memory is the Atari's memory with a block of the disk loaded where the
// game loads it: stage 3 at $0A00 and the resident program at $2000
// always, a level's 16 sectors at $2800 over the program's debris.
func (d disk) memory(block string) ([]byte, error) {
	m := make([]byte, 0x10000)
	copy(m[0x0A00:], d.sectors(531, 12))
	copy(m[0x2000:], d.sectors(543, 160))
	switch {
	case block == "main" || block == "stage3":
	case strings.HasPrefix(block, "level"):
		n, err := strconv.Atoi(block[len("level"):])
		if err != nil || n < 1 || n > 30 {
			return nil, fmt.Errorf("no block %q", block)
		}
		// Levels follow one another from sector 17, 16 sectors each;
		// level 25's two variants (sectors 417-448) come before level 26.
		first := 17 + 16*(n-1)
		if n >= 26 {
			first += 32
		}
		copy(m[0x2800:], d.sectors(first, 16))
	default:
		return nil, fmt.Errorf("no block %q", block)
	}
	return m, nil
}

// reg is a POKEY channel's two registers.
type reg struct{ F, C uint8 }

// play runs one voice through SoundVBI's sequencer ($31EC): the channel's
// registers after each frame's step, up to and including the frame its
// sound ends (both registers 0 then).
//
// Sound data: 00 end, 01 c AUDC = c, 02 c AUDCTL = c, 03 lo hi call,
// otherwise AUDF = freq for n frames. When a note's timer reaches the
// priority's high nibble, AUDF goes to 0: a gap between notes.
func play(m []byte, v voice) ([]reg, error) {
	var (
		r     reg
		out   []reg
		timer uint8
		gap   = v.Priority >> 4
		p     = v.Addr
	)
	next := func() bool {
		for range 1000 {
			switch op := m[p]; op {
			case 0x00:
				r = reg{}
				return false
			case 0x01:
				r.C = m[p+1]
				p += 2
			case 0x02: // AUDCTL: JM's sound data never sets it
				p += 2
			case 0x03:
				p += 3
			default:
				r.F, timer = op, m[p+1]
				p += 2
				return true
			}
		}
		return false
	}
	for frame := 0; ; frame++ {
		if frame > 60*60 {
			return nil, fmt.Errorf("%s $%04X plays for over a minute", v.Block, v.Addr)
		}
		more := true
		if timer == 0 {
			more = next()
		} else if timer--; timer == 0 {
			more = next()
		} else if timer == gap {
			r.F = 0
		}
		out = append(out, r)
		if !more {
			return out, nil
		}
	}
}

// pokeyFrame is the four channels' registers during a frame.
type pokeyFrame [4]reg

// timeline plays a sound's voices, each on a channel of its own, or with
// Seq one after another on channel 0, and returns the frames.
func timeline(d disk, s jmSound) ([]pokeyFrame, error) {
	var frames []pokeyFrame
	at := func(i int) *pokeyFrame {
		for len(frames) <= i {
			frames = append(frames, pokeyFrame{})
		}
		return &frames[i]
	}
	start := 0
	for i, v := range s.Voices {
		m, err := d.memory(v.Block)
		if err != nil {
			return nil, err
		}
		regs, err := play(m, v)
		if err != nil {
			return nil, err
		}
		ch := i
		if s.Seq {
			ch = 0
		}
		for f, r := range regs {
			at(start + f)[ch] = r
		}
		if s.Seq {
			start += len(regs) + 8
			at(start - 1)
		}
	}
	return frames, nil
}
