// Package script reads and records controller input by frame, so a play
// session can be replayed exactly. The emulator is deterministic: the same
// inputs on the same frames reproduce the same run.
//
// A script is a list of steps, "from-to:input" or "frame:input",
// separated by commas or newlines; frames are inclusive and steps may
// overlap. Inputs: up, down, left, right, fireleft (or fire), fireright,
// key0-key9, keystar, keyhash, and none, which presses nothing but makes
// the script last until its frame. Lines starting with ";" are comments.
//
// A line "poke 7051=05 at 839D" writes $05 to RAM at $7051 every time the
// CPU is about to execute $839D: for starting a game somewhere other than
// where it normally starts.
package script

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"

	"jumpman/internal/reference/coleco"
)

// Step holds an input from frame From to frame To, inclusive.
type Step struct {
	From, To int
	Input    string
}

// Poke writes Value to RAM at Addr whenever the CPU reaches PC.
type Poke struct {
	Addr, PC uint16
	Value    byte
}

func (p Poke) String() string {
	return fmt.Sprintf("poke %04X=%02X at %04X", p.Addr, p.Value, p.PC)
}

// ParsePoke reads "7051=05 at 839D" (the "poke" keyword is optional).
func ParsePoke(s string) (Poke, error) {
	s = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(s), "poke"))
	assign, pc, ok := strings.Cut(s, " at ")
	addr, val, ok2 := strings.Cut(assign, "=")
	if !ok || !ok2 {
		return Poke{}, fmt.Errorf("poke %q: want ADDR=VALUE at PC, in hex", s)
	}
	a, err1 := strconv.ParseUint(strings.TrimSpace(addr), 16, 16)
	v, err2 := strconv.ParseUint(strings.TrimSpace(val), 16, 8)
	p, err3 := strconv.ParseUint(strings.TrimSpace(pc), 16, 16)
	if err1 != nil || err2 != nil || err3 != nil {
		return Poke{}, fmt.Errorf("poke %q: bad hex number", s)
	}
	return Poke{Addr: uint16(a), Value: byte(v), PC: uint16(p)}, nil
}

// Script is a parsed script.
type Script struct {
	Steps []Step
	Pokes []Poke
}

// Parse reads a script.
func Parse(s string) (Script, error) {
	var sc Script
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "poke ") {
			p, err := ParsePoke(line)
			if err != nil {
				return Script{}, err
			}
			sc.Pokes = append(sc.Pokes, p)
			continue
		}
		for _, part := range strings.Split(line, ",") {
			if part = strings.TrimSpace(part); part == "" {
				continue
			}
			frames, input, ok := strings.Cut(part, ":")
			if !ok {
				return Script{}, fmt.Errorf("script step %q: want frames:input", part)
			}
			from, to, isRange := strings.Cut(frames, "-")
			if !isRange {
				to = from
			}
			a, err1 := strconv.Atoi(from)
			b, err2 := strconv.Atoi(to)
			if err1 != nil || err2 != nil || b < a {
				return Script{}, fmt.Errorf("script step %q: bad frame numbers", part)
			}
			if err := apply(&coleco.Joystick{}, input); err != nil {
				return Script{}, err
			}
			sc.Steps = append(sc.Steps, Step{a, b, input})
		}
	}
	return sc, nil
}

// Load reads a script file.
func Load(path string) (Script, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Script{}, err
	}
	s, err := Parse(string(b))
	if err != nil {
		return Script{}, fmt.Errorf("%s: %w", path, err)
	}
	return s, nil
}

// Add appends o's steps and pokes to s.
func (s *Script) Add(o Script) {
	s.Steps = append(s.Steps, o.Steps...)
	s.Pokes = append(s.Pokes, o.Pokes...)
}

// End returns the frame after the script's last input.
func (s Script) End() int {
	end := 0
	for _, st := range s.Steps {
		end = max(end, st.To+1)
	}
	return end
}

// At returns the input on frame f.
func (s Script) At(f int) coleco.Joystick {
	in := coleco.Joystick{Key: -1}
	for _, st := range s.Steps {
		if f >= st.From && f <= st.To {
			apply(&in, st.Input) // validated by Parse
		}
	}
	return in
}

