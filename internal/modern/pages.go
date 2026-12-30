package modern

import (
	"math"
	"math/rand/v2"
	"strings"

	"jumpman/internal/data"
	"jumpman/internal/game"
	"jumpman/internal/screen"
)

// The screens that aren't levels: Junior's title, its menu, GET READY, the
// scores and the ending, and Jumpman's menu. What's written is read from the
// screen, and stands where the original has it or near by, on boards in neon
// frames. Jumpman's other screens are title.go's, over.go's and win.go's.

type page struct {
	*game.Page
	Age     int // frames
	Names   screen.Names
	Heat    [len(screen.Names{})]float64 // how new each character is, 1 to 0
	Players game.Players
	Men     [4]figure
	Seen    float64 // how much of the title's man shows, 0 to 1
	Cursor  int     // the character the box is round, in the high scores, or -1
	Hue     rgb     // the menu's cycling colour, moving smoothly
	Bar     float64 // where the menu's bar is, moving smoothly
}

var (
	pageText   = rgb{0.80, 0.93, 1.0}
	pageFrame  = rgb{0.16, 0.62, 0.78}
	pageAnswer = rgb{1.0, 0.76, 0.24}
	white      = rgb{1, 1, 1}
	// playerGlow is each player's colour, as GET READY's screens have them.
	playerGlow = [4]rgb{{0.32, 0.50, 1.0}, {0.18, 0.95, 0.36}, {1.0, 0.30, 0.20}, {0.96, 0.32, 0.86}}
)

// titlePrompt is what Junior's title asks for.
const titlePrompt = "PRESS ENTER TO START"

// keysHelp is what the menu says of the keys during play, in place of the
// original's 0, * and #, its keypad's (cmd/jumpman has them all).
var keysHelp = [...]struct{ Key, Does string }{
	{"PAUSE", "PAUSE ACTION"},
	{"BACKSPACE", "SELECTION MENU"},
	{"ESCAPE", "CHOOSE A GAME"},
}

// overHelp is what the high scores say once the game is over, as well.
var overHelp = [2]string{"PRESS ENTER TO PLAY AGAIN", "BACKSPACE FOR SELECTION MENU"}

// pauseHelp is the panel's line in a pause, as long as the original's, which asks
// for an 8.
const pauseHelp = "PAUSED: PRESS PAUSE TO GO ON"

// withPauseHelp is names, with pauseHelp in the place of the original's line.
func withPauseHelp(names *screen.Names) *screen.Names {
	t := data.PauseText[0]
	if at := t.Pos(); string(names[at:][:len(t.Chars)]) == t.Chars {
		n := *names
		copy(n[at:], pauseHelp)
		return &n
	}
	return names
}

// The title's sign, which he runs along.
const (
	juniorSignLeft, juniorSignTop      = 57, 96
	juniorSignRight, juniorSignBottom  = 199, 119
	getReadyFrames                     = 180
	endingBase, endingLeft, endingWide = 184, 80, 96 // the girder below the play area
	endingFloor                        = 128         // the one he dances on
	endingText                         = 7           // the text's column
)

// showsPage reports whether g is at one of those screens, of a cartridge that
// has the modern look.
func showsPage(g *game.Game) bool {
	return g.Page() != nil && g.Screen.On && (g.Cartridge.ModernJunior() || isJumpman(g.Cartridge))
}

// plainHeadquarters is Jumpman's theme with every colour as it is.
func plainHeadquarters() theme {
	var hues [16]byte
	for i := range hues {
		hues[i] = byte(i)
	}
	return headquarters(&hues, new([16]float64))
}

// startPage goes to a screen without a level, in theme t.
func (k *Look) startPage(t theme) {
	k.restart()
	k.theme = t
	k.fx.theme = &k.theme
	k.level, k.figure = new(level), figure{}
	k.bullet, k.hurt, k.dark, k.wind = bullets{}, 0, false, point{}
	k.win, k.over, k.title, k.page, k.carts = nil, nil, nil, nil, nil
	k.shown, k.power, k.calm = true, 1, 0.5
}

// updatePage is Update there.
func (k *Look) updatePage(g *game.Game) {
	p := k.page
	if p == nil || p.Page != g.Page() {
		t := junior
		if !g.Cartridge.ModernJunior() {
			t = plainHeadquarters()
		}
		k.startPage(t)
		p = &page{Page: g.Page(), Names: *g.Screen.Names(), Hue: lights[5], Bar: -1}
		k.page = p
		if p.Kind == game.EndingPage {
			k.startEnding()
		}
	}
	p.Age++
	p.Players = g.Players
	for i, n := range g.Screen.Names() {
		p.Heat[i] *= 0.94
		if n != p.Names[i] {
			p.Names[i], p.Heat[i] = n, 1
		}
	}
	switch p.Kind {
	case game.TitlePage:
		k.updateJuniorTitle(g)
	case game.MenuPage:
		p.updateMenu(k)
	case game.GetReadyPage:
		n := p.ready()
		for i := range p.Players.Count {
			p.stand(k, int(i), readyMan(int(p.Players.Count), int(i)), int(i) == n, 0.2, 1)
		}
	case game.HighScoresPage:
		p.updateScores(k, &g.Screen)
	case game.EndingPage:
		k.updateEnding(g)
	case game.GameMenuPage:
		p.Hue = p.Hue.mix(lights[p.Page.Hue&0x0F], 0.25)
		for i, x := range [4]float64{66, 53, 190, 203} { // to the heading, from both sides
			p.stand(k, i, point{x, 29}, true, 0.2, 1-2*float64(i/2))
		}
		if p.Picked >= 0 {
			if p.Bar < 0 {
				p.Bar = float64(p.Picked)
			}
			p.Bar += (float64(p.Picked) - p.Bar) * 0.3
		}
	case game.PlayersPage:
		for i := range p.Men {
			p.stand(k, i, playersMan(i), false, 0, 1)
		}
	}
	k.fx.update(k.level, k.wind)
	k.updateMotes()
}

