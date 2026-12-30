package modernsound

import (
	"math"
	"reflect"
	"slices"

	"jumpman/internal/cartridge"
	"jumpman/internal/game"
	"jumpman/internal/hazard"
	"jumpman/internal/screen"
	"jumpman/internal/sound"
	"jumpman/internal/soundset"
)

// The sounds of the hazards on Jumpman's levels 2-30: where they are, and
// what plays them. Level 4's blocks and level 26's gunmen fire with the
// bullets', and the levels not named here have none of their own.

// The hazards whose sounds others have too, by their kinds in the cartridge.
// What a level has is told by them, never by its number.
const (
	blocks  = "blocks"
	saucers = "saucers"
	dragons = "dragons"
	gunmen  = "gunmen"
)

// has reports whether the level being played has a hazard of a kind.
func has(g *game.Game, kind string) bool {
	return slices.ContainsFunc(g.ShownLevel().Hazards, func(h hazard.Config) bool { return h.Kind == kind })
}

// isDrawn reports whether the level has a second screen, which is heard being
// drawn. It may be asked outside a level.
func isDrawn(g *game.Game) bool {
	if g.Level < 1 || int(g.Level) > len(g.Cartridge.Levels) {
		return false
	}
	l := &g.Cartridge.Levels[g.Level-1]
	return l.Second != nil || slices.ContainsFunc(l.Variants, func(v cartridge.Variant) bool { return v.Level.Second != nil })
}

// The areas of the held sounds, whose notes change all the time, so that
// they aren't found by them.
const (
	jmWhistle = 10 // level 3's falling bombs, level 6's saucers, and one of level 30's screen's tones
	jmDraws   = 2  // the other of the screen's
	jmHiss    = 1  // level 17's birds
)

// The falling bombs' sprites: 4 pictures of one falling, then 5 of it
// exploding.
const (
	jmBombFalls    = 0xBC
	jmBombExplodes = 0xCC
)

// The saucers' sprites: 2 pictures of one flying, then 4 of it falling, and
// the shots at them.
const (
	jmSaucerFalls = 0xAC
	jmSaucerShot  = 0xBC
)

// Level 17's birds' pictures from the first that flies at him and the first
// that rises, a flake's as it's heard, and a ball's colour.
const (
	jmBirdFlies = 0xA8
	jmBirdRises = 0xB8
	jmFlakeRing = 0xB4
	jmBallWhite = 15
)

// jmFoe is a hazard's sprite: where it is, for how many frames it has been,
// and what it shows. One that's gone is where it was last.
type jmFoe struct {
	x, y    int
	pattern byte
	shown   bool
	still   int
	waited  int  // still, the frame before
	came    bool // it has just come
	turned  bool // it has just turned, from going down to going up
	up      bool // it went up last
	fell    bool // its picture has just become a falling saucer's
	changed bool // its picture is another than the frame before
	colour  byte
	left    int // 2 as it goes from where it was, or to somewhere else, 1 the frame after
	from    int // and that's where, across
}

// watchFoes takes in where the level's hazards are.
func (w *jmWatcher) watchFoes(g *game.Game) {
	at := g.ShownLevel().Sprites
	now := g.SpriteAttrs[at.First:][:at.Count]
	if len(w.foes) != len(now) {
		w.foes = make([]jmFoe, len(now))
	}
	for i, a := range now {
		x, y := int(a.X), int(a.Y)
		if a.Colour&screen.EarlyClock != 0 {
			x -= 32
		}
		if y > 0xE0 { // coming in from above
			y -= 256
		}
		f := &w.foes[i]
		was := *f
		f.waited = f.still
		f.shown = y < screen.PlayHeight
		f.came = f.shown && !was.shown
		if !f.shown {
			x, y = f.x, f.y
		}
		if y != was.y {
			f.up = y < was.y
		}
		f.turned = f.shown && was.shown && f.up && !was.up
		f.fell = a.Pattern >= jmSaucerFalls && a.Pattern < jmSaucerShot && was.pattern < jmSaucerFalls
		if f.still++; f.x != x || f.y != y {
			f.still = 0
		}
		const leap = 16 // pixels: more than any goes in a step
		if f.left = max(was.left-1, 0); was.shown && (!f.shown || max(x-was.x, was.x-x, y-was.y, was.y-y) > leap) {
			f.left, f.from = 2, was.x
		}
		f.changed, f.colour = a.Pattern != was.pattern, a.Colour&0xF
		f.x, f.y, f.pattern = x, y, a.Pattern
	}
}

func (f *jmFoe) pan() float64 { return pan(float64(f.x) + 5) }

