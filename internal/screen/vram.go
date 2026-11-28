package screen

// Where the tables are in the chip's VRAM, as the game lays it out. The
// 128 bytes after the sprite attributes are unused.
const (
	PatternsAddr       = 0x0000
	PlayNamesAddr      = 0x1800
	SpritesAddr        = 0x1B00
	TextNamesAddr      = 0x1C00
	TextColoursAddr    = 0x1F00
	ColoursAddr        = 0x2000
	SpritePatternsAddr = 0x3800
	VRAMSize           = 0x4000
)

// VRAM is the chip's 16 KB as the screen fills it.
func (s *Screen) VRAM() []byte {
	v := make([]byte, VRAMSize)
	for i := range 3 {
		copy(v[PatternsAddr+i*len(Table{}):], s.Patterns[i][:])
		copy(v[ColoursAddr+i*len(Table{}):], s.Colours[i][:])
	}
	copy(v[PlayNamesAddr:], s.PlayNames[:])
	for i, sp := range s.Sprites {
		copy(v[SpritesAddr+i*4:], []byte{sp.Y, sp.X, sp.Pattern, sp.Colour})
	}
	copy(v[TextNamesAddr:], s.TextNames[:])
	for i, c := range s.TextColours {
		copy(v[TextColoursAddr+i*len(c):], c[:])
	}
	copy(v[SpritePatternsAddr:], s.SpritePatterns[:])
	return v
}

// NameAddr, ColourAddr and PatternAddr are the addresses of the tables on
// show.
func (s *Screen) NameAddr() int {
	if s.UseTextNames {
		return TextNamesAddr
	}
	return PlayNamesAddr
}

func (s *Screen) ColourAddr() int {
	if s.Mode == Text && s.ColourSet >= 0 {
		return TextColoursAddr + s.ColourSet*len(s.TextColours[0])
	}
	return ColoursAddr
}

func (s *Screen) PatternAddr() int { return PatternsAddr }

// Registers are the chip's 8 registers, as the screen sets them.
func (s *Screen) Registers() [8]byte {
	var r [8]byte
	r[1] = 0x80 // 16 KB of VRAM
	for _, b := range []struct {
		on  bool
		bit byte
	}{{s.On, 0x40}, {s.Interrupts, 0x20}, {s.BigSprites, 0x02}} {
		if b.on {
			r[1] |= b.bit
		}
	}
	r[2] = byte(s.NameAddr() >> 10)
	if s.Mode == Play {
		// Graphics II: the colour and pattern tables cover the whole
		// screen, at $2000 and $0000.
		r[0] = 0x02
		r[3], r[4] = 0xFF, 0x03
	} else {
		r[3], r[4] = byte(s.ColourAddr()>>6), byte(s.PatternAddr()>>11)
	}
	r[5] = byte(SpritesAddr >> 7)
	r[6] = byte(SpritePatternsAddr >> 11)
	r[7] = s.Backdrop
	return r
}