// stand has man i at at, running on the spot, rate a frame, or standing.
func (p *page) stand(k *Look, i int, at point, runs bool, rate, face float64) {
	f := &p.Men[i]
	if !f.Shown {
		*f = manAt(at, face)
	}
	f.Pose = standing
	wind := point{}
	if runs {
		f.Pose, wind = running, point{-1.2 * face, 0}
		f.Phase -= rate
	}
	f.Joints = f.Joints.lerp(jointsOf(f.Pose, f.Phase, k.time+float64(i)*0.7, 0), 0.4)
	f.moveScarf(k.time+float64(i), wind)
}

// manAt is a man who isn't the game's, his feet at at.
func manAt(at point, face float64) figure {
	f := figure{Shown: true, At: at, Facing: face, facing: face, Pose: standing, Appear: 1, Seen: 1}
	f.Joints = jointsOf(standing, 0, 0, 0)
	for j := range f.Scarf {
		f.Scarf[j] = at.add(point{-face * float64(j), -7})
	}
	f.scarf = f.Scarf
	return f
}

// drawMan draws f, seen as much as that.
func (k *Look) drawMan(front, shine canvas, f figure, seen float64) {
	if !f.Shown {
		return
	}
	was := k.figure // drawFigure draws k.figure
	k.figure = f
	if seen >= 1 {
		k.drawFigure(front, shine)
	} else {
		k.drawFaded(front, shine, seen)
	}
	k.figure = was
}

// row is what's written on row n of the screen, from column from on, its
// spaces at the end left out.
func (p *page) row(n, from int) string {
	b := append([]byte(nil), p.Names[n*columns+from:(n+1)*columns]...)
	for i, c := range b {
		switch {
		case c == 0x1D:
			b[i] = 0xA9 // the copyright sign
		case c < ' ' || c >= data.FirstTile && c < 'a' || c > 'z':
			b[i] = ' '
		}
	}
	return strings.TrimRight(string(b), " ")
}

// text writes s with its middle at at. Small letters are small capitals, as in
// the original's font.
func (k *Look) text(c canvas, s string, at point, cell, size float64, col rgb) error {
	x := at.X - cell*float64(len(s))/2
	return k.textFrom(c, s, point{x, at.Y}, cell, size, col)
}

// textFrom writes s from at.X on, its middle at at.Y.
func (k *Look) textFrom(c canvas, s string, at point, cell, size float64, col rgb) error {
	for i := range len(s) {
		ch, high, y := s[i:i+1], size, at.Y
		if ch == "," || ch == "." { // write has everything's middle at y
			y += size * 0.3
		}
		if ch[0] >= 'a' && ch[0] <= 'z' {
			ch, high = strings.ToUpper(ch), size*0.86
		}
		if err := k.write(c, ch, at.X+cell*float64(i), y, cell, high, col); err != nil {
			return err
		}
	}
	return nil
}

// key draws a key of the keypad, with ch on it, its middle at at.
func (k *Look) key(front, shine canvas, ch string, at point, half float64, c rgb, bright float64) error {
	const cut = 1.2
	x0, y0, x1, y1 := at.X-half, at.Y-half, at.X+half, at.Y+half
	ps := []point{{x0 + cut, y0}, {x1 - cut, y0}, {x1, y0 + cut}, {x1, y1 - cut}, {x1 - cut, y1}, {x0 + cut, y1}, {x0, y1 - cut}, {x0, y0 + cut}}
	front.polygon(ps, steel.mul(0.9).opaque())
	shine.path(append(ps, ps[0], ps[1]), 0.4, c.mul(0.75*bright).opaque())
	k.glows.round(shine, at, half*2.2, c.mul(0.18*bright))
	return k.write(shine, ch, at.X-half, at.Y, 2*half, half*1.75, c.mix(white, 0.25).mul(bright))
}

// on is how brightly the neon shines, which has just come on.
func (p *page) on() float64 {
	on := min(1, float64(p.Age)/24)
	return on * (1 - 0.35*(1-on)*(1+math.Sin(float64(p.Age)*1.3)))
}

