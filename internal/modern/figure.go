package modern

import (
	"math"

	"jumpman/internal/game"
	"jumpman/internal/input"
	"jumpman/internal/screen"
)

// Jumpman, as a jointed figure. The game says where he is and which
// picture he's shown with; the picture gives the pose, whose hands, feet
// and body the figure moves towards smoothly.

type pose int

const (
	standing pose = iota
	running
	climbing
	riding // a rope
	leaping
	jumpingUp
	tumbling
	lying   // dead
	dancing // on the title's sign
)

// Player sprite patterns (data/tables.go and package game): the first of
// the two he's drawn with.
const (
	firstPlayerPattern = 0x0C
	lastPlayerPattern  = 0x9C
)

// playerSprite is the player's sprite among those shown: its place, top
// left, and its pattern.
func playerSprite(s *screen.Screen) (at point, pattern byte, ok bool) {
	for i, a := range s.Sprites[:len(s.Sprites)-1] {
		if a.Y == screen.SpriteListEnd {
			break
		}
		p := a.Pattern
		if p < firstPlayerPattern || p > lastPlayerPattern || (p-firstPlayerPattern)%8 != 0 || s.Sprites[i+1].Pattern != p+4 {
			continue
		}
		y := int(a.Y) + 1
		if y > 0xE0 {
			y -= 256
		}
		if y >= screen.Height {
			return point{}, 0, false // parked off screen
		}
		x := float64(a.X)
		if a.Colour&screen.EarlyClock != 0 {
			x -= 32
		}
		return point{x, float64(y)}, p, true
	}
	return point{}, 0, false
}

// playerSeen is how much of the player shows: the game fades him on level 15
// (the hazard gates) by the colour of his sprites, grey, black and then none.
func playerSeen(s *screen.Screen, fades bool) float64 {
	if !fades {
		return 1
	}
	for _, a := range s.Sprites {
		if a.Y == screen.SpriteListEnd {
			break
		}
		if p := a.Pattern; p >= firstPlayerPattern && p <= lastPlayerPattern && (p-firstPlayerPattern)%8 == 0 {
			switch a.Colour & 0x0F {
			case 0:
				return 0
			case 1:
				return 0.25
			case 14:
				return 0.6
			}
			return 1
		}
	}
	return 1
}

// poseOf is the pose of a sprite pattern, and which way it faces: -1, 1,
// or 0 for either.
func poseOf(pattern byte, j *game.Jumpman) (pose, float64) {
	if j.Jump.Dir == input.StickUp && !j.Fall.Falling && pattern >= 0x54 && pattern <= 0x6C {
		return jumpingUp, 0
	}
	switch {
	case pattern == 0x14:
		return leaping, -1
	case pattern == 0x1C:
		return leaping, 1
	case pattern == 0x24 || pattern == 0x2C:
		return lying, 0
	case pattern == 0x34 || pattern == 0x3C:
		return running, 1
	case pattern == 0x44 || pattern == 0x4C:
		return running, -1
	case pattern >= 0x54 && pattern <= 0x6C:
		return climbing, 0
	case pattern >= 0x74 && pattern <= 0x8C:
		return tumbling, 0
	case pattern >= 0x94:
		return riding, 0
	}
	return standing, 0
}

// joints are a pose's: from the middle of the feet, x forwards, y up, in
// game pixels. The knees and elbows follow from them.
type joints struct {
	Hip, Chest, Head point
	Feet, Hands      [2]point
}

func (a joints) lerp(b joints, k float64) joints {
	a.Hip, a.Chest, a.Head = a.Hip.lerp(b.Hip, k), a.Chest.lerp(b.Chest, k), a.Head.lerp(b.Head, k)
	for i := range 2 {
		a.Feet[i], a.Hands[i] = a.Feet[i].lerp(b.Feet[i], k), a.Hands[i].lerp(b.Hands[i], k)
	}
	return a
}

// stride is how far he runs, in pixels, in a cycle of both legs.
const stride = 12.0

