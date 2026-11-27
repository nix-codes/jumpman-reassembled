package game

import (
	"fmt"

	"jumpman/internal/os7"
)

// Debug tools: not part of the original. With Game.Debug set (jumpman
// -debug), the selection menu ends with a level picker, and every game
// (from the menu, or restarted with *) starts at the level picked.

// debugRow is the menu row the level picker uses: free below the speeds
// of up to 4 players, above the help.
const debugRow = 15

// debugMenu: picks the starting level, 1-12: left and right change it,
// fire starts the game.
func (g *Game) debugMenu() {
	if g.DebugLevel == 0 {
		g.DebugLevel = 1
	}
	g.debugText(debugRow, "DEBUG: START AT LEVEL")
	g.debugText(debugRow+1, "<- -> TO CHANGE, FIRE TO PLAY")
	g.waitStickReleased()
	for {
		g.debugText(debugRow, fmt.Sprintf("DEBUG: START AT LEVEL %2d", g.DebugLevel))
		g.delay6()
		g.keypadCommands() // * and # still restart
		stick, fire := g.bios.Decoder(0, false)
		switch {
		case fire != 0:
			g.keyClick()
			return
		case stick&os7.StickLeft != 0:
			g.DebugLevel = (g.DebugLevel+10)%12 + 1
			g.keyClick()
		case stick&os7.StickRight != 0:
			g.DebugLevel = g.DebugLevel%12 + 1
			g.keyClick()
		}
	}
}

// waitStickReleased waits for the stick and fire to be let go, so fire
// held from before doesn't start the game at once.
func (g *Game) waitStickReleased() {
	for {
		stick, fire := g.bios.Decoder(0, false)
		if stick&0x0F == 0 && fire == 0 {
			return
		}
		g.delay6()
	}
}

// debugText writes s at column 2 of row.
func (g *Game) debugText(row int, s string) {
	g.bios.PutVRAM(os7.NameTable, row*32+2, len(s), []byte(s))
}