// setOff is where the robots are that a bomb sets off, all those waiting:
// the ones that have stood still the longest. It's between them.
func (w *jmWatcher) setOff() float64 {
	const waiting = 12 // frames: more than from one step to the next
	longest := 0
	for _, f := range w.foes {
		longest = max(longest, f.waited)
	}
	sum, n := 0.0, 0
	for _, f := range w.foes {
		if f.waited >= min(waiting, longest) {
			sum += f.pan()
			n++
		}
	}
	return sum / float64(max(n, 1))
}

// whistling is the bomb that whistles, or the saucer: the last of those
// falling, or -1.
func (w *jmWatcher) whistling(saucer bool) int {
	from, to := byte(jmBombFalls), byte(jmBombExplodes)
	if saucer {
		from, to = jmSaucerFalls, jmSaucerShot
	}
	for i := len(w.foes) - 1; i >= 0; i-- {
		if f := w.foes[i]; f.shown && f.pattern >= from && f.pattern < to {
			return i
		}
	}
	return -1
}

// exploding is where a bomb begins to explode: the lowest of those that
// aren't yet, as its sprite is a frame late.
func (w *jmWatcher) exploding() float64 {
	at, lowest := 0.0, -1000
	for _, f := range w.foes {
		if !f.shown || f.pattern < jmBombFalls || f.pattern > jmBombExplodes || f.y <= lowest {
			continue
		}
		at, lowest = pan(float64(f.x)+4), f.y
		if f.pattern == jmBombExplodes { // wider, and from further left
			at = pan(float64(f.x) + 8)
		}
	}
	return at
}

// facing is the hazard that's level with the player, across or down, as a
// block is when it fires and a vampire when it turns.
func (w *jmWatcher) facing(g *game.Game) int {
	best, off := 0, 1000
	for i, f := range w.foes {
		if !f.shown {
			continue
		}
		dx, dy := f.x-int(g.Jumpman.X), f.y-playerY(g)
		if d := min(max(dx, -dx), max(dy, -dy)); d < off {
			best, off = i, d
		}
	}
	return best
}

// between is where the hazards are that are such: between them, or at
// other if none is.
func (w *jmWatcher) between(other float64, such func(jmFoe) bool) float64 {
	sum, n := 0.0, 0
	for _, f := range w.foes {
		if such(f) {
			sum += f.pan()
			n++
		}
	}
	if n == 0 {
		return other
	}
	return sum / float64(n)
}

// isLate reports whether a hit is placed by a sprite that's a frame late: it
// waits for it.
func isLate(g *game.Game, kind int) bool {
	switch kind {
	case jmSaucer, jmScare, jmFork, jmHail, jmFlap, jmSwoop, jmRoll, jmHome, jmLeave, jmGunman:
		return true
	}
	// His own shot, or one of the Atari's bullets.
	return kind == jmBullet && g.Bullets.Count() == 0 && !has(g, blocks)
}

// place is where a late hit is, now that its sprite is there.
func (w *jmWatcher) place(g *game.Game, h hit) float64 {
	switch h.Kind {
	case jmBullet:
		if !has(g, saucers) {
			if w.dot = w.newDot(g); w.dot == nil {
				w.dot = firingDot(g)
			}
			if w.dot != nil {
				return w.dot.pan()
			}
			return h.Pan
		}
		for i, f := range w.foes {
			if f.came && f.pattern == jmSaucerShot {
				w.bullet = i
			}
		}
		return w.foePan(w.bullet)
	case jmSaucer:
		return w.between(h.Pan, func(f jmFoe) bool { return f.fell })
	case jmScare: // the bomb that runs now
		return w.between(h.Pan, func(f jmFoe) bool { return f.came })
	case jmFork: // it stands for a step as it takes it, when the others walk
		longest := 0
		for _, f := range w.foes {
			longest = max(longest, f.still)
		}
		return w.between(h.Pan, func(f jmFoe) bool { return f.still == longest })
	case jmHail:
		return w.between(h.Pan, func(f jmFoe) bool { return f.turned })
	case jmFlap:
		return w.between(h.Pan, func(f jmFoe) bool { return f.shown && f.pattern >= jmBirdRises })
	case jmSwoop:
		return w.between(h.Pan, func(f jmFoe) bool { return f.shown && f.pattern >= jmBirdFlies && f.pattern < jmBirdRises })
	case jmRoll: // it's white for that frame
		return w.between(h.Pan, func(f jmFoe) bool { return f.shown && f.colour == jmBallWhite })
	case jmHome, jmLeave: // they spin together: the one that's nearest to him
		at, least := h.Pan, 1000
		for _, f := range w.foes {
			dx, dy := f.x-int(g.Jumpman.X), f.y-playerY(g)
			if d := max(dx, -dx, dy, -dy); f.shown && f.changed && f.pattern == jmFlakeRing && d < least {
				at, least = f.pan(), d
			}
		}
		return at
	case jmGunman: // he's gone from there
		for _, f := range w.foes {
			if f.left > 0 {
				return pan(float64(f.from) + 5)
			}
		}
	}
	return h.Pan
}

