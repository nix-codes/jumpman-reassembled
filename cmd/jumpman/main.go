// Command jumpman is Jumpman Reassembled: it plays Jumpman, Jumpman Junior, or
// another cartridge of levels.
//
// It starts with a menu of the cartridges that come with the game. -cartridge plays a cartridge file
// instead, without the menu. Escape during play goes back to the menu; in a
// game it asks first, as * and # do.
//
// Keys: arrows = joystick, Z/X = left/right fire, 0-9 = keypad, minus or
// numpad * = *, equals or numpad / = #. Jumping is a direction plus Z.
// On the title screen * starts a game and # opens the selection menu.
//
//	jumpman [-scale N] [-fullscreen] [-cartridge file.json] [-level N [-speed N]] [-play session.txt] [-debug] [-modern=false] [-sound sid]
//	jumpman -headless -frames 600 [-cartridge file.json] [-screenshot out.png] [-wav out.wav]
//
// -level plays one level of the cartridge (Jumpman Junior's, without
// -cartridge), for one player at -speed, without the title or the menus,
// as an editor tries a level out: when the last bomb is taken or the
// last life lost, * (or #) plays it again.
//
// -play replays a session recorded with coleco-reveng (its input by
// frame), then hands over to the keyboard. -debug adds a debug menu on
// F10 at any time, which pauses the game:
// up and down pick an item, left and right the level or infinite lives on
// or off, Enter (or Z, X) chooses, F10 or Escape closes it. N and P go to
// the next level and the one before, with the lives and score as they are.
//
// The game starts with modern graphics and sound the first time, then with
// what F9 left on the last time; -modern or -modern=false picks for this run.
// With -headless they're the original's, unless -modern is there.
// The modern look is Jumpman Junior with modern graphics
// (package modern), and its
// 12 levels with modern sound (package modernsound), and Jumpman
// with modern graphics, the menus included, and modern sound on its levels;
// F9 fades between them and the original's at any time. -sound picks one of
// the modern sounds, and F8 goes to the next, its name in the window's title.
// The game itself is the same. With -headless too, a window opens for a
// moment: the graphics need the graphics card.
package main

import (
	"encoding/binary"
	"flag"
	"fmt"
	"image"
	"image/png"
	"io"
	"log"
	"os"
	"sync/atomic"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"jumpman/internal/cartridge"
	"jumpman/internal/game"
	"jumpman/internal/input"
	"jumpman/internal/modern"
	"jumpman/internal/modernsound"
	"jumpman/internal/psg"
	"jumpman/internal/screen"
	"jumpman/internal/session"
)

