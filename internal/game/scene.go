package game

import (
	"bytes"
	"reflect"
	"slices"

	"jumpman/internal/data"
	"jumpman/internal/font"
	"jumpman/internal/pixel"
	"jumpman/internal/scene"
	"jumpman/internal/screen"
	"jumpman/internal/soundset"
)

// runScene runs a cartridge's own screen (its title, its ending): its
// steps in order (package scene). The animations it starts are the
// ending's (CONGRATULATIONS), with the ending's state.
//
// A press (a fire button or a keypad digit, on either controller) ends
// a key step, and after a skip step any frame of the scene: the scene
// ends there, as Jumpman's SELECT ends its title and demo for the
// game-select menu. A button held as the scene starts isn't a press
// until it's let go.
func (g *Game) runScene(sc scene.Scene) {
	for held := g.pressing(); ; {
		a := sceneAnims{held: held}
		g.sceneRound(sc, &a)
		if !a.again {
			return
		}
		held = a.held
	}
}

// sceneRound runs a scene once.
func (g *Game) sceneRound(sc scene.Scene, a *sceneAnims) {
	defer func() { g.scene = nil }()
	defer func() { // * and # too leave the joystick to the controller
		if g.forced != nil {
			a.endDemo(g)
			a.endPlayer(g)
		}
	}()
	g.sceneSteps(sc, a)
	if a.started || a.paths != nil || a.demo != nil || a.player != nil {
		g.spriteListReset()
		g.updateSprites()
	}
	a.endPaths(g)
	a.endDemo(g)
	a.endPlayer(g)
}

// sceneSteps runs a scene's steps, until the last or a press ends it.
func (g *Game) sceneSteps(sc scene.Scene, a *sceneAnims) {
	arts := map[int]scene.Art{} // the pictures drawn, by first character, where they are
	for _, st := range sc {
		switch {
		case st.Screen != nil:
			g.sceneScreen(st.Screen, a)
		case st.Tiles != nil:
			for i, p := range st.Tiles.Patterns {
				b, _ := scene.PatternBytes(p) // checked as the file was read
				copy(g.Screen.Patterns[0][(st.Tiles.First+i)*8:], b)
			}
			if t := data.TitleTileBytes(); bytes.Equal(g.Screen.Patterns[0][0x80*8:][:len(t)], t) {
				g.page = &Page{Kind: TitlePage} // the original's lettering
			}
		case st.Text != nil:
			chars, _ := scene.Chars(st.Text.Chars)
			copy(g.names()[st.Text.Row*scene.Cols+st.Text.Col:], chars)
		case st.Draw != nil:
			d := make(data.Drawing, len(st.Draw))
			for i, s := range st.Draw {
				d[i] = data.Stroke(s)
			}
			g.drawCommands(d)
			if reflect.DeepEqual(d, data.EndingScene) {
				g.page = &Page{Kind: EndingPage}
			}
		case st.Sound != "":
			e, _ := soundset.Named(st.Sound)
			g.play(e)
		case st.Walk != nil:
			g.sceneWalk(st.Walk, a)
		case st.Birds != nil:
			s := a.start(g)
			for i, p := range st.Birds {
				s.birds[i] = data.YX{Y: byte(p.Y), X: byte(p.X)}
			}
			a.birds = true
		case st.Fires != nil:
			s := a.start(g)
			for i, p := range st.Fires {
				s.firePos[i] = data.YX{Y: byte(p.Y), X: byte(p.X)}
				g.SpriteAttrs[l2Fire+i].Colour = red
			}
			a.fires = true
		case st.Dance != nil:
			s := a.start(g)
			g.dance = nil
			for _, m := range st.Dance.Moves {
				g.dance = append(g.dance, data.DanceStep{First: danceMove(m.First), Ticks: byte(m.Ticks), Then: danceMove(m.Then)})
			}
			g.Jumpman.X, g.Jumpman.Y = byte(st.Dance.X), byte(st.Dance.Y)
			g.setDanceStep(-1) // the first tick moves on to step 0
			g.Jumpman.Contact = 0
			s.stepTicks = 1
			a.dance = true
		case st.Art != nil:
			g.sceneArt(st.Art)
			arts[st.Art.First] = *st.Art
		case st.Slide != nil:
			for range st.Slide.Lines {
				for range st.Slide.Frames {
					if !g.sceneFrame(a) {
						return
					}
				}
				for _, f := range st.Slide.Art {
					arts[f] = g.slideArt(arts[f])
				}
			}
		case st.Marquee != nil:
			g.sceneMarquee(st.Marquee, a)
		case st.Path != nil:
			a.startPath(g, st.Path)
			for st.Path.Wait && !a.pathsDone(st.Path) && g.sceneFrame(a) {
			}
		case st.Demo != nil:
			a.startDemo(g, st.Demo)
			for st.Demo.Wait && !a.demo.done() && g.sceneFrame(a) {
			}
		case st.Cycle != nil:
			a.startCycle(g, st.Cycle)
		case st.Colours != nil:
			groups := g.charColours()
			for _, b := range st.Colours {
				for grp := b.First / 8; grp < (b.First+b.Count)/8; grp++ {
					groups[grp] = byte(b.Colour<<4 | b.Background)
				}
			}
		case st.Shapes != nil, st.Fill != nil, st.Print != nil, st.Hues != nil, st.Letters != nil, st.Ticker != nil,
			st.Player != nil, st.Poses != nil, st.Jolt != nil, st.Lower != nil:
			g.scenePixelStep(st, a)
		case st.Wait > 0:
			for range st.Wait {
				if !g.sceneFrame(a) {
					return
				}
			}
		case st.Key != nil:
			for t := 0; st.Key.Ticks == 0 || t < st.Key.Ticks; t++ {
				if g.sceneFrame(a); a.pressed {
					return
				}
			}
		case st.Skip:
			a.skip = true
		case st.Tops != nil:
			g.sceneTops(st.Tops, a)
		case st.Again:
			a.again = true
		}
		if a.ended {
			return
		}
	}
}