func (k *Look) drawPage(front, shine canvas) error {
	var err error
	switch p := k.page; p.Kind {
	case game.TitlePage:
		err = k.drawJuniorTitle(front, shine)
	case game.MenuPage:
		err = k.drawMenu(front, shine)
	case game.GetReadyPage:
		err = k.drawReady(front, shine)
	case game.TotalScorePage:
		err = k.drawTotal(front, shine)
	case game.HighScoresPage:
		err = k.drawScores(front, shine)
	case game.EndingPage:
		err = k.drawEnding(front, shine)
	case game.GameMenuPage:
		err = k.drawGameMenu(front, shine)
	case game.PlayersPage:
		err = k.drawPlayers(front, shine)
	}
	k.drawMotes(shine)
	k.drawParticles(shine)
	k.glows.draw(shine, k.glow)
	return err
}

// updateJuniorTitle has him run along the sign, as the game does: each time
// from its left end.
func (k *Look) updateJuniorTitle(g *game.Game) {
	p, f := k.page, &k.figure
	was := f.Shown
	f.update(g, k.time, point{})
	if !f.Shown {
		p.Seen = 0
		return
	}
	if f.Moved || !was {
		p.Seen = 0
		k.fx.flash(f.At.add(point{0, -5}), beamGlow, 60, 20)
		if f.Moved {
			k.fx.sparks(f.From.add(point{0, -5}), 16, k.theme.Torso, 0.7)
		}
	}
	p.Seen = min(1, p.Seen+0.07)
	if f.Pose == running {
		if s := int(math.Floor(-f.Phase / math.Pi)); s != k.step {
			k.step = s
			k.fx.dust(f.At, 1)
		}
	}
}

func (k *Look) drawJuniorTitle(front, shine canvas) error {
	p := k.page
	on := p.on()

	// The lettering: metal, in neon along its edges, a glint running over it.
	yellow := rgb{1.0, 0.70, 0.16}
	k.glows.spot(shine, point{112, 36}, point{100, 0}, 44, yellow.mul(0.13*on))
	k.glows.draw(shine, k.glow)
	front.shape(logo(), yellow.mix(steel, 0.25).mul(0.62).opaque())
	shine.shape(logo(), yellow.mul(0.13*on).opaque())
	for _, ps := range logo() {
		closed := append(ps[:len(ps):len(ps)], ps[0], ps[1])
		shine.path(closed, 0.8, yellow.mul(0.72*on).opaque())
		shine.path(closed, 0.3, yellow.mix(white, 0.6).mul(0.8*on).opaque())
		glint := math.Mod(k.time*70, 420) - 60
		for i := range closed[1:] {
			a, b := closed[i], closed[i+1]
			n := max(1, int(b.sub(a).len()/2))
			for j := range n {
				q := a.lerp(b, (float64(j)+0.5)/float64(n))
				if d := math.Abs(q.X + q.Y*0.5 - glint); d < 9 {
					k.glows.round(shine, q, 2.2, white.mul(0.7*(1-d/9)*on))
				}
			}
		}
	}
	k.glows.draw(shine, k.glow)
	if err := k.text(shine, "TM", point{200, 46}, 4.2, 5, yellow.mul(0.7*on)); err != nil {
		return err
	}
	if err := k.text(shine, strings.TrimSpace(p.row(9, 0)), point{128, 77}, 8, 8.5, pageText.mul(0.8*on)); err != nil {
		return err
	}

	// The sign, a girder on its top that he runs along.
	const x0, y0, x1, y1 = juniorSignLeft, juniorSignTop, juniorSignRight, juniorSignBottom
	t := &k.theme
	mid := point{(x0 + x1) / 2, (y0 + y1) / 2}
	front.polygon([]point{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}}, rgb{0.016, 0.022, 0.040}.alpha(0.94))
	k.glows.spot(shine, mid, point{84, 0}, 17, girderGlow.mul(0.16*on))
	frame := func(in, wide float64, c rgb) {
		shine.path([]point{{x0 + in, y0 + in}, {x1 - in, y0 + in}, {x1 - in, y1 - in}, {x0 + in, y1 - in}, {x0 + in, y0 + in}, {x1 - in, y0 + in}}, wide, c.opaque())
	}
	front.path([]point{{x0, y0 + 0.9}, {x1, y0 + 0.9}, {x1, y1}, {x0, y1}, {x0, y0 + 0.9}}, 1.8, t.Beam.mul(1.4).opaque())
	frame(0.4, 0.7, girderGlow.mul(0.85*on))
	frame(3, 0.45, ladderGlow.mul(0.9*on))
	name := strings.TrimSpace(p.row(13, 0))
	if err := k.text(shine, name, mid.add(point{0, 0.6}), 9.2, 12.5, girderGlow.mix(white, 0.45).mul(on)); err != nil {
		return err
	}
	k.drawMan(front, shine, k.figure, p.Seen)

	for i, row := range []int{17, 18} {
		s := strings.TrimSpace(p.row(row, 0))
		who := strings.Index(s, ":") + 1
		at := point{128 - 6.6*float64(len(s))/2, 137 + 10.5*float64(i)}
		if err := k.textFrom(shine, s[:who], at, 6.6, 7.4, hudLetters.mul(0.85*on)); err != nil {
			return err
		}
		if err := k.textFrom(shine, s[who:], at.add(point{6.6 * float64(who), 0}), 6.6, 7.4, pageText.mul(on)); err != nil {
			return err
		}
	}
	if err := k.text(shine, strings.TrimSpace(p.row(21, 0)), point{128, 167}, 6.2, 6.8, hudLetters.mul(0.65*on)); err != nil {
		return err
	}
	// The original says PRESS # TO START GAME, a key of its keypad's. On a
	// keyboard it's Enter (cmd/jumpman).
	pulse := 0.72 + 0.28*math.Sin(k.time*3.4)
	return k.text(shine, titlePrompt, point{128, 182}, 7.4, 8.2, pageAnswer.mul(pulse*on))
}