func main() {
	scale := flag.Int("scale", 0, "window scale (0: the largest that fits the monitor)")
	fullscreen := flag.Bool("fullscreen", false, "start full screen (F11 or Alt+Enter toggles)")
	headless := flag.Bool("headless", false, "run without a window")
	frames := flag.Int("frames", 600, "frames to run with -headless")
	screenshot := flag.String("screenshot", "", "with -headless, save the last frame as a PNG")
	play := flag.String("play", "", "session script to replay")
	wav := flag.String("wav", "", "with -headless, save the sound as a WAV file")
	debug := flag.Bool("debug", false, "add a debug menu on F10 (levels, infinite lives), and N and P for the next level and the one before")
	cartPath := flag.String("cartridge", "", "play the cartridge in this JSON file, without the cartridge menu")
	level := flag.Int("level", 0, "play only this level of the cartridge, for one player")
	speed := flag.Int("speed", 3, "with -level, the player's speed, 1-8 (frames between game-speed ticks)")
	lives := flag.Int("lives", 0, "with -level, the lives the player starts with, 1-9 (default the cartridge's: 4, or 7 for Jumpman), which choose among a level's variants")
	report := flag.Bool("report", false, "with -cartridge, print how its levels drawn in pixels fit the ColecoVision, and exit")
	modernLook := flag.Bool("modern", false, "start with modern graphics and sound, or with -modern=false the original's (F9 toggles; default what was on last time, modern the first; with -headless the original's)")
	soundKind := flag.String("sound", "ensemble", "Junior's modern sound: ensemble, or sid, saws or sync, after the Commodore 64's (F8 goes to the next)")
	flag.Parse()

	m := newMachine()
	m.debug = *debug
	m.modern = *modernLook
	modernGiven := false
	flag.Visit(func(f *flag.Flag) { modernGiven = modernGiven || f.Name == "modern" })
	if !modernGiven && !*headless {
		m.modern = lastModern()
	}
	m.fade.set(m.modern)
	kind, ok := modernsound.KindNamed(*soundKind)
	if !ok {
		log.Fatalf("-sound: there's no sound %q", *soundKind)
	}
	m.choose(kind)
	m.keepScores = !*headless && *play == ""
	m.pick.carts = cartridge.Included()
	var cart *cartridge.Cartridge
	if *cartPath != "" {
		c, err := cartridge.Load(*cartPath)
		if err != nil {
			log.Fatal(err)
		}
		cart = c
		m.pick.carts = append(m.pick.carts, c)
		if *report {
			fmt.Print(c.Report())
			return
		}
		// Levels drawn in pixels may go past the machine's limits: the
		// game plays them anyway, and says so.
		for _, w := range c.Warnings() {
			log.Printf("%s: %s (more with -report)", *cartPath, w)
		}
	} else if *report {
		log.Fatal("-report needs -cartridge")
	}
	if *play != "" {
		s, err := session.Load(*play)
		if err != nil {
			log.Fatal(err)
		}
		m.script = &s
	}
	choose := cart == nil && !*headless && m.script == nil && *level == 0
	if cart == nil {
		cart = cartridge.Default()
	}
	if *level != 0 {
		if *lives == 0 {
			*lives = cart.StartLives()
		}
		m.levelPlay = &game.LevelPlay{Level: byte(*level), Speed: byte(*speed), Lives: byte(*lives)}
	}
	if choose {
		m.picking = true
	} else if err := m.start(cart); err != nil {
		log.Fatal(err)
	}
	if *headless {
		var sound []byte
		for range *frames {
			if err := m.frame(nil); err != nil {
				log.Fatal(err)
			}
			m.look.Update(m.game.Game)
			if *wav != "" {
				buf := make([]byte, sampleRate/60*4)
				m.sound.Read(buf)
				sound = append(sound, buf...)
			}
		}
		if *wav != "" {
			if err := os.WriteFile(*wav, wavFile(sound), 0o644); err != nil {
				log.Fatal(err)
			}
		}
		if *screenshot != "" {
			save := m.savePNG
			if m.showsModern() {
				save = m.saveModernPNG
			}
			if err := save(*screenshot); err != nil {
				log.Fatal(err)
			}
		}
		return
	}
	if err := m.playSound(); err != nil {
		log.Fatal(err)
	}
	if *scale <= 0 {
		*scale = fitScale()
	}
	ebiten.SetWindowSize(screen.Width**scale, screen.Height**scale)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetFullscreen(*fullscreen)
	ebiten.SetWindowTitle(projectName)
	if err := ebiten.RunGame(m); err != nil {
		log.Fatal(err)
	}
}

// choose has the modern sound be of kind k.
func (m *machine) choose(k modernsound.Kind) {
	m.soundKind = k
	m.sound.Choose(k)
}

// fitScale is the largest whole scale at which the window fits the
// monitor, leaving room for the title bar and the taskbar.
func fitScale() int {
	w, h := ebiten.Monitor().Size()
	scale := min(w*9/10/screen.Width, h*85/100/screen.Height)
	return max(scale, 1)
}