// sceneFrame is a frame of a scene's: * and # answered, the animations
// moved on, the controllers read for a press. It's false when the press
// has ended the scene.
func (g *Game) sceneFrame(a *sceneAnims) bool {
	g.delay1()
	g.keypadCommands()
	a.frame(g)
	return g.scenePress(a)
}

// scenePress reads the controllers for a press: a button down that
// wasn't on the last read. After a skip step a press ends the scene:
// it's false then.
func (g *Game) scenePress(a *sceneAnims) bool {
	down := g.pressing()
	a.pressed = down && !a.held
	a.held = down
	a.ended = a.ended || a.pressed && a.skip
	return !a.ended
}

// pressing is whether a fire button or a keypad digit is down on
// either controller. (* and # are keypadCommands'; the joystick moves
// the player.)
func (g *Game) pressing() bool {
	for _, c := range g.Input {
		_, left := c.Decode(false)
		key, right := c.Decode(true)
		if left != 0 || right != 0 || key <= 9 {
			return true
		}
	}
	return false
}

// danceMove is the move called name.
func danceMove(name string) data.DanceMove {
	return data.DanceMove(slices.Index(scene.DanceMoves, name))
}

// sceneAnims are the animations a scene has started.
type sceneAnims struct {
	started             bool // the scene has the ending's sprites
	birds, fires, dance bool
	paths               []*scenePath // the paths started, in order
	sprites             [scene.PathSprites]*scene.PathSprite
	saved               *pathSaved // what the paths' sprites and patterns were before them
	demo                *sceneDemo // the demo, once started
	cycles              []*sceneCycle
	hues                []*sceneHues
	letters             scene.Letters // a pixels screen's
	touch               *pixel.Touch  // what a pixels screen's player touches
	player              *scenePlayer  // that player, once started
	jolt                scene.Jolt    // the jolt going on: its frames left
	skip                bool          // a press ends the scene (a skip step has run)
	held                bool          // a button was down at the last read
	pressed             bool          // the last read was a press
	ended               bool          // a press has ended the scene
	again               bool          // the scene starts again (an again step has run)
}

// scenePath is a path step going on: its ticks, and its sprites (nil
// once another path takes them over).
type scenePath struct {
	*scene.Path
	frames  int // frames to the next tick
	tick    int
	sprites []*scene.PathSprite
}

// pathSaved is what the paths change, as it was before the first.
type pathSaved struct {
	attrs    [scene.PathSprites]screen.Sprite
	patterns screen.Table
}

