package modern

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"jumpman/internal/cartridge"
	"jumpman/internal/game"
	"jumpman/internal/screen"
)

// The frontend's own screens: the menu of the cartridges, over the backdrop of
// the one that's picked, and the debug menu's box over the game.

// Carts is what the cartridge menu shows.
type Carts struct {
	Heading string
	About   string     // a line under it
	Items   []CartItem // those shown
	Picked  int        // its place in Items
	Above   bool       // there are more above them, or below
	Below   bool
	Credit  []string // whose work it is, above the help
	Help    []string
	Problem []string // why the last game stopped, if it did: in place of the heading
}

// CartItem is a cartridge there.
type CartItem struct {
	Cart        *cartridge.Cartridge
	Name, Notes string
	Year        string // after the name, or ""
}

type carts struct {
	Carts
	Age  int
	Bar  float64 // where the picked one's light is, moving smoothly
	Man  figure
	Turn float64 // how much of the backdrop before still shows, 1 to 0
	last bool    // the backdrop before is Headquarters
}

// cartTurn is how many frames the backdrops change in.
const cartTurn = 24

func cartY(i float64) float64 { return 55 + 24*i }

// atHeadquarters reports whether the picked one is played there.
func (c *Carts) atHeadquarters() bool { return isJumpman(c.Items[c.Picked].Cart) }

// UpdateCarts moves the look on by a frame of the cartridge menu, in place of
// Update.
func (k *Look) UpdateCarts(now Carts) {
	k.time += 1.0 / 60
	c := k.carts
	if c == nil {
		k.startPage(junior)
		c = &carts{Bar: float64(now.Picked), last: now.atHeadquarters()}
		k.carts = c
	} else if was := c.Carts.atHeadquarters(); was != now.atHeadquarters() {
		c.last, c.Turn = was, 1
	}
	c.Carts = now
	c.Age++
	c.Turn = max(0, c.Turn-1.0/cartTurn)
	if now.atHeadquarters() {
		k.theme = plainHeadquarters()
	} else {
		k.theme = junior
	}
	before := c.Bar
	c.Bar += (float64(now.Picked) - c.Bar) * 0.25
	at := point{29, cartY(c.Bar) + 6}
	f := &c.Man
	if !f.Shown {
		*f = manAt(at, 1)
	}
	f.At = at
	want := standing
	if math.Abs(c.Bar-before) > 0.02 { // on his way to another
		want = jumpingUp
	}
	if f.Pose == jumpingUp && want == standing {
		k.fx.dust(f.At, 8)
	}
	f.Pose = want
	f.Joints = f.Joints.lerp(jointsOf(f.Pose, 0, k.time, 0.5), 0.4)
	f.moveScarf(k.time, point{})
	k.fx.update(k.level, k.wind)
	k.updateMotes()
}

// DrawCarts draws the cartridge menu, after an UpdateCarts.
func (k *Look) DrawCarts(dst *ebiten.Image) error { return k.draw(dst, new(screen.Names)) }

