package hazard

import (
	"encoding/json"
	"fmt"

	"jumpman/internal/screen"
)

// Keys go round on paths (paths.go) and open the level's second screen: they
// kill on touch, until enough bombs are taken; then they change colour, and one
// the player touches opens it. Modelled on the Atari 800 Jumpman's level 30,
// GRAND PUZZLE III (KeyHandler, KeyHook, KeyCatchable). Only on a level with a
// "second_screen".
//
//	{"kind": "keys", "after": 8, "caught_colour": 10,
//	 "keys": [{"x": 146, "y": 80, "colour": 13, "path": "round"}],
//	 "paths": {"round": [[-2, 0, 18], {"rest": 1}, [0, 2, 39], {"go": "round"}]}}
//
// "keys" and "paths" are the platforms'. After "after" bombs of the level
// (1-255) the keys can be caught, and are in "caught_colour" (2-15; 10, dark
// yellow, if left out).
//
// As in that game, there's no chance in it:
//   - they take a step every game-speed tick, by a count of their own that
//     goes on through the player's falls, and show before the first too;
//   - they stand still from a death until the next life starts, where they
//     are, and once the last bomb is taken, but while they or a bullet touch
//     the player (DeadFrame);
//   - what a key's picture touches on the screen counts, to the pixel, by the
//     player's body (World.TouchesPlayer), looked at every frame. A falling
//     player catches a key too, and falls on on the second screen.
type keys struct {
	rounds
	after  int
	colour byte // once they can be caught

	taken  int  // bombs
	hit    bool // one that kills has touched the player since the last tick
	dead   bool // one touched them in the last DeadFrame
	caught bool
}

const (
	keyPattern   = 0xA4
	keyClocks    = 8
	keyHeight    = 8
	keyColour    = 10
	maxKeysAfter = 255
)

// keyArt is their picture (KeyGfx's 4th frame), a character a colour clock wide and a line high.
var keyArt = []string{
	"########", "########", "##....##", "##....##", "##....##", "##....##", "########", "########",
}

func init() {
	Register(Kind{Name: "keys", New: newKeys, Slots: []byte{keyPattern}, Sprites: clockSprites([][]string{keyArt})})
}

func newKeys(settings []byte, _ Level) (Hazard, error) {
	var s struct {
		After  int                          `json:"after"`
		Colour *int                         `json:"caught_colour"`
		Keys   []roundStart                 `json:"keys"`
		Paths  map[string][]json.RawMessage `json:"paths"`
	}
	if err := Decode(settings, &s); err != nil {
		return nil, err
	}
	if s.After < 1 || s.After > maxKeysAfter {
		return nil, fmt.Errorf(`"after" is %d: it should be 1-%d, the bombs to take before a key can be caught`, s.After, maxKeysAfter)
	}
	k := &keys{after: s.After, colour: keyColour}
	if s.Colour != nil {
		if *s.Colour < 2 || *s.Colour > 15 {
			return nil, fmt.Errorf(`"caught_colour" is %d: it should be 2-15`, *s.Colour)
		}
		k.colour = byte(*s.Colour)
	}
	var err error
	if k.rounds, err = newRounds("key", s.Keys, s.Paths, keyClocks, keyHeight); err != nil {
		return nil, err
	}
	return k, nil
}

func (k *keys) Sprites() int { return len(k.p) }

func (k *keys) Start(w World) {
	k.start(w)
	k.out = true
	k.taken, k.hit, k.dead, k.caught = 0, false, false, false
}

// Restart: what killed the player is over; the keys stay where they are.
func (k *keys) Restart(World) { k.hit, k.woken = false, waking{} }

// BombTaken: with enough of them, the keys can be caught from the next frame on.
func (k *keys) BombTaken(World, int, int) { k.taken++ }

func (k *keys) golden() bool { return k.taken >= k.after }

// Frame: a look at what touches, and on their tick a step.
func (k *keys) Frame(w World) {
	k.woken = waking{}
	if k.touch(w) {
		if k.golden() {
			k.caught = true
		} else {
			k.hit = true
		}
	}
	k.began = true
	k.count(w, true)
}

// DeadFrame: they stand still, their ticks going on, but as in that game a
// touch that would kill, a bullet's too, sets them going (waking).
func (k *keys) DeadFrame(w World, p DeadPhase) {
	if k.began {
		k.dead = !k.golden() && k.touch(w)
		on, _ := k.woken.dead(w, k.dead || w.BulletTouches(), p)
		k.count(w, on)
	}
}

// Wakes: their touch sets the bullets going too.
func (k *keys) Wakes() bool { return k.dead }

// touch: whether what the last frame showed touches the player.
func (k *keys) touch(w World) bool {
	for _, o := range k.p {
		if w.TouchesPlayer(keyArt, clockPixel(o.x), o.y) {
			return true
		}
	}
	return false
}

// Tick: a touch counts until the next tick's look at Touches.
func (k *keys) Tick(World) { k.hit = false }

func (k *keys) Touches(_, _ byte) bool { return k.hit }

// Opened: one has been caught.
func (k *keys) Opened() bool { return k.caught }

func (k *keys) OpensAfter() int { return k.after }

func (k *keys) Draw(s []screen.Sprite) {
	for i, o := range k.p {
		s[i] = screen.Sprite{X: byte(clockPixel(o.x)), Y: byte(o.y - 1), Pattern: keyPattern, Colour: o.colour}
		if k.golden() {
			s[i].Colour = k.colour
		}
	}
}
