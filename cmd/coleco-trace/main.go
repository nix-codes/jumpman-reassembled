// Command coleco-trace plays a level of a cartridge with scripted input
// and prints the player's position and contacts after each frame of
// play, for comparing the ColecoVision ROM (~/dev/coleco-jumpman) with
// this game.
//
//	go run ./cmd/coleco-trace -cartridge internal/cartridge/cartridges/jm-levels-faithful.json \
//	    -level 1 -script "0-30:right,40:up+fire" -frames 200
//
// Frame 0 is the first frame of play, after the player has appeared:
// the script's frames count from there. Each line is
// "frame X Y contact falling score bonus lives", in hex but the frame,
// the score, the bonus and the lives, then for each of the level's
// bullets "X Y early": its sprite's position and early clock bit (0 or 1).
// A level with hazard sprites (robots) adds a bar, then each one's "X Y
// pattern" as the sprite table has them, then the display list's order
// of them: 0 in order, 1 the second half first (as ADD_LEVEL_SPRITES
// swaps them every other frame), - if they aren't in it.
// -no-hazards takes the levels' hazards out, for a ROM that hasn't them yet.
// -screenshot saves the screen after frame -at of play as a PNG.
// With -game, a new level adds "frame open" as its opening starts (the
// frame from which the state is the opening's), then "frame level": its
// first frame of play, after the opening and the player's appearing.
// -psg adds, for each frame from the player's appearing (frame -61) on,
// the bytes the sound chip was sent in it, in hex: "frame psg 9F BF DF FF".
// A frame's are those sent after its wait for the frame interrupt,
// before the next frame's.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"os"

	"jumpman/internal/cartridge"
	"jumpman/internal/data"
	"jumpman/internal/game"
	"jumpman/internal/input"
	"jumpman/internal/psg"
	"jumpman/internal/screen"
	"jumpman/internal/session"
)

// appearWaits are the frame waits from PLAYER_APPEARS's start to the
// first of play: 10 steps of 6, then play's first.
const appearWaits = 61

