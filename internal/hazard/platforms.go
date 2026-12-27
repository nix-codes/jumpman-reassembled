package hazard

import (
	"encoding/json"
	"fmt"

	"jumpman/internal/data"
	"jumpman/internal/pixel"
	"jumpman/internal/screen"
)

// Platforms go round on paths (paths.go), and hold the player up as a girder
// does (Floor): walked on, jumped from, landed on, and lifting a player whose
// body they come up into. They don't carry the player along, and don't harm.
// Only on a level with the Atari's player. Modelled on the Atari 800
// Jumpman's level 16, RIDE AROUND (PlatformHandler, RideHook).
//
//	{"kind": "platforms",
//	 "platforms": [{"x": 74, "y": 94, "colour": 4, "path": "round"}],
//	 "paths": {"round": [[0, 1, 76], [1, 0, 56], [0, -1, 76], [-1, 0, 56], {"go": "round"}]}}
//
// x, y is the top-left corner a platform starts at, "path" the path it starts
// on, colour 2-15 (15, white, if left out). A move's dx is in that game's
// colour clocks, a pixel and a half each, its dy in lines; there are no
// forks.
//
// As in that game, there's no chance in it:
//   - they take a step every game-speed tick, by a count of their own that
//     goes on through the player's falls, and show from the first on;
//   - they stand still from a death until the next life starts, where they
//     are, and once the last bomb is taken, but while a bullet touches the
//     player (DeadFrame).
type platforms struct {
	net *pathNet
	p   []platform

	began   bool // play has
	out     bool // shown
	wait    int  // frames to the next step
	picture int  // 0-3
	woken   waking
}

type platform struct {
	startX, startY int // in clocks and lines
	colour         byte
	start          int // the step its path starts at

	pathWalker         // in clocks and lines
	shown      Footing // as the last frame showed it
}

const (
	maxPlatforms    = 4
	platformPattern = 0xA4
	platformClocks  = 16
	platformWidth   = 24 // pixels: two sprites
	platformHeight  = 6
	platformColour  = 15
)

// platformArt are its pictures (PlatformGfx, at double width), a character a
// colour clock wide and a line high: the checks go to and fro.
var platformArt = [2][]string{
	{"################", "################", "##..##..##..##..", "..##..##..##..##", "##..##..##..##..", "..##..##..##..##"},
	{"################", "################", "..##..##..##..##", "##..##..##..##..", "..##..##..##..##", "##..##..##..##.."},
}

func init() {
	Register(Kind{Name: "platforms", New: newPlatforms, Slots: []byte{0xA4, 0xA8, 0xAC, 0xB0}, Sprites: platformSprites()})
}

// platformSprites are the pictures' left 16 pixels and right 8, each two
// clocks 3 pixels.
func platformSprites() map[byte]data.Sprite {
	sprites := map[byte]data.Sprite{}
	for i, art := range platformArt {
		var left, right data.Sprite
		for y := range left {
			line := []byte("................................")
			if y < len(art) {
				for x := range platformWidth {
					line[x] = art[y][x/3*2]
				}
			}
			left[y], right[y] = string(line[:16]), string(line[16:])
		}
		sprites[platformPattern+8*byte(i)] = left
		sprites[platformPattern+8*byte(i)+4] = right
	}
	return sprites
}

func newPlatforms(settings []byte, _ Level) (Hazard, error) {
	var s struct {
		Platforms []struct {
			X      int    `json:"x"`
			Y      int    `json:"y"`
			Colour *int   `json:"colour"`
			Path   string `json:"path"`
		} `json:"platforms"`
		Paths map[string][]json.RawMessage `json:"paths"`
	}
	if err := Decode(settings, &s); err != nil {
		return nil, err
	}
	if len(s.Platforms) == 0 || len(s.Platforms) > maxPlatforms {
		return nil, fmt.Errorf(`"platforms" has %d: there should be 1-%d`, len(s.Platforms), maxPlatforms)
	}
	net, err := parsePaths(s.Paths, nil)
	if err != nil {
		return nil, err
	}
	p := &platforms{net: net}
	for i, sp := range s.Platforms {
		c := platformColour
		if sp.Colour != nil {
			if c = *sp.Colour; c < 2 || c > 15 {
				return nil, fmt.Errorf(`platform %d: "colour" is %d: it should be 2-15`, i+1, c)
			}
		}
		clock := pixel.Clock(sp.X)
		if err := net.check(sp.Path, clock, sp.Y, platformPlace); err != nil {
			return nil, fmt.Errorf("platform %d: %w", i+1, err)
		}
		p.p = append(p.p, platform{startX: clock, startY: sp.Y, colour: byte(c), start: net.start[sp.Path]})
	}
	return p, nil
}

