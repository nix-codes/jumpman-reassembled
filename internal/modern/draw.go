package modern

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"jumpman/internal/game"
	"jumpman/internal/screen"
)

// load compiles the shaders, once.
func (k *Look) load() error {
	if k.shaders != nil {
		return nil
	}
	shaders := map[string]*ebiten.Shader{}
	for _, n := range []string{"background", "light", "blur", "compose", "post", "fire", "headquarters", "curtain"} {
		src, err := shaderFiles.ReadFile("shaders/" + n + ".kage")
		if err != nil {
			return err
		}
		if shaders[n], err = ebiten.NewShader(src); err != nil {
			return err
		}
	}
	k.shaders, k.glow = shaders, newGlow()
	return nil
}

func (l *layers) resize(scale float64) {
	size := image.Pt(int(math.Round(screen.Width*scale)), int(math.Round(screen.Height*scale)))
	if l.size == size {
		return
	}
	for _, i := range append(append([]*ebiten.Image{l.back, l.backWas, l.light, l.backFull, l.lightFull, l.girders, l.neon,
		l.front, l.shine, l.scene, l.finished}, l.bloom...), l.bloomTmp...) {
		if i != nil {
			i.Deallocate()
		}
	}
	*l = layers{size: size, scale: scale}
	l.back = ebiten.NewImage(screen.Width*backScale, screen.Height*backScale)
	l.light = ebiten.NewImage(screen.Width*lightScale, screen.Height*lightScale)
	for _, i := range []**ebiten.Image{&l.backFull, &l.lightFull, &l.girders, &l.neon, &l.front, &l.shine, &l.scene, &l.finished} {
		*i = ebiten.NewImage(size.X, size.Y)
	}
	for n := 2; n <= 32; n *= 2 {
		w, h := max(1, size.X/n), max(1, size.Y/n)
		l.bloom = append(l.bloom, ebiten.NewImage(w, h))
		l.bloomTmp = append(l.bloomTmp, ebiten.NewImage(w, h))
	}
}

// stretch draws src over all of dst.
func stretch(dst, src *ebiten.Image, bright float64, blend ebiten.Blend) {
	o := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear, Blend: blend}
	d, s := dst.Bounds(), src.Bounds()
	o.GeoM.Scale(float64(d.Dx())/float64(s.Dx()), float64(d.Dy())/float64(s.Dy()))
	b := float32(bright)
	o.ColorScale.Scale(b, b, b, b)
	dst.DrawImage(src, o)
}

func (k *Look) shade(dst *ebiten.Image, shader string, uniforms map[string]any, images ...*ebiten.Image) {
	o := &ebiten.DrawRectShaderOptions{Uniforms: uniforms, Blend: ebiten.BlendCopy}
	copy(o.Images[:], images)
	dst.DrawRectShader(dst.Bounds().Dx(), dst.Bounds().Dy(), k.shaders[shader], o)
}

// Draw draws the game's screen into dst, as large as fits, in the middle.
// The game must be at something the look Shows, after an Update.
func (k *Look) Draw(dst *ebiten.Image, g *game.Game) error {
	return k.draw(dst, withPauseHelp(g.Screen.Names()))
}

