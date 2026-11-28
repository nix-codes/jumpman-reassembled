package game

import (
	"fmt"
	"jumpman/internal/input"
)

// Debug tools: not part of the original. With Game.Debug set (jumpman
// -debug), the selection menu ends with a level picker, and every game
// (from the menu, or restarted with *) starts at the level picked.

// debugRow is the menu row the level picker uses: free below the speeds
// of up to 4 players, above the help.
const debugRow = 15

// debugMenu: picks the starting level, from the cartridge's: left and
// right change it, fire starts the game.
func (g *Game) debugMenu() {
	n := g.lastLevel()
	if g.DebugLevel == 0 || g.DebugLevel > n {
		g.DebugLevel = 1
	}
	g.debugText(debugRow, "DEBUG: START AT LEVEL")
	g.debugText(debugRow+1, "<- -> TO CHANGE, FIRE TO PLAY")
	g.waitStickReleased()
	for {
		g.debugText(debugRow, fmt.Sprintf("DEBUG: START AT LEVEL %2d", g.DebugLevel))
		g.delay6()
		g.keypadCommands() // * and # still restart
		stick, fire := g.Input[0].Decode(false)
		switch {
		case fire != 0:
			g.keyClick()
			return
		case stick&input.StickLeft != 0:
			g.DebugLevel = (g.DebugLevel+n-2)%n + 1
			g.keyClick()
		case stick&input.StickRight != 0:
			g.DebugLevel = g.DebugLevel%n + 1
			g.keyClick()
		}
	}
}

// waitStickReleased waits for the stick and fire to be let go, so fire
// held from before doesn't start the game at once.
func (g *Game) waitStickReleased() {
	for {
		stick, fire := g.Input[0].Decode(false)
		if stick&0x0F == 0 && fire == 0 {
			return
		}
		g.delay6()
	}
}

// debugText writes s at column 2 of row.
func (g *Game) debugText(row int, s string) {
	copy(g.names()[row*32+2:], s)
}
