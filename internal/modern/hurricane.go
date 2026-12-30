package modern

import (
	"math"

	"jumpman/internal/game"
	"jumpman/internal/screen"
)

// Level 12, HURRICANE: a wind that shoves the player to the right, and
// three birds that it blows along backwards, right and down, as it veers. Here the wind
// shows: streaks of air, racing clouds, and a scarf and sparks that are
// blown along. The birds beat their wings as the original's do, their heads
// into the wind.

// The birds' sprite patterns: their wings from right up to right down.
const (
	firstBirdPattern = 0xEC
	lastBirdPattern  = 0xFC
)

var (
	birdGlow = rgb{0.74, 0.86, 1.0}
	birdBody = rgb{0.34, 0.38, 0.46}
	birdEye  = rgb{1.0, 0.35, 0.12}
	airGlow  = rgb{0.35, 0.60, 0.80}
)

// bird is one of the birds.
type bird struct {
	Shown       bool
	At          point   // its sprite's top left, moving smoothly
	target      point   // where the game has it
	left, since int     // see follow
	Wing        float64 // 0 up to 1 down, moving smoothly
	Turn        float64 // from how the original draws it, radians
	Age         float64
}

// birdMiddle is the middle of a bird in its sprite.
var birdMiddle = point{8, 9}

func (b *bird) middle() point { return b.At.add(birdMiddle) }

// updateStorm takes in the birds, and the wind from how they go, or without
// any from how it pushes the player.
func (k *Look) updateStorm(s *screen.Screen, l *game.JuniorLevel) {
	if !l.Birds && !l.Wind {
		k.birds, k.gust, k.wind = nil, point{}, point{}
		return
	}
	k.moveBirds(s)
	if !l.Birds {
		k.gust = point{2, 0}
	}
	for i := range k.birds {
		if k.gust != (point{}) {
			// The original draws them for a wind that goes two across for
			// one down. All the way round they'd leave the game's sprites.
			k.birds[i].Turn += (0.6*(math.Atan2(k.gust.Y, k.gust.X)-math.Atan2(1, 2)) - k.birds[i].Turn) * 0.08
		}
	}

	k.wind = k.wind.lerp(k.gust, 0.05)
	k.blown = k.blown.add(k.wind)
	if k.wind.len() < 0.3 {
		return
	}
	for range 2 { // the air
		v := k.wind.mul(between(1.6, 3.2))
		at := point{between(-60, screen.Width), between(-40, screen.PlayHeight)}
		k.fx.add(particle{At: at, V: v, Colour: airGlow.mul(between(0.08, 0.30)), Size: between(0.15, 0.35),
			Life: between(24, 50), Streak: between(4, 9)})
	}
	for i := range k.motes {
		k.motes[i] = k.motes[i].add(k.wind.mul(0.5 + 0.1*float64(i%5)))
	}
}

// moveBirds takes in the birds, and how far they go in a step.
func (k *Look) moveBirds(s *screen.Screen) {
	for i := range k.birds {
		k.birds[i].Shown = false
	}
	// The game changes the sprites' order on every other frame: a bird is
	// the nearest to where it was.
	for _, a := range spritesOf(s, firstBirdPattern, lastBirdPattern) {
		at, _ := spriteAt(a)
		var b *bird
		for i := range k.birds {
			if o := &k.birds[i]; !o.Shown && at.sub(o.target).len() < 5 && (b == nil || at.sub(o.target).len() < at.sub(b.target).len()) {
				b = o
			}
		}
		wing := float64(a.Pattern-firstBirdPattern) / 16
		if b == nil { // it has come in, at the left or the top
			k.birds = append(k.birds, bird{At: at, target: at, Wing: wing})
			b = &k.birds[len(k.birds)-1]
		}
		b.Shown = true
		if d := at.sub(b.target); d != (point{}) {
			k.gust = d
		}
		b.At = follow(b.At, b.target, at, &b.left, &b.since)
		b.target = at
		b.Wing += (wing - b.Wing) * 0.4
		b.Age++
	}
	keep := k.birds[:0]
	for _, b := range k.birds {
		if b.Shown {
			keep = append(keep, b)
		}
	}
	k.birds = keep
}

// atBird reports whether a player whose feet are at p is at a bird.
func (k *Look) atBird(p point) bool {
	for i := range k.birds {
		if d := p.add(point{0, -5}).sub(k.birds[i].middle()); math.Abs(d.X) < 13 && math.Abs(d.Y) < 14 {
			return true
		}
	}
	return false
}

func (k *Look) drawBirds(front, shine canvas) {
	for i := range k.birds {
		b := &k.birds[i]
		there := min(1, b.Age/8)
		sin, cos := math.Sincos(b.Turn)
		at := func(x, y float64) point { // from the sprite's coordinates
			d := point{x, y}.sub(birdMiddle)
			return b.middle().add(point{d.X*cos - d.Y*sin, d.X*sin + d.Y*cos})
		}
		k.glows.round(shine, b.middle(), 12, birdGlow.mul(0.13*there))

		// Its wings go from up right to down left, past its body.
		wing := func(shift point, size, bright float64) {
			front1, back1 := point{4.8, 7.6}.add(shift), point{11, 11}.add(shift)
			root := front1.lerp(back1, 0.5)
			tip := root.add(point{13.6, 1.8}.lerp(point{0.6, 15}, b.Wing).sub(birdMiddle).mul(size))
			span := tip.sub(root)
			lead := front1.lerp(tip, 0.5).add(point{-0.9, 0.35 - 0.7*b.Wing}.mul(span.len() / 9))
			edge := func(along, out float64) point { // of its feathers
				return back1.lerp(tip, along).add(point{0.9, 0.5}.mul(out * span.len() / 9))
			}
			var ps []point
			for _, p := range []point{front1, lead, tip, edge(0.8, 0.9), edge(0.68, 0.1), edge(0.52, 1.1), edge(0.40, 0.2), edge(0.24, 1), back1} {
				ps = append(ps, at(p.X, p.Y))
			}
			front.polygon(ps, birdBody.mul(bright).alpha(there))
			shine.path(ps[:3], 0.4, birdGlow.mul(0.6*bright*there).opaque())
			shine.path(ps[2:], 0.22, birdGlow.mul(0.28*bright*there).opaque())
		}
		wing(point{1.4, -0.7}, 0.86, 0.6)
		body := []point{at(0, 4.5), at(2.2, 4.4), at(3.4, 5.2), at(5, 6.9), at(8.4, 8.2), at(11.6, 10.4), at(16, 12.2),
			at(15.6, 13.4), at(11.6, 12.9), at(8, 12), at(5.2, 9.8), at(3.6, 7), at(2.2, 6), at(0, 5)}
		front.polygon(body, birdBody.mul(1.15).alpha(there))
		shine.path(body[1:7], 0.35, birdGlow.mul(0.6*there).opaque())
		wing(point{}, 1, 1)
		shine.line(at(0, 4.75), at(1.5, 5), 0.6, rgb{1, 0.68, 0.25}.mul(0.85*there).opaque()) // its beak
		shine.circle(at(2.5, 5.1), 0.4, birdEye.mul(there).opaque())
	}
}

// birdLights calls light for each bird's light.
func (k *Look) birdLights(light func(at point, c rgb, radius float64)) {
	for i := range k.birds {
		b := &k.birds[i]
		light(b.middle(), birdGlow.mul(0.28*min(1, b.Age/8)), 44)
	}
}