// jointsOf are pose p's joints: phase is how far along its cycle it is
// (radians), t the time, in seconds.
func jointsOf(p pose, phase, t, rising float64) joints {
	sin, cos := math.Sincos(phase)
	switch p {
	case running:
		bob := 0.3 * math.Cos(2*phase)
		j := joints{Hip: point{0.1, 3.7 + bob}, Chest: point{0.9, 6.9 + bob}, Head: point{1.3, 9.0 + bob}}
		// The phase runs down. A foot is up as it swings forwards, and on
		// the ground as the body passes over it, half a stride.
		const reach = stride / 4
		j.Feet = [2]point{{reach * cos, math.Max(0, 1.9*sin)}, {-reach * cos, math.Max(0, -1.9*sin)}}
		j.Hands = [2]point{{0.8 - 2.4*cos, 4.7 + 0.6*math.Abs(cos)}, {0.8 + 2.4*cos, 4.7 + 0.6*math.Abs(cos)}}
		return j
	case climbing:
		return joints{Hip: point{0.25 * sin, 3.9}, Chest: point{0, 7.0}, Head: point{0, 9.0},
			Feet:  [2]point{{-2.7, 0.9 + 0.9*sin}, {2.7, 0.9 - 0.9*sin}},
			Hands: [2]point{{-3.2, 8.7 - 1.3*sin}, {3.2, 8.7 + 1.3*sin}}}
	case riding:
		return joints{Hip: point{-0.9, 3.8}, Chest: point{-1.0, 6.8}, Head: point{-0.9, 8.8},
			Feet:  [2]point{{0.6, 1.0 + 0.2*sin}, {0.2, 0.2 - 0.2*sin}},
			Hands: [2]point{{0.2, 9.6}, {0.2, 8.2}}}
	case leaping:
		up := joints{Hip: point{0, 4.0}, Chest: point{0.8, 7.1}, Head: point{1.2, 9.2},
			Feet: [2]point{{3.3, 2.4}, {-3.4, 1.2}}, Hands: [2]point{{3.8, 8.8}, {-3.0, 6.2}}}
		down := joints{Hip: point{-0.2, 3.9}, Chest: point{0.2, 7.0}, Head: point{0.5, 9.1},
			Feet: [2]point{{1.6, 0.5}, {-1.2, 0.3}}, Hands: [2]point{{2.9, 7.9}, {-2.9, 7.9}}}
		return down.lerp(up, rising)
	case jumpingUp: // arms and legs spread, as in the original's picture
		return joints{Hip: point{0, 4.0}, Chest: point{0, 7.0}, Head: point{0, 9.1},
			Feet: [2]point{{-3.9, 0.7}, {3.9, 0.7}}, Hands: [2]point{{-4.1, 9.7}, {4.1, 9.7}}}
	case tumbling:
		f, g := math.Sincos(t * 13)
		return joints{Hip: point{0, 4.0}, Chest: point{0, 6.8}, Head: point{0.2, 8.8},
			Feet: [2]point{{-2.6, 1.0 + f}, {2.6, 1.2 - f}}, Hands: [2]point{{-3.1, 7.8 + g}, {3.1, 7.6 - g}}}
	case dancing: // to and fro, an arm up by turns
		return joints{Hip: point{0.8 * sin, 3.7 - 0.3*math.Abs(cos)}, Chest: point{0.2 * sin, 6.8 - 0.3*math.Abs(cos)}, Head: point{0.5*sin + 0.2, 8.9 - 0.3*math.Abs(cos)},
			Feet:  [2]point{{-2.2, max(0, 1.1*sin)}, {2.2, max(0, -1.1*sin)}},
			Hands: [2]point{{-3.2, 7.3 + 2.4*sin}, {3.2, 7.3 - 2.4*sin}}}
	case lying:
		return joints{Hip: point{0, 4.0}, Chest: point{0.1, 7.0}, Head: point{0.5, 9.0},
			Feet: [2]point{{-1.2, 0.2}, {1.5, 0.6}}, Hands: [2]point{{-2.2, 8.4}, {2.3, 5.2}}}
	}
	b := 0.12 * math.Sin(t*2.2) // breathing
	return joints{Hip: point{0, 3.8}, Chest: point{0.1, 6.9 + b}, Head: point{0.3, 9.0 + b},
		Feet: [2]point{{-1.1, 0}, {1.1, 0}}, Hands: [2]point{{-1.6, 3.9 + b}, {1.7, 3.9 + b}}}
}

