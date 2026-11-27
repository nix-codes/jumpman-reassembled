package os7

import "fmt"

// The BIOS sound driver ($0203-$0488).
//
// The cartridge gives it a table of sounds, numbered from 1: each one's
// data address and the sound area (10 bytes of RAM) it plays in. Several
// sounds can share an area; starting one stops the other. Each frame
// SoundMan moves every area's sound on, and PlaySongs sends the chip the
// current note of the last-listed area playing on each of its four
// channels (three tones and the noise).
//
// A sound is a list of notes. A note's first byte is its header: bits
// 6-7 the channel (0 noise, 1-3 tones), then
//
//	bit 5 set: a rest, bits 0-4 frames long (1 byte)
//	bit 4 set: the end, or with bit 3 set, repeat from the start (1 byte)
//	bits 0-1: 0 a plain note (4 bytes), 1 with a frequency sweep (6),
//	          2 with a volume sweep (6, or 5 on the noise channel),
//	          3 with both (8)
//
// (A header with bits 2-5 = 0001 is an effect: a routine of the
// cartridge's own. Jumpman Junior has none.)
//
// The notes' bytes go into the sound area as they are, and the driver
// works on them there: see SoundArea.

// SoundArea is a sound area, as the BIOS lays it out.
type SoundArea struct {
	// Song is the sound playing (bits 0-5) and its channel (bits 6-7):
	// inactive ($FF), or 0 to end the list of areas.
	Song byte
	// Next is the address of the sound's next note.
	Next uint16
	// Tone is the note's tone and volume: bits 0-9 the tone period, bits
	// 12-15 the attenuation (15 is silent). On the noise channel, bits
	// 8-11 are the noise control. A frequency sweep adds to all 16 bits.
	Tone uint16
	// Length counts the note's frames down; with a frequency sweep, its
	// steps.
	Length byte
	// FreqSweep times a frequency sweep: high nibble frames per step, low
	// nibble the count to the next. FreqStep is the step (signed); 0 for
	// no sweep.
	FreqSweep, FreqStep byte
	// VolSweep is a volume sweep: high nibble the step added to the
	// attenuation (signed), low nibble the steps left; 0 for no sweep.
	// VolTiming times it as FreqSweep does.
	VolSweep, VolTiming byte
}

// Bytes is the area as the BIOS keeps it in RAM.
func (a SoundArea) Bytes() []byte {
	return []byte{a.Song, byte(a.Next), byte(a.Next >> 8), byte(a.Tone), byte(a.Tone >> 8),
		a.Length, a.FreqSweep, a.FreqStep, a.VolSweep, a.VolTiming}
}

func (a *SoundArea) attenuation() byte { return byte(a.Tone>>12) & 0x0F }

// control is the low nibble of the tone's high byte: on the noise
// channel, the noise control.
func (a *SoundArea) control() byte { return byte(a.Tone>>8) & 0x0F }

const (
	inactive   = 0xFF // SoundArea.Song: nothing playing
	listEnd    = 0x00 // SoundArea.Song: past the last area
	effectSong = 0x3E // SoundArea.Song: an effect (a cartridge routine)
	noiseOff   = 0xFF // the noise's last control byte: none yet
	areaSize   = 10
)

// Note header bits.
const (
	noteRest   = 0x20
	noteEnd    = 0x10
	noteRepeat = 0x08
)

// Sound is the driver's state ($7020-$702A), and the areas it was given.
type Sound struct {
	table     int           // the cartridge's sound table ($7020)
	areaBase  int           // the RAM address of the first area
	Areas     []SoundArea   // the areas, in RAM order, then the end marker
	channels  [4]*SoundArea // what each channel plays, nil for nothing ($7022-$7029)
	lastNoise byte          // the noise control last sent ($702A)
}

// Channels returns the area each channel plays (noise, tone 1-3), as
// indexes into Areas, or -1 for none.
func (s *Sound) Channels() [4]int {
	var out [4]int
	for ch, a := range s.channels {
		out[ch] = -1
		for i := range s.Areas {
			if a == &s.Areas[i] {
				out[ch] = i
			}
		}
	}
	return out
}

// LastNoise is the noise control last sent to the chip.
func (s *Sound) LastNoise() byte { return s.lastNoise }

