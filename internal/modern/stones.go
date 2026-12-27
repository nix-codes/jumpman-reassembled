package modern

import (
	"math"

	"jumpman/internal/game"
	"jumpman/internal/screen"
)

// Level 4's hellstones, which fall from above the player, bounce towards
// them and fall on. The original's are dots of 2 by 2 pixels; here they're
// burning rocks, which roll the way they go, trail fire, and strike sparks
// where they land.

// stoneLevel is the level with the stones. They have the bullets' sprite
// pattern, and it has no bullets.
const stoneLevel = 4

// firstStoneSprite is the first stone's place in the game's sprite table.
const firstStoneSprite = 4

// stoneSize is a stone's radius. The game lets its dot sink into what it
// lands on: a stone is drawn stoneLift higher, to land on top.
const (
	stoneSize = 2.1
	stoneLift = 1.6
)

var (
	stoneGlow = rgb{1.0, 0.31, 0.06}
	stoneRock = rgb{0.16, 0.085, 0.07}
)

// stone is one of the stones.
type stone struct {
	Shown       bool
	At          point // its middle, moving smoothly
	target      point // the middle of the game's dot, raised by stoneLift
	left, since int   // see follow
	rising      bool  // its last step was up
	Turn, spin  float64
	Heat        float64 // how much it flares up after a bounce, 1 to 0
	Trail       [12]point
}

// readStones takes in the stones the screen shows. There their order changes
// on every frame, and they're all alike: which is which the game's own
// sprite table says. That's a step ahead of the screen on some frames; then
// the screen still shows what it did.
func (k *Look) readStones(g *game.Game) {
	if g.Level != stoneLevel {
		k.stoneSprites = [4]screen.Sprite{}
		return
	}
	left := map[screen.Sprite]int{}
	for _, a := range g.Screen.Sprites {
		if a.Y == screen.SpriteListEnd {
			break
		}
		if a.Pattern == bulletPattern {
			left[a]++
		}
	}
	if len(left) == 0 {
		k.stoneSprites = [4]screen.Sprite{}
		return
	}
	now := [4]screen.Sprite(g.SpriteAttrs[firstStoneSprite:])
	for _, a := range now {
		if left[a]--; left[a] < 0 {
			return
		}
	}
	k.stoneSprites = now
}

// stoneAt is the middle of the dot of a stone's sprite, and whether it's
// one that shows.
func stoneAt(a screen.Sprite) (at point, shown bool) {
	y := int(a.Y) + 1
	if y > 0xE0 {
		y -= 256
	}
	return point{float64(a.X) + 5, float64(y) + 5}, a.Pattern == bulletPattern && y < screen.PlayHeight
}

func (k *Look) updateStones(g *game.Game) {
	k.readStones(g)
	for i := range k.stones {
		s := &k.stones[i]
		at, shown := stoneAt(k.stoneSprites[i])
		if !shown {
			s.Shown = false
			continue
		}
		target := at.add(point{0, -stoneLift})
		step := target.sub(s.target)
		if !s.Shown || step.len() > 10 { // dropped from the top
			*s = stone{Shown: true, At: target, target: target, Turn: float64(i) * 1.7, spin: 0.05}
			for j := range s.Trail {
				s.Trail[j] = target
			}
			step = point{}
		}
		if step != (point{}) {
			if step.Y < 0 && !s.rising {
				k.stoneLands(s.target.add(point{0, stoneSize}))
				s.Heat = 1
			}
			s.rising = step.Y < 0
			if step.X != 0 {
				s.spin = math.Copysign(0.16, step.X)
			}
		}
		s.At = follow(s.At, s.target, target, &s.left, &s.since)
		s.target = target
		s.Turn += s.spin
		s.Heat *= 0.92
		copy(s.Trail[1:], s.Trail[:])
		s.Trail[0] = s.At
		if between(0, 1) < 0.35 {
			k.ember(s.At.add(point{between(-1.5, 1.5), between(-2, 0.5)}))
		}
	}
}

// stoneLands is a stone landing at at. There's always one about to: it's
// kept small.
func (k *Look) stoneLands(at point) {
	k.fx.flash(at.add(point{0, -1}), stoneGlow.mul(0.7), 40, 12)
	k.fx.sparks(at.add(point{0, -0.5}), 7, stoneGlow, 0.7)
	k.fx.dust(at, 3)
}

// atStone reports whether a player whose feet are at p is at a stone.
func (k *Look) atStone(p point) bool {
	for _, s := range k.stones {
		if d := s.At.sub(p.add(point{0, -5})); s.Shown && math.Abs(d.X) < 9 && math.Abs(d.Y) < 11 {
			return true
		}
	}
	return false
}

func (k *Look) drawStones(front, shine canvas) {
	for i := range k.stones {
		s := &k.stones[i]
		if !s.Shown {
			continue
		}
		hot := 0.8 + 0.12*math.Sin(k.time*17+float64(i)*2.3) + 0.5*s.Heat
		for j := 1; j < len(s.Trail); j++ {
			d := s.Trail[j-1].sub(s.Trail[j])
			if d.len() == 0 {
				continue
			}
			fade := 1 - float64(j)/float64(len(s.Trail))
			c := rgb{0.9, 0.13, 0.03}.mix(stoneGlow, fade*fade)
			k.glows.spot(shine, s.Trail[j].lerp(s.Trail[j-1], 0.5), d.mul(1.6), 2.6*fade+0.3, c.mul(0.6*fade*hot))
		}
		k.glows.round(shine, s.At, 6.5, stoneGlow.mul(0.26*hot))

		// The rock: uneven, dark, glowing at its edge and in its cracks.
		around := func(turn, r float64) point {
			sin, cos := math.Sincos(s.Turn + turn)
			return s.At.add(point{r * cos, r * sin})
		}
		const corners = 8
		var rock []point
		for n := range corners {
			r := stoneSize * (0.92 + 0.13*math.Sin(float64(n*n)*2.1+float64(i)))
			rock = append(rock, around(float64(n)*2*math.Pi/corners, r))
		}
		front.polygon(rock, stoneRock.opaque())
		shine.path(append(rock, rock[0]), 0.4, stoneGlow.mul(0.6*hot).opaque())
		crack := rgb{1, 0.44, 0.13}.mul(hot).opaque()
		shine.path([]point{around(0.3, 1.8), around(1.1, 0.5), around(3.6, 0.6), around(3.2, 1.8)}, 0.5, crack)
		shine.path([]point{around(3.6, 0.6), around(5.0, 1.7)}, 0.4, crack)
	}
}

// stoneLights calls light for each stone's light.
func (k *Look) stoneLights(light func(at point, c rgb, radius float64)) {
	for i := range k.stones {
		if s := &k.stones[i]; s.Shown {
			// From above it: on a girder, it'd be in the girder's shadow.
			light(s.At.add(point{0, -1}), stoneGlow.mul(0.55+0.06*math.Sin(k.time*19+float64(i)*2)+0.3*s.Heat), 48)
		}
	}
}
