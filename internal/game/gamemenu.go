package game

import (
	"jumpman/internal/cartridge"
	"jumpman/internal/font"
	"jumpman/internal/input"
	"jumpman/internal/pixel"
	"jumpman/internal/screen"
	"jumpman/internal/soundset"
)

// A cartridge's own selection menu (cartridge.Menu), the Atari 800
// Jumpman's: none of this is in the original.

// Its colours, the chip's nearest to MenuColors and the players screen's:
// this chip has no orange, $28, light red here.
const (
	menuBackdrop    = 1  // black
	menuHeading     = 10 // $1A
	menuName        = 5  // $78
	menuButton      = 9  // $28
	menuPlay        = 12 // $C6
	menuPlayers     = 7  // $AA
	menuFirstLine   = 48 // the first game's line; the heading's is 16
	menuPromptLine  = 144
	menuPlayersLine = 80
	menuSpeed       = 4 // every player's at the start
)

// cycleHues is JM's CycleColor (CycleColors), the hue it steps to every
// cycleFrames frames, with the two next to it (+$10, +$20).
var cycleHues = [8][3]byte{{13, 5, 4}, {4, 4, 12}, {15, 11, 11}, {13, 5, 4}, {10, 10, 9}, {14, 10, 9}, {12, 14, 10}, {7, 7, 3}}

const cycleFrames = 8

// pixelScreen shows a screen of pixels, black, without text or sprites.
func (g *Game) pixelScreen() *screen.Bitmap {
	g.clearNames()
	g.spriteListReset()
	g.updateSprites()
	g.Screen.Reset()
	g.Screen.Mode = screen.Play
	g.page = nil
	g.setBackdrop(menuBackdrop)
	g.clearNames()
	pix := new(screen.Bitmap)
	g.Screen.Pixels = pix
	g.displayOn()
	return pix
}

// tallText draws s in the font at twice its height, as JM's menus' (ANTIC's
// mode 7) letters are, its top left at x, y.
func tallText(pix *screen.Bitmap, x, y int, s string, colour byte) {
	for i, ch := range []byte(s) {
		for line, bits := range font.Font[ch&0x7F] {
			for bit := range 8 {
				if bits&(0x80>>bit) != 0 {
					pix[y+2*line][x+8*i+bit], pix[y+2*line+1][x+8*i+bit] = colour, colour
				}
			}
		}
	}
}

// centred is where text n characters long starts to be in the middle.
func centred(n int) int { return (screen.Width - 8*n) / 2 }

// gameMenu asks for the game, then the number of players. On the Atari
// OPTION goes to the next game and START plays it: here up and down do, and
// a fire button; or the game's number does both.
func (g *Game) gameMenu() {
	m := g.Cartridge.Menu
	g.clearScreen()
	pix := g.pixelScreen()
	page := &Page{Kind: GameMenuPage, Games: m, Picked: -1}
	g.page = page
	g.play(soundset.MenuOpen)
	picked := -1 // as there, none until one is asked for
	stick, fire := byte(0xFF), byte(0xFF)
	waitUp := true // the key that came here is still down
	for tick := 0; ; tick++ {
		page.Picked, page.Hue = picked, cycleHues[tick/cycleFrames%len(cycleHues)][0]
		drawGameMenu(pix, m, picked, page.Hue)
		g.waitFrames(1)
		g.idleTick()
		g.Rand.Next()
		key := g.readKeypad()
		if key >= numKeys {
			waitUp = false
		} else if n := int(key); !waitUp && n >= 1 && n <= len(m.Games) {
			picked = n - 1
			break
		}
		s, f := g.Input[0].Decode(false)
		if s != stick && s&(input.StickUp|input.StickDown) != 0 {
			switch {
			case picked < 0:
				picked = 0
			case s&input.StickDown != 0:
				picked = (picked + 1) % len(m.Games)
			default:
				picked = (picked + len(m.Games) - 1) % len(m.Games)
			}
			g.idleReset()
			g.play(soundset.MenuNext)
		}
		if f != 0 && fire == 0 && picked >= 0 {
			break
		}
		stick, fire = s, f
	}
	g.picked = &m.Games[picked]
	g.still = stillStart
	g.idleReset()

	const question = "NUMBER OF PLAYERS?"
	tallText(g.pixelScreen(), centred(len(question)), menuPlayersLine, question, menuPlayers)
	g.page = &Page{Kind: PlayersPage}
	var players byte
	for players == 0 || players >= 5 {
		players = g.waitNewKey()
	}
	g.keyHeld = players // not a speed
	g.Players.Count, g.Players.Current = players, 0
	g.Players.setAll(func(p *Player) { p.Speed = menuSpeed })
	g.idleReset()
}

