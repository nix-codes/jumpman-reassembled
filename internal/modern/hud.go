package modern

import (
	"image"
	"image/draw"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gomonobold"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"jumpman/internal/data"
	"jumpman/internal/screen"
)

// The status panel, and whatever else the game writes on the play screen:
// the same characters in the same places, in a modern font.

const lifeTile = data.FirstTile // the little man, one a life left

var (
	hudLetters = rgb{0.36, 0.78, 0.86}
	hudDigits  = rgb{1.0, 0.86, 0.58}
)

var hudFont = sync.OnceValue(func() *opentype.Font {
	f, err := opentype.Parse(gomonobold.TTF)
	if err != nil {
		panic(err) // it's built in
	}
	return f
})

type hud struct {
	theme theme
	names screen.Names // what img shows
	size  image.Point
	img   *ebiten.Image
}

// update draws the panel again if what it shows, or its size, changed.
func (h *hud) update(names *screen.Names, size image.Point, scale float64, t *theme) error {
	if h.img != nil && h.theme == *t && h.names == *names && h.size == size {
		return nil
	}
	face, err := opentype.NewFace(hudFont(), &opentype.FaceOptions{Size: 9 * scale, DPI: 72, Hinting: font.HintingNone})
	if err != nil {
		return err
	}
	defer face.Close()
	pic := image.NewRGBA(image.Rectangle{Max: size})
	bar := image.Rect(0, int(screen.PlayHeight*scale), size.X, size.Y)
	draw.Draw(pic, bar, image.NewUniform(t.Panel.opaque()), image.Point{}, draw.Src)
	bar.Max.Y = bar.Min.Y + max(1, int(scale*0.4))
	draw.Draw(pic, bar, image.NewUniform(t.PanelEdge.opaque()), image.Point{}, draw.Src)

	d := font.Drawer{Dst: pic, Face: face}
	for i, n := range names {
		if n <= ' ' || n >= data.FirstTile || onPanel(names[:], i) { // level 8's letters: drawLetters
			continue
		}
		if t.Headquarters && i < playRows*columns { // the tiles the level slides in on
			continue
		}
		c := t.Letters
		if n >= '0' && n <= '9' {
			c = t.Digits
		}
		d.Src = image.NewUniform(c.opaque())
		w := d.MeasureString(string(rune(n)))
		x, y := float64(i%columns*8+4)*scale, float64(i/columns*8+7)*scale
		d.Dot = fixed.Point26_6{X: fixed.Int26_6(x*64) - w/2, Y: fixed.Int26_6(y * 64)}
		d.DrawString(string(rune(n)))
	}
	if h.img == nil || h.size != size {
		if h.img != nil {
			h.img.Deallocate()
		}
		h.img = ebiten.NewImage(size.X, size.Y)
	}
	h.img.WritePixels(pic.Pix)
	h.names, h.size, h.theme = *names, size, *t

	c := canvas{img: h.img, scale: scale}
	for i, n := range names {
		if n == lifeTile && !(t.Headquarters && i < playRows*columns) {
			at := point{float64(i%columns*8 + 4), float64(i/columns*8 + 1)}
			gold := t.Lives.opaque()
			c.circle(at.add(point{0, 1}), 1.1, gold)
			c.line(at.add(point{0, 2.6}), at.add(point{0, 4.2}), 1.3, gold)
			c.path([]point{at.add(point{-2, 1.4}), at.add(point{0, 2.8}), at.add(point{2, 1.4})}, 0.7, gold)
			c.path([]point{at.add(point{-1.5, 6.3}), at.add(point{0, 4.2}), at.add(point{1.5, 6.3})}, 0.8, gold)
		}
	}
	return nil
}
