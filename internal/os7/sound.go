package os7

import "fmt"

// The BIOS sound driver ($0203-$0488).
//
// The cartridge gives it a table of sounds, numbered from 1: each one's
// notes and the sound area (10 bytes of RAM) it plays in. Several sounds
// can share an area; starting one stops the other. Each frame SoundMan
// moves every area's sound on, and PlaySongs sends the chip the current
// note of the last-listed area playing on each of its four channels
// (three tones and the noise).
//
// A sound is a list of notes (notes.go): a note's values go into the
// sound area as they are, and the driver works on them there: see
// SoundArea. (The BIOS also has effects, routines of the cartridge's own
// in place of notes. Jumpman Junior has none.)
//
// In the BIOS the table holds each sound's address, and an area keeps the
// address of its next note. Here a song is its notes, and an area keeps
// its next note's place in them: Next counts notes into song NextSong.

// SoundArea is a sound area: what the BIOS keeps in its 10 bytes.
type SoundArea struct {
	// Playing, Sound and Channel are the area's first byte: the sound
	// playing (bits 0-5) and its channel (bits 6-7), or $FF when the
	// area is inactive.
	Playing bool
	Sound   int
	Channel byte
	// Next is the sound's next note: Next notes into song NextSong (0
	// for none yet). The song is kept apart from Sound because the BIOS
	// keeps the next note's address once the area is inactive.
	NextSong int
	Next     int
	// Tone is the note's tone and volume: bits 0-9 the tone period, bits
	// 12-15 the attenuation (15 is silent). On the noise channel, bits
	// 8-11 are the noise control. A frequency sweep adds to all 16 bits,
	// so a step can carry into the attenuation.
	Tone uint16
	// Length counts the note's frames down; with a frequency sweep, its
	// steps.
	Length byte
	// FreqTimer times a frequency sweep, and FreqStep is the step
	// (signed) added to the tone; 0 for no sweep.
	FreqTimer Timer
	FreqStep  byte
	// VolSweep is a volume sweep, and VolTimer times it.
	VolSweep VolSweep
	VolTimer Timer
}

// Timer is a pair of 4-bit counters, a byte in the BIOS: every Every
// frames (or note steps) it's due. Count counts down to the next.
type Timer struct{ Every, Count byte }

// MakeTimer is the timer a byte holds: Every in the high nibble.
func MakeTimer(b byte) Timer { return Timer{Every: b >> 4, Count: b & 0x0F} }

// Byte is the timer as the BIOS holds it.
func (t Timer) Byte() byte { return t.Every<<4 | t.Count }

// due counts down, and reports whether the count reached 0, starting it
// again ($0190, $01A6). A count of 0 wraps round to 15.
func (t *Timer) due() bool {
	t.Count = (t.Count - 1) & 0x0F
	if t.Count != 0 {
		return false
	}
	t.Count = t.Every
	return true
}

// VolSweep is a volume sweep: Step (a signed nibble) is added to the
// attenuation each time, Left times. Both 0 is no sweep.
type VolSweep struct{ Step, Left byte }

// MakeVolSweep is the sweep a byte holds: Step in the high nibble.
func MakeVolSweep(b byte) VolSweep { return VolSweep{Step: b >> 4, Left: b & 0x0F} }

// Byte is the sweep as the BIOS holds it.
func (v VolSweep) Byte() byte { return v.Step<<4 | v.Left }

// SongByte is the area's first byte, as the BIOS holds it.
func (a *SoundArea) SongByte() byte {
	if !a.Playing {
		return inactive
	}
	return a.Channel<<6 | byte(a.Sound)
}

func (a *SoundArea) attenuation() byte { return byte(a.Tone>>12) & 0x0F }

// control is the low nibble of the tone's high byte: on the noise
// channel, the noise control.
func (a *SoundArea) control() byte { return byte(a.Tone>>8) & 0x0F }

const (
	inactive   = 0xFF // an area's first byte: nothing playing
	effectSong = 0x3E // a sound number that is an effect (a cartridge routine)
	noiseOff   = 0xFF // the noise's last control byte: none yet
	AreaSize   = 10   // a sound area's bytes in RAM
)

