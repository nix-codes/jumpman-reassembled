package modern

import (
	"math"
	"strings"

	"jumpman/internal/game"
	"jumpman/internal/pixel"
	"jumpman/internal/scene"
	"jumpman/internal/screen"
)

// Jumpman's title and what goes with it: the publisher's name in neon, the
// sign that Jumpman brings down from its ropes and dances on, the line of
// text that runs by, and the demo level with what flies and climbs in it. The
// high scores between are over.go's.

type title struct {
	*game.Scene
	Age   int            // frames
	Seen  map[string]int // when each shape came, by its name: Age then
	Sign  rgb            // the cycling colour, moving smoothly
	At    float64        // the sign's top, moving smoothly
	Moved bool           // it's off its ropes
	Down  bool           // and has landed
	Heat  float64        // how brightly it flares up, 1 to 0
	drawn int            // the shapes in the level
}

// The title's own parts, by the names of the cartridge's shapes.
const (
	titleSign = "sign"
	titleName = "jumpman"
)

// titleParts are the shapes that are a level's, and what they are.
var titleParts = map[string]byte{"girder": pixelGirder, "girder-2": pixelGirder, "ladder": pixelLadder,
	"rope-up": pixelGirder, "rope-down": pixelWavy, "bomb": pixelBomb}

// The hue that cycles, and where the panel starts.
const (
	titleHue   = 6
	titlePanel = 174
	signWide   = 102
	signHigh   = 32
	signFloor  = 168 // the girder it lands on
)

// tubes are the lettering's neon tubes, from the top left of the original's
// picture of it, on its strokes.
var tubes = map[string][][]point{
	"epyx": {
		{{9.4, 1}, {1.4, 1}, {1.4, 17}, {9.4, 17}}, {{1.4, 9}, {9.4, 9}},
		{{14.4, 21}, {14.4, 1}, {20.6, 1}, {20.6, 17}, {14.4, 17}},
		{{28.4, 1}, {28.4, 9}, {32.4, 14.6}}, {{37.4, 1}, {37.4, 9}, {32.4, 14.6}, {28.2, 21}},
		{{43.4, 1}, {43.4, 5.6}, {46.6, 9.4}, {50.4, 13.6}, {50.4, 21}}, {{50.4, 1}, {50.4, 5.6}, {46.6, 9.4}, {43.2, 13.6}, {43.2, 17.4}},
		{{0.6, 23.4}, {51.4, 23.4}},
	},
	"presents": {
		{{1, 17.5}, {1, 5}, {7, 5}, {7, 13}, {1, 13}},
		{{10, 13.4}, {10, 5}}, {{10, 8.6}, {11.4, 5}, {14.6, 5}},
		{{17.5, 9}, {23.5, 9}, {23.5, 5}, {17.5, 5}, {17.5, 13}, {22.8, 13}},
		{{32, 5}, {26.5, 5}, {26.5, 9}, {32.5, 9}, {32.5, 13}, {26.6, 13}},
		{{35.5, 9}, {41.5, 9}, {41.5, 5}, {35.5, 5}, {35.5, 13}, {40.8, 13}},
		{{44.5, 13.4}, {44.5, 5}}, {{44.5, 8.6}, {46, 5}, {50.5, 5}, {50.5, 13.4}},
		{{56.5, 0.6}, {56.5, 13}, {59.4, 13}}, {{53.4, 5}, {59.6, 5}},
		{{68, 5}, {62.5, 5}, {62.5, 9}, {68.5, 9}, {68.5, 13}, {62.6, 13}},
	},
	titleName: {
		{{8.6, 0.8}, {7.6, 3}, {7.6, 22.6}, {1.4, 22.6}, {1.4, 18.6}},
		{{13.4, 7}, {13.4, 16.8}, {19.4, 16.8}}, {{19.4, 7}, {19.4, 17.2}},
		{{25.4, 17.2}, {25.4, 7}, {31.4, 7}, {31.4, 17.2}}, {{31.4, 9.4}, {32.8, 7}, {37.4, 7}, {37.4, 17.2}},
		{{43.4, 22.8}, {43.4, 7}, {49.4, 7}, {49.4, 16.8}, {43.4, 16.8}},
		{{55.4, 17.2}, {55.4, 7}, {61.4, 7}, {61.4, 17.2}}, {{61.4, 9.4}, {62.8, 7}, {67.4, 7}, {67.4, 17.2}},
		{{73.6, 7}, {79.4, 7}, {79.4, 17.2}}, {{79.4, 11}, {73.4, 11}, {73.4, 16.8}, {79.4, 16.8}},
		{{85.4, 17.2}, {85.4, 7}, {91.4, 7}, {91.4, 17.2}},
	},
}