// SoundInit ($1FEE) sets the driver up with the sound table at table and
// n sound areas, which must follow each other in RAM from the first
// sound's: it marks them inactive, ends the list after them, and
// silences the chip.
func (b *BIOS) SoundInit(n int, table int) {
	s := &b.Sound
	s.table = table
	s.areaBase = b.readWord(table + 2)
	// Only each area's first byte is set: the rest keeps what was there.
	if len(s.Areas) != n+1 {
		s.Areas = make([]SoundArea, n+1)
	}
	for i := range n {
		s.Areas[i].Song = inactive
	}
	s.Areas[n] = SoundArea{Song: listEnd}
	s.channels = [4]*SoundArea{}
	s.lastNoise = noiseOff
	b.turnOffSound()
}

// TURN_OFF_SOUND ($1FD6): all four channels silent.
func (b *BIOS) turnOffSound() {
	for _, c := range []byte{0x9F, 0xBF, 0xDF, 0xFF} {
		b.out(c)
	}
}

func (b *BIOS) out(c byte) {
	if b.PSG != nil {
		b.PSG.Out(c)
	}
}

func (b *BIOS) readWord(addr int) int {
	return int(b.Read(addr)) | int(b.Read(addr+1))<<8
}

// area returns sound song's area ($01C1).
func (b *BIOS) area(song int) *SoundArea {
	s := &b.Sound
	addr := b.readWord(s.table + song*4 - 2)
	i := (addr - s.areaBase) / areaSize
	if i < 0 || i >= len(s.Areas) || (addr-s.areaBase)%areaSize != 0 {
		panic(fmt.Sprintf("os7: sound %d's area $%04X isn't one SoundInit set up", song, addr))
	}
	return &s.Areas[i]
}

// PlayIt ($1FF1) starts sound song, unless it's already playing.
func (b *BIOS) PlayIt(song int) {
	a := b.area(song)
	if int(a.Song&0x3F) == song {
		return
	}
	a.Song = byte(song)
	a.Next = uint16(b.readWord(b.Sound.table + song*4 - 4))
	b.nextNote(a)
	b.assignChannels()
}

// assignChannels ($0295) points each channel at the last area in the
// list playing on it.
func (b *BIOS) assignChannels() {
	s := &b.Sound
	s.channels = [4]*SoundArea{}
	for i := range s.Areas {
		a := &s.Areas[i]
		if a.Song == listEnd {
			break
		}
		if a.Song != inactive {
			s.channels[a.Song>>6] = a
		}
	}
}

// SoundMan ($1FF4) moves each playing sound on by a frame: the sweeps
// step, and when a note is over the next is loaded.
func (b *BIOS) SoundMan() {
	s := &b.Sound
	for i := range s.Areas {
		a := &s.Areas[i]
		if a.Song == listEnd {
			return
		}
		if a.Song == inactive {
			continue
		}
		if a.Song&0x3F == effectSong {
			panic("os7: sound effects that are routines aren't supported")
		}
		volumeSweep(a)
		if !noteOver(a) {
			continue
		}
		before := a.Song
		b.nextNote(a)
		if a.Song != before {
			b.assignChannels()
		}
	}
}

// decNibble decrements the low nibble of *v, leaving the high one, and
// reports whether it reached 0 ($0190).
func decNibble(v *byte) bool {
	lo := *v&0x0F - 1
	*v = *v&0xF0 | lo&0x0F
	return lo == 0
}

// reloadNibble copies the high nibble of *v into the low one ($01A6).
func reloadNibble(v *byte) { *v = *v&0xF0 | *v>>4 }

// volumeSweep ($012F): every VolTiming period, adds the step to the
// attenuation, until the steps run out.
func volumeSweep(a *SoundArea) {
	if a.VolSweep == 0 || !decNibble(&a.VolTiming) {
		return
	}
	reloadNibble(&a.VolTiming)
	if decNibble(&a.VolSweep) {
		a.VolSweep = 0
		return
	}
	hi := byte(a.Tone >> 8)
	hi = (hi&0xF0+a.VolSweep&0xF0)&0xF0 | hi&0x0F
	a.Tone = uint16(hi)<<8 | a.Tone&0xFF
}

