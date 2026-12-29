package modern

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"jumpman/internal/screen"
)

// Level 25's curtain, which hides the level until the player has been there:
// what's shown of the level is whole cells, taken off around them. And the
// guards that lurk behind it when they've lives enough, which stand still and
// look at them.

// The curtain's cells, in pixels: 4 of the Atari's clocks by 2 lines.
const (
	cellWide     = 6
	cellHigh     = 2
	curtainLeft  = 8
	curtainCells = 40
	curtainRows  = screen.PlayHeight / cellHigh
)

type curtain struct {
	cells [curtainRows][curtainCells]bool
	there [curtainRows][curtainCells]float64 // moving smoothly, 0 to 1
	img   *ebiten.Image
	pix   []byte
}

// hangs reports whether there's any of it.
func (c *curtain) hangs() bool {
	for _, row := range c.cells {
		for _, on := range row {
			if on {
				return true
			}
		}
	}
	return false
}

// covers reports whether it covers the pixel at x, y.
func (c *curtain) covers(x, y int) bool {
	if x < curtainLeft || x >= curtainLeft+curtainCells*cellWide || y < 0 || y >= screen.PlayHeight {
		return false
	}
	return c.cells[y/cellHigh][(x-curtainLeft)/cellWide]
}

// read finds the curtain in b, and what the level is made of where there's
// none. The curtain is in the ladders' colour: a ladder's rung can fill a cell,
// but not two side by side, nor one over the other.
func (c *curtain) read(b *screen.Bitmap) *level {
	var full [curtainRows][curtainCells]bool
	for r := range full {
		for n := range full[r] {
			full[r][n] = true
			for y := r * cellHigh; y < (r+1)*cellHigh; y++ {
				for x := range cellWide {
					full[r][n] = full[r][n] && b[y][curtainLeft+n*cellWide+x] == pixelLadder
				}
			}
		}
	}
	on := func(r, n int) bool {
		return r >= 0 && r < curtainRows && n >= 0 && n < curtainCells && full[r][n]
	}
	open := *b
	for r := range full {
		for n := range full[r] {
			c.cells[r][n] = full[r][n] && (on(r-1, n) || on(r+1, n) || on(r, n-1) || on(r, n+1))
			if !c.cells[r][n] {
				continue
			}
			for y := r * cellHigh; y < (r+1)*cellHigh; y++ {
				clear(open[y][curtainLeft+n*cellWide:][:cellWide])
			}
		}
	}
	// A ladder of which one rail shows, the other covered, is one.
	seen := open
	for y := range seen {
		is := func(x int) bool { return x >= 0 && x < screen.Width && seen[y][x] == pixelLadder }
		put := func(x int) {
			for dx := range 2 {
				open[y][x+dx] = pixelLadder
			}
		}
		for x := range screen.Width - 1 {
			if !is(x) || !is(x+1) {
				continue
			}
			if !is(x-1) && c.covers(x+railGap, y) && c.covers(x+railGap+1, y) {
				put(x + railGap)
			}
			if !is(x+2) && c.covers(x-railGap, y) && c.covers(x-railGap+1, y) {
				put(x - railGap)
			}
		}
	}
	c.dropRopes(&open)
	l := readPixels(&open)
	whole := l.Bombs[:0]
	for _, p := range l.Bombs { // one half covered isn't where it seems
		covered := false
		for y := int(p.Y) - 3; y < int(p.Y)+3; y++ {
			for x := int(p.X) - 3; x < int(p.X)+3; x++ {
				covered = covered || c.covers(x, y)
			}
		}
		if !covered {
			whole = append(whole, p)
		}
	}
	l.Bombs = whole
	return l
}

// dropRopes takes out of b what shows of a rope up that's half covered, whose
// turns would be read as pieces of girder: 2 lines there and 2 not, more often
// than a girder's holes have it.
func (c *curtain) dropRopes(b *screen.Bitmap) {
	const least = 10 // lines
	for x := range screen.Width {
		half := func(y int) bool {
			for dx := -3; dx <= 3; dx++ {
				if c.covers(x+dx, y) {
					return true
				}
			}
			return false
		}
		is := func(y int) bool { return y < screen.PlayHeight && b[y][x] == pixelGirder }
		for y := 0; y < screen.PlayHeight; y++ {
			if !is(y) {
				continue
			}
			end := y
			for is(end) && is(end+1) && !is(end+2) {
				end += 2
				if !is(end+1) && is(end+2) {
					end += 2
				}
			}
			if end-y >= least {
				for ; y < end; y++ {
					if half(y) {
						b[y][x] = 0
					}
				}
			}
			for is(y) {
				y++
			}
		}
	}
}

