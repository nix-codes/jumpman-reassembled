package hazard

import (
	"fmt"
	"slices"

	"jumpman/internal/data"
	"jumpman/internal/pixel"
	"jumpman/internal/screen"
)

// Gates are bars that hang from above and grow down to shut a passage or
// shrink to open it, a line a tick; they kill on touch. Behind them are bombs of
// the hazard's own, and some of the level's bombs move the gates or make the
// player fade away. Modelled on the Atari 800 Jumpman's level 15, GRAND
// PUZZLE II (BarHandler, BarTriggers, PMBombTouch, FadeHandler). Only on a
// level drawn in pixels.
//
//	{"kind": "gates", "shape": "bar", "points": 500,
//	 "gates": [{"x": 140, "y": 22, "open": 14, "shut": 28, "from": 28, "goes": "open"},
//	           {"x": 110, "y": 62, "open": 10, "shut": 28, "from": 10, "goes": "shut", "swings": true},
//	           {"x": 110, "y": 142, "open": 10, "shut": 28, "from": 28, "guards": true}],
//	 "guard": {"left": 81, "right": 168, "y": 143},
//	 "bombs": [{"shape": "own-1", "x": 122, "y": 42, "shuts": [1]}],
//	 "actions": [{"bomb": {"x": 230, "y": 4}, "opens": [2]},
//	             {"bomb": {"x": 20, "y": 110}, "fades": true}]}
//
// A gate is the level's shape "shape", a line high, drawn again on each of its
// lines: its top is at x, y, and it's "open" to "shut" lines long, "from" as the
// level starts. It "goes" "open" or "shut" from there, or
// stays if that's left out. One that "swings" opens and shuts without end.
// One that "guards" shuts while the player is in the "guard" area, from X
// "left" up to "right" and at "y" or lower, and can be seen, and opens while not.
//
// "bombs" are its own, up to 8 of the level's shapes "shape", drawn at x, y. These
// shapes and the gates' are in colours that mean nothing to the player. They
// don't add to the bombs the level needs, but each counts as one of those, for
// "points" in all (100-9999), and shows JM's "500" for 96 frames. "actions" are
// what the level's bombs do as they're taken. "opens" and "shuts" are the gates
// that start to, numbered from 1.
//
// A bomb whose action "fades" makes the player fade out over 15 ticks: then they can't be
// seen at all, no gate guards against them, and the gates and bombs are behind the
// playfield. They come back at once as they
// take a bomb without it or one of the hazard's with "seen", or as they fall.
//
// As in that game:
//   - the ticks are the hazard's own, as often as the game's but never stopping
//     for the player's falls, the gates' a frame before the fading's;
//   - the gates stand still from a death until the next life starts, but while
//     one touches the player (DeadFrame), and from the last bomb on whatever
//     touches (Unhook takes them off the interrupt);
//   - what a gate or a bomb touches on the screen counts, to the pixel, by the
//     player's body (World.TouchesPlayer), looked at every frame;
//   - a falling player takes no bomb of the hazard's;
//   - a second "500" within the first one's time leaves the first where it is.
type gates struct {
	shape   string
	art     string // a line of a gate, a character a colour clock
	points  int
	g       []gate
	guard   gateGuard
	bombs   []gateBomb
	actions map[Cell]gateAction

	out    bool        // play has started
	drawn  bool        // the gates have been drawn: with their first tick
	wait   int         // frames to the fading's next tick
	then   *gateAction // what a bomb just taken does, from the next frame on
	hit    bool        // a gate has touched the player since the last tick
	woken  waking
	fading bool
	shade  int // how bright the player is, 15-0 (PCOLR0); 0 can't be seen

	shown  int     // frames the "500" goes on for, 0 when it isn't there
	prize  gateTag // the "500"
	left   gateTag // one the next left behind
	frames byte    // frames counted, for the "500"'s colour
}