// The menu's lines: the number of players, then each one's speed.
var menuRows = [...]int{3, 6, 8, 10, 12}

func menuY(i int) float64 {
	if i == 0 {
		return 30
	}
	return 38 + 17*float64(i)
}

// asked is the menu's line i: the question, and the answer, 0 if there's none
// yet. The question is empty if it hasn't been asked.
func (p *page) asked(i int) (question string, answer byte) {
	s := strings.TrimSpace(p.row(menuRows[i], 0))
	n := strings.IndexByte(s, '?')
	if n < 0 {
		return "", 0
	}
	if n+1 < len(s) {
		answer = s[n+1]
	}
	return strings.TrimSpace(s[:n]), answer
}

// updateMenu has a man for each player: he runs at the speed picked for him.
func (p *page) updateMenu(k *Look) {
	for i := range p.Men {
		q, a := p.asked(i + 1)
		if q == "" {
			p.Men[i] = figure{}
			continue
		}
		at := point{31, menuY(i+1) + 4.8}
		if !p.Men[i].Shown {
			k.fx.flash(at.add(point{0, -5}), playerGlow[i], 50, 24)
			k.fx.sparks(at.add(point{0, -5}), 14, playerGlow[i], 0.7)
		}
		rate := 0.0
		if a != 0 { // 1 is the fastest
			rate = 0.62 / (0.7 + 0.42*float64(a-'0'))
		}
		p.stand(k, i, at, a != 0, rate, 1)
	}
}

func (k *Look) drawMenu(front, shine canvas) error {
	p := k.page
	on := p.on()
	k.board(front, shine, 14, 13, 242, 120, pageFrame.mul(on))
	k.board(front, shine, 14, 131, 242, 187, pageFrame.mul(0.7*on))
	shine.line(point{22, 42}, point{234, 42}, 0.3, pageFrame.mul(0.4*on).opaque())
	for i := range menuRows {
		q, a := p.asked(i)
		if q == "" {
			continue
		}
		y, x, c := menuY(i), 44.0, pageText
		if i == 0 {
			x = 26
		} else {
			c = playerGlow[i-1].mix(white, 0.55)
			k.glows.spot(shine, point{31, y + 5}, point{9, 0}, 2, playerGlow[i-1].mul(0.45))
			shine.line(point{23, y + 5.3}, point{39, y + 5.3}, 0.5, playerGlow[i-1].mul(0.8).opaque())
			k.drawMan(front, shine, p.Men[i-1], 1)
			if a != 0 { // the ground goes by under him
				run := math.Mod(-p.Men[i-1].Phase*2, 4)
				for j := range 4 {
					at := 38 - math.Mod(run+4*float64(j), 16)
					shine.line(point{at, y + 6.8}, point{at + 1.2, y + 6.8}, 0.4, playerGlow[i-1].mul(0.5).opaque())
				}
			}
		}
		if err := k.textFrom(shine, q, point{x, y}, 7.5, 8.4, c.mul(0.95*on)); err != nil {
			return err
		}
		// The answer, or where it goes.
		const box = 222
		if a == 0 {
			blink := 0.5 + 0.5*math.Sin(k.time*7)
			shine.line(point{box - 4, y + 4}, point{box + 4, y + 4}, 0.9, pageAnswer.mul(0.25+0.75*blink).opaque())
			k.glows.round(shine, point{box, y + 1}, 9, pageAnswer.mul(0.10+0.12*blink))
			continue
		}
		cell := menuRows[i]*columns + strings.IndexByte(p.row(menuRows[i], 0), '?') + 1
		if err := k.key(front, shine, string(rune(a)), point{box, y}, 5.4, pageAnswer, 1+0.8*p.Heat[cell]); err != nil {
			return err
		}
		k.glows.round(shine, point{box, y}, 18, pageAnswer.mul(0.7*p.Heat[cell]))
	}
	if err := k.textFrom(shine, strings.TrimSpace(p.row(19, 0)), point{26, 141}, 7.1, 7.8, hudLetters.mul(on)); err != nil {
		return err
	}
	for i, h := range keysHelp {
		y := 154 + 12.2*float64(i)
		if err := k.textFrom(shine, h.Key, point{38, y}, 7.1, 7.6, pageAnswer.mul(0.9*on)); err != nil {
			return err
		}
		if err := k.textFrom(shine, h.Does, point{112, y}, 7.1, 7.6, pageText.mul(0.8*on)); err != nil {
			return err
		}
	}
	return nil
}

