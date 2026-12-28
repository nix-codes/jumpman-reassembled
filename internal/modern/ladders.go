package modern

import (
	"math"

	"jumpman/internal/screen"
)

// Level 3's moving ladders. Each is three sprites, one under the other,
// which the game moves a step every few frames; here they glide. They
// hover: what drives them glows at both ends and streams out behind, so
// that it shows which way they're going, and flares up as they turn round.

// ladderPattern is the moving ladders' sprite pattern: 16 pixels of ladder,
// its left rail in the middle of pixels 3 and 4.
const ladderPattern = 0x08

const spriteHeight = 16

var driveGlow = rgb{0.36, 0.62, 1.0}

// movingLadder is a ladder that goes up and down.
type movingLadder struct {
	Shown       bool
	ladder              // where it's drawn
	target      point   // its top left, as the game has it
	left, since int     // see follow
	Way         float64 // 1 down, -1 up, 0 before it has moved
	Surge       float64 // how much it flares up, 1 to 0
}

// spriteLadders are the ladders among the sprites shown.
func spriteLadders(s *screen.Screen) []ladder {
	var ls []ladder
	for _, a := range s.Sprites {
		if a.Y == screen.SpriteListEnd {
			break
		}
		if a.Pattern != ladderPattern {
			continue
		}
		y := int(a.Y) + 1
		if y > 0xE0 {
			y -= 256
		}
		left, top := float64(a.X)+4, float64(y)
		found := false
		for i := range ls {
			if l := &ls[i]; l.Left == left {
				l.Top, l.Bottom = min(l.Top, top), max(l.Bottom, top+spriteHeight)
				found = true
			}
		}
		if !found {
			ls = append(ls, ladder{left, top, top + spriteHeight, firstRung})
		}
	}
	return ls
}

func (k *Look) updateLadders(s *screen.Screen) {
	for i := range k.ladders {
		k.ladders[i].Shown = false
	}
	// The game changes the sprites' order on every frame: a ladder is
	// known by its X, which stays.
	for _, l := range spriteLadders(s) {
		var m *movingLadder
		for i := range k.ladders {
			if k.ladders[i].Left == l.Left {
				m = &k.ladders[i]
			}
		}
		target := point{l.Left, l.Top}
		if m == nil {
			k.ladders = append(k.ladders, movingLadder{ladder: l, target: target})
			m = &k.ladders[len(k.ladders)-1]
		}
		m.Shown = true
		if d := target.Y - m.target.Y; d != 0 && math.Abs(d) <= 10 {
			way := math.Copysign(1, d)
			if m.Way == -way {
				m.Surge = 1
				k.fx.flash(m.end(-way), driveGlow, 60, 20)
				k.fx.sparks(m.end(-way), 12, driveGlow, 0.8)
			}
			m.Way = way
		}
		at := follow(point{m.Left, m.Top}, m.target, target, &m.left, &m.since)
		m.target = target
		m.Top, m.Bottom = at.Y, at.Y+l.Bottom-l.Top
		m.Surge *= 0.93
	}
	keep := k.ladders[:0]
	for _, m := range k.ladders {
		if !m.Shown {
			continue
		}
		keep = append(keep, m)
		if m.Way != 0 && between(0, 1) < 0.35+0.5*m.Surge { // from the foot of a rail
			at := m.end(-m.Way)
			at.X += math.Copysign(railGap/2, between(-1, 1)) + between(-0.4, 0.4)
			k.fx.add(particle{At: at, V: point{between(-0.08, 0.08), -m.Way * between(0.1, 0.5)},
				Colour: driveGlow.mul(between(0.4, 0.9)), Size: between(0.2, 0.4), Life: between(12, 30), Drag: 0.97, Streak: 2})
		}
	}
	k.ladders = keep
}

// end is the middle of the ladder's bottom (way 1) or top (-1).
func (m *movingLadder) end(way float64) point {
	y := m.Top
	if way > 0 {
		y = m.Bottom
	}
	return point{m.Left + railGap/2, y}
}

// drawLadder draws a ladder: its body, and its neon at a brightness, in
// t's colours.
func drawLadder(body, neon canvas, d ladder, bright float64, t *theme) {
	for _, x := range []float64{d.Left, d.Left + railGap} {
		body.line(point{x, d.Top}, point{x, d.Bottom}, 1.9, t.Rail.opaque())
		neon.line(point{x, d.Top + 0.3}, point{x, d.Bottom - 0.3}, 0.55, t.Ladder.mul(0.85*bright).opaque())
	}
	for y := d.Top + d.Rung; y < d.Bottom; y += 8 {
		body.line(point{d.Left, y}, point{d.Left + railGap, y}, 1.6, t.Rail.opaque())
		neon.line(point{d.Left + 0.8, y - 0.35}, point{d.Left + railGap - 0.8, y - 0.35}, 0.5, t.Ladder.mul(0.6*bright).opaque())
	}
}

func (k *Look) drawLadders(front, shine canvas, power float64) {
	power = max(0, power)
	for i := range k.ladders {
		m := &k.ladders[i]
		drawLadder(front, shine, m.ladder, power*(1.1+0.6*m.Surge), &k.theme)
		for _, way := range []float64{-1, 1} {
			bright := 0.45 // the end it's heading for
			if way == -m.Way {
				bright = 0.9 + 0.08*math.Sin(k.time*37+m.Left)
			}
			bright *= power * (1 + 0.8*m.Surge)
			for _, x := range []float64{-railGap / 2, railGap / 2} {
				at := m.end(way).add(point{x, 0})
				front.line(at.add(point{-0.7, 0}), at.add(point{0.7, 0}), 1.8, steel.mul(1.8).opaque())
				k.glows.spot(shine, at.add(point{0, way * 1.2}), point{0, 2 + 2*bright}, 1.6, driveGlow.mul(bright))
			}
		}
	}
}

// ladderLights calls light for each of the ladders' lights: one at each end.
func (k *Look) ladderLights(light func(at point, c rgb, radius float64)) {
	for i := range k.ladders {
		m := &k.ladders[i]
		for _, way := range []float64{-1, 1} {
			bright := 0.35
			if way == -m.Way {
				bright = 0.6
			}
			light(m.end(way), driveGlow.mul(bright*k.power*(1+0.8*m.Surge)), 48)
		}
	}
}