// noteOver ($00FC) counts the note's length down, and steps its frequency
// sweep, if it has one, every FreqSweep period. It reports whether the
// note is over: when the count reaches 1, which it leaves there.
func noteOver(a *SoundArea) bool {
	if a.FreqStep == 0 {
		if a.Length-1 == 0 {
			return true
		}
		a.Length--
		return false
	}
	if !decNibble(&a.FreqSweep) {
		return false
	}
	reloadNibble(&a.FreqSweep)
	if a.Length-1 == 0 {
		return true
	}
	a.Length--
	a.Tone += uint16(int16(int8(a.FreqStep))) // carries into the attenuation
	a.Tone &^= 0x0400
	return false
}

// nextNote ($035F) loads the area's next note. At the end of the sound
// the area goes inactive; at a repeat, the sound starts again.
func (b *BIOS) nextNote(a *SoundArea) {
	song := a.Song & 0x3F
	a.Song = inactive
	at := int(a.Next)
	header := b.Read(at)
	note := func(n int) []byte {
		out := make([]byte, n)
		for i := range out {
			out[i] = b.Read(at + 1 + i)
		}
		return out
	}

	switch {
	case header&noteRest != 0:
		a.Next = uint16(at + 1)
		a.Tone = 0xF000 | a.Tone&0x00FF // silent
		a.Length = header & 0x1F
		a.FreqStep = 0
		a.VolSweep = 0
	case header&noteEnd != 0:
		if header&noteRepeat != 0 {
			b.PlayIt(int(song))
		}
		return
	case header&0x3C == 0x04:
		panic("os7: sound effects that are routines aren't supported")
	default:
		switch header & 3 {
		case 0: // plain
			n := note(3)
			a.Next = uint16(at + 4)
			a.Tone = uint16(n[0]) | uint16(n[1])<<8
			a.Length = n[2]
			a.FreqStep = 0
			a.VolSweep = 0
		case 1: // frequency sweep
			n := note(5)
			a.Next = uint16(at + 6)
			a.Tone = uint16(n[0]) | uint16(n[1])<<8
			a.Length, a.FreqSweep, a.FreqStep = n[2], n[3], n[4]
			a.VolSweep = 0
		case 2: // volume sweep
			if header&0xC0 == 0 {
				// On the noise channel the note is a byte shorter: the
				// BIOS loads the same 5 bytes from one earlier, so the
				// header lands in the tone's low byte.
				n := note(4)
				a.Next = uint16(at + 5)
				a.Tone = uint16(header) | uint16(n[0])<<8
				a.Length, a.VolSweep, a.VolTiming = n[1], n[2], n[3]
			} else {
				n := note(5)
				a.Next = uint16(at + 6)
				a.Tone = uint16(n[0]) | uint16(n[1])<<8
				a.Length, a.VolSweep, a.VolTiming = n[2], n[3], n[4]
			}
			a.FreqStep = 0
		case 3: // both
			n := note(7)
			a.Next = uint16(at + 8)
			a.Tone = uint16(n[0]) | uint16(n[1])<<8
			a.Length, a.FreqSweep, a.FreqStep = n[2], n[3], n[4]
			a.VolSweep, a.VolTiming = n[5], n[6]
		}
	}
	a.Song = header&0xC0 | song
}

// PlaySongs ($1F61) sends each channel's current note to the chip: the
// tones' attenuation and period, and the noise's attenuation, and its
// control when it has changed (sending it restarts the noise).
func (b *BIOS) PlaySongs() {
	s := &b.Sound
	for ch, latch := range []byte{0x80, 0xA0, 0xC0} {
		a := s.channels[ch+1]
		if a == nil || a.Song == inactive {
			b.out(latch | 0x1F) // silent
			continue
		}
		b.out(latch | 0x10 | a.attenuation())
		b.out(latch | byte(a.Tone)&0x0F)
		b.out(byte(a.Tone>>4)&0x0F | a.control()<<4)
	}
	a := s.channels[0]
	if a == nil || a.Song == inactive {
		b.out(0xFF)
		return
	}
	b.out(0xF0 | a.attenuation())
	if c := a.control(); c != s.lastNoise {
		s.lastNoise = c
		b.out(0xE0 | c)
	}
}
