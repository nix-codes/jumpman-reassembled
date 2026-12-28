package game

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"jumpman/internal/cartridge"
	"jumpman/internal/input"
	"jumpman/internal/psg"
	"jumpman/internal/scene"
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
// the picture on 163, the copyright line and "jumpman" on 456, the border's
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
				if _, ok := first[i]; !ok && at(p[0], p[1]) != blank && (i != name || n > 163) {
					first[i] = n
				}
			}
			if n >= 163 && n < 500 {
				if got, want := at(77, 92), int(fromHex(hues[(n-5)/8%8])); got != want {
					t.Fatalf("frame %d: the border is colour %d, want %d", n, got, want)
				}
			}
			if n == 10 && !m.Game.Sound.Playing() {
				t.Error("no tune")
			}
		}
		if first[logo] != 6 || first[girder] != 163 || first[sign] != 163 || first[credits] != 456 || first[name] != 456 {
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

// faithful is the faithful cartridge.
func faithful(t *testing.T) *cartridge.Cartridge {
	t.Helper()
	for _, c := range cartridge.Included() {
		if c.Title == "JM LEVELS FAITHFUL" {
			return c
		}
	}
	t.Fatal("no faithful cartridge")
	return nil
}

// TestTitleMoves: Jumpman on the title goes through the places and pictures of
// the original's, each on its frame (testdata/jm-title-moves.txt): he jumps in,
// climbs down, jumps under the sign, is lifted through it as it comes down, and
// dances on it. His Y there is 35 less than SprY.
func TestTitleMoves(t *testing.T) {
	b, err := os.ReadFile("testdata/jm-title-moves.txt")
	if err != nil {
		t.Fatal(err)
	}
	type place struct{ x, y, picture int }
	moves := map[int]place{}
	for _, line := range strings.Split(string(b), "\n")[1:] {
		var n int
		var p place
		if _, err := fmt.Sscanf(line, "%d %x %x %d", &n, &p.x, &p.y, &p.picture); err == nil {
			moves[n] = p
		}
	}
	m := startMenuGame(t, faithful(t))
	var want place
	for n := range 1662 {
		m.run(1)
		if p, ok := moves[n]; ok {
			want = p
		}
		if n < 165 { // his picture there is another; he's off the screen
			continue
		}
		j := &m.Game.Jumpman
		if got := (place{j.Atari.Clock + 0x30, int(j.Y) + 35, int(j.Atari.Picture)}); got != want {
			t.Fatalf("frame %d: he's at %02X, %02X, picture %d, want %02X, %02X, picture %d", n, got.x, got.y, got.picture, want.x, want.y, want.picture)
		}
	}
}

// TestTitleSilent: his moves on the title don't touch the tune: it sounds as it
// does without him.
func TestTitleSilent(t *testing.T) {
	c := *faithful(t)
	with, without := psg.NewPSG(), psg.NewPSG()
	a := Start(&c, with, new([2]input.Controller))
	defer a.Stop()
	still := c
	still.TitleScreen = nil
	for _, st := range c.TitleScreen {
		if st.Screen != nil || st.Sound != "" {
			still.TitleScreen = append(still.TitleScreen, st)
		}
		if st.Sound != "" {
			break
		}
	}
	still.TitleScreen = append(still.TitleScreen, scene.Step{Key: &scene.Key{}})
	b := Start(&still, without, new([2]input.Controller))
	defer b.Stop()
	for n := range 850 {
		frames(t, a, 1)
		frames(t, b, 1)
		if with.Registers() != without.Registers() {
			t.Fatalf("frame %d: the tune isn't as it is without him", n)
		}
	}
}

// TestScenePlayer: a pixels screen's player falls for standing on nothing
// unless held, is hidden by what's drawn when behind it, and a jolt and a lower
// step move what they stand on.
func TestScenePlayer(t *testing.T) {
	const floor = `{"screen": {"mode": "pixels", "backdrop": 4}},
		{"shapes": {"art": {"floor": {"pixels": ["222222", "222222"], "touch": ["2222"]}}, "draw": [{"shape": "floor", "x": 98, "y": 111, "count": 4, "dx": 6}]}},`
	player := func(more string) string {
		return `{"player": {"from": {"x": 108, "y": 100}, "speed": 3` + more + `, "input": [{"ticks": 999}]}}`
	}
	at := func(r *Runner) int { return int(r.Game.Jumpman.Y) }
	r, _ := keyScene(t, input.Controller{}, floor+player("")+`, {"wait": 30}, {"jolt": {"lines": 4, "frames": 3}}, {"wait": 30}, {"lower": {"x": 90, "y": 111, "width": 60, "height": 2, "by": 2, "times": 5, "frames": 9}}, {"key": {}}`)
	frames(t, r, 25)
	if at(r) != 100 {
		t.Errorf("on the floor he's at %d, want 100", at(r))
	}
	up, highest := 0, 100
	for range 35 {
		frames(t, r, 1)
		if r.Game.Screen.Up == 4 {
			up++
		}
		highest = min(highest, at(r))
	}
	if up != 3 || highest != 98 || at(r) != 100 {
		t.Errorf("the jolt shows for %d frames, lifts him to %d, and leaves him at %d; want 3, 98, 100", up, highest, at(r))
	}
	frames(t, r, 80)
	if at(r) != 110 {
		t.Errorf("the floor 10 lines lower, he's at %d, want 110", at(r))
	}

	const empty = `{"screen": {"mode": "pixels", "backdrop": 4}},`
	for _, held := range []bool{false, true} {
		more := ""
		if held {
			more = `, "held": true`
		}
		r, _ := keyScene(t, input.Controller{}, empty+player(more)+`, {"key": {}}`)
		frames(t, r, 40)
		if stays := at(r) == 100; stays != held {
			t.Errorf("held %v, on nothing he's at %d after 40 frames", held, at(r))
		}
	}

	seen := func(more string) (n int) {
		r, _ := keyScene(t, input.Controller{}, empty+`{"fill": {"x": 90, "y": 90, "width": 40, "height": 40, "colour": 13}},`+player(`, "held": true`+more)+`, {"key": {}}`)
		frames(t, r, 10)
		at := shot(r.Game)
		for y := 90; y < 130; y++ {
			for x := 90; x < 130; x++ {
				if at(x, y) != 13 {
					n++
				}
			}
		}
		return n
	}
	if front, behind := seen(""), seen(`, "behind": true`); front == 0 || behind != 0 {
		t.Errorf("%d of his pixels show in front of a block and %d behind it", front, behind)
	}
}

func fromHex(c byte) byte {
	if c <= '9' {
		return c - '0'
	}
	return c - 'A' + 10
}
