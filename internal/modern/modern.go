// Package modern shows the game with modern graphics: lights that cast
// shadows, glow, particles, a jointed Jumpman who moves smoothly, over a
// view of Jupiter. It's a prototype, for Jumpman Junior's 12 levels
// and the 30 of Jumpman's (JM LEVELS FAITHFUL), each game with a theme of
// its own (theme.go).
//
// It only reads the game, between frames: the game plays as it does with
// the original's graphics, to the frame. What it shows it finds in the
// video chip's tables (tiles and sprites), a level's pixels and the player's
// state; level 4's stones it tells apart by the game's own sprite table.
//
// A frame is drawn in layers: the backdrop; the light, at a lower
// resolution; the front, what stands in the light; and the glow, what
// shines by itself, which also blooms. compose.kage puts them together and
// post.kage finishes the picture.
package modern

import (
	"embed"
	"image"
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"

	"jumpman/internal/cartridge"
	"jumpman/internal/game"
	"jumpman/internal/screen"
)

//go:embed shaders/*.kage
var shaderFiles embed.FS

// Colours.
var (
	steel      = rgb{0.115, 0.150, 0.185}
	steelDark  = rgb{0.055, 0.072, 0.095}
	girderGlow = rgb{0.10, 0.95, 0.62}
	ladderGlow = rgb{0.27, 0.42, 1.0}
	upGlow     = rgb{0.35, 1.0, 0.25}
	downGlow   = rgb{1.0, 0.16, 0.42}
	bombGlow   = rgb{1.0, 0.20, 0.10}
	suit       = rgb{0.88, 0.90, 0.95}
	suitDark   = rgb{0.42, 0.45, 0.55}
	gold       = rgb{1.0, 0.72, 0.26}
	scarfGlow  = rgb{1.0, 0.42, 0.10}
	visor      = rgb{0.30, 0.95, 1.0}
	bulletGlow = rgb{0.80, 0.88, 1.0}
	beamGlow   = rgb{0.25, 0.85, 1.0}
)

// bulletPattern is the bullets' sprite pattern.
const bulletPattern = 0x04

// maxScale is the most pixels drawn for a game pixel: larger pictures are
// scaled up.
const maxScale = 8

// lightScale is how many pixels the light has for a game pixel, and
// backScale the backdrop.
const (
	lightScale = 3
	backScale  = 4
)

// Look is the modern look.
type Look struct {
	time         float64 // seconds
	theme        theme
	names        playNames
	pixels       screen.Bitmap // Jumpman's levels are drawn in pixels, not in tiles
	shown        bool          // it was showing on the last frame
	level        *level
	bombs        int     // at most so far, on this level
	calm         float64 // the share of the bombs taken, moving smoothly
	power        float64 // the neon coming on, 0 to 1
	hurt         float64
	figure       figure
	step         int  // half steps taken, for the dust
	hitGirder    bool // he has just hit a girder, falling to his death
	bullet       bullets
	trail        int // how much of their trails shows
	fires        []fire
	ladders      []movingLadder
	bars         []bar
	stones       [4]stone
	stoneSprites [4]screen.Sprite // the stones' sprites on the screen
	letters      []letter
	portals      []portal
	egg          egg
	chaser       chaser
	birds        []bird
	gust         point      // level 12's wind: how far the birds go in a step
	wind         point      // and veering smoothly
	blown        point      // how far it has blown
	foeKinds     []*foeKind // the hazards on Jumpman's levels (foes.go)
	foes         []foe
	foeSprites   []screen.Sprite // as the screen last showed them
	blasts       []blast
	gates        []gateBar // level 15's
	relics       []relic
	gateSeen     float64
	guards       []guard // level 25's, and what it's all behind
	guardsBehind bool
	curtain      curtain
	ice          ice              // level 22's
	hues         [16]byte         // what the level's colours are shown in, and
	hidden       [16]float64      // how much they aren't (updateTheme)
	cartLevel    *cartridge.Level // Jumpman's level, or its second screen
	bombsLeft    byte             // of Jumpman's level, and frames since it was more
	sinceTaken   int
	player       point       // his feet, as the game has them now
	dark         bool        // it's level 9
	revealed     []revealed  // its tiles that are coming out of the dark
	bombAt       point       // where a bomb was last taken
	burn         int         // frames the player still burns for
	built        []newPart   // parts of the level that have just come
	added        []addedPart // the same, on Jumpman's levels
	fx           effects
	motes        []point
	win          *win   // the winning screen, while it shows
	over         *over  // what follows a game, while it shows
	title        *title // Jumpman's title, while it shows
	page         *page  // another screen that isn't a level, while it shows
	carts        *carts // the cartridge menu, while it shows
	box          *Box   // over everything, while it's drawn
	manBehind    bool   // he's behind the title's sign
	hud          hud
	glyphs       glyphs
	texts        map[float64]*glyphs // those of write, by their scale

	shaders    map[string]*ebiten.Shader
	glow       *ebiten.Image
	glows      glows
	layers     layers
	drawn      *level // the level layers.girders shows, and in what theme
	drawnTheme theme
	blocks     *ebiten.Image
	white      *ebiten.Image // a pixel
}

