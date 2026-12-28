package game

import (
	"slices"

	"jumpman/internal/font"
	"jumpman/internal/pixel"
	"jumpman/internal/scene"
	"jumpman/internal/screen"
)

// A scene's pixels screen (scene.ModePixels): none of this is in the
// original.

// sceneHues is a hues step going on.
type sceneHues struct {
	*scene.Hues
	step, frames int
}

func (h *sceneHues) show(g *Game) {
	g.Screen.PixelColours[pixel.HexColour(h.Colour)] = byte(pixel.HexColour(h.Shown[h.step : h.step+1]))
}

// scenePixels clears the screen for a scene's pixels.
func (g *Game) scenePixels(backdrop byte, a *sceneAnims) {
	g.clearScreen()
	g.field = nil
	g.pixelScreen()
	g.setBackdrop(backdrop)
	g.Screen.Panel = new(screen.PanelBitmap)
	g.Screen.PixelColours = new([16]byte)
	for c := range g.Screen.PixelColours {
		g.Screen.PixelColours[c] = byte(c)
	}
	a.hues = nil
}

// setPixel sets a pixel of a scene's screen, in the play area or below it.
func (g *Game) setPixel(x, y int, colour byte) {
	if y < screen.PlayHeight {
		g.Screen.Pixels[y][x] = colour
	} else {
		g.Screen.Panel[y-screen.PlayHeight][x] = colour
	}
}

// scenePixelStep runs a step of a pixels screen's own.
func (g *Game) scenePixelStep(st scene.Step, a *sceneAnims) {
	switch {
	case st.Shapes != nil:
		stamps, _ := st.Shapes.Stamps() // checked as the file was read
		for _, s := range stamps {
			pixel.Paint(g.Screen.Pixels, s)
		}
	case st.Fill != nil:
		f := st.Fill
		for y := f.Y; y < f.Y+f.Height; y++ {
			for x := f.X; x < f.X+f.Width; x++ {
				g.setPixel(x, y, byte(f.Colour))
			}
		}
	case st.Print != nil:
		p := st.Print
		chars, _ := scene.Chars(p.Chars)
		for i, ch := range chars {
			for dy, bits := range font.Font[ch] {
				for dx := range 8 {
					if x := p.X + i*p.Step() + dx; bits&(0x80>>dx) != 0 && x < screen.Width {
						g.setPixel(x, p.Y+dy, byte(p.Colour))
					}
				}
			}
		}
	case st.Hues != nil:
		a.hues = slices.DeleteFunc(a.hues, func(h *sceneHues) bool { return h.Colour == st.Hues.Colour })
		h := &sceneHues{Hues: st.Hues, frames: st.Hues.Frames}
		a.hues = append(a.hues, h)
		h.show(g)
	}
}

// huesFrame is a frame of the hues steps going on.
func (a *sceneAnims) huesFrame(g *Game) {
	for _, h := range a.hues {
		if h.frames--; h.frames > 0 {
			continue
		}
		h.frames = h.Frames
		h.step = (h.step + 1) % len(h.Shown)
		h.show(g)
	}
}
