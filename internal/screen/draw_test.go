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
