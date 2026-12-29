package modern

import (
	"math"
	"slices"

	"jumpman/internal/cartridge"
	"jumpman/internal/game"
	"jumpman/internal/hazard"
	"jumpman/internal/screen"
)

// What moves on Jumpman's levels besides the player: the cartridge's hazards
// (package hazard). They share the sprites' patterns, so what a sprite is the
// level says. Each has its own way of showing, in a file of its own.

// foe is a sprite of a hazard's.
type foe struct {
	Shown       bool
	kind        *foeKind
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
	Joints      joints // of one shaped as the player (puppets.go)
}

// foeKind is how a kind of hazard shows.
type foeKind struct {
	first, last byte  // its sprites' patterns
	middle      point // of what it shows, from its sprite's top left
	update      func(k *Look, i int, f *foe, fresh bool, step point)
	draw        func(k *Look, i int, f *foe, front, shine canvas)
	light       func(k *Look, f *foe) (at point, c rgb, radius float64)
	gone        func(k *Look, f *foe) // if set: it's no longer where it was
	harmless    bool                  // it doesn't kill
}

// foeKinds are the hazards' by their names. Those that have sprites unlike in
// kind, as the saucers and the shots at them, are two.
var foeKinds map[string][]*foeKind

func hazardKinds() map[string][]*foeKind {
	return map[string][]*foeKind{
		"robots": {{first: 0xA4, last: 0xB8, middle: point{5, 6},
			update: (*Look).updateRobot, draw: (*Look).drawRobot, light: (*Look).robotLight}},
		"bombs": {{first: 0xBC, last: 0xDC, middle: point{4, 4},
			update: (*Look).updateFallingBomb, draw: (*Look).drawFallingBomb, light: (*Look).fallingBombLight}},
		"blocks": {{first: 0xA4, last: 0xA4, middle: point{5, 5}, harmless: true,
			update: (*Look).updateBlock, draw: (*Look).drawBlock, light: (*Look).blockLight}},
		"vampires": {{first: 0xA4, last: 0xBC, middle: point{5, 3.5},
			update: (*Look).updateVampire, draw: (*Look).drawVampire, light: (*Look).vampireLight}},
		"saucers": {
			{first: 0xA4, last: 0xB8, middle: point{5, 6}, gone: (*Look).saucerGone,
				update: (*Look).updateSaucer, draw: (*Look).drawSaucer, light: (*Look).saucerLight},
			{first: 0xBC, last: 0xBC, middle: point{1, 1}, harmless: true,
				update: (*Look).updateShot, draw: (*Look).drawShot, light: (*Look).shotLight},
		},
		"rungs": {{first: 0xA4, last: 0xA4, middle: point{5, 5}, harmless: true,
			update: (*Look).updateRung, draw: (*Look).drawRung, light: (*Look).rungLight}},
		"prizes": {prizeKind(0xA8)},
		"pieces": {{first: 0xA4, last: 0xA8, middle: point{3, 3}, gone: (*Look).pieceGone,
			update: (*Look).updatePiece, draw: (*Look).drawPiece, light: (*Look).pieceLight}},
		"flames": {{first: 0xA4, last: 0xB8, middle: point{12, 5}, harmless: true,
			update: (*Look).updateFlame, draw: (*Look).drawFlame, light: (*Look).flameLight}},
		"runaways": {{first: 0xA4, last: 0xA4, middle: point{runawayMiddle, runawayMiddle}, harmless: true, gone: (*Look).runawayGone,
			update: (*Look).updateRunaway, draw: (*Look).drawRunaway, light: (*Look).runawayLight}},
		"hunters": {{first: 0xA4, last: 0xB8, middle: point{6, 5},
			update: (*Look).updateHunter, draw: (*Look).drawHunter, light: (*Look).hunterLight}},
		"hail": {{first: 0xA4, last: 0xA4, middle: point{1.5, 1},
			update: (*Look).updateHail, draw: (*Look).drawHailstone, light: (*Look).hailLight}},
		"dragons": {
			{first: firstDragonPattern, last: firstSwordPattern - 1, middle: point{6, 5}, gone: (*Look).dragonGone,
				update: (*Look).updateDragon, draw: (*Look).drawDragon, light: (*Look).dragonLight},
			{first: firstSwordPattern, last: lastSwordPattern, middle: point{6, 3}, harmless: true,
				update: (*Look).updateSword, draw: (*Look).drawSword, light: (*Look).swordLight},
		},
		"platforms": {{first: 0xA4, last: 0xB0, middle: point{12, 3}, harmless: true,
			update: (*Look).updatePlatform, draw: (*Look).drawPlatform, light: (*Look).platformLight}},
		"roost": {{first: 0xA4, last: 0xC4, middle: point{6, 4},
			update: (*Look).updateRoost, draw: (*Look).drawRoost, light: (*Look).roostLight}},
		"balls": {{first: 0xA4, last: 0xB0, middle: point{6, 3},
			update: (*Look).updateBall, draw: (*Look).drawBall, light: (*Look).ballLight}},
		"slideladder": {
			{first: slidingRungs, last: slidingRung, middle: point{6, 8}, harmless: true,
				update: (*Look).updateSliding, draw: (*Look).drawSliding, light: (*Look).slidingLight},
			{first: slidingRung + 4, last: slidingRung + 4, middle: point{6, 1},
				update: (*Look).updateMark, draw: (*Look).drawMark, light: (*Look).markLight},
		},
		"flakes": {{first: 0xA4, last: 0xC0, middle: point{6, 4}, harmless: true,
			update: (*Look).updateFlake, draw: (*Look).drawFlake, light: (*Look).flakeLight}},
		"shadows": {{first: 0xA4, last: 0xFC, middle: point{6, 5}, gone: (*Look).shadowGone,
			update: (*Look).updateShadow, draw: (*Look).drawShadow, light: (*Look).shadowLight}},
		"gunmen": {{first: 0xA4, last: 0xB8, middle: point{6, 5}, harmless: true, gone: (*Look).gunmanGone,
			update: (*Look).updateGunman, draw: (*Look).drawGunman, light: (*Look).gunmanLight}},
		"seekers": {{first: 0xA4, last: 0xB0, middle: point{6, 6},
			update: (*Look).updateSeeker, draw: (*Look).drawSeeker, light: (*Look).seekerLight}},
		"elevators": {{first: 0xA4, last: 0xA8, middle: point{12, 3}, harmless: true,
			update: (*Look).updatePlatform, draw: (*Look).drawElevator, light: (*Look).platformLight}},
		"keys": {{first: 0xA4, last: 0xA4, middle: point{6, 4},
			update: (*Look).updateKey, draw: (*Look).drawKey, light: (*Look).keyLight}},
		"gates": {prizeKind(0xA4)}, // the gates themselves aren't sprites (gates.go)
	}
}

