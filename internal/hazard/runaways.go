package hazard

import (
	"fmt"

	"jumpman/internal/data"
	"jumpman/internal/pixel"
	"jumpman/internal/screen"
	"jumpman/internal/soundset"
)

// Runaways are bombs that run away from the player, and are defused by
// touching them, sitting or running. Modelled on Jumpman's level 11, RUNAWAY
// (PlaceBombs, RunawayHandler, RunHandler, CatchRunaway). Only on a level
// drawn in pixels: the sitting bombs are one of its shapes, drawn and
// erased by the hazard, and the level's own "bombs" can be left empty.
//
//	{"kind": "runaways", "shape": "sitting", "count": 12, "colour": 10,
//	 "spots": [{"x": 14, "y": 6}, {"x": 53, "y": 6}, ...]}
//
// "spots" are where bombs can sit, their shape's top-left corners; "count"
// is how many bombs there are, 1 to the spots' number, all of them needed
// to end the level (they're added to its bombs left). "shape" is the
// sitting bomb, drawn in a colour that means nothing to the player (not
// green, dark blue, dark red or red): the hazard takes it, not the level.
// "colour" is the runners', 2-15 (dark yellow, JM's
// $1A, if left out).
//
// JM's screen is a grid of 8 by 8 squares, 32 colour clocks by 32
// scanlines, here 48 pixels by 32 lines, from x -64, y -32 for a spot's
// corner and from the player's sprite position 1 left and 1 down: at most
// one spot in a square. As in JM:
//   - as the level starts (not after a lost life), the bombs go on
//     random free spots: a random square, again until one with a free
//     spot comes up;
//   - each game-speed tick, unless 2 are running already, a runner
//     touches the player, or the player touches a sitting bomb: a random
//     square is picked, and a bomb sitting there starts running; if none
//     does, a bomb in the player's own square starts running, scared,
//     with its squeals;
//   - a runner is JM's little figure, 6 by 6. It goes up, right, down or
//     left at random, a step a tick: 3 pixels across (JM's 2 clocks), 2
//     lines down. Across it wraps over JM's 256 clocks (x -64 to 319, off
//     the screen past the sides); off the top or the bottom it comes back
//     in at the top, going down. One that lands exactly on a free spot
//     sits down there;
//   - a runner touching the player, checked every frame, is caught: the
//     bomb is defused, with the bomb's sound and 100 points, and the next
//     catch waits 5 frames. Runners don't hurt the player;
//   - so is a sitting bomb the player's body touches, however many run,
//     and while they fall too (CheckBombPickup). It has no wait after a
//     catch, nor a catch after it, but a wait of its own: 6 frames after the
//     last while something is still touched;
//   - after a lost life the runners go on, and the bombs stay where they
//     are (no Restarter).
//
// A runner touches the player when one of its pixels is in a box 10 wide
// and 10 high, from their sprite position 1 down: their outline's (6 wide,
// from 2 right) and 2 pixels more to each side. JM's sprites touch from
// 3 pixels left of the player's to 9 right, a step further out than the
// outline would, measured (game-recomp's docs/level-tiles/trace/level11.py);
// a runner is 3 pixels a step, and so is JM's walk, so with 2 more pixels
// it's the same steps, also for a player a pixel off JM's places. The
// player touches a sitting bomb as World.TouchesPlayer has it.
type runaways struct {
	shape string
	art   []string // its picture for World.TouchesPlayer
	runC  byte     // the runners'
	spots []runSpot
	count int

	run      [maxRunners]runner
	cooldown int  // CatchCooldown: frames to the next catch
	wait     int  // BombCooldown: frames since a sitting bomb was taken
	touched  bool // the player touches a sitting bomb in this frame
	took     int  // the spot whose bomb they took in this frame, or -1
}

type runSpot struct {
	x, y     int
	cell     int // its square: column + 8 rows
	occupied bool
}

type runner struct {
	on     bool
	x, y   int // its top-left corner, as a spot's
	dx, dy int
}

const (
	maxRunners = 2

	runPattern  = 0xA4
	runCellX    = -64 // the grid's corner, for a spot's corner
	runCellY    = -32
	runCellW    = 48
	runCellH    = 32
	runCells    = 8   // squares across and down
	runLeft     = -64 // across, x wraps over JM's 256 clocks
	runAcross   = 384
	runTop      = -32 // JM's sprite Y 0
	runBottom   = 170 // JM's $CA: one past it comes back in at runTop
	runDX       = 3   // JM's 2 clocks
	runDY       = 2
	runSize     = 6
	runCooldown = 5
	runWait     = 6
	runReach    = 2 // how far a touch goes past the player's outline, across
)

// runArt is JM's RunawayGfx (#..#, .##., #..#, 2 lines each), its 4
// clocks 6 pixels, as the bomb's shape draws JM's.
var runArt = [runSize]string{"##..##", "##..##", "..##..", "..##..", "##..##", "##..##"}

var runSprites = func() map[byte]data.Sprite {
	var s data.Sprite
	for r := range s {
		line := "................"
		if r < runSize {
			line = runArt[r] + line[runSize:]
		}
		s[r] = line
	}
	return map[byte]data.Sprite{runPattern: s}
}()

