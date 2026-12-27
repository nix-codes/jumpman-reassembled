package screen

import "testing"

// pixelAt is the colour Render draws at (x, y).
func pixelAt(s *Screen, x, y int) [3]byte {
	pix := make([]byte, Width*Height*4)
	s.Render(pix)
	o := (y*Width + x) * 4
	return [3]byte{pix[o], pix[o+1], pix[o+2]}
}

func rgb(c byte) [3]byte { p := Palette[c]; return [3]byte{p.R, p.G, p.B} }

// TestPixels: the play area's pixels are drawn over the tiles, 0 letting
// the tile show; not on a text screen, and Reset takes them away.
func TestPixels(t *testing.T) {
	var s Screen
	s.Reset()
	s.Mode, s.On = Play, true
	s.Colours[0].Tile(0)[0] = 0x44 // tile 0's top row: dark blue
	var b Bitmap
	b[0][1] = 8
	s.Pixels = &b
	if got := pixelAt(&s, 1, 0); got != rgb(8) {
		t.Errorf("a red pixel shows %v", got)
	}
	if got := pixelAt(&s, 0, 0); got != rgb(4) {
		t.Errorf("a pixel of colour 0 shows %v, not the tile beneath", got)
	}
	s.PixelColours = &[16]byte{8: 5}
	if got := pixelAt(&s, 1, 0); got != rgb(5) {
		t.Errorf("red shown as light blue shows %v", got)
	}
	s.UseTextNames = true
	if got := pixelAt(&s, 1, 0); got != rgb(4) {
		t.Errorf("the text screen shows the pixels: %v", got)
	}
	s.Reset()
	if s.Pixels != nil || s.PixelColours != nil {
		t.Error("Reset keeps the pixels")
	}
}

// TestUp: Up shows the tiles and the pixels that many lines higher, the
// status panel too, but not the sprites; the last line goes on below. Reset
// puts them back.
func TestUp(t *testing.T) {
	var s Screen
	s.Reset()
	s.Mode, s.On = Play, true
	for y := range 8 { // tile 0: a colour a line, at the top and in the panel
		s.Colours[0].Tile(0)[y] = byte(y+2) * 0x11
		s.Colours[2].Tile(0)[y] = byte(y+2) * 0x11
	}
	var b Bitmap
	b[10][5] = 15
	s.Pixels = &b
	s.SpritePatterns.Tile(1)[0] = 0x80
	s.Sprites[0] = Sprite{Y: 19, X: 50, Pattern: 1, Colour: 15}
	s.Sprites[1].Y = SpriteListEnd
	for _, tt := range []struct {
		up, x, y int
		want     byte
	}{
		{0, 0, 0, 2}, {0, 5, 10, 15}, {0, 50, 20, 15}, {0, 0, Height - 1, 9},
		{2, 0, 0, 4}, {2, 5, 8, 15}, {2, 5, 10, 6}, {2, 50, 20, 15}, {2, 50, 18, 6},
		{2, 0, Height - 3, 9}, {2, 0, Height - 2, 9}, {2, 0, Height - 1, 9},
	} {
		s.Up = tt.up
		if got := pixelAt(&s, tt.x, tt.y); got != rgb(tt.want) {
			t.Errorf("up %d: %d, %d shows %v, want colour %d", tt.up, tt.x, tt.y, got, tt.want)
		}
	}
	if s.Reset(); s.Up != 0 {
		t.Error("Reset keeps the screen up")
	}
}

// TestOverlay: Overlay shows over the pixels and under the sprites, where it
// is however high they're shown; behind them, only where they're empty as
// shown. Reset takes it off.
func TestOverlay(t *testing.T) {
	var s Screen
	s.Reset()
	s.Mode, s.On, s.Backdrop = Play, true, 1
	var b, o Bitmap
	b[10][5] = 15
	for y := 7; y < 12; y++ {
		o[y][5] = 5
	}
	s.Pixels, s.Overlay = &b, &o
	s.SpritePatterns.Tile(1)[0] = 0x80
	s.Sprites[0] = Sprite{Y: 6, X: 5, Pattern: 1, Colour: 9} // line 7
	s.Sprites[1].Y = SpriteListEnd
	for _, tt := range []struct {
		up     int
		behind bool
		want   [6]byte // lines 7-12
	}{
		{0, false, [6]byte{9, 5, 5, 5, 5, 1}},
		{2, false, [6]byte{9, 5, 5, 5, 5, 1}},
		{0, true, [6]byte{9, 5, 5, 15, 5, 1}},
		{2, true, [6]byte{9, 15, 5, 5, 5, 1}},
	} {
		s.Up, s.OverlayBehind = tt.up, tt.behind
		for i, want := range tt.want {
			if got := pixelAt(&s, 5, 7+i); got != rgb(want) {
				t.Errorf("up %d, behind %v: line %d shows %v, want colour %d", tt.up, tt.behind, 7+i, got, want)
			}
		}
	}
	if s.Reset(); s.Overlay != nil || s.OverlayBehind {
		t.Error("Reset keeps the overlay")
	}
}

// TestDots: Dots show over the pixels and under the sprites, where they are
// however high the pixels are shown, more than four on a line, and cut at the
// play area's edges. Reset takes them off.
func TestDots(t *testing.T) {
	var s Screen
	s.Reset()
	s.Mode, s.On, s.Backdrop = Play, true, 1
	s.Pixels = new(Bitmap)
	s.Pixels[10][5] = 15
	for x := -2; x < Width; x += 9 {
		s.Dots = append(s.Dots, Dot{X: x, Y: 10, Width: 3, Height: 2, Colour: 13})
	}
	s.Dots = append(s.Dots, Dot{X: 5, Y: 9, Width: 3, Height: 2, Colour: 3}, Dot{X: 5, Y: PlayHeight - 1, Width: 3, Height: 2, Colour: 3}, Dot{X: 300, Y: -40, Width: 3, Height: 2, Colour: 3})
	s.SpritePatterns.Tile(1)[0] = 0x80
	s.Sprites[0] = Sprite{Y: 9, X: 6, Pattern: 1, Colour: 9}
	s.Sprites[1].Y = SpriteListEnd
	for _, s.Up = range []int{0, 2} {
		for _, tt := range []struct {
			x, y int
			want byte
		}{{0, 10, 13}, {0, 11, 13}, {1, 10, 1}, {0, 12, 1}, {5, 10, 3}, {6, 10, 9}, {7, 10, 3}, {9, 11, 13}, {10, 11, 1}, {250, 10, 13}, {5, PlayHeight - 1, 3}} {
			if got := pixelAt(&s, tt.x, tt.y); got != rgb(tt.want) {
				t.Errorf("up %d: %d,%d shows %v, want colour %d", s.Up, tt.x, tt.y, got, tt.want)
			}
		}
	}
	if s.Reset(); s.Dots != nil {
		t.Error("Reset keeps the dots")
	}
}