// bent is ps with its corners rounded, by r at most.
func bent(ps []point, r float64) []point {
	out := []point{ps[0]}
	for i := 1; i < len(ps)-1; i++ {
		a, b, c := ps[i-1].sub(ps[i]), ps[i], ps[i+1].sub(ps[i])
		from := b.add(a.mul(min(0.5, r/a.len())))
		to := b.add(c.mul(min(0.5, r/c.len())))
		for n := range 5 {
			t := float64(n) / 4
			out = append(out, from.lerp(b, t).lerp(b.lerp(to, t), t))
		}
	}
	return append(out, ps[len(ps)-1])
}

func init() {
	for _, ts := range tubes {
		for i, t := range ts {
			ts[i] = bent(t, 2.2)
		}
	}
}

// showsTitle reports whether g is at Jumpman's title or its demo.
func showsTitle(g *game.Game) bool {
	return g.Cartridge.Title == jumpmanTitle && g.Scene() != nil && g.Over() == nil && g.Screen.On && g.Screen.PixelColours != nil
}

// updateTitle is Update there.
func (k *Look) updateTitle(g *game.Game) {
	s := &g.Screen
	t := k.title
	if t == nil || t.Scene != g.Scene() {
		t = k.startTitle(g.Scene())
	}
	t.Age++
	k.shown = true
	k.power = min(1, k.power+1.0/70)
	k.calm += (0.45 - k.calm) * 0.004 // the lights come on far off
	t.Sign = t.Sign.mix(lights[s.PixelColours[titleHue]&0x0F], 0.25)
	t.Heat *= 0.95
	for _, st := range t.Shapes {
		if _, ok := t.Seen[st.Shape.Name]; !ok {
			t.Seen[st.Shape.Name] = t.Age
		}
	}
	if len(t.Shapes) != t.drawn {
		k.readTitle()
	}
	if t.Seen[titleName] == t.Age {
		t.Heat = 1
	}
	k.updateFigure(g)
	if t.Jolted && k.fx.shake < 2 { // he comes down hard, and the sign with him
		k.fx.shake = 3
		k.fx.wave(k.figure.At, 1.5)
		k.fx.dust(k.figure.At, 24)
		t.Heat = 1
	}
	k.updateSign()
	k.moveTitleFoes(s)
	k.fx.update(k.level, k.wind)
	k.updateMotes()
}

// startTitle goes to a screen of it: the player goes on, as he does in the
// game, and so do the lights far off.
func (k *Look) startTitle(now *game.Scene) *title {
	calm, went := k.calm, k.title != nil
	if !k.shown || k.level == nil {
		calm = 0
	}
	k.restart()
	k.calm, k.over, k.win = calm, nil, nil
	if !went {
		k.figure = figure{}
	}
	var hues [16]byte
	for i := range hues {
		hues[i] = byte(i)
	}
	k.theme = headquarters(&hues, new([16]float64))
	k.fx.theme = &k.theme
	k.level = new(level)
	k.bullet, k.dark, k.wind, k.hurt = bullets{}, false, point{}, 0
	k.title = &title{Scene: now, Seen: map[string]int{}}
	return k.title
}

