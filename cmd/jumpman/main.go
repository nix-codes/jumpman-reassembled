// Command jumpman plays Jumpman Junior.
//
// Keys: arrows = joystick, Z/X = left/right fire, 0-9 = keypad, minus or
// numpad * = *, equals or numpad / = #. Jumping is a direction plus Z.
// On the title screen * starts a game and # opens the selection menu.
//
//	jumpman [-bios coleco-bios.rom] [-scale 3] [-play session.txt] [-debug]
//	jumpman -headless -frames 600 [-screenshot out.png] [-wav out.wav]
//
// -bios takes the font from a BIOS dump instead of the stand-in. -play
// replays a session recorded with coleco-reveng (its input by frame),
// then hands over to the keyboard. -debug adds a level picker at the end
// of the selection menu: left and right pick the level, fire starts.
package main

import (
	"encoding/binary"
	"flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"

	"jumpman/internal/game"
	"jumpman/internal/os7"
	"jumpman/internal/psg"
	"jumpman/internal/reference/coleco"
	"jumpman/internal/reference/script"
	"jumpman/internal/vdp"
)

func main() {
	biosPath := flag.String("bios", "", "BIOS dump to take the font from")
	scale := flag.Int("scale", 3, "window scale")
	headless := flag.Bool("headless", false, "run without a window")
	frames := flag.Int("frames", 600, "frames to run with -headless")
	screenshot := flag.String("screenshot", "", "with -headless, save the last frame as a PNG")
	play := flag.String("play", "", "session script to replay")
	wav := flag.String("wav", "", "with -headless, save the sound as a WAV file")
	debug := flag.Bool("debug", false, "add a level picker to the selection menu (#)")
	flag.Parse()

	if *biosPath != "" {
		dump, err := os.ReadFile(*biosPath)
		if err != nil {
			log.Fatal(err)
		}
		if err := os7.UseBIOSFont(dump); err != nil {
			log.Fatal(err)
		}
	}

	m := newMachine()
	m.game.Game.Debug = *debug
	if *play != "" {
		s, err := script.Load(*play)
		if err != nil {
			log.Fatal(err)
		}
		m.script = &s
	}
	if *headless {
		var sound []byte
		stream := psg.Stream{PSG: m.psg, Rate: sampleRate}
		for range *frames {
			if err := m.frame(nil); err != nil {
				log.Fatal(err)
			}
			if *wav != "" {
				buf := make([]byte, sampleRate/60*4)
				stream.Read(buf)
				sound = append(sound, buf...)
			}
		}
		if *wav != "" {
			if err := os.WriteFile(*wav, wavFile(sound), 0o644); err != nil {
				log.Fatal(err)
			}
		}
		if *screenshot != "" {
			if err := m.savePNG(*screenshot); err != nil {
				log.Fatal(err)
			}
		}
		return
	}
	if err := m.playSound(); err != nil {
		log.Fatal(err)
	}
	ebiten.SetWindowSize(vdp.Width**scale, vdp.Height**scale)
	ebiten.SetWindowTitle("Jumpman Junior")
	if err := ebiten.RunGame(m); err != nil {
		log.Fatal(err)
	}
}

// machine is the console: the video and sound chips, the BIOS and the
// game running on them.
type machine struct {
	vdp    vdp.VDP
	psg    *psg.PSG
	bios   os7.BIOS
	game   *game.Runner
	pixels []byte
	script *script.Script // input to replay, if any
	frames int
}

func newMachine() *machine {
	m := &machine{psg: psg.NewPSG(), pixels: make([]byte, vdp.Width*vdp.Height*4)}
	m.bios.VDP = &m.vdp
	m.bios.PSG = m.psg
	m.game = game.Start(&m.bios)
	return m
}

// frame runs one frame of the game, with the script's input while it
// lasts, then live's (if not nil).
func (m *machine) frame(live func() os7.Controller) error {
	switch {
	case m.script != nil && m.frames < m.script.End():
		m.bios.Input[0] = fromScript(m.script.At(m.frames))
	case live != nil:
		m.bios.Input[0] = live()
	default:
		m.bios.Input[0] = os7.Controller{}
	}
	m.frames++
	err := m.game.Frame()
	m.psg.EndFrame()
	return err
}

// fromScript converts a session script's input.
func fromScript(j coleco.Joystick) os7.Controller {
	c := os7.Controller{
		Up: j.Up, Down: j.Down, Left: j.Left, Right: j.Right,
		FireLeft: j.FireLeft, FireRight: j.FireRight,
	}
	if j.Key >= 0 {
		c.Keys[j.Key] = true
	}
	return c
}

func (m *machine) Update() error { return m.frame(keyboard) }

func (m *machine) Draw(screen *ebiten.Image) {
	m.vdp.Render(m.pixels)
	screen.WritePixels(m.pixels)
}

func (m *machine) Layout(int, int) (int, int) { return vdp.Width, vdp.Height }

// keypadKeys maps keyboard keys to keypad keys.
var keypadKeys = map[ebiten.Key]int{
	ebiten.Key0: 0, ebiten.Key1: 1, ebiten.Key2: 2, ebiten.Key3: 3, ebiten.Key4: 4,
	ebiten.Key5: 5, ebiten.Key6: 6, ebiten.Key7: 7, ebiten.Key8: 8, ebiten.Key9: 9,
	ebiten.KeyNumpad0: 0, ebiten.KeyNumpad1: 1, ebiten.KeyNumpad2: 2, ebiten.KeyNumpad3: 3,
	ebiten.KeyNumpad4: 4, ebiten.KeyNumpad5: 5, ebiten.KeyNumpad6: 6, ebiten.KeyNumpad7: 7,
	ebiten.KeyNumpad8: 8, ebiten.KeyNumpad9: 9,
	ebiten.KeyMinus: os7.KeyStar, ebiten.KeyNumpadMultiply: os7.KeyStar,
	ebiten.KeyEqual: os7.KeyHash, ebiten.KeyNumpadDivide: os7.KeyHash,
}

// keyboard reads the keyboard as controller 1.
func keyboard() os7.Controller {
	c := os7.Controller{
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
const sampleRate = 48000

// playSound plays the sound chip's output until the program ends.
func (m *machine) playSound() error {
	p, err := audio.NewContext(sampleRate).NewPlayer(psg.Stream{PSG: m.psg, Rate: sampleRate})
	if err != nil {
		return err
	}
	p.SetBufferSize(50 * time.Millisecond)
	p.Play()
	return nil
}

func (m *machine) savePNG(path string) error {
	img := image.NewRGBA(image.Rect(0, 0, vdp.Width, vdp.Height))
	m.vdp.Render(img.Pix)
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