// dot is a bullet of the Atari's, which are no sprites (hazard.AtariBullets).
type dot struct{ x, y int }

func (d *dot) pan() float64 { return pan(float64(d.x) + 1.5) }

// playerY is the line the player's top is on, less than 0 above the screen.
func playerY(g *game.Game) int {
	if y := int(g.Jumpman.Y); y <= 0xE0 {
		return y
	}
	return int(g.Jumpman.Y) - 256
}

// firingDot is the one that has just been fired, level with the player, or
// nil if the level has none.
func firingDot(g *game.Game) *dot {
	var best *dot
	off := 1000
	for _, d := range g.Screen.Dots {
		dx, dy := d.X-int(g.Jumpman.X)-4, d.Y-playerY(g)-5
		if o := min(max(dx, -dx), max(dy, -dy)); o < off {
			best, off = &dot{d.X, d.Y}, o
		}
	}
	return best
}

// newDot is one that wasn't there the frame before, as level 26's shots are
// only from when they're fired, or nil.
func (w *jmWatcher) newDot(g *game.Game) *dot {
	if !has(g, gunmen) {
		return nil
	}
	const step = 8 // pixels: more than a shot goes on a tick
	for _, d := range g.Screen.Dots {
		was := false
		for _, o := range w.dots {
			dx, dy := d.X-o.x, d.Y-o.y
			was = was || max(dx, -dx, dy, -dy) <= step
		}
		if !was {
			return &dot{d.X, d.Y}
		}
	}
	return nil
}

// meeting is where two of the hazards touch, or one touches him: between the
// two that are closest.
func (w *jmWatcher) meeting(g *game.Game) float64 {
	at, least := pan(float64(g.Jumpman.X)+5), 1000
	for i, a := range w.foes {
		if !a.shown {
			continue
		}
		near := func(x, y int) {
			dx, dy := x-a.x, y-a.y
			if d := max(dx, -dx, dy, -dy); d < least {
				at, least = pan(float64(a.x+x)/2+5), d
			}
		}
		near(int(g.Jumpman.X), playerY(g))
		for _, b := range w.foes[:i] {
			if b.shown {
				near(b.x, b.y)
			}
		}
	}
	return at
}

// findHiss finds level 17's birds' noises, which the original's code makes
// (soundset's roost events), so that they have no names: each is one note,
// as long as a step takes, and its rate. The title's hum is the same but for
// its length.
func (w *jmWatcher) findHiss(g *game.Game) {
	hum := soundset.JMSound("title-anim-1")
	for i, s := range g.Sounds {
		if slices.ContainsFunc(hum, func(h sound.Song) bool { return reflect.DeepEqual(h.Notes, s.Notes) }) {
			continue
		}
		if _, taken := w.songs[i+1]; taken || len(s.Notes) != 2 || s.Notes[1].Kind != sound.End {
			continue
		}
		switch n := s.Notes[0]; {
		case s.Area == jmHiss && n.Channel == 0:
			kind := jmFlap // the fainter
			if n.Tone>>12 < 8 {
				kind = jmSwoop
			}
			w.songs[i+1] = jmSong{"hiss", 0, kind}
		case s.Area == jmHiss+1 && n.Channel == 3:
			w.songs[i+1] = jmSong{"hiss", 1, jmFlap}
		}
	}
}

// follow finds d where it has gone on to. Off the screen it's where it was.
func (d *dot) follow(g *game.Game) {
	if d == nil {
		return
	}
	const step = 6 // pixels: more than a fired one goes on a tick
	for _, o := range g.Screen.Dots {
		if dx, dy := o.X-d.x, o.Y-d.y; max(dx, -dx) <= step && max(dy, -dy) <= step {
			d.x, d.y = o.X, o.Y
			return
		}
	}
}

// foePan is where hazard i is heard.
func (w *jmWatcher) foePan(i int) float64 {
	if i < 0 || i >= len(w.foes) {
		return 0
	}
	return w.foes[i].pan()
}

// jmRobot is the robots setting off: the original's twelve notes, a frame
// each, from high and low by turns to one in the middle, as a motor that
// catches, and a joint of metal.
func (b *band) jmRobot(pan float64) {
	notes := []float64{1512, 133, 523, 159, 316, 198, 226, 264, 254, 275, 244, 288}
	var one, two osc
	var soft, gears filter
	pitch := glide{at: notes[0], k: over(0.0015)}
	b.play(0.46, pan, 0.25, 13.0/60, func(t float64) float64 {
		pitch.to = stepped(t, 1, notes)
		f := pitch.next()
		v := soft.lowpass(0.5*one.saw(f)+0.4*two.saw(f*1.007), 1300+1.6*f, 1.4)
		return (math.Tanh(1.7*v)*0.75 + gears.bandpass(b.noise.next(), 2400, 3)*0.35) * min(1, t/0.002) * max(0, min(1, (13-t*60)/3))
	})
	b.clang(0.10, pan, 1.5)
}

