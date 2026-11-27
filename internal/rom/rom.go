// Package rom gives the port the cartridge's data: the ROM assembled from
// jumpman-junior.asm (make rom), embedded in the program. Addresses are
// the cartridge's own ($8000-$BFFF); package sym names them.
package rom

import (
	_ "embed"
	"fmt"
)

//go:embed jumpman-junior.rom
var image []byte

// Base is the address the cartridge is mapped at.
const Base = 0x8000

// Byte returns the byte at addr.
func Byte(addr int) byte {
	return image[offset(addr, 1)]
}

// Word returns the little-endian word at addr.
func Word(addr int) int {
	i := offset(addr, 2)
	return int(image[i]) | int(image[i+1])<<8
}

// Bytes returns the n bytes from addr. The slice shares the ROM: don't
// change it.
func Bytes(addr, n int) []byte {
	i := offset(addr, n)
	return image[i : i+n : i+n]
}

func offset(addr, n int) int {
	i := addr - Base
	if i < 0 || n < 0 || i+n > len(image) {
		panic(fmt.Sprintf("rom: %d bytes at $%04X are outside the cartridge", n, addr))
	}
	return i
}

// Image returns a copy of the whole cartridge.
func Image() []byte { return append([]byte(nil), image...) }