type gate struct {
	x, y       int
	open, shut int // its lengths
	long       int
	from       int // as the level starts
	goes       gateWay
	first      gateWay
	swings     bool
	guards     bool
}

type gateWay byte

const (
	gateStays gateWay = iota
	gateShuts
	gateOpens
)

type gateGuard struct {
	Left  int `json:"left"`
	Right int `json:"right"`
	Y     int `json:"y"`
}

type gateBomb struct {
	shape string
	x, y  int
	art   []string // its pixels, a character a colour clock
	gateAction
	taken bool
}

type gateAction struct {
	opens, shuts []int
	fades, seen  bool
}

// gateTag is a "500" on the screen.
type gateTag struct {
	y      int
	colour byte
	on     bool
}

const (
	maxGates    = 8
	maxGateBomb = 8

	gateTop = 0xA4 // the "500"'s top 16 lines; its last 11 at $A8

	gateShade     = 15
	gateTagFrames = 96
	gateTagAbove  = 8   // lines above the player's figure
	gateTagX      = 123 // the middle of the screen
)

// gateTagArt is PopupGfx: "500", one digit above the other, 8x27.
var gateTagArt = [27]byte{
	0x7C, 0x7C, 0x60, 0x7C, 0x7E, 0x06, 0x7E, 0x3C, 0x00,
	0x3C, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66, 0x3C, 0x00,
	0x3C, 0x66, 0x66, 0x66, 0x66, 0x66, 0x66, 0x3C, 0x00,
}

// gateShades are the player's colours as they fade, by their brightness: the
// chip's nearest to the Atari's greys, -1 for their own, 0 for none.
var gateShades = [gateShade + 1]int{0, 1, 1, 1, 1, 1, 14, 14, 14, 14, 14, 14, 14, 14, -1, -1}

func init() {
	Register(Kind{Name: "gates", New: newGates, Slots: []byte{gateTop, gateTop + 4},
		Sprites: map[byte]data.Sprite{gateTop: artSprite(gateTagArt[:16]), gateTop + 4: artSprite(gateTagArt[16:])}})
}