// showUncovered shows a bomb taken from old. All else that changes is only
// uncovered.
func (k *Look) showUncovered(old *level) {
	if k.sinceTaken > 2 {
		return
	}
	for _, b := range old.Bombs {
		there := false
		for _, n := range k.level.Bombs {
			there = there || n == b
		}
		if !there {
			k.bombAt = b
			k.fx.bombTaken(b)
		}
	}
}

func (k *Look) updateCurtain() {
	c := &k.curtain
	for r := range c.cells {
		for n, on := range c.cells[r] {
			t := &c.there[r][n]
			if on {
				*t = min(1, *t+0.2)
				continue
			}
			if *t > 0.9 && between(0, 1) < 0.12 { // it's drawn aside
				at := point{curtainLeft + (float64(n)+0.5)*cellWide, (float64(r) + 0.5) * cellHigh}
				away := at.sub(k.player.add(point{0, -5}))
				k.fx.add(particle{At: at, V: away.mul(between(0.01, 0.05)), Colour: k.theme.Ladder.mul(between(0.4, 0.9)),
					Size: between(0.2, 0.45), Life: between(14, 34), Drag: 0.96})
			}
			*t = max(0, *t-0.075)
		}
	}
}

// open is how much of what's in the box from at, wide by high, isn't covered.
func (c *curtain) open(at point, wide, high int) float64 {
	n, all := 0.0, 0.0
	for y := int(at.Y); y < int(at.Y)+high; y += cellHigh {
		for x := int(at.X); x < int(at.X)+wide; x += cellWide / 2 {
			all++
			if r, i := y/cellHigh, (x-curtainLeft)/cellWide; r >= 0 && r < curtainRows && i >= 0 && i < curtainCells {
				n += 1 - c.there[r][i]
			}
		}
	}
	return n / all
}

func (k *Look) drawCurtain(front, shine canvas) {
	c, l := &k.curtain, &k.layers
	if !c.hangs() && c.there == ([curtainRows][curtainCells]float64{}) {
		return
	}
	k.glows.draw(shine, k.glow) // what shines so far is behind it
	// Its own cells and one more all round.
	const w, h = curtainCells + 2, curtainRows + 2
	if c.img == nil {
		c.img, c.pix = ebiten.NewImage(w, h), make([]byte, w*h*4)
	}
	for r := range h {
		for n := range w { // all round, as the cells beside it
			i := (r*w + n) * 4
			v := byte(255 * c.there[max(0, min(curtainRows-1, r-1))][max(0, min(curtainCells-1, n-1))])
			c.pix[i], c.pix[i+1], c.pix[i+2], c.pix[i+3] = v, v, v, v
		}
	}
	c.img.WritePixels(c.pix)
	// scene is free until the layers are put together.
	l.scene.Clear()
	o := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	o.GeoM.Translate(-1, -1)
	o.GeoM.Scale(cellWide*l.scale, cellHigh*l.scale)
	o.GeoM.Translate(curtainLeft*l.scale, 0)
	l.scene.DrawImage(c.img, o)
	for i, dst := range []*ebiten.Image{front.img, shine.img} {
		o := &ebiten.DrawRectShaderOptions{Uniforms: map[string]any{
			"Time": float32(k.time), "Scale": float32(l.scale), "Colour": k.theme.Ladder.vec(),
			"Power": float32(max(0, k.power)), "Shine": float32(i),
		}}
		o.Images[0] = l.scene
		dst.DrawRectShader(l.size.X, l.size.Y, k.shaders["curtain"], o)
	}
}

// guard is one of them, drawn over the level (Screen.Overlay).
type guard struct {
	At     point // its picture's top left
	Left   bool  // the way it looks
	Facing float64
	Heat   float64
	Seen   float64
}

const (
	overlayGuard = 9
	guardWide    = 12
	guardHigh    = 10
)

// readGuards finds the guards. A picture's first line starts 3 pixels in, and
// its third has a third pixel only when it looks right.
func readGuards(b *screen.Bitmap) (gs []guard) {
	if b == nil {
		return nil
	}
	for y := range b {
		for x := range b[y] {
			if b[y][x] != overlayGuard {
				continue
			}
			known := false
			for _, g := range gs {
				known = known || float64(y) < g.At.Y+guardHigh && float64(x) >= g.At.X && float64(x) < g.At.X+guardWide
			}
			if !known && x >= 3 && y+2 < screen.PlayHeight {
				gs = append(gs, guard{At: point{float64(x - 3), float64(y)}, Left: b[y+2][x-1] != overlayGuard})
			}
		}
	}
	return gs
}

