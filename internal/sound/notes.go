package sound

import "fmt"

// Song is one of the cartridge's sounds, as the driver plays it: the
// sound area it plays in (0 for the first), and its notes.
type Song struct {
	Area  int
	Notes []Note
}

// Note is a note of a sound: the driver's format, typed. In the
// cartridge each is a header byte (bits 6-7 the channel, the rest its
// kind) and the bytes its kind takes, which the driver loads into the
// sound area as they are (see SoundArea for what each field does).
type Note struct {
	Kind    NoteKind
	Channel byte // 0 noise, 1-3 the tones

	// Tone is the tone period (bits 0-9) and attenuation (bits 12-15),
	// or on the noise channel, the noise control (bits 8-11). A noise
	// note with a volume sweep is a byte shorter: the driver loads its
	// header as the tone's low byte, so that byte is always the header.
	Tone   uint16
	Length byte // in frames, or with a frequency sweep, its steps; a rest's (bits 0-4 of its header)

	// A frequency sweep (FreqSwept, BothSwept): FreqSweep's high nibble
	// is the frames per step, its low nibble the count to the first, and
	// FreqStep is added to the tone each step.
	FreqSweep byte
	FreqStep  int8
	// A volume sweep (VolSwept, BothSwept), as SoundArea has it.
	VolSweep, VolTiming byte
}

// NoteKind is what a note is. The four kinds of note are the header's
// bits 0-1.
type NoteKind byte

const (
	Plain     NoteKind = iota // a tone for Length frames
	FreqSwept                 // with a frequency sweep
	VolSwept                  // with a volume sweep
	BothSwept                 // with both
	Rest                      // silence for Length frames
	End                       // the sound ends
	Repeat                    // the sound starts again
)

// Header bits.
const (
	noteRest   = 0x20
	noteEnd    = 0x10
	noteRepeat = 0x08
)

// Bytes is the note as the cartridge holds it.
func (n Note) Bytes() []byte {
	h := n.Channel << 6
	switch n.Kind {
	case Rest:
		return []byte{h | noteRest | n.Length&0x1F}
	case End:
		return []byte{h | noteEnd}
	case Repeat:
		return []byte{h | noteEnd | noteRepeat}
	}
	h |= byte(n.Kind)
	lo, hi := byte(n.Tone), byte(n.Tone>>8)
	switch n.Kind {
	case Plain:
		return []byte{h, lo, hi, n.Length}
	case FreqSwept:
		return []byte{h, lo, hi, n.Length, n.FreqSweep, byte(n.FreqStep)}
	case VolSwept:
		if n.Channel == 0 {
			return []byte{h, hi, n.Length, n.VolSweep, n.VolTiming}
		}
		return []byte{h, lo, hi, n.Length, n.VolSweep, n.VolTiming}
	case BothSwept:
		return []byte{h, lo, hi, n.Length, n.FreqSweep, byte(n.FreqStep), n.VolSweep, n.VolTiming}
	}
	panic(fmt.Sprintf("sound: a note of kind %d", n.Kind))
}

// DecodeNote reads the note whose header is b[0], and returns it and its
// length in bytes. It reports false for a header it doesn't know (an
// effect, a cartridge routine, which the driver doesn't support).
func DecodeNote(b []byte) (Note, int, bool) {
	h := b[0]
	n := Note{Channel: h >> 6}
	switch {
	case h&noteRest != 0:
		n.Kind, n.Length = Rest, h&0x1F
		return n, 1, true
	case h&noteEnd != 0:
		n.Kind = End
		if h&noteRepeat != 0 {
			n.Kind = Repeat
		}
		return n, 1, true
	case h&0x3C != 0:
		return n, 0, false
	}
	n.Kind = NoteKind(h & 3)
	tone := func(lo, hi byte) uint16 { return uint16(lo) | uint16(hi)<<8 }
	switch n.Kind {
	case Plain:
		n.Tone, n.Length = tone(b[1], b[2]), b[3]
		return n, 4, true
	case FreqSwept:
		n.Tone, n.Length, n.FreqSweep, n.FreqStep = tone(b[1], b[2]), b[3], b[4], int8(b[5])
		return n, 6, true
	case VolSwept:
		if n.Channel == 0 {
			n.Tone, n.Length, n.VolSweep, n.VolTiming = tone(h, b[1]), b[2], b[3], b[4]
			return n, 5, true
		}
		n.Tone, n.Length, n.VolSweep, n.VolTiming = tone(b[1], b[2]), b[3], b[4], b[5]
		return n, 6, true
	default:
		n.Tone, n.Length, n.FreqSweep, n.FreqStep = tone(b[1], b[2]), b[3], b[4], int8(b[5])
		n.VolSweep, n.VolTiming = b[6], b[7]
		return n, 8, true
	}
}
