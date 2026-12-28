package game

import "jumpman/internal/screen"

// The title coming back when nobody plays (Cartridge.IdleTitle), as the Atari 800
// Jumpman's does (ConsoleKeysVBI $4110): none of this is in the original.

// The Atari counts by 256 frames (ATRACT), and Jumpman starts again at 32 of
// them. Only the joystick sets the count to 0 (ResetAttractOnInput), not the
// button, and the menu coming by itself after a game. A console key sets it to its
// own number: SELECT, which opens the menu, to 5, and START, which starts a game, to 6.
const (
	stillFrames = 32 * 256
	stillMenu   = 5 * 256
	stillStart  = 6 * 256
)

// stillFrame counts a frame of nobody moving the joystick, and after enough of
// them goes to the title.
func (g *Game) stillFrame() {
	if !g.Cartridge.IdleTitle || g.stillOff || g.levelPlay != nil {
		return
	}
	g.still++
	for _, c := range g.Input {
		if stick, _ := c.Decode(false); stick != 0 {
			g.still = 0
		}
	}
	if g.still >= stillFrames {
		g.jump(g.titleAgain)
	}
}

// withoutStill does what without counting: the title and a pause.
func (g *Game) withoutStill(what func()) {
	g.stillOff = true
	defer func() { g.stillOff = false }() // * and # leave from there too
	what()
}

// titleAgain is the title, then the menu, from wherever the game was.
func (g *Game) titleAgain() {
	g.soundReset()
	g.MuxSprites = false // as at the start, the sprites too
	g.spriteOwners, g.SpriteAttrs = nil, [32]screen.Sprite{}
	g.onSecond = false
	g.picked, g.Level = nil, 0 // no game is on
	g.ownTitle()
}

// ownTitle runs the cartridge's own title, then the menu.
func (g *Game) ownTitle() {
	g.withoutStill(func() { g.runScene(g.Cartridge.TitleScreen) })
	g.still = stillMenu
	g.selectionMenu()
}
