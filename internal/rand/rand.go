// Package rand is the BIOS's random numbers (RAND_GEN, $1FFD).
package rand

// Rand is the random number: a 16-bit shift register ($73C8).
type Rand uint16

// Next steps it, fed back from bits 15 and 8, and returns its low byte
// (RAND_GEN).
func (r *Rand) Next() byte {
	feedback := (*r>>15 ^ *r>>8) & 1
	*r = *r<<1 | feedback
	return byte(*r)
}