func newGates(settings []byte, level Level) (Hazard, error) {
	type action struct {
		Opens []int `json:"opens"`
		Shuts []int `json:"shuts"`
	}
	var s struct {
		Shape  string `json:"shape"`
		Points *int   `json:"points"`
		Gates  []struct {
			X      int    `json:"x"`
			Y      int    `json:"y"`
			Open   int    `json:"open"`
			Shut   int    `json:"shut"`
			From   int    `json:"from"`
			Goes   string `json:"goes"`
			Swings bool   `json:"swings"`
			Guards bool   `json:"guards"`
		} `json:"gates"`
		Guard *gateGuard `json:"guard"`
		Bombs []struct {
			Shape string `json:"shape"`
			X     int    `json:"x"`
			Y     int    `json:"y"`
			Seen  bool   `json:"seen"`
			action
		} `json:"bombs"`
		Actions []struct {
			Bomb struct {
				X int `json:"x"`
				Y int `json:"y"`
			} `json:"bomb"`
			Fades bool `json:"fades"`
			action
		} `json:"actions"`
	}
	if err := Decode(settings, &s); err != nil {
		return nil, err
	}
	if level.Pixels == nil {
		return nil, fmt.Errorf("gates have bombs drawn as shapes, on a level drawn in pixels: this one is a map")
	}
	h := &gates{shape: s.Shape, points: 500, actions: map[Cell]gateAction{}}
	bar, err := gateShape(level, `"shape"`, s.Shape)
	if err != nil {
		return nil, err
	}
	if bar.Height() != 1 {
		return nil, fmt.Errorf("shape %q is %d lines high: a gate's is 1", s.Shape, bar.Height())
	}
	if s.Points != nil {
		if *s.Points < 100 || *s.Points > maxPoints {
			return nil, fmt.Errorf(`"points" is %d: it should be 100-%d`, *s.Points, maxPoints)
		}
		h.points = *s.Points
	}
	if len(s.Gates) == 0 || len(s.Gates) > maxGates {
		return nil, fmt.Errorf(`"gates" has %d: it should have 1-%d`, len(s.Gates), maxGates)
	}
	for i, g := range s.Gates {
		way, ok := map[string]gateWay{"": gateStays, "open": gateOpens, "shut": gateShuts}[g.Goes]
		switch {
		case !ok:
			return nil, fmt.Errorf(`gate %d's "goes" is %q: it should be "open" or "shut"`, i+1, g.Goes)
		case g.Open < 1 || g.Open >= g.Shut:
			return nil, fmt.Errorf(`gate %d is %d lines "open" and %d "shut": it should be longer shut, and at least 1 line open`, i+1, g.Open, g.Shut)
		case g.From < g.Open || g.From > g.Shut:
			return nil, fmt.Errorf(`gate %d is %d lines "from" the start: it should be %d-%d`, i+1, g.From, g.Open, g.Shut)
		case g.X < 0 || g.X+bar.Width() > screen.Width || g.Y < 0 || g.Y+g.Shut > screen.PlayHeight:
			return nil, fmt.Errorf("gate %d at x %d, y %d goes outside the play area", i+1, g.X, g.Y)
		case g.Guards && s.Guard == nil:
			return nil, fmt.Errorf(`gate %d guards, but "guard" is missing: the area it does`, i+1)
		}
		h.art = clockArt(bar, g.X)[0]
		h.g = append(h.g, gate{x: g.X, y: g.Y, open: g.Open, shut: g.Shut, from: g.From, first: way, swings: g.Swings, guards: g.Guards})
	}
	if s.Guard != nil {
		h.guard = *s.Guard
	}
	check := func(who string, a action) (gateAction, error) {
		for _, n := range slices.Concat(a.Opens, a.Shuts) {
			if n < 1 || n > len(h.g) {
				return gateAction{}, fmt.Errorf("%s moves gate %d: there are %d", who, n, len(h.g))
			}
		}
		return gateAction{opens: a.Opens, shuts: a.Shuts}, nil
	}
	if len(s.Bombs) > maxGateBomb {
		return nil, fmt.Errorf(`"bombs" has %d: it should have at most %d`, len(s.Bombs), maxGateBomb)
	}
	for i, b := range s.Bombs {
		sh, err := gateShape(level, fmt.Sprintf(`bomb %d's "shape"`, i+1), b.Shape)
		if err != nil {
			return nil, err
		}
		if b.X < 0 || b.Y < 0 || b.X+sh.Width() > screen.Width || b.Y+sh.Height() > screen.PlayHeight {
			return nil, fmt.Errorf("bomb %d at x %d, y %d goes outside the play area", i+1, b.X, b.Y)
		}
		a, err := check(fmt.Sprint("bomb ", i+1), b.action)
		if err != nil {
			return nil, err
		}
		a.seen = b.Seen
		h.bombs = append(h.bombs, gateBomb{shape: b.Shape, x: b.X, y: b.Y, art: clockArt(sh, b.X), gateAction: a})
	}
	for i, b := range s.Actions {
		c, ok := level.PixelBomb(b.Bomb.X, b.Bomb.Y)
		if !ok {
			return nil, fmt.Errorf("action %d: there's no bomb at x %d, y %d (or another shares its cell)", i+1, b.Bomb.X, b.Bomb.Y)
		}
		if _, ok := h.actions[c]; ok {
			return nil, fmt.Errorf("action %d: the bomb at x %d, y %d has one already", i+1, b.Bomb.X, b.Bomb.Y)
		}
		a, err := check(fmt.Sprint("action ", i+1), b.action)
		if err != nil {
			return nil, err
		}
		a.fades = b.Fades
		h.actions[c] = a
	}
	return h, nil
}