// machine is the console: the sound chip, the controllers and the game
// running on them, which has the screen.
type machine struct {
	psg    *psg.PSG
	input  [2]input.Controller // the controllers
	game   *game.Runner
	pixels []byte
	script *session.Session // input to replay, if any
	frames int

	debug bool        // -debug: F10 opens the debug menu
	menu  overlay     // the debug menu
	leave leaveBox    // the question before a key ends the game
	muted atomic.Bool // the sound is off (while a menu is open)

	enterKey, enterLeft int // the keypad key Enter holds now, and for how many frames more (enterStarts)

	pick    cartMenu // the cartridge menu
	picking bool     // the cartridge menu is open, and no game is running

	levelPlay *game.LevelPlay // -level: the first game is a level play

	keepScores bool // high scores are kept in a file: not with -headless or -play

	sound     *modernsound.Sound // the original's sound, or the modern one
	soundKind modernsound.Kind   // which modern one
	modern    bool               // the modern graphics and sound are on, for the levels they're for
	look      modern.Look        // kept up to date even when they're off
	fade      fade               // from the original's picture to the modern one, when F9 is pressed
	large     bool               // the screen is as large as the window, for the modern graphics
	classic   *ebiten.Image      // the original's picture, when the screen is larger
}

// showsModern reports whether the screen shows the modern graphics now, if
// only faintly.
func (m *machine) showsModern() bool {
	return m.fade.at > 0 && (m.picking || modern.Shows(m.game.Game))
}

func newMachine() *machine {
	chip := psg.NewPSG()
	return &machine{
		psg:    chip,
		sound:  modernsound.New(psg.Stream{PSG: chip, Rate: sampleRate}),
		pixels: make([]byte, screen.Width*screen.Height*4),
	}
}

// start powers the console on with cart in it (the original if nil): a
// level play of it with -level, else a game.
func (m *machine) start(cart *cartridge.Cartridge) error {
	if m.levelPlay != nil {
		r, err := game.StartLevel(cart, m.psg, &m.input, *m.levelPlay)
		if err != nil {
			return err
		}
		m.game = r
	} else {
		m.game = game.Start(cart, m.psg, &m.input)
		if m.keepScores {
			keepScores(m.game.Game)
		}
	}
	m.game.Game.InfiniteLives = m.menu.infinite
	m.frames = 0
	m.picking = false
	m.muted.Store(false)
	return nil
}

// stop powers the console off and opens the cartridge menu.
func (m *machine) stop() {
	m.game.Stop()
	m.game = nil
	m.leave.open = false
	m.script = nil    // a session replays once, from power on
	m.levelPlay = nil // the menu's cartridges are played as games
	m.picking = true
	m.muted.Store(true)
}

// frame runs one frame of the game, with the script's input while it
// lasts, then live's (if not nil).
func (m *machine) frame(live func() input.Controller) error {
	switch {
	case m.script != nil && m.frames < m.script.End():
		m.input[0] = m.script.At(m.frames)
	case live != nil:
		m.input[0] = live()
	default:
		m.input[0] = input.Controller{}
	}
	m.frames++
	err := m.game.Frame()
	m.psg.EndFrame()
	if err == nil {
		m.sound.Update(m.game.Game, m.modern)
	}
	return err
}

