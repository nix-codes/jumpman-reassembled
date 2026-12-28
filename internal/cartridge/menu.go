package cartridge

import (
	"fmt"

	"jumpman/internal/screen"
)

// Menu is a cartridge's own selection menu, the Atari 800 Jumpman's (TitleMenu,
// PlayersScreen): the games it offers, each a range of the levels, then the
// number of players. It doesn't ask for speeds: each player starts at 4, and
// the keys 1-8 change it in play, at once.
type Menu struct {
	Title string     `json:"title"`
	Games []MenuGame `json:"games"`
}

// MenuGame is a game of a menu's: levels First to Last, then the winning
// screen, for each player with lives left, and the game is over.
type MenuGame struct {
	Name  string `json:"name"`
	First int    `json:"first"`
	Last  int    `json:"last,omitempty"`
	// Random, instead of Last, is a game that goes on from First at
	// random levels, without end.
	Random bool `json:"random,omitempty"`
	Win    *Win `json:"win,omitempty"`
	// Letter marks the game in the high scores (HighScores): if it was
	// won, or random, which can't be.
	Letter string `json:"letter,omitempty"`
}

// Win is a game's winning screen, Jumpman's (VariantComplete, EndScreen):
// each life left is worth LifeBonus points; then the final score, and
// fireworks behind the towers for as long as the ending's tune lasts.
type Win struct {
	LifeBonus int     `json:"life_bonus"`
	Towers    []Tower `json:"towers"`
}

// Tower is TowerWidth pixels wide from X, and stands on the play area's
// bottom, Floors high, each FloorHeight lines. A Lit one's windows flash.
type Tower struct {
	X      int  `json:"x"`
	Floors int  `json:"floors"`
	Lit    bool `json:"lit,omitempty"`
}

// A tower's measures, in pixels.
const (
	TowerWidth  = 24
	FloorHeight = 12
)

const (
	maxGames     = 5  // what fits the screen, and Jumpman's
	maxGameName  = 20 // characters, as its lines
	maxLifeBonus = 999
)

// check says what's wrong with a menu for a cartridge of levels levels.
func (m *Menu) check(levels int) error {
	if err := checkText("title", m.Title, maxGameName); err != nil {
		return err
	}
	if len(m.Games) == 0 || len(m.Games) > maxGames {
		return fmt.Errorf("a menu has 1-%d games, this one %d", maxGames, len(m.Games))
	}
	for i, g := range m.Games {
		if err := g.check(levels); err != nil {
			return fmt.Errorf("game %d (%s): %w", i+1, g.Name, err)
		}
	}
	return nil
}

func (g *MenuGame) check(levels int) error {
	if err := checkText("name", g.Name, maxGameName); err != nil {
		return err
	}
	if err := checkLetter(g.Letter); err != nil {
		return err
	}
	if g.First < 1 || g.First > levels {
		return fmt.Errorf(`"first" is %d: the cartridge has levels 1-%d`, g.First, levels)
	}
	if g.Random {
		if g.Last != 0 || g.Win != nil {
			return fmt.Errorf(`a "random" game has no end: it should have no "last" and no "win"`)
		}
		return nil
	}
	if g.Last < g.First || g.Last > levels {
		return fmt.Errorf(`"last" is %d: it should be %d-%d`, g.Last, g.First, levels)
	}
	if g.Win == nil {
		return fmt.Errorf(`"win" is missing: a game that ends has a winning screen`)
	}
	if b := g.Win.LifeBonus; b < 0 || b > maxLifeBonus {
		return fmt.Errorf(`"life_bonus" is %d: it should be 0-%d`, b, maxLifeBonus)
	}
	for i, t := range g.Win.Towers {
		if t.X < 0 || t.X > screen.Width-TowerWidth {
			return fmt.Errorf(`tower %d: "x" is %d: it should be 0-%d`, i+1, t.X, screen.Width-TowerWidth)
		}
		if most := screen.PlayHeight / FloorHeight; t.Floors < 1 || t.Floors > most {
			return fmt.Errorf(`tower %d: "floors" is %d: it should be 1-%d`, i+1, t.Floors, most)
		}
	}
	return nil
}