// gateShape is the level's shape called name, which what's called who names: it
// must mean nothing to the player.
func gateShape(level Level, who, name string) (*pixel.Shape, error) {
	sh := level.Shape(name)
	if sh == nil {
		return nil, fmt.Errorf(`%s is %q: the level has no such shape in "art"`, who, name)
	}
	for _, row := range sh.Rows {
		for _, c := range row {
			if c == 2 || c == 4 || c == 6 || c == 8 {
				return nil, fmt.Errorf(`shape %q has colour %d: it can't be green (2), dark blue (4), dark red (6) or red (8), which the player touches`, name, c)
			}
		}
	}
	return sh, nil
}

// clockArt is a shape's picture as World.TouchesPlayer takes it, with the
// shape's left edge at screen x: a clock is touched if its first pixel is.
func clockArt(sh *pixel.Shape, x int) []string {
	art := make([]string, sh.Height())
	for y := range art {
		var line []byte
		for c := pixel.Clock(x); ; c++ {
			px := c*3>>1 + pixel.TouchLeft - x
			if px >= sh.Width() {
				break
			}
			on := byte('.')
			if px >= 0 && sh.Rows[y][px] != pixel.Clear && sh.Rows[y][px] != 0 {
				on = '#'
			}
			line = append(line, on)
		}
		art[y] = string(line)
	}
	return art
}

// Sprites: two "500"s, each in two.
func (h *gates) Sprites() int { return 4 }

// Start: the gates' first tick is a frame before the fading's, which comes
// as the hail's does.
func (h *gates) Start(w World) {
	for i := range h.g {
		h.g[i].long, h.g[i].goes = h.g[i].from, h.g[i].first
	}
	for i, b := range h.bombs {
		h.bombs[i].taken = false
		w.DrawOverlay(b.shape, b.x, b.y)
	}
	h.out, h.drawn, h.then, h.hit, h.woken = false, false, nil, false, waking{}
	h.wait = max(w.Speed()-3, 1)
	h.fading, h.shade = false, gateShade
	h.shown, h.prize, h.left, h.frames = 0, gateTag{}, gateTag{}, 0
}

// Restart: what killed the player is over; the gates stay as they are.
func (h *gates) Restart(World) { h.hit, h.woken = false, waking{} }

// Frame: a look at what touches, what sets the gates going, the fading and
// the gates.
func (h *gates) Frame(w World) {
	h.woken = waking{}
	if !h.out {
		h.out = true
		if h.wait == 1 {
			h.move(w)
		}
	}
	h.bombDone()
	h.tags()
	if !h.hit && !w.PlayerFalling() {
		h.take(w)
	}
	h.hit = h.hit || h.touch(w)
	h.count(w, h.hit || w.PlayerFalling())
}

// LateFrame: the gates' tick, after the player's.
func (h *gates) LateFrame(w World) { h.step(w) }

// step is the gates' tick if it's due, a frame before the fading's.
func (h *gates) step(w World) {
	if h.wait == 1 {
		h.move(w)
	}
}

func (h *gates) bombDone() {
	if h.then != nil {
		h.do(*h.then)
		h.fading, h.then = h.then.fades, nil
	}
}

// DeadFrame: the gates stand still, their ticks going on, but as in that
// game a touch sets them moving (it makes the player's state falling, not dead).
func (h *gates) DeadFrame(w World, p DeadPhase) {
	if !h.out {
		return
	}
	h.bombDone()
	h.tags()
	on, tick := h.woken.dead(w, h.touch(w), p)
	h.count(w, true)
	if on && p != Ended && !(tick && p == Lying) { // the player's tick is before the gates'
		h.step(w)
	}
}

// tags is a frame of the "500"s (PopupHandler).
func (h *gates) tags() {
	h.frames++
	if h.shown == 0 {
		return
	}
	h.shown--
	c := blockColours[h.frames>>3&7]
	h.prize.colour, h.left.colour = c, c
	h.prize.on = h.shown != 0
}

