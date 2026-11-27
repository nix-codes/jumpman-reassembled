// Package vdp emulates the ColecoVision's TMS9918A video chip, as far as
// the game uses it: 16 KB of VRAM, the 8 registers, the status register's
// frame and sprite collision flags, and drawing Graphics I and Graphics
// II screens with sprites, at most four on a line.
//
// The game still draws by writing VRAM, as the original does, because its
// play depends on the chip: it reads the level map back from VRAM, takes
// collisions from the status register, and hides sprites behind the
// four-per-line limit.
//
// Adapted from coleco-reveng's internal/coleco/vdp.go.
package vdp

import "image/color"

// Width and Height are the screen's size in pixels.
const (
	Width  = 256
	Height = 192
)

// VDP is the chip's state.
type VDP struct {
	VRAM   [0x4000]byte
	Reg    [8]byte
	status byte
}

// Status register flags.
const (
	StatusFrame     = 0x80 // set at the end of each frame
	StatusFifth     = 0x40 // a line had a fifth sprite; its number in bits 0-4
	StatusCollision = 0x20 // two sprites' pixels overlapped
)

// Register 1 bits.
const (
	Reg1Magnify    = 0x01
	Reg1Size16     = 0x02
	Reg1Interrupts = 0x20
	Reg1Display    = 0x40
)

// SpriteListEnd is the Y that ends the sprite attribute table.
const SpriteListEnd = 0xD0

// Write stores b at VRAM address addr (wrapping at 16 KB).
func (v *VDP) Write(addr int, b byte) { v.VRAM[addr&0x3FFF] = b }

// Read returns the byte at VRAM address addr.
func (v *VDP) Read(addr int) byte { return v.VRAM[addr&0x3FFF] }

// Fill writes n copies of b from addr.
func (v *VDP) Fill(addr, n int, b byte) {
	for i := range n {
		v.Write(addr+i, b)
	}
}

// Copy writes src to VRAM from addr.
func (v *VDP) Copy(addr int, src []byte) {
	for i, b := range src {
		v.Write(addr+i, b)
	}
}

// SetRegister writes register r.
func (v *VDP) SetRegister(r int, b byte) { v.Reg[r&7] = b }

// ReadStatus returns the status register and clears its flags, as reading
// it on the chip does.
func (v *VDP) ReadStatus() byte {
	s := v.status
	v.status &^= StatusFrame | StatusCollision | StatusFifth
	return s
}

// InterruptsEnabled reports whether the chip raises the interrupt (the
// console's NMI) at the end of each frame.
func (v *VDP) InterruptsEnabled() bool { return v.Reg[1]&Reg1Interrupts != 0 }

// EndFrame is the end of the displayed frame: it sets the frame flag and
// the sprite flags for what the frame showed. It reports whether the chip
// raises its interrupt.
func (v *VDP) EndFrame() bool {
	ss := v.Sprites()
	if v.spritesCollide(ss) {
		v.status |= StatusCollision
	}
	if _, fifth := v.spriteLines(ss); fifth >= 0 && v.status&StatusFifth == 0 {
		v.status = v.status&^0x1F | StatusFifth | byte(fifth)
	}
	v.status |= StatusFrame
	return v.InterruptsEnabled()
}

// Table base addresses, from the registers.
func (v *VDP) NameBase() int       { return int(v.Reg[2]&0x0F) << 10 }
func (v *VDP) ColourBase() int     { return int(v.Reg[3]) << 6 }
func (v *VDP) PatternBase() int    { return int(v.Reg[4]&0x07) << 11 }
func (v *VDP) SpriteAttrBase() int { return int(v.Reg[5]&0x7F) << 7 }
func (v *VDP) SpriteGenBase() int  { return int(v.Reg[6]&0x07) << 11 }

// Screen modes.
const (
	Graphics1 = iota
	Graphics2
	Text
	Multicolour
)

// Mode returns the screen mode registers 0 and 1 select.
func (v *VDP) Mode() int {
	switch {
	case v.Reg[0]&0x02 != 0:
		return Graphics2
	case v.Reg[1]&0x10 != 0:
		return Text
	case v.Reg[1]&0x08 != 0:
		return Multicolour
	}
	return Graphics1
}

// Sprite is one displayed sprite: its top-left corner on screen, pattern
// number and colour.
type Sprite struct {
	X, Y, Pattern int
	Colour        byte
}

// Sprites returns the sprites the chip displays, in priority order: the
// attribute table up to the first Y of SpriteListEnd.
func (v *VDP) Sprites() []Sprite {
	var out []Sprite
	base := v.SpriteAttrBase()
	for i := range 32 {
		a := v.VRAM[base+i*4 : base+i*4+4]
		if a[0] == SpriteListEnd {
			break
		}
		y := int(a[0]) + 1 // the chip draws a sprite one line below its Y
		if y > 0xE0 {
			y -= 256 // partly off the top
		}
		x := int(a[1])
		if a[3]&0x80 != 0 { // early clock
			x -= 32
		}
		p := int(a[2])
		if v.Reg[1]&Reg1Size16 != 0 {
			p &^= 3
		}
		out = append(out, Sprite{X: x, Y: y, Pattern: p, Colour: a[3] & 0x0F})
	}
	return out
}

func (v *VDP) spriteSize() int {
	if v.Reg[1]&Reg1Size16 != 0 {
		return 16
	}
	return 8
}

// spriteExtent is a sprite's size on screen.
func (v *VDP) spriteExtent() int {
	n := v.spriteSize()
	if v.Reg[1]&Reg1Magnify != 0 {
		n *= 2
	}
	return n
}

