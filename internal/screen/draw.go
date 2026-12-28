package screen

import "image/color"

// shown is a sprite as the chip shows it: its top-left corner on screen,
// first pattern, and colour.
type shown struct {
	X, Y, Pattern int
	Colour        byte
}

// shownSprites are the sprites the chip shows, in priority order: the
// attribute table up to the first Y of SpriteListEnd.
func (s *Screen) shownSprites() []shown {
	var out []shown
	for _, a := range s.Sprites {
		if a.Y == SpriteListEnd {
			break
		}
		y := int(a.Y) + 1 // the chip draws a sprite one line below its Y
		if y > 0xE0 {
			y -= 256 // partly off the top
		}
		x := int(a.X)
		if a.Colour&EarlyClock != 0 {
			x -= 32
		}
		p := int(a.Pattern)
		if s.BigSprites {
			p &^= 3
		}
		out = append(out, shown{X: x, Y: y, Pattern: p, Colour: a.Colour & 0x0F})
	}
	return out
}

// spriteSize is a sprite's size on screen.
func (s *Screen) spriteSize() int {
	if s.BigSprites {
		return 16
	}
	return 8
}

// spritePixel reports whether pixel (px, py) of sprite sp is set.
func (s *Screen) spritePixel(sp shown, px, py int) bool {
	n := sp.Pattern
	if s.BigSprites {
		n += (px/8)*2 + py/8
	}
	return s.SpritePatterns.Tile(n)[py%8]&(0x80>>(px%8)) != 0
}

// spriteLines works out which lines of each sprite the chip shows: on
// each line, only the first four sprites that cover it. fifth is the
// number of the first sprite left out, on the topmost line with one, or
// -1.
func (s *Screen) spriteLines(ss []shown) (lines [][Height]bool, fifth int) {
	lines = make([][Height]bool, len(ss))
	size := s.spriteSize()
	fifth = -1
	for y := range Height {
		n := 0
		for i, sp := range ss {
			if y < sp.Y || y >= sp.Y+size {
				continue
			}
			if n == 4 {
				if fifth < 0 {
					fifth = i
				}
				break
			}
			lines[i][y] = true
			n++
		}
	}
	return lines, fifth
}

// spritesCollide reports whether two shown sprites have pixels in the same
// place. Transparent sprites collide too, as on the chip.
func (s *Screen) spritesCollide(ss []shown) bool {
	var seen [Height][Width]bool
	size := s.spriteSize()
	lines, _ := s.spriteLines(ss)
	for i, sp := range ss {
		for py := range size {
			for px := range size {
				x, y := sp.X+px, sp.Y+py
				if x < 0 || x >= Width || y < 0 || y >= Height || !lines[i][y] || !s.spritePixel(sp, px, py) {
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

// tileRow is the pattern and colour of row row of tile n, in tile row ty.
func (s *Screen) tileRow(ty, n, row int) (bits, colour byte) {
	if s.Mode == Play {
		third := ty / 8
		return s.Patterns[third].Tile(n)[row], s.Colours[third].Tile(n)[row]
	}
	bits = s.Patterns[0].Tile(n)[row]
	if s.ColourSet < 0 {
		return bits, s.Colours[0][n/8]
	}
	return bits, s.TextColours[s.ColourSet][n/8]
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
func (s *Screen) Render(pix []byte) {
	backdrop := s.Backdrop & 0x0F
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
	if !s.On { // blanked: only the backdrop
		for y := range Height {
			for x := range Width {
				set(x, y, colour(0))
			}
		}
		return
	}

	names := s.Names()
	for ty := range 24 {
		for tx := range 32 {
			n := int(names[ty*32+tx])
			for row := range 8 {
				bits, c := s.tileRow(ty, n, row)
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

	shown := func(c byte) byte { return c }
	if s.PixelColours != nil {
		shown = func(c byte) byte { return s.PixelColours[c] }
	}
	inPixels := s.Pixels != nil && s.Mode == Play && !s.UseTextNames
	if inPixels {
		line := func(y int, colours *[Width]byte) {
			for x, c := range colours {
				if c != 0 {
					set(x, y, Palette[shown(c&0x0F)&0x0F])
				}
			}
		}
		for y := range s.Pixels {
			line(y, &s.Pixels[y])
		}
		if s.Panel != nil {
			for y := range s.Panel {
				line(PlayHeight+y, &s.Panel[y])
			}
		}
	}

	if s.Up > 0 {
		const line = Width * 4
		copy(pix, pix[s.Up*line:Height*line])
		for y := Height - s.Up; y < Height; y++ { // what's below goes on as the last line
			copy(pix[y*line:], pix[(Height-1-s.Up)*line:(Height-s.Up)*line])
		}
	}

	covered := func(x, y int) bool { // by Pixels, as they're shown
		y += s.Up
		return inPixels && y < PlayHeight && s.Pixels[y][x] != 0
	}
	if s.Overlay != nil && inPixels {
		for y := range PlayHeight {
			for x, c := range s.Overlay[y] {
				if c != 0 && !(s.OverlayBehind && covered(x, y)) {
					set(x, y, Palette[shown(c&0x0F)&0x0F])
				}
			}
		}
	}

	if inPixels {
		for _, d := range s.Dots {
			for y := max(d.Y, 0); y < min(d.Y+d.Height, PlayHeight); y++ {
				for x := max(d.X, 0); x < min(d.X+d.Width, Width); x++ {
					set(x, y, Palette[d.Colour&0x0F])
				}
			}
		}
	}

	// Lowest priority first, so sprite 0 ends up on top.
	ss := s.shownSprites()
	lines, _ := s.spriteLines(ss)
	size := s.spriteSize()
	for i := len(ss) - 1; i >= 0; i-- {
		sp := ss[i]
		if sp.Colour == 0 {
			continue
		}
		for y := range size {
			for x := range size {
				sx, sy := sp.X+x, sp.Y+y
				if sx < 0 || sx >= Width || sy < 0 || sy >= Height || !lines[i][sy] || !s.spritePixel(sp, x, y) || s.SpritesBehind && covered(sx, sy) {
					continue
				}
				set(sx, sy, Palette[sp.Colour])
			}
		}
	}
}

// TileLine is one pixel line of a tile on show: its pattern byte and its
// colour byte.
type TileLine struct{ Bits, Colour byte }

// PlayLines is the play area as shown, a TileLine for each pixel line of
// each column of tiles.
type PlayLines [PlayHeight][32]TileLine

// PlayLines returns the play area's tile lines as the screen shows them,
// with colour 0 made the backdrop's colour (so they look the same under
// another backdrop). Blanked, it's all backdrop.
func (s *Screen) PlayLines() *PlayLines {
	var l PlayLines
	b := s.Backdrop & 0x0F
	opaque := func(c byte) byte {
		if c>>4 == 0 {
			c |= b << 4
		}
		if c&0x0F == 0 {
			c |= b
		}
		return c
	}
	names := s.Names()
	for y := range PlayHeight {
		for x := range 32 {
			if !s.On {
				l[y][x] = TileLine{0, b<<4 | b}
				continue
			}
			bits, c := s.tileRow(y/8, int(names[y/8*32+x]), y%8)
			l[y][x] = TileLine{bits, opaque(c)}
		}
	}
	return &l
}
