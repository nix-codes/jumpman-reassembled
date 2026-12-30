package game

import "jumpman/internal/input"

// numKeys: keypad keys are 0-11 (10 is *, 11 is #); anything higher
// means none (NUM_KEYS).
const numKeys = 12

// KEYPAD_COMMANDS: reads the keypad: * plays again, # goes to the
// selection menu. Otherwise it returns the key (0 means pause).
func (g *Game) keypadCommands() byte {
	key := g.starHash(g.readKeypad())
	g.speedKey(key)
	return key
}

// STAR_HASH: * (KEY_STAR) restarts at PLAY_AGAIN, # (KEY_HASH) at
// SELECTION_MENU (in a level play, both at its start); other keys are
// returned.
func (g *Game) starHash(key byte) byte {
	switch key {
	case input.KeyStar:
		g.still = stillStart
		g.jump(g.star)
	case input.KeyHash:
		g.still = stillMenu
		g.jump(g.hash)
	}
	return key
}

// InGame reports whether a game is on, which leaving it would lose: from its
// first level until it's over for every player, their high scores included. In a
// play of a single level (LevelPlay without Game) it's false.
func (g *Game) InGame() bool { return g.inGame }

// PlayAgain does what * does, wherever the game is, also where it doesn't read
// the keypad. Call it between frames.
func (r *Runner) PlayAgain() {
	r.Game.still = stillStart
	r.jumpTo = r.Game.star
}

// SelectionMenu does what # does, as PlayAgain does *.
func (r *Runner) SelectionMenu() {
	r.Game.still = stillMenu
	r.jumpTo = r.Game.hash
}

// READ_KEYPAD: the key pressed on controller 1's keypad, or controller
// 2's if 1 has none.
func (g *Game) readKeypad() byte {
	if key, _ := g.Input[0].Decode(true); key < numKeys {
		return key
	}
	key, _ := g.Input[1].Decode(true)
	return key
}
