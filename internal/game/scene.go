package game

import (
	"jumpman/internal/scene"
	"jumpman/internal/soundset"
)

// runScene runs a cartridge's own screen (its title, its ending): its
// steps in order (package scene).
func (g *Game) runScene(s scene.Scene) {
	for _, st := range s {
		switch {
		case st.Screen != nil:
			g.sceneScreen(st.Screen)
		case st.Tiles != nil:
			for i, p := range st.Tiles.Patterns {
				b, _ := scene.PatternBytes(p) // checked as the file was read
				copy(g.Screen.Patterns[0][(st.Tiles.First+i)*8:], b)
			}
		case st.Text != nil:
			chars, _ := scene.Chars(st.Text.Chars)
			copy(g.names()[st.Text.Row*scene.Cols+st.Text.Col:], chars)
		case st.Sound != "":
			e, _ := soundset.Named(st.Sound)
			g.play(e)
		case st.Walk != nil:
			g.sceneWalk(st.Walk)
		case st.Wait > 0:
			g.waitFrames(uint16(st.Wait))
		}
	}
}

// sceneScreen clears the screen and sets it up: in text mode as
// TITLE_SCREEN does (TEXT_SCREEN), with the game's sprites ready, as
// START has them for the title.
func (g *Game) sceneScreen(s *scene.Screen) {
	g.textScreen()
	g.setBackdrop(0xF0 | byte(s.Backdrop))
	g.loadSpritePatterns()
	g.initSprites()
}

// sceneWalk shows the player standing at the walk's start, then walks
// them its steps right (TITLE_WALK).
func (g *Game) sceneWalk(w *scene.Walk) {
	g.Jumpman.X, g.Jumpman.Y = byte(w.X), byte(w.Y)
	g.setPlayerFrame(patternStanding)
	g.spriteListReset()
	g.addPlayer()
	g.updateSprites()
	g.titleWalk(w.Steps)
}
