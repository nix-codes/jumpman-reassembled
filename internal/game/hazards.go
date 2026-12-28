package game

import (
	"jumpman/internal/cartridge"
	"jumpman/internal/hazard"
	"jumpman/internal/pixel"
	"jumpman/internal/screen"
	"jumpman/internal/soundset"
)

// cartridgeRules are the rules of a level of a cartridge other than the
// original: its hazards (package hazard) and its settings (weave, dark,
// hidden_bombs, bombs_needed, spell, touch_draws). They're made afresh each time the
// level starts, so it plays the same however it's reached. The hazards'
// sprites are drawn into slots from cartridge.FirstHazardSprite, which
// the level's Sprites range adds to the display list.
type cartridgeRules struct {
	g       *Game
	level   *cartridge.Level
	hazards []hazard.Hazard
	// bullets are the Atari's, on a level with its player that has any, and
	// nil on others. They're the last of hazards.
	bullets *hazard.AtariBullets

	// weaveSteps are the bullets' steps along WEAVE_TABLE, when they
	// weave (as level 7's do).
	weaveSteps [3]byte
	// hiddenUncounted are the bombs hidden_bombs took off the map,
	// until they're taken off BombsLeft: at the first bomb touched, as
	// level 9's are.
	hiddenUncounted byte
	// panelPos is where a spelling level's next letter goes (as level
	// 8's L8_PANEL_POS).
	panelPos uint16
	// touchDraw is the next of the level's touch_draws.
	touchDraw int
}

// newCartridgeRules makes the level's hazards, as it starts.
func newCartridgeRules(g *Game) *cartridgeRules {
	c := &cartridgeRules{g: g, level: g.cartLevel()}
	for _, hc := range c.level.Hazards {
		h, err := hc.New(c.level.HazardLevel())
		if err != nil {
			panic(err) // checked when the cartridge was read
		}
		c.hazards = append(c.hazards, h)
	}
	if l := c.level; l.AtariPlayer != nil && l.Bullets != 0 {
		c.bullets = hazard.NewAtariBullets(l.Bullets, l.BulletColour)
		c.hazards = append(c.hazards, c.bullets)
	}
	return c
}

func (c *cartridgeRules) owners() []spriteOwner { return []spriteOwner{hazardSprites{c}} }

// start: the level's sprite patterns are loaded, the hidden bombs are
// hidden, a level that ends before all its bombs are taken counts only
// those it needs (bombs_needed), a spelling level's panel starts at the bottom, and the hazards
// start.
func (c *cartridgeRules) start() {
	c.loadSprites()
	c.hideBombs()
	if n := c.level.BombsNeeded; n != 0 {
		c.g.BombsLeft = byte(n)
	}
	if s := c.level.Spell; s != nil {
		c.panelPos = uint16(s.Bottom()) // L8_INIT
	}
	for _, h := range c.hazards {
		h.Start(world{c.g})
		if b, ok := h.(hazard.BombHolder); ok {
			c.g.BombsLeft += byte(b.Bombs())
		}
	}
}

// secondScreen: a hazard has opened the second screen.
func (c *cartridgeRules) secondScreen() bool {
	for _, h := range c.hazards {
		if o, ok := h.(hazard.Opener); ok && o.Opened() {
			return true
		}
	}
	return false
}

// goOn starts the second screen's rules, was being the first's: its hazards
// start, but the first's bullets fly on as its own, more of them only once play
// goes on (moreBullets), and the bombs left stay.
func (c *cartridgeRules) goOn(was *cartridgeRules) {
	c.loadSprites()
	if was.bullets != nil && c.bullets != nil {
		c.bullets, c.hazards[len(c.hazards)-1] = was.bullets, was.bullets
	}
	for _, h := range c.hazards {
		if h != hazard.Hazard(was.bullets) {
			h.Start(world{c.g})
		}
	}
}

func (c *cartridgeRules) moreBullets() {
	if c.bullets != nil {
		c.bullets.Become(c.level.Bullets, c.level.BulletColour)
	}
}

// loadSprites: the original's sprite patterns, then the level's hazards'
// own over them (LOAD_SPRITE_PATTERNS, then the same for each), as the
// level starts: the next level, or another player's, may have others.
func (c *cartridgeRules) loadSprites() {
	c.g.loadSpritePatterns()
	for _, h := range c.level.Hazards {
		for slot, s := range h.Sprites() {
			copy(c.g.Screen.SpritePatterns[int(slot)*8:], s.Bytes())
		}
	}
}