// ready is the player, from 0, whose turn GET READY says it is.
func (p *page) ready() int {
	s := p.row(11, 0)
	n := strings.IndexByte(s, '#')
	if n < 0 || n+1 >= len(s) || s[n+1] < '1' || s[n+1] > '4' {
		return 0
	}
	return int(s[n+1] - '1')
}

// readyMan is where man i of count stands.
func readyMan(count, i int) point {
	return point{128 + 30*(float64(i)-float64(count-1)/2), 142}
}

func (k *Look) drawReady(front, shine canvas) error {
	p := k.page
	n, on := p.ready(), p.on()
	c := playerGlow[n]
	k.board(front, shine, 34, 50, 222, 156, c.mul(on))
	k.glows.spot(shine, point{128, 82}, point{100, 0}, 34, c.mul(0.16*on))
	s := strings.TrimSpace(p.row(11, 0))
	who, what, _ := strings.Cut(s, " GET")
	if err := k.text(shine, who, point{128, 70}, 11, 13.5, c.mix(white, 0.35).mul(on)); err != nil {
		return err
	}
	pulse := 0.82 + 0.18*math.Sin(k.time*8)
	if err := k.text(shine, "GET"+what, point{128, 95}, 13.5, 18, c.mix(white, 0.65).mul(on*pulse)); err != nil {
		return err
	}
	// How long till it starts.
	left := max(0, 1-float64(p.Age)/getReadyFrames)
	shine.line(point{48, 113}, point{208, 113}, 0.5, c.mul(0.2).opaque())
	if left > 0 {
		shine.line(point{128 - 80*left, 113}, point{128 + 80*left, 113}, 0.9, c.mix(white, 0.3).mul(0.9*on).opaque())
		k.glows.spot(shine, point{128, 113}, point{90 * left, 0}, 4, c.mul(0.3*on))
	}
	for i := range int(p.Players.Count) {
		if p.Players.All[i].Lives == 0 {
			continue
		}
		at, turn := readyMan(int(p.Players.Count), i), 0.35
		if i == n {
			turn = 1
			k.glows.spot(shine, at.add(point{0, -9}), point{0, 20}, 9, playerGlow[i].mul(0.22*on)) // his spotlight
		}
		k.glows.spot(shine, at, point{11, 0}, 2.2, playerGlow[i].mul(0.6*turn*on))
		shine.line(at.add(point{-8, 0.5}), at.add(point{8, 0.5}), 0.5, playerGlow[i].mul(0.9*turn*on).opaque())
		k.drawMan(front, shine, p.Men[i], turn)
	}
	return nil
}

func (k *Look) drawTotal(front, shine canvas) error {
	p := k.page
	on := p.on()
	const y = 92
	k.board(front, shine, 18, y-17, 238, y+17, girderGlow.mul(on))
	words, points, _ := strings.Cut(strings.TrimSpace(p.row(11, 0)), ":")
	points = strings.TrimSpace(points)
	k.glows.spot(shine, point{82, y}, point{70, 0}, 15, girderGlow.mul(0.14*on))
	k.glows.spot(shine, point{198, y}, point{50, 0}, 17, pageAnswer.mul(0.20*on))
	if err := k.textFrom(shine, words, point{28, y}, 10.2, 13, girderGlow.mix(white, 0.45).mul(on)); err != nil {
		return err
	}
	const cell = 12.5
	return k.textFrom(shine, points, point{230 - cell*float64(len(points)), y}, cell, 17.5, pageAnswer.mix(white, 0.25).mul(on))
}

// The high scores' lines, where the original has them, and what's in them, by
// the columns: "nn. ABC 123456", and the arrow at the new one.
const (
	scoresFirst  = 2
	scoresLines  = 20
	scoresRank   = 9
	scoresName   = 13
	scoresPoints = 17
	scoresArrow  = 24
	arrowTile    = 0x62
)

func scoresY(i int) float64 { return float64(scoresFirst+i)*8 + 4 }

// added is the new line, or -1.
func (p *page) added() int {
	for i := range scoresLines {
		if p.Names[(scoresFirst+i)*columns+scoresArrow] == arrowTile {
			return i
		}
	}
	return -1
}

func (p *page) updateScores(k *Look, s *screen.Screen) {
	p.Cursor = -1
	if a := s.Sprites[0]; a.Y != screen.SpriteListEnd { // the box round a letter
		p.Cursor = (int(a.Y)+5)/8*columns + (int(a.X)+4)/8
	}
	if n := p.added(); n >= 0 {
		at := point{206, scoresY(n) + 4.2}.mul(1 / topsMan)
		if !p.Men[0].Shown {
			k.fx.flash(point{128, scoresY(n)}, pageAnswer, 90, 30)
		}
		p.stand(k, 0, at, true, 0.21, -1)
		if p.Cursor < 0 && p.Age > 60 && p.Age%30 == 0 { // it's done
			k.fx.firework(point{between(20, screen.Width-20), between(14, 160)}, playerGlow[rand.IntN(4)])
		}
	}
}

