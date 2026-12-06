package hazard

import (
	"fmt"

	"jumpman/internal/data"
	"jumpman/internal/input"
	"jumpman/internal/screen"
	"jumpman/internal/sound"
	"jumpman/internal/soundset"
)

// Saucers fly straight courses, turning at random now and then, and kill
// on touch; the player shoots them down, firing instead of jumping.
// Modelled on Jumpman's level 6, INVASION (SaucerHandler, SaucerSetup,
// FallJitter, ShotHandler, ShotHits).
//
//	{"kind": "saucers", "count": 2, "colours": [7, 4], "shot_colour": 13}
//
// count is how many saucers, 1-4 (2 if left out); colours is a colour for
// each, 2-15 (cyan and dark blue by turns, JM's $AA and $74, if left
// out); shot_colour is the shots' (magenta, JM's $68, if left out).
//
// The state is JM's, in its units: X in colour clocks (0-255, the screen
// showing 48-207), Y in scanlines (the player's sprite Y + 33). A clock
// is 1.5 pixels here, as on the faithful levels; the sprites are drawn a
// JM pixel to a pixel. Everything moves on the game-speed ticks, as JM's
// on its EnemyTick.
//
// The saucers: on the first tick they're set up off the screen; on the
// next each appears at the top (Y 0) at a random X, on a random course,
// 2 clocks left or right, or 2 lines up or down. Flying, one tick in 32
// it takes a new random course instead of a step. Across, it wraps over
// the 256 clocks; one that would reach Y $C4, or go above the top, goes
// on from Y 2, flying down. A shot touching a flying saucer hits it: on
// the next tick it scores 25 and starts falling, 3 lines a tick and -3 to
// +3 clocks across at random, flashing through JM's cycling colours and
// whistling at its height; past Y $C8 it's gone, and appears again at the
// top on the next tick. It keeps the colour it last flashed, as JM's do
// (JM sets the players' colours as the level starts only). A saucer kills
// the player on touch, flying or falling.
//
// The shots: fire with the stick in a direction fires one from the
// player's middle, 3 clocks or 3 lines a tick that way (or both, on a
// diagonal), at most 4 in flight and 6 ticks apart. A shot goes through
// everything, saucers too, until it's past JM's edges (X 6-249, Y 5-199),
// well off the screen across. Fire never jumps (a Shooter): the stick
// still walks and climbs.
//
// They pause while the player dies and go on from where they were, as
// JM's (no Restarter).
type saucers struct {
	s      []saucer
	shots  [maxShots]shot
	shotC  byte // shot_colour
	ready  bool // SaucersReady: set up, on the first tick
	anim   byte // SaucerAnim, 0-3
	frames byte // frames counted, for the cycling colour (CycleMask's 7)
	cycle  byte // the cycling colour's index in blockColours (CycleIndex)

	cooldown byte // ShotCooldown: ticks to the next shot
}

type saucer struct {
	startColour byte

	state  byte // 0 to appear, 1 flying, 2 hit, 3 falling
	x, y   byte // JM's clocks and scanlines
	dx, dy byte // JM's steps, as bytes (-2 is $FE)
	frame  byte // 1-2 flying, 3-6 falling
	colour byte
}

type shot struct {
	on     bool
	x, y   byte // JM's clocks and scanlines
	dx, dy byte
}

const (
	maxSaucers = 4
	maxShots   = 4

	saucerPattern = 0xA4 // frame 1; frame n is saucerPattern + 4(n-1)
	shotPattern   = 0xBC
	saucerFrames  = 6
	saucerLines   = 10

	saucerHit     = 0x19 // 25 points
	saucerBottom  = 0xC4 // a flying saucer reaching this Y goes on from the top
	saucerFallEnd = 0xC8 // a falling saucer reaching this Y is gone
	saucerFall    = 3    // lines a tick, falling
	shotStep      = 3    // clocks or lines a tick
	shotCooldown  = 6
	shotLeft      = 6 // a shot is gone outside X 6-249, Y 5-199
	shotRight     = 0xFA
	shotTop       = 5
	shotBottom    = 0xC8

	jmY       = 33 // JM's Y is the sprite Y + 33
	jmX       = 63 // JM's X 0 is sprite X -63; a clock is 1.5 pixels
	jmPlayerX = 3  // a shot starts 3 clocks right of the player (MslX = SprX + 3)
	jmPlayerY = 4  // and 4 lines down
)