// bullets are the bullets on screen, by their place in the sprite table.
type bullets [3]struct {
	Shown                            bool
	At                               point
	target                           point
	left, since                      int
	Trail                            [weaveTrail]point
	Fast                             float64 // 0 creeping, 1 fired
	Colour, TrailColour, LightColour rgb
}

// The frames a bullet's trail lasts. Level 7's bullets weave: theirs is long
// enough to show it, most of a weave.
const (
	trailLength = 14
	weaveTrail  = 40
	weaveLevel  = 7
)

// layers are the images a frame is made in, all of one size but the
// light, the backdrop and the bloom.
type layers struct {
	size                          image.Point
	scale                         float64
	back, light                   *ebiten.Image // small
	backWas                       *ebiten.Image // the backdrop that goes, if any
	backFull, lightFull           *ebiten.Image
	girders, neon                 *ebiten.Image // the level itself, drawn once
	front, shine, scene, finished *ebiten.Image
	bloom, bloomTmp               []*ebiten.Image
}

// lastLevel is the last level with the modern look, the original's last.
const lastLevel = 12

// Shows reports whether g is at what the modern look is made for: the
// play screen of one of Junior's levels, or of one of Jumpman's that has it, and
// the screens around them.
func Shows(g *game.Game) bool {
	s := &g.Screen
	return showsPage(g) || showsJumpman(g) || showsWin(g) || showsOver(g) || showsTitle(g) || g.Cartridge.Original && g.Level >= 1 && g.Level <= lastLevel && s.On && s.Mode == screen.Play && !s.UseTextNames
}

// Update moves the look on, after each frame of the game.
func (k *Look) Update(g *game.Game) {
	k.time += 1.0 / 60
	if !Shows(g) {
		k.shown = false
		k.fires, k.ladders, k.bars, k.burn = nil, nil, nil, 0
		k.stones, k.built, k.letters, k.revealed = [4]stone{}, nil, nil, nil
		k.portals, k.egg, k.chaser, k.birds = nil, egg{}, chaser{}, nil
		k.foes, k.foeSprites, k.blasts, k.added = nil, nil, nil, nil
		k.gates, k.relics, k.gateSeen = nil, nil, 0
		k.guards, k.curtain, k.ice, k.cartLevel = nil, curtain{}, ice{}, nil
		k.win, k.over, k.title, k.page, k.carts = nil, nil, nil, nil, nil
		return
	}
	if showsPage(g) {
		k.updatePage(g)
		return
	}
	if k.page != nil || k.carts != nil { // a level, or what follows one
		k.page, k.carts, k.shown = nil, nil, false
	}
	if showsOver(g) {
		k.win, k.title = nil, nil
		k.updateOver(g.Over())
		return
	}
	if showsWin(g) {
		k.updateWin(g.Winning())
		return
	}
	if showsTitle(g) {
		k.manBehind = g.Screen.SpritesBehind
		k.updateTitle(g)
		return
	}
	if k.win != nil || k.over != nil || k.title != nil { // another player's level
		k.win, k.over, k.title, k.shown = nil, nil, nil, false
	}
	k.updateTheme(g)
	k.fx.theme = &k.theme
	if k.theme.Headquarters {
		k.updateJumpman(g)
		return
	}
	k.dark = g.Level == darkLevel
	var names playNames
	copy(names[:], g.Screen.Names()[:])
	if k.level == nil || !k.shown || names != k.names {
		k.readTiles(&names)
	}
	k.shown = true
	k.power = min(1, k.power+1.0/70)
	if k.dark { // not all the bombs left are on the screen
		k.calm += (1 - min(1, float64(g.BombsLeft)/darkBombs) - k.calm) * 0.03
	} else if k.bombs > 0 {
		k.calm += (1 - float64(len(k.level.Bombs))/float64(k.bombs) - k.calm) * 0.03
	}

	k.updateFires(&g.Screen)
	k.updateLadders(&g.Screen)
	k.updateStones(g)
	k.updatePortals(&g.Screen)
	k.updateStorm(&g.Screen, g.Level)
	k.updateFigure(g)
	k.updateHatchling(&g.Screen)
	k.updateBars(&g.Screen)
	k.trail = trailLength
	if g.Level == weaveLevel {
		k.trail = weaveTrail
	}
	if g.Level != stoneLevel {
		k.updateBullets(&g.Screen)
	} else {
		k.bullet = bullets{}
	}
	k.updateLetters()
	k.updateRevealed()
	k.updateBuilt()
	k.fx.update(k.level, k.wind)
	k.updateMotes()
}