func (k *Look) drawScores(front, shine canvas) error {
	p := k.page
	on := p.on()
	k.drawParticles(shine) // the fireworks are behind the board
	k.glows.draw(shine, k.glow)
	const x0, y0, x1, y1 = 40, 14.5, 216, 177.5
	shine.polygon([]point{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}}, rgb{}.alpha(0.75))
	k.board(front, shine, x0, y0, x1, y1, pageFrame.mul(on))
	head := strings.Trim(p.row(0, 0), "* ")
	pink := playerGlow[3]
	k.glows.spot(shine, point{128, 7}, point{80, 0}, 8, pink.mul(0.22*on))
	if err := k.text(shine, head, point{128, 7.3}, 9.4, 10.6, pink.mix(white, 0.4).mul(on)); err != nil {
		return err
	}
	for i := range 3 { // the original's three stars a side
		for _, side := range []float64{-1, 1} {
			at := point{128 + side*(62+8*float64(i)), 7}
			b := 0.45 + 0.55*math.Pow(0.5+0.5*math.Sin(k.time*5-float64(i)*1.1), 2)
			for n := range 3 {
				sin, cos := math.Sincos(float64(n)*math.Pi/3 + k.time*0.6*side)
				d := point{cos, sin}.mul(2.3)
				shine.line(at.sub(d), at.add(d), 0.7, pink.mix(white, 0.3).mul(b*on).opaque())
			}
		}
	}

	added := p.added()
	for i := range scoresLines {
		row := (scoresFirst + i) * columns
		if p.Names[row+scoresRank+2] != '.' {
			break
		}
		y := scoresY(i)
		if i == added {
			pulse := 0.75 + 0.25*math.Sin(k.time*4)
			k.glows.spot(shine, point{124, y}, point{84, 0}, 6.5, pageAnswer.mul(0.20*pulse))
			shine.line(point{50, y + 4}, point{194, y + 4}, 0.25, pageAnswer.mul(0.6*pulse).opaque())
		}
		if err := k.drawScore(shine, row, y); err != nil {
			return err
		}
		if i == added {
			k.drawMan(canvas{img: front.img, scale: front.scale * topsMan}, canvas{img: shine.img, scale: shine.scale * topsMan}, p.Men[0], 1)
		}
	}
	for i, row := range []int{22, 23} {
		s := strings.TrimSpace(p.row(row, 0))
		if p.Over {
			s = overHelp[i]
		}
		if err := k.text(shine, s, point{128, 182.6 + 6.6*float64(i)}, 5.6, 6.2, hudLetters.mul(0.85*on)); err != nil {
			return err
		}
	}
	return nil
}

// drawScore draws the line of the table that's on the screen from place row on.
func (k *Look) drawScore(shine canvas, row int, y float64) error {
	p := k.page
	const cell, size = 7.6, 8.4
	put := func(i int, x float64, c rgb) error {
		y := y
		if p.Names[row+i] == '.' {
			y += 2.8
		}
		if ch := p.Names[row+i]; ch > ' ' && ch < data.FirstTile {
			return k.write(shine, string(rune(ch)), x, y, cell, size, c.mul(1+0.7*p.Heat[row+i]))
		}
		return nil
	}
	for i := scoresRank; i < scoresName; i++ {
		if err := put(i, 52+cell*float64(i-scoresRank), hudLetters.mul(0.85)); err != nil {
			return err
		}
	}
	for i := scoresName; i < scoresName+3; i++ {
		x := 88 + 9*float64(i-scoresName)
		c := pageText
		if row+i == p.Cursor { // here
			c = pageAnswer.mix(white, 0.3)
			blink := 0.55 + 0.45*math.Sin(k.time*9)
			shine.path([]point{{x - 0.4, y - 4}, {x + cell + 0.4, y - 4}, {x + cell + 0.4, y + 4}, {x - 0.4, y + 4}, {x - 0.4, y - 4}, {x, y - 4}},
				0.55, pageAnswer.mul(0.35+0.65*blink).opaque())
			k.glows.round(shine, point{x + cell/2, y}, 10, pageAnswer.mul(0.22))
		}
		if err := put(i, x, c); err != nil {
			return err
		}
	}
	for i := scoresPoints; i < scoresArrow; i++ {
		if err := put(i, 138+cell*float64(i-scoresPoints), pageAnswer); err != nil {
			return err
		}
	}
	return nil
}

// startEnding reads the ending's building: the tiles it's made of are a level's.
// It reaches below the play area, which readLevel doesn't.
func (k *Look) startEnding() {
	var names playNames
	copy(names[:], k.page.Names[:])
	k.level = readLevel(&names)
	k.level.Girders = append(k.level.Girders, girder{Top: []point{{endingLeft, endingBase}, {endingLeft + endingWide, endingBase}}, Thick: 6})
	for i := range k.level.Ladders {
		if l := &k.level.Ladders[i]; l.Bottom == screen.PlayHeight {
			l.Bottom = endingBase
			l.Top = endingFloor + 5
		}
	}
	k.power, k.calm = 0, 1
}

