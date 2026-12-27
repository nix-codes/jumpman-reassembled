package modern

import (
	"math"

	"jumpman/internal/screen"
)

// Level 11's hatchlings. A bomb taken leaves an egg, which opens in three
// steps and lets out a chaser that creeps after the player. The next bomb
// takes both away. The original's chaser is a star that grows arms and
// turns; here it's one of light, whose arms wriggle, with an eye on the player.

// The egg's and the chaser's sprite patterns, 4 frames each.
const (
	firstEggPattern    = 0xCC
	lastEggPattern     = 0xD8
	firstChaserPattern = 0xDC
	lastChaserPattern  = 0xE8
)

var (
	eggGlow    = rgb{0.40, 0.55, 1.0}
	eggShell   = rgb{0.16, 0.20, 0.38}
	chaserGlow = rgb{0.72, 0.46, 1.0}
)

// egg is the egg.
type egg struct {
	Shown bool
	Foot  point   // the middle of its foot
	step  int     // how far it's open, in the game's steps, 0 to 3
	Open  float64 // and smoothly, 0 to 1
	Heat  float64 // how much it flares up, 1 to 0
	Full  float64 // 1 with the chaser in it, then to 0
}

func (e *egg) middle() point { return e.Foot.add(point{0, -4.8}) }

// chaser is what comes out of it.
type chaser struct {
	Shown       bool
	At          point // its middle, moving smoothly
	target      point // where the game has it
	left, since int   // see follow
	pattern     byte
	Reach       float64 // its arms' length, growing smoothly
	Turn        float64
	Pulse       float64 // 1 at each of its steps, to 0
	Look        point   // where its eye turns, up to 1 long
	Trail       [24]point
}

func (k *Look) updateHatchling(s *screen.Screen) {
	e := &k.egg
	if as := spritesOf(s, firstEggPattern, lastEggPattern); len(as) > 0 {
		at, _ := spriteAt(as[0])
		foot, step := at.add(point{5, 10}), int(as[0].Pattern-firstEggPattern)/4
		if !e.Shown || e.Foot != foot {
			*e = egg{Shown: true, Foot: foot, Heat: 1, Full: 1}
			k.fx.flash(e.middle(), eggGlow, 60, 30)
		}
		if step > e.step {
			e.Heat = 1
			k.fx.sparks(e.middle(), 6+5*step, eggGlow, 0.5+0.2*float64(step))
			k.fx.flash(e.middle(), chaserGlow.mul(0.4+0.2*float64(step)), 50, 20)
		}
		e.step = step
		e.Open += (float64(step)/3 - e.Open) * 0.16
		e.Heat *= 0.94
		if step == 3 {
			e.Full *= 0.96
		}
	} else {
		*e = egg{}
	}

	c := &k.chaser
	as := spritesOf(s, firstChaserPattern, lastChaserPattern)
	if len(as) == 0 {
		if c.Shown {
			k.fx.flash(c.At, chaserGlow, 55, 22)
			k.fx.sparks(c.At, 26, chaserGlow, 1.0)
		}
		*c = chaser{}
		return
	}
	at, _ := spriteAt(as[0])
	at = at.add(point{5, 5})
	if !c.Shown || at.sub(c.target).len() > 10 {
		*c = chaser{Shown: true, At: at, target: at, Pulse: 1, Reach: 0.5}
		for i := range c.Trail {
			c.Trail[i] = at
		}
		k.fx.flash(at, chaserGlow.mul(0.7), 75, 26)
		k.fx.sparks(at, 16, chaserGlow, 1.0)
		k.fx.wave(at, 1.2)
	}
	if p := as[0].Pattern; p != c.pattern {
		c.pattern, c.Pulse = p, 1
	}
	c.At = follow(c.At, c.target, at, &c.left, &c.since)
	c.target = at
	reach := [4]float64{2.4, 3.4, 5.0, 5.4}[(c.pattern-firstChaserPattern)/4]
	c.Reach += (reach - c.Reach) * 0.14
	c.Pulse *= 0.92
	c.Turn += 0.045 + 0.10*c.Pulse
	if k.figure.Shown {
		d := k.figure.At.add(point{0, -5}).sub(c.At)
		if l := d.len(); l > 1 {
			c.Look = c.Look.lerp(d.mul(1/l), 0.1)
		}
	}
	copy(c.Trail[1:], c.Trail[:])
	c.Trail[0] = c.At
	if between(0, 1) < 0.2 {
		k.fx.add(particle{At: c.At.add(point{between(-3, 3), between(-3, 3)}), V: point{between(-0.12, 0.12), between(-0.12, 0.12)},
			Colour: chaserGlow.mul(between(0.3, 0.7)), Size: between(0.2, 0.4), Life: between(16, 40), Drag: 0.98})
	}
}

// atChaser reports whether a player whose feet are at p is at the chaser.
func (k *Look) atChaser(p point) bool {
	d := p.add(point{0, -5}).sub(k.chaser.At)
	return k.chaser.Shown && math.Abs(d.X) < 10 && math.Abs(d.Y) < 12
}

