// Package sound is the ColecoVision BIOS's sound driver ($0203-$0488),
// rewritten in Go, and the format of the sounds it plays.
//
// The cartridge gives it a table of sounds, numbered from 1: each one's
// notes and the sound area (10 bytes of RAM) it plays in. Several sounds
// can share an area; starting one stops the other. Each frame Tick
// moves every area's sound on, and Send sends the chip the current
// note of the last-listed area playing on each of its four channels
// (three tones and the noise).
package sound

import "fmt"

//
// A sound is a list of notes (notes.go): a note's values go into the
// sound area as they are, and the driver works on them there: see
// area. (The BIOS also has effects, routines of the cartridge's own
// in place of notes. Jumpman Junior has none.)
//
// In the BIOS the table holds each sound's address, and an area keeps the
// address of its next note. Here a song is its notes, and an area keeps
// its next note's place in them: Next counts notes into song NextSong.

// Chip is the sound chip (an SN76489): it takes the driver's bytes.
type Chip interface{ Out(b byte) }

// area is a sound area: what the BIOS keeps in its 10 bytes.
type area struct {
	// playing, sound and channel are the area's first byte: the sound
	// playing (bits 0-5) and its channel (bits 6-7), or $FF when the
	// area is inactive.
	playing bool
	sound   int
	channel byte
	// next is the sound's next note: next notes into song nextSong (0
	// for none yet). The song is kept apart from sound because the BIOS
	// keeps the next note's address once the area is inactive.
	nextSong int
	next     int
	// tone is the note's tone and volume: bits 0-9 the tone period, bits
	// 12-15 the attenuation (15 is silent). On the noise channel, bits
	// 8-11 are the noise control. A frequency sweep adds to all 16 bits,
	// so a step can carry into the attenuation.
	tone uint16
	// length counts the note's frames down; with a frequency sweep, its
	// steps.
	length byte
	// freqTimer times a frequency sweep, and freqStep is the step
	// (signed) added to the tone; 0 for no sweep.
	freqTimer timer
	freqStep  byte
	// volSweep is a volume sweep, and volTimer times it.
	volSweep volSweep
	volTimer timer
}

// timer is a pair of 4-bit counters, a byte in the BIOS: every every
// frames (or note steps) it's due; count counts down to the next.
type timer struct{ every, count byte }

// makeTimer is the timer a byte holds: every in the high nibble.
func makeTimer(b byte) timer { return timer{every: b >> 4, count: b & 0x0F} }

// packed is the timer as the BIOS holds it.
func (t timer) packed() byte { return t.every<<4 | t.count }

// due counts down, and reports whether the count reached 0, starting it
// again ($0190, $01A6). A count of 0 wraps round to 15.
func (t *timer) due() bool {
	t.count = (t.count - 1) & 0x0F
	if t.count != 0 {
		return false
	}
	t.count = t.every
	return true
}

// volSweep is a volume sweep: step (a signed nibble) is added to the
// attenuation each time, left times. Both 0 is no sweep.
type volSweep struct{ step, left byte }

// makeVolSweep is the sweep a byte holds: step in the high nibble.
func makeVolSweep(b byte) volSweep { return volSweep{step: b >> 4, left: b & 0x0F} }

// packed is the sweep as the BIOS holds it.
func (v volSweep) packed() byte { return v.step<<4 | v.left }

// songByte is the area's first byte, as the BIOS holds it.
func (a *area) songByte() byte {
	if !a.playing {
		return inactive
	}
	return a.channel<<6 | byte(a.sound)
}

func (a *area) attenuation() byte { return byte(a.tone>>12) & 0x0F }

// control is the low nibble of the tone's high byte: on the noise
// channel, the noise control.
func (a *area) control() byte { return byte(a.tone>>8) & 0x0F }

const (
	inactive   = 0xFF // an area's first byte: nothing playing
	effectSong = 0x3E // a sound number that is an effect (a cartridge routine)
	noiseOff   = 0xFF // the noise's last control byte: none yet
	AreaSize   = 10   // a sound area's bytes in RAM
)

// Driver is the sound driver: its state ($7020-$702A), the sound areas
// it was given, and the sound chip it plays on. A program uses it through
// Init, Play, Tick and Send.
type Driver struct {
	// PSG is the sound chip, or nil for silence.
	PSG Chip

	table     []Song   // the cartridge's sound table ($7020): sound n is table[n-1]
	areas     []area   // the areas, in RAM order (a 0 byte follows the last)
	channels  [4]*area // what each channel plays, nil for nothing ($7022-$7029)
	lastNoise byte     // the noise control last sent ($702A)
}

// Init is SOUND_INIT ($1FEE): it sets the driver up with the sound
// table and n sound areas: it marks them inactive, ends the list after
// them, and silences the chip. The driver reads the songs' notes from table as it plays
// them, so a change to a song's notes (as Jumpman Junior makes to sound
// 32) is heard at its next note.
func (s *Driver) Init(n int, table []Song) {
	s.table = table
	// Only each area's first byte is set: the rest keeps what was there.
	if len(s.areas) != n {
		s.areas = make([]area, n)
	}
	for i := range s.areas {
		s.areas[i].playing = false
	}
	s.channels = [4]*area{}
	s.lastNoise = noiseOff
	s.turnOffSound()
}

// TURN_OFF_SOUND ($1FD6): all four channels silent.
func (s *Driver) turnOffSound() {
	for _, c := range []byte{0x9F, 0xBF, 0xDF, 0xFF} {
		s.out(c)
	}
}

func (s *Driver) out(c byte) {
	if s.PSG != nil {
		s.PSG.Out(c)
	}
}

