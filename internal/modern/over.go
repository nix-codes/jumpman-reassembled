package modern

import (
	"math"
	"math/rand/v2"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"

	"jumpman/internal/cartridge"
	"jumpman/internal/game"
	"jumpman/internal/screen"
)

// What follows one of Jumpman's games: the level melting away, red hot, the
// final scores over what's left of it, and the high scores on two boards,
// Jumpman running at the new lines.

type over struct {
	*game.Over
	Age  int // frames
	Down [meltPoints]float64
	Heat float64   // the melt's, 0 to 1
	Sign rgb       // the cycling colour, moving smoothly
	New  float64   // how new the last initial is, 1 to 0
	was  string    // the initials
	Man  [2]figure // at the new lines

	blocks *ebiten.Image // the melt's, stopping light
}

// meltPoints is how many columns the melt has.
const meltPoints = len(game.Melt{}.Down)

var (
	moltenGlow = rgb{1.0, 0.34, 0.06}
	topsWhite  = rgb{0.90, 0.94, 1.0}
)

// showsOver reports whether g is at what follows one of Jumpman's games, or at
// the high scores that show with its title.
func showsOver(g *game.Game) bool {
	return g.Cartridge.Title == jumpmanTitle && g.Over() != nil && g.Screen.On
}

// updateOver is Update there.
func (k *Look) updateOver(now *game.Over) {
	o := k.over
	if o == nil || (o.Melt == nil) != (now.Melt == nil) || (o.Final == nil) != (now.Final == nil) {
		o = k.startOver(now)
	}
	o.Over = now
	o.Age++
	k.shown, k.power = true, 1
	k.hurt *= 0.9
	switch {
	case now.Melt != nil:
		o.melt(k)
	case now.Final != nil:
		o.Sign = o.Sign.mix(lights[now.Final.Colour&0x0F], 0.3)
		if rand.IntN(3) == 0 { // embers
			x := between(0, screen.Width)
			k.fx.add(particle{At: point{x, o.heap(x)}, V: point{between(-0.1, 0.1), between(-0.55, -0.2)},
				Colour: moltenGlow.mul(between(0.5, 1.1)), Size: between(0.25, 0.5), Life: between(60, 160), Drag: 0.995})
		}
	case now.Tops != nil:
		o.updateTops(k)
	}
	k.fx.update(k.level, k.wind)
	k.updateMotes()
}

// startOver goes to a screen of it. The melt has the level as it was; the
// others only its colours, and as much power in the towers as there was.
func (k *Look) startOver(now *game.Over) *over {
	o := &over{Over: now, Sign: topsWhite}
	if now.Melt != nil && k.level != nil && k.shown {
		// Whatever moved is gone, as the game has it.
		if f := &k.figure; f.Shown {
			k.fx.sparks(f.At.add(point{0, -4}), 40, k.theme.Torso, 0.9)
			k.fx.flash(f.At.add(point{0, -4}), moltenGlow, 80, 30)
		}
		k.foes, k.foeSprites, k.blasts, k.added = nil, nil, nil, nil
		k.gates, k.relics, k.gateSeen = nil, nil, 0
		k.guards, k.ice = nil, ice{}
	} else {
		calm := k.calm
		k.restart()
		k.calm = calm
		var hues [16]byte
		for i := range hues {
			hues[i] = byte(i)
		}
		if k.level == nil || !k.theme.Headquarters {
			k.theme = headquarters(&hues, new([16]float64))
		}
		k.level = new(level)
	}
	k.fx.theme = &k.theme
	k.figure.Shown = false
	k.bullet, k.dark, k.wind = bullets{}, false, point{}
	k.over = o
	return o
}

