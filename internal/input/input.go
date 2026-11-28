// Package input is the ColecoVision's controllers, read as the BIOS's
// DECODER reads them.
package input

// Controller is what's pressed on one controller.
type Controller struct {
	Up, Down, Left, Right bool
	FireLeft, FireRight   bool
	// Keys are the keypad keys held, indexed 0-9, KeyStar, KeyHash.
	Keys [12]bool
}

// Keypad keys, as Controller.Keys indexes them and Decode returns them.
const (
	KeyStar = 10
	KeyHash = 11
	NoKey   = 15
)

// Joystick direction bits, as Decode returns them.
const (
	StickUp    = 0x01
	StickRight = 0x02
	StickDown  = 0x04
	StickLeft  = 0x08
)

// keypadWires is each key's code on the port: the keypad pulls these
// lines low. The BIOS turns them back into key numbers with keypadKeys.
var keypadWires = [12]byte{0x5, 0x2, 0x8, 0x3, 0xD, 0xC, 0x1, 0xA, 0xE, 0x4, 0x6, 0x9}

// keypadKeys decodes a port's keypad lines into a key ($10F5).
var keypadKeys = [16]byte{15, 6, 1, 3, 9, 0, 10, 15, 2, 11, 7, 15, 5, 4, 8, 15}

// port is the controller's port as the BIOS reads it, inverted: bits 0-3
// are the directions or the keypad lines, bit 6 the fire button.
func (c Controller) port(keypad bool) byte {
	var p byte
	set := func(on bool, bits byte) {
		if on {
			p |= bits
		}
	}
	if keypad {
		for k, held := range c.Keys {
			set(held, keypadWires[k])
		}
		set(c.FireRight, 0x40)
	} else {
		set(c.Up, StickUp)
		set(c.Right, StickRight)
		set(c.Down, StickDown)
		set(c.Left, StickLeft)
		set(c.FireLeft, 0x40)
	}
	return p | 0x80 // bit 7 reads 0 on the port
}

// Decode is DECODER ($1F79): it reads the controller. From the joystick
// (keypad false) it returns the direction bits and the left fire button
// (0x40 when pressed); from the keypad, the key (NoKey if none) and the
// right fire button. (The BIOS also returns the spinner count, which the
// game doesn't use.)
func (c Controller) Decode(keypad bool) (value, fire byte) {
	p := c.port(keypad)
	fire = p & 0x40
	if keypad {
		return keypadKeys[p&0x0F], fire
	}
	return p & 0x0F, fire
}