// The scared squeals: JMJ's bounce; JM's set has JM's two ScareSounds.
var runScare = soundset.Songs("runaways/scare", 26)

// JM's DirDX, DirDY: up, right, down, left.
var runDirs = [4][2]int{{0, -runDY}, {runDX, 0}, {0, runDY}, {-runDX, 0}}

func init() {
	Register(Kind{Name: "runaways", New: newRunaways, Slots: []byte{runPattern},
		Sprites: runSprites, Sounds: []soundset.Event{runScare}})
}

func newRunaways(settings []byte, level Level) (Hazard, error) {
	var s struct {
		Shape  string `json:"shape"`
		Count  int    `json:"count"`
		Colour *int   `json:"colour"`
		Spots  []struct {
			X int `json:"x"`
			Y int `json:"y"`
		} `json:"spots"`
	}
	if err := Decode(settings, &s); err != nil {
		return nil, err
	}
	if level.Pixels == nil {
		return nil, fmt.Errorf("runaways sit as a shape of a level drawn in pixels: this one is a map")
	}
	if s.Shape == "" {
		return nil, fmt.Errorf(`"shape" is missing: it names the level's shape of a sitting bomb`)
	}
	sh := level.Shape(s.Shape)
	if sh == nil {
		return nil, fmt.Errorf(`"shape" is %q: the level has no such shape in "art"`, s.Shape)
	}
	h := &runaways{shape: s.Shape, runC: 10, count: s.Count}
	colours, colour := map[byte]bool{}, byte(0)
	for _, r := range sh.Rows {
		for _, c := range r {
			if c != 0 && c < 16 {
				colours[c] = true
				colour = c
			}
		}
	}
	if len(colours) != 1 || colour <= 8 && colour%2 == 0 {
		return nil, fmt.Errorf(`shape %q should be drawn in one colour, not green (2), dark blue (4), dark red (6) or red (8): the hazard takes the bombs, not the level`, s.Shape)
	}
	h.art = sittingArt(sh)
	if s.Colour != nil {
		if *s.Colour < 2 || *s.Colour > 15 {
			return nil, fmt.Errorf(`"colour" is %d: it should be 2-15`, *s.Colour)
		}
		h.runC = byte(*s.Colour)
	}
	if len(s.Spots) == 0 {
		return nil, fmt.Errorf(`"spots" is missing: where the bombs can sit`)
	}
	cells := map[int]int{}
	for i, sp := range s.Spots {
		col, row := floorDiv(sp.X-runCellX, runCellW), floorDiv(sp.Y-runCellY, runCellH)
		if sp.X < 0 || sp.Y < 0 || sp.X+sh.Width() > screen.Width || sp.Y+sh.Height() > screen.PlayHeight ||
			col >= runCells || row >= runCells {
			return nil, fmt.Errorf("spot %d at x %d, y %d: its shape goes outside the play area", i+1, sp.X, sp.Y)
		}
		cell := col + runCells*row
		if j, ok := cells[cell]; ok {
			return nil, fmt.Errorf("spots %d and %d are in the same square of JM's grid (%d by %d pixels from x %d, y %d): a square has one spot at most",
				j+1, i+1, runCellW, runCellH, runCellX, runCellY)
		}
		cells[cell] = i
		h.spots = append(h.spots, runSpot{x: sp.X, y: sp.Y, cell: cell})
	}
	if s.Count < 1 || s.Count > len(s.Spots) {
		return nil, fmt.Errorf(`"count" is %d: it should be 1-%d, the spots`, s.Count, len(s.Spots))
	}
	return h, nil
}

// sittingArt is the sitting bomb's shape as World.TouchesPlayer takes it. A
// clock is the pixel it's mostly in, JM's bombs being drawn a pixel and a
// half to a clock (0, 2, 3 and 5 of 6 pixels).
func sittingArt(sh *pixel.Shape) (art []string) {
	for _, row := range sh.Rows {
		line := ""
		for x := 0; x < len(row); x = (3*len(line) + 1) / 2 {
			if row[x] == 0 || row[x] == pixel.Clear {
				line += "."
			} else {
				line += "#"
			}
		}
		art = append(art, line)
	}
	return art
}

func floorDiv(a, b int) int {
	if a < 0 {
		return -((-a + b - 1) / b)
	}
	return a / b
}

func (h *runaways) Sprites() int { return maxRunners }

// Bombs: its bombs are the level's to take.
func (h *runaways) Bombs() int { return h.count }

// spotIn is the spot in the square of a random pick, or -1: JM's RANDOM
// AND $E0 the column, RANDOM AND $0E the row.
func (h *runaways) randomSpot(w World) int {
	col := int(w.Random() >> 5)
	row := int(w.Random()&0x0E) >> 1
	return h.spotIn(col + runCells*row)
}

func (h *runaways) spotIn(cell int) int {
	for i, s := range h.spots {
		if s.cell == cell {
			return i
		}
	}
	return -1
}