// updateMotes moves the dust in the air.
func (k *Look) updateMotes() {
	if len(k.motes) == 0 {
		for range 46 {
			k.motes = append(k.motes, point{between(0, screen.Width), between(0, screen.PlayHeight)})
		}
	}
	for i := range k.motes {
		m := &k.motes[i]
		m.X += 0.05*math.Sin(k.time*0.6+float64(i)) + 0.03
		m.Y -= 0.02 + 0.02*float64(i%4)
		m.X, m.Y = math.Mod(m.X+screen.Width, screen.Width), math.Mod(m.Y+screen.PlayHeight, screen.PlayHeight)
	}
}

// readTiles takes in new tiles. A few changed, with the rest as it was, is
// the player's doing: a bomb taken, and what that changes.
func (k *Look) readTiles(names *playNames) {
	old, was := k.level, k.names
	k.level, k.names = readLevel(names), *names
	changed := 0
	for i := range names {
		if names[i] != was[i] {
			changed++
		}
	}
	if old == nil || !k.shown || changed > 24 {
		k.restart()
	}
	k.bombs = max(k.bombs, len(k.level.Bombs))
	if k.power == 0 {
		return
	}
	if k.dark {
		k.showRevealed(&was)
		return
	}
	k.showChanges(&was)
}

// restart forgets the level before.
func (k *Look) restart() {
	k.bombs, k.calm = 0, 0
	k.power = 0
	k.fx, k.built = effects{theme: &k.theme}, nil
	k.fires, k.ladders, k.bars, k.burn = nil, nil, nil, 0
	k.stones, k.letters, k.revealed = [4]stone{}, nil, nil
	k.portals, k.egg, k.chaser, k.birds = nil, egg{}, chaser{}, nil
	k.foes, k.foeSprites, k.blasts, k.added = nil, nil, nil, nil
	k.gates, k.relics, k.gateSeen = nil, nil, 0
	k.guards, k.curtain, k.ice = nil, curtain{}, ice{}
}

// updateJumpman is Update on one of Jumpman's levels.
func (k *Look) updateJumpman(g *game.Game) {
	s := &g.Screen
	k.dark, k.wind = false, point{}
	k.sinceTaken++
	if g.BombsLeft < k.bombsLeft {
		k.sinceTaken = 0
	}
	k.bombsLeft = g.BombsLeft
	y := int(g.Jumpman.Y)
	if y >= 0xE0 { // above the top
		y -= 256
	}
	k.player = feet(point{float64(g.Jumpman.X), float64(y)})
	if l := g.ShownLevel(); l != k.cartLevel {
		if k.cartLevel != nil && k.shown { // its second screen: the bombs count on
			defer func(bombs int, calm float64) { k.bombs, k.calm = bombs, calm }(k.bombs, k.calm)
			k.level = nil // and it starts anew
		}
		k.cartLevel = l
	}
	if k.level == nil || !k.shown || *s.Pixels != k.pixels {
		k.readBitmap(g)
	}
	k.updateCurtain()
	k.shown = true
	k.power = min(1, k.power+1.0/70)
	k.bombs = max(k.bombs, int(g.BombsLeft)) // not all of level 7's have to be taken
	if k.bombs > 0 {
		k.calm += (1 - float64(g.BombsLeft)/float64(k.bombs) - k.calm) * 0.03
	}
	k.updateFigure(g)
	hit := s.Up > 0 || bouncing(g)
	if hit && !k.hitGirder {
		k.bounced(k.figure.At)
	}
	k.hitGirder = hit
	k.trail = trailLength
	k.updateBullets(s)
	k.updateGates(s)
	k.updateGuards(s)
	k.updateIce(s)
	k.updateFoes(g)
	k.updateAdded()
	k.fx.update(k.level, k.wind)
	k.updateMotes()
}