// draw is Draw, with what's written on the play screen.
func (k *Look) draw(dst *ebiten.Image, names *screen.Names) error {
	if err := k.load(); err != nil {
		return err
	}
	b := dst.Bounds()
	fit := min(float64(b.Dx())/screen.Width, float64(b.Dy())/screen.Height)
	l := &k.layers
	old := l.size
	if l.resize(max(1, min(fit, maxScale))); l.size != old {
		k.drawn = nil
		for _, t := range k.texts {
			t.free()
		}
		k.texts = nil
	}
	look := k.theme // but for the bombs, whose colour changes on some levels
	look.Bomb, look.Defused, look.Hidden.Bomb, look.Hidden.Down = rgb{}, rgb{}, 0, 0
	if k.drawn != k.level || k.drawnTheme != look {
		k.drawLevel()
		k.drawn, k.drawnTheme = k.level, look
	}
	if err := k.hud.update(names, l.size, l.scale, &k.theme); err != nil {
		return err
	}

	k.drawBack()
	if err := k.drawFront(); err != nil {
		return err
	}
	k.drawLight()

	stretch(l.backFull, l.back, 1, ebiten.BlendCopy)
	stretch(l.lightFull, l.light, 1, ebiten.BlendCopy)
	ambient := 0.42 + 0.25*k.calm
	if k.dark {
		ambient = 0.24 + 0.1*k.calm
	}
	k.shade(l.scene, "compose", map[string]any{"Ambient": k.theme.Ambient.mul(ambient).vec()}, l.backFull, l.lightFull, l.front)
	l.scene.DrawImage(l.shine, &ebiten.DrawImageOptions{Blend: ebiten.BlendLighter})
	k.drawBloom()

	waves := make([]float32, 16)
	for i, w := range k.fx.waves {
		age := w.Age / waveLife
		copy(waves[i*4:], []float32{float32(w.At.X * l.scale), float32(w.At.Y * l.scale),
			float32((4 + 80*math.Sqrt(age)) * l.scale), float32(w.Strength * (1 - age) * (1 - age))})
	}
	shake := k.fx.shake * l.scale
	k.shade(l.finished, "post", map[string]any{
		"Time": float32(k.time), "Scale": float32(l.scale), "Waves": waves, "Hurt": float32(k.hurt),
		"Shift": []float32{float32(shake * math.Sin(k.time*71)), float32(shake * math.Sin(k.time*93+1))},
	}, l.scene)
	bare := k.title != nil || k.page != nil || k.carts != nil // without the panel
	if !bare && (k.over == nil || k.over.Melt != nil) {       // the others fill the screen
		l.finished.DrawImage(k.hud.img, nil)
	}
	if !bare && k.figure.Shown && k.figure.At.Y > screen.PlayHeight+2 {
		// Walking in along the bottom, he's in front of the panel.
		l.shine.Clear()
		k.drawFigure(canvas{img: l.finished, scale: l.scale}, canvas{img: l.shine, scale: l.scale})
		l.finished.DrawImage(l.shine, &ebiten.DrawImageOptions{Blend: ebiten.BlendLighter})
	}

	if err := k.drawBox(canvas{img: l.finished, scale: l.scale}); err != nil {
		return err
	}

	dst.Clear()
	o := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	o.GeoM.Scale(fit/l.scale, fit/l.scale)
	o.GeoM.Translate(math.Floor((float64(b.Dx())-fit*screen.Width)/2), math.Floor((float64(b.Dy())-fit*screen.Height)/2))
	dst.DrawImage(l.finished, o)
	return nil
}

// drawLevel draws what stands still: the girders and ladders, their neon,
// and what of them stops light.
func (k *Look) drawLevel() {
	l := &k.layers
	l.girders.Clear()
	l.neon.Clear()
	if k.blocks == nil {
		k.blocks = ebiten.NewImage(screen.Width*lightScale, screen.Height*lightScale)
	}
	k.blocks.Clear()
	body, neon, blocks := canvas{img: l.girders, scale: l.scale}, canvas{img: l.neon, scale: l.scale}, canvas{img: k.blocks, scale: lightScale}

	t := &k.theme
	body.fade, neon.fade = t.Hidden.Ladder, t.Hidden.Ladder
	for _, d := range k.level.Ladders {
		drawLadder(body, neon, d, 1, t)
	}

	body.fade, neon.fade, blocks.fade = t.Hidden.Girder, t.Hidden.Girder, t.Hidden.Girder
	for _, g := range k.level.Girders {
		offset := func(dy float64) []point {
			ps := make([]point, len(g.Top))
			for i, p := range g.Top {
				ps[i] = point{p.X, p.Y + dy}
			}
			return ps
		}
		band := func(from, to float64) []point {
			ps, low := offset(from), offset(to)
			for i := len(low) - 1; i >= 0; i-- {
				ps = append(ps, low[i])
			}
			return ps
		}
		blocks.polygon(band(0, g.Thick), rgb{1, 1, 1}.opaque())
		first, last := g.Top[0].X, g.Top[len(g.Top)-1].X
		if g.Thick >= 5 {
			body.polygon(band(0, g.Thick), t.Web.alpha(0.93))
			if t.Headquarters {
				k.drawPosts(body, neon, g)
				continue
			}
			// The web, zigzag between the two beams, and its rivets.
			n := max(2, int(math.Round((last-first)/4)))
			var zig []point
			for i := 0; i <= n; i++ {
				x := first + 0.6 + (last-first-1.2)*float64(i)/float64(n)
				y := g.at(x) + 1.2
				if i%2 == 1 {
					y = g.at(x) + g.Thick - 1.2
				}
				zig = append(zig, point{x, y})
			}
			body.path(zig, 0.8, t.Beam.mul(1.15).opaque())
			body.polygon(band(0, 1.7), t.Beam.mul(1.5).opaque())
			body.polygon(band(g.Thick-1.5, g.Thick), t.BeamDark.mul(1.6).opaque())
			for _, p := range zig {
				body.circle(p, 0.55, t.Beam.mul(2.1).opaque())
			}
			neon.path(offset(g.Thick-0.3), 0.3, t.Girder.mul(0.22).opaque())
		} else {
			body.polygon(band(0, g.Thick), t.BeamDark.opaque())
		}
		edge := offset(0.35)
		edge[0].X += 0.35
		edge[len(edge)-1].X -= 0.35
		neon.path(edge, 0.7, t.Girder.mul(0.85).opaque())
	}
}