// platformPlace: a platform stays on the play area.
func platformPlace(clock, y int) error {
	if x := clockPixel(clock); clock < 0 || clock > pixel.TouchWidth-platformClocks || y < 0 || y > screen.PlayHeight-platformHeight {
		return fmt.Errorf("x %d, y %d: x should be %d-%d and y 0-%d", x, y,
			clockPixel(0), clockPixel(pixel.TouchWidth-platformClocks), screen.PlayHeight-platformHeight)
	}
	return nil
}

// clockPixel is the pixel that a clock from the playfield's left starts at.
func clockPixel(clock int) int { return clock*3>>1 + pixel.TouchLeft }

func (p *platforms) Sprites() int { return 2 * len(p.p) }

// Start: at their places (LevelInit), not shown until the first tick, which
// comes as the hail's.
func (p *platforms) Start(w World) {
	p.began, p.out, p.picture, p.woken = false, false, 2, waking{}
	p.wait = max(w.Speed()-3, 1)
	for i := range p.p {
		o := &p.p[i]
		o.pathWalker = pathWalker{x: o.startX, y: o.startY, at: o.start}
		o.shown = Footing{}
	}
}

// Frame: what the last frame showed is what the player stands on in this one;
// unless a bullet touches them too: they fall straight off. And on their tick
// a step.
func (p *platforms) Frame(w World) {
	p.woken = waking{}
	shot := w.BulletTouches()
	for i := range p.p {
		o := &p.p[i]
		if o.shown = (Footing{}); p.out && !shot {
			o.shown = Footing{Art: platformArt[p.picture&1], X: clockPixel(o.x), Y: o.y}
		}
	}
	p.began = true
	p.count(w, true)
}

// DeadFrame: they stand still, their ticks going on, but as in that game a
// bullet's touch sets them going, as the bullets (waking).
func (p *platforms) DeadFrame(w World, phase DeadPhase) {
	if p.began {
		on, _ := p.woken.dead(w, w.BulletTouches(), phase)
		p.count(w, on)
	}
}

// Restart: what killed the player is over; the platforms stay where they are.
func (p *platforms) Restart(World) { p.woken = waking{} }

// count is a frame of their ticks, with a step on the tick if they move.
func (p *platforms) count(w World, move bool) {
	if p.wait--; p.wait > 0 {
		return
	}
	p.wait = w.Speed()
	if !move {
		return
	}
	p.out = true
	p.picture = (p.picture + 1) & 3
	for i := range p.p {
		p.p[i].stride(p.net)
	}
}

// Floor is where the last frame showed them.
func (p *platforms) Floor() []Footing {
	var fs []Footing
	for _, o := range p.p {
		if o.shown.Art != nil {
			fs = append(fs, o.shown)
		}
	}
	return fs
}

func (p *platforms) Tick(World) {}

func (p *platforms) Touches(_, _ byte) bool { return false }

func (p *platforms) Draw(s []screen.Sprite) {
	for i, o := range p.p {
		for j := range 2 {
			sp := screen.Sprite{Y: hiddenY, Pattern: platformPattern}
			if p.out {
				sp = screen.Sprite{X: byte(clockPixel(o.x) + 16*j), Y: byte(o.y - 1), Pattern: platformPattern + 8*byte(p.picture&1) + 4*byte(j), Colour: o.colour}
			}
			s[2*i+j] = sp
		}
	}
}