// Update runs a frame of the game, unless the debug menu is open: then
// the game waits, silent, and the keys go to the menu.
func (m *machine) Update() error {
	alt := ebiten.IsKeyPressed(ebiten.KeyAlt)
	if inpututil.IsKeyJustPressed(ebiten.KeyF11) || alt && inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF9) {
		m.modern = !m.modern
		if err := saveModern(m.modern); err != nil {
			log.Printf("the graphics chosen won't be remembered: %v", err)
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF8) {
		m.choose(m.soundKind.Next())
		ebiten.SetWindowTitle(projectName + " - sound: " + m.soundKind.String())
	}
	m.fade.step(m.modern)
	if m.picking {
		m.muted.Store(true)
		for key, k := range menuKeys {
			if inpututil.IsKeyJustPressed(key) {
				if cart := m.pick.press(k); cart != nil {
					return m.start(cart)
				}
			}
		}
		m.look.UpdateCarts(m.pick.modern())
		return nil
	}
	if m.leave.open {
		for key, k := range leaveKeys {
			if inpututil.IsKeyJustPressed(key) {
				m.answerLeave(k)
			}
		}
		return nil
	}
	if !m.menu.open {
		for key, by := range endKeys {
			if inpututil.IsKeyJustPressed(key) && m.pressEnd(by) {
				return nil
			}
		}
	}
	if m.debug && inpututil.IsKeyJustPressed(ebiten.KeyF10) && !m.menu.open {
		m.menu.show(m.game.Game.Level, m.game.Game.Cartridge)
		m.muted.Store(true)
		return nil
	}
	if m.debug && !m.menu.open {
		for key, by := range levelKeys {
			if inpututil.IsKeyJustPressed(key) {
				m.game.MoveLevel(by)
			}
		}
	}
	if m.menu.open {
		for key, k := range menuKeys {
			if inpututil.IsKeyJustPressed(key) {
				if level := m.menu.press(k); level != 0 {
					m.game.GoToLevel(level)
				}
			}
		}
		m.game.Game.InfiniteLives = m.menu.infinite
		if !m.menu.open {
			m.muted.Store(false)
		}
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyPause) {
		m.game.Game.PauseKey()
	}
	enter := inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter)
	m.play(func() input.Controller { return m.enterStarts(m.withoutEnd(keyboard()), enter) })
	return nil
}

// enterHeld is how many frames a press of Enter holds a keypad key: the game
// looks at the keypad every 6 while it waits.
const enterHeld = 8

// enterStarts is c, with a keypad key held too for a moment once Enter has been
// pressed: at Junior's title #, which starts a game there, and once a game is
// over *, which plays again. No keyboard has them where one would look. In play,
// where * starts again too, Enter does nothing.
func (m *machine) enterStarts(c input.Controller, enter bool) input.Controller {
	key := -1
	if p := m.game.Game.Page(); p != nil && p.Kind == game.TitlePage {
		key = input.KeyHash
	} else if p != nil && p.Over {
		key = input.KeyStar
	}
	if key != m.enterKey {
		m.enterKey, m.enterLeft = key, 0
	}
	if enter && key >= 0 {
		m.enterLeft = enterHeld
	}
	if m.enterLeft > 0 {
		m.enterLeft--
		c.Keys[key] = true
	}
	return c
}

// play runs a frame of the game with live's input. If the game has
// stopped (a panic: a bug, in the game or in a cartridge's hazard), the
// error goes to the log, and the cartridge menu opens and says so.
func (m *machine) play(live func() input.Controller) {
	if err := m.frame(live); err != nil {
		log.Print(err)
		m.stop()
		m.pick.problem = err.Error()
		return
	}
	m.look.Update(m.game.Game)
}

// levelKeys are -debug's keys for the next level and the one before.
var levelKeys = map[ebiten.Key]int{ebiten.KeyN: 1, ebiten.KeyP: -1}

// menuKeys are the keys the debug menu answers.
var menuKeys = map[ebiten.Key]menuKey{
	ebiten.KeyArrowUp: keyUp, ebiten.KeyArrowDown: keyDown,
	ebiten.KeyArrowLeft: keyLeft, ebiten.KeyArrowRight: keyRight,
	ebiten.KeyEnter: keyOK, ebiten.KeyNumpadEnter: keyOK,
	ebiten.KeyZ: keyOK, ebiten.KeyX: keyOK,
	ebiten.KeyF10: keyClose, ebiten.KeyEscape: keyClose,
}

