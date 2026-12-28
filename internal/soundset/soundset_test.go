package soundset

import (
	"fmt"
	"slices"
	"testing"

	"jumpman/internal/rand"
	"jumpman/internal/sound"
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

// TestJMCodeSounds: JM's sounds made by code, played through the
// driver: the fall's whistle follows the player's height, JM's Y (the
// port's + 33) as AUDF, until the fall ends; the tone as the player
// appears drops from AUDF 1 to near 255 in 43 frames; level 3's bomb
// whistle is at its height, JM's Y (how far it has fallen + 1).
func TestJMCodeSounds(t *testing.T) {
	numbered := JM.Table(nil, nil) // with a gap where the driver can't number one
	table := make([]sound.Song, len(numbered.Songs))
	for i, s := range numbered.Songs {
		table[i] = sound.Song{Area: s.Area, Notes: slices.Clone(s.Notes)}
	}
	var d sound.Driver
	chip := &tone2{}
	d.PSG = chip
	d.Init(JM.AreaCount(), table)
	play := func(name string, height byte) {
		e := Event{Name: name, JMJ: func(Context) { t.Fatalf("JM's set hasn't its own %s", name) }}
		JM.Play(e, Context{
			Own:     func(i int) { d.Play(numbered.Own(i)) },
			OwnSong: func(i int) *sound.Song { return &table[numbered.Own(i)-1] },
			Height:  height,
		})
	}
	// frame sends the frame's sounds, and returns tone 2's period, or -1
	// if it's silent.
	frame := func() int {
		chip.silent, chip.period = true, 0
		d.Send()
		d.Tick()
		if chip.silent {
			return -1
		}
		return int(chip.period)
	}
	period := func(audf int) int { return (7*(audf+1) + 1) / 2 }

	play(Fall.Name, 111)
	if p := frame(); p != period(144) || chip.attenuation != 9 {
		t.Fatalf("the fall's whistle at period %d, attenuation %d; want %d, 9", p, chip.attenuation, period(144))
	}
	// A new tone is heard on the frame after it's set, when the driver
	// loads the note again (as JMJ's whistle's).
	for y := byte(113); y < 140; y += 2 {
		play(FallStep.Name, y)
		if p := frame(); p != period(int(y)+31) {
			t.Fatalf("Y %d: the whistle at period %d, want the last step's %d", y, p, period(int(y)+31))
		}
		if p := frame(); p != period(int(y)+33) {
			t.Fatalf("Y %d: the whistle at period %d, want %d", y, p, period(int(y)+33))
		}
	}
	play(FallEnd.Name, 0)
	frame()
	if p := frame(); p != -1 {
		t.Fatalf("the whistle goes on after the fall, at period %d", p)
	}

	play(Appear.Name, 0)
	var periods []int
	for p := frame(); p != -1; p = frame() {
		periods = append(periods, p)
		if chip.attenuation != 4 {
			t.Fatalf("the appear tone at attenuation %d, want 4", chip.attenuation)
		}
	}
	if len(periods) != 43 || periods[0] != period(1) || periods[42] < period(250) || periods[42] > period(255) {
		t.Fatalf("the appear tone's periods %v", periods)
	}
	for i := 1; i < len(periods); i++ {
		if periods[i] <= periods[i-1] {
			t.Fatalf("the appear tone's periods don't rise: %v", periods)
		}
	}

	play("bombs/whistle", 3)
	if p := frame(); p != period(4) {
		t.Fatalf("the bomb's whistle at period %d, want %d", p, period(4))
	}
	play("bombs/whistle", 195)
	frame()
	if p := frame(); p != period(196) {
		t.Fatalf("the bomb's whistle at period %d, want %d", p, period(196))
	}
	// The player's fall whistle, in a later area, takes the channel.
	play(Fall.Name, 50)
	if p := frame(); p != period(83) {
		t.Fatalf("with a bomb whistling, the fall's whistle at period %d, want %d", p, period(83))
	}
	play(FallEnd.Name, 0)
	frame()
	if p := frame(); p != period(196) {
		t.Fatalf("after the fall, the bomb's whistle at period %d, want %d", p, period(196))
	}
	play("bombs/quiet", 0)
	frame()
	if p := frame(); p != -1 {
		t.Fatalf("the bomb's whistle goes on at period %d", p)
	}
}

// tone2 is a sound chip that keeps tone 2's last period and
// attenuation, and whether it was silenced.
type tone2 struct {
	latched     bool // the last byte latched tone 2's period
	period      uint16
	attenuation byte
	silent      bool
}

func (c *tone2) Out(b byte) {
	switch {
	case b&0x80 == 0:
		if c.latched {
			c.period = c.period&0x0F | uint16(b&0x3F)<<4
		}
	case b&0xF0 == 0xB0:
		c.latched = false
		c.attenuation, c.silent = b&0x0F, b&0x0F == 0x0F
	case b&0xF0 == 0xA0:
		c.latched = true
		c.period = uint16(b & 0x0F)
	default:
		c.latched = false
	}
}

// TestTableGap: a table past the BIOS's 61 songs leaves 62 empty, and the
// set's own numbers go on after it.
func TestTableGap(t *testing.T) {
	song := func(n int) sound.Song { return sound.Song{Notes: []sound.Note{{Tone: uint16(n), Length: 1}}} }
	for _, own := range []int{5, 70} {
		s := &Set{Name: "test"}
		for i := range own {
			s.Songs = append(s.Songs, song(i))
		}
		table := s.Table(nil, nil)
		for i := range own {
			if got := table.Songs[table.Own(i)-1]; got.Notes[0].Tone != uint16(i) || got.Notes[0].Kind != song(i).Notes[0].Kind {
				t.Fatalf("%d songs: number %d isn't the set's song %d", own, table.Own(i), i)
			}
		}
		if own > MaxSongs && table.Songs[MaxSongs].Notes[0].Kind != sound.End {
			t.Error("number 62 isn't empty")
		}
	}
}

// TestJMBleeps: a seeker's bleep is any of JM's 8, though the hazard asks for
// one only when the game's random number ends in three 0 bits.
func TestJMBleeps(t *testing.T) {
	played := map[int]int{}
	r := rand.Rand(0x1234)
	for range 8000 {
		for range 6 { // the game's number for hazards is the 7th step
			r.Next()
		}
		if r.Next()&7 == 0 {
			JM.Play(Event{Name: "seekers/bleep"}, Context{Random: r.Next, Own: func(i int) { played[i]++ }})
		}
	}
	if len(played) != 8 {
		t.Fatalf("%d different bleeps, want 8: %v", len(played), played)
	}
	for i, n := range played {
		if n < 50 {
			t.Errorf("song %d only %d times: %v", i, n, played)
		}
	}
}
