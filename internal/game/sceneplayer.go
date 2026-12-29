package game

import (
	"jumpman/internal/cartridge"
	"jumpman/internal/data"
	"jumpman/internal/pixel"
	"jumpman/internal/scene"
)

// A scene's player on a pixels screen (scene.Player): the Atari 800
// Jumpman's, moved as on a level with "atari_player" (atariplayer.go). None of
// this is in the original.

// scenePlayer is that player, from the first player step to the scene's end.
type scenePlayer struct {
	*scene.Player     // the step that has them, nil in poses
	entry         int // the entry of the input being held
	ticks         int // ticks it has been held
	speed         int // frames a tick: the last player step's
	countdown     int // frames to the next tick
	stick         forcedStick
	poses         []scene.Pose // the poses to come, the first being held
	left          int          // frames left of it
	wasField      playfield
	wasRules      levelRules
	wasJumpman    Jumpman
}

// startPlayer starts a player step.
func (a *sceneAnims) startPlayer(g *Game, p *scene.Player) {
	if a.player == nil {
		a.player = &scenePlayer{wasField: g.field, wasRules: g.rules, wasJumpman: g.Jumpman}
		g.rules = &cartridgeRules{g: g, level: &cartridge.Level{}}
		g.loadSpritePatterns()
		for i, n := range []int{playerSprite1, playerSprite2} {
			c := g.Cartridge.Levels[0].PlayerColours[i]
			if c == 0 {
				c = data.InitialSprites[n-1].Colour & 0x0F
			}
			g.SpriteAttrs[n].Colour = c
		}
		g.forced = &a.player.stick
	}
	pl := a.player
	pl.Player, pl.poses, pl.speed = p, nil, p.Speed
	g.scene.Posed = false
	pl.entry, pl.ticks = 0, 0
	up := 0
	if f := g.atariField(); f != nil { // a jolt goes on
		up = f.up
	}
	g.field = &pixelField{up: up, g: g, level: &data.Level{}, shapes: &pixel.Level{}, pix: g.Screen.Pixels, touch: a.touch,
		atari: &cartridge.AtariPlayer{Ladders: p.Ladders, Ropes: p.Ropes}, held: p.Held}
	if p.Behind {
		g.Screen.SpritesBehind = true
	}
	if f := p.From; f != nil {
		g.Jumpman = Jumpman{Y: byte(f.Y)}
		g.atariTo(pixel.Clock(f.X-1), 0)
		g.atariStart()
		g.setPlayerFrame(patternStanding)
		if pl.countdown = p.First; p.First == 0 {
			pl.countdown = p.Speed
		}
		a.drawPlayer(g)
	}
	pl.hold()
}

// startPoses starts a poses step.
func (a *sceneAnims) startPoses(g *Game, poses []scene.Pose) {
	pl := a.player
	pl.Player, pl.poses = nil, poses
	g.scene.Posed = true
	pl.pose(g)
	a.drawPlayer(g)
}

// pose takes up the first of the poses.
func (pl *scenePlayer) pose(g *Game) {
	p := pl.poses[0]
	pl.left = p.Frames
	g.atariStep(int8(p.DX), 0)
	g.Jumpman.Atari.Picture = byte(p.Picture)
	g.setPlayerFrame(atariFrames[p.Picture])
}

func (pl *scenePlayer) done() bool { return pl.Player == nil || pl.entry >= len(pl.Input) }

// hold holds the joystick as the entry says, or lets it go after the last.
func (pl *scenePlayer) hold() {
	pl.stick = forcedStick{}
	if pl.done() {
		return
	}
	e := pl.Input[pl.entry]
	pl.stick.stick = scene.Sticks[e.Stick]
	if e.Fire {
		pl.stick.fire = fireButton
	}
}

func (pl *scenePlayer) next() {
	pl.entry++
	pl.ticks = 0
	pl.hold()
}

// frame is a frame of the player's: what they touch, as the last frame showed
// it, and on a tick their move, then whether that ends the entry. (MovePlayer
// goes by the collisions of the frame before it.)
func (pl *scenePlayer) frame(g *Game) {
	pl.countdown--
	tick := pl.countdown == 0
	if tick {
		pl.countdown = pl.speed
	}
	if pl.Player == nil {
		if pl.left--; pl.left == 0 && len(pl.poses) > 1 {
			pl.poses = pl.poses[1:]
			pl.pose(g)
		}
		return
	}
	g.silent = pl.Silent
	defer func() { g.silent = false }()
	g.field.look(false)
	if g.fallStep() { // off the screen: they don't come back
		pl.entry = len(pl.Input)
		pl.hold()
		return
	}
	if tick {
		g.atariTick()
		if !pl.done() {
			pl.ticks++
			if t := pl.Input[pl.entry].Ticks; t > 0 && pl.ticks >= t {
				pl.next()
			}
		}
	}
	for !pl.done() {
		u := pl.Input[pl.entry].Until
		if u == nil || !u.At(g.Jumpman.X, g.Jumpman.Y) {
			break
		}
		pl.next()
	}
}

// drawPlayer draws the player, and the paths' sprites behind them.
func (a *sceneAnims) drawPlayer(g *Game) {
	g.spriteListReset()
	g.addPlayer()
	a.addPaths(g)
	g.updateSprites()
	g.Screen.Up = a.field(g).up
}

// field is the playfield the player is on.
func (a *sceneAnims) field(g *Game) *pixelField { return g.field.(*pixelField) }

// playerFrame is a frame of the player's and of a jolt.
func (a *sceneAnims) playerFrame(g *Game) {
	if a.player == nil {
		return
	}
	a.player.frame(g)
	up := 0
	if a.jolt.Frames > 0 {
		a.jolt.Frames--
		up = a.jolt.Lines
	}
	a.field(g).up = up
	g.scene.Jolted = up > 0
	a.drawPlayer(g)
}

// sceneLower runs a lower step.
func (g *Game) sceneLower(l *scene.Lower, a *sceneAnims) {
	f := pixelField{pix: g.Screen.Pixels, touch: a.touch}
	for i := range l.Times {
		for range l.Frames {
			if !g.sceneFrame(a) {
				return
			}
		}
		f.lower(l.X, l.Y+i*l.By, l.Width, l.Height, l.By)
		g.scene.lowered(l, i)
	}
}

// endPlayer: at the scene's end the joystick is the controller's again, and
// the playfield and the rules the game's.
func (a *sceneAnims) endPlayer(g *Game) {
	if a.player == nil {
		return
	}
	g.forced = nil
	g.field, g.rules = a.player.wasField, a.player.wasRules
	g.Jumpman = a.player.wasJumpman
	g.Screen.Up, g.Screen.SpritesBehind = 0, false
}
