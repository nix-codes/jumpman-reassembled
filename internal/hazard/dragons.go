package hazard

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"

	"jumpman/internal/pixel"
	"jumpman/internal/screen"
	"jumpman/internal/soundset"
)

// Dragons walk a network of paths (paths.go), whose forks they take
// depending on how low the player is, and kill on touch. The player throws a
// sword at them: fire with the joystick to a side throws it that way instead
// of jumping (SideShooter). A dragon it touches is gone, back to where it
// started, for points, and every few hits take the next piece of the
// level's walls down a step. Modelled on the Atari 800 Jumpman's level 14,
// DRAGON SLAYER (DragonHandler, BranchHandler, SwordHandler, FrameHook,
// LowerWall).
//
//	{"kind": "dragons", "sword_colour": 13, "points": 50,
//	 "dragons": [{"x": -58, "y": 80, "colour": 4, "path": "2E00"}],
//	 "heights": {"bottom": 119, "third": 79},
//	 "paths": {"2E00": [[0, 2, 40], {"when": "bottom", "go": "2E36"}, ...]},
//	 "hits": 4, "walls": [{"x": 188, "y": 42, "width": 6, "height": 6, "by": 2}]}
//
// x, y is the top-left corner a dragon starts at, which can be off the
// screen, "path" the path it starts on, colour 2-15 (white if left out). The
// conditions of a path's "when" are heights' names: one holds while the
// player's Y is that or more, so a player low down makes several hold. Every
// "hits" hits (4 if left out) the next of "walls", a box of the playfield, moves "by" lines down.
//
// As in that game, there's no chance in it:
//   - the dragons take a step on a tick of their own, as often as the game's
//     but never stopping for the player's falls; reading a path's next move
//     takes a step's time;
//   - they stand still from a death until the next life starts, where they
//     are, but while they touch the player (DeadFrame);
//   - there's one sword, thrown from the player's place whatever they're
//     doing. It flies an arc of its own, a step as often as the player moves
//     (World.PlayerMoves), through anything but a dragon. Dead, it hangs in
//     the air, and flies on in the next life;
//   - of two dragons hit at once only the first is;
//   - what's hit, and hits, are the pictures on the screen, to the pixel; the
//     player by their body only (World.TouchesPlayer).
type dragons struct {
	net     *pathNet
	heights []int // the player's Y from which on each condition holds
	d       []hunter

	swordColour byte
	points      int
	hits        int // that take the next of walls down
	walls       []wall

	out    bool // shown
	wait   int  // frames to the next step
	toggle int  // flips each step: the walk's second picture (DragonAnimToggle)
	sword  sword
	struck int  // hits so far (HitCount)
	fallen int  // walls taken down (WallIndex)
	hit    bool // one has touched the player since the last tick
	woken  bool // walking though the player is dead
	lying  int  // frames the player has lain dead
}

// sword is the player's: thrown while step isn't 0.
type sword struct {
	clock, y int // its top-left corner, in the Atari's colour clocks and in lines
	way      int // 1 thrown right, -1 left
	step     int // the arc's next step, from 1; 0 when it's not thrown
}

// wall is a box of the playfield, and how far it's taken down.
type wall struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
	By     int `json:"by"`
}

const (
	maxDragons    = 4
	dragonLeft    = -64 // the leftmost a dragon can be, off the screen
	dragonHits    = 4
	swordAcross   = 3 // clocks a step
	swordColour   = 15
	swordPattern  = hunterPattern + 4*byte(len(dragonArt)) // to the right, then left
	collisionFrom = -14                                    // the clocks between which that game's chip sees touches
	collisionTo   = 173
)

// swordPath is the arc: whether each step goes across, and its lines
// (SwordPath). The step after the last ends it.
var swordPath = [...]struct{ across, dy int }{
	{1, -2}, {1, -2}, {1, -2}, {1, 0}, {1, -2}, {1, 0}, {1, -2}, {1, 0}, {1, 0}, {1, 0}, {1, 2},
	{1, 0}, {1, 2}, {1, 0}, {1, 2}, {1, 0}, {1, 2}, {1, 2}, {1, 2}, {0, 2}, {1, 2}, {0, 2},
}

var (
	// swordThrow is a throw, and dragonHit a dragon hit: the saucers' shot
	// and hit; JM's set has JM's (SwordSound, FallSound).
	swordThrow = soundset.Songs("dragons/sword", 22, 23)
	dragonHit  = soundset.Songs("dragons/hit", soundSaucerHit)
)

// dragonArt is JM's dragon (DragonGfx), its pictures 1-6, as hunterArt.
var dragonArt = [6][]string{
	{"........", "....##..", "....####", "..#####.", "..###..#", "..###...", "...##...", "..####..", ".#.#.#..", "#..#.##."},
	{"........", "....##..", "....####", "..######", "..###...", "..###...", "#..##...", "######..", "..##.#..", "..#..##."},
	{"........", "..##....", "####....", ".#####..", "#..###..", "...###..", "...##...", "..####..", "..#.#.#.", ".##.#..#"},
	{"........", "..##....", "####....", "######..", "..####..", "..####..", "..##...#", ".#######", ".#.##...", ".#..#..."},
	{"........", "#..##..#", "##.##.##", "########", ".######.", "...##...", "...##...", "..####..", "..#..#..", "..#..#.."},
	{"........", "...##...", "...##...", "..####..", ".######.", "########", "##.##.##", "#.####.#", "..#..#..", "..#..#.."},
}

