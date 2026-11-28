package sound

// RAM: the driver's state as the BIOS keeps it in the console's RAM, for
// comparing the driver with the BIOS's own.

// Layout is where the BIOS's RAM and the cartridge hold what the driver
// keeps as places: the sound table, each sound's notes, and the sound
// areas (one after another, from the first).
type Layout struct {
	Table     uint16   // the sound table
	Songs     []uint16 // each sound's notes: sound n's at Songs[n-1]
	FirstArea uint16   // the first sound area
}

// silentArea is the BIOS's own silent sound area, which a channel with
// nothing to play points at.
const silentArea = 0x024C

// RAM is the driver's state as the BIOS holds it, with the addresses in
// l. areas are the sound areas, AreaSize bytes each, then the 0 that ends
// their list. vars are the driver's variables ($7020-$702A): the sound
// table's address, the area each channel plays (noise, then tones 1-3),
// and the noise control last sent.
func (s *Driver) RAM(l Layout) (areas, vars []byte) {
	word := func(w uint16) []byte { return []byte{byte(w), byte(w >> 8)} }
	for _, a := range s.areas {
		areas = append(areas, a.songByte())
		areas = append(areas, word(s.noteAddr(l, a.nextSong, a.next))...)
		areas = append(areas, word(a.tone)...)
		areas = append(areas, a.length, a.freqTimer.packed(), a.freqStep, a.volSweep.packed(), a.volTimer.packed())
	}
	areas = append(areas, 0)

	vars = word(l.Table)
	for _, ch := range s.channels {
		addr := uint16(silentArea)
		for i := range s.areas {
			if ch == &s.areas[i] {
				addr = l.FirstArea + uint16(i*AreaSize)
			}
		}
		vars = append(vars, word(addr)...)
	}
	return areas, append(vars, s.lastNoise)
}

// noteAddr is the address of note next of sound song (0 when no sound
// has played yet): the sound's address, and the bytes of the notes before
// it.
func (s *Driver) noteAddr(l Layout, song, next int) uint16 {
	if song == 0 {
		return 0
	}
	addr := l.Songs[song-1]
	for _, n := range s.table[song-1].Notes[:next] {
		addr += uint16(len(n.Bytes()))
	}
	return addr
}