// figure is Jumpman as drawn.
type figure struct {
	Shown  bool
	At     point // the middle of the feet, moving smoothly
	target point
	left   int // frames to reach the target in
	since  int // frames since the target moved

	Pose   pose
	was    pose
	Joints joints
	Facing float64 // -1 to 1, turning
	facing float64
	Phase  float64
	Turn   float64 // the tumble, radians
	spin   float64
	Appear float64 // how much of him has appeared, from the feet up, 0 to 1
	Coming bool    // he's appearing
	Scarf  [8]point
	scarf  [8]point // where it was
	Seen   float64  // 1, but less as he fades on level 15, to 0
	Moved  bool     // he has just gone somewhere else at once
	From   point    // from here
}

// feet is the middle of the feet of a player whose sprite is at p: the
// figure is 10 pixels wide and high.
func feet(p point) point { return point{p.X + 5, p.Y + 10} }

// follow moves at towards a target that jumps every few frames, so that
// it gets there as the next jump is due.
func follow(at, old, target point, left, since *int) point {
	*since++
	if target != old {
		if target.sub(old).len() > 10 { // moved to somewhere else
			*left, *since = 0, 0
			return target
		}
		*left = 3
		if *since < 8 {
			*left = *since
		}
		*since = 0
	}
	if *left <= 0 {
		return target
	}
	at = at.lerp(target, 1/float64(*left))
	*left--
	return at
}

// update moves the figure on a frame. It reports whether he has just
// landed from a jump. wind is level 12's.
func (f *figure) update(g *game.Game, t float64, wind point) (landed bool) {
	sprite, pattern, ok := playerSprite(&g.Screen)
	title := g.Scene() // or nil
	seen := playerSeen(&g.Screen, title == nil && isJumpman(g.Cartridge) && hasHazard(g.ShownLevel(), "gates"))
	posed := title != nil && title.Posed
	if !ok {
		f.Shown = false
		return false
	}
	target := feet(sprite)
	if !f.Shown {
		*f = figure{Shown: true, Seen: seen, At: target, target: target, facing: 1, Facing: 1}
		f.Joints = jointsOf(standing, 0, t, 0)
		for i := range f.Scarf {
			f.Scarf[i] = target.add(point{-float64(i), -7})
		}
		f.scarf = f.Scarf
	}
	f.Seen += max(-0.05, min(0.12, seen-f.Seen))
	before := f.At
	jumped := target.sub(f.target).len() > 10
	if posed && !jumped {
		f.At = f.At.lerp(target, 0.12) // his steps are few
	} else {
		f.At = follow(f.At, f.target, target, &f.left, &f.since)
	}
	f.target = target
	f.Moved, f.From = jumped, before
	if jumped {
		for i := range f.Scarf {
			f.Scarf[i] = target.add(point{-f.facing * float64(i) * 0.5, -7})
		}
		f.scarf = f.Scarf
		before = f.At
	}
	moved := f.At.sub(before)

	f.was = f.Pose
	var face float64
	f.Pose, face = poseOf(pattern, &g.Jumpman)
	if posed && f.Pose == climbing {
		f.Pose = dancing
	}
	if face != 0 {
		f.facing = face
	}
	f.Facing += (f.facing - f.Facing) * 0.35

	switch f.Pose {
	case running:
		f.Phase -= math.Abs(moved.X) * 2 * math.Pi / stride
		if posed { // on the spot, nearly
			f.Phase -= 0.12
		}
	case dancing:
		f.Phase += 0.13
	case climbing:
		f.Phase += moved.Y * 2 * math.Pi / 10
	case riding:
		f.Phase += moved.Y * 0.4
	}
	switch f.Pose {
	case tumbling:
		if f.was != tumbling {
			f.spin = 0.2 * f.facing
		}
		if moved.X > 0.2 {
			f.spin = 0.2
		} else if moved.X < -0.2 {
			f.spin = -0.2
		}
		f.Turn += f.spin
	default:
		want := 0.0
		if f.Pose == lying {
			want = math.Pi / 2
			if f.spin < 0 {
				want = -want
			}
		}
		// The nearest way round.
		d := math.Remainder(want-f.Turn, 2*math.Pi)
		f.Turn += d * 0.3
	}

	rising := 1 - float64(g.Jumpman.Jump.Pos)/12
	k := 0.38
	if f.Pose == running || f.Pose == leaping || f.Pose == jumpingUp {
		k = 0.6
	}
	f.Joints = f.Joints.lerp(jointsOf(f.Pose, f.Phase, t, math.Max(0, math.Min(1, rising))), k)

	// As he appears, the game uncovers him from the feet up with masks
	// (PLAYER_APPEARS), sprites 8-11, which start 6 pixels above and rise
	// 10. In play they're parked elsewhere. At the top of the screen, where
	// level 2 starts, they go round from 0 to 255: the sum is in a byte.
	up := byte(g.Jumpman.Y) - 6 - byte(g.SpriteAttrs[8].Y)
	was := f.Coming
	f.Coming = title == nil && g.Page() == nil && (f.Pose == standing || f.Pose == climbing) && up < 10
	if f.Coming { // a tenth every 6 frames, smoothly
		if !was {
			f.Appear = 0
		}
		f.Appear = min(f.Appear+1.0/60, float64(up+1)/10)
	} else {
		f.Appear = 1
	}
	f.moveScarf(t, wind)
	return (f.was == leaping || f.was == jumpingUp) && (f.Pose == standing || f.Pose == running)
}