// saucerArt is JM's SaucerGfx: frames 1-2 flying, 3-6 falling, 8x10.
var saucerArt = [saucerFrames][saucerLines]byte{
	{0x00, 0x00, 0x00, 0x3C, 0x7E, 0xFF, 0xAB, 0xFF, 0x7E, 0x24},
	{0x00, 0x00, 0x00, 0x3C, 0x7E, 0xFF, 0xD5, 0xFF, 0x7E, 0x18},
	{0x00, 0x10, 0x14, 0x54, 0x7C, 0x7E, 0xFF, 0x7E, 0x3E, 0x2C},
	{0x08, 0x0A, 0x2A, 0x2A, 0x6F, 0x7F, 0x7E, 0x7E, 0x3E, 0x12},
	{0x44, 0x44, 0x54, 0x56, 0x7E, 0x7E, 0x7E, 0xFE, 0x7C, 0x38},
	{0x00, 0x08, 0x28, 0x2A, 0xEE, 0x6E, 0x7E, 0x7F, 0x7E, 0x3C},
}

// saucerSprites: saucerArt one column in from the left, as the player
// and the vampires are drawn, in slots $A4-$B8; the shot, JM's missile (2
// clocks by 2 lines), a pixel each, in $BC.
var saucerSprites = func() map[byte]data.Sprite {
	blank := func() []byte { return []byte("................") }
	m := map[byte]data.Sprite{}
	for f, art := range saucerArt {
		var s data.Sprite
		for r := range s {
			line := blank()
			if r < saucerLines {
				for c := range 8 {
					if art[r]&(0x80>>c) != 0 {
						line[1+c] = '#'
					}
				}
			}
			s[r] = string(line)
		}
		m[byte(saucerPattern+4*f)] = s
	}
	var s data.Sprite
	for r := range s {
		line := blank()
		if r < 2 {
			line[0], line[1] = '#', '#'
		}
		s[r] = string(line)
	}
	m[shotPattern] = s
	return m
}()

// The sounds: a shot fires with JM's bullet sound (JMJ's firing sounds,
// as the blocks'); a saucer hit, JM's SaucerHitSound (its noise, here);
// a falling saucer whistles at its height (AUDF4 = its Y, pure tone,
// volume 4), set on each tick, until none is falling, as the bombs'
// whistle is made.
var (
	soundSaucerHit = AddSound(func() sound.Song {
		s := soundset.JMSound("l06-saucer-hit")[0]
		s.Area = 5
		return s
	}())
	soundSaucerWhistle = AddSound(soundset.Held(6, 3, 0))

	saucerFireSound    = soundset.Songs("saucers/fire", 22, 23)
	saucerHitSound     = soundset.Songs("saucers/hit", soundSaucerHit)
	saucerWhistleSound = soundset.Event{Name: "saucers/whistle", Uses: []int{soundSaucerWhistle}, JMJ: func(c soundset.Context) {
		soundset.Hold(c.Song(soundSaucerWhistle), soundset.PokeyTone(c.Height, 4))
		c.Play(soundSaucerWhistle)
	}}
	saucerQuietSound = soundset.Event{Name: "saucers/quiet", Uses: []int{soundSaucerWhistle}, JMJ: func(c soundset.Context) {
		soundset.Release(c.Song(soundSaucerWhistle))
	}}
)

func init() {
	slots := []byte{shotPattern}
	for f := range saucerFrames {
		slots = append(slots, byte(saucerPattern+4*f))
	}
	Register(Kind{Name: "saucers", New: newSaucers, Slots: slots, Sprites: saucerSprites,
		Sounds: []soundset.Event{saucerFireSound, saucerHitSound, saucerWhistleSound, saucerQuietSound}})
}

func newSaucers(settings []byte, _ Level) (Hazard, error) {
	var s struct {
		Count      *int  `json:"count"`
		Colours    []int `json:"colours"`
		ShotColour *int  `json:"shot_colour"`
	}
	if err := Decode(settings, &s); err != nil {
		return nil, err
	}
	n := 2
	if s.Count != nil {
		n = *s.Count
		if n < 1 || n > maxSaucers {
			return nil, fmt.Errorf(`"count" is %d: it should be 1-%d`, n, maxSaucers)
		}
	}
	colours := s.Colours
	if colours == nil {
		for i := range n {
			colours = append(colours, []int{7, 4}[i%2])
		}
	}
	if len(colours) != n {
		return nil, fmt.Errorf(`"colours" has %d: there should be one for each of the %d saucers`, len(colours), n)
	}
	h := &saucers{shotC: 13}
	for i, c := range colours {
		if c < 2 || c > 15 {
			return nil, fmt.Errorf(`"colours": saucer %d's is %d: it should be 2-15`, i+1, c)
		}
		h.s = append(h.s, saucer{startColour: byte(c)})
	}
	if c := s.ShotColour; c != nil {
		if *c < 2 || *c > 15 {
			return nil, fmt.Errorf(`"shot_colour" is %d: it should be 2-15`, *c)
		}
		h.shotC = byte(*c)
	}
	return h, nil
}