// area returns sound song's area ($01C1).
func (s *Driver) area(song int) *area {
	i := s.table[song-1].Area
	if i < 0 || i >= len(s.areas) {
		panic(fmt.Sprintf("sound: sound %d's area %d isn't one Init set up", song, i))
	}
	return &s.areas[i]
}

// Play is PLAY_IT ($1FF1): it starts sound song, unless it's already playing.
func (s *Driver) Play(song int) {
	a := s.area(song)
	if a.playing && a.sound == song {
		return
	}
	// The BIOS sets the first byte to the sound, on channel 0.
	a.playing, a.sound, a.channel = true, song, 0
	a.nextSong, a.next = song, 0
	s.nextNote(a)
	s.assignChannels()
}

// Song is the sound area i is playing, 0 for none. Its byte in RAM has only
// the lowest 6 bits of it, which is all a console's table goes to.
func (s *Driver) Song(i int) int {
	if i >= len(s.areas) || !s.areas[i].playing {
		return 0
	}
	return s.areas[i].sound
}

// Playing reports whether any sound is playing (not in the BIOS).
func (s *Driver) Playing() bool {
	for _, a := range s.areas {
		if a.playing {
			return true
		}
	}
	return false
}

// assignChannels ($0295) points each channel at the last area in the
// list playing on it.
func (s *Driver) assignChannels() {
	s.channels = [4]*area{}
	for i := range s.areas {
		if a := &s.areas[i]; a.playing {
			s.channels[a.channel] = a
		}
	}
}

// Tick is SOUND_MAN ($1FF4): it moves each playing sound on by a frame: the sweeps
// step, and when a note is over the next is loaded.
func (s *Driver) Tick() {
	for i := range s.areas {
		a := &s.areas[i]
		if !a.playing {
			continue
		}
		if a.sound == effectSong {
			panic("sound: sound effects that are routines aren't supported")
		}
		volumeSweep(a)
		if !noteOver(a) {
			continue
		}
		playing, channel := a.playing, a.channel
		s.nextNote(a)
		if a.playing != playing || a.channel != channel {
			s.assignChannels()
		}
	}
}

// volumeSweep ($012F): each time VolTimer is due, adds the step to the
// attenuation, until the steps run out. (left 0 with a step runs 15 more
// times: the count wraps round.)
func volumeSweep(a *area) {
	v := &a.volSweep
	if *v == (volSweep{}) || !a.volTimer.due() {
		return
	}
	v.left = (v.left - 1) & 0x0F
	if v.left == 0 {
		*v = volSweep{}
		return
	}
	att := (a.attenuation() + v.step) & 0x0F
	a.tone = uint16(att)<<12 | a.tone&0x0FFF
}

// noteOver ($00FC) counts the note's length down, and steps its frequency
// sweep, if it has one, every FreqSweep period. It reports whether the
// note is over: when the count reaches 1, which it leaves there.
func noteOver(a *area) bool {
	if a.freqStep == 0 {
		if a.length-1 == 0 {
			return true
		}
		a.length--
		return false
	}
	if !a.freqTimer.due() {
		return false
	}
	if a.length-1 == 0 {
		return true
	}
	a.length--
	a.tone += uint16(int16(int8(a.freqStep))) // carries into the attenuation
	a.tone &^= 0x0400
	return false
}

// nextNote ($035F) loads the area's next note. At the end of the sound
// the area goes inactive; at a repeat, the sound starts again.
func (s *Driver) nextNote(a *area) {
	song := a.sound
	a.playing = false
	notes := s.table[a.nextSong-1].Notes
	if a.next >= len(notes) {
		panic(fmt.Sprintf("sound: sound %d has no note %d", a.nextSong, a.next))
	}
	n := notes[a.next]
	switch n.Kind {
	case End:
		return
	case Repeat:
		s.Play(song)
		return
	case Rest:
		a.tone = 0xF000 | a.tone&0x00FF // silent
		a.length = n.Length
		a.freqStep = 0
		a.volSweep = volSweep{}
	default:
		a.tone, a.length = n.Tone, n.Length
		if n.Kind == FreqSwept || n.Kind == BothSwept {
			a.freqTimer, a.freqStep = makeTimer(n.FreqSweep), byte(n.FreqStep)
		} else {
			a.freqStep = 0
		}
		if n.Kind == VolSwept || n.Kind == BothSwept {
			a.volSweep, a.volTimer = makeVolSweep(n.VolSweep), makeTimer(n.VolTiming)
		} else {
			a.volSweep = volSweep{}
		}
	}
	a.next++
	a.playing, a.sound, a.channel = true, song, n.Channel
}

// Send is PLAY_SONGS ($1F61): it sends each channel's current note to the chip: the
// tones' attenuation and period, and the noise's attenuation, and its
// control when it has changed (sending it restarts the noise).
func (s *Driver) Send() {
	for ch, latch := range []byte{0x80, 0xA0, 0xC0} {
		a := s.channels[ch+1]
		if a == nil || !a.playing {
			s.out(latch | 0x1F) // silent
			continue
		}
		s.out(latch | 0x10 | a.attenuation())
		s.out(latch | byte(a.tone)&0x0F)
		s.out(byte(a.tone>>4)&0x0F | a.control()<<4)
	}
	a := s.channels[0]
	if a == nil || !a.playing {
		s.out(0xFF)
		return
	}
	s.out(0xF0 | a.attenuation())
	if c := a.control(); c != s.lastNoise {
		s.lastNoise = c
		s.out(0xE0 | c)
	}
}