// readTitle finds the level in the shapes: it's drawn anew, in the colours a
// level's parts have, and read as any level is. The title's are in others.
func (k *Look) readTitle() {
	t := k.title
	t.drawn = len(t.Shapes)
	var b screen.Bitmap
	var hues [16]byte
	for _, st := range t.Shapes {
		if st.Shape.Name == titleSign && t.At == 0 {
			t.At = float64(t.signTop())
		}
		part := titleParts[st.Shape.Name]
		if part == 0 {
			continue
		}
		own := *st.Shape
		own.Rows = make([][]byte, len(st.Shape.Rows))
		for y, row := range st.Shape.Rows {
			own.Rows[y] = append([]byte(nil), row...)
			for x, c := range row {
				if c != 0 && c != pixel.Clear {
					own.Rows[y][x] = part
					hues[part] = c
				}
			}
		}
		st.Shape = &own
		pixel.Paint(&b, st)
	}
	if hues == ([16]byte{}) {
		return
	}
	if len(k.level.Girders) == 0 {
		k.power = 0 // it comes on
	}
	k.theme = headquarters(&hues, new([16]float64))
	k.level = readPixels(&b)
}

// signTop is the top of the sign, as the game has it now, or -1.
func (t *title) signTop() int {
	for _, st := range t.Shapes {
		if st.Shape.Name == titleSign {
			return st.Y
		}
	}
	return -1
}

func (t *title) signLeft() float64 {
	for _, st := range t.Shapes {
		if st.Shape.Name == titleSign {
			return float64(st.X)
		}
	}
	return 0
}

// updateSign lets the sign down as the game does, which moves it 2 lines every
// 5 frames.
func (k *Look) updateSign() {
	t := k.title
	want := float64(t.signTop())
	if want < 0 || t.At == want {
		return
	}
	left := t.signLeft()
	if !t.Moved {
		t.Moved = true
		for _, r := range k.level.Ropes { // they let go
			at := point{r.X, r.Bottom}
			k.fx.sparks(at, 22, k.theme.Girder, 1.0)
			k.fx.flash(at, k.theme.Girder, 50, 20)
		}
	}
	t.At = min(want, t.At+0.4)
	for _, x := range []float64{left + 9, left + signWide - 9} { // its jets
		k.fx.add(particle{At: point{x + between(-2.5, 2.5), t.At + signHigh + 1}, V: point{between(-0.12, 0.12), between(0.5, 1.1)},
			Colour: rgb{0.45, 0.65, 1}.mul(between(0.4, 0.9)), Size: between(0.3, 0.6), Life: between(8, 20), Streak: 3})
	}
	if t.At+signHigh >= signFloor && !t.Down {
		t.Down, t.Heat = true, 1
		k.fx.shake = max(k.fx.shake, 1.6)
		for x := 4.0; x < signWide; x += 7 {
			k.fx.dust(point{left + x, signFloor}, 3)
		}
		k.fx.flash(point{left + signWide/2, signFloor}, t.Sign, 90, 24)
	}
}

func (k *Look) drawTitle(front, shine canvas, behind bool) error {
	t := k.title
	k.drawStill(front, shine)
	for _, st := range t.Shapes {
		if ts := tubes[st.Shape.Name]; ts != nil && st.Shape.Name != titleName {
			at := point{float64(st.X), float64(st.Y)}
			if st.Y == 0 { // all of it on the screen, with its glow
				at.Y = 5
			}
			c := lights[10]
			for _, row := range st.Shape.Rows {
				for _, p := range row {
					if p != 0 && p != pixel.Clear {
						c = lights[p&0x0F]
					}
				}
			}
			wide := 1.5
			if st.Shape.Name == "presents" {
				wide = 1.0
			}
			k.drawTubes(front, shine, ts, at, wide, c, t.lit(st.Shape.Name))
		}
	}
	if behind {
		k.drawTitleMan(front, shine)
	}
	k.drawSign(front, shine)
	k.drawFoes(front, shine)
	if !behind {
		k.drawTitleMan(front, shine)
	}
	k.drawMotes(shine)
	k.drawParticles(shine)
	for _, w := range k.fx.waves {
		age := w.Age / waveLife
		shine.ring(w.At, 4+80*math.Sqrt(age), 0.9*(1-age)+0.1, rgb{0.4, 0.95, 1}.mul(0.32*(1-age)*(1-age)).opaque())
	}
	k.glows.draw(shine, k.glow)
	return k.drawTitlePanel(front, shine)
}

func (k *Look) drawTitleMan(front, shine canvas) {
	if k.figure.Shown {
		k.drawFigure(front, shine)
	}
}