func (h *saucers) Sprites() int { return len(h.s) + maxShots }

// Start: not set up yet, no shots (the level's block as loaded).
func (h *saucers) Start(World) {
	for i := range h.s {
		v := &h.s[i]
		*v = saucer{startColour: v.startColour, colour: v.startColour}
	}
	h.shots = [maxShots]shot{}
	h.ready, h.anim, h.frames, h.cycle, h.cooldown = false, 0, 0, 0, 0
}

// Frame: every 8 frames, the next cycling colour (CycleStep).
func (h *saucers) Frame(World) {
	if h.frames++; h.frames&7 == 0 {
		h.cycle = (h.cycle + 1) & 7
	}
}

// Shoot: the cooldown counts down; fire with a direction fires a shot,
// if there's one free and none in the last 6 ticks; then the shots move,
// the new one too (ShotHandler).
func (h *saucers) Shoot(w World, stick byte, fire bool) {
	if h.cooldown != 0 {
		h.cooldown--
	}
	dx, dy := stickStep(stick)
	if fire && (dx != 0 || dy != 0) && h.cooldown == 0 {
		h.fire(w, dx, dy)
	}
	for i := range h.shots {
		sh := &h.shots[i]
		if !sh.on {
			continue
		}
		x, y := sh.x+sh.dx, sh.y+sh.dy
		if x < shotLeft || x >= shotRight || y < shotTop || y >= shotBottom {
			sh.on = false
			continue
		}
		sh.x, sh.y = x, y
	}
}

// stickStep: JoyDX, JoyDY for the stick, -1, 0 or 1 each (up and down,
// or left and right, together cancel out).
func stickStep(stick byte) (dx, dy int) {
	b := func(bit byte) int {
		if stick&bit != 0 {
			return 1
		}
		return 0
	}
	return b(input.StickRight) - b(input.StickLeft), b(input.StickDown) - b(input.StickUp)
}

// fire: the first free shot, from the player's middle (L2E93).
func (h *saucers) fire(w World, dx, dy int) {
	for i := range h.shots {
		sh := &h.shots[i]
		if sh.on {
			continue
		}
		px, py := w.Player()
		*sh = shot{on: true,
			x:  byte((2*(int(px)+jmX)+1)/3 + jmPlayerX),
			y:  py + jmY + jmPlayerY,
			dx: byte(shotStep * dx), dy: byte(shotStep * dy)}
		h.cooldown = shotCooldown
		w.PlaySound(saucerFireSound)
		return
	}
}

// Tick: set up on the first; then each saucer appears, flies, starts
// falling or falls (SaucerHandler), and then the shots on flying saucers
// hit them (ShotHits).
func (h *saucers) Tick(w World) {
	if !h.ready {
		for i := range h.s {
			h.s[i].x, h.s[i].frame = 1, 1 // SaucerSetup
		}
		h.ready = true
		return
	}
	h.anim = (h.anim + 1) & 3
	whistle, quiet := -1, false
	for i := range h.s {
		v := &h.s[i]
		switch v.state {
		case 0: // appears at the top
			v.y, v.x = 0, w.Random()
			v.course(w)
		case 1: // flies; one tick in 32 a new course instead
			if w.Random()&0xF8 == 0 {
				v.course(w)
				continue
			}
			v.x += v.dx
			if y := v.y + v.dy; y < saucerBottom {
				v.y = y
			} else {
				v.y, v.dy = 2, 2
			}
			v.frame = h.anim&1 + 1
		case 2: // hit: falls from now on
			v.state, v.dy, v.dx, v.frame = 3, saucerFall, 0, 3
			w.PlaySound(saucerHitSound)
			w.AddScore(saucerHit)
		default: // falls, flashing and whistling
			v.colour = blockColours[h.cycle]
			y := v.y + v.dy
			if y >= saucerFallEnd {
				v.state, v.x = 0, 0
				quiet = true
				continue
			}
			v.y, v.frame = y, h.anim+3
			whistle = int(y)
			r := w.Random() & 7 // FallJitter
			for r == 7 {
				r = w.Random() & 7
			}
			v.x += r - 3
		}
	}
	switch {
	case whistle >= 0:
		w.PlaySoundAt(saucerWhistleSound, byte(whistle))
	case quiet:
		w.PlaySound(saucerQuietSound)
	}
	h.hits()
}

