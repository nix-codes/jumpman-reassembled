package hazard

import (
	"encoding/json"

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
	rounds
	shown []Footing // as the last frame showed them
}

const (
	platformPattern = 0xA4
	platformClocks  = 16
	platformWidth   = 24 // pixels: two sprites
	platformHeight  = 6
)

// platformArt are its pictures (PlatformGfx, at double width), a character a
// colour clock wide and a line high: the checks go to and fro.
var platformArt = [2][]string{
	{"################", "################", "##..##..##..##..", "..##..##..##..##", "##..##..##..##..", "..##..##..##..##"},
	{"################", "################", "..##..##..##..##", "##..##..##..##..", "..##..##..##..##", "##..##..##..##.."},
}

func init() {
	Register(Kind{Name: "platforms", New: newPlatforms, Slots: []byte{0xA4, 0xA8, 0xAC, 0xB0}, Sprites: wideSprites(platformPattern, platformArt[:]...)})
}

// wideSprites are pictures 16 clocks wide, of double width, as sprites from
// pattern on: each one's left 16 pixels and right 8, each two clocks 3 pixels.
func wideSprites(pattern byte, arts ...[]string) map[byte]data.Sprite {
	sprites := map[byte]data.Sprite{}
	for i, art := range arts {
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
		sprites[pattern+8*byte(i)] = left
		sprites[pattern+8*byte(i)+4] = right
	}
	return sprites
}

func newPlatforms(settings []byte, _ Level) (Hazard, error) {
	var s struct {
		Platforms []roundStart                 `json:"platforms"`
		Paths     map[string][]json.RawMessage `json:"paths"`
	}
	if err := Decode(settings, &s); err != nil {
		return nil, err
	}
	r, err := newRounds("platform", s.Platforms, s.Paths, platformClocks, platformHeight)
	if err != nil {
		return nil, err
	}
	return &platforms{rounds: r}, nil
}

// clockPixel is the pixel that a clock from the playfield's left starts at.
func clockPixel(clock int) int { return clock*3>>1 + pixel.TouchLeft }

func (p *platforms) Sprites() int { return 2 * len(p.p) }

func (p *platforms) Start(w World) {
	p.start(w)
	p.shown = nil
}

// Frame: what the last frame showed is what the player stands on in this one;
// unless a bullet touches them too: they fall straight off. And on their tick
// a step.
func (p *platforms) Frame(w World) {
	p.woken = waking{}
	shot := w.BulletTouches()
	p.shown = nil
	for _, o := range p.p {
		if p.out && !shot {
			p.shown = append(p.shown, Footing{Art: platformArt[p.picture&1], X: clockPixel(o.x), Y: o.y})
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

// Floor is where the last frame showed them.
func (p *platforms) Floor() []Footing { return p.shown }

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
