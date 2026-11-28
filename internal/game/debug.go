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
