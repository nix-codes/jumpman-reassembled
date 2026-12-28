package hazard

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"
)

// A path network is what the Atari 800 Jumpman's path walkers follow (its
// level 12's NextCommand): moves, and forks where a walker leaves for
// another path if a condition holds as it gets there. The conditions are
// the kind's own: hunters' are the quarter of the screen the player is in.
//
//	"paths": {
//	  "loop": [[3, 0, 12], {"when": "top left", "go": "up"}, [-3, 0, 12], {"go": "loop"}],
//	  "up": [[0, -2, 16], [0, 2, 16], {"go": "loop"}]
//	}
//
// [dx, dy, steps] moves dx, dy pixels a step. {"go": path} goes on with
// another path, from its start, and {"when": condition, "go": path} does
// so if the condition holds. {"rest": steps} stands still for so many.
// Every path ends with a go.
type pathNet struct {
	steps []pathStep
	start map[string]int // each path's first step
}

// pathStep is a move, or a rest, one of 0, 0, or with n 0 a go: to step to, if when (an index of
// the kind's conditions) holds, or always if it's always.
type pathStep struct {
	dx, dy, n int
	to, when  int
}

const (
	always      = -1
	pathMaxMove = 4
)

// parsePaths reads a network whose conditions are called conds.
func parsePaths(paths map[string][]json.RawMessage, conds []string) (*pathNet, error) {
	if len(paths) == 0 {
		return nil, fmt.Errorf(`"paths" is missing`)
	}
	names := make([]string, 0, len(paths))
	for name := range paths {
		names = append(names, name)
	}
	sort.Strings(names)
	net := &pathNet{start: map[string]int{}}
	n := 0
	for _, name := range names {
		net.start[name] = n
		n += len(paths[name])
	}
	for _, name := range names {
		for i, raw := range paths[name] {
			s, err := net.parseStep(raw, conds)
			if err != nil {
				return nil, fmt.Errorf("path %q, step %d: %w", name, i+1, err)
			}
			net.steps = append(net.steps, s)
		}
		if k := len(paths[name]); k == 0 || net.steps[len(net.steps)-1].n != 0 || net.steps[len(net.steps)-1].when != always {
			return nil, fmt.Errorf(`path %q should end with a {"go": path}`, name)
		}
	}
	return net, nil
}

func (net *pathNet) parseStep(raw json.RawMessage, conds []string) (pathStep, error) {
	var move [3]int
	if raw[0] == '[' {
		var all []int
		if err := json.Unmarshal(raw, &all); err != nil || len(all) != 3 {
			return pathStep{}, fmt.Errorf("%s: a move is [dx, dy, steps]", raw)
		}
		copy(move[:], all)
		dx, dy, n := move[0], move[1], move[2]
		if max(dx, -dx, dy, -dy) > pathMaxMove || dx == 0 && dy == 0 {
			return pathStep{}, fmt.Errorf("it moves %d, %d: each should be -%d to %d, not both 0", dx, dy, pathMaxMove, pathMaxMove)
		}
		if n < 1 || n > 255 {
			return pathStep{}, fmt.Errorf("%d steps: it should be 1-255", n)
		}
		return pathStep{dx: dx, dy: dy, n: n}, nil
	}
	var s struct {
		When *string `json:"when"`
		Go   string  `json:"go"`
		Rest *int    `json:"rest"`
	}
	if err := Decode(raw, &s); err != nil {
		return pathStep{}, err
	}
	if s.Rest != nil {
		if s.When != nil || s.Go != "" {
			return pathStep{}, fmt.Errorf(`%s: a "rest" is a step of its own`, raw)
		}
		if *s.Rest < 1 || *s.Rest > 255 {
			return pathStep{}, fmt.Errorf(`"rest" is %d steps: it should be 1-255`, *s.Rest)
		}
		return pathStep{n: *s.Rest}, nil
	}
	to, ok := net.start[s.Go]
	if !ok {
		return pathStep{}, fmt.Errorf(`"go" is %q: there's no such path`, s.Go)
	}
	when := always
	if s.When != nil {
		if when = slices.Index(conds, *s.When); when < 0 {
			return pathStep{}, fmt.Errorf(`"when" is %q: it should be one of %q`, *s.When, conds)
		}
	}
	return pathStep{to: to, when: when}, nil
}

