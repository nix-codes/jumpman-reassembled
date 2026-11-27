package game

import (
	"jumpman/internal/os7"
	"jumpman/internal/rom"
	"jumpman/internal/sym"
	"jumpman/internal/vdp"
)

// The sprites. The game keeps all 32 sprites' attributes in SpriteAttrs,
// and each frame builds a display list in SpriteOrder of the ones to
// show, ending with sprite 0, whose Y ends the VDP's list.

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
	g.SpriteAttrs[0].Y = vdp.SpriteListEnd
}

// ADD_SPRITES: adds n sprites, numbered from first, to the display list.
func (g *Game) addSprites(n int, first byte) {
	for i := range n {
		g.addSprite(first + byte(i))
	}
}

// ADD_SPRITE: adds sprite n to the display list, before the end marker.
func (g *Game) addSprite(n byte) {
	g.SpriteOrder[g.SpriteCount] = 0
	g.SpriteOrder[g.SpriteCount-1] = n
	g.SpriteCount++
}

// UPDATE_SPRITES: sends the display list's sprites to VRAM.
func (g *Game) updateSprites() { g.bios.WriteSpriteTable(g.SpriteCount) }

// INIT_SPRITES: sets sprites 1-31 from INITIAL_SPRITES. The table has
// only 30 entries: sprite 31 gets the 4 bytes after it, the start of
// LOAD_SPRITE_PATTERNS's code.
func (g *Game) initSprites() {
	b := rom.Bytes(sym.InitialSprites, 31*4)
	for i := range 31 {
		a := b[i*4:]
		g.SpriteAttrs[1+i] = os7.SpriteAttr{Y: a[0], X: a[1], Pattern: a[2], Colour: a[3]}
	}
}

// LOAD_SPRITE_PATTERNS: loads the 256 sprite patterns into VRAM.
func (g *Game) loadSpritePatterns() {
	g.bios.PutVRAM(os7.SpritePatternTable, 0, 256, rom.Bytes(sym.SpritePatterns, 256*8))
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
		g.SpriteAttrs[n].Y, g.SpriteAttrs[n].X = g.PlayerY, g.PlayerX
	}
	g.addSprites(2, playerSprite1)
}

// STEP_FRAME: shows the frame of the four at frames that StepCount picks,
// and on odd steps plays sound (unless it's 0).
func (g *Game) stepFrame(frames int, sound int) {
	if g.StepCount&1 != 0 && sound != 0 {
		g.bios.PlayIt(sound)
	}
	g.pickFrame(frames, g.StepCount)
}

// PICK_FRAME: shows frame n (of 4, n AND 3) from the table at frames.
func (g *Game) pickFrame(frames int, n byte) {
	g.setPlayerFrame(rom.Byte(frames + int(n&3)))
}

// WALK_RIGHT: steps the figure whose X is *x 2 pixels right, with the
// walking frames.
func (g *Game) walkRight(x *byte) {
	*x += 2
	g.stepFrame(sym.WalkRightFrames, 0) // WALK_FRAME: silently
}

// WALK_LEFT: steps the figure whose X is *x 2 pixels left, with the
// walking frames.
func (g *Game) walkLeft(x *byte) {
	*x -= 2
	g.stepFrame(sym.WalkLeftFrames, 0) // WALK_FRAME: silently
}
