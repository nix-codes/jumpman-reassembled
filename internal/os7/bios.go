// Package os7 is the ColecoVision BIOS (OS7), rewritten in Go: the
// routines Jumpman Junior calls, behaving as the BIOS dump's do (their
// addresses are given as $xxxx, from the jump table at $1F61-$1FFF).
//
// The BIOS keeps some state in the console's RAM, which the game also
// reads or sets: the VRAM table addresses, copies of VDP registers 0 and
// 1, the random number, and MuxSprites. Here they are fields of BIOS.
package os7

import "jumpman/internal/vdp"

// VRAM tables, numbered as PUT_VRAM and INIT_TABLE number them.
const (
	SpriteAttrTable = iota
	SpritePatternTable
	NameTable
	PatternTable
	ColourTable
)

// SpriteAttr is one entry of the sprite attribute table.
type SpriteAttr struct {
	Y, X, Pattern, Colour byte
}

// BIOS is the BIOS's state, and the machine it drives.
type BIOS struct {
	VDP *vdp.VDP

	// Input is the controllers' state: what the ports read.
	Input [2]Controller

	// TableAddr is each table's VRAM address, as INIT_TABLE set it
	// (BIOS RAM $73F2). The game reads the name and colour table's.
	TableAddr [5]int
	// Reg0 and Reg1 are copies of VDP registers 0 and 1, kept by
	// WriteRegister ($73C3, $73C4).
	Reg0, Reg1 byte
	// MuxSprites makes PutVRAM write sprite attributes to LocalSprites
	// instead of VRAM ($73C7).
	MuxSprites bool
	// Rand is RandGen's state ($73C8).
	Rand uint16

	// LocalSprites and SpriteOrder are the cartridge's RAM copy of the
	// sprite attributes and the order WriteSpriteTable sends them in.
	// The cartridge header gives their addresses ($8002, $8004).
	LocalSprites *[32]SpriteAttr
	SpriteOrder  []byte

	// Read reads the cartridge's memory, ROM or RAM: the sound driver
	// reads the sound table and the notes through it (Jumpman Junior
	// builds one sound in RAM).
	Read func(addr int) byte

	// PSG is the sound chip.
	PSG interface{ Out(b byte) }

	// Sound is the sound driver's state.
	Sound Sound
}

// itemShift is log2 of each table's item size, as PUT_VRAM counts items
// ($1BFF). The colour table's items are single bytes in Graphics I mode.
var itemShift = [5]uint{2, 3, 0, 3, 3}

func (b *BIOS) itemSize(table int) int {
	if table == ColourTable && b.Reg0&0x02 == 0 {
		return 1
	}
	return 1 << itemShift[table]
}

// FillVRAM ($1F82) writes n copies of value from VRAM address addr, then
// reads the VDP status, which clears its flags.
func (b *BIOS) FillVRAM(addr, n int, value byte) {
	if n == 0 {
		n = 0x10000 // the BIOS counts DE down to 0
	}
	b.VDP.Fill(addr, n, value)
	b.ReadRegister()
}

// Mode1 ($1F85) sets Graphics I mode, display off, and the BIOS's table
// addresses: names $1800, colours $2000, patterns $0000, sprite
// attributes $1B00, sprite patterns $3800; backdrop black.
func (b *BIOS) Mode1() {
	b.WriteRegister(0, 0x00)
	b.WriteRegister(1, 0x80)
	b.InitTable(NameTable, 0x1800)
	b.InitTable(ColourTable, 0x2000)
	b.InitTable(PatternTable, 0x0000)
	b.InitTable(SpriteAttrTable, 0x1B00)
	b.InitTable(SpritePatternTable, 0x3800)
	b.WriteRegister(7, 0x00)
}