func (k *Look) drawBack() {
	l := &k.layers
	c := k.carts
	if c == nil || c.Turn == 0 {
		k.shadeBack(l.back, k.theme.Headquarters)
		return
	}
	// The cartridge menu's goes over into another.
	if l.backWas == nil {
		l.backWas = ebiten.NewImage(l.back.Bounds().Dx(), l.back.Bounds().Dy())
	}
	k.shadeBack(l.back, k.theme.Headquarters)
	k.shadeBack(l.backWas, c.last)
	o := &ebiten.DrawImageOptions{}
	o.ColorScale.ScaleAlpha(float32(c.Turn))
	l.back.DrawImage(l.backWas, o)
}

// shadeBack draws a game's backdrop: Headquarters, or the Substation.
func (k *Look) shadeBack(dst *ebiten.Image, headquarters bool) {
	at := point{}
	if k.figure.Shown {
		at = point{k.figure.At.X/screen.Width*2 - 1, k.figure.At.Y/screen.PlayHeight*2 - 1}
	}
	if headquarters {
		bare := float32(0)
		if k.win != nil { // it has them in front
			bare = 1
		}
		aside := float32(0)
		if k.title != nil {
			aside = 52
		} else if k.page != nil && k.page.Kind == game.GameMenuPage || k.carts != nil { // their headings are wider
			aside = 104
		}
		k.shade(dst, "headquarters", map[string]any{
			"Time": float32(k.time), "Scale": float32(backScale), "Calm": float32(k.calm),
			"Look": []float32{float32(at.X), float32(at.Y * 0.4)}, "Bare": bare, "Aside": aside,
		})
		return
	}
	powered := 1.0
	if k.dark { // the lights come back as the bombs are taken
		powered = 0.45 * k.calm * k.calm
	}
	k.shade(dst, "background", map[string]any{
		"Powered": float32(powered),
		"Storm":   float32(min(1, k.wind.len())), "Blown": []float32{float32(k.blown.X), float32(k.blown.Y)},
		"Time": float32(k.time), "Scale": float32(backScale), "Calm": float32(k.calm),
		"Look": []float32{float32(at.X), float32(at.Y * 0.4)},
	})
}

