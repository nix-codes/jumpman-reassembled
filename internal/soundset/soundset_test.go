package soundset

import (
	"fmt"
	"slices"
	"testing"
)

// TestPlay: a set plays its own sounds for the events it changes, JMJ's
// for the others.
func TestPlay(t *testing.T) {
	var played []int
	c := Context{
		Play:   func(n int) { played = append(played, n) },
		Own:    func(i int) { played = append(played, 100+i) },
		Random: func() byte { return 0x05 },
	}
	s := &Set{Name: "test", Events: map[string]Sounds{Jump.Name: func(c Context) { c.Own(2) }}}
	for _, e := range []Event{Jump, Death, LevelEnd} {
		s.Play(e, c)
	}
	// The jump the set's own sound 2, the death JMJ's 9+10, the level's
	// end JMJ's tune 5+6 (0x05&6 + 1).
	if want := []int{102, 9, 10, 5, 6}; !slices.Equal(played, want) {
		t.Errorf("played %v, want %v", played, want)
	}
	if !s.Changes(Jump) || s.Changes(Death) {
		t.Error("Changes is wrong")
	}
}

func TestLookup(t *testing.T) {
	if s, err := Lookup(Default); err != nil || s != JMJ {
		t.Errorf("Lookup(%q) = %v, %v", Default, s, err)
	}
	if _, err := Lookup("nope"); err == nil {
		t.Error("Lookup of an unknown set succeeded")
	}
}

// TestJMLevelEnd: JM's level end plays the tune of TuneTable's entry
// for the random number's low 4 bits.
func TestJMLevelEnd(t *testing.T) {
	for r := range 256 {
		var own []int
		c := Context{Own: func(i int) { own = append(own, i) }, Random: func() byte { return byte(r) }}
		JM.Play(LevelEnd, c)
		want := jmSounds[jmTuneTable[r&0x0F]]
		if len(own) != len(want) {
			t.Fatalf("random %d: played %v", r, own)
		}
		for i, n := range own {
			if !slices.Equal(JM.Songs[n].Notes, want[i].Notes) {
				t.Fatalf("random %d: song %d isn't %s's", r, n, jmTuneTable[r&0x0F])
			}
		}
	}
	// Tunes 1-4 come 3 times in the 16, 5 and 6 twice.
	count := map[string]int{}
	for _, name := range jmTuneTable {
		count[name]++
	}
	for i, want := range []int{3, 3, 3, 3, 2, 2} {
		if name := fmt.Sprintf("level-end-%d", i+1); count[name] != want {
			t.Errorf("%s comes %d times, want %d", name, count[name], want)
		}
	}
}