// melt moves the melt on: the columns run smoothly after the game's, and drip.
func (o *over) melt(k *Look) {
	o.Heat = min(1, o.Heat+0.012)
	for i, d := range o.Melt.Down {
		o.Down[i] += (float64(d) - o.Down[i]) * 0.14
	}
	k.fx.shake = max(k.fx.shake, 0.9)
	gs := k.level.Girders
	if len(gs) == 0 {
		return
	}
	for range 3 {
		g := gs[rand.IntN(len(gs))]
		x := between(g.Top[0].X, g.Top[len(g.Top)-1].X)
		at := point{x, g.at(x) + g.Thick + o.down(x)}
		if at.Y < screen.PlayHeight {
			k.fx.add(particle{At: at, V: point{0, between(0.2, 0.8)}, Colour: moltenGlow.mix(k.theme.Girder, between(0, 0.5)),
				Size: between(0.3, 0.6), Life: between(20, 50), Fall: 0.05, Streak: 3})
		}
	}
}

// down is how far the level has gone down at x.
func (o *over) down(x float64) float64 {
	at := (x-float64(o.Melt.Left))/float64(o.Melt.Width) - 0.5
	i := math.Floor(at)
	of := func(i int) float64 { return o.Down[max(0, min(meltPoints-1, i))] }
	t := at - i
	t = t * t * (3 - 2*t)
	return of(int(i))*(1-t) + of(int(i)+1)*t
}

// sag draws src into dst, gone down by as much of the melt as part.
func (o *over) sag(dst, src *ebiten.Image, scale, part float64, c rgb, alpha float64, blend ebiten.Blend) {
	const strip = 2 // pixels
	var vs []ebiten.Vertex
	var is []uint16
	h := float32(src.Bounds().Dy())
	for x := 0; x <= screen.Width; x += strip {
		sx, dy := float32(float64(x)*scale), float32(o.down(float64(x))*part*scale)
		for _, y := range []float32{0, h} {
			vs = append(vs, ebiten.Vertex{DstX: sx, DstY: y + dy, SrcX: sx, SrcY: y,
				ColorR: float32(c.R), ColorG: float32(c.G), ColorB: float32(c.B), ColorA: float32(alpha)})
		}
		if n := uint16(len(vs)); n >= 4 {
			is = append(is, n-4, n-3, n-2, n-3, n-2, n-1)
		}
	}
	dst.DrawTriangles(vs, is, src, &ebiten.DrawTrianglesOptions{Filter: ebiten.FilterLinear, Blend: blend,
		ColorScaleMode: ebiten.ColorScaleModePremultipliedAlpha})
}

func (k *Look) drawOver(front, shine canvas) error {
	var err error
	switch o := k.over; {
	case o.Melt != nil:
		k.drawMelt(front, shine)
	case o.Final != nil:
		err = k.drawFinal(front, shine)
	default:
		err = k.drawTops(front, shine)
	}
	return err
}

func (k *Look) drawMelt(front, shine canvas) {
	o, l := k.over, &k.layers
	// The level as it was. These two are free until the layers are put
	// together.
	was, lit := l.backFull, l.lightFull
	was.Clear()
	lit.Clear()
	k.drawStill(canvas{img: was, scale: l.scale}, canvas{img: lit, scale: l.scale})
	k.drawCurtain(canvas{img: was, scale: l.scale}, canvas{img: lit, scale: l.scale})
	k.glows.draw(canvas{img: lit, scale: l.scale}, k.glow)

	white := rgb{1, 1, 1}
	o.sag(front.img, was, l.scale, 1, white, 1, ebiten.BlendSourceOver)
	o.sag(shine.img, lit, l.scale, 1, white.mix(rgb{1, 0.75, 0.6}, o.Heat), 1, ebiten.BlendLighter)
	// It glows, and leaves streaks where it was.
	hot := moltenGlow.mul(o.Heat)
	o.sag(shine.img, was, l.scale, 1, hot.mul(1.7), 1, ebiten.BlendLighter)
	const trails = 26
	for i := 1; i <= trails; i++ {
		part := 1 - 0.0076*float64(i)
		fade := 1 - float64(i)/(trails+1)
		o.sag(shine.img, lit, l.scale, part, moltenGlow.mix(white, 0.3).mul(0.06*fade*o.Heat), 1, ebiten.BlendLighter)
		o.sag(shine.img, was, l.scale, part, hot.mul(0.17*fade), 1, ebiten.BlendLighter)
	}
	k.drawMotes(shine)
	k.drawParticles(shine)
	k.glows.draw(shine, k.glow)
}

