package hazard

import (
	"encoding/json"
	"fmt"

	"jumpman/internal/pixel"
	"jumpman/internal/screen"
	"jumpman/internal/soundset"
)

// Gunmen walk a network of paths (paths.go), and at its forks turn towards
// the player, as hunters do. Touching one does nothing, but one that's level
// with the player, across or down, fires at them, and the shot kills. The
// player shoots back: fire with the joystick held any way fires that way, and
// never jumps (Shooter). A gunman hit is back at a place of its own, on a path
// from there, for points, and the point the screen's quarters meet at moves
// on. Modelled on the Atari 800 Jumpman's level 26, GUNFIGHTER (ShotHandler,
// QuarterHandler, GunmanHandler, ShotHook).
//
//	{"kind": "gunmen", "points": 100, "shot_colour": 5,
//	 "middles": [{"x": 123, "y": 83}, {"x": 30, "y": 25}], "right_y": 83,
//	 "gunmen": [{"x": 170, "y": 160, "colour": 15, "path": "2C80"}],
//	 "back": {"x": -49, "y": 160, "path": "2D9A"},
//	 "paths": {"2C80": [[3, 0, 12], {"when": "bottom left", "go": "2D85"}, ...]}}
//
// x, y is the top-left corner a gunman starts at, "path" the path it starts
// on, colours 2-15 (15, white, if left out); "back" is where one that's hit
// goes on from, which can be off the screen's left edge. "middles" are where
// the quarters meet, the first to begin with, the next after each hit, and
// round: a player whose sprite position is at x or right of it is in a right
// one, at y or below it in a bottom one, but in the right ones at right_y,
// whatever the middle, if that's given. The conditions of a path's "when" are hunters'.
//
// As in that game, there's no chance in it:
//   - all goes by a tick of its own, as often as the game's but never
//     stopping for the player's falls: the player's shot is fired, then the
//     gunmen's, the shots move, 3 clocks or lines, and the gunmen take a step;
//     reading a path's next move takes a step's time;
//   - each has one shot at a time, which goes straight on until it's off the
//     screen, through all but a gunman the player's hits;
//   - from a death until the next life starts the gunmen stand still and
//     nobody fires, but while a shot touches the player (DeadFrame); the shots
//     fly on, into the next life too;
//   - of two gunmen hit at once only the first is;
//   - what's hit, and hits, are the pictures on the screen, to the pixel; the
//     player by their body only (World.TouchesPlayer).
type gunmen struct {
	middles []gunmenMiddle
	rightY  *int
	net     *pathNet
	g       []hunter
	back    pathWalker
	points  int

	shotColour byte
	shots      []atariBullet // each gunman's, then the player's

	out    bool // shown
	wait   int  // frames to the next tick
	toggle int  // flips each tick: the walk's second picture (GunmanAnimToggle)
	middle int  // which of middles it is (SplitIndex)
	hit    bool // a shot has touched the player since the last tick
	woken  waking
}

type gunmenMiddle struct {
	X int `json:"x"`
	Y int `json:"y"`
}

const (
	gunmanSpeed = bulletSpeed
	// Where a shot starts from its gunman's place, or the player's, in clocks
	// and lines.
	gunAcross, gunDown = 3, 4

	// Where a shot is off the screen, as bulletMinX and on.
	shotMinX, shotMaxX = 0x08, 0xF8
	shotMinY, shotMaxY = 0x05, 0xCC
)

var (
	// gunShot is a shot, and gunmanHit a gunman hit: the saucers'; JM's set
	// has JM's (BulletSoundData, HitSound).
	gunShot   = soundset.Songs("gunmen/fire", 22, 23)
	gunmanHit = soundset.Songs("gunmen/hit", soundSaucerHit)
)

// gunmanArt is JM's gunman (GunmanGfx), its pictures 1-6, as hunterArt.
var gunmanArt = [6][]string{
	{"...##...", "...#....", "..####.#", ".#.##.#.", "#..##...", "...##...", "..####..", "..#..#..", ".#...#..", ".##..##."},
	{"...##...", "...#....", "..###...", ".#.###..", "..###...", "...##...", "..####..", "..#..#..", "..#...#.", "..##..##"},
	{"...##...", "....#...", "#.####..", ".#.##.#.", "...##..#", "...##...", "..####..", "..#..#..", "..#...#.", ".##..##."},
	{"...##...", "....#...", "...###..", "..###.#.", "...###..", "...##...", "..####..", "..#..#..", ".#...#..", "##..##.."},
	{"...##..#", "...#..#.", "..####..", ".#.##...", "#..##...", "...##...", ".#####..", "##...#..", ".....#..", ".....##."},
	{"#..##...", ".#..#...", "..####..", "...##.#.", "...##..#", "...##...", "..#####.", "..#...##", "..#.....", ".##....."},
}