func init() { // here, as the kinds' functions use the table
	foeKinds = hazardKinds()
}

// readFoes finds the kinds of g's level's hazards, and their sprites as the
// screen shows them, always in the same order: the screen's changes. The
// game's own table, which has them in order, is a step ahead of the screen on
// some frames; then the screen still shows what it did.
func (k *Look) readFoes(g *game.Game) {
	level := g.ShownLevel()
	k.foeKinds = k.foeKinds[:0]
	for _, h := range level.Hazards {
		k.foeKinds = append(k.foeKinds, foeKinds[h.Kind]...)
	}
	left, there := map[screen.Sprite]int{}, false
	for _, a := range g.Screen.Sprites {
		if a.Y == screen.SpriteListEnd {
			break
		}
		left[a]++
		there = there || k.kindOf(a.Pattern) != nil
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

// hasHazard reports whether l has the hazard called name, with sprites or not.
func hasHazard(l *cartridge.Level, name string) bool {
	return slices.ContainsFunc(l.Hazards, func(h hazard.Config) bool { return h.Kind == name })
}

// kindOf is what a sprite with that pattern is on this level, or nil.
func (k *Look) kindOf(pattern byte) *foeKind {
	for _, o := range k.foeKinds {
		if pattern >= o.first && pattern <= o.last {
			return o
		}
	}
	return nil
}

// has reports whether the level has the hazard called name.
func (k *Look) has(name string) bool {
	return len(foeKinds[name]) > 0 && slices.Contains(k.foeKinds, foeKinds[name][0])
}

func (k *Look) updateFoes(g *game.Game) {
	k.readFoes(g)
	k.moveFoes()
}

// moveFoes moves them to where foeSprites are.
func (k *Look) moveFoes() {
	k.updateBlasts()
	if len(k.foes) != len(k.foeSprites) {
		for i := range k.foes {
			k.foeGone(&k.foes[i])
		}
		k.foes = make([]foe, len(k.foeSprites))
	}
	for i := range k.foes {
		f, a := &k.foes[i], k.foeSprites[i]
		at, shown := spriteAt(a)
		kind := k.kindOf(a.Pattern)
		if !shown || kind == nil {
			k.foeGone(f)
			*f = foe{}
			continue
		}
		step := at.sub(f.target)
		colour := lights[a.Colour&0x0F]
		fresh := !f.Shown || step.len() > 10 || f.kind != kind
		if fresh {
			k.foeGone(f)
			*f = foe{Shown: true, kind: kind, At: at, target: at, still: 1000, Facing: 1, Colour: colour}
			step = point{}
			for j := range f.Trail {
				f.Trail[j] = at.add(kind.middle)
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
		kind.update(k, i, f, fresh, step)
		if step != (point{}) {
			f.still, f.heading = 0, step
		}
		copy(f.Trail[1:], f.Trail[:])
		f.Trail[0] = k.foeMiddle(f)
	}
}

func (k *Look) foeMiddle(f *foe) point { return f.At.add(f.kind.middle) }

// foeGone is f no longer being where it was: gone, or somewhere else at once.
func (k *Look) foeGone(f *foe) {
	if f.Shown && f.kind.gone != nil {
		f.kind.gone(k, f)
	}
}

// foeAt is the foe that a player whose feet are at p is at, if any.
func (k *Look) foeAt(p point) *foe {
	for i := range k.foes {
		f := &k.foes[i]
		if !f.Shown {
			continue
		}
		if d := p.add(point{0, -5}).sub(k.foeMiddle(f)); math.Abs(d.X) < 10 && math.Abs(d.Y) < 13 {
			return f
		}
	}
	return nil
}

func (k *Look) drawFoes(front, shine canvas) {
	for i := range k.foes {
		if f := &k.foes[i]; f.Shown {
			f.kind.draw(k, i, f, front, shine)
		}
	}
	k.drawBlasts(shine)
}

// foeLights calls light for each foe's light.
func (k *Look) foeLights(light func(at point, c rgb, radius float64)) {
	for i := range k.foes {
		if f := &k.foes[i]; f.Shown {
			light(f.kind.light(k, f))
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