// drawFront draws what stands in the light into front, and what shines
// into shine.
func (k *Look) drawFront() error {
	l := &k.layers
	l.front.Clear()
	l.shine.Clear()
	front, shine := canvas{img: l.front, scale: l.scale}, canvas{img: l.shine, scale: l.scale}
	if k.page != nil {
		return k.drawPage(front, shine)
	}
	if k.carts != nil {
		return k.drawCarts(front, shine)
	}
	if k.win != nil {
		k.drawWin(front, shine)
		return nil
	}
	if k.over != nil {
		return k.drawOver(front, shine)
	}
	if k.title != nil {
		return k.drawTitle(front, shine, k.manBehind)
	}
	k.drawStill(front, shine)
	if err := k.drawLetters(front, shine); err != nil {
		return err
	}
	k.drawBuilt(shine)
	k.drawAdded(shine)
	if len(k.guards) > 0 && k.guardsBehind {
		k.drawGuards(front, shine)
	}
	k.drawCurtain(front, shine)
	if !k.guardsBehind {
		k.drawGuards(front, shine)
	}
	for _, c := range k.fx.chunks {
		sin, cos := math.Sincos(c.Turn)
		d := point{cos, sin}.mul(c.Size)
		front.line(c.At.sub(d), c.At.add(d), 1.3, steel.mul(1.5).opaque())
		shine.line(c.At.sub(d), c.At.add(d), 0.4, c.Glow.mul(0.6*min(1, c.Life/70)).opaque())
	}

	k.drawFires(shine)
	k.drawStones(front, shine)
	k.drawBars(front, shine)
	k.drawPortals(shine)
	k.drawHatchling(front, shine)
	k.drawBirds(front, shine)
	k.drawGates(front, shine)
	k.drawFoes(front, shine)

	f := &k.figure
	if f.Shown && f.At.Y <= screen.PlayHeight+2 {
		if f.Coming {
			k.drawArrival(front, shine)
		} else if f.Seen < 1 {
			k.drawFaded(front, shine, f.Seen)
		} else {
			k.drawFigure(front, shine)
		}
		k.drawIce(front, shine)
	}

	for _, b := range k.bullet {
		if !b.Shown {
			continue
		}
		c := b.Colour
		for i := 1; i < k.trail; i++ {
			fade := 1 - float64(i)/float64(k.trail)
			d := b.Trail[i-1].sub(b.Trail[i])
			if d.len() > 0 {
				k.glows.spot(shine, b.Trail[i].lerp(b.Trail[i-1], 0.5), d.mul(1.4), 1.3*fade+0.2, b.TrailColour.mul(fade*(0.35+0.5*b.Fast)))
			}
		}
		k.glows.round(shine, b.At, 5.5, c.mul(0.35+0.25*b.Fast))
		k.glows.round(shine, b.At, 2.2, rgb{1, 1, 1})
		shine.circle(b.At, 0.95, rgb{1, 1, 1}.opaque())
	}
	k.drawMotes(shine)
	k.drawParticles(shine)
	for _, w := range k.fx.waves {
		age := w.Age / waveLife
		shine.ring(w.At, 4+80*math.Sqrt(age), 0.9*(1-age)+0.1, rgb{0.4, 0.95, 1}.mul(0.32*(1-age)*(1-age)).opaque())
	}
	k.glows.draw(shine, k.glow)
	return nil
}

// drawStill draws the level itself, and what of it glows.
func (k *Look) drawStill(front, shine canvas) {
	l := &k.layers
	front.img.DrawImage(l.girders, nil)

	// The neon flickers on as the level starts.
	power := k.power
	if power < 1 {
		power *= 0.65 + 0.35*math.Sin(k.time*47)*math.Sin(k.time*31)
	}
	o := &ebiten.DrawImageOptions{}
	p := float32(max(0, power))
	o.ColorScale.Scale(p, p, p, 1)
	shine.img.DrawImage(l.neon, o)

	for _, r := range k.level.Ropes {
		k.drawRope(front, shine, r, power)
	}
	k.drawLadders(front, shine, power)
	for i, b := range k.level.Bombs {
		k.drawBomb(front, shine, b, i)
	}
	k.hideRevealed(front, shine)
}

// drawMotes draws the dust in the air.
func (k *Look) drawMotes(shine canvas) {
	for i, m := range k.motes {
		b := 0.10 + 0.09*math.Sin(k.time*1.3+float64(i)*2.1)
		k.glows.round(shine, m, 0.5+0.15*float64(i%4), k.theme.Motes.mul(b))
	}
}

// drawParticles draws the sparks and the dust that flies.
func (k *Look) drawParticles(shine canvas) {
	for _, p := range k.fx.particles {
		c := p.Colour.mul(min(1, 1.6*p.Life/p.Total))
		if p.Streak > 0 {
			d := p.V.mul(p.Streak / 2)
			if n := d.len(); n < p.Size {
				d = point{p.Size, 0}
			}
			k.glows.spot(shine, p.At, d.mul(1.3), p.Size*1.5, c)
		} else {
			k.glows.round(shine, p.At, p.Size*(1.6-0.6*p.Life/p.Total)*1.5, c)
		}
	}
}

