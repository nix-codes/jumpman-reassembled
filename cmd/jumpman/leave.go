package main

import (
	"github.com/hajimehoshi/ebiten/v2"

	"jumpman/internal/input"
	"jumpman/internal/modern"
)

// ending is what a key that ends the game goes to.
type ending int

const (
	toCartridges ending = iota // Escape: the cartridge menu
	toMenu                     // #: the selection menu
	toStart                    // *: the game's start
)

// endKeys are the keys that end the game: the keypad's * and # (keypadKeys),
// and Escape.
var endKeys = func() map[ebiten.Key]ending {
	keys := map[ebiten.Key]ending{ebiten.KeyEscape: toCartridges}
	for key, n := range keypadKeys {
		switch n {
		case input.KeyStar:
			keys[key] = toStart
		case input.KeyHash:
			keys[key] = toMenu
		}
	}
	return keys
}()

// leaveBox asks whether to end the game, when one of endKeys is pressed while
// one is on: they're easily pressed by accident, and the game would be lost.
// The game waits while it's open. The original doesn't ask.
type leaveBox struct {
	open bool
	to   ending
	yes  bool // the item picked: ending the game, not KEEP PLAYING
}

// leaveKeys are the keys the box answers. Z and X, which jump, aren't among
// them: pressed in play as the box opens, they mustn't choose.
var leaveKeys = map[ebiten.Key]menuKey{
	ebiten.KeyArrowUp: keyUp, ebiten.KeyArrowDown: keyDown,
	ebiten.KeyEnter: keyOK, ebiten.KeyNumpadEnter: keyOK,
	ebiten.KeyEscape: keyClose,
}

// box is the box as it shows.
func (l *leaveBox) box() *modern.Box {
	b := &modern.Box{Title: "LEAVE THE GAME?", Help: []string{"THIS GAME WILL BE LOST"}}
	leave := ""
	switch l.to {
	case toCartridges:
		leave = "CHOOSE A GAME"
	case toMenu:
		leave = "SELECTION MENU"
	case toStart:
		b.Title, leave = "START AGAIN?", "START AGAIN"
	}
	b.Items = []string{"KEEP PLAYING", leave}
	if l.yes {
		b.Picked = 1
	}
	return b
}

// pressEnd answers one of endKeys, and reports whether it did: while a game is
// on it opens the box. Without one Escape goes to the cartridge menu at once, and
// * and # are left to the game.
func (m *machine) pressEnd(to ending) bool {
	switch {
	case m.game.Game.InGame():
		m.leave = leaveBox{open: true, to: to}
		m.muted.Store(true)
	case to == toCartridges:
		m.stop()
	default:
		return false
	}
	return true
}

// answerLeave answers a key while the box is open.
func (m *machine) answerLeave(k menuKey) {
	l := &m.leave
	switch k {
	case keyUp, keyDown:
		l.yes = !l.yes
		return
	case keyClose:
		l.yes = false
	}
	if !l.open { // closed by another key on the same frame
		return
	}
	l.open = false
	if l.yes && l.to == toCartridges {
		m.stop()
		return
	}
	m.muted.Store(false)
	if l.yes && l.to == toMenu {
		m.game.SelectionMenu()
	} else if l.yes {
		m.game.PlayAgain()
	}
}

// withoutEnd is c without * and # while a game is on: the box asks for them.
func (m *machine) withoutEnd(c input.Controller) input.Controller {
	if m.game.Game.InGame() {
		c.Keys[input.KeyStar], c.Keys[input.KeyHash] = false, false
	}
	return c
}