// hideBombs: hidden_bombs bombs, picked at random, are taken off the
// map, as L9_INIT takes 8 of level 9's 16.
func (c *cartridgeRules) hideBombs() {
	n := c.level.HiddenBombs
	c.hiddenUncounted = byte(n)
	bombs := c.level.Bombs
	hidden := make([]bool, len(bombs))
	mask := lowBits(byte(len(bombs)))
	for range n {
		i := c.g.random7() & mask
		for int(i) >= len(bombs) || hidden[i] {
			i = c.g.random7() & mask
		}
		hidden[i] = true
	}
	for i, h := range hidden {
		if h {
			c.g.field.removeBomb(i)
		}
	}
}

func (c *cartridgeRules) frame() {
	for _, h := range c.hazards {
		if f, ok := h.(hazard.Framer); ok {
			f.Frame(world{c.g})
		}
	}
}

func (c *cartridgeRules) lateFrame() {
	for _, h := range c.hazards {
		if f, ok := h.(hazard.LateFramer); ok {
			f.LateFrame(world{c.g})
		}
	}
}

func (c *cartridgeRules) timer() {}

// tick: weaving bullets weave first, as level 7's do, then the hazards
// that shoot get the joystick, then the hazards tick.
func (c *cartridgeRules) tick() {
	if c.level.Weave {
		c.g.weave(&c.weaveSteps)
	}
	stick, fire := c.g.joystick()
	for _, h := range c.hazards {
		if s, ok := h.(hazard.Shooter); ok {
			s.Shoot(world{c.g}, stick&0x0F, fire != 0)
		}
	}
	for _, h := range c.hazards {
		h.Tick(world{c.g})
	}
}

func (c *cartridgeRules) hits() bool {
	x, y := c.g.Jumpman.X, c.g.Jumpman.Y
	for _, h := range c.hazards {
		if h.Touches(x, y) {
			return true
		}
	}
	return false
}

func (c *cartridgeRules) floor() []hazard.Footing {
	var fs []hazard.Footing
	for _, h := range c.hazards {
		if f, ok := h.(hazard.Floor); ok {
			fs = append(fs, f.Floor()...)
		}
	}
	return fs
}

func (c *cartridgeRules) carriers() []hazard.Carrier {
	var cs []hazard.Carrier
	for _, h := range c.hazards {
		if k, ok := h.(hazard.Carrier); ok {
			cs = append(cs, k)
		}
	}
	return cs
}

// frozen: whether one of the hazards holds the joystick still.
func (c *cartridgeRules) frozen() bool {
	for _, h := range c.hazards {
		if f, ok := h.(hazard.Freezer); ok && f.Frozen() {
			return true
		}
	}
	return false
}

// push: the first of the hazards to push the player, as they're asked
// in the level's order.
func (c *cartridgeRules) push() byte {
	for _, h := range c.hazards {
		if p, ok := h.(hazard.Pusher); ok {
			if d := p.Push(world{c.g}); d != 0 {
				return d
			}
		}
	}
	return 0
}

// takesFire: whether one of the hazards shoots (hazard.Shooter), or does with
// the joystick to a side (hazard.SideShooter).
func (c *cartridgeRules) takesFire(stick byte) bool {
	dx, _ := joyXY(stick)
	for _, h := range c.hazards {
		switch h.(type) {
		case hazard.Shooter:
			return true
		case hazard.SideShooter:
			if dx != 0 {
				return true
			}
		}
	}
	return false
}

func (c *cartridgeRules) jumped() {
	for _, h := range c.hazards {
		if j, ok := h.(hazard.Jumper); ok {
			j.Jumped(world{c.g})
		}
	}
}

// bombTouched: the next of the touch_draws is drawn (as L6_BOMB_TOUCHED
// turns level 6's centre climb wavy or dotted), the hazards are told,
// and at the first touch the hidden bombs come off BombsLeft.
func (c *cartridgeRules) bombTouched() {
	if ds := c.level.TouchDraws; len(ds) != 0 {
		c.g.tiles().drawBoth(ds[c.touchDraw])
		c.touchDraw = (c.touchDraw + 1) % len(ds)
	}
	for _, h := range c.hazards {
		if b, ok := h.(hazard.BombToucher); ok {
			b.BombTouched(world{c.g})
		}
	}
	c.g.BombsLeft -= c.hiddenUncounted
	c.hiddenUncounted = 0
}