// take: the hazard's bomb that the player touches (PMBombTouch).
func (h *gates) take(w World) {
	for i := range h.bombs {
		b := &h.bombs[i]
		if b.taken || !w.TouchesPlayer(b.art, b.x, b.y) {
			continue
		}
		b.taken = true
		h.do(b.gateAction)
		if b.seen {
			h.fading = false
		}
		w.EraseOverlay(b.shape, b.x, b.y)
		w.DefuseBomb()
		w.AddScore(h.points - 100)
		if h.shown != 0 {
			h.left = h.prize
		}
		_, y := w.PlayerAt()
		h.prize, h.shown = gateTag{y: y - gateTagAbove, colour: blockColours[h.frames>>3&7], on: true}, gateTagFrames
		return
	}
}

// BombTaken: one of the level's own bombs (BombAction1 to 5).
func (h *gates) BombTaken(_ World, row, col int) {
	a := h.actions[Cell{Row: row, Col: col}]
	h.then = &a
}

func (h *gates) do(a gateAction) {
	for _, n := range a.opens {
		h.g[n-1].goes = gateOpens
	}
	for _, n := range a.shuts {
		h.g[n-1].goes = gateShuts
	}
}

// touch: whether a gate, as the last frame showed it, touches the player.
func (h *gates) touch(w World) bool {
	if !h.drawn {
		return false
	}
	for _, g := range h.g {
		art := make([]string, g.long)
		for i := range art {
			art[i] = h.art
		}
		if w.TouchesPlayer(art, g.x, g.y) {
			return true
		}
	}
	return false
}

// count is a frame of what sets gates going by themselves (BarTriggers), of
// the fading (FadeHandler), down being whether the player falls or is dead.
func (h *gates) count(w World, down bool) {
	x, y := w.PlayerAt()
	near := y >= h.guard.Y && x >= h.guard.Left && x < h.guard.Right && h.shade != 0
	for i := range h.g {
		switch g := &h.g[i]; {
		case g.guards && near:
			g.goes = gateShuts
		case g.guards:
			g.goes = gateOpens
		case g.swings && g.goes == gateStays:
			g.goes = gateOpens
			if g.long == g.open {
				g.goes = gateShuts
			}
		}
	}

	h.wait--
	tick := h.wait <= 0
	if tick {
		h.wait = w.Speed()
	}
	switch {
	case down || !h.fading:
		h.fading, h.shade = false, gateShade
	case tick && h.shade > 0:
		h.shade--
	}
	w.ColourPlayer(gateShades[h.shade])
	w.OverlayBehind(h.shade == 0)
}

// move is the gates' tick (BarHandler): a line, or at the end of its way
// a gate stays.
func (h *gates) move(w World) {
	if !h.drawn {
		h.drawn = true
		for _, g := range h.g {
			for i := range g.long {
				w.DrawOverlay(h.shape, g.x, g.y+i)
			}
		}
	}
	for i := range h.g {
		switch g := &h.g[i]; {
		case g.goes == gateShuts && g.long < g.shut:
			w.DrawOverlay(h.shape, g.x, g.y+g.long)
			g.long++
		case g.goes == gateOpens && g.long > g.open:
			g.long--
			w.EraseOverlay(h.shape, g.x, g.y+g.long)
		default:
			g.goes = gateStays
		}
	}
}

// Tick: a touch counts until the next tick's look at Touches.
func (h *gates) Tick(World) { h.hit = false }

func (h *gates) Touches(_, _ byte) bool { return h.hit }

func (h *gates) Draw(sp []screen.Sprite) {
	for i, t := range []gateTag{h.prize, h.left} {
		for k := range 2 {
			s := &sp[2*i+k]
			*s = screen.Sprite{Y: hiddenY, Pattern: gateTop + 4*byte(k)}
			if t.on {
				*s = screen.Sprite{X: gateTagX, Y: byte(t.y + 16*k - 1), Pattern: gateTop + 4*byte(k), Colour: t.colour}
			}
		}
	}
}