// String formats the script: pokes first, then one step per line in
// frame order.
func (s Script) String() string {
	var b strings.Builder
	for _, p := range s.Pokes {
		fmt.Fprintln(&b, p)
	}
	for _, st := range s.Steps {
		if st.From == st.To {
			fmt.Fprintf(&b, "%d:%s\n", st.From, st.Input)
		} else {
			fmt.Fprintf(&b, "%d-%d:%s\n", st.From, st.To, st.Input)
		}
	}
	return b.String()
}

// Attach makes m apply the script's pokes, keeping any Trap already set.
func (s Script) Attach(m *coleco.Machine) {
	if len(s.Pokes) == 0 {
		return
	}
	trap := m.Trap
	m.Trap = func(pc uint16) bool {
		for _, p := range s.Pokes {
			if pc == p.PC && m.CPU.Interrupt == nil {
				m.Poke(p.Addr, p.Value)
			}
		}
		return trap != nil && trap(pc)
	}
}

func apply(in *coleco.Joystick, name string) error {
	switch name {
	case "none":
	case "up":
		in.Up = true
	case "down":
		in.Down = true
	case "left":
		in.Left = true
	case "right":
		in.Right = true
	case "fire", "fireleft":
		in.FireLeft = true
	case "fireright":
		in.FireRight = true
	case "keystar":
		in.Key = coleco.KeyStar
	case "keyhash":
		in.Key = coleco.KeyHash
	default:
		k, ok := strings.CutPrefix(name, "key")
		n, err := strconv.Atoi(k)
		if !ok || err != nil || n < 0 || n > 9 {
			return fmt.Errorf("unknown input %q", name)
		}
		in.Key = n
	}
	return nil
}

// names returns the inputs held in in.
func names(in coleco.Joystick) []string {
	var out []string
	for _, b := range []struct {
		on   bool
		name string
	}{
		{in.Up, "up"}, {in.Down, "down"}, {in.Left, "left"}, {in.Right, "right"},
		{in.FireLeft, "fireleft"}, {in.FireRight, "fireright"},
	} {
		if b.on {
			out = append(out, b.name)
		}
	}
	switch {
	case in.Key >= 0 && in.Key <= 9:
		out = append(out, fmt.Sprintf("key%d", in.Key))
	case in.Key == coleco.KeyStar:
		out = append(out, "keystar")
	case in.Key == coleco.KeyHash:
		out = append(out, "keyhash")
	}
	return out
}

// Recorder builds a script from the input of each frame.
type Recorder struct {
	open  map[string]int // input held since frame
	steps []Step
	// Pokes are saved with the recorded script, so a replay starts the
	// same way.
	Pokes []Poke
	frame int
}

// NewRecorder returns an empty recorder.
func NewRecorder() *Recorder { return &Recorder{open: map[string]int{}} }

// Frame records the input of the next frame.
func (r *Recorder) Frame(in coleco.Joystick) {
	held := map[string]bool{}
	for _, n := range names(in) {
		held[n] = true
		if _, ok := r.open[n]; !ok {
			r.open[n] = r.frame
		}
	}
	for n, from := range r.open {
		if !held[n] {
			r.steps = append(r.steps, Step{from, r.frame - 1, n})
			delete(r.open, n)
		}
	}
	r.frame++
}

// Script returns the recorded script, closing inputs still held. It ends
// with a "none" step on the last frame, so a replay runs as long as the
// session did.
func (r *Recorder) Script() Script {
	steps := slices.Clone(r.steps)
	for n, from := range r.open {
		steps = append(steps, Step{from, r.frame - 1, n})
	}
	if r.frame > 0 && (Script{Steps: steps}).End() < r.frame {
		steps = append(steps, Step{r.frame - 1, r.frame - 1, "none"})
	}
	slices.SortFunc(steps, func(a, b Step) int {
		if a.From != b.From {
			return a.From - b.From
		}
		return strings.Compare(a.Input, b.Input)
	})
	return Script{Steps: steps, Pokes: slices.Clone(r.Pokes)}
}
