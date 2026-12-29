package modern

import (
	"math"
	"math/rand/v2"

	"jumpman/internal/cartridge"
	"jumpman/internal/game"
	"jumpman/internal/screen"
)

// The winning screen of Jumpman's games: the three command centers, near by.
// Those whose power the player has restored light up, floor by floor, and the
// fireworks go off behind them all, where and when the game's do.

type win struct {
	Towers []cartridge.Tower
	Age    int // frames
}

// How the lights come on: a floor every floorTime frames, from winStart on.
const (
	winStart  = 20
	floorTime = 9
)

var (
	windowGlow = rgb{1.0, 0.70, 0.24}
	mastGlow   = rgb{1.0, 0.16, 0.12}
)

// showsWin reports whether g is at the winning screen of one of Jumpman's
// games.
func showsWin(g *game.Game) bool {
	return g.Cartridge.Title == jumpmanTitle && g.Winning() != nil && g.Screen.On
}

// updateWin is Update on the winning screen.
func (k *Look) updateWin(w *game.Winning) {
	if k.win == nil {
		k.restart()
		var hues [16]byte
		for i := range hues {
			hues[i] = byte(i)
		}
		k.theme = headquarters(&hues, new([16]float64))
		k.level = new(level)
		k.figure = figure{}
		k.bullet, k.hurt, k.dark, k.wind = bullets{}, 0, false, point{}
		k.win = &win{Towers: w.Win.Towers}
	}
	k.shown, k.power, k.calm = true, 1, 1
	k.win.Age++
	for _, b := range w.Bursts {
		k.fx.firework(point{float64(b.X), float64(b.Y)}, lights[b.Colour&0x0F])
	}
	k.fx.update(k.level, k.wind)
	k.updateMotes()
}

// firework is a firework going off: a ball of sparks, a ring or a willow,
// which hang, then sink.
func (e *effects) firework(at point, c rgb) {
	e.flash(at, c.mix(rgb{1, 1, 1}, 0.25).mul(0.9), 85, 30)
	e.add(particle{At: at, Colour: rgb{1, 1, 1}, Size: 3, Life: 7})
	kind, n, speed := rand.IntN(4), 46, between(1.2, 1.8)
	turn, flat := between(0, math.Pi), between(0.35, 1)
	for i := range n {
		a := 2 * math.Pi * (float64(i) + between(-0.3, 0.3)) / float64(n)
		out := speed * math.Sqrt(between(0.05, 1))
		p := particle{At: at, Colour: c.mix(rgb{1, 1, 1}, between(0, 0.3)), Size: between(0.35, 0.6),
			Life: between(38, 64), Fall: 0.016, Drag: 0.955, Streak: 3.5}
		sin, cos := math.Sincos(a)
		d := point{cos, sin}
		switch kind {
		case 0: // a ring, seen at a slant
			out = speed
			s, c := math.Sincos(turn)
			d = point{cos*c - sin*flat*s, cos*s + sin*flat*c}
		case 1: // a willow: slow, and long in sinking
			out *= 0.75
			p.Life, p.Fall, p.Streak = between(70, 105), 0.022, 7
		}
		p.V = d.mul(out)
		e.add(p)
	}
}

// lit is how far the power is back on floor n of a tower, 0 to 1.
func (w *win) lit(t cartridge.Tower, n int) float64 {
	if !t.Lit {
		return 0
	}
	return max(0, min(1, float64(w.Age-winStart-n*floorTime)/14))
}

// The tower's outline: it's as wide as the original's up to the last two
// floors, which step in.
func towerSide(t cartridge.Tower, floor int) float64 {
	switch t.Floors - floor {
	case 1:
		return 6.5
	case 2:
		return 9.5
	}
	return cartridge.TowerWidth / 2
}

