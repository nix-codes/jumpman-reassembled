package cartridge

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// HighScores are the Atari 800 Jumpman's two lists, highest first: the best
// scores, and the best total bonuses (HighScoreData $6E00).
type HighScores struct {
	Scores  []HighScore `json:"scores"`
	Bonuses []HighScore `json:"bonuses"`
}

// HighScore is a line of either.
type HighScore struct {
	Initials string `json:"initials"` // 3 of A-Z and spaces, or "_" where none was entered
	Points   int    `json:"points"`
	// Letter is the game's (MenuGame.Letter), if it was won.
	Letter string `json:"letter,omitempty"`
}

const (
	// HighScoreLines is how many lines a list has.
	HighScoreLines = 9

	initialChars = " ABCDEFGHIJKLMNOPQRSTUVWXYZ_"
	maxPoints    = 999999
)

// Check says what's wrong with the lists.
func (h *HighScores) Check() error {
	if err := checkHighScores(h.Scores); err != nil {
		return fmt.Errorf(`"scores": %w`, err)
	}
	if err := checkHighScores(h.Bonuses); err != nil {
		return fmt.Errorf(`"bonuses": %w`, err)
	}
	return nil
}

func checkHighScores(list []HighScore) error {
	if len(list) != HighScoreLines {
		return fmt.Errorf("a list has %d lines, this one %d", HighScoreLines, len(list))
	}
	for i, s := range list {
		if len(s.Initials) != 3 || strings.Trim(s.Initials, initialChars) != "" {
			return fmt.Errorf(`line %d: "initials" is %q: it should be 3 of A-Z and spaces`, i+1, s.Initials)
		}
		if s.Points < 1 || s.Points > maxPoints {
			return fmt.Errorf(`line %d: "points" is %d: it should be 1-%d`, i+1, s.Points, maxPoints)
		}
		if i > 0 && s.Points > list[i-1].Points {
			return fmt.Errorf("line %d: %d is more than the line before", i+1, s.Points)
		}
		if err := checkLetter(s.Letter); err != nil {
			return fmt.Errorf("line %d: %w", i+1, err)
		}
	}
	return nil
}

// checkLetter says what's wrong with a game's letter, which can be left out.
func checkLetter(s string) error {
	if s != "" && (len(s) != 1 || s[0] < 'A' || s[0] > 'Z') {
		return fmt.Errorf(`"letter" is %q: it should be one of A-Z`, s)
	}
	return nil
}

// checkHighScores says what's wrong with the cartridge's.
func (c *Cartridge) checkHighScores() error {
	if c.HighScores == nil {
		return nil
	}
	if c.GameOver != Melt {
		return errors.New(`they need "game_over": "melt"`)
	}
	return c.HighScores.Check()
}

// Clone is a copy with lists of its own.
func (h *HighScores) Clone() *HighScores {
	if h == nil {
		return nil
	}
	return &HighScores{Scores: slices.Clone(h.Scores), Bonuses: slices.Clone(h.Bonuses)}
}
