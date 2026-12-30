package game

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"jumpman/internal/cartridge"
	"jumpman/internal/input"
	"jumpman/internal/psg"
	"jumpman/internal/scene"
	"jumpman/internal/screen"
	"jumpman/internal/soundset"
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
	for _, c := range append(cartridge.Included(), cartridge.JumpmanJunior) {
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

// TestTitleMarquee: the author's line is on the title from frame 671 to 861, as
// in Jumpman, and the marquee goes through the bottom line as there: its letters
// are the original's on its frames (testdata/jm-title-marquee.txt), 3 pixels to
// 2 clocks, the numbers and words in the hue the sign's border has. It takes 800
// frames, from 862, and leaves nothing behind.
func TestTitleMarquee(t *testing.T) {
	b, err := os.ReadFile("testdata/jm-title-marquee.txt")
	if err != nil {
		t.Fatal(err)
	}
	const letters, rows, clocks, yellow = 184, 7, 160, 10
	want := map[int][]string{}
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")[1:]
	for ; len(lines) > rows; lines = lines[rows+1:] {
		var n int
		fmt.Sscan(lines[0], &n)
		want[n] = lines[1 : rows+1]
	}
	if len(want) != 9 {
		t.Fatalf("%d frames to compare, want 9", len(want))
	}
	m := startMenuGame(t, faithful(t))
	var changes []int // the frames the line gets letters on, or loses them
	was := false
	for n := range 1700 {
		m.run(1)
		if n < 600 {
			continue
		}
		at := shot(m.Game)
		lit := false
		for y := letters; y < letters+rows; y++ {
			for x := range screen.Width {
				lit = lit || at(x, y) != 1
			}
		}
		if lit != was {
			changes = append(changes, n)
			was = lit
		}
		if want[n] == nil {
			continue
		}
		in := max(n-861, 0) // the clocks the marquee has moved
		hue := int(fromHex("D4FDAEC7"[(n-5)/8%8]))
		for y, row := range want[n] {
			for c := range clocks {
				col := c - clocks + in // of the text
				x := 248 - in*3/2 + (col*3+1)>>1
				if x < 8 {
					continue
				}
				shown := map[byte]int{'.': 1, 'a': yellow, 'w': hue}[row[c]]
				if got := at(x, letters+y); got != shown {
					t.Fatalf("frame %d, clock %d, row %d: pixel %d is colour %d, want %d", n, c, y, x, got, shown)
				}
			}
		}
	}
	if got := fmt.Sprint(changes); got != "[671 862 863 1651]" {
		t.Errorf("the bottom line changes between blank and not on %s", got)
	}
}

// TestDemoLevel: from frame 1662 he walks off the title and jumps onto the demo
// level, and plays it to his place at the top left; he and the level's two
// sprites are in the original's places, with its pictures, on its frames
// (testdata/jm-demo-moves.txt). FIRE shows for every other 30 frames, and the
// sprites' 4 sounds are heard where they are there.
func TestDemoLevel(t *testing.T) {
	b, err := os.ReadFile("testdata/jm-demo-moves.txt")
	if err != nil {
		t.Fatal(err)
	}
	type place struct{ x, y, picture int }
	moves := map[int][3]place{}
	for _, line := range strings.Split(string(b), "\n")[1:] {
		var n int
		var p [3]place
		if _, err := fmt.Sscanf(line, "%d %x %x %d %x %x %d %x %x %d", &n, &p[0].x, &p[0].y, &p[0].picture,
			&p[1].x, &p[1].y, &p[1].picture, &p[2].x, &p[2].y, &p[2].picture); err == nil {
			moves[n] = p
		}
	}
	if len(moves) < 600 {
		t.Fatalf("%d moves to compare", len(moves))
	}
	c := *faithful(t)
	set := *c.SoundSet
	set.Events = maps.Clone(set.Events)
	c.SoundSet = &set
	n := 0
	var heard []string
	for _, name := range []string{"title-fall", "bullet", "title-anim-2", "title-anim-1"} {
		play := set.Events[name]
		set.Events[name] = func(c soundset.Context) {
			if n > 0 {
				heard = append(heard, fmt.Sprint(name, " ", n))
			}
			play(c)
		}
	}
	m := startMenuGame(t, &c)
	defer m.Stop()
	// shown is how a sprite of the original's at SprX x, SprY y is here.
	shown := func(p place, colour byte) screen.Sprite {
		s := screen.Sprite{Y: byte(p.y - 35), Pattern: byte(0xC0 + 4*(p.picture-1)), Colour: colour}
		placeSprite(&s, (3*(p.x-0x30)+1)>>1+8)
		return s
	}
	var want [3]place
	for ; n < 2998; n++ {
		m.run(1)
		if n < 1662 {
			continue
		}
		if p, ok := moves[n]; ok {
			want = p
		}
		j := &m.Game.Jumpman
		// Landing on a rope on the tick that loads an input, he keeps the jump's
		// picture for its 2 frames there: JoyDX has the last one's way still.
		turning := n == 2178 || n == 2179
		if got := (place{j.Atari.Clock + 0x30, int(j.Y + 35), int(j.Atari.Picture)}); got != want[0] && !(turning && got.x == want[0].x && got.y == want[0].y) {
			t.Fatalf("frame %d: he's at %02X, %02X, picture %d, want %02X, %02X, picture %d", n, got.x, got.y, got.picture, want[0].x, want[0].y, want[0].picture)
		}
		for i, p := range want[1:] {
			colour := byte(12) // the climber's, $C6
			switch {
			case i == 0 && n >= 2758: // $CA
				colour = 3
			case i == 1 && n >= 2758: // $55
				colour = 13
			case i == 1 || n >= 2668: // $2A, $1A
				colour = 10
			}
			got := m.Game.SpriteAttrs[scene.FirstPathSprite+i]
			onList := slices.Contains(m.Game.SpriteList(), byte(scene.FirstPathSprite+i))
			if p.picture == 0 {
				if onList && got.Colour&0x0F != 0 {
					t.Fatalf("frame %d: sprite %d is seen, before its place", n, i+3)
				}
				continue
			}
			if s := shown(p, colour); !onList || got != s && (got.Y != hiddenY || s.Y != hiddenY) {
				t.Fatalf("frame %d: sprite %d is %v (on the list: %v), want %v: %02X, %02X, picture %d", n, i+3, got, onList, s, p.x, p.y, p.picture)
			}
		}
		if n < 1735 {
			continue
		}
		// The screen: black from 1735, the text from 1774, the level from 1775.
		at := shot(m.Game)
		wantFire := 1
		if n >= 1774 && (n-1774)/30%2 == 0 {
			if wantFire = 10; n < 1804 {
				wantFire = 9
			}
		}
		if fire := at(107, 184); fire != wantFire {
			t.Fatalf("frame %d: FIRE is colour %d, want %d", n, fire, wantFire)
		}
		seen := 0 // his pixels, white and light blue, in the box his sprites take
		for y := max(j.signedY(), 0); y < j.signedY()+16; y++ {
			for x := max(atariX(j.Atari.Clock)-2, 0); x < atariX(j.Atari.Clock)+16 && x < screen.Width; x++ {
				if c := at(x, y); c == 15 || c == 7 {
					seen++
				}
			}
		}
		if seen < 12 && j.signedY() >= 0 { // his last jump goes over the top
			t.Fatalf("frame %d: %d of his pixels are seen", n, seen)
		}
		if push, girder := at(35, 176), at(20, 168); (push == 12) != (n >= 1774) || (girder == 4) != (n >= 1775) {
			t.Fatalf("frame %d: the text is colour %d, the bottom girder %d", n, push, girder)
		}
	}
	m.run(1)
	if j := &m.Game.Jumpman; j.Atari.Clock+0x30 != 92 || int(j.Y)+35 != 38 {
		t.Errorf("on frame 2998 he's at %d, %d, want 92, 38", j.Atari.Clock+0x30, int(j.Y)+35)
	}
	m.run(2) // to the high scores
	if j := &m.Game.Jumpman; j.Atari.Clock+0x30 != 92 || int(j.Y)+35 != 38 {
		t.Errorf("he doesn't stay there: %d, %d", j.Atari.Clock+0x30, int(j.Y)+35)
	}
	if got, want := fmt.Sprint(heard), "[title-fall 1780 bullet 2082 bullet 2404 title-anim-2 2668 title-anim-1 2758]"; got != want {
		t.Errorf("heard %s, want %s", got, want)
	}
}

// TestSceneTicker: a ticker step moves its text through its window alone, each
// part in its colour, for as many frames as it takes to come in, and a letters
// print is as wide as the letters.
func TestSceneTicker(t *testing.T) {
	r, _ := keyScene(t, input.Controller{}, `{"screen": {"mode": "pixels", "backdrop": 4}},
		{"letters": {"A": ["###.", "#..."], "B": [".#..", "####"]}},
		{"print": {"x": 100, "y": 20, "letters": true, "colour": 5, "chars": "A B"}},
		{"wait": 2},
		{"fill": {"x": 9, "y": 180, "width": 8, "height": 2, "colour": 13}},
		{"ticker": {"x": 10, "y": 180, "width": 6, "dx": 3, "frames": 2, "text": [{"chars": "A", "colour": 6}, {"chars": "B ", "colour": 7}]}},
		{"fill": {"x": 0, "y": 0, "width": 1, "height": 1, "colour": 9}}, {"key": {}}`)
	line := func(x, y, n int) (s string) {
		at := shot(r.Game)
		for i := range n {
			s += string("0123456789ABCDEF"[at(x+i, y)])
		}
		return s
	}
	var seen []string
	for range 30 {
		frames(t, r, 1)
		if line(0, 0, 1) == "9" {
			break
		}
		if s := line(9, 180, 8); s[0] == 'D' {
			seen = append(seen, s)
		}
	}
	want := "D444446D D444666D D446664D D666447D"
	if got := strings.Join(seen[:min(4, len(seen))], " "); got != want {
		t.Errorf("the ticker shows %s, want %s", got, want)
	}
	if len(seen) != 8 { // 12 pixels, 3 every 2 frames
		t.Errorf("the ticker takes %d frames, want 8", len(seen))
	}
	if a, b := line(100, 20, 12), line(100, 21, 12); a != "555444444544" || b != "544444445555" {
		t.Errorf("the letters are %s, %s", a, b)
	}
}