func (k *Look) updateGuards(s *screen.Screen) {
	k.guardsBehind = s.OverlayBehind
	var gs []guard
	if hasHazard(k.cartLevel, "guards") {
		gs = readGuards(s.Overlay)
	}
	for i := range gs {
		g := &gs[i]
		want := 1.0
		if g.Left {
			want = -1
		}
		g.Facing = want
		for _, o := range k.guards {
			if o.At == g.At {
				g.Facing, g.Heat, g.Seen = o.Facing+(want-o.Facing)*0.12, o.Heat*0.95, o.Seen
			}
		}
		seen := 1.0
		if s.OverlayBehind {
			seen = k.curtain.open(g.At, guardWide, guardHigh)
		}
		if seen > 0.5 && g.Seen <= 0.5 { // found
			g.Heat = 1
			k.fx.flash(g.middle(), lights[overlayGuard], 60, 26)
		}
		g.Seen = seen
	}
	k.guards = gs
}

func (g *guard) middle() point { return g.At.add(point{guardWide / 2, guardHigh / 2}) }

// atGuard is the guard that a player whose feet are at p is at, if any.
func (k *Look) atGuard(p point) *guard {
	for i := range k.guards {
		g := &k.guards[i]
		if d := p.add(point{0, -5}).sub(g.middle()); math.Abs(d.X) < 12 && math.Abs(d.Y) < 12 {
			return g
		}
	}
	return nil
}

// drawGuards draws them as the original's faces: a round head and its two
// eyes, which follow the player.
func (k *Look) drawGuards(front, shine canvas) {
	c, white := lights[overlayGuard], rgb{1, 1, 1}
	for i := range k.guards {
		g := &k.guards[i]
		m := g.middle().add(point{0, 0.35 * math.Sin(k.time*2+float64(i)*2)})
		front.circle(m, 5.5, robotDark.opaque())
		front.circle(m, 5.1, rgb{0.07, 0.03, 0.04}.mix(c, 0.10).opaque())
		front.circle(m.add(point{-1.2, -1.8}), 2.2, rgb{0.11, 0.05, 0.06}.mix(c, 0.14).opaque())
		beat := 0.5 + 0.5*math.Sin(k.time*4+float64(i))
		shine.ring(m, 5.1, 0.5, c.mul(0.62+0.18*beat+0.3*g.Heat).opaque())
		// Spikes round it, which turn.
		for n := range 8 {
			sin, cos := math.Sincos(float64(n)*math.Pi/4 + k.time*0.7)
			d := point{cos, sin}
			front.line(m.add(d.mul(5.2)), m.add(d.mul(6.2)), 1.0, robotDark.mix(c, 0.4).opaque())
			shine.circle(m.add(d.mul(6.4)), 0.35, c.mul(0.8).opaque())
		}
		// The face, turned the way it looks, and up or down to him.
		look := point{1.5 * g.Facing, 0}
		if k.figure.Shown {
			look.Y = max(-1, min(1, (k.figure.At.Y-5-m.Y)/40))
		}
		blink := 1.0
		if math.Mod(k.time+float64(i)*1.3, 3.1) < 0.12 {
			blink = 0.15
		}
		for _, side := range []float64{-1, 1} {
			eye := m.add(look).add(point{side * 1.75, -0.9})
			front.circle(eye, 1.35, robotDark.opaque())
			shine.line(eye.add(point{-side * 0.6, 0.4 * blink}), eye.add(point{side * 0.6, -0.5 * blink}), 1.2*blink+0.1, c.mix(white, 0.35).mul(0.75).opaque())
			shine.circle(eye.add(look.mul(0.2)), 0.5*blink, white.opaque())
			k.glows.round(shine, eye, 2.8, c.mul((0.30+0.3*g.Heat)*g.Seen))
		}
		var mouth []point // teeth
		for n := range 7 {
			mouth = append(mouth, m.add(point{look.X + (float64(n)-3)*0.8, 2.2 + 0.7*float64(n%2)}))
		}
		front.path(mouth, 1.3, robotDark.opaque())
		shine.path(mouth, 0.4, c.mix(white, 0.3).mul(0.85).opaque())
		k.glows.round(shine, m, 11, c.mul((0.06+0.03*beat+0.2*g.Heat)*g.Seen))
	}
}

func (k *Look) guardLights(light func(at point, c rgb, radius float64)) {
	for i := range k.guards {
		g := &k.guards[i]
		if g.Seen > 0 {
			light(g.middle(), lights[overlayGuard].mul((0.30+0.4*g.Heat)*g.Seen), 44)
		}
	}
}
