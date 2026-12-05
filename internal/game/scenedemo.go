package game

import (
	"slices"

	"jumpman/internal/data"
	"jumpman/internal/scene"
)

// forcedStick is a joystick held by a scene's demo: its direction bits
// and fire button, as the controller decodes them.
type forcedStick struct{ stick, fire byte }

// fireButton is the fire button as Decode returns it.
const fireButton = 0x40

// sceneDemo is a scene's demo going on (scene.Demo): the player moved
// by the game's own movement, on a playfield read from the screen, the
// joystick held as the demo's input says.
type sceneDemo struct {
	*scene.Demo           // the input going on: the last demo step's
	field       tileField // what the player touches: the screen's play area
	entry       int       // the entry of the input being held
	ticks       int       // ticks it has been held
	countdown   int       // frames to the next tick
	frames      int       // frames of the demo, for the falls' every other frame
	over        bool      // a fall has reached the bottom
	stick       forcedStick
	was         playfield // the game's playfield before the demo
}

// startDemo starts a demo step: the first takes the player, with the
// game's sprite patterns (paths' patterns kept), and holds the
// joystick; each takes over the input, and with From places the player.
func (a *sceneAnims) startDemo(g *Game, d *scene.Demo) {
	if a.demo == nil {
		a.demo = &sceneDemo{was: g.field}
		g.loadSpritePatterns()
		for _, run := range a.paths {
			for i, sp := range run.Patterns {
				copy(g.Screen.SpritePatterns[(run.First+4*i)*8:], sp.Bytes())
			}
		}
		for _, n := range []int{playerSprite1, playerSprite2} {
			g.SpriteAttrs[n].Colour = data.InitialSprites[n-1].Colour
		}
		g.forced = &a.demo.stick
		g.VDPStatus = 0 // no sprite collisions: nothing but a level's ladders asks
	}
	dm := a.demo
	dm.Demo = d
	dm.entry, dm.ticks, dm.countdown = 0, 0, d.Speed
	dm.field = tileField{g: g, level: &data.Level{LadderColumns: columns(d.Ladders), WavyColumns: columns(d.Wavy)}}
	g.field = &dm.field
	if p := d.From; p != nil {
		j := &g.Jumpman
		j.X, j.Y = byte(p.X), byte(p.Y)
		j.Jump.Dir = 0
		j.Fall.Falling, j.Fall.BounceDir, j.Fall.SteppedOffEdge = false, 0, false
		j.Contact = 0
		g.setPlayerFrame(patternStanding)
		dm.over = false
	}
	dm.hold()
}

func columns(xs []int) []byte {
	b := make([]byte, len(xs))
	for i, x := range xs {
		b[i] = byte(x)
	}
	return b
}

// hold holds the joystick as the entry says, or lets it go after the
// last.
func (dm *sceneDemo) hold() {
	dm.stick = forcedStick{}
	if dm.over || dm.entry >= len(dm.Input) {
		return
	}
	e := dm.Input[dm.entry]
	dm.stick.stick = scene.Sticks[e.Stick]
	if e.Fire {
		dm.stick.fire = fireButton
	}
}

// next goes on to the next entry.
func (dm *sceneDemo) next() {
	dm.entry++
	dm.ticks = 0
	dm.hold()
}

// done is whether the demo's input has ended.
func (dm *sceneDemo) done() bool { return dm.over || dm.entry >= len(dm.Input) }

// frame is a frame of the demo, as a frame of play (PLAY_LEVEL's main
// loop) moves the player: what they touch, a fall's step every other
// frame, and on the tick the jump or the joystick. A fall reaching the
// bottom ends the input. Then an entry that waits for a position ends
// if the player is there.
func (dm *sceneDemo) frame(g *Game) {
	if dm.over {
		return
	}
	copy(dm.field.Map[:playRows*32], g.names()[:playRows*32])
	dm.frames++
	if dm.frames&1 == 0 {
		g.Clock.OddFrame = true
	}
	dm.field.look(false)
	if g.fallStep() {
		dm.over = true
		dm.hold()
		return
	}
	dm.countdown--
	if dm.countdown == 0 {
		dm.countdown = dm.Speed
		g.spriteLadders()
		if !dm.done() {
			dm.ticks++
			if t := dm.Input[dm.entry].Ticks; t > 0 && dm.ticks >= t {
				dm.next()
			}
		}
	}
	for !dm.done() {
		u := dm.Input[dm.entry].Until
		if u == nil || !u.At(g.Jumpman.X, g.Jumpman.Y) {
			break
		}
		dm.next()
	}
}

// endDemo: at the scene's end the joystick is the controller's again,
// and the playfield the game's.
func (a *sceneAnims) endDemo(g *Game) {
	if a.demo == nil {
		return
	}
	g.forced = nil
	g.field = a.demo.was
}

// sceneCycle is a cycle step going on: the colour shown, and frames to
// the next.
type sceneCycle struct {
	*scene.Cycle
	colour int // index in Colours
	frames int
}

// startCycle starts a cycle step, taking over the groups of any cycle
// before it, its first colour at once.
func (a *sceneAnims) startCycle(g *Game, c *scene.Cycle) {
	a.cycles = slices.DeleteFunc(a.cycles, func(o *sceneCycle) bool { return c.Overlaps(*o.Cycle) })
	run := &sceneCycle{Cycle: c, frames: c.Frames}
	a.cycles = append(a.cycles, run)
	run.show(g)
}

// show sets the cycle's groups to its colour.
func (c *sceneCycle) show(g *Game) {
	groups := g.charColours()
	for grp := c.First / 8; grp < (c.First+c.Count)/8; grp++ {
		groups[grp] = byte(c.Colours[c.colour]<<4 | c.Background)
	}
}

// cycleFrame is a frame of the cycles: each on its frame steps its
// colour.
func (a *sceneAnims) cycleFrame(g *Game) {
	for _, c := range a.cycles {
		c.frames--
		if c.frames > 0 {
			continue
		}
		c.frames = c.Frames
		c.colour = (c.colour + 1) % len(c.Colours)
		c.show(g)
	}
}