// place turns a joint into game coordinates.
func (f *figure) place(j point) point {
	const middle = 5
	x, y := j.X*f.Facing, j.Y-middle
	if f.Pose == climbing || f.Pose == jumpingUp {
		x = j.X
	}
	sin, cos := math.Sincos(f.Turn)
	low := 0.0
	if f.Pose == lying {
		low = 3.4 // lying on the floor, not over it
	}
	return point{f.At.X + x*cos + y*sin, f.At.Y - middle + low - (y*cos - x*sin)}
}

// moveScarf lets the scarf trail from the neck, in the wind. Once he lies
// dead it drops to the floor, out past his head, and stays there.
func (f *figure) moveScarf(t float64, blow point) {
	const link = 0.95
	floor := f.At.Y - 0.5 // where it lies, half its width up
	neck := f.place(f.Joints.Chest.lerp(f.Joints.Head, 0.35))
	out := math.Copysign(0.05, f.place(f.Joints.Head).X-f.place(f.Joints.Chest).X)
	for i := 1; i < len(f.Scarf); i++ {
		v := f.Scarf[i].sub(f.scarf[i]).mul(0.86)
		f.scarf[i] = f.Scarf[i]
		wind := point{-f.facing * (0.030 + 0.02*math.Sin(t*3)), 0.030 + 0.045*math.Sin(t*7+float64(i)*0.9)}
		wind = wind.add(blow.mul(0.07 + 0.03*math.Sin(t*11+float64(i))))
		if f.Pose == lying {
			wind = point{out, 0.06} // its weight
			if f.Scarf[i].Y >= floor {
				v.X *= 0.5
			}
		}
		f.Scarf[i] = f.Scarf[i].add(v).add(wind)
	}
	f.Scarf[0] = neck
	for range 4 {
		for i := 1; i < len(f.Scarf); i++ {
			d := f.Scarf[i].sub(f.Scarf[i-1])
			if l := d.len(); l > link {
				f.Scarf[i] = f.Scarf[i-1].add(d.mul(link / l))
			}
			if f.Pose == lying {
				f.Scarf[i].Y = min(f.Scarf[i].Y, floor)
			}
		}
	}
}

// bend is the knee or elbow between a and b, each part length long,
// bending to side (-1 or 1).
func bend(a, b point, length, side float64) point {
	d := b.sub(a)
	l := d.len()
	mid := a.lerp(b, 0.5)
	if l >= 2*length || l == 0 {
		return mid
	}
	h := math.Sqrt(length*length - l*l/4)
	return mid.add(point{-d.Y / l * h * side, d.X / l * h * side})
}
