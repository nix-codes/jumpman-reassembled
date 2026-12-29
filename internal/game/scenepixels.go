package game

import (
	"bytes"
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
func (g *Game) scenePixels(s *scene.Screen, a *sceneAnims) {
	a.endPaths(g)
	a.paths, a.saved = nil, nil
	was := g.field
	if !s.KeepPlayer {
		a.endPlayer(g)
		a.player, a.jolt = nil, scene.Jolt{}
	}
	g.clearScreen()
	g.field = nil
	g.pixelScreen()
	g.setBackdrop(byte(s.Backdrop))
	g.Screen.Panel = new(screen.PanelBitmap)
	g.Screen.PixelColours = new([16]byte)
	for c := range g.Screen.PixelColours {
		g.Screen.PixelColours[c] = byte(c)
	}
	a.hues, a.letters = nil, nil
	g.scene = new(Scene)
	a.touch = new(pixel.Touch)
	if s.KeepPlayer {
		f := *was.(*pixelField)
		f.pix, f.touch = g.Screen.Pixels, a.touch
		g.field = &f
		g.loadSpritePatterns() // the screen's reset took them
		a.drawPlayer(g)
	}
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
	if st.Print != nil {
		g.scene.Texts = append(g.scene.Texts, *st.Print)
	}
	switch {
	case st.Shapes != nil:
		stamps, _ := st.Shapes.Stamps() // checked as the file was read
		for _, s := range stamps {
			pixel.Paint(g.Screen.Pixels, s)
			a.touch.Paint(s)
		}
		g.scene.Shapes = append(g.scene.Shapes, stamps...)
	case st.Fill != nil:
		f := st.Fill
		g.scene.Fills = append(g.scene.Fills, *f)
		for y := f.Y; y < f.Y+f.Height; y++ {
			for x := f.X; x < f.X+f.Width; x++ {
				g.setPixel(x, y, byte(f.Colour))
			}
		}
	case st.Letters != nil:
		a.letters = st.Letters
	case st.Ticker != nil:
		g.sceneTicker(st.Ticker, a)
	case st.Print != nil && st.Print.Letters:
		p := st.Print
		w, h := a.letters.Size()
		for i := range len(p.Chars) {
			for y := range h {
				for x := range w {
					if a.letters.Set(p.Chars[i], x, y) {
						g.setPixel(p.X+i*w+x, p.Y+y, byte(p.Colour))
					}
				}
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
	case st.Player != nil:
		a.startPlayer(g, st.Player)
		for st.Player.Wait && !a.player.done() && g.sceneFrame(a) {
		}
	case st.Poses != nil:
		a.startPoses(g, st.Poses)
	case st.Jolt != nil:
		a.jolt = *st.Jolt
	case st.Lower != nil:
		g.sceneLower(st.Lower, a)
	case st.Hues != nil:
		a.hues = slices.DeleteFunc(a.hues, func(h *sceneHues) bool { return h.Colour == st.Hues.Colour })
		h := &sceneHues{Hues: st.Hues, frames: st.Hues.Frames}
		a.hues = append(a.hues, h)
		h.show(g)
	}
}

// sceneTicker runs a ticker step: each frame the window is drawn again, the
// text further in.
func (g *Game) sceneTicker(t *scene.Ticker, a *sceneAnims) {
	w, h := a.letters.Size()
	var chars, colours []byte
	for _, r := range t.Text {
		chars = append(chars, r.Chars...)
		colours = append(colours, bytes.Repeat([]byte{byte(r.Colour)}, len(r.Chars))...)
	}
	g.scene.startTicker(t, a.letters)
	defer func() { g.scene.Ticker = nil }()
	for n := 1; n <= t.Length(a.letters); n++ {
		g.scene.TickerFrame = n
		for x := range t.Width {
			at := t.In(n) - t.Width + x // in the text
			for y := range h {
				colour := byte(0)
				if at >= 0 && at < len(chars)*w && a.letters.Set(chars[at/w], at%w, y) {
					colour = colours[at/w]
				}
				g.setPixel(t.X+x, t.Y+y, colour)
			}
		}
		if !g.sceneFrame(a) {
			return
		}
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