// drawRope draws a rope as two strands of light twisted together, which
// run the way it carries the player. It sways, more with him on it.
func (k *Look) drawRope(front, shine canvas, r rope, power float64) {
	c, way := k.theme.Down, 1.0
	if r.Up {
		c, way = k.theme.Up, -1
	}
	hidden := k.theme.Hidden.Down
	if r.Up {
		hidden = k.theme.Hidden.Girder // they share a colour
	}
	if hidden >= 1 {
		return
	}
	front.fade, shine.fade = hidden, hidden
	sway := 0.35
	if f := &k.figure; f.Shown && f.Pose == riding && math.Abs(f.At.X-r.X) < 5 && f.At.Y > r.Top && f.At.Y-10 < r.Bottom {
		sway = 0.9
	}
	for strand := range 2 {
		var ps []point
		for y := r.Top; y <= r.Bottom; y++ {
			// Held at the top, free at the bottom.
			free := (y - r.Top) / (r.Bottom - r.Top)
			x := r.X + sway*free*math.Sin(k.time*2.3+y*0.05+r.X)
			x += 1.25 * math.Sin(y*0.78-way*k.time*5+float64(strand)*math.Pi)
			ps = append(ps, point{x, y})
		}
		front.path(ps, 1.2, c.mul(0.12).opaque())
		shine.path(ps, 0.5, c.mul(0.62*power).opaque())
	}
	// Pulses.
	const gap = 22
	for y := math.Mod(way*k.time*26, gap) - gap; y < r.Bottom-r.Top+gap; y += gap {
		if y < 0 || y > r.Bottom-r.Top {
			continue
		}
		k.glows.spot(shine, point{r.X, r.Top + y}, point{0, 5}, 2.4, c.mul(0.75*power))
	}
}

// beat is how brightly bomb i glows now, 0 to 1: quicker with fewer left.
func (k *Look) beat(i int) float64 {
	speed := 3.2 + 3*math.Round(k.calm*4)/4
	v := 0.5 + 0.5*math.Sin(k.time*speed+float64(i)*1.9)
	return v * v
}

func (k *Look) drawBomb(front, shine canvas, at point, i int) {
	if k.theme.Hidden.Bomb >= 1 {
		return
	}
	front.fade, shine.fade = k.theme.Hidden.Bomb, k.theme.Hidden.Bomb
	beat := k.beat(i)
	bombGlow := k.theme.Bomb
	if k.theme.Headquarters {
		k.drawCross(front, shine, at, i)
		return
	}
	for n := range 4 {
		sin, cos := math.Sincos(float64(n)*math.Pi/2 + math.Pi/4)
		d := point{cos, sin}
		front.line(at, at.add(d.mul(3.5)), 1.1, steel.mul(2).opaque())
	}
	front.circle(at, 2.7, rgb{0.10, 0.085, 0.10}.opaque())
	front.circle(at.add(point{-0.8, -0.9}), 0.8, rgb{0.42, 0.38, 0.42}.opaque())
	shine.ring(at, 2.65, 0.35, bombGlow.mul(0.35+0.35*beat).opaque())
	shine.circle(at, 0.9+0.5*beat, bombGlow.mix(rgb{1, 0.85, 0.6}, beat*0.8).mul(0.6+0.4*beat).opaque())
	k.glows.round(shine, at, 5+3.5*beat, bombGlow.mul(0.22+0.42*beat))
	// A spark that circles it.
	sin, cos := math.Sincos(k.time*2.4 + float64(i))
	k.glows.round(shine, at.add(point{4.1 * cos, 1.5 * sin}), 0.8, rgb{1, 0.6, 0.3}.mul(0.9))
}