// Sound is the driver's state ($7020-$702A), and the areas it was given.
type Sound struct {
	table     []Song        // the cartridge's sound table ($7020): sound n is table[n-1]
	Areas     []SoundArea   // the areas, in RAM order (a 0 byte follows the last)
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

// SoundInit ($1FEE) sets the driver up with the sound table and n sound
// areas: it marks them inactive, ends the list after them, and silences
// the chip. The driver reads the songs' notes from table as it plays
// them, so a change to a song's notes (as Jumpman Junior makes to sound
// 32) is heard at its next note.
func (b *BIOS) SoundInit(n int, table []Song) {
	s := &b.Sound
	s.table = table
	// Only each area's first byte is set: the rest keeps what was there.
	if len(s.Areas) != n {
		s.Areas = make([]SoundArea, n)
	}
	for i := range s.Areas {
		s.Areas[i].Playing = false
	}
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

// area returns sound song's area ($01C1).
func (b *BIOS) area(song int) *SoundArea {
	s := &b.Sound
	i := s.table[song-1].Area
	if i < 0 || i >= len(s.Areas) {
		panic(fmt.Sprintf("os7: sound %d's area %d isn't one SoundInit set up", song, i))
	}
	return &s.Areas[i]
}

// PlayIt ($1FF1) starts sound song, unless it's already playing.
func (b *BIOS) PlayIt(song int) {
	a := b.area(song)
	if a.Playing && a.Sound == song {
		return
	}
	// The BIOS sets the first byte to the sound, on channel 0.
	a.Playing, a.Sound, a.Channel = true, song, 0
	a.NextSong, a.Next = song, 0
	b.nextNote(a)
	b.assignChannels()
}

// assignChannels ($0295) points each channel at the last area in the
// list playing on it.
func (b *BIOS) assignChannels() {
	s := &b.Sound
	s.channels = [4]*SoundArea{}
	for i := range s.Areas {
		if a := &s.Areas[i]; a.Playing {
			s.channels[a.Channel] = a
		}
	}
}

// SoundMan ($1FF4) moves each playing sound on by a frame: the sweeps
// step, and when a note is over the next is loaded.
func (b *BIOS) SoundMan() {
	s := &b.Sound
	for i := range s.Areas {
		a := &s.Areas[i]
		if !a.Playing {
			continue
		}
		if a.Sound == effectSong {
			panic("os7: sound effects that are routines aren't supported")
		}
		volumeSweep(a)
		if !noteOver(a) {
			continue
		}
		before := a.SongByte()
		b.nextNote(a)
		if a.SongByte() != before {
			b.assignChannels()
		}
	}
}

// volumeSweep ($012F): each time VolTimer is due, adds the step to the
// attenuation, until the steps run out. (Left 0 with a step runs 15 more
// times: the count wraps round.)
func volumeSweep(a *SoundArea) {
	v := &a.VolSweep
	if *v == (VolSweep{}) || !a.VolTimer.due() {
		return
	}
	v.Left = (v.Left - 1) & 0x0F
	if v.Left == 0 {
		*v = VolSweep{}
		return
	}
	att := (a.attenuation() + v.Step) & 0x0F
	a.Tone = uint16(att)<<12 | a.Tone&0x0FFF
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
	if !a.FreqTimer.due() {
		return false
	}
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
	song := a.Sound
	a.Playing = false
	notes := b.Sound.table[a.NextSong-1].Notes
	if a.Next >= len(notes) {
		panic(fmt.Sprintf("os7: sound %d has no note %d", a.NextSong, a.Next))
	}
	n := notes[a.Next]
	switch n.Kind {
	case End:
		return
	case Repeat:
		b.PlayIt(song)
		return
	case Rest:
		a.Tone = 0xF000 | a.Tone&0x00FF // silent
		a.Length = n.Length
		a.FreqStep = 0
		a.VolSweep = VolSweep{}
	default:
		a.Tone, a.Length = n.Tone, n.Length
		if n.Kind == FreqSwept || n.Kind == BothSwept {
			a.FreqTimer, a.FreqStep = MakeTimer(n.FreqSweep), byte(n.FreqStep)
		} else {
			a.FreqStep = 0
		}
		if n.Kind == VolSwept || n.Kind == BothSwept {
			a.VolSweep, a.VolTimer = MakeVolSweep(n.VolSweep), MakeTimer(n.VolTiming)
		} else {
			a.VolSweep = VolSweep{}
		}
	}
	a.Next++
	a.Playing, a.Sound, a.Channel = true, song, n.Channel
}

// PlaySongs ($1F61) sends each channel's current note to the chip: the
// tones' attenuation and period, and the noise's attenuation, and its
// control when it has changed (sending it restarts the noise).
func (b *BIOS) PlaySongs() {
	s := &b.Sound
	for ch, latch := range []byte{0x80, 0xA0, 0xC0} {
		a := s.channels[ch+1]
		if a == nil || !a.Playing {
			b.out(latch | 0x1F) // silent
			continue
		}
		b.out(latch | 0x10 | a.attenuation())
		b.out(latch | byte(a.Tone)&0x0F)
		b.out(byte(a.Tone>>4)&0x0F | a.control()<<4)
	}
	a := s.channels[0]
	if a == nil || !a.Playing {
		b.out(0xFF)
		return
	}
	b.out(0xF0 | a.attenuation())
	if c := a.control(); c != s.lastNoise {
		s.lastNoise = c
		b.out(0xE0 | c)
	}
}