// drawGameMenu draws the menu, the game picked in colour hue.
func drawGameMenu(pix *screen.Bitmap, m *cartridge.Menu, picked int, hue byte) {
	*pix = screen.Bitmap{}
	x := centred(len(m.Title))
	tallText(pix, x, 16, m.Title, menuHeading)
	for i, right := 0, x+8*len(m.Title)+8; i < 2; i++ { // two men running each side
		drawFigure(pix, x-16-12*i, 18, 12, menuHeading)
		drawFigure(pix, right+12*i, 18, 8, menuHeading)
	}
	for i, mg := range m.Games {
		c := byte(menuName)
		if i == picked {
			c = hue
		}
		tallText(pix, centred(len(mg.Name)), menuFirstLine+16*i, mg.Name, c)
	}
	prompt := []struct {
		s string
		c byte
	}{{"PUSH ", menuHeading}, {"UP", menuButton}, {" OR ", menuHeading}, {"DOWN", menuButton}}
	if picked >= 0 {
		prompt[0].c = menuPlay
		prompt[1].s, prompt[2].s, prompt[2].c, prompt[3].s = "FIRE", " TO PLAY", menuPlay, ""
	}
	n := 0
	for _, p := range prompt {
		n += len(p.s)
	}
	x = centred(n)
	for _, p := range prompt {
		tallText(pix, x, menuPromptLine, p.s, p.c)
		x += 8 * len(p.s)
	}
}

// drawFigure draws JM's player's picture n, its top left at x, y.
func drawFigure(pix *screen.Bitmap, x, y, n int, colour byte) {
	for dy, line := range pixel.AtariFigure[n-1] {
		for dx := range line {
			if line[dx] == '#' {
				pix[y+dy][x+dx] = colour
			}
		}
	}
}

// gameWith is the first of the menu's games that has level in its range,
// or nil: the game a jump to it from the menus (GoToLevel) plays.
func (g *Game) gameWith(level byte) *cartridge.MenuGame {
	if g.Cartridge.Menu == nil {
		return nil
	}
	for i := range g.Cartridge.Menu.Games {
		if mg := &g.Cartridge.Menu.Games[i]; !mg.Random && int(level) >= mg.First && int(level) <= mg.Last {
			return mg
		}
	}
	return nil
}

// speedKey is a key read in a game picked from a cartridge's own menu, in
// play or between lives and levels: 1 to 8, pressed anew, is the player's
// speed, at once. (In JM it's from their next life on: KeyboardIRQ, EntryDone.
// The user chose this, 2026-12-28.)
func (g *Game) speedKey(key byte) {
	pressed := key != g.keyHeld
	g.keyHeld = key
	if g.picked == nil || !pressed || key < 1 || key > 8 {
		return
	}
	g.Players.Cur().Speed = key
	g.Clock.SpeedCountdown = min(g.Clock.SpeedCountdown, key)
	if g.panelShown {
		g.drawSpeed()
	}
}

// randomVariant is the lives that give the level's variants, if it has any,
// each the same chance: a random game picks among them, whatever the lives.
func (g *Game) randomVariant() byte {
	v := g.Cartridge.Levels[g.Level-1].Variants
	if len(v) == 0 {
		return g.endLives
	}
	n := len(v)
	for n >= len(v) {
		n = int(g.random7() & lowBits(byte(len(v))))
	}
	if v[n].UpTo == 0 {
		return 0xFF
	}
	return byte(v[n].UpTo)
}
