package game

import (
	"jumpman/internal/data"
	"jumpman/internal/screen"
	"jumpman/internal/soundset"
)

// The sprites. The game keeps all 32 sprites' attributes in SpriteAttrs,
// and each frame builds a display list in SpriteOrder of the ones to
// show, ending with sprite 0, whose Y ends the chip's list.
//
// In the original the sprite table is also where the moving things keep
// their positions. In the port they keep their own state, and are drawn
// into their slots of the table whenever it's used (sprites): sent to
// the chip, tested for hits, or compared by the tests. The slots are
// shared between levels (sprites 4-7 are the bullets, or level 4's
// falling objects), and the original never clears them, so as a level
// starts, its owners take their slots over as the last level left them
// (takeSprites).

// spriteOwner is something on screen that keeps its own state, drawn in
// slots of the sprite table.
type spriteOwner interface {
	loadSprites(t *[32]screen.Sprite) // takes its state from its slots
	drawSprites(t *[32]screen.Sprite) // writes its state into them
}

// spriteTable is the sprite table with the owners drawn in.
func (g *Game) spriteTable() [32]screen.Sprite {
	t := g.SpriteAttrs
	for _, o := range g.spriteOwners {
		o.drawSprites(&t)
	}
	return t
}

// SpriteTable is the sprite table with the owners drawn in, as the next
// UPDATE_SPRITES would send it (for cmd/coleco-trace).
func (g *Game) SpriteTable() [32]screen.Sprite { return g.spriteTable() }

// sprites draws the owners into SpriteAttrs, and returns it.
func (g *Game) sprites() *[32]screen.Sprite {
	g.SpriteAttrs = g.spriteTable()
	return &g.SpriteAttrs
}

// takeLevelSprites: as a level starts, its rules are made, and the
// bullets (if it has any) and the rules' own state take their slots over.
func (g *Game) takeLevelSprites() {
	g.rules = g.newRules()
	var owners []spriteOwner
	if n := g.bulletCount(); n != 0 {
		g.Bullets.n = n
		owners = append(owners, &g.Bullets)
	}
	owners = append(owners, g.rules.owners()...)
	g.takeSprites(owners...)
	g.colourBullets()
	g.colourPlayer()
}

// colourPlayer gives the player the level's colours, or the starting
// ones, so that no level's are left on them for the next. (Not in the
// original, whose player is always white and dark yellow.)
func (g *Game) colourPlayer() {
	colours := g.cartLevel().PlayerColours
	for i, n := range []int{playerSprite1, playerSprite2} {
		c := data.InitialSprites[n-1].Colour & 0x0F
		if colours[i] != 0 {
			c = colours[i]
		}
		s := &g.SpriteAttrs[n]
		s.Colour = s.Colour&earlyClock | c
	}
}

// colourBullets gives the level's bullets its bullet colour, and the
// bullet sprites it doesn't use their starting colour, so that no level's
// colour is left on them for the next. (Not in the original, whose
// bullets are always white.)
func (g *Game) colourBullets() {
	n, colour := g.bulletCount(), g.cartLevel().BulletColour
	for i := range len(g.Bullets.list) {
		c := data.InitialSprites[bulletSprite+i-1].Colour & 0x0F
		if i < n && colour != 0 {
			c = colour
		}
		s := &g.SpriteAttrs[bulletSprite+i]
		s.Colour = s.Colour&earlyClock | c
	}
}

// takeSprites: owners take their slots over, from what's in them. The
// last owners are drawn in first.
func (g *Game) takeSprites(owners ...spriteOwner) {
	g.sprites()
	g.spriteOwners = owners
	g.loadOwners()
}

// yxOf is a sprite's position, and setYX moves it to p.
func yxOf(s screen.Sprite) data.YX      { return data.YX{Y: s.Y, X: s.X} }
func setYX(s *screen.Sprite, p data.YX) { s.Y, s.X = p.Y, p.X }

// loadYX and drawYX take positions from, and draw them into, the sprites
// from first.
func loadYX(t *[32]screen.Sprite, first int, ps []data.YX) {
	for i := range ps {
		ps[i] = yxOf(t[first+i])
	}
}

func drawYX(t *[32]screen.Sprite, first int, ps []data.YX) {
	for i, p := range ps {
		setYX(&t[first+i], p)
	}
}

// editSprites runs f on the sprite table, owned slots and all, as the
// original writes to it, and the owners take their slots back after.
func (g *Game) editSprites(f func(t *[32]screen.Sprite)) {
	f(g.sprites())
	g.loadOwners()
}

func (g *Game) loadOwners() {
	for _, o := range g.spriteOwners {
		o.loadSprites(&g.SpriteAttrs)
	}
}