func (m *machine) Draw(dst *ebiten.Image) {
	m.fade.drawn = true
	if m.showsModern() && m.large { // else Layout enlarges it on the next frame
		err := m.drawModern(dst)
		if err == nil {
			if over := m.fade.classic(); over > 0 {
				m.renderClassic()
				m.drawClassic(dst, over)
			}
			return
		}
		log.Printf("modern graphics: %v", err)
		m.modern = false
		m.fade.set(false)
	}
	m.renderClassic()
	if dst.Bounds().Dx() == screen.Width && dst.Bounds().Dy() == screen.Height {
		dst.WritePixels(m.pixels)
		return
	}
	// The screen is still as large as the modern graphics had it: Layout
	// changes it on the next frame.
	m.drawClassic(dst, 1)
}

// drawModern draws what shows, the menus too, with the modern graphics.
func (m *machine) drawModern(dst *ebiten.Image) error {
	switch {
	case m.picking:
		return m.look.DrawCarts(dst)
	case m.menu.open:
		return m.look.DrawBox(dst, m.game.Game, m.menu.modern())
	case m.leave.open:
		return m.look.DrawBox(dst, m.game.Game, m.leave.box())
	}
	return m.look.Draw(dst, m.game.Game)
}

// renderClassic draws the same as the original's screen, into m.pixels.
func (m *machine) renderClassic() {
	if m.picking {
		m.pick.draw(m.pixels)
		return
	}
	m.game.Game.Screen.Render(m.pixels)
	if m.menu.open {
		m.menu.draw(m.pixels)
	}
	if m.leave.open {
		drawBox(m.pixels, m.leave.box())
	}
}

// drawClassic draws m.pixels over dst, a larger screen, as Ebitengine scales
// them up when they're the screen. alpha is how much they cover it.
func (m *machine) drawClassic(dst *ebiten.Image, alpha float32) {
	if m.classic == nil {
		m.classic = ebiten.NewImage(screen.Width, screen.Height)
	}
	m.classic.WritePixels(m.pixels)
	w, h := float64(dst.Bounds().Dx()), float64(dst.Bounds().Dy())
	scale := min(w/screen.Width, h/screen.Height)
	o := &ebiten.DrawImageOptions{Filter: ebiten.FilterPixelated}
	o.ColorScale.ScaleAlpha(alpha)
	o.GeoM.Scale(scale, scale)
	o.GeoM.Translate((w-scale*screen.Width)/2, (h-scale*screen.Height)/2)
	dst.DrawImage(m.classic, o)
}

// Layout: the original's screen, which Ebitengine scales up, or for the
// modern graphics every pixel of the window.
func (m *machine) Layout(w, h int) (int, int) {
	m.large = m.showsModern()
	if m.large {
		scale := ebiten.Monitor().DeviceScaleFactor()
		return max(1, int(float64(w)*scale)), max(1, int(float64(h)*scale))
	}
	return screen.Width, screen.Height
}

// keypadKeys maps keyboard keys to keypad keys.
var keypadKeys = map[ebiten.Key]int{
	ebiten.Key0: 0, ebiten.Key1: 1, ebiten.Key2: 2, ebiten.Key3: 3, ebiten.Key4: 4,
	ebiten.Key5: 5, ebiten.Key6: 6, ebiten.Key7: 7, ebiten.Key8: 8, ebiten.Key9: 9,
	ebiten.KeyNumpad0: 0, ebiten.KeyNumpad1: 1, ebiten.KeyNumpad2: 2, ebiten.KeyNumpad3: 3,
	ebiten.KeyNumpad4: 4, ebiten.KeyNumpad5: 5, ebiten.KeyNumpad6: 6, ebiten.KeyNumpad7: 7,
	ebiten.KeyNumpad8: 8, ebiten.KeyNumpad9: 9,
	ebiten.KeyMinus: input.KeyStar, ebiten.KeyNumpadMultiply: input.KeyStar,
	ebiten.KeyEqual: input.KeyHash, ebiten.KeyNumpadDivide: input.KeyHash,
	ebiten.KeyBackspace: input.KeyHash,
}