// jmExplode is a falling bomb exploding: the original's noise, which sinks
// as it fades for a quarter of a second, over a boom.
func (b *band) jmExplode(pan float64) {
	b.duck(0.45)
	var boom osc
	var blast, body, crack filter
	b.play(0.50, pan, 0.40, 0.55, func(t float64) float64 {
		n := b.noise.next()
		// Its steps, 3 frames each, are 2, 6, 10 and 24 dB under the first.
		loud := math.Exp(-t/0.12) * min(1, t/0.001)
		cut := 550 + 2300*math.Exp(-t/0.09)
		return math.Tanh(1.7*boom.sine(42+75*math.Exp(-t/0.05))*strike(t, 0.002, 0.15))*0.75 +
			(blast.lowpass(n, cut, 0.8)*1.0+body.bandpass(n, cut*0.4, 0.8)*0.6)*loud +
			crack.highpass(n, 2500, 0.7)*strike(t, 0.0003, 0.010)*0.5
	})
}

// jmSqueak is a vampire turning on him: the original's three high notes, a
// frame each, slurred into a bat's cry, with a beat of its wings. It's again
// at each step, for as long as it's level with him.
func (b *band) jmSqueak(pan float64) {
	const length = 4.0 / 60
	notes := []float64{5327, 1998, 2868}
	var one, two, ring osc
	var throat, wing filter
	pitch := glide{at: notes[0], k: over(0.004)}
	b.play(0.45, pan, 0.40, length, func(t float64) float64 {
		pitch.to = stepped(t, 1, notes)
		f := pitch.next()
		v := throat.lowpass(0.5*one.saw(f)+0.4*two.saw(f*1.009), 5200, 1.1) + 0.45*ring.sine(f)
		return math.Tanh(1.3*v) * min(1, t/0.002) * max(0, min(1, (length-t)/0.018)) * 0.75
	})
	b.play(0.20, pan, 0.15, 0.16, func(t float64) float64 {
		return wing.bandpass(b.noise.next(), 420, 0.9) * strike(t, 0.012, 0.035)
	})
}

// burst is how loud the original's most used noise is, t seconds in: its
// steps, 2 frames each, are 2, 6, 10 and 24 dB under the first.
func burst(t float64) float64 { return math.Exp(-math.Pow(t/0.105, 1.6)) * min(1, t/0.001) }

// jmSaucer is a saucer hit: the original's burst, sinking as it fades, with
// its hull struck and its engine going out.
func (b *band) jmSaucer(pan float64) {
	b.duck(0.5)
	var boom, one, two osc
	var blast, body, engine filter
	b.play(0.54, pan, 0.40, 0.45, func(t float64) float64 {
		n := b.noise.next()
		cut := 700 + 2600*math.Exp(-t/0.08)
		f := 140 + 1300*math.Exp(-t/0.07)
		return math.Tanh(1.5*boom.sine(60+90*math.Exp(-t/0.04))*strike(t, 0.002, 0.10))*0.55 +
			(blast.lowpass(n, cut, 0.8)+body.bandpass(n, cut*0.4, 0.9)*0.6)*burst(t)*0.9 +
			engine.lowpass(one.saw(f)+two.saw(f*1.013), 900+2*f, 1.5)*strike(t, 0.002, 0.10)*0.30
	})
	b.clang(0.22, pan, 1.9)
}

// jmRung is a rung put in its place: the original's faint rattle, high and
// low by turns each frame, as a ratchet, and the rung that locks.
func (b *band) jmRung(pan float64) {
	const frames = 16
	var high, low filter
	var iron osc
	b.play(0.74, pan, 0.22, (frames+1.0)/60, func(t float64) float64 {
		n, into := b.noise.next(), math.Mod(t, 1.0/60)
		v := low.bandpass(n, 1100, 2.5) * 1.3
		if int(t*60)%2 == 1 {
			v = high.bandpass(n, 5200, 1.5) * 0.7
		}
		return (v + 0.25*iron.sine(784)) * strike(into, 0.0005, 0.006) * max(0, min(1, (frames-t*60)/2))
	})
	b.later(frames/60.0, func() {
		b.clang(0.16, pan, 2.2)
		b.thud(0.22, pan, 98, 0.05)
	})
}

