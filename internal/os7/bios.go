// Package os7 is the ColecoVision BIOS (OS7), rewritten in Go: the
// routines Jumpman Junior calls, behaving as the BIOS dump's do (their
// addresses are given as $xxxx, from the jump table at $1F61-$1FFF).
// The video routines became the game's drawing into a screen.Screen; the
// sound driver, the controllers and the random numbers are here.
//
// The BIOS keeps some state in the console's RAM, which the game also
// reads or sets: the random number, and MuxSprites. Here they are fields
// of BIOS.
package os7

// BIOS is the BIOS's state, and the machine it drives.
type BIOS struct {
	// Input is the controllers' state: what the ports read.
	Input [2]Controller

	// MuxSprites is set by the game as play starts ($73C7). It makes the
	// BIOS's PUT_VRAM write sprite attributes to the cartridge's RAM copy
	// instead of VRAM, which the port does anyway.
	MuxSprites bool
	// Rand is RandGen's state ($73C8).
	Rand uint16

	// PSG is the sound chip.
	PSG interface{ Out(b byte) }

	// Sound is the sound driver's state.
	Sound Sound
}

// RandGen ($1FFD) steps the random number, a 16-bit shift register fed
// back from bits 15 and 8, and returns its low byte.
func (b *BIOS) RandGen() byte {
	feedback := (b.Rand>>15 ^ b.Rand>>8) & 1
	b.Rand = b.Rand<<1 | feedback
	return byte(b.Rand)
}