// drawFigure draws Jumpman: his body into front, and what shines of him
// into shine.
func (k *Look) drawFigure(front, shine canvas) {
	f := &k.figure
	j := f.Joints
	hip, chest, head := f.place(j.Hip), f.place(j.Chest), f.place(j.Head)
	side := f.Facing
	if side == 0 {
		side = 1
	}
	fromBehind := f.Pose == climbing || f.Pose == jumpingUp

	// The scarf.
	for i := len(f.Scarf) - 1; i > 0; i-- {
		w := 1.35 - 0.12*float64(i)
		front.line(f.Scarf[i-1], f.Scarf[i], w, k.theme.Scarf.mul(0.9).opaque())
		shine.line(f.Scarf[i-1], f.Scarf[i], w*0.6, k.theme.Scarf.mul(0.42).opaque())
	}

	// Falling, he shines more, to be seen where his light doesn't reach.
	shineBy := 0.22
	if f.Pose == tumbling || f.Pose == lying {
		shineBy = 0.5
	}
	limb := func(from point, to point, length, bends, width float64, col rgb) {
		end := f.place(to)
		mid := bend(from, end, length, bends)
		front.path([]point{from, mid, end}, width+0.45, rgb{0.02, 0.025, 0.04}.opaque())
		front.path([]point{from, mid, end}, width, col.opaque())
		shine.path([]point{from, mid, end}, width*0.5, col.mul(shineBy).opaque())
	}
	kneeing := func(i int) float64 {
		if fromBehind || f.Pose == tumbling {
			return float64(1 - 2*i)
		}
		return -side
	}
	shoulder := chest.lerp(head, -0.1)
	back, fore := 0, 1
	if f.Pose == running || f.Pose == leaping {
		back, fore = 1, 0
	}
	limb(shoulder, j.Hands[back], 2.3, -kneeing(back), 0.72, suitDark)
	limb(hip, j.Feet[back], 2.3, kneeing(back), 0.85, suitDark)
	front.line(hip, chest, 2.45, rgb{0.02, 0.025, 0.04}.opaque())
	front.line(hip, chest, 2.0, k.theme.Torso.opaque())
	shine.line(hip, chest, 1.1, k.theme.Torso.mul(0.26).opaque())
	if fromBehind { // his pack
		front.line(hip.lerp(chest, 0.45), chest, 1.5, suitDark.opaque())
		shine.circle(chest.lerp(hip, 0.3), 0.4, visor.mul(0.8).opaque())
	}
	limb(hip, j.Feet[fore], 2.3, kneeing(fore), 0.9, suit)
	limb(shoulder, j.Hands[fore], 2.3, -kneeing(fore), 0.75, suit)

	front.circle(head, 1.75, rgb{0.02, 0.025, 0.04}.opaque())
	front.circle(head, 1.5, suit.opaque())
	shine.circle(head, 1.3, suit.mul(0.16).opaque())
	if !fromBehind {
		sin, cos := math.Sincos(f.Turn)
		at := func(x, y float64) point { return head.add(point{x*side*cos - y*sin, x*side*sin + y*cos}) }
		front.line(at(0.3, -0.1), at(1.1, -0.1), 1.1, rgb{0.02, 0.10, 0.14}.opaque())
		shine.line(at(0.35, -0.1), at(1.15, -0.1), 0.75, visor.mul(0.95).opaque())
	}
}

// drawFaded draws him so much of him showing. scene and finished are free
// until the layers are put together.
func (k *Look) drawFaded(front, shine canvas, seen float64) {
	if seen <= 0 {
		return
	}
	l := &k.layers
	l.scene.Clear()
	l.finished.Clear()
	k.drawFigure(canvas{img: l.scene, scale: l.scale}, canvas{img: l.finished, scale: l.scale})
	o := &ebiten.DrawImageOptions{}
	o.ColorScale.ScaleAlpha(float32(seen))
	front.img.DrawImage(l.scene, o)
	o = &ebiten.DrawImageOptions{Blend: ebiten.BlendLighter}
	o.ColorScale.ScaleAlpha(float32(seen))
	shine.img.DrawImage(l.finished, o)
}

// tall is a little more than the figure's height, hands up.
const tall = 11.5

// scanLine is the height at which he's being put together as he appears:
// he's there below it.
func (f *figure) scanLine() float64 { return f.At.Y + 0.5 - tall*f.Appear }