// jmGirder is a piece of girder that falls through another: the original's
// short, hard clunk, of iron on iron.
func (b *band) jmGirder(pan float64) {
	b.duck(0.6)
	var snap filter
	b.play(0.42, pan, 0.20, 0.09, func(t float64) float64 {
		return snap.bandpass(b.noise.next(), 2300, 0.7) * min(1, t/0.0005) * max(0, min(1, (0.05-t)/0.025)) * 1.4
	})
	b.thud(0.36, pan, 82.4, 0.07)
	b.clang(0.20, pan, 1.15)
}

// jmFlame is the fire that a jump starts: the original's burst, as fuel that
// catches, and it burns for as long as it's seen.
func (b *band) jmFlame(pan float64) {
	b.duck(0.6)
	var low osc
	var rush, body, burning, spit filter
	snap := 0.0
	b.play(0.78, pan, 0.28, 0.42, func(t float64) float64 {
		n := b.noise.next()
		cut := 600 + 2400*math.Exp(-t/0.10)
		if b.noise.next() > 0.9985 { // a crackle now and then
			snap = 1
		}
		snap *= 0.985
		burns := min(1, t/0.05) * max(0, min(1, (0.36-t)/0.15))
		return (rush.lowpass(n, cut, 0.9)+body.bandpass(n, cut*0.45, 0.8)*0.7)*burst(t)*0.95 +
			math.Tanh(1.3*low.sine(52+60*math.Exp(-t/0.05)))*strike(t, 0.006, 0.09)*0.5 +
			burning.lowpass(n, 520, 0.7)*burns*0.30 + spit.highpass(n*snap, 2400, 0.8)*burns*0.5
	})
}

// jmScare is a bomb that takes fright: the original's squawk, five notes from
// high to low and up again, rough, as it jumps up and runs.
func (b *band) jmScare(pan float64) {
	b.duck(0.6)
	const frames = 20
	notes := []float64{625, 211, 211, 127, 127, 127, 127, 211, 211, 625} // 2 frames each
	var one, two, sub, quiver osc
	var throat, mouth, breath filter
	pitch := glide{at: notes[0], k: over(0.010)}
	b.play(0.42, pan, 0.25, (frames+2.0)/60, func(t float64) float64 {
		pitch.to = stepped(t, 2, notes)
		f := pitch.next()
		q := f * (1 + 0.03*quiver.sine(27))
		v := one.saw(q) + 0.8*two.saw(q*1.011) + 0.5*sub.saw(q/2)
		v = throat.lowpass(v, 700+3*f, 1.3)*0.55 + mouth.bandpass(v, 600+1.6*f, 3)*0.7 + breath.bandpass(b.noise.next(), 4*f, 1.5)*0.35
		return math.Tanh(1.5*v) * 0.7 * min(1, t/0.003) * max(0, min(1, (frames+2-t*60)/4))
	})
}

// jmFork is a robot taking a turning: the original's chirp, falling from
// high to low in twelve frames, as a servo that turns it, and a click.
func (b *band) jmFork(pan float64) {
	const frames = 12
	var one, two, clear osc
	var soft, gears filter
	b.play(0.45, pan, 0.30, (frames+2.0)/60, func(t float64) float64 {
		// The period grows evenly.
		f := 3579545.0 / 32 / (74 + 70*min(frames, t*60))
		v := soft.lowpass(0.5*one.saw(f)+0.4*two.saw(f*1.008), 1200+2.4*f, 1.3) + 0.35*clear.sine(2*f)
		return (math.Tanh(1.4*v)*0.75 + gears.bandpass(b.noise.next(), 3*f, 4)*0.35) *
			min(1, t/0.002) * max(0, min(1, (frames+2-t*60)/4)) * (0.8 + 2.2*t)
	})
	b.later(frames/60.0, func() { b.clang(0.07, pan, 2.6) })
}

// jmHail is a hailstone that bounces: the original's clatter, three frames
// long and sinking, and the ring of ice. There are many of them.
func (b *band) jmHail(pan float64) {
	var o [3]osc
	var hard filter
	off := 1 + 0.12*b.noise.next() // no two are alike
	b.play(0.58, pan, 0.24, 0.20, func(t float64) float64 {
		knock := hard.bandpass(b.noise.next(), (700+1300*math.Exp(-t/0.02))*off, 0.8) *
			min(1, t/0.0005) * math.Exp(-t/0.05) * max(0, min(1, (3.2-t*60)/0.8))
		ice := 0.0
		for i, f := range [3]float64{1870, 3110, 4730} {
			ice += o[i].sine(f*off) * strike(t, 0.0005, 0.035/float64(i+1))
		}
		return knock*1.3 + ice*0.13
	})
}

