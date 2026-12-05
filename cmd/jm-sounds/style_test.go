package main

import (
	"testing"

	"jumpman/internal/sound"
)

// The driver adds a volume sweep's steps to the attenuation in 4 bits: a
// fade past silent (15) wraps round to loud.
func TestStyleFadesStaySilentAtTheEnd(t *testing.T) {
	notes := []sound.Note{pluck(1, 100, 0, 6), pluck(1, 100, 15, 200)}
	for _, name := range []string{"jump", "fall", "bullet"} {
		songs, err := styled[name].Songs(nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range songs {
			notes = append(notes, s.Notes...)
		}
	}
	for _, n := range notes {
		if n.Kind != sound.VolSwept && n.Kind != sound.BothSwept {
			continue
		}
		att := int(n.Tone >> 12)
		steps := int(n.VolSweep&0x0F) - 1
		if end := att + int(n.VolSweep>>4)*steps; end > 15 {
			t.Errorf("%+v fades to attenuation %d", n, end)
		}
	}
}
