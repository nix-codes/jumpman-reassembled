package game

import (
	"jumpman/internal/cartridge"
	"jumpman/internal/data"
	"jumpman/internal/screen"
	"jumpman/internal/soundset"
)

// The winning screen of a game picked from a cartridge's own menu
// (cartridge.Win), the Atari 800 Jumpman's (VariantComplete, EndScreen,
// Fireworks): none of this is in the original.

const (
	winDelay    = 45 // about two of JM's Delays
	winMaxLives = 18 // VcLivesCapped
	towerColour = 12 // $C6
	litColour   = 10 // $1A
)

// gameWon: the game's last level is done, and so is each player's game who
// has lives left. JM has the others play the level again first, as its
// player 1 wins alone (a fault: PlayerTurn has passed the turn on by then).
func (g *Game) gameWon() {
	first := true
	for i := range g.Players.Count {
		if g.Players.All[i].Lives == 0 {
			continue
		}
		g.Players.Current = i
		if !first {
			g.getReady()
			g.onSecond = false
			g.drawLevel()
		}
		first = false
		g.winLives(g.picked.Win.LifeBonus)
		g.winScreen(g.picked.Win)
		g.Players.Cur().Lives = 0
		// Neither returns after the last.
		if g.melts() {
			g.meltScores(true) // it has shown the scores
		} else {
			g.outOfLives()
		}
	}
}

// winLives: each life turns into points, one at a time (VariantComplete). The
// one JM gives first is the one in play here, which its count hasn't.
func (g *Game) winLives(each int) {
	p := g.Players.Cur()
	g.fill(g.names()[22*32:24*32], ' ')
	g.printTexts([]data.Text{{Row: 22, Col: 1, Chars: "X"}, {Row: 22, Col: 8, Chars: "BONUS"}})
	g.drawNumber(22*32+3, each, 3)
	lives := min(int(p.Lives), winMaxLives)
	g.fill(g.names()[23*32+1:][:lives], lifeTile)
	g.waitFrames(winDelay)
	bonus := 0
	for ; lives > 0; lives-- {
		g.putTile(23*32+lives, ' ')
		bonus += each
		g.drawNumber(22*32+25, bonus, 6)
		g.play(soundset.WinLife)
		g.waitSound()
	}
	g.waitFrames(winDelay)
	p.Score = (p.Score + bonus) % scoreLimit
	p.TotalBonus += bonus
}

// winScreen: the final score, and the fireworks until the tune is over
// (EndScreen).
func (g *Game) winScreen(w *cartridge.Win) {
	pix := g.pixelScreen()
	g.fill(g.names()[22*32:24*32], ' ')
	g.printTexts([]data.Text{{Row: 22, Col: 1, Chars: "FINAL SCORE:"}, {Row: 23, Col: 1, Chars: "TOTAL BONUS:"}})
	g.drawNumber(22*32+25, g.Players.Cur().Score, 6)
	g.drawNumber(23*32+25, g.Players.Cur().TotalBonus, 6)
	g.play(soundset.Ending)
	var f fireworks
	for tick := 0; g.Sound.Playing(); tick++ {
		hues := cycleHues[tick/cycleFrames%len(cycleHues)]
		if tick%4 == 0 {
			f.tick(g.random7)
		}
		*pix = screen.Bitmap{}
		f.draw(pix, hues)
		for _, t := range w.Towers {
			drawTower(pix, t, tick%16 < 8)
		}
		g.waitFrames(1)
	}
}