// jmSword is the sword he throws: the original's hiss, sinking for 18 frames,
// as a blade that turns through the air, and goes off with it.
func (b *band) jmSword(pan float64) {
	const frames = 18
	var air, edge filter
	var turn, ring, ringing osc
	s := b.play(0.62, pan, 0.25, (frames+4.0)/60, func(t float64) float64 {
		// The noise's rate goes down to 2/5.
		k := 1 / (1 + 1.5*min(1, t*60/frames))
		n := b.noise.next()
		whirl := 0.62 + 0.38*turn.sine(13)
		return ((air.bandpass(n, 2300*k, 1.3)*1.25+edge.bandpass(n, 4300*k, 6)*0.7)*whirl +
			(ring.sine(2637)+0.6*ringing.sine(4186))*strike(t, 0.001, 0.07)*0.16) *
			min(1, t/0.008) * (1 - 0.7*min(1, t*60/frames)) * max(0, min(1, (frames+4-t*60)/5))
	})
	s.follow = true
}

// jmDragon is a dragon hit: the original's rattle, that of a fall, from one
// pitch to another and back every two frames, as its roar, and the blade's
// blow.
func (b *band) jmDragon(pan float64) {
	b.duck(0.4)
	const frames = 24
	var low, second osc
	var throat, jaw, breath filter
	b.play(0.62, pan, 0.38, (frames+4.0)/60, func(t float64) float64 {
		n, cut, hz := b.noise.next(), 1500.0, 98.0
		if int(t*60)/2%2 == 1 {
			cut, hz = 700, 65.4
		}
		sink := 1 - 0.35*t*60/frames
		v := low.saw(hz*sink) + 0.8*second.saw(hz*sink*1.02)
		return math.Tanh(1.8*(throat.lowpass(v, 900*sink, 1.2)*0.6+jaw.bandpass(v, cut*sink, 2.5)*0.9+breath.bandpass(n, 1.4*cut, 0.9)*0.9)) *
			min(1, t/0.004) * (1 - 1.1*t) * max(0, min(1, (frames+4-t*60)/6)) * 0.75
	})
	b.clang(0.20, pan, 2.4)
}

// bombWhistle is a falling bomb's whistle, at the original's pitch: from as
// high as can be heard down to a low hum, as it falls.
type bombWhistle struct {
	freq  float64 // 0 for none
	spins bool    // it's a saucer's: louder, and it warbles as it spins
	pitch glide
	level smooth
	pan   glide
	tone  osc
	saw   osc
	shake osc
	soft  filter
	air   filter
}

// at takes in the original's pitch on a frame, 0 for none, and where it is.
func (w *bombWhistle) at(freq, pan float64) {
	if freq == 0 {
		w.freq = 0
		return
	}
	// The first, or another bomb that takes over higher up: it doesn't slide
	// there.
	if w.level.at == 0 || freq > w.pitch.at*1.5 {
		w.pitch.at, w.pan.at = freq, pan
		w.level.at *= 0.4
	}
	w.freq, w.pitch.to, w.pan.to = freq, freq, pan
	w.pitch.k, w.pan.k = over(0.04), over(0.02)
}

func (w *bombWhistle) next(n noise) (left, right float64) {
	w.level.to, w.level.rate = 0, dt/0.08
	if w.freq > 0 {
		w.level.to, w.level.rate = 1, dt/0.05
	}
	level := w.level.next()
	if level == 0 {
		return 0, 0
	}
	deep, fast, loud := 0.008, 9.0, 1.0
	if w.spins {
		deep, fast, loud = 0.05, 14, 1.4 // the original's is 4 dB louder than the bombs'
	}
	f := w.pitch.next() * (1 + deep*w.shake.sine(fast))
	// High up it's piercing, and low down it's hardly heard.
	even := min(1, math.Sqrt(1300/f))
	v := (w.tone.sine(f)*0.5 + w.soft.lowpass(w.saw.saw(f*1.003), min(9000, 300+f*1.5), 0.8)*0.35 +
		w.air.bandpass(n.next(), min(11000, f*2), 4)*0.9) * even * level * loud
	a := (w.pan.next() + 1) * math.Pi / 4
	return v * math.Cos(a), v * math.Sin(a)
}

// jmFlap is a beat of the birds' wings as they rise: the original's faint
// hiss, every other step, as feathers on the air. It's heard all the time.
func (b *band) jmFlap(pan float64) {
	var air, body filter
	off := 1 + 0.10*b.noise.next()
	b.play(0.34, pan, 0.25, 0.11, func(t float64) float64 {
		n, down := b.noise.next(), math.Exp(-t/0.05)
		return (air.bandpass(n, (500+650*down)*off, 1.1) + body.lowpass(n, 260, 0.8)*0.9) * strike(t, 0.014, 0.030)
	})
}