func (k *Look) drawCarts(front, shine canvas) error {
	c := k.carts
	on := min(1, float64(c.Age)/24)
	glow := girderGlow
	if c.atHeadquarters() {
		glow = lights[10]
	}
	for i, line := range c.Problem {
		if err := k.text(shine, line, point{128, 5 + 8*float64(i)}, 7.4, 8, lights[9].mul(on)); err != nil {
			return err
		}
	}
	if len(c.Problem) == 0 {
		const head = 17
		k.glows.spot(shine, point{128, head}, point{110, 0}, 15, glow.mul(0.18*on))
		if err := k.text(shine, c.Heading, point{128, head}, 11.6, 15.5, glow.mix(white, 0.45).mul(on)); err != nil {
			return err
		}
	}
	if err := k.text(shine, c.About, point{128, 32}, 6.4, 7.2, pageText.mul(0.85*on)); err != nil {
		return err
	}
	for i, item := range c.Items {
		y := cartY(float64(i))
		near := max(0, 1-math.Abs(c.Bar-float64(i)))
		colour := pageFrame.mul(0.45).mix(glow, near)
		k.board(front, shine, 42, y-10.5, 236, y+10.5, colour.mul(on*(0.8+0.8*near)))
		k.glows.spot(shine, point{139, y}, point{100, 0}, 14, glow.mul(0.20*near*on))
		if err := k.textFrom(shine, item.Name, point{50, y - 3.2}, 7.5, 9, pageText.mul(0.75).mix(white, near).mul(on)); err != nil {
			return err
		}
		year := point{50 + 7.5*float64(len(item.Name)+1), y - 3.2}
		if err := k.textFrom(shine, item.Year, year, 7.5, 9, hudLetters.mul(0.65).mix(glow, near).mul(on)); err != nil {
			return err
		}
		if err := k.textFrom(shine, item.Notes, point{50, y + 5.2}, 5.6, 6.2, hudLetters.mul(0.65).mix(glow, near).mul(on)); err != nil {
			return err
		}
	}
	arrow := func(y, way float64) {
		y += way * 0.8 * math.Sin(k.time*5)
		shine.path([]point{{135, y - 1.5*way}, {139, y + 1.5*way}, {143, y - 1.5*way}}, 0.9, glow.mul(0.9).opaque())
	}
	if c.Above {
		arrow(41.5, -1)
	}
	if c.Below {
		arrow(cartY(float64(len(c.Items)-1))+13.5, 1)
	}
	at := c.Man.At
	k.glows.spot(shine, at, point{11, 0}, 2.2, glow.mul(0.5*on))
	shine.line(at.add(point{-8, 0.5}), at.add(point{8, 0.5}), 0.6, glow.mul(0.9*on).opaque())
	k.drawMan(front, shine, c.Man, 1)
	for i, line := range c.Credit {
		if err := k.text(shine, line, point{128, 132 + 9*float64(i)}, 6.4, 7.2, glow.mix(white, 0.45).mul(0.8*on)); err != nil {
			return err
		}
	}
	for i, line := range c.Help {
		bright := 0.55
		if i == 0 {
			bright = 0.95
		}
		if err := k.text(shine, line, point{128, 168 + 9*float64(i)}, 6.4, 7.2, pageText.mul(bright*on)); err != nil {
			return err
		}
	}
	k.drawMotes(shine)
	k.drawParticles(shine)
	k.glows.draw(shine, k.glow)
	return nil
}

func (k *Look) cartLights(light func(at point, c rgb, radius float64)) {
	if c := k.carts; c != nil {
		light(c.Man.At.add(point{0, -8}), rgb{1.0, 0.86, 0.62}.mul(0.6), 60)
	}
}

// Box is a menu in a box over the game, which waits: the debug menu.
type Box struct {
	Title  string
	Items  []string
	Picked int
	Help   []string
}

// DrawBox is Draw with box over the picture.
func (k *Look) DrawBox(dst *ebiten.Image, g *game.Game, box *Box) error {
	k.box = box
	defer func() { k.box = nil }()
	return k.Draw(dst, g)
}

// drawBox draws the box, if there's one.
func (k *Look) drawBox(c canvas) error {
	b := k.box
	if b == nil {
		return nil
	}
	c.polygon([]point{{0, 0}, {screen.Width, 0}, {screen.Width, screen.Height}, {0, screen.Height}}, rgb{}.alpha(0.62))
	const x0, x1, cell, size, line = 36, 220, 7.4, 8.4, 11
	high := 30 + line*float64(len(b.Items)) + 9*float64(len(b.Help))
	y0 := (screen.Height - high) / 2
	k.board(c, c, x0, y0, x1, y0+high, pageFrame)
	if err := k.text(c, b.Title, point{128, y0 + 10}, 9, 10.5, hudLetters); err != nil {
		return err
	}
	y := y0 + 24
	for i, s := range b.Items {
		col := pageText.mul(0.8)
		if i == b.Picked {
			col = pageAnswer
			c.polygon([]point{{x0 + 5, y - 5}, {x1 - 5, y - 5}, {x1 - 5, y + 5}, {x0 + 5, y + 5}}, pageAnswer.alpha(0.13))
			c.path([]point{{x0 + 10, y - 2.4}, {x0 + 12.8, y}, {x0 + 10, y + 2.4}}, 0.9, col.opaque())
		}
		if err := k.textFrom(c, s, point{x0 + 18, y}, cell, size, col); err != nil {
			return err
		}
		y += line
	}
	for _, s := range b.Help {
		if err := k.textFrom(c, s, point{x0 + 18, y + 1}, 6, 6.6, hudLetters.mul(0.75)); err != nil {
			return err
		}
		y += 9
	}
	return nil
}