func (k *Look) drawWin(front, shine canvas) {
	w := k.win
	k.drawMotes(shine)
	k.drawParticles(shine)
	k.glows.draw(shine, k.glow)
	const foot = screen.PlayHeight
	black := rgb{}.opaque()
	wall, wallDark := rgb{0.085, 0.078, 0.110}, rgb{0.045, 0.040, 0.062}
	box := func(c canvas, x0, y0, x1, y1 float64, col rgb) {
		c.polygon([]point{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}}, col.opaque())
	}
	for i, t := range w.Towers {
		mid := float64(t.X) + cartridge.TowerWidth/2
		top := foot - float64(t.Floors*cartridge.FloorHeight)
		power := w.lit(t, t.Floors-1)
		edge := lights[7]

		// The mast, and its lamp: a warning until the power is back.
		front.line(point{mid, top}, point{mid, top - 11}, 0.9, wall.mul(1.6).opaque())
		front.line(point{mid - 3, top - 4}, point{mid + 3, top - 4}, 0.6, wall.mul(1.6).opaque())
		blink := math.Pow(0.5+0.5*math.Sin(k.time*2.6+float64(i)*1.7), 4)
		lamp := mastGlow.mul(0.15+0.85*blink).mix(edge, power)

		for n := range t.Floors {
			y1 := foot - float64(n*cartridge.FloorHeight)
			y0, side := y1-cartridge.FloorHeight, towerSide(t, n)
			box(shine, mid-side, y0, mid+side, y1, rgb{}) // the fireworks are behind it
			box(front, mid-side, y0, mid+side, y1, wall)
			box(front, mid-side, y0, mid-side*0.55, y1, wallDark)
			box(front, mid-side-0.9, y0, mid+side+0.9, y0+1.5, wall.mul(1.9)) // a ledge
			lit := w.lit(t, n)
			// Two windows a floor, as the original's, each of two panes.
			for _, x := range []float64{-side / 2, side / 2} {
				wide := side * 0.27
				for _, pane := range []float64{-1, 1} {
					at := point{mid + x + pane*(wide/2+0.25), y0 + 6.8}
					h := 2.7
					box(front, at.X-wide/2, at.Y-h, at.X+wide/2, at.Y+h, rgb{0.020, 0.022, 0.045})
					// Brightness runs up the tower.
					wave := 0.72 + 0.28*math.Sin(k.time*5-float64(n)*0.8)
					glow := windowGlow.mul(lit * wave)
					if lit == 0 && (n*7+i*5+int(x+20))%9 == 0 && pane > 0 {
						glow = windowGlow.mul(0.10) // someone has a candle
					}
					box(shine, at.X-wide/2+0.15, at.Y-h+0.15, at.X+wide/2-0.15, at.Y+h-0.15, glow)
				}
			}
			if lit > 0 {
				for _, s := range []float64{-1, 1} {
					shine.line(point{mid + s*side, y1 - 0.5}, point{mid + s*side, y0 + 1.8}, 0.55, edge.mul(0.75*lit).opaque())
				}
				shine.line(point{mid - side - 0.6, y0 + 0.4}, point{mid + side + 0.6, y0 + 0.4}, 0.45, edge.mul(0.55*lit).opaque())
			}
		}
		shine.circle(point{mid, top - 11}, 1.5, black)
		shine.circle(point{mid, top - 11}, 0.9, lamp.opaque())
		k.glows.round(shine, point{mid, top - 11}, 6, lamp.mul(0.7))
		if power > 0 {
			k.glows.spot(shine, point{mid, foot}, point{34, 0}, 9, windowGlow.mul(0.22*power))
		}
	}
	k.glows.draw(shine, k.glow)
}

// winLights are the lights of the towers with power.
func (k *Look) winLights(light func(at point, c rgb, radius float64)) {
	if k.win == nil {
		return
	}
	for _, t := range k.win.Towers {
		mid, h := float64(t.X)+cartridge.TowerWidth/2, float64(t.Floors*cartridge.FloorHeight)
		for _, up := range []float64{0.25, 0.75} {
			if p := k.win.lit(t, int(up*float64(t.Floors))); p > 0 {
				light(point{mid, screen.PlayHeight - up*h}, windowGlow.mul(0.42*p), 60)
			}
		}
	}
}
