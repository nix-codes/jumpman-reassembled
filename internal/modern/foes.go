package modern

import (
	"math"

	"jumpman/internal/game"
	"jumpman/internal/screen"
)

// What moves on Jumpman's levels besides the player: the cartridge's hazards
// (package hazard). They share the sprites' patterns, so what a sprite is the
// level says. Each has its own way of showing: robots.go, bombsaway.go,
// blocks.go and vampires.go.

// foe is a sprite of a hazard's.
type foe struct {
	Shown       bool
	At          point // its sprite's top left, moving smoothly
	target      point // where the game has it
	left, since int   // see follow
	Pattern     byte  // of its sprite, and the frame before
	was         byte
	Colour      rgb
	Age         float64
	still       int     // frames since the game last moved it
	heading     point   // how it last moved
	Facing      float64 // -1 to 1, turning
	Phase       float64 // of its steps, or its wings
	Turn        float64 // radians
	Awake       float64 // 0 to 1, smoothly
	Heat        float64 // how much it flares up, 1 to 0
	Trail       [16]point
}

// foeKind is how a kind of hazard shows.
type foeKind struct {
	first, last byte  // its sprites' patterns
	middle      point // of what it shows, from its sprite's top left
	update      func(k *Look, i int, f *foe, fresh bool, step point)
	draw        func(k *Look, i int, f *foe, front, shine canvas)
	light       func(k *Look, f *foe) (at point, c rgb, radius float64)
}

var foeKinds = map[string]*foeKind{
	"robots":   {0xA4, 0xB8, point{5, 6}, (*Look).updateRobot, (*Look).drawRobot, (*Look).robotLight},
	"bombs":    {0xBC, 0xDC, point{4, 4}, (*Look).updateFallingBomb, (*Look).drawFallingBomb, (*Look).fallingBombLight},
	"blocks":   {0xA4, 0xA4, point{5, 5}, (*Look).updateBlock, (*Look).drawBlock, (*Look).blockLight},
	"vampires": {0xA4, 0xBC, point{5, 3.5}, (*Look).updateVampire, (*Look).drawVampire, (*Look).vampireLight},
}

// readFoes finds the kind of g's level's hazard, and its sprites as the
// screen shows them, always in the same order: the screen's changes. The
// game's own table, which has them in order, is a step ahead of the screen on
// some frames; then the screen still shows what it did.
func (k *Look) readFoes(g *game.Game) {
	level := g.Cartridge.Levels[g.Level-1]
	var kind *foeKind
	for _, h := range level.Hazards {
		if kind == nil {
			kind = foeKinds[h.Kind]
		}
	}
	if kind != k.foeKind {
		k.foeKind, k.foes, k.foeSprites = kind, nil, nil
	}
	if kind == nil {
		return
	}
	left, there := map[screen.Sprite]int{}, false
	for _, a := range g.Screen.Sprites {
		if a.Y == screen.SpriteListEnd {
			break
		}
		left[a]++
		there = there || a.Pattern >= kind.first && a.Pattern <= kind.last
	}
	if !there {
		k.foeSprites = nil
		return
	}
	now := g.SpriteAttrs[level.Sprites.First:][:level.Sprites.Count]
	for _, a := range now {
		if left[a]--; left[a] < 0 {
			return
		}
	}
	k.foeSprites = append(k.foeSprites[:0], now...)
}

func (k *Look) updateFoes(g *game.Game) {
	k.readFoes(g)
	k.updateBlasts()
	if len(k.foes) != len(k.foeSprites) {
		k.foes = make([]foe, len(k.foeSprites))
	}
	for i := range k.foes {
		f, a := &k.foes[i], k.foeSprites[i]
		at, shown := spriteAt(a)
		if !shown || a.Pattern < k.foeKind.first || a.Pattern > k.foeKind.last {
			*f = foe{}
			continue
		}
		step := at.sub(f.target)
		colour := lights[a.Colour&0x0F]
		fresh := !f.Shown || step.len() > 10
		if fresh {
			*f = foe{Shown: true, At: at, target: at, still: 1000, Facing: 1, Colour: colour}
			step = point{}
			for j := range f.Trail {
				f.Trail[j] = at.add(k.foeKind.middle)
			}
		}
		f.was, f.Pattern = f.Pattern, a.Pattern
		f.At = follow(f.At, f.target, at, &f.left, &f.since)
		f.target = at
		f.Age++
		if p := k.figure.Pose; p != tumbling && p != lying { // they wait while he dies
			f.still++
		}
		f.Heat *= 0.94
		f.Colour = f.Colour.mix(colour, 0.25)
		k.foeKind.update(k, i, f, fresh, step)
		if step != (point{}) {
			f.still, f.heading = 0, step
		}
		copy(f.Trail[1:], f.Trail[:])
		f.Trail[0] = k.foeMiddle(f)
	}
}

func (k *Look) foeMiddle(f *foe) point { return f.At.add(k.foeKind.middle) }

// foeAt is the foe that a player whose feet are at p is at, if any.
func (k *Look) foeAt(p point) *foe {
	for i := range k.foes {
		f := &k.foes[i]
		if d := p.add(point{0, -5}).sub(k.foeMiddle(f)); f.Shown && math.Abs(d.X) < 10 && math.Abs(d.Y) < 13 {
			return f
		}
	}
	return nil
}

func (k *Look) drawFoes(front, shine canvas) {
	for i := range k.foes {
		if f := &k.foes[i]; f.Shown {
			k.foeKind.draw(k, i, f, front, shine)
		}
	}
	k.drawBlasts(shine)
}

// foeLights calls light for each foe's light.
func (k *Look) foeLights(light func(at point, c rgb, radius float64)) {
	for i := range k.foes {
		if f := &k.foes[i]; f.Shown {
			light(k.foeKind.light(k, f))
		}
	}
	for _, b := range k.blasts {
		light(b.At.add(point{0, -4}), b.Colour.mul(0.7*b.fade()), 78)
	}
}

// drawTrail draws the light f leaves behind, across wide.
func (k *Look) drawTrail(shine canvas, f *foe, n int, wide, bright float64) {
	for j := 1; j < n; j++ {
		if d := f.Trail[j-1].sub(f.Trail[j]); d.len() > 0 {
			fade := 1 - float64(j)/float64(n)
			k.glows.spot(shine, f.Trail[j].lerp(f.Trail[j-1], 0.5), d.mul(1.5), wide*fade+0.3, f.Colour.mul(bright*fade))
		}
	}
}
