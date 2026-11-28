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

// SoundArea is a sound area, as the BIOS lays it out.
type SoundArea struct {
	// Song is the sound playing (bits 0-5) and its channel (bits 6-7):
	// inactive ($FF), or 0 to end the list of areas.
	Song byte
	// Next is the sound's next note: Next notes into song NextSong (0
	// for none yet). The song is kept apart from Song because Song
	// marks the area inactive once its sound is over, and the BIOS keeps
	// the next note's address all the same.
	NextSong int
	Next     int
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

func (a *SoundArea) attenuation() byte { return byte(a.Tone>>12) & 0x0F }

// control is the low nibble of the tone's high byte: on the noise
// channel, the noise control.
func (a *SoundArea) control() byte { return byte(a.Tone>>8) & 0x0F }

const (
	inactive   = 0xFF // SoundArea.Song: nothing playing
	listEnd    = 0x00 // SoundArea.Song: past the last area
	effectSong = 0x3E // SoundArea.Song: an effect (a cartridge routine)
	noiseOff   = 0xFF // the noise's last control byte: none yet
	AreaSize   = 10   // a sound area's bytes in RAM
)

// Sound is the driver's state ($7020-$702A), and the areas it was given.
type Sound struct {
	table     []Song        // the cartridge's sound table ($7020): sound n is table[n-1]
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

// SoundInit ($1FEE) sets the driver up with the sound table and n sound
// areas: it marks them inactive, ends the list after them, and silences
// the chip. The driver reads the songs' notes from table as it plays
// them, so a change to a song's notes (as Jumpman Junior makes to sound
// 32) is heard at its next note.
func (b *BIOS) SoundInit(n int, table []Song) {
	s := &b.Sound
	s.table = table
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

// area returns sound song's area ($01C1).
func (b *BIOS) area(song int) *SoundArea {
	s := &b.Sound
	i := s.table[song-1].Area
	if i < 0 || i >= len(s.Areas)-1 {
		panic(fmt.Sprintf("os7: sound %d's area %d isn't one SoundInit set up", song, i))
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
	notes := b.Sound.table[a.NextSong-1].Notes
	if a.Next >= len(notes) {
		panic(fmt.Sprintf("os7: sound %d has no note %d", a.NextSong, a.Next))
	}
	n := notes[a.Next]
	switch n.Kind {
	case End:
		return
	case Repeat:
		b.PlayIt(int(song))
		return
	case Rest:
		a.Tone = 0xF000 | a.Tone&0x00FF // silent
		a.Length = n.Length
		a.FreqStep = 0
		a.VolSweep = 0
	default:
		a.Tone, a.Length = n.Tone, n.Length
		if n.Kind == FreqSwept || n.Kind == BothSwept {
			a.FreqSweep, a.FreqStep = n.FreqSweep, byte(n.FreqStep)
		} else {
			a.FreqStep = 0
		}
		if n.Kind == VolSwept || n.Kind == BothSwept {
			a.VolSweep, a.VolTiming = n.VolSweep, n.VolTiming
		} else {
			a.VolSweep = 0
		}
	}
	a.Next++
	a.Song = n.Channel<<6 | song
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
