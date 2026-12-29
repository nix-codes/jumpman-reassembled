package modern

import (
	"math"

	"jumpman/internal/game"
	"jumpman/internal/screen"
)

// theme is a game's own identity within the modern look: its colours, the
// shape of its girders and bombs, and what's behind them.
//
// Jumpman Junior's is the Jupiter Command Substation, on the planet's far
// side, with Jupiter seen from outside. Jumpman's is Jupiter Headquarters,
// down in the planet's clouds: three command centers, of which the manual
// says that "Jupiter #1 is starting to crumble", and that Jumpman is to
// restore power to them.
type theme struct {
	Headquarters bool // the backdrop, and girders and bombs shaped as Jumpman's

	Girder, Ladder, Up, Down, Bomb rgb // what shines
	Beam, BeamDark, Web            rgb // what a girder is made of
	Rail                           rgb // and a ladder
	Defused, Broken, BrokenLight   rgb // the sparks of a bomb taken, those of a girder lost and their light
	Torso, Scarf                   rgb // the player
	Ambient                        rgb // the light everywhere
	Motes                          rgb
	Panel, PanelEdge               rgb
	Letters, Digits, Lives         rgb

	// Hidden is how much of what's in the level isn't seen, 0 to 1: level 28
	// hides its bombs and its girders by turns, still there.
	Hidden struct{ Girder, Ladder, Down, Bomb float64 }
}

var junior = theme{
	Girder: girderGlow, Ladder: ladderGlow, Up: upGlow, Down: downGlow, Bomb: bombGlow,
	Beam: steel, BeamDark: steelDark, Web: rgb{0.030, 0.038, 0.052},
	Rail:    steel,
	Defused: rgb{0.35, 0.95, 1.0}, Broken: rgb{0.3, 1.0, 0.7}, BrokenLight: rgb{0.25, 0.8, 0.55},
	Torso: gold, Scarf: scarfGlow,
	Ambient: rgb{0.75, 0.9, 1.25},
	Motes:   rgb{0.5, 0.8, 1},
	Panel:   rgb{0.010, 0.016, 0.034}, PanelEdge: rgb{0.10, 0.42, 0.48},
	Letters: hudLetters, Digits: hudDigits, Lives: hudDigits,
}

// lights are the game's 16 colours (screen.Palette) as light: the same hues,
// deeper, since what shines looks paler than it is.
var lights = [16]rgb{
	2: {0.08, 0.88, 0.22}, 3: {0.28, 1.00, 0.42},
	4: {0.30, 0.33, 1.00}, 5: {0.42, 0.38, 1.00},
	6: {0.95, 0.20, 0.16}, 7: {0.18, 0.90, 1.00},
	8: {1.00, 0.20, 0.18}, 9: {1.00, 0.38, 0.36},
	10: {1.00, 0.76, 0.16}, 11: {1.00, 0.80, 0.36},
	12: {0.05, 0.72, 0.16}, 13: {0.95, 0.25, 0.82},
	14: {0.70, 0.74, 0.82}, 15: {0.92, 0.95, 1.00},
}

// What the colours of a level drawn in pixels mean (package pixel). They're
// shown in others: Screen.PixelColours.
const (
	pixelGirder = 2 // and the ropes up
	pixelGable  = 3 // level 5's: a girder nobody can stand on, shown in the same colour
	pixelLadder = 4
	pixelWavy   = 6 // the ropes down
	pixelBomb   = 8
)

// headquarters is Jumpman's theme for a level that shows its pixels in the
// colours shown.
func headquarters(shown *[16]byte, hidden *[16]float64) theme {
	of := func(c int) rgb { return lights[shown[c]&0x0F] }
	girder, ladder := of(pixelGirder), of(pixelLadder)
	grey := rgb{0.12, 0.12, 0.14}
	t := theme{
		Headquarters: true,
		Girder:       girder, Ladder: ladder, Up: girder, Down: of(pixelWavy), Bomb: of(pixelBomb),
		Beam: grey.mix(girder, 0.34), BeamDark: grey.mul(0.5).mix(girder, 0.12), Web: rgb{0.022, 0.020, 0.030},
		Rail:    grey.mix(ladder, 0.28),
		Defused: of(pixelBomb).mix(rgb{1, 1, 1}, 0.35), Broken: girder.mix(rgb{1, 1, 1}, 0.25), BrokenLight: girder.mul(0.8),
		Torso: rgb{0.16, 0.72, 0.82}, Scarf: lights[7], // the original's white and cyan
		Ambient: rgb{1.0, 0.94, 1.02},
		Motes:   rgb{1.0, 0.62, 0.30},
		Panel:   rgb{0.035, 0.036, 0.170}, PanelEdge: lights[4],
		Letters: rgb{0.86, 0.88, 1.0}, Digits: rgb{1, 1, 1}, Lives: lights[10],
	}
	h := &t.Hidden
	h.Girder, h.Ladder, h.Down, h.Bomb = hidden[pixelGirder], hidden[pixelLadder], hidden[pixelWavy], hidden[pixelBomb]
	return t
}

// updateTheme sees to the theme of what g shows. A colour shown in the
// backdrop's is hidden: it fades, in the colour it had.
func (k *Look) updateTheme(g *game.Game) {
	if g.Cartridge.Original {
		k.theme = junior
		return
	}
	shown := g.Screen.PixelColours
	unseen := func(c int) bool { return shown[c] <= 1 }
	blank := unseen(pixelGirder) && unseen(pixelLadder) // all of it, at once
	for c := range shown {
		want := 1.0
		if !unseen(c) {
			k.hues[c], want = shown[c], 0
		}
		h := &k.hidden[c]
		switch d := want - *h; {
		case !k.shown || blank || math.Abs(d) < 0.09:
			*h = want
		default:
			*h += math.Copysign(0.09, d)
		}
	}
	k.theme = headquarters(&k.hues, &k.hidden)
}

// jumpmanTitle is the title of the cartridge of Jumpman's levels, and
// jumpmanLevels how many of them have the modern look, from the first: all.
const (
	jumpmanTitle  = "JM LEVELS FAITHFUL"
	jumpmanLevels = 30
)

// showsJumpman reports whether g is at a level of Jumpman's that has the
// modern look, on the play screen (the level sliding in included).
func showsJumpman(g *game.Game) bool {
	s := &g.Screen
	return g.Cartridge.Title == jumpmanTitle && g.Level >= 1 && g.Level <= jumpmanLevels &&
		s.On && s.Mode == screen.Play && !s.UseTextNames && s.Pixels != nil && s.PixelColours != nil && s.Panel == nil
}
