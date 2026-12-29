package game

import (
	"slices"

	"jumpman/internal/pixel"
	"jumpman/internal/scene"
)

// Scene is what a cartridge's own screen in pixels (its title's) shows, for
// what shows the game. The player, the sprites and the colours are the
// screen's.
type Scene struct {
	Shapes []pixel.Stamp // drawn so far, where they are now
	Texts  []scene.Print
	Fills  []scene.Fill
	// Ticker is the text scrolling by, if any, on its TickerFrame-th frame,
	// each letter LetterWidth pixels wide.
	Ticker                   *scene.Ticker
	TickerFrame, LetterWidth int
	Jolted                   bool // the screen jolts
	Posed                    bool // the player is put in poses: he dances
}

// Scene is a scene's pixels screen while it shows, else nil: another for each
// screen of it. High scores that show in it are Over's.
func (g *Game) Scene() *Scene { return g.scene }

// lowered moves what's in a lower step's block down with it.
func (s *Scene) lowered(l *scene.Lower, times int) {
	top := l.Y + times*l.By
	for i := range s.Shapes {
		st := &s.Shapes[i]
		in := !slices.ContainsFunc(st.Places(), func(p [2]int) bool {
			return p[0] < l.X || p[0]+st.Shape.Width() > l.X+l.Width || p[1] < top || p[1]+st.Shape.Height() > top+l.Height
		})
		if in {
			st.Y += l.By
		}
	}
}

// startTicker is a ticker starting, over the texts in its window.
func (s *Scene) startTicker(t *scene.Ticker, l scene.Letters) {
	w, h := l.Size()
	s.Texts = slices.DeleteFunc(s.Texts, func(p scene.Print) bool { return p.Y >= t.Y && p.Y < t.Y+h })
	s.Ticker, s.TickerFrame, s.LetterWidth = t, 0, w
}
