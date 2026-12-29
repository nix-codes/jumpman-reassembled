package game

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"jumpman/internal/cartridge"
	"jumpman/internal/input"
	"jumpman/internal/scene"
	"jumpman/internal/screen"
	"jumpman/internal/soundset"
)

// The Atari 800 Jumpman's high scores (cartridge.HighScores; HighScoreCheck
// $68FD): the best scores and the best total bonuses, after a player's game over
// or won game. None of this is in the original, whose table is highscores.go's.
const (
	topsFrames   = 249 // the lists show for, without a new line (8 of its Delays)
	topsFanfare  = 353 // and with one, from the last initial's sound: the fanfare
	initialEvery = 16  // frames from one look at the stick to the next
	initialSound = 17  // from fire to the next initial

	topsY       = 6  // the first heading's line; each line is 8 high
	topsList    = 12 // lines of text from one list's heading to the other's
	topsHeading = 1  // the columns
	topsMarker  = 2
	topsNumber  = 3
	topsInitial = 6
	topsPoints  = 16 // the column the points end before
	topsLetter  = 16

	topsNumbers = 13 // $68
	topsWhite   = 15 // $0F: the initials, the letter and the marker
	topsGreen   = 3  // $CA: the points
)

// initialLetters are what an initial steps through going up (InitialChars from
// its end).
const initialLetters = " ABCDEFGHIJKLMNOPQRSTUVWXYZ"

// tops is the high scores' screen.
type tops struct {
	g     *Game
	lists [2]struct {
		title string
		lines []cartridge.HighScore
		added int // the new line's index, or -1
	}
	frame    int
	entering int // the initial being entered, or -1
}

// TopScores is what the high scores' screen shows.
type TopScores struct {
	Lists    [2]TopList
	Colour   byte // the headings' now
	Entering int  // the initial being entered in the new lines, or -1
}

// TopList is one of its lists. Its lines are the game's own.
type TopList struct {
	Title string
	Lines []cartridge.HighScore
	Added int // the new line's index, or -1
}

// newTops is the screen with no new line.
func (g *Game) newTops() *tops {
	t := &tops{g: g, entering: -1}
	t.lists[0].title, t.lists[0].lines, t.lists[0].added = `""" TOP SCORES """`, g.Tops.Scores, -1
	t.lists[1].title, t.lists[1].lines, t.lists[1].added = `""" HIGH BONUS """`, g.Tops.Bonuses, -1
	return t
}

// sceneTops shows the high scores in a scene (ShowHighScores $68E0).
func (g *Game) sceneTops(st *scene.Tops, a *sceneAnims) {
	g.scenePixels(&scene.Screen{Mode: scene.ModePixels, Backdrop: menuBackdrop}, a)
	defer func() { g.over = nil }()
	t := g.newTops()
	for range st.Frames {
		t.draw()
		t.frame++
		if !g.sceneFrame(a) {
			return
		}
	}
}

// topScores puts the player's score and total bonus in the lists if they're
// high enough, each by itself, shows them, and asks for the initials of what's
// new.
func (g *Game) topScores(won bool) {
	defer func() { g.over = nil }()
	p := g.Players.Cur()
	letter := g.topsGame(won)
	g.soundReset()
	g.pixelScreen()
	g.Screen.Panel = new(screen.PanelBitmap) // they fill the whole screen
	t := g.newTops()
	t.lists[0].added = addTop(g.Tops.Scores, p.Score, letter)
	t.lists[1].added = addTop(g.Tops.Bonuses, p.TotalBonus, letter)
	if t.lists[0].added < 0 && t.lists[1].added < 0 {
		t.show(topsFrames)
		return
	}
	t.enterInitials()
	if g.SaveTops != nil {
		g.SaveTops(g.Tops.Clone())
	}
	g.play(soundset.TableEnd)
	t.show(topsFanfare)
}

// topsGame is the letter of the game played, if it was won; a random one, which
// can't be, always has its own (EndVariant).
func (g *Game) topsGame(won bool) string {
	if m := g.picked; m != nil && (won || m.Random) {
		return m.Letter
	}
	return ""
}

// addTop puts points in the list, below those as high, and says at which line,
// or -1 if there's none for it (CompareScores $6A8E).
func addTop(list []cartridge.HighScore, points int, letter string) int {
	at := slices.IndexFunc(list, func(s cartridge.HighScore) bool { return points > s.Points })
	if at >= 0 {
		copy(list[at+1:], list[at:])
		list[at] = cartridge.HighScore{Initials: "___", Points: points, Letter: letter}
	}
	return at
}

// enterInitials asks for the initials, which go in both lists' new lines
// (EnterHighScore $69DE): up and down step through the letters, looked at every
// 16 frames, and fire goes on. Fire held gives blanks, as there.
func (t *tops) enterInitials() {
	in := &t.g.Input[0]
	defer func() { t.entering = -1 }()
	for i := range 3 {
		t.entering = i
		letter := 0
		t.setInitial(i, initialLetters[letter])
		for frame := 1; ; frame++ {
			_, left := in.Decode(false)
			_, right := in.Decode(true)
			if left|right != 0 {
				break
			}
			t.show(1)
			if frame%initialEvery != 0 {
				continue
			}
			switch stick, _ := in.Decode(false); {
			case stick&input.StickUp != 0:
				letter++
			case stick&input.StickDown != 0:
				letter += len(initialLetters) - 1
			}
			letter %= len(initialLetters)
			t.setInitial(i, initialLetters[letter])
		}
		t.g.idleReset()
		t.g.play(soundset.Initial)
		t.show(initialSound)
	}
}

// setInitial sets initial i of the new lines.
func (t *tops) setInitial(i int, c byte) {
	for _, l := range t.lists {
		if l.added >= 0 {
			s := []byte(l.lines[l.added].Initials)
			s[i] = c
			l.lines[l.added].Initials = string(s)
		}
	}
}

// show shows the lists for frames frames, the headings in the cycling colour and
// a man blinking at the new lines (HighScoreFlashVBI).
func (t *tops) show(frames int) {
	for range frames {
		t.draw()
		t.frame++
		t.g.waitFrames(1)
	}
}

func (t *tops) draw() {
	var pix [screen.Height][screen.Width]byte
	hue := cycleHues[t.frame/cycleFrames%len(cycleHues)][0]
	shown := &TopScores{Colour: hue, Entering: t.entering}
	for i, l := range t.lists {
		shown.Lists[i] = TopList{Title: strings.Trim(l.title, `" `), Lines: l.lines, Added: l.added}
		y := topsY + 8*topsList*i
		wideLine(pix[:], topsHeading, y, 1, l.title, hue)
		for n, s := range l.lines {
			y := y + 8*(n+2)
			if n == l.added && t.frame/16%2 == 0 {
				wideLine(pix[:], topsMarker, y, 1, "!", topsWhite)
			}
			points := strconv.Itoa(s.Points)
			wideLine(pix[:], topsNumber, y, 1, fmt.Sprintf("%d.", n+1), topsNumbers)
			wideLine(pix[:], topsInitial, y, 1, s.Initials, topsWhite)
			wideLine(pix[:], topsPoints-len(points), y, 1, points, topsGreen)
			wideLine(pix[:], topsLetter, y, 1, s.Letter, topsWhite)
		}
	}
	t.g.over = &Over{Tops: shown}
	copy(t.g.Screen.Pixels[:], pix[:screen.PlayHeight])
	copy(t.g.Screen.Panel[:], pix[screen.PlayHeight:])
}
