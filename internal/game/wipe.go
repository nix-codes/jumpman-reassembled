package game

import (
	"jumpman/internal/screen"
	"jumpman/internal/soundset"
)

// The Atari 800 Jumpman's level opening (cartridge.Wipe): ScreenWipe
// ($5000) draws the new level off screen, then each WipeStep ($503C)
// moves the screen down a line and puts the new picture's next line, from
// its bottom up, on top: 88 lines (its whole play area), a line every 4
// frames. Its lines are two of ours.
const (
	wipeSteps  = 88
	wipeLines  = screen.PlayHeight / wipeSteps // pixel lines a step
	wipeFrames = 4                             // frames a step

	blackOnBlack = 0x11
)

// levelWipe is Jumpman's LevelWipeIn ($5590), for a new level: the
// level's name at the bottom and its tune started (StartLevelScreen
// $4CA0, from SetLevelNumber), the sprites hidden (InitScreen's
// ClearPMG), then the new level slides in from the top, the old screen
// going out at the bottom, as the tune plays. * and # end it, as START and
// SELECT do Jumpman's.
//
// The chip can't move its picture a pixel, so the wipe draws it in tiles
// of its own: each cell of the play area gets a tile to itself (from
// those the status panel doesn't use, in the bottom third), whose pattern
// and colour lines are rewritten each step; Graphics II's colour for each
// line of a tile keeps both pictures' colours exact. The tiles are put
// back when it's over.
//
// Before the first level the display is off, its backdrop still LEVEL_
// SCREEN's stray one (data.NoLevelBackdrop, light red): there's no old
// screen, and what goes out at the bottom is black, as Jumpman's blank
// screen is.
func (g *Game) levelWipe() {
	old := g.Screen.PlayLines()
	if !g.Screen.On {
		for y := range old {
			for x := range old[y] {
				old[y][x] = screen.TileLine{Colour: blackOnBlack}
			}
		}
	}
	var oldPixels *screen.Bitmap
	if p := g.Screen.Pixels; p != nil {
		c := *p
		oldPixels = &c
	}

	g.drawLevel()
	g.showLevelName()
	g.play(soundset.LevelStart)
	g.spriteListReset()
	g.updateSprites()

	s := &g.Screen
	level := s.PlayLines()
	levelPixels := s.Pixels
	patterns, colours, names := s.Patterns, s.Colours, *g.names()

	cells := wipeCells(names)
	copy(g.names()[:playRows*32], cells[:])
	var pixels *screen.Bitmap
	if oldPixels != nil || levelPixels != nil {
		pixels = new(screen.Bitmap)
		s.Pixels = pixels
	}
	for step := 1; step <= wipeSteps; step++ {
		in := step * wipeLines // the new picture's lines on screen
		for y := range screen.PlayHeight {
			src, srcPixels, sy := old, oldPixels, y-in
			if y < in {
				src, srcPixels, sy = level, levelPixels, screen.PlayHeight-in+y
			}
			third := y / 64
			for x, l := range src[sy] {
				t := int(cells[y/8*32+x])
				s.Patterns[third].Tile(t)[y%8] = l.Bits
				s.Colours[third].Tile(t)[y%8] = l.Colour
			}
			if pixels != nil {
				if srcPixels != nil {
					pixels[y] = srcPixels[sy]
				} else {
					pixels[y] = [screen.Width]byte{}
				}
			}
		}
		g.waitFrames(wipeFrames)
	}

	s.Patterns, s.Colours = patterns, colours
	copy(g.names()[:playRows*32], names[:playRows*32])
	s.Pixels = levelPixels
}

// wipeCells gives each cell of the play area a tile of its own: in each
// third, its tiles in order, but in the bottom third none that names, the
// screen being wiped in, shows in the status panel (rows 22-23).
func wipeCells(names screen.Names) (cells [playRows * 32]byte) {
	var used [256]bool
	for _, t := range names[playRows*32:] {
		used[t] = true
	}
	for third := 0; third*8 < playRows; third++ {
		t := 0
		for i := third * 256; i < min((third+1)*256, len(cells)); i++ {
			for third == 2 && used[t] {
				t++
			}
			cells[i] = byte(t)
			t++
		}
	}
	return cells
}