// heap is how high what's left of the level lies at x.
func (o *over) heap(x float64) float64 {
	lump := func(wide, seed float64) float64 { return math.Abs(math.Sin(x/wide + seed)) }
	return 186 - 5*lump(31, 1) - 3.5*lump(12.7, 2) - 1.8*lump(5.3, 0.4) - 0.8*lump(2.1, 3)
}

func (k *Look) drawFinal(front, shine canvas) error {
	o := k.over
	k.drawMotes(shine)
	k.drawParticles(shine)
	// What's left of the level, cooling.
	ps := []point{{-2, screen.Height + 2}}
	var rim []point
	for x := -2.0; x <= screen.Width+2; x += 2 {
		rim = append(rim, point{x, o.heap(x)})
	}
	front.polygon(append(append(ps, rim...), point{screen.Width + 2, screen.Height + 2}), rgb{0.035, 0.026, 0.030}.opaque())
	warm := 0.25 + 0.75*math.Exp(-float64(o.Age)/110)
	for i := range len(rim) - 1 { // hotter here and there
		hot := 0.5 + 0.5*math.Sin(rim[i].X*0.09+k.time*0.8)*math.Sin(rim[i].X*0.23-k.time*0.5)
		shine.line(rim[i], rim[i+1], 0.6, moltenGlow.mul((0.15+0.75*hot)*warm).opaque())
	}
	for i := range 16 {
		x := float64(i)*17 + 3
		pulse := 0.7 + 0.3*math.Sin(k.time*1.7+float64(i)*2.3)
		k.glows.spot(shine, point{x, o.heap(x) + 3}, point{15, 0}, 7, moltenGlow.mul(0.32*warm*pulse))
	}
	k.glows.draw(shine, k.glow)

	const size, cell, right = 15.5, 11.2, 236
	on := min(1, float64(o.Age)/14)
	on *= 0.8 + 0.2*math.Sin(math.Min(k.time*47, 1e9))*(1-on) // it comes on as neon does
	words := lights[13]
	for i, line := range []struct {
		name  string
		value int
	}{{"FINAL SCORE", o.Final.Score}, {"TOTAL BONUS", o.Final.Bonus}} {
		y := 78 + 32*float64(i)
		k.board(front, shine, 14, y-13, screen.Width-14, y+13, words)
		k.glows.spot(shine, point{80, y}, point{70, 0}, 13, words.mul(0.13*on))
		k.glows.spot(shine, point{205, y}, point{44, 0}, 13, o.Sign.mul(0.16*on))
		k.glows.draw(shine, k.glow)
		if err := k.write(shine, line.name, 22, y, cell, size, words.mix(rgb{1, 1, 1}, 0.12).mul(on)); err != nil {
			return err
		}
		n := strconv.Itoa(line.value)
		if err := k.write(shine, n, right-cell*float64(len(n)), y, cell, size, o.Sign.mix(rgb{1, 1, 1}, 0.2).mul(on)); err != nil {
			return err
		}
	}
	return nil
}

// board is a dark plate, its corners cut, in a neon frame.
func (k *Look) board(front, shine canvas, x0, y0, x1, y1 float64, c rgb) {
	const cut = 4
	ps := []point{{x0 + cut, y0}, {x1 - cut, y0}, {x1, y0 + cut}, {x1, y1 - cut}, {x1 - cut, y1}, {x0 + cut, y1}, {x0, y1 - cut}, {x0, y0 + cut}}
	front.polygon(ps, rgb{0.012, 0.010, 0.026}.alpha(0.86))
	frame := append(ps, ps[0], ps[1])
	front.path(frame, 1.5, steel.mul(1.3).opaque())
	shine.path(frame, 0.5, c.mul(0.6).opaque())
}

