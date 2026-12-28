package modern

import "math/rand/v2"

// Sparks, dust, debris and motes: decoration, which the game knows
// nothing of. They have their own random numbers.

type particle struct {
	At, V       point
	Colour      rgb
	Size        float64
	Life, Total float64 // frames left, and at first
	Fall        float64 // gravity
	Drag        float64
	Streak      float64 // how long it's drawn along its way, in frames
	Bounce      bool    // off the girders
}

// chunk is a piece of a girder or a ladder that a bomb's taking brought down.
type chunk struct {
	At, V      point
	Turn, Spin float64
	Size       float64
	Life       float64
	Glow       rgb
}

// flash is a light that fades.
type flash struct {
	At          point
	Colour      rgb
	Radius      float64
	Life, Total float64
}

// wave is a shock wave.
type wave struct {
	At       point
	Age      float64
	Strength float64
}

const waveLife = 40

type effects struct {
	particles []particle
	chunks    []chunk
	flashes   []flash
	waves     []wave
	shake     float64
	theme     *theme
}

const maxParticles = 1500

func between(a, b float64) float64 { return a + rand.Float64()*(b-a) }

func (e *effects) add(p particle) {
	if len(e.particles) < maxParticles {
		p.Total = p.Life
		e.particles = append(e.particles, p)
	}
}

func (e *effects) flash(at point, c rgb, radius, life float64) {
	e.flashes = append(e.flashes, flash{at, c, radius, life, life})
}

func (e *effects) wave(at point, strength float64) {
	if len(e.waves) == 4 {
		e.waves = e.waves[1:]
	}
	e.waves = append(e.waves, wave{at, 0, strength})
}

// sparks throws n sparks from at.
func (e *effects) sparks(at point, n int, c rgb, speed float64) {
	for range n {
		v := point{rand.NormFloat64(), rand.NormFloat64() - 0.35}.mul(speed * between(0.3, 1))
		e.add(particle{At: at, V: v, Colour: c.mul(between(0.6, 1.3)), Size: between(0.25, 0.55),
			Life: between(18, 55), Fall: 0.045, Drag: 0.975, Streak: 2.4, Bounce: true})
	}
}

// dust puffs up along the ground at at.
func (e *effects) dust(at point, n int) {
	for range n {
		e.add(particle{At: at.add(point{between(-2, 2), -0.3}), V: point{between(-0.35, 0.35), between(-0.18, 0)},
			Colour: rgb{0.045, 0.06, 0.07}, Size: between(0.9, 2.0), Life: between(16, 34), Drag: 0.94})
	}
}

// bombTaken is a bomb going out: a flash, a ring, sparks.
func (e *effects) bombTaken(at point) {
	e.flash(at, rgb{0.55, 1.0, 0.95}, 95, 34)
	e.wave(at, 2.6)
	e.sparks(at, 46, rgb{1.0, 0.62, 0.25}, 1.5)
	e.sparks(at, 34, e.theme.Defused, 1.0)
	e.shake = max(e.shake, 1.1)
}

// girderLost breaks up the tile of girder at at (its top left).
func (e *effects) girderLost(at point) {
	for range 5 {
		e.chunks = append(e.chunks, chunk{At: at.add(point{between(0, 8), between(0, 6)}),
			V: point{between(-0.4, 0.4), between(-0.9, 0.1)}, Spin: between(-0.2, 0.2), Size: between(1.2, 2.8), Life: 140, Glow: e.theme.Girder})
	}
	e.sparks(at.add(point{4, 3}), 14, e.theme.Broken, 0.9)
	e.flash(at.add(point{4, 3}), e.theme.BrokenLight, 45, 26)
	e.shake = max(e.shake, 1.8)
}

// update moves them on. wind, level 12's, blows the sparks along.
func (e *effects) update(l *level, wind point) {
	keep := e.particles[:0]
	for _, p := range e.particles {
		p.Life--
		if p.Life <= 0 {
			continue
		}
		p.V.Y += p.Fall
		if p.Bounce {
			p.V = p.V.add(wind.mul(0.03))
		}
		if p.Drag != 0 {
			p.V = p.V.mul(p.Drag)
		}
		next := p.At.add(p.V)
		if p.Bounce && l.solid(next) && !l.solid(p.At) {
			if !l.solid(point{next.X, p.At.Y}) {
				p.V.Y *= -0.45
			} else {
				p.V.X *= -0.45
			}
			next = p.At
		}
		p.At = next
		keep = append(keep, p)
	}
	e.particles = keep

	chunks := e.chunks[:0]
	for _, c := range e.chunks {
		c.Life--
		c.V.Y += 0.07
		c.At = c.At.add(c.V)
		c.Turn += c.Spin
		if c.Life > 0 && c.At.Y < 176 {
			chunks = append(chunks, c)
		}
	}
	e.chunks = chunks

	flashes := e.flashes[:0]
	for _, f := range e.flashes {
		if f.Life--; f.Life > 0 {
			flashes = append(flashes, f)
		}
	}
	e.flashes = flashes

	waves := e.waves[:0]
	for _, w := range e.waves {
		if w.Age++; w.Age < waveLife {
			waves = append(waves, w)
		}
	}
	e.waves = waves
	e.shake *= 0.88
}