// spritePixel reports whether pixel (px, py) of sprite s is set.
func (v *VDP) spritePixel(s Sprite, px, py int) bool {
	if v.Reg[1]&Reg1Magnify != 0 {
		px, py = px/2, py/2
	}
	n := s.Pattern + (px/8)*2 + py/8
	if v.spriteSize() == 8 {
		n = s.Pattern
	}
	b := v.VRAM[v.SpriteGenBase()+n*8+py%8]
	return b&(0x80>>(px%8)) != 0
}

// spriteLines works out which lines of each sprite the chip shows: on
// each line, only the first four sprites that cover it. fifth is the
// number of the first sprite left out, on the topmost line with one, or
// -1.
func (v *VDP) spriteLines(ss []Sprite) (shown [][Height]bool, fifth int) {
	shown = make([][Height]bool, len(ss))
	ext := v.spriteExtent()
	fifth = -1
	for y := range Height {
		n := 0
		for i, s := range ss {
			if y < s.Y || y >= s.Y+ext {
				continue
			}
			if n == 4 {
				if fifth < 0 {
					fifth = i
				}
				break
			}
			shown[i][y] = true
			n++
		}
	}
	return shown, fifth
}

// spritesCollide reports whether two shown sprites have pixels in the same
// place. Transparent sprites collide too, as on the chip.
func (v *VDP) spritesCollide(ss []Sprite) bool {
	var seen [Height][Width]bool
	ext := v.spriteExtent()
	shown, _ := v.spriteLines(ss)
	for i, s := range ss {
		for py := range ext {
			for px := range ext {
				x, y := s.X+px, s.Y+py
				if x < 0 || x >= Width || y < 0 || y >= Height || !shown[i][y] || !v.spritePixel(s, px, py) {
					continue
				}
				if seen[y][x] {
					return true
				}
				seen[y][x] = true
			}
		}
	}
	return false
}

// tileRow returns the pattern and colour bytes of row row of tile n, in
// tile row ty. In Graphics II each third of the screen has its own 256
// patterns, and a colour byte for each pattern row; registers 3 and 4
// mask the table addresses.
func (v *VDP) tileRow(mode, ty, n, row int) (bits, colour byte) {
	if mode == Graphics1 {
		return v.VRAM[v.PatternBase()+n*8+row], v.VRAM[v.ColourBase()+n/8]
	}
	i := ((ty/8)*256+n)*8 + row
	pattern := int(v.Reg[4]&0x04)<<11 | i&(int(v.Reg[4]&0x03)<<11|0x7FF)
	col := int(v.Reg[3]&0x80)<<6 | i&(int(v.Reg[3]&0x7F)<<6|0x3F)
	return v.VRAM[pattern], v.VRAM[col]
}

// Palette is the TMS9918A's 16 colours. Colour 0 is transparent: it shows
// the backdrop.
var Palette = [16]color.RGBA{
	{0x00, 0x00, 0x00, 0xFF}, {0x00, 0x00, 0x00, 0xFF}, {0x21, 0xC8, 0x42, 0xFF}, {0x5E, 0xDC, 0x78, 0xFF},
	{0x54, 0x55, 0xED, 0xFF}, {0x7D, 0x76, 0xFC, 0xFF}, {0xD4, 0x52, 0x4D, 0xFF}, {0x42, 0xEB, 0xF5, 0xFF},
	{0xFC, 0x55, 0x54, 0xFF}, {0xFF, 0x79, 0x78, 0xFF}, {0xD4, 0xC1, 0x54, 0xFF}, {0xE6, 0xCE, 0x80, 0xFF},
	{0x21, 0xB0, 0x3B, 0xFF}, {0xC9, 0x5B, 0xBA, 0xFF}, {0xCC, 0xCC, 0xCC, 0xFF}, {0xFF, 0xFF, 0xFF, 0xFF},
}

// Render draws the screen into pix: Width x Height pixels, 4 bytes each
// (R, G, B, A).
func (v *VDP) Render(pix []byte) {
	backdrop := v.Reg[7] & 0x0F
	colour := func(c byte) color.RGBA {
		if c == 0 {
			c = backdrop
		}
		return Palette[c]
	}
	set := func(x, y int, c color.RGBA) {
		o := (y*Width + x) * 4
		pix[o], pix[o+1], pix[o+2], pix[o+3] = c.R, c.G, c.B, 0xFF
	}
	if v.Reg[1]&Reg1Display == 0 { // blanked: only the backdrop
		for y := range Height {
			for x := range Width {
				set(x, y, colour(0))
			}
		}
		return
	}

	mode := v.Mode()
	names := v.NameBase()
	for ty := range 24 {
		for tx := range 32 {
			n := int(v.VRAM[names+ty*32+tx])
			for row := range 8 {
				bits, c := byte(0), byte(0)
				if mode == Graphics1 || mode == Graphics2 {
					bits, c = v.tileRow(mode, ty, n, row)
				}
				fg, bg := colour(c>>4), colour(c&0x0F)
				for col := range 8 {
					if bits&(0x80>>col) != 0 {
						set(tx*8+col, ty*8+row, fg)
					} else {
						set(tx*8+col, ty*8+row, bg)
					}
				}
			}
		}
	}

	// Lowest priority first, so sprite 0 ends up on top.
	ss := v.Sprites()
	shown, _ := v.spriteLines(ss)
	ext := v.spriteExtent()
	for i := len(ss) - 1; i >= 0; i-- {
		s := ss[i]
		if s.Colour == 0 {
			continue
		}
		for y := range ext {
			for x := range ext {
				sx, sy := s.X+x, s.Y+y
				if sx < 0 || sx >= Width || sy < 0 || sy >= Height || !shown[i][sy] || !v.spritePixel(s, x, y) {
					continue
				}
				set(sx, sy, Palette[s.Colour])
			}
		}
	}
}
