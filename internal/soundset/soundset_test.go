package soundset

import (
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
