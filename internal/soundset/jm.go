package soundset

import (
	"fmt"

	"jumpman/internal/sound"
)

// JM is the Atari 800 Jumpman's set: its sounds, converted for the chip
// (jm_data.go), for the events that have one in JM. The others keep
// JMJ's, and all play at JMJ's moments. Its level-start tune is long
// (6 s), and the player appears after it.
//
// JM starts each sound with a priority, and a sound doesn't cut off one
// of a higher priority. The driver has no priorities: a channel plays the
// last area in the list playing on it, and a sound started in an area
// cuts off the one playing there. So the set's sounds go in areas in the
// order of JM's priorities, and those that mustn't cut each other off in
// areas of their own. It has 10 areas, 3 more than JMJ's 7:
//
//	0-2  tunes (tone 1, 2, 3); JMJ's songs, which the set falls back to,
//	     keep their own areas, 0-6
//	3    tone 1: the bonus tick, a robot released (JM's priority 7)
//	4    tone 1: the jump, a bomb taken (8)
//	5    tone 1: an extra life, an initial entered (higher)
//	6-7  noise and its rate (tone 3): the step clicks (4)
//	8-9  noise and its rate: a bullet (7), the thud (8), a falling bomb's
//	     explosion (level 3's, 4)
var JM = newJM()

func newJM() *Set {
	s := &Set{Name: "jm", Areas: 10, TuneBeforeAppear: true, Events: map[string]Sounds{}}
	// own adds JM's sound name, its songs in areas, and returns their
	// numbers among the set's own.
	own := func(name string, areas ...int) []int {
		songs := jmSounds[name]
		if len(songs) != len(areas) {
			panic(fmt.Sprintf("soundset: JM's %s has %d songs, given %d areas", name, len(songs), len(areas)))
		}
		var ids []int
		for i, song := range songs {
			song.Area = areas[i]
			ids = append(ids, len(s.Songs))
			s.Songs = append(s.Songs, song)
		}
		return ids
	}
	play := func(ids []int) Sounds {
		return func(c Context) {
			for _, i := range ids {
				c.Own(i)
			}
		}
	}
	set := func(event, name string, areas ...int) { s.Events[event] = play(own(name, areas...)) }

	tune, title, noise := []int{0, 1}, []int{0, 1, 2}, []int{8, 9}
	set(Title.Name, "title", title...)
	set(LevelStart.Name, "level-start", tune...)
	set(Death.Name, "death", tune...)
	set(HighScores.Name, "game-over", tune...)
	set(TableEnd.Name, "high-score", tune...)
	set(Ending.Name, "game-end", tune...)

	// The level's end: JM's tune for entry RANDOM AND 15 of its
	// TuneTable, where tunes 1-4 come 3 times and 5-6 twice.
	tunes := map[string]Sounds{}
	for _, name := range jmTuneTable {
		if tunes[name] == nil {
			tunes[name] = play(own(name, tune...))
		}
	}
	s.Events[LevelEnd.Name] = func(c Context) { tunes[jmTuneTable[c.Random()&0x0F]](c) }

	set(BonusTick.Name, "bonus-tick", 3)
	set("robots/released", "l02-robot", 3) // the robots hazard's
	set(Jump.Name, "jump", 4)
	set(BombTake.Name, "bomb", 4)
	set(ExtraLife.Name, "extra-life", 5)
	set(Initial.Name, "initial", 5)
	set(Walk.Name, "walk", 6, 7)
	set(Climb.Name, "climb", 6, 7)
	set(Bullet.Name, "bullet", noise...)
	set(Land.Name, "thud", noise...)
	set("bombs/explode", "l03-explode", noise...) // the bombs hazard's
	return s
}

// JMSound is JM's sound name, converted (jm_data.go): a song for each
// channel it uses, in areas 0 on. For tools that play JM's sounds on
// their own.
func JMSound(name string) []sound.Song { return jmSounds[name] }