// Start is PlaceBombs.
func (h *runaways) Start(w World) {
	h.run, h.cooldown, h.wait, h.touched, h.took = [maxRunners]runner{}, 0, 0, false, -1
	for i := range h.spots {
		h.spots[i].occupied = false
	}
	for placed := 0; placed < h.count; {
		i := h.randomSpot(w)
		if i < 0 || h.spots[i].occupied {
			continue
		}
		h.spots[i].occupied = true
		w.DrawShape(h.shape, h.spots[i].x, h.spots[i].y)
		placed++
	}
}

// Tick is RunawayHandler, then RunHandler.
func (h *runaways) Tick(w World) {
	h.startOne(w)
	for i := range h.run {
		h.step(w, &h.run[i])
	}
}

func (h *runaways) running() int {
	n := 0
	for _, r := range h.run {
		if r.on {
			n++
		}
	}
	return n
}

func (h *runaways) startOne(w World) {
	if h.caught(w) >= 0 || h.touched || h.running() == maxRunners {
		return
	}
	if i := h.randomSpot(w); i >= 0 && h.spots[i].occupied {
		h.startRunning(w, i)
		return
	}
	// CheckScare: a bomb in the player's own square.
	px, py := w.Player()
	col, row := floorDiv(int(px)-1-runCellX, runCellW), floorDiv(playerY(py)+1-runCellY, runCellH)
	if col < 0 || col >= runCells || row < 0 || row >= runCells {
		return
	}
	if i := h.spotIn(col + runCells*row); i >= 0 && h.spots[i].occupied {
		w.PlaySound(runScare)
		h.startRunning(w, i)
	}
}

// playerY is the player's sprite Y as a line, negative above the top.
func playerY(y byte) int {
	if y >= 0xE0 {
		return int(y) - 256
	}
	return int(y)
}

// startRunning is StartRunaway: the bomb on spot i becomes a runner,
// in the first free slot, in a random direction.
func (h *runaways) startRunning(w World, i int) {
	s := &h.spots[i]
	r := &h.run[0]
	if r.on {
		r = &h.run[1]
	}
	s.occupied = false
	d := runDirs[w.Random()&3]
	*r = runner{on: true, x: s.x, y: s.y, dx: d[0], dy: d[1]}
	w.EraseShape(h.shape, s.x, s.y)
}

// step is RunHandler's, for one runner.
func (h *runaways) step(w World, r *runner) {
	if !r.on {
		return
	}
	r.x += r.dx
	switch {
	case r.x < runLeft:
		r.x += runAcross
	case r.x >= runLeft+runAcross:
		r.x -= runAcross
	}
	r.y += r.dy
	if r.y < runTop || r.y > runBottom {
		r.y, r.dy = runTop, runDY
	}
	for i := range h.spots {
		s := &h.spots[i]
		if !s.occupied && i != h.took && s.x == r.x && s.y == r.y {
			r.on = false
			s.occupied = true
			w.DrawShape(h.shape, s.x, s.y)
			return
		}
	}
}

// Frame is CatchRunaway, and CheckBombPickup, which in JM comes after the
// frame's Tick.
func (h *runaways) Frame(w World) {
	h.catch(w)
	h.took = -1
	i := h.onBomb(w)
	h.wait++
	if h.touched = i >= 0; !h.touched {
		h.wait = runWait
	} else if h.wait >= runWait {
		s := &h.spots[i]
		s.occupied = false
		h.took, h.wait = i, 0
		w.EraseShape(h.shape, s.x, s.y)
		w.DefuseBomb()
	}
}

func (h *runaways) catch(w World) {
	if h.cooldown > 0 {
		h.cooldown--
		return
	}
	if i := h.caught(w); i >= 0 {
		h.run[i].on = false
		h.cooldown = runCooldown
		w.DefuseBomb()
	}
}

// caught is the first runner touching the player, or -1.
func (h *runaways) caught(w World) int {
	px, py := w.Player()
	x0, y0 := int(px)+2, playerY(py)+1
	for i, r := range h.run {
		if !r.on {
			continue
		}
		for dy, line := range runArt {
			for dx := range line {
				x, y := r.x+dx, r.y+dy
				if line[dx] == '#' && x >= x0-runReach && x < x0+6+runReach && y >= y0 && y < y0+10 {
					return i
				}
			}
		}
	}
	return -1
}

// onBomb is the spot of the sitting bomb the player's body touches, or -1.
func (h *runaways) onBomb(w World) int {
	for i, s := range h.spots {
		if s.occupied && w.TouchesPlayer(h.art, s.x, s.y) {
			return i
		}
	}
	return -1
}

func (h *runaways) Draw(s []screen.Sprite) {
	for i, r := range h.run {
		s[i] = screen.Sprite{Y: hiddenY, Pattern: runPattern}
		if !r.on || r.x < -32 || r.x > 255 || r.y > screen.PlayHeight {
			continue
		}
		s[i] = screen.Sprite{X: byte(r.x), Y: byte(r.y - 1), Pattern: runPattern, Colour: h.runC}
		if r.x < 0 {
			s[i].X, s[i].Colour = byte(r.x+32), h.runC|screen.EarlyClock
		}
	}
}

// Touches: runners don't hurt.
func (h *runaways) Touches(x, y byte) bool { return false }