// swordArt is JM's sword (SwordGfx), to the right and to the left.
var swordArt = [2][]string{
	{"........", "........", "......#.", ".#######", "......#."},
	{"........", "........", ".#......", "#######.", ".#......"},
}

func init() {
	k := Kind{Name: "dragons", New: newDragons, Sprites: clockSprites(append(dragonArt[:], swordArt[:]...)),
		Sounds: []soundset.Event{swordThrow, dragonHit}}
	for slot := range k.Sprites {
		k.Slots = append(k.Slots, slot)
	}
	slices.Sort(k.Slots)
	Register(k)
}

func newDragons(settings []byte, level Level) (Hazard, error) {
	var s struct {
		Dragons []struct {
			X      int    `json:"x"`
			Y      int    `json:"y"`
			Colour *int   `json:"colour"`
			Path   string `json:"path"`
		} `json:"dragons"`
		Heights     map[string]int               `json:"heights"`
		Paths       map[string][]json.RawMessage `json:"paths"`
		SwordColour *int                         `json:"sword_colour"`
		Points      int                          `json:"points"`
		Hits        *int                         `json:"hits"`
		Walls       []wall                       `json:"walls"`
	}
	if err := Decode(settings, &s); err != nil {
		return nil, err
	}
	if len(s.Dragons) == 0 || len(s.Dragons) > maxDragons {
		return nil, fmt.Errorf(`"dragons" has %d: there should be 1-%d`, len(s.Dragons), maxDragons)
	}
	names := make([]string, 0, len(s.Heights))
	for name := range s.Heights {
		names = append(names, name)
	}
	sort.Strings(names)
	net, err := parsePaths(s.Paths, names)
	if err != nil {
		return nil, err
	}
	d := &dragons{net: net, points: s.Points, hits: dragonHits, walls: s.Walls}
	for _, name := range names {
		d.heights = append(d.heights, s.Heights[name])
	}
	if s.Points < 0 || s.Points > 1000 {
		return nil, fmt.Errorf(`"points" is %d: it should be 0-1000`, s.Points)
	}
	if s.Hits != nil {
		if d.hits = *s.Hits; d.hits < 1 {
			return nil, fmt.Errorf(`"hits" is %d: it should be 1 or more`, d.hits)
		}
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
	if d.swordColour, err = colour(s.SwordColour, `"sword_colour"`); err != nil {
		return nil, err
	}
	for i, sd := range s.Dragons {
		c, err := colour(sd.Colour, `"colour"`)
		if err == nil {
			err = net.check(sd.Path, sd.X, sd.Y, dragonPlace)
		}
		if err != nil {
			return nil, fmt.Errorf("dragon %d: %w", i+1, err)
		}
		d.d = append(d.d, hunter{startX: sd.X, startY: sd.Y, colour: c, start: net.start[sd.Path]})
	}
	if len(s.Walls) > 0 && level.Pixels == nil {
		return nil, fmt.Errorf(`"walls" are for levels drawn in pixels`)
	}
	for i, w := range s.Walls {
		if w.Width < 1 || w.Height < 1 || w.By < 1 || w.X < 0 || w.X+w.Width > screen.Width || w.Y < 0 || w.Y+w.Height+w.By > screen.PlayHeight {
			return nil, fmt.Errorf(`wall %d: "x" %d, "y" %d, "width" %d, "height" %d and "by" %d: a wall is a box that stays on the play area, taken down`,
				i+1, w.X, w.Y, w.Width, w.Height, w.By)
		}
	}
	return d, nil
}

// dragonPlace: a dragon stays on the play area, or beyond its left edge.
func dragonPlace(x, y int) error {
	if x < dragonLeft || x > screen.Width-hunterWidth || y < 0 || y > screen.PlayHeight-hunterHeight {
		return fmt.Errorf("x %d, y %d: x should be %d-%d and y 0-%d", x, y, dragonLeft, screen.Width-hunterWidth, screen.PlayHeight-hunterHeight)
	}
	return nil
}

func (d *dragons) Sprites() int { return len(d.d) + 1 }

func (d *dragons) ShootsAside() {}

// Start: the dragons at their places (DragonSetup). Their first tick, which
// reads their first moves, comes as the hail's.
func (d *dragons) Start(w World) {
	d.out, d.hit, d.woken = false, false, false
	d.toggle, d.sword, d.struck, d.fallen, d.lying = 0, sword{}, 0, 0, 0
	d.wait = max(w.Speed()-3, 1)
	for i := range d.d {
		d.d[i].home()
		d.d[i].picture = 0
	}
}

// home puts a dragon where it started, on its path's start. Its picture
// stays until it moves.
func (o *hunter) home() { o.pathWalker = pathWalker{x: o.startX, y: o.startY, at: o.start} }

// Restart: what killed the player is over; all stay where they are.
func (d *dragons) Restart(World) { d.hit, d.woken, d.lying = false, false, 0 }

// Frame: a look at what touches, then on their ticks the dragons' step and
// the sword's.
func (d *dragons) Frame(w World) {
	d.woken, d.lying = false, 0
	d.hit = d.hit || d.touch(w)
	d.strike(w)
	d.out = true
	d.count(w, true)
	if w.PlayerMoves() {
		d.swing(w)
	}
}

// DeadFrame: they stand still, their ticks going on, but as in that game a
// touch sets them walking, and the sword flying (it makes the player's state
// falling, not dead): past a player lying dead until their next tick, which
// that game has every other frame, and once one has touched a player
// appearing until the life starts.
func (d *dragons) DeadFrame(w World, p DeadPhase) {
	if !d.out {
		return
	}
	d.woken = d.touch(w) || d.woken || p == Alive
	d.strike(w)
	d.count(w, d.woken)
	if p != Lying {
		return
	}
	if d.lying++; d.lying%2 == 0 {
		if d.woken {
			d.swing(w)
		}
		d.woken = false
	}
}

// touch: whether a dragon, as the last frame showed them, touches the player.
func (d *dragons) touch(w World) bool {
	for _, o := range d.d {
		if d.out && w.TouchesPlayer(dragonArt[o.picture], o.x, o.y) {
			return true
		}
	}
	return false
}

// strike: the first dragon the sword touches goes home, the sword's gone, and the
// walls feel it.
func (d *dragons) strike(w World) {
	if d.sword.step == 0 {
		return
	}
	i := slices.IndexFunc(d.d, d.sword.touches)
	if i < 0 {
		return
	}
	d.d[i].home()
	d.sword.step = 0
	w.PlaySound(dragonHit)
	w.AddScore(d.points)
	if d.struck++; d.struck%d.hits == 0 && d.fallen < len(d.walls) {
		b := d.walls[d.fallen]
		w.LowerField(b.X, b.Y, b.Width, b.Height, b.By)
		d.fallen++
	}
}

// touches: whether the sword's picture is on a pixel of the dragon's.
func (s sword) touches(o hunter) bool {
	left, art := pixel.Clock(o.x), dragonArt[o.picture]
	for dy, row := range s.art() {
		for dx := range row {
			clock, y := s.clock+dx-left, s.y+dy-o.y
			if row[dx] == '#' && y >= 0 && y < len(art) && clock >= 0 && clock < len(art[y]) && art[y][clock] == '#' &&
				s.clock+dx >= collisionFrom && s.clock+dx <= collisionTo {
				return true
			}
		}
	}
	return false
}

func (s sword) art() []string { return swordArt[s.picture()] }

func (s sword) picture() int {
	if s.way < 0 {
		return 1
	}
	return 0
}

// count is a frame of the dragons' ticks, with a step on the tick if they
// walk.
func (d *dragons) count(w World, walk bool) {
	if d.wait--; d.wait > 0 {
		return
	}
	d.wait = w.Speed()
	if !walk {
		return
	}
	_, y := w.PlayerAt()
	d.toggle ^= 1
	for i := range d.d {
		d.d[i].walk(d.net, d.toggle, func(when int) bool { return y >= d.heights[when] })
	}
}

// swing is the sword's tick: a throw, or the next step of the one under way
// (SwordHandler).
func (d *dragons) swing(w World) {
	s := &d.sword
	if dx, _, fire := w.Joystick(); s.step == 0 {
		if !fire || dx == 0 {
			return
		}
		x, y := w.PlayerAt()
		*s = sword{clock: pixel.Clock(x - 1), y: y + 1, way: dx, step: 1}
		w.PlaySound(swordThrow)
	}
	if s.step > len(swordPath) {
		s.step = 0
		return
	}
	m := swordPath[s.step-1]
	s.clock += m.across * s.way * swordAcross
	s.y += m.dy
	s.step++
}

// Tick: a touch counts until the next tick's look at Touches.
func (d *dragons) Tick(World) { d.hit = false }

func (d *dragons) Touches(_, _ byte) bool { return d.hit }

func (d *dragons) Draw(sp []screen.Sprite) {
	for i, o := range d.d {
		sp[i] = clockSprite(o.x, o.y, hunterPattern+4*byte(o.picture), o.colour, d.out)
	}
	s := d.sword
	sp[len(d.d)] = clockSprite(s.clock*3>>1+pixel.TouchLeft, s.y, swordPattern+4*byte(s.picture()), d.swordColour, s.step != 0)
}

// clockSprite is a picture of clockSprites' with its top-left corner at x, y,
// which can be off the screen's sides.
func clockSprite(x, y int, pattern, colour byte, shown bool) screen.Sprite {
	s := screen.Sprite{Y: hiddenY, Pattern: pattern}
	if !shown || x <= -hunterWidth || x >= screen.Width {
		return s
	}
	s.X, s.Y, s.Colour = byte(x), byte(y-1), colour
	if x < 0 {
		s.X, s.Colour = byte(x+32), colour|screen.EarlyClock
	}
	return s
}
