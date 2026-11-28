package game

import (
	"jumpman/internal/data"
	"jumpman/internal/os7"
)

const soundKeyClick = 25

// MENU: the selection menu: asks NUMBER OF PLAYERS (1-4), then each
// player's speed (1-8), echoing each key with a click. Other keys are
// ignored.
func (g *Game) menu() {
	g.textScreen()
	g.bios.FillVRAM(g.nameTable()+17*32, 32, '_')
	g.printTexts(data.MenuHelp)
	g.printTexts(data.KeysHelp) // MENU_HELP runs on into KEYS_HELP
	g.TextPos = 3*32 + 4
	g.putText(data.PlayersText)

	var players byte
	for players == 0 || players >= 5 {
		players = g.waitNewKey()
	}
	g.Players.Count = players
	g.putDigit(g.TextPos, players)
	g.moveTextPos(0x48)
	g.idleReset()
	g.keyClick()

	g.Players.Current = 0
	for range players {
		g.putText(data.SpeedText)
		g.putDigit(g.TextPos-15, g.Players.Current+1) // after "PLAYER #"
		var speed byte
		for speed == 0 || speed >= 9 {
			speed = g.waitNewKey()
		}
		g.Players.Cur().Speed = speed
		g.putDigit(g.TextPos, speed)
		g.moveTextPos(0x29)
		g.idleReset()
		g.keyClick()
		g.Players.Current++
	}
	if g.Debug {
		g.debugMenu()
	}
}

// KEY_CLICK: the menu's click, then 15 frames.
func (g *Game) keyClick() {
	g.bios.PlayIt(soundKeyClick)
	g.delayFrames(15)
}

// PUT_TEXT: writes text to the name table at TextPos, and moves TextPos
// past it.
func (g *Game) putText(text string) {
	g.bios.PutVRAM(os7.NameTable, g.TextPos, len(text), []byte(text))
	g.TextPos += len(text)
}

// MOVE_TEXT_POS: TextPos += n.
func (g *Game) moveTextPos(n int) { g.TextPos += n }

// WAIT_NEW_KEY: waits for the keypad to be let go, then for a key.
func (g *Game) waitNewKey() byte {
	for {
		g.delay6()
		if g.readKeypadRand() >= numKeys {
			break
		}
	}
	return g.waitKey()
}

// WAIT_KEY: waits for a keypad key, checking every 6 frames. * and #
// restart the game (StarHash); any other key is returned.
func (g *Game) waitKey() byte {
	for {
		g.delay6()
		if key := g.readKeypadRand(); key < numKeys {
			return g.starHash(key)
		}
	}
}

// READ_KEYPAD_RAND: counts an idle tick and steps the random numbers,
// then reads the keypad.
func (g *Game) readKeypadRand() byte {
	g.idleTick()
	g.bios.RandGen()
	return g.readKeypad()
}