// startPath starts a path step: its patterns loaded, its sprites at the
// start of their paths, taken over from any other path. The first path
// keeps the sprites' attributes and the sprite patterns as they were,
// for the scene's end to put them back.
func (a *sceneAnims) startPath(g *Game, p *scene.Path) {
	if a.saved == nil {
		a.saved = &pathSaved{patterns: g.Screen.SpritePatterns}
		copy(a.saved.attrs[:], g.SpriteAttrs[scene.FirstPathSprite:])
	}
	for i, sp := range p.Patterns {
		copy(g.Screen.SpritePatterns[(p.First+4*i)*8:], sp.Bytes())
	}
	run := &scenePath{Path: p, frames: p.Frames}
	for i, path := range p.Sprites {
		n := p.Sprite - scene.FirstPathSprite + i
		for _, other := range a.paths {
			for j, s := range other.sprites {
				if s == a.sprites[n] {
					other.sprites[j] = nil
				}
			}
		}
		s := &scene.PathSprite{Path: path, Clocks: p.Clocks}
		run.sprites = append(run.sprites, s)
		a.sprites[n] = s
	}
	a.paths = append(a.paths, run)
}

// pathsDone is whether path p's sprites are at their paths' ends.
func (a *sceneAnims) pathsDone(p *scene.Path) bool {
	for _, run := range a.paths {
		if run.Path != p {
			continue
		}
		for _, s := range run.sprites {
			if s != nil && !s.Done() {
				return false
			}
		}
	}
	return true
}

// pathFrame is a frame of the paths: each on its tick steps its
// sprites, playing the sounds their entries have.
func (a *sceneAnims) pathFrame(g *Game) {
	for _, run := range a.paths {
		run.frames--
		if run.frames > 0 {
			continue
		}
		run.frames = run.Frames
		for _, s := range run.sprites {
			if s == nil {
				continue
			}
			if name := s.Tick(run.tick); name != "" {
				e, _ := soundset.Named(name) // checked as the file was read
				g.play(e)
			}
		}
		run.tick++
	}
}

// addPaths draws the paths' sprites, those that have been placed, and
// adds them to the display list.
func (a *sceneAnims) addPaths(g *Game) {
	for _, run := range a.paths {
		for i, s := range run.sprites {
			if s == nil || s.Next == 0 {
				continue
			}
			n := run.Sprite + i
			g.SpriteAttrs[n] = screen.Sprite{Y: s.Y, Pattern: byte(run.First + 4*s.Pattern), Colour: byte(s.Colour)}
			placeSprite(&g.SpriteAttrs[n], s.Left())
			g.addSprite(byte(n))
		}
	}
}

// endPaths: at the scene's end the paths' sprites and the sprite
// patterns are put back as they were.
func (a *sceneAnims) endPaths(g *Game) {
	if a.saved == nil {
		return
	}
	copy(g.SpriteAttrs[scene.FirstPathSprite:], a.saved.attrs[:])
	g.Screen.SpritePatterns = a.saved.patterns
}

// start: the first animation takes the ending's sprites, as
// CONGRATULATIONS does, and returns its state.
func (a *sceneAnims) start(g *Game) *endingState {
	s := g.ending()
	if !a.started {
		g.takeSprites(s)
		s.birdWait = 3
		a.started = true
	}
	return s
}

// frame is a frame of the animations, as in CONGRATULATIONS: every 3rd
// the birds fly and the fires step, then the dance ticks, then the
// sprites are drawn.
func (a *sceneAnims) frame(g *Game) {
	a.pathFrame(g)
	if a.demo != nil {
		a.demo.frame(g)
	}
	a.cycleFrame(g)
	a.huesFrame(g)
	a.playerFrame(g)
	if !a.started {
		if a.player == nil && (a.paths != nil || a.demo != nil) {
			g.spriteListReset()
			if a.demo != nil {
				g.addPlayer()
			}
			a.addPaths(g)
			g.updateSprites()
		}
		return
	}
	s := g.ending()
	s.birdWait--
	if s.birdWait == 0 {
		s.birdWait = 3
		if a.birds {
			g.endingFlyBirds()
		}
		if a.fires {
			g.animateFires(&s.fires)
		}
	}
	if a.dance {
		g.endingDanceTick()
	}
	g.spriteListReset()
	if a.birds {
		g.addSprites(l12Birds, l12Bird)
	}
	if a.fires {
		g.addSprites(2, l2Fire)
	}
	if a.dance || a.demo != nil {
		g.addPlayer()
	}
	a.addPaths(g)
	g.updateSprites()
}

// sceneScreen clears the screen and sets it up: in text mode as
// TITLE_SCREEN does (TEXT_SCREEN), with the game's sprites ready, as
// START has them for the title; in tiles mode as CONGRATULATIONS does; in
// pixels mode for pixels.
func (g *Game) sceneScreen(s *scene.Screen, a *sceneAnims) {
	if s.Mode == scene.ModePixels {
		g.scenePixels(s, a)
		return
	}
	g.scene = nil
	if s.Mode == scene.ModeTiles {
		g.sceneTiles()
		g.textNamesScreen(0) // in player 1's colours
		g.setBackdrop(byte(s.Backdrop))
		g.clearNames()
		g.displayOn()
		return
	}
	g.textScreen()
	g.setBackdrop(0xF0 | byte(s.Backdrop))
	g.loadSpritePatterns()
	g.initSprites()
}