// course: a random course, level or upright (L2948), and flying.
func (v *saucer) course(w World) {
	if w.Random()&0x80 == 0 { // RandomDX
		v.dx, v.dy = 2, 0
		if w.Random()&1 != 0 {
			v.dx = 0xFE
		}
	} else { // RandomDY
		v.dx, v.dy = 0, 2
		if w.Random()&1 == 0 {
			v.dy = 0xFE
		}
	}
	v.state = 1
}

// hits: the first saucer a shot touches is hit, if it's flying (as
// ShotHits tests player 2's missile collisions, then player 3's).
func (h *saucers) hits() {
	for i := range h.s {
		v := &h.s[i]
		for _, sh := range h.shots {
			if sh.on && v.state != 0 && v.touchesShot(sh) {
				if v.state == 1 {
					v.state = 2
				}
				return
			}
		}
	}
}

// screenX is a JM X as a sprite X.
func screenX(x byte) int { return 3*int(x)/2 - jmX }

// touchesShot: a pixel of the saucer's frame on one of the shot's, on
// the screen (JM's collisions are of what's shown).
func (v *saucer) touchesShot(sh shot) bool {
	sx, sy := screenX(sh.x), int(sh.y)-jmY
	return v.covers(func(x, y int) bool {
		return x >= sx && x <= sx+1 && y >= sy && y <= sy+1 && x >= 0 && x <= 255 && y >= 0 && y < 192
	})
}

// covers: whether f is true for one of the saucer's pixels, as sprite
// positions.
func (v *saucer) covers(f func(x, y int) bool) bool {
	x0, y0 := screenX(v.x)+1, int(v.y)-jmY
	for r, bits := range saucerArt[v.frame-1] {
		for c := range 8 {
			if bits&(0x80>>c) != 0 && f(x0+c, y0+r) {
				return true
			}
		}
	}
	return false
}

// Touches: a pixel of a saucer's frame on the player's figure (its
// sprite's columns 1-7, lines 0-9), as JM's collision registers see it.
func (h *saucers) Touches(x, y byte) bool {
	px, py := int(x), int(y)
	for i := range h.s {
		v := &h.s[i]
		if v.frame == 0 {
			continue
		}
		if v.covers(func(sx, sy int) bool {
			return sx-px >= 1 && sx-px <= 7 && sy-py >= 0 && sy-py <= 9
		}) {
			return true
		}
	}
	return false
}

// Quiet: the whistle stops as the player dies.
func (h *saucers) Quiet(w World) { w.PlaySound(saucerQuietSound) }

// Draw: the saucers, then the shots. One past the left edge by up to 32
// pixels has the early clock bit; one further off, not set up or a free
// shot, is parked. Ys below 0 are above the screen (as bytes, 223-255:
// never 208).
func (h *saucers) Draw(s []screen.Sprite) {
	place := func(x, y int, pattern, colour byte) screen.Sprite {
		sp := screen.Sprite{Y: byte(y), X: byte(x), Pattern: pattern, Colour: colour}
		switch {
		case x < -32 || x > 255:
			sp.Y = hiddenY
		case x < 0:
			sp.X, sp.Colour = byte(x+32), colour|screen.EarlyClock
		}
		return sp
	}
	for i, v := range h.s {
		if v.frame == 0 {
			s[i] = screen.Sprite{Y: hiddenY, Pattern: saucerPattern, Colour: v.colour}
			continue
		}
		s[i] = place(screenX(v.x), int(v.y)-jmY, byte(saucerPattern+4*(int(v.frame)-1)), v.colour)
	}
	for i, sh := range h.shots {
		sp := screen.Sprite{Y: hiddenY, Pattern: shotPattern, Colour: h.shotC}
		if sh.on {
			sp = place(screenX(sh.x), int(sh.y)-jmY, shotPattern, h.shotC)
		}
		s[len(h.s)+i] = sp
	}
}
