package game

import (
	"jumpman/internal/data"
	"jumpman/internal/input"
	"jumpman/internal/pixel"
	"jumpman/internal/screen"
)

// pixelField is a playfield drawn in pixels (package pixel): a colour
// per pixel, shown over the play screen's tiles (screen.Pixels). What
// the player touches is read from the pixels, with the colours meaning
// what they mean on tiles. It shares nothing with tileField.
type pixelField struct {
	g      *Game
	level  *data.Level
	shapes *pixel.Level
	pix    *pixel.Bitmap
	// shown is the colour each colour is shown in: the level's, with
	// its cycling colour (if any) at step of its cycle, frames into it.
	shown        [16]byte
	step, frames int
}

func (p *pixelField) build() {
	p.pix = p.shapes.Build()
	p.g.BombsLeft = byte(len(p.shapes.Bombs))
	for c := range p.shown {
		p.shown[c] = byte(c)
	}
	if p.shapes.Shown != nil {
		p.shown = *p.shapes.Shown
	}
	p.step, p.frames = -1, 0
}

// show: the screen shows the pixels themselves, so what changes them
// later shows at once.
func (p *pixelField) show() {
	p.g.Screen.Pixels, p.g.Screen.PixelColours = p.pix, &p.shown
}

// frame: each frame the level is on the screen (cyclePixels), a cycling
// colour shows the next of its colours when its frames are up. The first
// frame shows the first.
func (p *pixelField) frame() {
	c := p.shapes.Cycle
	if c == nil {
		return
	}
	if p.frames--; p.frames > 0 {
		return
	}
	p.frames = c.Frames
	p.step = (p.step + 1) % len(c.Shown)
	p.shown[c.Colour] = c.Shown[p.step]
}

// look: as FindContact on tiles, without the grid. The player's outline
// is 10 lines from the line below Y (where the sprite is drawn): 6
// pixels wide from X+2, the last 2 lines 4 wide from X+3 unless falling.
// Whatever colour it covers counts. Below that, the line under the feet,
// in the narrower shape or a wider one (feet), decides whether the player
// stands: on green.
// There's nothing to reveal: pixel levels aren't dark.
func (p *pixelField) look(bool) {
	j := &p.g.Jumpman
	j.Contact = 0
	var feet contact
	p.outline(func(x, y int, underfoot bool) {
		c := colourContact(p.at(x, y))
		if underfoot {
			feet |= c
		} else {
			j.Contact |= c
		}
	})
	if feet&touchDotted != 0 {
		j.Contact |= standing
	}
	if (p.shapes.LadderRails || p.g.Cartridge.Rules.WideWalk) && p.onRails() {
		j.Contact |= touchLadder
	}
}

// onRails: on a level with LadderRails, or with Rules.WideWalk (a jump
// then ends exactly on a ladder's column, where the player fits between
// its rails and only the rungs would hold them), whether the player, on a
// ladder's column, touches its rails, the 2 pixels either side of their
// outline.
// Not at the top of the screen (Y under 3), where rails reaching higher
// than the rungs would take the climb off it.
func (p *pixelField) onRails() bool {
	j := &p.g.Jumpman
	if j.Y < 3 || j.Y > bottomY || !p.g.xInList(p.ladderColumns(), 0) {
		return false
	}
	for dy := range 10 {
		for _, dx := range [4]int{0, 1, 8, 9} {
			if colourContact(p.at(int(j.X)+dx, int(j.Y)+1+dy)) == touchLadder {
				return true
			}
		}
	}
	return false
}

// outline calls f for each pixel of the player's outline, then those of
// the line under their feet (feet), with underfoot set.
func (p *pixelField) outline(f func(x, y int, underfoot bool)) {
	j := &p.g.Jumpman
	x0, y0 := int(j.X)+2, int(j.Y)+1
	for dy := range 11 {
		from, to := 0, 6
		switch {
		case dy == 10:
			from, to = p.feet()
		case dy >= 8 && !j.Fall.Falling:
			from, to = 1, 5
		}
		for dx := from; dx < to; dx++ {
			f(x0+dx, y0+dy, dy == 10)
		}
	}
}

// feet is how far the line under the player's feet reaches, across, from
// the outline's left side: 4 pixels, or 6 falling or on a level with
// WideFeet. With Rules.WideWalk it's 10 while the player isn't jumping,
// about Jumpman's 7 colour clocks: measured, walking off a girder's end
// holds the original's player up a 3-pixel step further than 4 or 6 would,
// level 8's narrow gaps are walked over, and level 9's 6-pixel holes hold
// a player standing exactly over them. The original's feet are narrower
// landing from a jump; but on a level with WideFeet 10 also hold a jump
// straight up, or level 10's burns, a step apart, would let the player
// through far more often than they do there.
func (p *pixelField) feet() (from, to int) {
	j := &p.g.Jumpman
	wide := p.shapes.WideFeet
	switch {
	case j.Fall.Falling:
		return 0, 6
	case p.g.Cartridge.Rules.WideWalk && (j.Jump.Dir == 0 || wide && j.Jump.Dir == input.StickUp):
		return -2, 8
	case wide:
		return 0, 6
	}
	return 1, 5
}