func (k *Look) drawHatchling(front, shine canvas) {
	if k.egg.Shown {
		k.drawEgg(front, shine)
	}
	c := &k.chaser
	if !c.Shown {
		return
	}
	white := rgb{1, 1, 1}
	bright := 0.8 + 0.45*c.Pulse
	for i := 1; i < len(c.Trail); i++ {
		if d := c.Trail[i-1].sub(c.Trail[i]); d.len() > 0 {
			fade := 1 - float64(i)/float64(len(c.Trail))
			k.glows.spot(shine, c.Trail[i], d.mul(2), 2.4*fade+0.4, chaserGlow.mul(0.05*fade))
		}
	}
	k.glows.round(shine, c.At, 9+2*c.Pulse, chaserGlow.mul(0.20*bright))
	const arms = 5
	for n := range arms { // they wriggle
		var arm []point
		for i := range 6 {
			along := float64(i) / 5
			turn := c.Turn + float64(n)*2*math.Pi/arms + 0.5*along*math.Sin(k.time*7+float64(n)*2.4-along*3)
			sin, cos := math.Sincos(turn)
			arm = append(arm, c.At.add(point{cos, sin}.mul(1.6+(c.Reach-1.6)*along)))
		}
		front.path(arm, 1.4, rgb{0.05, 0.03, 0.09}.opaque())
		shine.path(arm, 0.6, chaserGlow.mul(0.75*bright).opaque())
		k.glows.round(shine, arm[5], 1.1, chaserGlow.mix(white, 0.5).mul(0.6*bright))
	}
	front.circle(c.At, 2.1, rgb{0.07, 0.04, 0.12}.opaque())
	shine.ring(c.At, 2.0, 0.45, chaserGlow.mix(white, 0.15).mul(0.75*bright).opaque())
	eye := c.At.add(c.Look.mul(0.75))
	shine.circle(eye, 0.95, white.mul(0.95).opaque())
	k.glows.round(shine, eye, 1.8, white.mul(0.2*bright))
}

// drawEgg draws the egg: a cup with a jagged rim, and over it two halves
// that fall open to its sides.
func (k *Look) drawEgg(front, shine canvas) {
	e := &k.egg
	const wide, high = 4.0, 4.8
	m := e.middle()
	hot := 0.5 + 0.1*math.Sin(k.time*5) + 0.7*e.Heat
	// The rim, from left to right.
	const teeth = 6
	rim := make([]point, 0, teeth+1)
	for i := range teeth + 1 {
		y := -0.3
		if i%2 == 1 {
			y = -1.5
		}
		rim = append(rim, m.add(point{wide * (float64(i)/teeth*2 - 1), y}))
	}
	arc := func(from, to float64) (ps []point) {
		for i := range 9 {
			sin, cos := math.Sincos(from + (to-from)*float64(i)/8)
			ps = append(ps, m.add(point{wide * cos, -high * sin}))
		}
		return ps
	}
	// What's inside shines out as it opens.
	inside := chaserGlow.mix(rgb{1, 1, 1}, 0.4)
	k.glows.spot(shine, m.add(point{0, -1 - 2*e.Open}), point{0, 3 + 5*e.Open}, 3.2, inside.mul((0.12+0.5*e.Open*e.Full)*hot))
	k.glows.round(shine, m, 9, eggGlow.mul(0.22*hot))

	shell := func(ps []point) {
		front.polygon(ps, eggShell.opaque())
		shine.path(append(ps, ps[0]), 0.4, eggGlow.mul(0.55*hot).opaque())
	}
	shell(append(arc(math.Pi, 2*math.Pi), rim[teeth-1], rim[teeth-2], rim[3], rim[2], rim[1]))
	for _, side := range []float64{-1, 1} {
		var ps []point
		if side < 0 {
			ps = append(arc(math.Pi, math.Pi/2), rim[3], rim[2], rim[1])
		} else {
			ps = append(arc(0, math.Pi/2), rim[3], rim[4], rim[5])
		}
		hinge := m.add(point{side * wide, 0})
		sin, cos := math.Sincos(side * 2.1 * e.Open)
		for i, p := range ps {
			d := p.sub(hinge)
			ps[i] = hinge.add(point{d.X*cos - d.Y*sin, d.X*sin + d.Y*cos}.mul(1 - 0.35*e.Open))
		}
		shell(ps)
	}
	if e.Open < 0.9 { // cracks of light
		shine.path(rim, 0.45, inside.mul((1-e.Open)*(0.3+1.2*e.Open+0.6*e.Heat)).opaque())
	}
}

// hatchlingLights calls light for the egg's and the chaser's lights.
func (k *Look) hatchlingLights(light func(at point, c rgb, radius float64)) {
	if e := &k.egg; e.Shown {
		light(e.middle().add(point{0, -3}), eggGlow.mul(0.3+0.4*e.Heat), 45)
	}
	if c := &k.chaser; c.Shown {
		light(c.At, chaserGlow.mul(0.4+0.25*c.Pulse), 62)
	}
}
