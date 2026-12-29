package modern

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// rgb is a colour, 0 to 1. Particles' can go over: they add up.
type rgb struct{ R, G, B float64 }

func (c rgb) mul(k float64) rgb { return rgb{c.R * k, c.G * k, c.B * k} }
func (c rgb) mix(d rgb, k float64) rgb {
	return rgb{c.R + (d.R-c.R)*k, c.G + (d.G-c.G)*k, c.B + (d.B-c.B)*k}
}

func (c rgb) opaque() color.Color { return c.alpha(1) }

// alpha is c at opacity a.
func (c rgb) alpha(a float64) color.Color {
	ch := func(v float64) uint16 { return uint16(max(0, min(1, v)) * a * 0xFFFF) }
	return color.RGBA64{ch(c.R), ch(c.G), ch(c.B), uint16(a * 0xFFFF)}
}

func (c rgb) vec() []float32 { return []float32{float32(c.R), float32(c.G), float32(c.B)} }

// canvas draws on an image in game pixels.
type canvas struct {
	img   *ebiten.Image
	scale float64
	fade  float64 // how much of what's drawn on it is left out, 0 to 1
}

func (c canvas) f(v float64) float32 { return float32(v * c.scale) }

// faded is col as much as c shows of it.
func (c canvas) faded(col color.Color) color.Color {
	if c.fade == 0 {
		return col
	}
	r, g, b, a := col.RGBA()
	ch := func(v uint32) uint16 { return uint16(float64(v) * max(0, 1-c.fade)) }
	return color.RGBA64{ch(r), ch(g), ch(b), ch(a)}
}

func (c canvas) line(a, b point, width float64, col color.Color) {
	c.path([]point{a, b}, width, col)
}

// path strokes a line through ps, its ends and corners round.
func (c canvas) path(ps []point, width float64, col color.Color) {
	var p vector.Path
	p.MoveTo(c.f(ps[0].X), c.f(ps[0].Y))
	for _, q := range ps[1:] {
		p.LineTo(c.f(q.X), c.f(q.Y))
	}
	o := &vector.DrawPathOptions{AntiAlias: true}
	o.ColorScale.ScaleWithColor(c.faded(col))
	vector.StrokePath(c.img, &p, &vector.StrokeOptions{Width: c.f(width), LineCap: vector.LineCapRound, LineJoin: vector.LineJoinRound}, o)
}

func (c canvas) polygon(ps []point, col color.Color) {
	var p vector.Path
	p.MoveTo(c.f(ps[0].X), c.f(ps[0].Y))
	for _, q := range ps[1:] {
		p.LineTo(c.f(q.X), c.f(q.Y))
	}
	p.Close()
	o := &vector.DrawPathOptions{AntiAlias: true}
	o.ColorScale.ScaleWithColor(c.faded(col))
	vector.FillPath(c.img, &p, &vector.FillOptions{}, o)
}

// shape fills outlines, but the holes among them.
func (c canvas) shape(outlines [][]point, col color.Color) {
	var p vector.Path
	for _, ps := range outlines {
		p.MoveTo(c.f(ps[0].X), c.f(ps[0].Y))
		for _, q := range ps[1:] {
			p.LineTo(c.f(q.X), c.f(q.Y))
		}
		p.Close()
	}
	o := &vector.DrawPathOptions{AntiAlias: true}
	o.ColorScale.ScaleWithColor(c.faded(col))
	vector.FillPath(c.img, &p, &vector.FillOptions{FillRule: vector.FillRuleEvenOdd}, o)
}

func (c canvas) circle(at point, r float64, col color.Color) {
	vector.FillCircle(c.img, c.f(at.X), c.f(at.Y), c.f(r), c.faded(col), true)
}

func (c canvas) ring(at point, r, width float64, col color.Color) {
	vector.StrokeCircle(c.img, c.f(at.X), c.f(at.Y), c.f(r), c.f(width), c.faded(col), true)
}

// glows are soft spots of light, drawn together, adding to what's there.
type glows struct {
	vertices []ebiten.Vertex
	indices  []uint32
}

const glowSize = 64

// newGlow is the image of a soft spot.
func newGlow() *ebiten.Image {
	pix := make([]byte, glowSize*glowSize*4)
	for y := range glowSize {
		for x := range glowSize {
			dx, dy := (float64(x)+0.5)/glowSize*2-1, (float64(y)+0.5)/glowSize*2-1
			v := math.Max(0, 1-math.Hypot(dx, dy))
			b := byte(255 * v * v * (3 - 2*v))
			for i := range 4 {
				pix[(y*glowSize+x)*4+i] = b
			}
		}
	}
	img := ebiten.NewImage(glowSize, glowSize)
	img.WritePixels(pix)
	return img
}

// spot adds a spot at at, reaching along either way and across.
func (g *glows) spot(c canvas, at, along point, across float64, col rgb) {
	if c.fade > 0 {
		col = col.mul(max(0, 1-c.fade))
	}
	l := along.len()
	side := point{0, across}
	if l > 0 {
		side = point{-along.Y / l * across, along.X / l * across}
	}
	n := uint32(len(g.vertices))
	for _, k := range [4][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		p := at.add(along.mul(k[0])).add(side.mul(k[1]))
		g.vertices = append(g.vertices, ebiten.Vertex{DstX: c.f(p.X), DstY: c.f(p.Y),
			SrcX: float32((k[0] + 1) / 2 * glowSize), SrcY: float32((k[1] + 1) / 2 * glowSize),
			ColorR: float32(col.R), ColorG: float32(col.G), ColorB: float32(col.B), ColorA: 1})
	}
	g.indices = append(g.indices, n, n+1, n+2, n, n+2, n+3)
}

func (g *glows) round(c canvas, at point, r float64, col rgb) { g.spot(c, at, point{r, 0}, r, col) }

func (g *glows) draw(c canvas, glow *ebiten.Image) {
	if len(g.indices) > 0 {
		c.img.DrawTriangles32(g.vertices, g.indices, glow, &ebiten.DrawTrianglesOptions{
			Filter: ebiten.FilterLinear, Blend: ebiten.BlendLighter})
	}
	g.vertices, g.indices = g.vertices[:0], g.indices[:0]
}
