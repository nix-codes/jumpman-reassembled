package game

// figure is Jumpman's figure, for its feet, with Rules.WideWalk. Jumpman's
// player stands on whatever the line under the figure touches (LegsGfx
// $3DE8, a sprite of its own), so its feet change with each picture: apart
// as they walk, together as they stand. They can walk where they can't
// stop: a step inside the last place at a girder's end they stand, the
// feet come together, and they fall. A tick looks at the figure the last
// one left, as the original's collisions do.
type figure struct {
	Pose     pose
	Phase    byte // AnimPhase, counting the player's ticks: which of a pose's pictures
	OnLadder bool // the figure touches a ladder, so idle it's the one facing it
}

type pose byte

const (
	idle pose = iota // the player didn't move
	walkingRight
	walkingLeft
	climbing
	riding // a rope
)

// The line under the feet in each pose's pictures, from LegsGfx, a
// character a colour clock, 1.5 pixels, from a pixel left of X.
var poseFeet = [...][4]string{
	idle:         {"..####..", "..####..", "..####..", "..####.."},
	walkingRight: {"###...##", ".###.##.", "###...##", ".###.##."},
	walkingLeft:  {"##..###.", ".##..###", "##..###.", ".##..###"},
	climbing:     {"###..###", ".....##.", "##....##", ".##....."},
	riding:       {".....##.", ".##.....", ".....##.", ".##....."},
}

// The figure's last 2 lines above the feet, walking (JumpmanGfx): dropped
// 2 lines at a girder's end and turned back, the player is lifted onto it
// again if they touch it.
var walkShins = [...][4][2]string{
	walkingRight: {{"..#...#.", "..##..##"}, {".#...#..", ".##..##."}, {"..#...#.", "..##..##"}, {".#...#..", ".##..##."}},
	walkingLeft:  {{".#...#..", "##..##.."}, {"..#...#.", ".##..##."}, {".#...#..", "##..##.."}, {"..#...#.", ".##..##."}},
}

const ladderFeet = "###..###" // idle, facing a ladder

// feet is the line under the feet in pixels, 12 for the 8 colour clocks,
// from the one left of X.
func (f *figure) feet() string {
	clocks := poseFeet[f.Pose][f.Phase&3]
	if f.Pose == idle && f.OnLadder {
		clocks = ladderFeet
	}
	return clockPixels(clocks)
}

// shins are walkShins' lines in pixels, as feet's, or empty.
func (f *figure) shins() [2]string {
	if f.Pose != walkingRight && f.Pose != walkingLeft {
		return [2]string{}
	}
	s := walkShins[f.Pose][f.Phase&3]
	return [2]string{clockPixels(s[0]), clockPixels(s[1])}
}

// clockPixels is a line of 8 colour clocks as 12 pixels.
func clockPixels(clocks string) string {
	line := make([]byte, 12)
	for i := range line {
		line[i] = clocks[i*2/3]
	}
	return string(line)
}

// idleFigure: a tick that left the player at x, y, where they were, leaves
// them standing (SettlePlayer).
func (g *Game) idleFigure(x, y byte) {
	if j := &g.Jumpman; j.Jump.Dir == 0 && j.X == x && j.Y == y {
		j.Figure.Pose = idle
	}
}
