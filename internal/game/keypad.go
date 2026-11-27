package game

import "jumpman/internal/os7"

// numKeys: keypad keys are 0-11 (10 is *, 11 is #); anything higher
// means none (NUM_KEYS).
const numKeys = 12

// KEYPAD_COMMANDS: reads the keypad: * plays again, # goes to the
// selection menu. Otherwise it returns the key (0 means pause).
func (g *Game) keypadCommands() byte {
	return g.starHash(g.readKeypad())
}

// STAR_HASH: * (KEY_STAR) restarts at PLAY_AGAIN, # (KEY_HASH) at
// SELECTION_MENU; other keys are returned.
func (g *Game) starHash(key byte) byte {
	switch key {
	case os7.KeyStar:
		g.jump(g.playAgain)
	case os7.KeyHash:
		g.jump(g.selectionMenu)
	}
	return key
}

// READ_KEYPAD: the key pressed on controller 1's keypad, or controller
// 2's if 1 has none.
func (g *Game) readKeypad() byte {
	if key, _ := g.bios.Decoder(0, true); key < numKeys {
		return key
	}
	key, _ := g.bios.Decoder(1, true)
	return key
}