// Sprites the player is drawn with: two, one over the other, the second's
// pattern 4 after the first's.
const (
	playerSprite1 = 2
	playerSprite2 = 3
)

// SPRITE_LIST_RESET: empties the display list, leaving only sprite 0, the
// end marker.
func (g *Game) spriteListReset() {
	g.SpriteCount = 1
	g.SpriteOrder[0] = 0
	g.SpriteAttrs[0].Y = screen.SpriteListEnd
}

// ADD_SPRITES: adds n sprites, numbered from first, to the display list.
func (g *Game) addSprites(n int, first byte) {
	for i := range n {
		g.addSprite(first + byte(i))
	}
}

// ADD_SPRITE: adds sprite n to the display list, before the end marker.
func (g *Game) addSprite(n byte) {
	*g.spriteOrder(g.SpriteCount) = 0
	*g.spriteOrder(g.SpriteCount - 1) = n
	g.SpriteCount++
}

// spriteOrder is place i of the display list.
func (g *Game) spriteOrder(i int) *byte {
	if i < len(g.SpriteOrder) {
		return &g.SpriteOrder[i]
	}
	return &g.SpriteMore[i-len(g.SpriteOrder)]
}

// SpriteList is the display list: the sprites shown, in order.
func (g *Game) SpriteList() []byte {
	return append(g.SpriteOrder[:], g.SpriteMore[:]...)[:g.SpriteCount]
}

// UPDATE_SPRITES: sends the display list's sprites to VRAM.
func (g *Game) updateSprites() {
	g.sprites()
	// WR_SPR_NM_TBL ($1FC4): the display list's sprites, in its order.
	for i, n := range g.SpriteList() {
		g.Screen.Sprites[i] = g.SpriteAttrs[n]
	}
	g.Screen.Up, g.Screen.Dots = 0, nil
	if g.SpriteCount > 1 && g.atariField() != nil { // the list isn't empty: in play
		g.Screen.Dots = g.rules.dots()
	}
	if g.Jumpman.Atari.Jolt && g.atariField() != nil { // the screen moves with the sprites
		g.Screen.Up = joltLines
	}
}

// INIT_SPRITES: sets sprites 1-31 to their starting attributes.
func (g *Game) initSprites() {
	g.editSprites(func(t *[32]screen.Sprite) {
		for i, a := range data.InitialSprites {
			t[1+i] = screen.Sprite(a)
		}
	})
}

// LOAD_SPRITE_PATTERNS: loads the 256 sprite patterns into VRAM.
func (g *Game) loadSpritePatterns() {
	copy(g.Screen.SpritePatterns[:], data.SpritePatternBytes())
}

// SET_PLAYER_FRAME: shows the player with patterns p (top) and p+4.
func (g *Game) setPlayerFrame(p byte) {
	g.SpriteAttrs[playerSprite1].Pattern = p
	g.SpriteAttrs[playerSprite2].Pattern = p + 4
}

// ADD_PLAYER: moves the player's sprites to PlayerX, PlayerY and adds
// them to the display list.
func (g *Game) addPlayer() {
	for _, n := range []int{playerSprite1, playerSprite2} {
		g.SpriteAttrs[n].Y, g.SpriteAttrs[n].X = g.Jumpman.Y, g.Jumpman.X
		if g.offScreen() {
			g.SpriteAttrs[n].Y = hiddenY
		}
	}
	if g.atariField() != nil {
		g.atariDraw()
	}
	g.addSprites(2, playerSprite1)
}

// STEP_FRAME: shows the frame of the four at frames that StepCount picks,
// and on odd steps plays sound (unless it's nil).
func (g *Game) stepFrame(frames [4]byte, sound *soundset.Event) {
	if g.Jumpman.Steps&1 != 0 && sound != nil {
		g.play(*sound)
	}
	g.pickFrame(frames, g.Jumpman.Steps)
}

// PICK_FRAME: shows frame n (of 4, n AND 3) of frames.
func (g *Game) pickFrame(frames [4]byte, n byte) {
	g.setPlayerFrame(frames[n&3])
}

// WALK_RIGHT: steps the figure whose X is *x 2 pixels right, with the
// walking frames.
func (g *Game) walkRight(x *byte) {
	*x += 2
	g.stepFrame(data.WalkRightFrames, nil) // WALK_FRAME: silently
}

// WALK_LEFT: steps the figure whose X is *x 2 pixels left, with the
// walking frames.
func (g *Game) walkLeft(x *byte) {
	*x -= 2
	g.stepFrame(data.WalkLeftFrames, nil) // WALK_FRAME: silently
}
