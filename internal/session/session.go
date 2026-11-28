// Package session reads the input of a recorded play session (recorded
// with coleco-reveng), so jumpman -play can replay it: the controller's
// input by frame.
//
// A session is a list of steps, "from-to:input" or "frame:input",
// separated by commas or newlines; frames are inclusive and steps may
// overlap. Inputs: up, down, left, right, fireleft (or fire), fireright,
// key0-key9, keystar, keyhash, and none, which presses nothing but makes
// the session last until its frame. Lines starting with ";" are
// comments.
//
// Lines starting with "poke" change the original's RAM, which only the
// comparison tests can do (package reference/script reads them for the
// tests): here they're skipped.
package session

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"jumpman/internal/input"
)

// Session is a session's input.
type Session struct {
	steps []step
}

// step holds an input from frame from to frame to, inclusive.
type step struct {
	from, to int
	input    string
}

// Load reads the session in the file at path.
func Load(path string) (Session, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Session{}, err
	}
	s, err := Parse(string(b))
	if err != nil {
		return Session{}, fmt.Errorf("%s: %w", path, err)
	}
	return s, nil
}

// Parse reads a session.
func Parse(text string) (Session, error) {
	var s Session
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, ";") || strings.HasPrefix(line, "poke ") {
			continue
		}
		for _, part := range strings.Split(line, ",") {
			if part = strings.TrimSpace(part); part == "" {
				continue
			}
			frames, in, ok := strings.Cut(part, ":")
			if !ok {
				return Session{}, fmt.Errorf("step %q: want frames:input", part)
			}
			from, to, isRange := strings.Cut(frames, "-")
			if !isRange {
				to = from
			}
			a, err1 := strconv.Atoi(from)
			b, err2 := strconv.Atoi(to)
			if err1 != nil || err2 != nil || a < 0 || b < a {
				return Session{}, fmt.Errorf("step %q: bad frame numbers", part)
			}
			if _, err := apply(held{key: -1}, in); err != nil {
				return Session{}, err
			}
			s.steps = append(s.steps, step{a, b, in})
		}
	}
	return s, nil
}

// End is the frame after the session's last input.
func (s Session) End() int {
	end := 0
	for _, st := range s.steps {
		end = max(end, st.to+1)
	}
	return end
}

// At is the input on frame f. Of the keypad keys, only the last step's
// counts: a controller's keypad sends one key at a time.
func (s Session) At(f int) input.Controller {
	h := held{key: -1}
	for _, st := range s.steps {
		if f >= st.from && f <= st.to {
			h, _ = apply(h, st.input) // checked by Parse
		}
	}
	if h.key >= 0 {
		h.c.Keys[h.key] = true
	}
	return h.c
}

// held is the input held on a frame: the joystick and buttons, and the
// keypad key (-1 for none).
type held struct {
	c   input.Controller
	key int
}

// apply adds the input called name to h.
func apply(h held, name string) (held, error) {
	switch name {
	case "none":
	case "up":
		h.c.Up = true
	case "down":
		h.c.Down = true
	case "left":
		h.c.Left = true
	case "right":
		h.c.Right = true
	case "fire", "fireleft":
		h.c.FireLeft = true
	case "fireright":
		h.c.FireRight = true
	case "keystar":
		h.key = input.KeyStar
	case "keyhash":
		h.key = input.KeyHash
	default:
		k, ok := strings.CutPrefix(name, "key")
		n, err := strconv.Atoi(k)
		if !ok || err != nil || n < 0 || n > 9 {
			return h, fmt.Errorf("unknown input %q", name)
		}
		h.key = n
	}
	return h, nil
}