// bombTaken: on a spelling level the bomb adds its letter
// (L8_ADD_LETTER), and the hazards are told.
func (c *cartridgeRules) bombTaken(bomb int) {
	b := c.level.Bombs[bomb]
	if s := c.level.Spell; s != nil {
		c.g.addLetter(&c.panelPos, s.Letters[b.Pos()])
	}
	for _, h := range c.hazards {
		if t, ok := h.(hazard.BombTaker); ok {
			t.BombTaken(world{c.g}, b.Row, b.Col)
		}
	}
}

func (c *cartridgeRules) fallEnded() {
	for _, h := range c.hazards {
		if q, ok := h.(hazard.Quieter); ok {
			q.Quiet(world{c.g})
		}
	}
}

func (c *cartridgeRules) died() {
	for _, h := range c.hazards {
		if r, ok := h.(hazard.Restarter); ok {
			r.Restart(world{c.g})
		}
	}
}

// deadFrames is delayFrames(n) between a death and the next life, with the
// hazards that move then (hazard.DeadFramer) and their sprites.
func (c *cartridgeRules) deadFrames(n byte, p hazard.DeadPhase) {
	var hs []hazard.DeadFramer
	for _, h := range c.hazards {
		if d, ok := h.(hazard.DeadFramer); ok {
			hs = append(hs, d)
		}
	}
	if hs == nil {
		c.g.delayFrames(n)
		return
	}
	for range n {
		c.g.delayFrames(1)
		for _, h := range hs {
			h.DeadFrame(world{c.g}, p)
		}
		c.g.updateSprites()
	}
}

func (c *cartridgeRules) letterBonus() {
	if s := c.level.Spell; s != nil {
		c.g.letterBonus(s.Word, s.Top+1)
	}
}

// ending: the ending starts clean, not from what an earlier ending left
// (special.go), and with the original's sprite patterns (its birds), not
// the last level's.
func (c *cartridgeRules) ending() {
	c.g.clearSpecial()
	c.g.loadSpritePatterns()
}

func (c *cartridgeRules) dark() bool          { return c.level.Dark }
func (c *cartridgeRules) spriteLadders() bool { return c.level.SpriteLadders }

func (c *cartridgeRules) dots() []screen.Dot {
	var out []screen.Dot
	for _, h := range c.hazards {
		if d, ok := h.(hazard.Dotter); ok {
			out = append(out, d.Dots()...)
		}
	}
	return out
}

// hazardSprites draws the hazards into their slots. They keep their own
// state, so there's nothing to take from the slots.
type hazardSprites struct{ c *cartridgeRules }

func (h hazardSprites) loadSprites(*[32]screen.Sprite) {}

func (h hazardSprites) drawSprites(t *[32]screen.Sprite) {
	slot := cartridge.FirstHazardSprite
	for _, hz := range h.c.hazards {
		n := hz.Sprites()
		hz.Draw(t[slot : slot+n])
		slot += n
	}
}

// world is the game as the hazards see it.
type world struct{ g *Game }

func (w world) Random() byte               { return w.g.random7() }
func (w world) QuickRandom() byte          { return w.g.Rand.Next() }
func (w world) SpritesTouching() bool      { return w.g.VDPStatus&0x20 != 0 }
func (w world) Player() (x, y byte)        { return w.g.Jumpman.X, w.g.Jumpman.Y }
func (w world) PlaySound(e soundset.Event) { w.g.play(e) }

func (w world) PlayerAt() (x, y int) {
	j := &w.g.Jumpman
	if w.g.atariField() != nil {
		return atariX(j.Atari.Clock), j.signedY()
	}
	return int(j.X), j.signedY()
}

func (w world) PlayerPicture() int {
	if w.g.atariField() != nil {
		return max(int(w.g.Jumpman.Atari.Picture), 1)
	}
	for i, p := range atariFrames {
		if i != 0 && p == w.g.SpriteAttrs[playerSprite1].Pattern {
			return i
		}
	}
	return atariStanding
}

func (w world) TouchesPlayer(art []string, x, y int) bool {
	j := &w.g.Jumpman
	if w.g.atariField() != nil {
		return j.atariBodyTouches(art, pixel.Clock(x), y)
	}
	for dy, line := range art {
		for dx := range line {
			px, py := x+dx*3/2-int(j.X)-2, y+dy-j.signedY()-1
			if line[dx] == '#' && px >= 0 && px < 6 && py >= 0 && py < 10 {
				return true
			}
		}
	}
	return false
}

func (w world) BulletTouches() bool {
	c, ok := w.g.rules.(*cartridgeRules)
	return ok && c.bullets != nil && c.bullets.TouchPlayer(w)
}