// at is the colour of the pixel at screen x, y; 0 off the play area.
func (p *pixelField) at(x, y int) byte {
	if x < 0 || x >= screen.Width || y < 0 || y >= screen.PlayHeight {
		return 0
	}
	return p.pix[y][x]
}

// takeBomb: the bomb with a red pixel the player's outline covers. The
// file allows red only in bombs, which don't overlap, so it's always
// found; were it not, the game resets, as the original's jump to $0000.
func (p *pixelField) takeBomb() int {
	i := -1
	p.outline(func(x, y int, underfoot bool) {
		if i < 0 && !underfoot && p.at(x, y) == 8 {
			i = p.bombAt(x, y)
		}
	})
	if i < 0 {
		p.g.reset()
		return -1
	}
	p.removeBomb(i)
	return i
}

// bombAt is the bomb whose shape has a red pixel at x, y, or -1.
func (p *pixelField) bombAt(x, y int) int {
	sh := p.shapes.Bomb
	for i, b := range p.shapes.Bombs {
		dx, dy := x-b.X, y-b.Y
		if dx >= 0 && dy >= 0 && dx < sh.Width() && dy < sh.Height() && sh.Rows[dy][dx] == 8 {
			return i
		}
	}
	return -1
}

func (p *pixelField) removeBomb(i int) { p.shapes.PutBomb(p.pix, i, true) }

func (p *pixelField) drawEvent(i int) { p.shapes.DrawEvent(p.pix, i) }

// drawShape stamps the level's shape name at x, y (a hazard's
// World.DrawShape); nothing if the level has no such shape.
func (p *pixelField) drawShape(name string, x, y int) { p.stamp(name, x, y, false) }

// eraseShape takes the level's shape name off at x, y (a hazard's
// World.EraseShape); nothing if the level has no such shape.
func (p *pixelField) eraseShape(name string, x, y int) { p.stamp(name, x, y, true) }

func (p *pixelField) stamp(name string, x, y int, erase bool) {
	for _, sh := range p.shapes.Shapes {
		if sh.Name == name {
			pixel.Paint(p.pix, pixel.Stamp{Shape: sh, X: x, Y: y, Count: 1, Erase: erase})
			return
		}
	}
}

// solid: as on tiles, whether the pixel at x or x+1, on the line below
// sprite Y y, is green or dark blue.
func (p *pixelField) solid(x, y byte) bool {
	for dx := range 2 {
		if colourContact(p.at(int(x)+dx, int(y)+1))&(touchDotted|touchLadder) != 0 {
			return true
		}
	}
	return false
}

// ladderFoot: as the original, which stops a climb down only on its
// bottom floor (Y 157): standing there or lower, where pixel levels' bottom
// floors are. Above, the player climbs on down while touching the ladder,
// into the girder its foot is on, and walking lifts them out of it, as on
// the original's girders.
func (p *pixelField) ladderFoot() bool {
	return p.g.Jumpman.Contact.has(standing) && p.g.Jumpman.Y >= ladderFoot
}

// fallEnds: at the bottom of the play area (bottom), or as the player
// lands on top of the bottom floor (standing at Y 157 or lower, as
// ladderFoot, with no green in their outline's last line), without
// bouncing: pixel levels' floors are girders, higher than the original's
// floor lines, and the player would end up lying sunk in them. Falling
// past a floor's end, touching its side, isn't landing on it. With
// Rules.FloorBounces, as in JM, the player bounces off the floor too and
// the fall ends only at the bottom, sunk in it.
func (p *pixelField) fallEnds() bool {
	j := &p.g.Jumpman
	if j.Y == p.bottom() {
		return true
	}
	if p.g.Cartridge.Rules.FloorBounces || !j.Contact.has(standing) || j.Y < ladderFoot {
		return false
	}
	for dx := range 6 {
		if colourContact(p.at(int(j.X)+2+dx, int(j.Y)+10))&touchDotted != 0 {
			return false
		}
	}
	return true
}

// bottom: 2 lines lower than the original's BOTTOM_Y, where the player
// lies dead on the status panel's top: pixel levels have no floor line
// ('_') in their pits, as JM has none.
func (p *pixelField) bottom() byte { return bottomY + 2 }

func (p *pixelField) ladderColumns() []byte { return p.level.LadderColumns }
func (p *pixelField) wavyColumns() []byte   { return p.level.WavyColumns }