func (k *Look) updateEnding(g *game.Game) {
	p, f := k.page, &k.figure
	k.power = min(1, k.power+1.0/70)
	k.updateFires(&g.Screen)
	k.moveBirds(&g.Screen)
	f.update(g, k.time, point{})
	if f.Pose == running {
		if s := int(math.Floor(-f.Phase / math.Pi)); s != k.step {
			k.step = s
			k.fx.dust(f.At, 2)
		}
	}
	if p.Age%34 == 12 { // one in front of the towers would hide them
		k.fx.firework(point{between(30, screen.Width-30), between(12, 70)}, playerGlow[rand.IntN(4)])
	}
}

func (k *Look) drawEnding(front, shine canvas) error {
	p := k.page
	on := p.on()
	k.drawParticles(shine)
	k.glows.draw(shine, k.glow)
	k.drawStill(front, shine)
	// The bowls the fires burn in, on the towers.
	for _, f := range k.fires {
		x, y := f.Base.X, 80.0
		bowl := []point{{x - 15, y - 9}, {x - 10, y - 4.5}, {x - 7, y + 1.5}, {x + 7, y + 1.5}, {x + 10, y - 4.5}, {x + 15, y - 9}}
		front.polygon(bowl, k.theme.Beam.mul(0.9).opaque())
		front.path(bowl, 1.6, k.theme.Beam.mul(1.7).opaque())
		shine.path(bowl, 0.6, girderGlow.mul(0.8*k.power).opaque())
		k.glows.spot(shine, point{x, y - 4}, point{13, 0}, 5, fireGlow.mul(0.5))
	}
	shine.line(point{16, 191}, point{240, 191}, 0.8, girderGlow.mul(0.8*k.power).opaque()) // the ground
	k.drawFires(shine)
	k.drawBirds(front, shine)
	if k.figure.Shown {
		k.drawFigure(front, shine)
	}
	s := p.row(11, endingText)
	s = s[:strings.LastIndexByte(s, '!')+1] // the towers' tiles are beside it
	const y, cell, size = 92, 8.9, 12.5
	k.glows.spot(shine, point{128, y}, point{86, 0}, 15, pageAnswer.mul(0.20*on))
	x := 128 - cell*float64(len(s))/2
	for i := range len(s) { // a wave of light runs through it
		wave := math.Pow(0.5+0.5*math.Sin(k.time*4-float64(i)*0.45), 3)
		if err := k.write(shine, s[i:i+1], x+cell*float64(i), y-1.2*wave, cell, size, pageAnswer.mix(white, 0.15+0.6*wave).mul((0.85+0.3*wave)*on)); err != nil {
			return err
		}
	}
	return nil
}

// Jumpman's menu: a game's line, as the original's.
func gameY(i float64) float64 { return 56 + 16*i }

