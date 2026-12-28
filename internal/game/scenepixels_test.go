package game

import (
	"testing"

	"jumpman/internal/cartridge"
	"jumpman/internal/input"
	"jumpman/internal/screen"
)

// shot is the colour the screen shows at each pixel.
func shot(g *Game) func(x, y int) int {
	pix := make([]byte, screen.Width*screen.Height*4)
	g.Screen.Render(pix)
	return func(x, y int) int {
		o := (y*screen.Width + x) * 4
		for c := 1; c < 16; c++ {
			if p := screen.Palette[c]; p.R == pix[o] && p.G == pix[o+1] && p.B == pix[o+2] {
				return c
			}
		}
		return -1
	}
}

// TestScenePixels: a pixels screen's steps draw at any pixel, below the play
// area too, and a hue shows what's drawn in it in turn; the menu after it has
// none of it.
func TestScenePixels(t *testing.T) {
	r, in := keyScene(t, input.Controller{}, `{"screen": {"mode": "pixels", "backdrop": 4}},
		{"hues": {"colour": "6", "shown": "AB", "frames": 5}},
		{"shapes": {"art": {"dot": {"pixels": ["62", ".2"]}}, "draw": [{"shape": "dot", "x": 11, "y": 21, "count": 2, "dx": 10}]}},
		{"fill": {"x": 3, "y": 174, "width": 2, "height": 4, "colour": 13}},
		{"print": {"x": 30, "y": 180, "advance": 6, "colour": 14, "chars": "LL"}},
		{"key": {"ticks": 0}}`)
	frames(t, r, 3)
	at := shot(r.Game)
	for _, p := range [][3]int{
		{11, 21, 10}, {12, 21, 2}, {11, 22, 4}, {21, 21, 10}, {22, 22, 2}, {31, 21, 4},
		{3, 173, 4}, {3, 174, 13}, {4, 177, 13}, {5, 177, 4}, {3, 178, 4},
		{30, 180, 14}, {34, 186, 14}, {35, 186, 4}, {36, 180, 14}, {40, 186, 14}, {42, 180, 4},
	} {
		if c := at(p[0], p[1]); c != p[2] {
			t.Errorf("pixel %d, %d is colour %d, want %d", p[0], p[1], c, p[2])
		}
	}
	seen := ""
	for range 20 {
		seen += string("0123456789AB"[shot(r.Game)(11, 21)])
		frames(t, r, 1)
	}
	if want := "AABBBBBAAAAABBBBBAAA"; seen != want { // from the 3rd frame on
		t.Errorf("the hue shows %s, want %s", seen, want)
	}
	in[0].Keys[1] = true
	frames(t, r, 5)
	if s := &r.Game.Screen; s.Pixels != nil || s.Panel != nil || s.PixelColours != nil {
		t.Error("the menu after the title has its pixels")
	}
}

// TestFaithfulTitle: the faithful cartridge alone has a title in pixels. Its
// parts come on the frames they do in Jumpman, measured there: the logo on 6,
// the picture on 159, the copyright line and "jumpman" on 453, the border's
// hue every 8 frames from 5 on. It stays, and a fire button goes to the menu.
func TestFaithfulTitle(t *testing.T) {
	found := false
	for _, c := range cartridge.Included() {
		if c.Title != "JM LEVELS FAITHFUL" {
			for _, sc := range append(c.TitleScreen, c.Ending...) {
				if sc.Screen != nil && sc.Screen.Mode == "pixels" {
					t.Errorf("%s has a scene in pixels", c.Title)
				}
			}
			continue
		}
		found = true
		m := startMenuGame(t, c)
		const logo, girder, sign, credits, name = 0, 1, 2, 3, 4
		places := [][2]int{logo: {103, 0}, girder: {14, 78}, sign: {100, 100}, credits: {26, 179}, name: {89, 100}}
		first := map[int]int{}
		hues := "D4FDAEC7"
		for n := range 1200 {
			m.run(1)
			at := shot(m.Game)
			for i, p := range places {
				blank := 1
				if i == name {
					blank = 14 // the sign's
				}
				if _, ok := first[i]; !ok && at(p[0], p[1]) != blank && (i != name || n > 159) {
					first[i] = n
				}
			}
			if n >= 159 {
				if got, want := at(77, 92), int(fromHex(hues[(n-5)/8%8])); got != want {
					t.Fatalf("frame %d: the border is colour %d, want %d", n, got, want)
				}
			}
			if n == 10 && !m.Game.Sound.Playing() {
				t.Error("no tune")
			}
		}
		if first[logo] != 6 || first[girder] != 159 || first[sign] != 159 || first[credits] != 453 || first[name] != 453 {
			t.Errorf("logo, girder, sign, copyright line, name first shown on %v", first)
		}
		m.press(func(c *input.Controller) { c.FireLeft = true })
		if m.Game.Screen.Panel != nil || m.Game.Screen.Pixels == nil {
			t.Error("fire doesn't go from the title to the cartridge's menu")
		}
	}
	if !found {
		t.Error("no faithful cartridge")
	}
}

func fromHex(c byte) byte {
	if c <= '9' {
		return c - '0'
	}
	return c - 'A' + 10
}
