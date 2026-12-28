package game

import (
	"jumpman/internal/cartridge"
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
	// atari is set on a level with the Atari 800 Jumpman's player
	// (atariplayer.go), who touches touch, the same shapes as that game
	// has them, instead of pix.
	atari *cartridge.AtariPlayer
	touch *pixel.Touch
	// held and up are a scene's (sceneplayer.go): the Atari's player doesn't
	// fall for standing on nothing, and what's drawn is shown, and touched, so
	// many lines higher.
	held bool
	up   int
	// behind and behindTouch are the level behind its curtain, pix and touch
	// being the curtain with what has been shown of it (reveal); nil without
	// one. What changes in play changes in both.
	behind      *pixel.Bitmap
	behindTouch *pixel.Touch
	// hides counts the bombs that have hidden one of the level's Hide.
	hides int
	// blank shows all of it in the backdrop's colour.
	blank bool
}

// paint draws s into what's seen, and what the Atari's player touches.
func (p *pixelField) paint(s pixel.Stamp) {
	pixel.Paint(p.pix, s)
	if p.touch != nil {
		p.touch.Paint(s)
	}
	if p.behind != nil {
		pixel.Paint(p.behind, s)
		p.behindTouch.Paint(s)
	}
}

func (p *pixelField) build() {
	p.pix = p.shapes.Build()
	if p.atari != nil {
		p.touch = p.shapes.BuildTouch()
	}
	if p.shapes.Curtain != nil {
		p.behind, p.behindTouch = p.pix, p.touch
		p.pix, p.touch = p.shapes.BuildCurtain()
	}
	p.g.BombsLeft = byte(len(p.shapes.Bombs))
	for c := range p.shown {
		p.shown[c] = p.colour(byte(c))
	}
	p.step, p.frames, p.hides = -1, 0, 0
}

// colour is the colour the level shows c in, but for its Cycle and Hide.
func (p *pixelField) colour(c byte) byte {
	if p.shapes.Shown != nil {
		return p.shapes.Shown[c]
	}
	return c
}

// hideNext: a bomb taken shows all the level's Hide but the next of it
// (BombAction1 of JM's level 28).
func (p *pixelField) hideNext() {
	if p.shapes.Hide == nil {
		return
	}
	p.unhide()
	for _, c := range p.shapes.Hide[p.hides%len(p.shapes.Hide)] {
		p.shown[c] = p.g.cartLevel().Backdrop
	}
	p.hides++
}

// unhide shows all the level's Hide.
func (p *pixelField) unhide() {
	for _, group := range p.shapes.Hide {
		for _, c := range group {
			p.shown[c] = p.colour(c)
		}
	}
}

// show: the screen shows the pixels themselves, so what changes them
// later shows at once.
func (p *pixelField) show() {
	p.g.Screen.Pixels, p.g.Screen.PixelColours = p.pix, &p.shown
}