// write writes s, its first letter's cell from x on, its middle at y.
func (k *Look) write(c canvas, s string, x, y, cell, size float64, col rgb) error {
	for i := range len(s) {
		if s[i] == ' ' {
			continue
		}
		scale := c.scale * size / glyphSize
		if k.texts[scale] == nil {
			if k.texts == nil {
				k.texts = map[float64]*glyphs{}
			}
			k.texts[scale] = new(glyphs)
		}
		img, err := k.texts[scale].get(s[i], scale)
		if err != nil {
			return err
		}
		o := &ebiten.DrawImageOptions{Blend: ebiten.BlendLighter, Filter: ebiten.FilterLinear}
		half := float64(img.Bounds().Dx()) / 2
		o.GeoM.Translate((x+cell*(float64(i)+0.5))*c.scale-half, y*c.scale-half)
		o.ColorScale.Scale(float32(col.R), float32(col.G), float32(col.B), 1)
		c.img.DrawImage(img, o)
	}
	return nil
}

// The high scores' boards: the lines are where the original's are.
const (
	topsLeft, topsRight = 26, 230
	topsHeading         = 10 // the first heading's middle
	topsList            = 96 // from a list to the other
	topsLine            = 8
	topsSize, topsCell  = 8.6, 7.4
	topsMan             = 0.85 // his size: he's as high as a line
)

// topY is the middle of line n of list i.
func topY(i, n int) float64 { return topsHeading + topsList*float64(i) + topsLine*float64(n+2) }

func initialX(i int) float64 { return 92 + 8.2*float64(i) }

func (o *over) updateTops(k *Look) {
	o.Sign = o.Sign.mix(lights[o.Tops.Colour&0x0F], 0.3)
	o.New *= 0.93
	now := ""
	for i, l := range o.Tops.Lists {
		if l.Added < 0 {
			continue
		}
		now = l.Lines[l.Added].Initials
		at := point{56, topY(i, l.Added) + 4.2}.mul(1 / topsMan)
		f := &o.Man[i]
		if !f.Shown {
			*f = figure{Shown: true, At: at, Facing: 1, facing: 1, Pose: running, Appear: 1, Seen: 1}
			for j := range f.Scarf {
				f.Scarf[j] = at.add(point{-float64(j), -7})
			}
			f.scarf = f.Scarf
			k.fx.flash(point{110, topY(i, l.Added)}, topsWhite, 90, 30)
		}
		f.Phase -= 0.21
		f.Joints = jointsOf(running, f.Phase, k.time, 0)
		f.moveScarf(k.time, point{-1.2, 0})
	}
	if now != o.was {
		o.New = 1
		o.was = now
	}
	entered := o.Age > 1 && now != "" && o.Tops.Entering < 0
	if entered && o.Age%26 == 0 { // the fanfare
		k.fx.firework(point{between(20, screen.Width-20), between(14, 170)}, lights[[]int{7, 10, 13, 3, 5}[rand.IntN(5)]])
	}
}

func (k *Look) drawTops(front, shine canvas) error {
	o := k.over
	k.drawMotes(shine)
	k.drawParticles(shine)
	k.glows.draw(shine, k.glow)
	white := rgb{1, 1, 1}
	for i, l := range o.Tops.Lists {
		head := topY(i, -2)
		y0, y1 := head-7.5, topY(i, len(l.Lines)-1)+5.5
		// The board is before the fireworks: they show through it a little.
		shine.polygon([]point{{topsLeft, y0}, {topsRight, y0}, {topsRight, y1}, {topsLeft, y1}}, rgb{}.alpha(0.75))
		k.board(front, shine, topsLeft, y0, topsRight, y1, lights[4].mix(lights[7], 0.35))

		// The heading, between two bars of lights that run.
		const cell, size = 9.4, 10.6
		wide := cell * float64(len(l.Title))
		if err := k.write(shine, l.Title, (screen.Width-wide)/2, head, cell, size, o.Sign.mix(white, 0.15)); err != nil {
			return err
		}
		k.glows.spot(shine, point{screen.Width / 2, head}, point{wide * 0.7, 0}, 9, o.Sign.mul(0.16))
		for n := range 8 {
			for _, side := range []float64{-1, 1} {
				at := point{screen.Width/2 + side*(wide/2+6+4*float64(n)), head}
				b := 0.25 + 0.75*math.Pow(0.5+0.5*math.Sin(k.time*5-float64(n)*0.8), 2)
				b *= 1 - float64(n)/10
				for _, up := range []float64{-1.4, 1.4} {
					x := at.X + side*up*0.7
					shine.polygon([]point{{x - 0.9, head + up - 0.9}, {x + 0.9, head + up - 0.9}, {x + 0.9, head + up + 0.9}, {x - 0.9, head + up + 0.9}}, o.Sign.mul(b).opaque())
				}
			}
		}
		for n, s := range l.Lines {
			if err := k.drawTop(front, shine, i, n, s, n == l.Added); err != nil {
				return err
			}
		}
	}
	k.glows.draw(shine, k.glow)
	return nil
}