// bouncing reports whether the player is on the first step of a bounce, as he
// falls to his death, on a level with Junior's player: the screen doesn't
// jolt there, as it does with the Atari's.
func bouncing(g *game.Game) bool {
	f := &g.Jumpman.Fall
	return f.Falling && f.BounceDir != 0 && f.ArcStep == 1
}

// bounced is Jumpman hitting a girder with his feet at at as he falls to his
// death: less than when he lands.
func (k *Look) bounced(at point) {
	k.fx.shake = max(k.fx.shake, 1.6)
	k.fx.wave(at, 0.8)
	k.fx.dust(at, 10)
	k.fx.sparks(at, 8, k.theme.Girder, 0.8)
}

func (k *Look) updateFigure(g *game.Game) {
	f := &k.figure
	was, coming := f.Pose, f.Coming && f.Shown
	landed := f.update(g, k.time, k.wind)
	if !f.Shown {
		k.hurt *= 0.9
		return
	}
	if f.Moved {
		k.teleported(f.From)
	}
	if landed {
		k.fx.dust(f.At, 12)
	}
	if f.Pose == running {
		if s := int(math.Floor(-f.Phase / math.Pi)); s != k.step {
			k.step = s
			k.fx.dust(f.At, 2)
		}
	}
	if (f.Pose == leaping || f.Pose == jumpingUp) && was != f.Pose {
		k.fx.dust(f.At, 7)
		k.bumped(f.At)
	}
	if f.Pose == tumbling && was != tumbling {
		k.fx.sparks(f.At.add(point{0, -5}), 22, k.theme.Torso, 1.0)
		k.fx.flash(f.At.add(point{0, -5}), rgb{1, 0.25, 0.2}, 60, 20)
		k.fx.shake = max(k.fx.shake, 1.5)
		if k.atFire(f.At) || k.atStone(f.At) {
			k.burn = burnTime
			k.fx.sparks(f.At.add(point{0, -5}), 30, fireGlow, 1.2)
		}
		if k.atChaser(f.At) {
			k.fx.sparks(f.At.add(point{0, -5}), 34, chaserGlow, 1.3)
			k.fx.flash(f.At.add(point{0, -5}), chaserGlow, 80, 26)
		}
		if foe := k.foeAt(f.At); foe != nil && !foe.kind.harmless {
			foe.Heat = 1
			k.fx.sparks(f.At.add(point{0, -5}), 30, foe.Colour, 1.3)
			k.fx.flash(f.At.add(point{0, -5}), foe.Colour, 75, 24)
		}
		if k.atGate(f.At) {
			k.fx.sparks(f.At.add(point{0, -5}), 34, lights[overlayGate], 1.3)
			k.fx.flash(f.At.add(point{0, -5}), lights[overlayGate], 80, 26)
		}
		if d := k.atGuard(f.At); d != nil {
			d.Heat = 1
			k.fx.sparks(f.At.add(point{0, -5}), 34, lights[overlayGuard], 1.3)
			k.fx.flash(f.At.add(point{0, -5}), lights[overlayGuard], 80, 26)
		}
		if k.atBird(f.At) {
			k.fx.sparks(f.At.add(point{0, -5}), 26, birdGlow, 1.2)
		}
	}
	if f.Pose == lying && was != lying {
		k.fx.dust(f.At, 22)
		k.fx.wave(f.At, 1.6)
		k.fx.shake = max(k.fx.shake, 2.2)
	}
	hurt := 0.0
	if f.Pose == tumbling || f.Pose == lying {
		hurt = 0.55 + 0.25*math.Sin(k.time*7)
	}
	k.hurt += (hurt - k.hurt) * 0.12
	if f.Coming {
		// What he's made of rains down the beam and is drawn in to the line.
		line := f.scanLine()
		for range 2 {
			life := between(14, 26)
			from := point{f.At.X + between(-11, 11), line - between(8, 46)}
			to := point{f.At.X + between(-3, 3), line}
			k.fx.add(particle{At: from, V: to.sub(from).mul(1 / life), Colour: beamGlow.mix(rgb{1, 1, 1}, between(0, 0.5)).mul(0.6),
				Size: between(0.2, 0.45), Life: life, Streak: 3})
		}
	} else if coming && f.Shown { // he's here
		middle := f.At.add(point{0, -5})
		k.fx.flash(middle, beamGlow, 85, 26)
		k.fx.wave(middle, 1.5)
		k.fx.sparks(middle, 30, beamGlow, 1.1)
		k.fx.dust(f.At, 10)
	}
}