// jmSwoop is one flying at him: the original's hiss, higher and louder, as
// wings that beat hard, and a rasp in its throat.
func (b *band) jmSwoop(pan float64) {
	b.duck(0.75)
	var air, edge, body, throat filter
	var one, two osc
	off := 1 + 0.06*b.noise.next()
	b.play(0.62, pan, 0.28, 0.12, func(t float64) float64 {
		n, down := b.noise.next(), math.Exp(-t/0.04)
		f := (620 + 520*down) * off
		return (air.bandpass(n, (1000+1200*down)*off, 0.9)*1.2+edge.highpass(n, 4200, 0.7)*0.08+body.lowpass(n, 300, 0.8)*0.8)*strike(t, 0.008, 0.032) +
			throat.bandpass(one.saw(f)+two.saw(f*1.03), 2300, 2)*strike(t, 0.010, 0.030)*0.38
	})
}

// jmRoll is a ball that turns: the original's click, five frames long and
// sinking twice, as a heavy ball that knocks against the girder's end.
func (b *band) jmRoll(pan float64) {
	const frames = 5
	var hard, body filter
	var ball osc
	rates := []float64{2700, 1100, 1100, 650, 650}
	cut := glide{at: rates[0], k: over(0.003)}
	b.play(0.60, pan, 0.22, (frames+4.0)/60, func(t float64) float64 {
		cut.to = stepped(t, 1, rates)
		c, n := cut.next(), b.noise.next()
		return (hard.bandpass(n, c, 1.4)*1.1+body.lowpass(n, c*0.4, 0.8)*0.5)*min(1, t/0.0008)*max(0, min(1, (frames+1-t*60)/2.5)) +
			math.Tanh(1.3*ball.sine(110+90*math.Exp(-t/0.015)))*strike(t, 0.001, 0.035)*0.55
	})
}

// jmHome is a flake that homes in: the original's low tone that swells and
// goes in six frames, up and down again, as a breath of cold, with ice in it.
func (b *band) jmHome(pan float64) {
	const frames = 6
	notes := []float64{132.5, 144.5, 158.9, 158.9, 144.5, 132.5}
	var one, two, ice, high osc
	var soft, cold filter
	pitch := glide{at: notes[0], k: over(0.008)}
	b.play(0.40, pan, 0.45, (frames+4.0)/60, func(t float64) float64 {
		pitch.to = stepped(t, 1, notes)
		f := pitch.next()
		swells := math.Pow(math.Sin(math.Pi*min(1, t*60/(frames+3))), 1.3)
		return (soft.lowpass(0.5*one.saw(f)+0.5*two.saw(f*1.008), 420+900*swells, 1.2)*0.95 +
			ice.sine(8*f)*0.10 + high.sine(12.02*f)*0.05 +
			cold.bandpass(b.noise.next(), 2400+1600*swells, 2.5)*0.28) * swells
	})
}

// jmLeave is a flake that flies off: the original's seven high notes, a frame
// each, down and up again, as glass that tinkles away.
func (b *band) jmLeave(pan float64) {
	const frames = 7
	notes := []float64{6215, 4474, 3496, 2868, 3496, 4474, 6215}
	var one, two, edge osc
	var soft filter
	pitch := glide{at: notes[0], k: over(0.0025)}
	b.play(0.34, pan, 0.55, (frames+5.0)/60, func(t float64) float64 {
		pitch.to = stepped(t, 1, notes)
		f := pitch.next()
		into := math.Mod(t, 1.0/60)
		return (one.sine(f)*0.55 + two.sine(f*1.006)*0.35 + soft.lowpass(edge.saw(f/2), 5200, 0.9)*0.22) *
			(0.7 + 0.3*math.Exp(-into/0.005)) * min(1, t/0.002) * max(0, min(1, (frames+4-t*60)/6))
	})
}

// jmFreeze is him frozen: the original's even hiss, just over half a second
// long, as frost that crackles over him, and cold glass that sets.
func (b *band) jmFreeze(pan float64) {
	b.duck(0.45)
	const frames = 32
	var frost, thin, crack filter
	snap := 0.0
	b.play(0.38, pan, 0.40, (frames+3.0)/60, func(t float64) float64 {
		n := b.noise.next()
		if b.noise.next() > 0.9965 { // a crackle, often
			snap = 1
		}
		snap *= 0.975
		return (frost.bandpass(n, 1500+900*t, 0.9)*0.75 + thin.bandpass(n, 4600+2500*t, 3)*0.6 + crack.highpass(n*snap, 2600, 0.8)*0.9) *
			min(1, t/0.004) * max(0, min(1, (frames+2-t*60)/4))
	})
	var glass [4]osc
	var shake osc
	b.play(0.20, pan*0.6, 0.65, 1.2, func(t float64) float64 {
		v, tremble := 0.0, 1+0.004*shake.sine(11)
		for i, n := range [4]int{84, 87, 91, 98} { // one after another
			if at := t - float64(i)*0.07; at > 0 {
				v += glass[i].sine(midi(n)*tremble) * strike(at, 0.006, 0.30) / float64(i+2)
			}
		}
		return v * 1.4
	})
	b.thud(0.26, pan, 65.4, 0.10)
}

