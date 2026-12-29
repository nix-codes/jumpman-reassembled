package modern

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// Level 8's letters. Each bomb taken adds one to a panel in the middle of
// the screen, from the bottom up. Here each is a lit sign of its own: the
// bomb's light flies over to it, and it cools from white. At the level's
// end those in their places turn gold, as the original marks them.

// The panel's tiles: one before each letter, and the mark after one that
// scores.
const (
	tilePanel = 0x75
	tileMark  = 0x62
)

var markGlow = rgb{1.0, 0.70, 0.20}

// letter is a letter on the panel.
type letter struct {
	Row, Col int // the letter's own tile
	Char     byte
	Heat     float64 // how new it is, 1 to 0
	Marked   bool
	Gold     float64 // 0 to 1
}

func (l *letter) middle() point { return point{float64(l.Col*8 + 4), float64(l.Row*8 + 4)} }

// onPanel reports whether the tile at i is one of the panel's letters.
func onPanel(names []byte, i int) bool {
	return i/columns < playRows && i%columns > 0 && names[i-1] == tilePanel
}

// updateLetters finds the panel's letters in the tiles.
func (k *Look) updateLetters() {
	was := k.letters
	k.letters = nil
	for i, n := range k.names {
		if !onPanel(k.names[:], i) {
			continue
		}
		l := letter{Row: i / columns, Col: i % columns, Char: n, Heat: 1}
		found := false
		for _, w := range was {
			if w.Row == l.Row && w.Col == l.Col && w.Char == l.Char {
				l, found = w, true
			}
		}
		if !found {
			k.fx.letterCame(k.bombAt, l.middle())
		}
		marked := l.Col+1 < columns && k.names[i+1] == tileMark
		if marked && !l.Marked {
			l.Heat = max(l.Heat, 0.7)
			k.fx.flash(l.middle(), markGlow, 55, 22)
			k.fx.sparks(l.middle(), 14, markGlow, 0.8)
		}
		// The mark goes again once its points are counted, but the letter
		// stays gold.
		l.Marked = marked
		if marked {
			l.Gold = 1
		}
		l.Heat *= 0.96
		k.letters = append(k.letters, l)
	}
}

// letterCame is a letter coming on at at, with the light of the bomb that
// was at from.
func (e *effects) letterCame(from, at point) {
	way := at.sub(from)
	for i := range 40 {
		life := between(16, 44)
		start := from.add(point{between(-3, 3), between(-3, 3)})
		c := bombGlow.mix(hudLetters, float64(i%3)/2)
		e.add(particle{At: start, V: way.mul(1 / life), Colour: c.mul(between(0.6, 1.1)),
			Size: between(0.25, 0.5), Life: life, Streak: 2.5})
	}
	e.flash(at, hudLetters, 60, 40)
}

// glyphs are characters as white images, to be drawn in any colour.
type glyphs struct {
	scale float64
	face  font.Face
	imgs  map[byte]*ebiten.Image
}

// glyphBox is a glyph image's width and height in game pixels, and
// glyphSize the font's size.
const (
	glyphBox  = 12
	glyphSize = 9
)

// free lets go of them.
func (g *glyphs) free() {
	for _, i := range g.imgs {
		i.Deallocate()
	}
	if g.face != nil {
		g.face.Close()
	}
}

func (g *glyphs) get(n byte, scale float64) (*ebiten.Image, error) {
	if g.scale != scale {
		g.free()
		face, err := opentype.NewFace(hudFont(), &opentype.FaceOptions{Size: glyphSize * scale, DPI: 72, Hinting: font.HintingNone})
		if err != nil {
			return nil, err
		}
		*g = glyphs{scale: scale, face: face, imgs: map[byte]*ebiten.Image{}}
	}
	if i := g.imgs[n]; i != nil {
		return i, nil
	}
	side := int(math.Ceil(glyphBox * scale))
	pic := image.NewRGBA(image.Rect(0, 0, side, side))
	d := font.Drawer{Dst: pic, Src: image.NewUniform(color.White), Face: g.face}
	box, _ := d.BoundString(string(rune(n)))
	middle := fixed.I(side) / 2
	d.Dot = fixed.Point26_6{X: middle - (box.Min.X+box.Max.X)/2, Y: middle - (box.Min.Y+box.Max.Y)/2}
	d.DrawString(string(rune(n)))
	img := ebiten.NewImageFromImage(pic)
	g.imgs[n] = img
	return img, nil
}

// drawGlyph draws n into c with its middle at at, adding its light.
func (k *Look) drawGlyph(c canvas, n byte, at point, col rgb) error {
	img, err := k.glyphs.get(n, c.scale)
	if err != nil {
		return err
	}
	o := &ebiten.DrawImageOptions{Blend: ebiten.BlendLighter, Filter: ebiten.FilterLinear}
	half := float64(img.Bounds().Dx()) / 2
	o.GeoM.Translate(at.X*c.scale-half, at.Y*c.scale-half)
	o.ColorScale.Scale(float32(col.R), float32(col.G), float32(col.B), 1)
	c.img.DrawImage(img, o)
	return nil
}

func (k *Look) drawLetters(front, shine canvas) error {
	for i := range k.letters {
		l := &k.letters[i]
		m := l.middle()
		c := hudLetters.mix(markGlow, l.Gold)
		bright := 0.8 + 0.04*math.Sin(k.time*2.1+float64(l.Row)) + 0.5*l.Heat
		// The sign: a dark plate between two rails, as wide as the
		// original's with its edge.
		const wide, high = 6.2, 3.7
		plate := []point{{m.X - wide, m.Y - high}, {m.X + wide, m.Y - high}, {m.X + wide, m.Y + high}, {m.X - wide, m.Y + high}}
		front.polygon(plate, rgb{0.03, 0.05, 0.08}.alpha(0.9))
		for _, x := range []float64{m.X - wide, m.X + wide} {
			front.line(point{x, m.Y - 4}, point{x, m.Y + 4}, 1.3, steel.mul(1.6).opaque())
			shine.line(point{x, m.Y - 3.4}, point{x, m.Y + 3.4}, 0.4, c.mul(0.6*bright).opaque())
		}
		k.glows.spot(shine, m, point{8, 0}, 6, c.mul(0.16*bright+0.35*l.Heat))
		if l.Char > ' ' {
			if err := k.drawGlyph(shine, l.Char, m, c.mix(rgb{1, 1, 1}, 0.8*l.Heat).mul(bright)); err != nil {
				return err
			}
		}
		if l.Marked { // an arrow to it, as the original's
			x := m.X + wide + 2.2 + 0.7*math.Sin(k.time*14)
			shine.path([]point{{x + 2, m.Y - 2.2}, {x, m.Y}, {x + 2, m.Y + 2.2}}, 0.8, markGlow.opaque())
			shine.line(point{x, m.Y}, point{x + 5, m.Y}, 0.8, markGlow.opaque())
		}
	}
	return nil
}

// letterLights calls light for each letter's light.
func (k *Look) letterLights(light func(at point, c rgb, radius float64)) {
	for i := range k.letters {
		l := &k.letters[i]
		light(l.middle(), hudLetters.mix(markGlow, l.Gold).mul(0.14+0.4*l.Heat), 40)
	}
}