// frame: each frame the level is on the screen (cyclePixels), a cycling
// colour shows the next of its colours when its frames are up. The first
// frame shows the first. While the player isn't alive, or the level ends,
// nothing is hidden (RevealOnDeath of JM's level 28).
func (p *pixelField) frame() {
	if j := &p.g.Jumpman; j.Fall.Falling || j.Atari.Dead || j.Atari.EndTick != 0 {
		p.unhide()
	}
	defer func() {
		if p.blank {
			p.blankOut()
		}
	}()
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

func (p *pixelField) blankOut() {
	for c := range p.shown {
		p.shown[c] = p.g.cartLevel().Backdrop
	}
}

// look: as FindContact on tiles, without the grid. The player's outline
// is 10 lines from the line below Y (where the sprite is drawn): 6
// pixels wide from X+2, the last 2 lines 4 wide from X+3 unless falling.
// Whatever colour it covers counts. Below that, the line under the feet,
// in the narrower shape or a wider one (feet), decides whether the player
// stands: on green.
// There's nothing to reveal: pixel levels aren't dark.
func (p *pixelField) look(bool) {
	if p.atari != nil {
		p.g.atariLook(p)
		p.reveal()
		return
	}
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
	if p.g.Cartridge.Rules.WideWalk && j.Jump.Dir == 0 && !j.Fall.Falling {
		for dy, line := range j.Figure.shins() {
			for dx, on := range line {
				if on == '#' {
					j.Contact |= colourContact(p.at(int(j.X)-1+dx, int(j.Y)+9+dy)) & touchDotted
				}
			}
		}
	}
	j.Figure.OnLadder = p.g.Cartridge.Rules.WideWalk && p.figureOnLadder()
	if (p.shapes.LadderRails || p.g.Cartridge.Rules.WideWalk) && p.onRails() {
		j.Contact |= touchLadder
	}
}

// The curtain's numbers, in clocks from the playfield's left edge and the
// lines of the player's Y. What's shown is whole cells, 4 clocks by 2 lines.
const (
	revealCells = 4 // across
	revealRows  = 11
	revealAbove = 2 // rows, from the one of the player's first line
	revealFrom  = 4 // left of this clock nothing is
	revealTo    = 148
	revealLow   = 0xC0 - 33 // nor lower
	curtainFrom = 1         // left of this clock the curtain isn't a ladder to them
	curtainTo   = 152       // nor from this one on
)

// reveal takes the curtain off around the player, as they are before their
// move, on each of their ticks, a fall's too (RevealHandler).
func (p *pixelField) reveal() {
	j := &p.g.Jumpman
	c := j.Atari.Clock
	if p.behind == nil || !(world{p.g}).PlayerMoves() || j.Atari.Dead || c < revealFrom || c > revealTo || j.signedY() > revealLow {
		return
	}
	left, top := (c-revealFrom)&^3, ((j.signedY()+1)>>1-revealAbove)*2
	for y := max(top, 0); y < min(top+2*revealRows, screen.PlayHeight); y++ {
		copy(p.touch[y][left:left+4*revealCells], p.behindTouch[y][left:])
		x := left*3/2 + pixel.TouchLeft
		copy(p.pix[y][x:x+6*revealCells], p.behind[y][x:])
	}
}

// offCurtain: at the playfield's sides, where the curtain stays, neither it nor
// any other ladder or rope down counts as touched (EdgeHandler).
func (p *pixelField) offCurtain() bool {
	c := p.g.Jumpman.Atari.Clock
	return p.behind != nil && (c < curtainFrom || c >= curtainTo)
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
	for dx, on := range p.feet() {
		if on == '#' {
			f(int(j.X)-1+dx, y0+10, true)
		}
	}
	for dy := range 10 {
		from, to := 0, 6
		if dy >= 8 && !j.Fall.Falling {
			from, to = 1, 5
		}
		for dx := from; dx < to; dx++ {
			f(x0+dx, y0+dy, false)
		}
	}
}

// feet is the line under the player's feet, # what holds them up: 12
// pixels, from the one left of X. 4 are feet, or 6 falling or on a level
// with WideFeet; with Rules.WideWalk they're Jumpman's (figure), but in a
// jump: then on a level with WideFeet a jump straight up has 10, or level
// 10's burns, a step apart, would let the player through far more often
// than they do there.
func (p *pixelField) feet() string {
	j := &p.g.Jumpman
	wide, walk := p.shapes.WideFeet, p.g.Cartridge.Rules.WideWalk
	switch {
	case j.Fall.Falling:
		return "...######..."
	case walk && j.Jump.Dir == 0:
		return j.Figure.feet()
	case walk && wide && j.Jump.Dir == input.StickUp:
		return ".##########."
	case wide:
		return "...######..."
	}
	return "....####...."
}

// figureOnLadder: whether Jumpman's figure, 8 colour clocks wide (6
// standing), touches a ladder or a rope down, anywhere.
func (p *pixelField) figureOnLadder() bool {
	j := &p.g.Jumpman
	from, to := -1, 11
	if j.Figure.Pose == idle && !j.Figure.OnLadder {
		from, to = 0, 10
	}
	for dy := range 11 {
		for dx := from; dx < to; dx++ {
			if colourContact(p.at(int(j.X)+dx, int(j.Y)+1+dy))&(touchLadder|touchWavy) != 0 {
				return true
			}
		}
	}
	return false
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
	if p.atari != nil {
		i = p.atariTakeBomb()
	} else {
		p.outline(func(x, y int, underfoot bool) {
			if i < 0 && !underfoot && p.at(x, y) == 8 {
				i = p.bombAt(x, y)
			}
		})
	}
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

func (p *pixelField) removeBomb(i int) { p.paint(p.shapes.BombStamp(i, true)) }

func (p *pixelField) drawEvent(i int) {
	p.hideNext()
	for _, s := range p.shapes.Bombs[i].Event {
		p.paint(s)
	}
}

// drawShape stamps the level's shape name at x, y (a hazard's
// World.DrawShape); nothing if the level has no such shape.
func (p *pixelField) drawShape(name string, x, y int) { p.stamp(name, x, y, false) }

// eraseShape takes the level's shape name off at x, y (a hazard's
// World.EraseShape); nothing if the level has no such shape.
func (p *pixelField) eraseShape(name string, x, y int) { p.stamp(name, x, y, true) }

func (p *pixelField) stamp(name string, x, y int, erase bool) {
	if sh := p.shape(name); sh != nil {
		p.paint(pixel.Stamp{Shape: sh, X: x, Y: y, Count: 1, Erase: erase})
	}
}

// overlay stamps the level's shape name at x, y over the playfield, or
// takes it off there (a hazard's World.DrawOverlay and EraseOverlay).
func (p *pixelField) overlay(name string, x, y int, erase bool) {
	s := &p.g.Screen
	if s.Overlay == nil {
		s.Overlay = new(screen.Bitmap)
	}
	if sh := p.shape(name); sh != nil {
		pixel.Paint(s.Overlay, pixel.Stamp{Shape: sh, X: x, Y: y, Count: 1, Erase: erase})
	}
}

// shape is the level's shape name, nil if it has none.
func (p *pixelField) shape(name string) *pixel.Shape {
	for _, sh := range p.shapes.Shapes {
		if sh.Name == name {
			return sh
		}
	}
	return nil
}

// lower moves w pixels by h lines from x, y down by lines (a hazard's
// World.LowerField), in what's seen and what's touched.
func (p *pixelField) lower(x, y, w, h, by int) {
	if p.behind != nil {
		b := pixelField{pix: p.behind, touch: p.behindTouch}
		b.lower(x, y, w, h, by)
	}
	for line := y + h + by - 1; line >= y; line-- {
		if line < 0 || line >= screen.PlayHeight {
			continue
		}
		var from [screen.Width]byte
		var fromTouch [pixel.TouchWidth]byte
		if line-by >= max(y, 0) {
			from = p.pix[line-by]
			if p.touch != nil {
				fromTouch = p.touch[line-by]
			}
		}
		for c := max(x, 0); c < min(x+w, screen.Width); c++ {
			p.pix[line][c] = from[c]
		}
		if p.touch != nil {
			for c := max(pixel.Clock(x), 0); c < min(pixel.Clock(x+w), pixel.TouchWidth); c++ {
				p.touch[line][c] = fromTouch[c]
			}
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