func main() {
	cartPath := flag.String("cartridge", "", "the cartridge file (required)")
	level := flag.Int("level", 1, "the level")
	script := flag.String("script", "", "input by frame of play, as coleco-reveng's scripts")
	frames := flag.Int("frames", 300, "frames of play to trace")
	lives := flag.Int("lives", 4, "the lives the player starts with, 1-9")
	asGame := flag.Bool("game", false, "play on as a game: the level's end with its bonuses, then the next level")
	bombsLeft := flag.Int("bombs-left", 0, "if not 0, the bombs left to take as play starts: taking that many completes the level")
	score := flag.Int("score", 0, "the score as play starts (to reach an extra life)")
	noBullets := flag.Bool("no-bullets", false, "take the level's bullets out (they also draw random numbers)")
	noHazards := flag.Bool("no-hazards", false, "take the levels' hazards out (robots, falling bombs): their sprites too")
	shot := flag.String("screenshot", "", "save the screen after frame -at of play as a PNG")
	shotAt := flag.Int("at", 0, "the frame of play -screenshot saves")
	logPSG := flag.Bool("psg", false, "print the bytes sent to the sound chip in each frame")
	flag.Parse()
	cart, err := cartridge.Load(*cartPath)
	if err != nil {
		log.Fatal(err)
	}
	if *noBullets {
		for i := range cart.Levels {
			cart.Levels[i].Bullets = 0
		}
		cart.EachLevel(func(_ string, l *cartridge.Level) { l.Bullets = 0 })
	}
	if *noHazards {
		for i := range cart.Levels {
			cart.Levels[i].Hazards = nil
			cart.Levels[i].Sprites = data.SpriteRange{}
		}
		cart.EachLevel(func(_ string, l *cartridge.Level) { l.Hazards, l.Sprites = nil, data.SpriteRange{} })
	}
	s, err := session.Parse(*script)
	if err != nil {
		log.Fatal(err)
	}
	var in [2]input.Controller
	chip := &psgLog{PSG: psg.NewPSG()}
	r, err := game.StartLevel(cart, chip, &in, game.LevelPlay{Level: byte(*level), Speed: 3, Lives: byte(*lives), Game: *asGame})
	if err != nil {
		log.Fatal(err)
	}
	defer r.Stop()

	// Play starts appearWaits waits after the player starts appearing:
	// that wait's frame is frame 0.
	start := -1
	waits := 0
	opened := false // a new level opened after play started (-game)
	r.At = func(c game.Checkpoint) {
		if c == game.LevelOpens && start >= 0 {
			opened = true
			fmt.Printf("%d open\n", waits-start)
		}
		if c == game.PlayerAppears && opened {
			opened = false
			fmt.Printf("%d level\n", waits-start+appearWaits)
		}
		if c == game.PlayerAppears && start < 0 {
			start = waits + appearWaits
			if *bombsLeft != 0 {
				r.Game.BombsLeft = byte(*bombsLeft)
			}
			if *score != 0 {
				r.Game.Players.Cur().Score = *score
			}
		}
	}
	// frame is the frame of play the game is in: the waits since
	// frame 0's.
	frame := func() int { return waits - start }
	// flushPSG prints what the sound chip was sent in the frame just over.
	flushPSG := func() {
		if *logPSG && start >= 0 && frame() < *frames && len(chip.sent) > 0 {
			fmt.Printf("%d psg % X\n", frame(), chip.sent)
		}
		chip.sent = chip.sent[:0]
	}
	r.AfterWait = func() {
		flushPSG()
		waits++
		if start >= 0 && frame() >= 0 {
			in[0] = s.At(frame())
		}
	}
	for start < 0 || frame() < *frames-1 {
		if err := r.Frame(); err != nil {
			log.Fatal(err)
		}
		if start >= 0 && frame() >= 0 && frame() < *frames {
			// The frame has played: its state.
			j := r.Game.Jumpman
			falling := 0
			if j.Fall.Falling {
				falling = 1
			}
			p := r.Game.Players.Cur()
			fmt.Printf("%d %02X %02X %02X %d %d %d %d", frame(), j.X, j.Y, byte(j.Contact), falling,
				p.Score, r.Game.Bonus, p.Lives)
			// The level's bullets (after a level's end, the list keeps
			// the last level's until the next has its own).
			n := min(r.Game.Bullets.Count(), r.Game.Cartridge.Levels[r.Game.Level-1].Bullets)
			if r.Game.Cartridge.Levels[r.Game.Level-1].AtariPlayer != nil {
				n = 0 // the Atari's, which aren't sprites
			}
			for i := range n {
				x, y, early := r.Game.Bullets.Sprite(i)
				e := 0
				if early {
					e = 1
				}
				fmt.Printf(" %02X %02X %d", x, y, e)
			}
			if hs := r.Game.Cartridge.Levels[r.Game.Level-1].Sprites; hs.Count != 0 {
				t := r.Game.SpriteTable()
				fmt.Print(" |")
				for i := range hs.Count {
					s := t[hs.First+i]
					fmt.Printf(" %02X %02X %02X", s.X, s.Y, s.Pattern)
				}
				fmt.Print(" ", hazardOrder(r.Game.SpriteList(), hs))
			}
			fmt.Println()
			if *shot != "" && frame() == *shotAt {
				savePNG(*shot, &r.Game.Screen)
			}
		}
	}
	flushPSG()
}

// hazardOrder is how the display list has the hazard sprites hs: "0"
// with the first listed first, "1" with another first (the second half,
// ADD_LEVEL_SPRITES's swap), "-" without them.
func hazardOrder(list []byte, hs data.SpriteRange) string {
	for _, n := range list {
		if n >= hs.First && n < hs.First+hs.Count {
			if n == hs.First {
				return "0"
			}
			return "1"
		}
	}
	return "-"
}

// psgLog is the sound chip, keeping what it's sent.
type psgLog struct {
	*psg.PSG
	sent []byte
}

func (p *psgLog) Out(b byte) {
	p.sent = append(p.sent, b)
	p.PSG.Out(b)
}

func savePNG(path string, s *screen.Screen) {
	img := image.NewRGBA(image.Rect(0, 0, screen.Width, screen.Height))
	s.Render(img.Pix)
	f, err := os.Create(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
}