func (k *Look) drawGameMenu(front, shine canvas) error {
	p := k.page
	on := p.on()
	m := p.Games
	const x0, x1 = 40, 216
	k.board(front, shine, x0, gameY(0)-12, x1, gameY(float64(len(m.Games)-1))+12, lights[4].mix(lights[7], 0.3).mul(on))
	c := lights[10]
	k.glows.spot(shine, point{128, 24}, point{90, 0}, 14, c.mul(0.17*on))
	if err := k.text(shine, m.Title, point{128, 24}, 8.7, 12.6, c.mix(white, 0.25).mul(on)); err != nil {
		return err
	}
	for i := range p.Men {
		k.glows.spot(shine, p.Men[i].At, point{7, 0}, 1.6, c.mul(0.4*on))
		k.drawMan(front, shine, p.Men[i], 1)
	}
	if p.Picked >= 0 {
		y := gameY(p.Bar)
		shine.polygon([]point{{x0 + 4, y - 7}, {x1 - 4, y - 7}, {x1 - 4, y + 7}, {x0 + 4, y + 7}}, p.Hue.mul(0.16).alpha(0.5))
		for _, up := range []float64{-7, 7} {
			shine.line(point{x0 + 4, y + up}, point{x1 - 4, y + up}, 0.4, p.Hue.mul(0.9).opaque())
		}
		k.glows.spot(shine, point{128, y}, point{96, 0}, 11, p.Hue.mul(0.28))
		x := x0 + 9 + 1.1*math.Sin(k.time*7)
		shine.path([]point{{x, y - 3}, {x + 3.4, y}, {x, y + 3}}, 1, p.Hue.mix(white, 0.4).opaque())
	}
	for i, g := range m.Games {
		y, c, bright := gameY(float64(i)), lights[5].mix(white, 0.28), 0.85
		if i == p.Picked {
			c, bright = p.Hue.mix(white, 0.5), 1.1
		}
		if err := k.text(shine, g.Name, point{120, y}, 8.8, 11.4, c.mul(bright*on)); err != nil {
			return err
		}
		// The command centers it's about, those it brings back lit; the
		// endless one has none.
		const foot = 5.2
		if g.Win == nil {
			if err := k.text(shine, "?", point{198, y}, 9, 11, c.mul(bright*on)); err != nil {
				return err
			}
			continue
		}
		for j, t := range g.Win.Towers {
			x, high := 191+7*float64(j), 0.86*float64(t.Floors)
			front.polygon([]point{{x - 2, y + foot}, {x - 2, y + foot - high}, {x + 2, y + foot - high}, {x + 2, y + foot}}, steel.mul(1.1).opaque())
			front.line(point{x, y + foot - high}, point{x, y + foot - high - 1.6}, 0.4, steel.mul(1.8).opaque())
			glow := 0.10
			if t.Lit {
				glow = bright * (0.8 + 0.2*math.Sin(k.time*4+float64(j)))
				k.glows.round(shine, point{x, y + foot - high/2}, 6, windowGlow.mul(0.28*glow))
			}
			for up := 1.2; up < high-0.6; up += 1.9 {
				for _, side := range []float64{-0.9, 0.9} {
					shine.polygon([]point{{x + side - 0.5, y + foot - up}, {x + side + 0.5, y + foot - up}, {x + side + 0.5, y + foot - up - 1}, {x + side - 0.5, y + foot - up - 1}},
						windowGlow.mul(glow*on).opaque())
				}
			}
		}
	}
	// What to do.
	type words struct {
		s string
		c rgb
	}
	line := []words{{"PUSH ", lights[10]}, {"UP", lights[9]}, {" OR ", lights[10]}, {"DOWN", lights[9]}}
	if p.Picked >= 0 {
		line = []words{{"PUSH ", lights[2]}, {"FIRE", lights[9]}, {" TO PLAY", lights[2]}}
	}
	const cell = 8.6
	n := 0
	for _, w := range line {
		n += len(w.s)
	}
	x := 128 - cell*float64(n)/2
	for i, w := range line {
		b := 0.9
		if i%2 == 1 && w.c == lights[9] {
			b = 0.85 + 0.3*math.Sin(k.time*5)
		}
		if err := k.textFrom(shine, w.s, point{x, 152}, cell, 11, w.c.mix(white, 0.2).mul(b*on)); err != nil {
			return err
		}
		x += cell * float64(len(w.s))
	}
	return nil
}

// playersMan is where the man for i+1 players stands.
func playersMan(i int) point { return point{74 + 36*float64(i), 116} }

func (k *Look) drawPlayers(front, shine canvas) error {
	p := k.page
	on := p.on()
	c := lights[7]
	k.board(front, shine, 34, 66, 222, 142, c.mul(on))
	k.glows.spot(shine, point{128, 85}, point{100, 0}, 15, c.mul(0.15*on))
	if err := k.text(shine, "NUMBER OF PLAYERS?", point{128, 85}, 9.2, 12.4, c.mix(white, 0.3).mul(on)); err != nil {
		return err
	}
	for i := range p.Men {
		at := playersMan(i)
		k.glows.spot(shine, at, point{11, 0}, 2, c.mul(0.45*on))
		shine.line(at.add(point{-7, 0.5}), at.add(point{7, 0.5}), 0.5, c.mul(0.8*on).opaque())
		k.drawMan(front, shine, p.Men[i], 1)
		wave := math.Pow(0.5+0.5*math.Sin(k.time*3-float64(i)*0.9), 3)
		if err := k.key(front, shine, string(rune('1'+i)), at.add(point{0, 13}), 5.2, lights[10], on*(0.75+0.35*wave)); err != nil {
			return err
		}
	}
	return nil
}

// pageLights are the lights of those screens.
func (k *Look) pageLights(light func(at point, c rgb, radius float64)) {
	p := k.page
	if p == nil {
		return
	}
	lamp := rgb{1.0, 0.86, 0.62}
	switch p.Kind {
	case game.TitlePage:
		for i := range 3 {
			light(point{60 + 52*float64(i), 20}, rgb{1.0, 0.78, 0.45}.mul(0.5*p.on()), 75)
		}
		light(point{128, 104}, girderGlow.mul(0.25*p.on()), 90)
		return
	case game.EndingPage:
		light(point{128, 96}, pageAnswer.mul(0.35), 95)
		return
	case game.GetReadyPage:
		light(readyMan(int(p.Players.Count), p.ready()).add(point{0, -14}), playerGlow[p.ready()].mix(lamp, 0.6).mul(0.8), 45)
	case game.HighScoresPage:
		light(point{128, 10}, playerGlow[3].mul(0.3), 90)
		if p.Men[0].Shown {
			light(p.Men[0].At.mul(topsMan).add(point{0, -6}), lamp.mul(0.7), 45)
		}
		return
	}
	for i := range p.Men {
		if p.Men[i].Shown {
			light(p.Men[i].At.add(point{0, -8}), lamp.mul(0.4), 40)
		}
	}
}