// keyboard reads the keyboard as controller 1.
func keyboard() input.Controller {
	c := input.Controller{
		Up:        ebiten.IsKeyPressed(ebiten.KeyArrowUp),
		Down:      ebiten.IsKeyPressed(ebiten.KeyArrowDown),
		Left:      ebiten.IsKeyPressed(ebiten.KeyArrowLeft),
		Right:     ebiten.IsKeyPressed(ebiten.KeyArrowRight),
		FireLeft:  ebiten.IsKeyPressed(ebiten.KeyZ),
		FireRight: ebiten.IsKeyPressed(ebiten.KeyX),
	}
	for k, n := range keypadKeys {
		if ebiten.IsKeyPressed(k) {
			c.Keys[n] = true
		}
	}
	return c
}

// sampleRate is the audio output rate.
const sampleRate = modernsound.Rate

// playSound plays the game's sound until the program ends.
func (m *machine) playSound() error {
	stream := mutable{m.sound, &m.muted}
	p, err := audio.NewContext(sampleRate).NewPlayer(stream)
	if err != nil {
		return err
	}
	p.SetBufferSize(50 * time.Millisecond)
	p.Play()
	return nil
}

// mutable is the sound stream, silent while muted. Muted, it leaves the
// sound alone, so it goes on where it was when unmuted.
type mutable struct {
	io.Reader
	muted *atomic.Bool
}

func (s mutable) Read(buf []byte) (int, error) {
	if s.muted.Load() {
		n := len(buf) &^ 3
		clear(buf[:n])
		return n, nil
	}
	return s.Reader.Read(buf)
}

func (m *machine) savePNG(path string) error {
	img := image.NewRGBA(image.Rect(0, 0, screen.Width, screen.Height))
	m.game.Game.Screen.Render(img.Pix)
	return writePNG(path, img)
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// modernShotScale is how many times the original's size saveModernPNG's
// picture is.
const modernShotScale = 5

// saveModernPNG saves the modern graphics' picture. It opens a window for
// as long as that takes.
func (m *machine) saveModernPNG(path string) error {
	s := &shot{m: m}
	ebiten.SetWindowSize(screen.Width, screen.Height)
	ebiten.SetWindowTitle(projectName + ": screenshot")
	if err := ebiten.RunGameWithOptions(s, &ebiten.RunGameOptions{InitUnfocused: true}); err != nil {
		return err
	}
	if s.err != nil {
		return s.err
	}
	return writePNG(path, s.img)
}

// shot draws the modern graphics once, into img, then ends.
type shot struct {
	m   *machine
	img *image.RGBA
	err error
}

func (s *shot) Update() error {
	if s.img != nil || s.err != nil {
		return ebiten.Termination
	}
	return nil
}

func (s *shot) Draw(*ebiten.Image) {
	if s.img != nil || s.err != nil {
		return
	}
	dst := ebiten.NewImage(screen.Width*modernShotScale, screen.Height*modernShotScale)
	if s.err = s.m.look.Draw(dst, s.m.game.Game); s.err != nil {
		return
	}
	s.img = image.NewRGBA(dst.Bounds())
	dst.ReadPixels(s.img.Pix)
}

func (s *shot) Layout(int, int) (int, int) { return screen.Width, screen.Height }

// wavFile wraps 16-bit stereo samples at sampleRate in a WAV header.
func wavFile(samples []byte) []byte {
	le := binary.LittleEndian
	h := make([]byte, 44)
	copy(h, "RIFF")
	le.PutUint32(h[4:], uint32(36+len(samples)))
	copy(h[8:], "WAVEfmt ")
	le.PutUint32(h[16:], 16)
	le.PutUint16(h[20:], 1) // PCM
	le.PutUint16(h[22:], 2) // stereo
	le.PutUint32(h[24:], sampleRate)
	le.PutUint32(h[28:], sampleRate*4)
	le.PutUint16(h[32:], 4)
	le.PutUint16(h[34:], 16)
	copy(h[36:], "data")
	le.PutUint32(h[40:], uint32(len(samples)))
	return append(h, samples...)
}