func init() {
	Register(Kind{Name: "gunmen", New: newGunmen, Slots: []byte{0xA4, 0xA8, 0xAC, 0xB0, 0xB4, 0xB8},
		Sprites: clockSprites(gunmanArt[:]), Sounds: []soundset.Event{gunShot, gunmanHit}})
}

func newGunmen(settings []byte, _ Level) (Hazard, error) {
	var s struct {
		Points     int            `json:"points"`
		ShotColour *int           `json:"shot_colour"`
		Middles    []gunmenMiddle `json:"middles"`
		RightY     *int           `json:"right_y"`
		Gunmen     []struct {
			X      int    `json:"x"`
			Y      int    `json:"y"`
			Colour *int   `json:"colour"`
			Path   string `json:"path"`
		} `json:"gunmen"`
		Back *struct {
			X    int    `json:"x"`
			Y    int    `json:"y"`
			Path string `json:"path"`
		} `json:"back"`
		Paths map[string][]json.RawMessage `json:"paths"`
	}
	if err := Decode(settings, &s); err != nil {
		return nil, err
	}
	switch {
	case len(s.Middles) == 0:
		return nil, fmt.Errorf(`"middles" is missing: where the screen's quarters meet`)
	case len(s.Gunmen) == 0 || len(s.Gunmen) > maxHunters:
		return nil, fmt.Errorf(`"gunmen" has %d: there should be 1-%d`, len(s.Gunmen), maxHunters)
	case s.Back == nil:
		return nil, fmt.Errorf(`"back" is missing: where a gunman that's hit goes on from`)
	case s.Points < 0 || s.Points > 1000:
		return nil, fmt.Errorf(`"points" is %d: it should be 0-1000`, s.Points)
	}
	colour := func(c *int, what string) (byte, error) {
		switch {
		case c == nil:
			return hunterColour, nil
		case *c < 2 || *c > 15:
			return 0, fmt.Errorf(`%s is %d: it should be 2-15`, what, *c)
		}
		return byte(*c), nil
	}
	net, err := parsePaths(s.Paths, quarters)
	if err != nil {
		return nil, err
	}
	if err := net.check(s.Back.Path, s.Back.X, s.Back.Y, dragonPlace); err != nil {
		return nil, fmt.Errorf(`"back": %w`, err)
	}
	g := &gunmen{middles: s.Middles, rightY: s.RightY, net: net, points: s.Points,
		back: pathWalker{x: s.Back.X, y: s.Back.Y, at: net.start[s.Back.Path]}, shots: make([]atariBullet, len(s.Gunmen)+1)}
	if g.shotColour, err = colour(s.ShotColour, `"shot_colour"`); err != nil {
		return nil, err
	}
	for i, sg := range s.Gunmen {
		c, err := colour(sg.Colour, `"colour"`)
		if err == nil {
			err = net.check(sg.Path, sg.X, sg.Y, dragonPlace)
		}
		if err != nil {
			return nil, fmt.Errorf("gunman %d: %w", i+1, err)
		}
		g.g = append(g.g, hunter{startX: sg.X, startY: sg.Y, colour: c, start: net.start[sg.Path]})
	}
	return g, nil
}

func (g *gunmen) Sprites() int { return len(g.g) }

// Shoot: fire never jumps. The shots go by the gunmen's own tick (tick).
func (g *gunmen) Shoot(World, byte, bool) {}

// Start: the gunmen at their places (GunmanSetup). Their first tick, which
// reads their first moves, comes as the hail's.
func (g *gunmen) Start(w World) {
	g.out, g.hit, g.woken = false, false, waking{}
	g.toggle, g.middle = 0, 0
	g.wait = max(w.Speed()-3, 1)
	clear(g.shots)
	for i := range g.g {
		g.g[i].home()
		g.g[i].picture = 0
	}
}

// Restart: what killed the player is over; all stay where they are.
func (g *gunmen) Restart(World) { g.hit, g.woken = false, waking{} }

// Frame: a look at what's hit, then their tick.
func (g *gunmen) Frame(w World) {
	g.woken = waking{}
	g.hit = g.hit || g.touch(w)
	g.strike(w)
	g.out = true
	g.count(w, true, true)
}

// DeadFrame: only the shots go on, but as in that game a touch sets it all
// going (it makes the player's state falling, not dead): past a player lying
// dead until their next tick, and once one has touched a player appearing
// until the life starts. While they appear the joystick does nothing.
func (g *gunmen) DeadFrame(w World, p DeadPhase) {
	if !g.out {
		return
	}
	on, _ := g.woken.dead(w, g.touch(w), p)
	g.strike(w)
	g.count(w, on, p != Appearing)
}