// sceneTiles loads what a tiles screen shows, as LoadGameTiles does,
// for a title, which comes before play has loaded them: the font, the
// game's tiles and player 1's colours. After play (the ending) they're
// there already, and loading them again changes nothing.
func (g *Game) sceneTiles() {
	s := &g.Screen
	font.LoadASCII(&s.Patterns[0])
	putTiles3(&s.Patterns, data.TilePatterns())
	g.fill(s.TextColours[0][:], data.GetReadyColours[0])
}

// sceneWalk shows the player standing at the walk's start, then walks
// them its steps right (TITLE_WALK).
func (g *Game) sceneWalk(w *scene.Walk, a *sceneAnims) {
	g.Jumpman.X, g.Jumpman.Y = byte(w.X), byte(w.Y)
	g.setPlayerFrame(patternStanding)
	g.spriteListReset()
	g.addPlayer()
	g.updateSprites()
	for range w.Steps {
		g.titleStep()
		if !g.scenePress(a) {
			return
		}
	}
}

// sceneArt draws a picture on the screen's characters: each cell it
// takes a character of its own, from the art's first, and the colour
// groups of those characters its colour on the backdrop, or none (0,
// the backdrop) for a hidden one.
func (g *Game) sceneArt(a *scene.Art) {
	colour := byte(a.Colour) << 4
	if a.Hidden {
		colour = 0
	}
	cells := a.Cells()
	for i, c := range cells {
		ch := a.First + i
		copy(g.Screen.Patterns[0].Tile(ch), c.Pattern[:])
		g.names()[c.Row*scene.Cols+c.Col] = byte(ch)
	}
	groups := g.charColours()
	for grp := a.First / 8; grp <= (a.First+len(cells)-1)/8; grp++ {
		groups[grp] = colour
	}
}

// slideArt moves a picture down a line (a slide step's step, as
// ScrollBitmapStep): the cells it leaves are cleared to character 0,
// and it's drawn again, on its characters from the first, in the cells
// it takes a line lower. A colour group it takes now that it didn't
// gets the colours of its first group, hidden or shown.
func (g *Game) slideArt(a scene.Art) scene.Art {
	was := a.Cells()
	a = a.Down(1)
	now := a.Cells()
	for _, c := range was {
		g.names()[c.Row*scene.Cols+c.Col] = 0
	}
	for i, c := range now {
		ch := a.First + i
		copy(g.Screen.Patterns[0].Tile(ch), c.Pattern[:])
		g.names()[c.Row*scene.Cols+c.Col] = byte(ch)
	}
	groups := g.charColours()
	for grp := (a.First+len(was)-1)/8 + 1; grp <= (a.First+len(now)-1)/8; grp++ {
		groups[grp] = groups[a.First/8]
	}
	return a
}

// sceneMarquee scrolls a marquee's text through its row (TitleMarquee):
// the row's cells become its characters, in its colour, and their
// patterns are drawn again each pixel it moves, a pixel every so many
// frames, until its last character has come in.
func (g *Game) sceneMarquee(m *scene.Marquee, a *sceneAnims) {
	font := slices.Clone(g.Screen.Patterns[0][:]) // the text's characters, before the marquee's take their place
	row := g.names()[m.Row*scene.Cols:][:scene.MarqueeCells]
	for c := range row {
		row[c] = byte(m.First + c)
	}
	groups := g.charColours()
	for grp := m.First / 8; grp < (m.First+scene.MarqueeCells)/8; grp++ {
		groups[grp] = byte(m.Colour) << 4
	}
	cells := g.Screen.Patterns[0][m.First*8:][:scene.MarqueeCells*8]
	copy(cells, m.Patterns(font, 0))
	for n := 1; n <= m.Pixels(); n++ {
		for range m.Frames {
			if !g.sceneFrame(a) {
				return
			}
		}
		copy(cells, m.Patterns(font, n))
	}
}

// charColours are the text screen's colours on show, a byte for each
// group of 8 characters.
func (g *Game) charColours() []byte {
	if s := g.Screen.ColourSet; s >= 0 {
		return g.Screen.TextColours[s][:32]
	}
	return g.Screen.Colours[0][:32]
}