// readBullets are the bullets s shows, each in its place in k.bullet: the
// sprites' are in order, and the Atari's, which are dots, go where the nearest
// was.
func (k *Look) readBullets(s *screen.Screen) (seen [3]struct {
	Shown  bool
	At     point
	Colour byte
}) {
	n := 0
	for _, a := range s.Sprites {
		if a.Y == screen.SpriteListEnd || n == len(seen) {
			break
		}
		if a.Pattern != bulletPattern {
			continue
		}
		if at, _ := spriteAt(a); at.Y < screen.PlayHeight { // one above the screen still lights it
			seen[n].Shown, seen[n].At, seen[n].Colour = true, at.add(point{5, 5}), a.Colour&0x0F // it's 2 pixels wide, at 4
		}
		n++
	}
	for _, d := range s.Dots {
		at := point{float64(d.X) + float64(d.Width)/2, float64(d.Y) + float64(d.Height)/2}
		if at.X < -4 || at.X > screen.Width+4 || at.Y < -4 || at.Y > screen.PlayHeight {
			continue
		}
		best, far := -1, math.Inf(1)
		for i, b := range k.bullet {
			away := 1000.0 // a new one takes a free place first
			if b.Shown {
				away = at.sub(b.target).len()
				if away > 10 {
					away += 2000
				}
			}
			if !seen[i].Shown && away < far {
				best, far = i, away
			}
		}
		if best >= 0 {
			seen[best].Shown, seen[best].At, seen[best].Colour = true, at, d.Colour&0x0F
		}
	}
	return seen
}

func (k *Look) updateBullets(s *screen.Screen) {
	for i, now := range k.readBullets(s) {
		b, at := &k.bullet[i], now.At
		if !now.Shown {
			b.Shown = false
			continue
		}
		if !b.Shown || at.sub(b.target).len() > 10 {
			b.Shown, b.At, b.target, b.left, b.Fast = true, at, at, 0, 0
			for i := range b.Trail {
				b.Trail[i] = at
			}
		}
		b.Colour, b.TrailColour, b.LightColour = bulletGlow, rgb{0.35, 0.5, 1}, rgb{0.45, 0.6, 1}
		if k.theme.Headquarters { // each level has a colour for them
			b.TrailColour = lights[now.Colour]
			b.Colour, b.LightColour = b.TrailColour.mix(rgb{1, 1, 1}, 0.2), b.TrailColour
		}
		step := at.sub(b.target).len()
		b.At = follow(b.At, b.target, at, &b.left, &b.since)
		b.target = at
		if step > 2 && b.Fast == 0 {
			b.Fast = 1
			k.fx.flash(b.At, b.Colour, 60, 14)
			k.fx.sparks(b.At, 16, b.Colour, 0.9)
		}
		copy(b.Trail[1:], b.Trail[:])
		b.Trail[0] = b.At
		if b.Fast > 0 && rand.IntN(3) == 0 {
			k.fx.add(particle{At: b.At, V: point{between(-0.15, 0.15), between(-0.15, 0.15)},
				Colour: b.TrailColour, Size: 0.35, Life: between(12, 28), Drag: 0.97})
		}
	}
}