// check walks every way a walker starting on path at x, y can go: each
// place must be one that place allows, and no way goes round without a
// move.
func (net *pathNet) check(path string, x, y int, place func(x, y int) error) error {
	at, ok := net.start[path]
	if !ok {
		return fmt.Errorf(`"path" is %q: there's no such path`, path)
	}
	if err := place(x, y); err != nil {
		return fmt.Errorf("it starts at %w", err)
	}
	type state struct{ at, x, y int }
	seen := map[state]bool{}
	todo := []state{{at, x, y}}
	for len(todo) > 0 {
		s := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if seen[s] {
			continue
		}
		seen[s] = true
		moves, round := net.movesFrom(s.at, nil)
		if round {
			return fmt.Errorf("on path %q it can go round without a move", net.pathOf(s.at))
		}
		for _, m := range moves {
			c := net.steps[m]
			// A straight line stays inside if its ends do.
			to := state{m + 1, s.x + c.n*c.dx, s.y + c.n*c.dy}
			if err := place(to.x, to.y); err != nil {
				return fmt.Errorf("on path %q it goes to %w", net.pathOf(m), err)
			}
			todo = append(todo, to)
		}
	}
	return nil
}

// movesFrom are the moves a walker about to read step at can come to, and
// round is whether it can come back to a step in on, the gos it came by,
// before any.
func (net *pathNet) movesFrom(at int, on []int) (moves []int, round bool) {
	s := net.steps[at]
	switch {
	case s.n != 0:
		return []int{at}, false
	case slices.Contains(on, at):
		return nil, true
	}
	on = append(slices.Clone(on), at)
	moves, round = net.movesFrom(s.to, on)
	if s.when != always && !round {
		var more []int
		more, round = net.movesFrom(at+1, on)
		moves = append(moves, more...)
	}
	return moves, round
}

// pathOf is the name of the path step at is on.
func (net *pathNet) pathOf(at int) string {
	name, from := "", -1
	for n, start := range net.start {
		if start <= at && start > from {
			name, from = n, start
		}
	}
	return name
}

// pathWalker is something walking a network.
type pathWalker struct {
	x, y   int
	at     int // the step of the network it reads next
	dx, dy int // its move, and the steps left of it
	left   int
}

// step takes a step of the walker's move; at its end it reads the next one
// instead, without moving, so a move of n steps takes n+1 (as RobotHandler,
// NextCommand). moved is whether it moved, and forks how many it took:
// holds says whether a condition does.
func (w *pathWalker) step(net *pathNet, holds func(when int) bool) (moved bool, forks int) {
	if w.left > 0 {
		w.left--
		w.x += w.dx
		w.y += w.dy
		return true, 0
	}
	return false, w.read(net, holds)
}

// stride takes a step of the walker's move, at its end the first of the next
// one, so a move of n steps takes n (as PlatformHandler, NextSegment). turned
// is whether it read one.
func (w *pathWalker) stride(net *pathNet) (turned bool) {
	if turned = w.left == 0; turned {
		w.read(net, nil)
	}
	w.left--
	w.x += w.dx
	w.y += w.dy
	return turned
}

// read reads the walker's next move, going where the gos before it say, and
// returns how many forks it took.
func (w *pathWalker) read(net *pathNet, holds func(when int) bool) (forks int) {
	for {
		s := net.steps[w.at]
		w.at++
		switch {
		case s.n != 0:
			w.dx, w.dy, w.left = s.dx, s.dy, s.n
			return forks
		case s.when == always:
			w.at = s.to
		case holds(s.when):
			w.at = s.to
			forks++
		}
	}
}
