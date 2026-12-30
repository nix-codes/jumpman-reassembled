package game

import "jumpman/internal/cartridge"

// PageKind is which of the game's own screens shows, of those that aren't a
// level: the original's text screens and its ending, and a cartridge's menu.
type PageKind int

const (
	TitlePage PageKind = iota + 1
	MenuPage           // NUMBER OF PLAYERS, SPEED
	GetReadyPage
	TotalScorePage
	HighScoresPage
	EndingPage
	GameMenuPage // a cartridge's own menu
	PlayersPage  // and its NUMBER OF PLAYERS
)

// Page is one of those screens, for what shows the game. The text on the
// original's is the screen's.
type Page struct {
	Kind PageKind
	// Over is set on the high scores once the game is over for everyone, and it
	// waits for * or #.
	Over bool
	// Games is the cartridge's menu, on its page, Picked the game picked, or
	// -1, and Hue the colour it has now.
	Games  *cartridge.Menu
	Picked int
	Hue    byte
}

// Page is the screen that shows, if it's one of those, else nil: another
// each time one comes.
func (g *Game) Page() *Page { return g.page }