func (w world) HazardWakes() bool {
	if c, ok := w.g.rules.(*cartridgeRules); ok {
		for _, h := range c.hazards {
			if k, ok := h.(hazard.Waker); ok && k.Wakes() {
				return true
			}
		}
	}
	return false
}

func (w world) TouchesField(art []string, x, y int) bool {
	drawn := func(dx, line int) bool { // on tiles
		px := x + dx*3/2
		return px >= 0 && px < screen.Width && line >= 0 && line < screen.PlayHeight &&
			w.g.field.solid(byte(px), byte(line-1))
	}
	if p, ok := w.g.field.(*pixelField); ok {
		drawn = func(dx, line int) bool { return p.at(x+dx*3/2, line) != 0 }
		if p.atari != nil {
			// In that game the playfield jumps up under the sprites. At speed
			// 1, everything moving in every frame, it does so a frame late
			// (measured on its level 13).
			if a := &w.g.Jumpman.Atari; a.Jolt && (w.Speed() > 1 || a.FallWait == 1 || a.EndTick != 0) {
				y += joltLines
			}
			drawn = func(dx, line int) bool { return p.touch.At(pixel.Clock(x)+dx, line) != 0 }
		}
	}
	for dy, line := range art {
		for dx := range line {
			if line[dx] == '#' && drawn(dx, y+dy) {
				return true
			}
		}
	}
	return false
}

func (w world) Joystick() (dx, dy int, fire bool) {
	stick, f := w.g.joystick()
	x, y := joyXY(stick)
	return int(x), int(y), f != 0
}

func (w world) PlayerMoves() bool {
	switch j := &w.g.Jumpman; {
	case w.g.atariField() != nil:
		if j.Atari.EndTick != 0 {
			return j.Atari.EndTick == atariEndTicks
		}
		if j.Atari.Moving {
			return j.Atari.FallWait == 1
		}
	case j.Fall.Falling:
		return w.g.Clock.OddFrame
	}
	return w.g.Clock.SpeedTick
}

func (w world) PlayerFalling() bool { return w.g.Jumpman.Fall.Falling }

func (w world) ColourPlayer(c int) {
	if c < 0 {
		w.g.colourPlayer()
		return
	}
	for _, n := range []int{playerSprite1, playerSprite2} {
		s := &w.g.SpriteAttrs[n]
		s.Colour = s.Colour&earlyClock | byte(c)
	}
}

func (w world) Speed() int { return int(w.g.Players.Cur().Speed) }

func (w world) PlaySoundAt(e soundset.Event, height byte) { w.g.playAt(e, height) }
func (w world) PlacePlayer(x, y byte)                     { w.g.Jumpman.X, w.g.Jumpman.Y = x, y }
func (w world) Solid(x, y byte) bool                      { return w.g.field.solid(x, y) }
func (w world) Score() int                                { return w.g.Players.Cur().Score }
func (w world) TakeScore(points int) {
	w.g.takeScore(points)
	w.g.drawScore()
}
func (w world) AddScore(points int) {
	w.g.addScore(points)
	w.g.drawScore()
}

// DefuseBomb: as COLLECT_BOMB, but for a hazard's own bomb, with
// nothing to take off the playfield.
func (w world) DefuseBomb() {
	w.g.play(soundset.BombTake)
	w.g.addScore(100)
	w.g.drawScore()
	w.g.BombsLeft--
}

func (w world) DrawShape(name string, x, y int) {
	if p, ok := w.g.field.(*pixelField); ok {
		p.drawShape(name, x, y)
	}
}
func (w world) EraseShape(name string, x, y int) {
	if p, ok := w.g.field.(*pixelField); ok {
		p.eraseShape(name, x, y)
	}
}
func (w world) DrawOverlay(name string, x, y int) {
	if p, ok := w.g.field.(*pixelField); ok {
		p.overlay(name, x, y, false)
	}
}
func (w world) EraseOverlay(name string, x, y int) {
	if p, ok := w.g.field.(*pixelField); ok {
		p.overlay(name, x, y, true)
	}
}
func (w world) OverlayBehind(behind bool) { w.g.Screen.OverlayBehind = behind }
func (w world) LowerField(x, y, width, h, by int) {
	if p, ok := w.g.field.(*pixelField); ok {
		p.lower(x, y, width, h, by)
	}
}
func (w world) Pixel(x, y int) byte {
	if p, ok := w.g.field.(*pixelField); ok {
		return p.at(x, y)
	}
	return 0
}
func (w world) MovePlayer(dx, dy int) {
	w.g.Jumpman.X += byte(dx)
	w.g.Jumpman.Y += byte(dy)
}