// touch: whether a gunman's shot, as the last frame showed them, touches the
// player (ShotHook).
func (g *gunmen) touch(w World) bool {
	for _, s := range g.shots[:len(g.g)] {
		if s.touchesPlayer(w) {
			return true
		}
	}
	return false
}

// strike: the first gunman the player's shot touches goes back, the shot's
// gone, and the quarters meet elsewhere (GunmanHit, MoveSplit).
func (g *gunmen) strike(w World) {
	s := &g.shots[len(g.g)]
	for i := range g.g {
		o := &g.g[i]
		if s.state == bulletOut || !s.touches(gunmanArt[o.picture], pixel.Clock(o.x)+atariLeft, o.y+atariTop) {
			continue
		}
		o.pathWalker = g.back
		s.state = bulletOut
		w.AddScore(g.points)
		w.PlaySound(gunmanHit)
		g.middle = (g.middle + 1) % len(g.middles)
	}
}

// touches: whether the shot is on a pixel of art, its top-left corner at a
// clock and a line as that game counts them.
func (l atariBullet) touches(art []string, clock, line int) bool {
	for x := int(l.x); x < int(l.x)+2; x++ {
		for y := int(l.y); y < int(l.y)+2; y++ {
			dx, dy := x-clock, y-line
			if x >= atariSeesFrom && x <= atariSeesTo && dy >= 0 && dy < len(art) && dx >= 0 && dx < len(art[dy]) && art[dy][dx] == '#' {
				return true
			}
		}
	}
	return false
}

// count is a frame of their count, with at its end a tick: the shots move,
// and if on is set all fire, the player only if they may, and the gunmen walk.
func (g *gunmen) count(w World, on, may bool) {
	if g.wait--; g.wait > 0 {
		return
	}
	g.wait = w.Speed()
	if on {
		g.fire(w, may)
	}
	for i := range g.shots {
		g.shots[i].fly()
	}
	if on {
		g.walk(w)
	}
}

// fire is ShotHandler: the player's shot, then the gunmen's.
func (g *gunmen) fire(w World, may bool) {
	x, y := w.PlayerAt()
	px, py := byte(pixel.Clock(x-1)+atariLeft), byte(y+1+atariTop)
	shoot := func(s *atariBullet, x, y byte, dx, dy int8) {
		*s = atariBullet{state: bulletFired, x: x + gunAcross, y: y + gunDown, dx: dx, dy: dy}
		w.PlaySound(gunShot)
	}
	if s := &g.shots[len(g.g)]; s.state == bulletOut && may {
		if dx, dy, fire := w.Joystick(); fire && (dx != 0 || dy != 0) {
			shoot(s, px, py, int8(dx*gunmanSpeed), int8(dy*gunmanSpeed))
		}
	}
	for i, o := range g.g {
		s := &g.shots[i]
		gx, gy := byte(pixel.Clock(o.x)+atariLeft), byte(o.y+atariTop)
		switch {
		case s.state != bulletOut:
		case gx == px:
			way := int8(-gunmanSpeed)
			if gy < py {
				way = gunmanSpeed
			}
			shoot(s, gx, gy, 0, way)
		case gy == py:
			way := int8(-gunmanSpeed)
			if gx < px {
				way = gunmanSpeed
			}
			shoot(s, gx, gy, way, 0)
		}
	}
}

// fly is a tick of a gunman's or the player's shot (MoveShots).
func (l *atariBullet) fly() {
	if l.state == bulletOut {
		return
	}
	l.x += byte(l.dx)
	l.y += byte(l.dy)
	if l.x < shotMinX || l.x >= shotMaxX || l.y < shotMinY || l.y >= shotMaxY {
		l.state = bulletOut
	}
}

// walk is a step of each, by the player's quarter (QuarterHandler,
// GunmanHandler).
func (g *gunmen) walk(w World) {
	x, y := w.PlayerAt()
	m, quarter := g.middles[g.middle], 0
	if x >= m.X {
		quarter++
		if g.rightY != nil {
			m.Y = *g.rightY
		}
	}
	if y >= m.Y {
		quarter += 2
	}
	g.toggle ^= 1
	for i := range g.g {
		g.g[i].walk(g.net, g.toggle, func(when int) bool { return when == quarter })
	}
}

// Tick: a touch counts until the next tick's look at Touches.
func (g *gunmen) Tick(World) { g.hit = false }

func (g *gunmen) Touches(_, _ byte) bool { return g.hit }

func (g *gunmen) Draw(sp []screen.Sprite) {
	for i, o := range g.g {
		sp[i] = clockSprite(o.x, o.y, hunterPattern+4*byte(o.picture), o.colour, g.out)
	}
}

// Dots are the shots.
func (g *gunmen) Dots() []screen.Dot {
	var out []screen.Dot
	for _, s := range g.shots {
		if s.state != bulletOut {
			out = append(out, s.dot(g.shotColour))
		}
	}
	return out
}