// lit is how brightly the shape called name shines: it comes on as neon does.
func (t *title) lit(name string) float64 {
	age := float64(t.Age - t.Seen[name])
	if age > 45 {
		return 1
	}
	on := age / 45
	return on * (0.55 + 0.45*math.Copysign(1, math.Sin(age*1.1)*math.Sin(age*0.47)+on*1.5-0.4))
}

// drawTubes draws lettering in neon tubes, its top left at at.
func (k *Look) drawTubes(front, shine canvas, ts [][]point, at point, wide float64, c rgb, lit float64) {
	white := rgb{1, 1, 1}
	for _, t := range ts {
		ps := make([]point, len(t))
		for i, p := range t {
			ps[i] = p.add(at)
		}
		front.path(ps, wide+0.9, rgb{0.02, 0.018, 0.03}.opaque())
		front.path(ps, wide, c.mix(rgb{0.35, 0.35, 0.42}, 0.35).mul(0.2).opaque()) // the glass
		shine.path(ps, wide, c.mul(0.62*lit).opaque())
		shine.path(ps, wide*0.36, c.mix(white, 0.55).mul(0.8*lit).opaque())
	}
}

// drawSign draws the sign: a dark board in a frame of bulbs that run round it,
// on two cables till it's let go.
func (k *Look) drawSign(front, shine canvas) {
	t := k.title
	if t.signTop() < 0 {
		return
	}
	x0, y0 := t.signLeft(), t.At
	x1, y1 := x0+signWide, y0+signHigh
	mid := point{(x0 + x1) / 2, (y0 + y1) / 2}
	c, white := t.Sign, rgb{1, 1, 1}
	on := t.lit(titleSign)
	if !t.Moved {
		for _, r := range k.level.Ropes {
			front.line(point{r.X, r.Bottom - 1}, point{r.X, y0 + 1}, 0.8, steel.mul(1.6).opaque())
			front.circle(point{r.X, y0}, 1.4, steel.mul(2).opaque())
		}
	}
	// What's behind it doesn't show through.
	const cut = 3
	ps := []point{{x0 + cut, y0}, {x1 - cut, y0}, {x1, y0 + cut}, {x1, y1 - cut}, {x1 - cut, y1}, {x0 + cut, y1}, {x0, y1 - cut}, {x0, y0 + cut}}
	shine.polygon(ps, rgb{}.opaque())
	front.polygon(ps, rgb{0.030, 0.028, 0.045}.opaque())
	for y := y0 + 6; y < y1-4; y += 4 { // its slats
		front.line(point{x0 + 5, y}, point{x1 - 5, y}, 0.3, rgb{0.055, 0.052, 0.080}.opaque())
	}
	frame := append(ps, ps[0], ps[1])
	front.path(frame, 2.4, steel.mul(1.1).opaque())
	front.path(frame, 1.5, steel.mul(0.45).opaque())
	k.glows.spot(shine, mid, point{signWide * 0.55, 0}, signHigh*0.6, c.mul((0.10+0.30*t.Heat)*on))

	// The bulbs, a few pixels apart, all the way round.
	const nx, ny = 24, 7
	n := 0
	bulb := func(x, y float64) {
		run := math.Pow(0.5+0.5*math.Sin(float64(n)*math.Pi/2-k.time*7), 2)
		b := (0.22 + 0.78*run + 0.5*t.Heat) * on
		shine.circle(point{x, y}, 0.62, c.mix(white, 0.35).mul(b).opaque())
		k.glows.round(shine, point{x, y}, 2.4, c.mul(0.35*b))
		n++
	}
	const in = 0.4
	for i := range nx {
		bulb(x0+cut+(signWide-2*cut)*float64(i)/nx, y0+in)
	}
	for i := range ny {
		bulb(x1-in, y0+cut+(signHigh-2*cut)*float64(i)/ny)
	}
	for i := range nx {
		bulb(x1-cut-(signWide-2*cut)*float64(i)/nx, y1-in)
	}
	for i := range ny {
		bulb(x0+in, y1-cut-(signHigh-2*cut)*float64(i)/ny)
	}

	if _, ok := t.Seen[titleName]; ok {
		k.drawTubes(front, shine, tubes[titleName], point{x0 + 5, y0 + 4}, 2.0, c.mul(1+0.4*t.Heat), t.lit(titleName))
	}
	k.glows.draw(shine, k.glow)
}

