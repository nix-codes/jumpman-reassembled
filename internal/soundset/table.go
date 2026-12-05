package soundset

import (
	"fmt"
	"slices"

	"jumpman/internal/sound"
)

// MaxSongs is how many sounds the BIOS's driver can number: an area
// holds a sound's number in 6 bits, and 62 means a cartridge's routine.
const MaxSongs = 61

// A Table is the sound driver's table for a set, and where JMJ's songs
// and the set's own are in it.
type Table struct {
	Songs []sound.Song
	jmj   map[int]int // JMJ's song number -> the table's; nil: the same
	own   int         // the number of the set's first own song
}

// Table is the driver's table for the set, playing events, from JMJ's
// table jmj (the original's songs, then the hazards' own).
//
// JMJ's set has JMJ's table as it is, so that its numbers are the
// original's. Another's has only what it plays: the songs of JMJ's that
// the events it doesn't change use, in JMJ's order, then its own.
func (s *Set) Table(jmj []sound.Song, events []Event) (Table, error) {
	if s == JMJ {
		return Table{Songs: jmj, own: len(jmj) + 1}, nil
	}
	var used []int
	for _, e := range events {
		if !s.Changes(e) {
			used = append(used, e.Uses...)
		}
	}
	slices.Sort(used)
	used = slices.Compact(used)
	t := Table{jmj: map[int]int{}}
	for _, n := range used {
		t.Songs = append(t.Songs, jmj[n-1])
		t.jmj[n] = len(t.Songs)
	}
	t.own = len(t.Songs) + 1
	t.Songs = append(t.Songs, s.Songs...)
	if len(t.Songs) > MaxSongs {
		return Table{}, fmt.Errorf("sound set %s needs %d sounds (%d of its own, %d of JMJ's): the BIOS can number %d", s.Name, len(t.Songs), len(s.Songs), len(used), MaxSongs)
	}
	return t, nil
}

// JMJ is the number in the table of JMJ's song n, or 0 if it isn't in it.
func (t Table) JMJ(n int) int {
	if t.jmj == nil {
		return n
	}
	return t.jmj[n]
}

// Own is the number in the table of the set's own song i (from 0).
func (t Table) Own(i int) int { return t.own + i }