// drawTop draws line n of list i.
func (k *Look) drawTop(front, shine canvas, i, n int, s cartridge.HighScore, added bool) error {
	o, y := k.over, topY(i, n)
	white := rgb{1, 1, 1}
	bright := 0.95
	if added {
		bright = 1.15
		pulse := 0.75 + 0.25*math.Sin(k.time*4)
		k.glows.spot(shine, point{136, y}, point{92, 0}, 6.5, lights[7].mul(0.13*pulse+0.10*o.New))
		if n > 0 {
			shine.line(point{70, y - 4}, point{212, y - 4}, 0.25, lights[7].mul(0.5*pulse).opaque())
		}
		shine.line(point{70, y + 4}, point{212, y + 4}, 0.25, lights[7].mul(0.5*pulse).opaque())
	}
	var err error
	write := func(t string, x float64, c rgb) {
		if err == nil {
			err = k.write(shine, t, x, y, topsCell, topsSize, c.mul(bright))
		}
	}
	write(strconv.Itoa(n+1), 70, lights[13].mix(white, 0.15))
	for j := range len(s.Initials) {
		x := initialX(j)
		c := topsWhite
		if added && j == o.Tops.Entering { // here
			c = c.mix(lights[10], 0.6).mul(1 + 0.6*o.New)
			blink := 0.55 + 0.45*math.Sin(k.time*9)
			shine.line(point{x + 0.6, y + 3.7}, point{x + topsCell - 0.6, y + 3.7}, 0.8, lights[10].mul(blink).opaque())
			k.glows.round(shine, point{x + topsCell/2, y}, 8, lights[10].mul(0.12+0.16*o.New))
		}
		if s.Initials[j] == '_' {
			shine.line(point{x + 0.9, y + 2.9}, point{x + topsCell - 0.9, y + 2.9}, 0.7, topsWhite.mul(0.45).opaque())
			continue
		}
		write(s.Initials[j:j+1], x, c)
	}
	points := strconv.Itoa(s.Points)
	write(points, 188-topsCell*float64(len(points)), lights[3].mix(white, 0.1))
	write(s.Letter, 200, topsWhite)
	if added && err == nil {
		// drawFigure draws k.figure, in a canvas of his size.
		k.figure = o.Man[i]
		k.drawFigure(canvas{img: front.img, scale: front.scale * topsMan}, canvas{img: shine.img, scale: shine.scale * topsMan})
		k.figure = figure{}
	}
	return err
}

// overLights are the lights there.
func (k *Look) overLights(light func(at point, c rgb, radius float64)) {
	o := k.over
	switch {
	case o == nil:
	case o.Melt != nil:
		for i := range 5 {
			x := 26 + 51*float64(i)
			// Where the girders there are now, at the middle.
			light(point{x, min(170, 60+o.down(x))}, moltenGlow.mul(0.35*o.Heat*(0.9+0.1*math.Sin(k.time*11+float64(i)*2))), 90)
		}
	case o.Final != nil:
		warm := 0.25 + 0.75*math.Exp(-float64(o.Age)/110)
		for i := range 3 {
			light(point{43 + 85*float64(i), 172}, moltenGlow.mul(0.6*warm), 80)
		}
		light(point{190, 94}, o.Sign.mul(0.3), 90)
	default:
		for i := range o.Tops.Lists {
			light(point{screen.Width / 2, topY(i, -2)}, o.Sign.mul(0.25), 110)
			if o.Man[i].Shown {
				light(point{54, topY(i, o.Tops.Lists[i].Added) - 2}, rgb{1.0, 0.86, 0.62}.mul(0.7), 45)
			}
		}
	}
}