// drawArrival draws Jumpman as he's teleported in: a beam from above, and
// a line that goes up him, building him from the feet up, as the original
// uncovers him. Above the line there's only a broken ghost of him.
func (k *Look) drawArrival(front, shine canvas) {
	f, l := &k.figure, &k.layers
	line := f.scanLine()
	size := l.size

	// The whole of him, to take the pieces from: scene is free until the
	// layers are put together.
	l.scene.Clear()
	k.drawFigure(canvas{img: l.scene, scale: l.scale}, canvas{img: l.scene, scale: l.scale})
	rows := func(from, to float64) image.Rectangle {
		return image.Rect(0, int(from*l.scale), size.X, int(to*l.scale)).Intersect(image.Rectangle{Max: size})
	}
	piece := func(dst *ebiten.Image, from, to, shift float64, c rgb, blend ebiten.Blend) {
		r := rows(from, to)
		if r.Empty() {
			return
		}
		o := &ebiten.DrawImageOptions{Blend: blend}
		o.GeoM.Translate(shift*l.scale, float64(r.Min.Y))
		o.ColorScale.Scale(float32(c.R), float32(c.G), float32(c.B), 1)
		dst.DrawImage(l.scene.SubImage(r).(*ebiten.Image), o)
	}

	// There, and hot where it's new.
	white := rgb{1, 1, 1}
	if there := rows(line, screen.PlayHeight); !there.Empty() {
		clip := func(c canvas) canvas { return canvas{img: c.img.SubImage(there).(*ebiten.Image), scale: c.scale} }
		k.drawFigure(clip(front), clip(shine))
	}
	const step = 0.5
	for d := 0.0; d < 2.5; d += step {
		piece(shine.img, line+d, line+d+step, 0, beamGlow.mix(white, 0.4).mul(0.7*(1-d/2.5)), ebiten.BlendLighter)
	}
	// The ghost: rows out of place, more so further up, some missing.
	for d := step; d < tall*(1-f.Appear)+1; d += step {
		n := math.Sin(math.Floor(k.time*24)*12.9+d*78.2) * 43758.5
		n -= math.Floor(n)
		if n < 0.35 {
			continue
		}
		piece(shine.img, line-d, line-d+step*0.8, (n-0.67)*(0.8+d*0.5), beamGlow.mul(0.5), ebiten.BlendLighter)
	}

	// The beam opens, stays, and closes to a thread as he's done.
	open := min(1, f.Appear*7) * min(1, (1-f.Appear)*6+0.12)
	flicker := 0.88 + 0.12*math.Sin(k.time*61)
	wide := 1 + 5.5*open
	for _, x := range []float64{-wide, wide} {
		top, foot := point{f.At.X + x, -4}, point{f.At.X + x, f.At.Y}
		k.glows.spot(shine, top.lerp(foot, 0.5), foot.sub(top).mul(0.62), 0.9, beamGlow.mul(0.42*flicker))
	}
	k.glows.spot(shine, point{f.At.X, f.At.Y / 2}, point{0, f.At.Y * 0.62}, wide*1.7, beamGlow.mul(0.10*flicker))
	// Rings of light run down it.
	for i := range 5 {
		at := math.Mod(k.time*1.5+float64(i)/5, 1)
		k.glows.spot(shine, point{f.At.X, at * line}, point{wide * 1.25, 0}, 0.8, beamGlow.mul(0.35*at*open))
	}
	// The line, and the ground under him.
	k.glows.spot(shine, point{f.At.X, line}, point{wide * 1.7, 0}, 0.8, beamGlow.mix(white, 0.55))
	k.glows.spot(shine, point{f.At.X, line}, point{wide * 3, 0}, 2.2, beamGlow.mul(0.2))
	k.glows.spot(shine, f.At, point{wide * 2.4, 0}, 1.2, beamGlow.mul(0.35*open))
}