// jmGunman is a gunman hit: the original's yelp, down from very high, about
// and up again, loudest at the end, over the shot's blow.
func (b *band) jmGunman(pan float64) {
	b.duck(0.45)
	const frames = 10
	notes := []float64{1512, 523, 523, 132.5, 158.9, 158.9, 316, 198, 243.7, 243.7}
	var one, two, sub osc
	var throat, mouth, blow filter
	pitch := glide{at: notes[0], k: over(0.0025)}
	b.play(0.60, pan, 0.30, (frames+5.0)/60, func(t float64) float64 {
		pitch.to = stepped(t, 1, notes)
		f := pitch.next()
		v := 0.5*one.saw(f) + 0.45*two.saw(f*1.012) + 0.3*sub.saw(f/2)
		v = throat.lowpass(v, 900+2.2*f, 1.3)*0.7 + mouth.bandpass(v, 700+1.2*f, 2.5)*0.7
		loud := 0.7 // its last note is 9 dB over the others
		if t*60 >= 8 {
			loud = 1
		}
		return math.Tanh(1.6*v)*0.75*loud*min(1, t/0.002)*max(0, min(1, (frames+4-t*60)/5)) +
			blow.lowpass(b.noise.next(), 500+3200*math.Exp(-t/0.020), 0.8)*strike(t, 0.0005, 0.045)*0.9
	})
	b.thud(0.34, pan, 78, 0.07)
}

type bleep struct{ freq, frames float64 }

// jmBleeps are the notes of level 27's robots, one to a bleep, and their
// lengths in frames.
var jmBleeps = [8]bleep{{1512, 2}, {2868, 4}, {777, 2}, {1026, 4}, {523, 2}, {625, 4}, {394, 2}, {449, 4}}

// jmBleep is one of their bleeps: the original's faint note, spoken by a
// small machine.
func (b *band) jmBleep(pan float64, n bleep) {
	var one, two, clear osc
	var soft, voice filter
	b.play(0.36, pan, 0.32, (n.frames+2.0)/60, func(t float64) float64 {
		f := n.freq * (1 + 0.10*math.Exp(-t/0.006)) // it chirps as it starts
		v := 0.5*one.saw(f) + 0.35*two.saw(f*1.007)
		return (soft.lowpass(v, 500+2.6*f, 1.2)*0.6 + voice.bandpass(v, 1700, 3)*0.4 + clear.sine(2*f)*0.18) *
			min(1, t/0.0015) * max(0, min(1, (n.frames+1-t*60)/1.5))
	})
}

// scramble is level 30's second screen being drawn: the original's two tones,
// at a new height each frame, as a machine that reckons, one on each side.
// They're rounded to a scale's, for they sound together.
type scramble struct {
	freq  [2]glide
	level [2]smooth
	one   [2]osc
	two   [2]osc
	soft  [2]filter
	since [2]float64 // seconds into the note
}

// at takes in the two tones' heights on a frame, 0 for none.
func (s *scramble) at(freqs [2]float64) {
	for i, f := range freqs {
		s.level[i].to, s.level[i].rate = 0, dt/0.12
		if f == 0 {
			continue
		}
		s.level[i].to, s.level[i].rate = 1, dt/0.004
		s.freq[i].to, s.freq[i].k = onScale(min(f, 6000)), over(0.0015)
		if s.level[i].at == 0 {
			s.freq[i].at = s.freq[i].to
		}
		s.since[i] = 0
	}
}

// onScale is the note nearest to freq of C minor's five: C, E flat, F, G and
// B flat.
func onScale(freq float64) float64 {
	n := 12 * math.Log2(freq/midi(60))
	best := math.Inf(1)
	for octave := math.Floor(n/12) - 1; octave <= n/12+1; octave++ {
		for _, step := range [5]float64{0, 3, 5, 7, 10} {
			if at := 12*octave + step; math.Abs(at-n) < math.Abs(best-n) {
				best = at
			}
		}
	}
	return midi(60) * math.Exp2(best/12)
}

func (s *scramble) next() (left, right float64) {
	var v [2]float64
	for i := range v {
		level := s.level[i].next()
		if level == 0 {
			continue
		}
		s.since[i] += dt
		f := s.freq[i].next()
		v[i] = s.soft[i].lowpass(0.5*s.one[i].saw(f)+0.4*s.two[i].saw(f*1.006), min(9000, 500+f*(1.4+1.6*math.Exp(-s.since[i]/0.006))), 1.2) * level
	}
	return 0.85*v[0] + 0.35*v[1], 0.35*v[0] + 0.85*v[1]
}