// drawTower draws a tower over the sparks, which its windows show unless
// they're lit (EndBarPattern: half of a floor is wall, then two windows).
func drawTower(pix *screen.Bitmap, t cartridge.Tower, on bool) {
	for y := screen.PlayHeight - t.Floors*cartridge.FloorHeight; y < screen.PlayHeight; y++ {
		inFloor := (y - screen.PlayHeight + t.Floors*cartridge.FloorHeight) % cartridge.FloorHeight
		for x := range cartridge.TowerWidth {
			column := x / 3 // of 8: a pixel of the Atari's
			window := inFloor >= cartridge.FloorHeight/2 && column%4 != 0 && column%4 != 3
			switch {
			case !window:
				pix[y][t.X+x] = towerColour
			case t.Lit && on:
				pix[y][t.X+x] = litColour
			case t.Lit:
				pix[y][t.X+x] = menuBackdrop
			}
		}
	}
}

// fireworks are JM's sparks (Fireworks $6100), in its playfield's pixels, 160
// by 88: X 0 is a free place in the table.
type fireworks [51]spark

type spark struct {
	x, y         byte
	step         int
	path, colour byte
}

// sparkPaths are a spark's steps right and down (SparkDirs), the last one
// again and again: up a little, out and down, on each of a burst's four.
var sparkPaths = [4][10][2]int8{
	{{0, 0}, {2, -1}, {2, -1}, {2, -1}, {2, 0}, {2, 0}, {2, 2}, {2, 2}, {0, 2}, {0, 2}},
	{{0, 0}, {-2, -1}, {-2, -1}, {-2, -1}, {-2, 0}, {-2, 0}, {-2, 2}, {-2, 2}, {0, 1}, {0, 1}},
	{{0, 0}, {2, 2}, {2, 2}, {2, 2}, {0, 2}, {0, 2}, {0, 2}, {0, 2}, {0, 1}, {0, 1}},
	{{0, 0}, {-2, 2}, {-2, 2}, {-2, 2}, {0, 2}, {0, 2}, {0, 2}, {0, 2}, {0, 2}, {0, 2}},
}

// tick is 4 frames': 1 time in 8 a burst, then the sparks move on, and 1 in
// 4 there's another burst and they move on again (FwTick).
func (f *fireworks) tick(random func() byte) {
	for burst := random() < 0x20; ; {
		if burst {
			f.burst(random)
		}
		f.move()
		if burst = random() < 0x40; !burst {
			return
		}
	}
}

// burst is four sparks round a place (FwPickX).
func (f *fireworks) burst(random func() byte) {
	pick := func(from, to byte) byte {
		for {
			if n := random(); n >= from && n < to {
				return n
			}
		}
	}
	x, y := pick(0x0F, 0x91), pick(0x08, 0x46)
	colour := byte(0)
	for colour == 0 {
		colour = random() & 3
	}
	f.add(spark{x: x, y: y, path: 1, colour: colour})
	f.add(spark{x: x + 2, y: y, path: 0, colour: colour})
	f.add(spark{x: x + 2, y: y + 1, path: 2, colour: colour})
	f.add(spark{x: x, y: y + 1, path: 3, colour: colour})
}

func (f *fireworks) add(s spark) {
	for i := range f {
		if f[i].x == 0 {
			f[i] = s
			return
		}
	}
}

// move is a step of each spark's, down to the bottom (StepSparks).
func (f *fireworks) move() {
	for i := range f {
		s := &f[i]
		if s.x == 0 {
			continue
		}
		if s.y >= 0x55 {
			s.x = 0
			continue
		}
		d := sparkPaths[s.path][s.step]
		s.x, s.y = s.x+byte(d[0]), s.y+byte(d[1])
		s.step = min(s.step+1, len(sparkPaths[0])-1)
	}
}

// draw draws the sparks, 2 of the Atari's pixels wide each.
func (f *fireworks) draw(pix *screen.Bitmap, hues [3]byte) {
	for _, s := range f {
		if s.x == 0 {
			continue
		}
		for y := 2 * int(s.y); y < min(2*int(s.y)+2, screen.PlayHeight); y++ {
			for x := int(s.x)*3/2 + 8; x < min(int(s.x)*3/2+11, screen.Width); x++ {
				pix[y][x] = hues[s.colour-1]
			}
		}
	}
}