// drawLight adds up the lights, with their shadows.
func (k *Look) drawLight() {
	l := &k.layers
	l.light.Clear()
	blocks, down := k.blocks, func(float64) float64 { return 0 }
	if o := k.over; o != nil && o.Melt != nil {
		if o.blocks == nil {
			o.blocks = ebiten.NewImage(k.blocks.Bounds().Dx(), k.blocks.Bounds().Dy())
		}
		o.blocks.Clear()
		o.sag(o.blocks, k.blocks, lightScale, 1, rgb{1, 1, 1}, 1, ebiten.BlendSourceOver)
		blocks, down = o.blocks, o.down
	}
	n := 0
	light := func(at point, c rgb, radius float64) {
		n++
		x0, y0 := max(0, at.X-radius), max(0, at.Y-radius)
		x1, y1 := min(screen.Width, at.X+radius), min(screen.Height, at.Y+radius)
		if x0 >= x1 || y0 >= y1 {
			return
		}
		var vs [4]ebiten.Vertex
		for i, p := range [4][2]float64{{x0, y0}, {x1, y0}, {x0, y1}, {x1, y1}} {
			x, y := float32(p[0]*lightScale), float32(p[1]*lightScale)
			vs[i] = ebiten.Vertex{DstX: x, DstY: y, SrcX: x, SrcY: y, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1}
		}
		o := &ebiten.DrawTrianglesShaderOptions{Blend: ebiten.BlendLighter, Uniforms: map[string]any{
			"Centre": []float32{float32(at.X * lightScale), float32(at.Y * lightScale)},
			"Radius": float32(radius * lightScale), "Colour": c.vec(), "Scale": float32(lightScale),
			"Seed": float32(n) * 0.37,
		}}
		o.Images[0] = blocks
		l.light.DrawTrianglesShader(vs[:], []uint16{0, 1, 2, 1, 2, 3}, k.shaders["light"], o)
	}

	for i, b := range k.level.Bombs {
		light(b.add(point{0, down(b.X) - 1}), k.bombLight().mul((0.30+0.55*k.beat(i))*(1-k.theme.Hidden.Bomb)), 50)
	}
	if f := &k.figure; f.Shown && f.At.Y <= screen.PlayHeight+2 {
		lamp, radius := 0.62, 62.0
		if k.dark {
			lamp, radius = 1.15, 74
		}
		light(f.At.add(point{0, -7}), rgb{1.0, 0.86, 0.62}.mul(lamp*f.Appear*f.Seen), radius)
		if f.Coming {
			light(point{f.At.X, f.scanLine() - 1}, beamGlow.mul(0.5*min(1, f.Appear*7)), 78)
		}
	}
	for _, b := range k.bullet {
		if b.Shown {
			light(b.At, b.LightColour.mul(0.4+0.5*b.Fast), 34+18*b.Fast)
		}
	}
	for _, f := range k.fires {
		// It wanders a little, and the shadows with it.
		t := k.time + f.seed*50
		at := f.middle().add(point{0.8 * math.Sin(t*9), -1 + 0.6*math.Sin(t*13)})
		light(at, fireGlow.mul(1.15*k.flicker(f)), 80)
	}
	k.ladderLights(light)
	k.stoneLights(light)
	k.barLights(light)
	k.letterLights(light)
	k.portalLights(light)
	k.hatchlingLights(light)
	k.birdLights(light)
	k.foeLights(light)
	k.gateLights(light)
	k.guardLights(light)
	k.winLights(light)
	k.overLights(light)
	k.titleLights(light)
	k.pageLights(light)
	k.cartLights(light)
	for _, f := range k.fx.flashes {
		light(f.At, f.Colour.mul(f.Life/f.Total), f.Radius)
	}
}

// drawBloom adds what shines to the scene again, blurred ever wider.
func (k *Look) drawBloom() {
	l := &k.layers
	from := l.shine
	for _, b := range l.bloom {
		stretch(b, from, 1, ebiten.BlendCopy)
		from = b
	}
	for i := len(l.bloom) - 1; i >= 0; i-- {
		b, t := l.bloom[i], l.bloomTmp[i]
		if i < len(l.bloom)-1 {
			stretch(b, l.bloom[i+1], 0.9, ebiten.BlendLighter)
		}
		k.shade(t, "blur", map[string]any{"Dir": []float32{1, 0}}, b)
		k.shade(b, "blur", map[string]any{"Dir": []float32{0, 1}}, t)
	}
	stretch(l.scene, l.bloom[0], 0.62, ebiten.BlendLighter)
}