// drawTitlePanel draws the lines of text at the bottom, where the original's
// are.
func (k *Look) drawTitlePanel(front, shine canvas) error {
	t := k.title
	if len(t.Fills) == 0 && len(t.Texts) == 0 {
		return nil
	}
	const bottom = screen.Height
	box := func(c canvas, x0, y0, x1, y1 float64, col rgb, a float64) {
		c.polygon([]point{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}}, col.alpha(a))
	}
	box(shine, 0, titlePanel, screen.Width, bottom, rgb{}, 1)
	box(front, 0, titlePanel, screen.Width, bottom, rgb{0.014, 0.012, 0.026}, 0.96)
	for _, f := range t.Fills {
		y, c := float64(f.Y)+0.5, lights[f.Colour&0x0F]
		shine.line(point{float64(f.X), y}, point{float64(f.X + f.Width), y}, 0.7, c.mul(0.85).opaque())
		k.glows.spot(shine, point{float64(f.X) + float64(f.Width)/2, y}, point{float64(f.Width) * 0.6, 0}, 3, c.mul(0.22))
	}
	k.glows.draw(shine, k.glow)
	colour := func(c int) rgb {
		if c == titleHue {
			return t.Sign
		}
		return lights[c&0x0F]
	}
	white := rgb{1, 1, 1}
	const big, small, lineHigh = 8.6, 6.8, 3.2
	for _, p := range t.Texts {
		cell, size, y := float64(p.Step()), small, float64(p.Y)+3.2
		if p.Letters {
			cell, size, y = 12, big, float64(p.Y)+lineHigh
		}
		if err := k.write(shine, p.Chars, float64(p.X), y, cell, size, colour(p.Colour).mix(white, 0.12).mul(0.95)); err != nil {
			return err
		}
	}
	if t.Ticker != nil {
		return k.drawTicker(shine, t.Ticker, colour, big, lineHigh)
	}
	return nil
}

// drawTicker draws the text running by, coming out of the dark and going into
// it at its window's ends.
func (k *Look) drawTicker(shine canvas, r *scene.Ticker, colour func(int) rgb, size, half float64) error {
	t := k.title
	cell := float64(t.LetterWidth)
	right := float64(r.X + r.Width)
	x := right - float64(t.TickerFrame*r.DX)/float64(r.Frames)
	y := float64(r.Y) + half
	for _, run := range r.Text {
		c := colour(run.Colour).mix(rgb{1, 1, 1}, 0.12)
		for i := range len(run.Chars) {
			at := point{x + cell/2, y}
			x += cell
			seen := min(1, (at.X-float64(r.X))/16, (right-at.X)/16)
			if seen <= 0 {
				continue
			}
			ch := run.Chars[i : i+1]
			if ch == "." { // a lamp
				pulse := 0.6 + 0.4*math.Sin(at.X*0.12+k.time*6)
				shine.circle(point{at.X, y + 1.6}, 1.0, c.mul(0.9*seen*pulse).opaque())
				k.glows.round(shine, point{at.X, y + 1.6}, 3, c.mul(0.35*seen*pulse))
				continue
			}
			if strings.TrimSpace(ch) == "" {
				continue
			}
			if err := k.write(shine, ch, at.X-cell/2, y, cell, size, c.mul(0.95*seen)); err != nil {
				return err
			}
		}
	}
	k.glows.draw(shine, k.glow)
	return nil
}

// titleLights are the lights of the lettering and the sign.
func (k *Look) titleLights(light func(at point, c rgb, radius float64)) {
	t := k.title
	if t == nil {
		return
	}
	if _, ok := t.Seen["epyx"]; ok {
		light(point{128, 40}, lights[10].mul(0.30*t.lit("epyx")), 95)
	}
	if t.signTop() >= 0 {
		b := t.lit(titleSign) * (0.30 + 0.5*t.Heat)
		for _, x := range []float64{0.2, 0.8} {
			light(point{t.signLeft() + signWide*x, t.At - 3}, t.Sign.mul(b), 58)
			if !t.Down { // else it's in the girder
				light(point{t.signLeft() + signWide*x, t.At + signHigh + 3}, t.Sign.mul(b), 58)
			}
		}
	}
}