// InitTable ($1FB8) places table at VRAM address addr: it keeps the
// address and sets the VDP register for it. In Graphics II mode the
// pattern and colour tables can only be at $0000 or $2000, and their
// registers also set the address masks to cover all three thirds of the
// screen.
func (b *BIOS) InitTable(table, addr int) {
	b.TableAddr[table] = addr
	if b.Reg0&0x02 != 0 {
		switch table {
		case PatternTable:
			b.WriteRegister(4, map[bool]byte{true: 0x03, false: 0x07}[addr == 0])
			return
		case ColourTable:
			b.WriteRegister(3, map[bool]byte{true: 0x7F, false: 0xFF}[addr == 0])
			return
		}
	}
	// The register holds the address shifted right ($1B76).
	reg := [5]int{5, 6, 2, 4, 3}[table]
	shift := [5]uint{7, 11, 10, 11, 6}[table]
	b.WriteRegister(reg, byte(addr>>shift))
}

// PutVRAM ($1FBE) writes count items of table from src, starting at
// item index. With MuxSprites set, sprite attributes go to LocalSprites.
func (b *BIOS) PutVRAM(table, index, count int, src []byte) {
	if table == SpriteAttrTable && b.MuxSprites {
		for i := range count {
			a := src[i*4:]
			b.LocalSprites[index+i] = SpriteAttr{a[0], a[1], a[2], a[3]}
		}
		return
	}
	size := b.itemSize(table)
	b.WriteVRAM(b.TableAddr[table]+index*size, src, count*size)
}

// GetVRAM ($1FBB) reads count items of table into dst, starting at item
// index.
func (b *BIOS) GetVRAM(table, index, count int, dst []byte) {
	size := b.itemSize(table)
	b.ReadVRAM(b.TableAddr[table]+index*size, dst, count*size)
}

// WriteVRAM ($1FDF) writes count bytes from src to VRAM address addr.
func (b *BIOS) WriteVRAM(addr int, src []byte, count int) {
	b.VDP.Copy(addr, src[:transferLength(count)])
}

// ReadVRAM ($1FE2) reads count bytes from VRAM address addr into dst.
func (b *BIOS) ReadVRAM(addr int, dst []byte, count int) {
	for i := range transferLength(count) {
		dst[i] = b.VDP.Read(addr + i)
	}
}

// transferLength is how many bytes the BIOS's VRAM copy loops move when
// asked for count. They send the low byte's worth (256 if it is 0), then
// 256 more for each count of the high byte after the first. Counts that
// are multiples of 256, or below 256, come out right; others come out
// 256 short.
func transferLength(count int) int {
	lo, hi := count&0xFF, count>>8&0xFF
	if lo == 0 {
		lo = 256
	}
	if hi == 0 {
		return lo
	}
	return lo + 256*(hi-1)
}

// WriteSpriteTable ($1FC4) sends the first count entries of SpriteOrder
// to the VDP's sprite attribute table: entry i gets LocalSprites
// [SpriteOrder[i]].
func (b *BIOS) WriteSpriteTable(count int) {
	addr := b.TableAddr[SpriteAttrTable]
	for i := range count {
		s := b.LocalSprites[b.SpriteOrder[i]]
		b.VDP.Copy(addr+i*4, []byte{s.Y, s.X, s.Pattern, s.Colour})
	}
}

// WriteRegister ($1FD9) sets VDP register reg, keeping a copy of
// registers 0 and 1.
func (b *BIOS) WriteRegister(reg int, value byte) {
	b.VDP.SetRegister(reg, value)
	switch reg {
	case 0:
		b.Reg0 = value
	case 1:
		b.Reg1 = value
	}
}

// ReadRegister ($1FDC) returns the VDP status, clearing its flags.
func (b *BIOS) ReadRegister() byte { return b.VDP.ReadStatus() }

// RandGen ($1FFD) steps the random number, a 16-bit shift register fed
// back from bits 15 and 8, and returns its low byte.
func (b *BIOS) RandGen() byte {
	feedback := (b.Rand>>15 ^ b.Rand>>8) & 1
	b.Rand = b.Rand<<1 | feedback
	return byte(b.Rand)
}
