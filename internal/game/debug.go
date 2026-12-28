package game

// Debug tools: not part of the original. The debug menu (jumpman -debug,
// F10) starts a new game at any level, and every game after it (restarted
// with *, or from the selection menu) starts at that level too.

// GoToLevel starts a new game at level (1 to the cartridge's last),
// keeping the players and speeds, as * does; in a level play, it plays
// that level instead. Call it between frames.
func (r *Runner) GoToLevel(level byte) {
	if p := r.Game.levelPlay; p != nil {
		p.Level = level
	} else {
		r.Game.DebugLevel = level
	}
	r.jumpTo = r.Game.star
}

// MoveLevel moves the game by levels on (back, if negative), from the last
// level round to the first: the players keep their lives and scores, and
// the level's turns begin with the first of them. In a level play, or if
// no game is on, it's GoToLevel. Call it between frames.
func (r *Runner) MoveLevel(by int) {
	g := r.Game
	n := len(g.Cartridge.Levels)
	if g.levelPlay != nil || g.Level == 0 || g.firstAlive() < 0 {
		r.GoToLevel(byte((max(int(g.levelOn()), 1)-1+by%n+n)%n + 1))
		return
	}
	level := byte((int(g.Level)-1+by%n+n)%n + 1)
	r.jumpTo = func() {
		g.soundReset()
		g.setUpPlay()
		g.Level = level
		g.Players.Current = byte(g.firstAlive())
		g.variantLives = g.Players.Cur().Lives
		g.Clock.SpeedCountdown = 1
		g.playLevel()
	}
}

// levelOn is the level played: the level play's, or the game's.
func (g *Game) levelOn() byte {
	if g.levelPlay != nil {
		return g.levelPlay.Level
	}
	return g.Level
}

// firstAlive is the first player with lives left, or -1.
func (g *Game) firstAlive() int {
	for i, p := range g.Players.All[:g.Players.Count] {
		if p.Lives != 0 {
			return i
		}
	}
	return -1
}
