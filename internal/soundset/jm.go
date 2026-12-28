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
// areas of their own. It has 12 areas, 5 more than JMJ's 7:
//
//	0-2  tunes (tone 1, 2, 3); JMJ's songs, which the set falls back to,
//	     keep their own areas, 0-6. Area 2, the title's, is free in play:
//	     a hunter's fork (6), a snowflake (level 22's, 4),
//	     a seeker's bleep (level 27's, 2)
//	1-2  noise and its rate: level 17's birds, in play; the demo level's hum (8)
//	3    tone 1: the bonus tick, a robot released, a vampire turning (JM's
//	     priority 7), the demo level's warble (8)
//	4    tone 1: the jump, a bomb taken (8)
//	5    tone 1: an extra life, an initial entered (higher)
//	6-7  noise and its rate (tone 3): the step clicks (4), a ball's
//	     turn (level 18's, 7), a freeze (level 22's, 7)
//	8-9  noise and its rate: a bullet (7), the fall's start (8), the
//	     thud (8), a falling bomb's explosion (level 3's, 4), a shot and
//	     a saucer hit (level 6's), a hailstone's bounce (level 13's, 4),
//	     a sword thrown (level 14's, 7)
//	10   tone 2: a falling bomb's whistle (level 3's), a falling saucer's
//	     (level 6's)
//	11   tone 2: the player's fall whistle, and the tone as they appear
//
// Some of JM's sounds are its code writing POKEY's registers itself, as
// things move: the set makes them by code too (jmCodeSounds).
var JM = newJM()

// JM's set's areas for the sounds it makes by code.
const (
	jmHissArea        = 1
	jmBombWhistleArea = 10
	jmPlayerToneArea  = 11
	jmWhistleChannel  = 2
	jmScreenArea      = 2
	jmScreenChannel   = 1
)

func newJM() *Set {
	s := &Set{Name: "jm", Areas: 12, TuneBeforeAppear: true, Events: map[string]Sounds{}}
	// own adds JM's sound name, its songs in areas, and returns their
	// numbers among the set's own. Events sharing a sound in the same
	// areas share its songs: the BIOS can't number many more.
	added := map[string][]int{}
	own := func(name string, areas ...int) []int {
		key := fmt.Sprint(name, areas)
		if ids := added[key]; ids != nil {
			return ids
		}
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
		added[key] = ids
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
	s.Events[LevelEnd.Name] = func(c Context) {
		name := jmTuneTable[c.Random()&0x0F]
		tunes[name](c)
		if c.Lasts != nil {
			c.Lasts(jmEndFrames[name])
		}
	}

	set(BonusTick.Name, "bonus-tick", 3)
	set("robots/released", "l02-robot", 3) // the robots hazard's
	set("vampires/turn", "l05-turn", 3)    // the vampires hazard's
	set("rungs/place", "l07-rung", 3, 2)   // the rungs hazard's: area 2, the title's, is free in play
	set(Jump.Name, "jump", 4)
	set(BombTake.Name, "bomb", 4)
	set(ExtraLife.Name, "extra-life", 5)
	set(Initial.Name, "initial", 5)
	set(Walk.Name, "walk", 6, 7)
	set(Climb.Name, "climb", 6, 7)
	set(Bullet.Name, "bullet", noise...)
	set("blocks/fire", "bullet", noise...) // the blocks hazard's
	set(Land.Name, "thud", noise...)
	set("bombs/explode", "l03-explode", noise...) // the bombs hazard's
	set("saucers/fire", "bullet", noise...)       // the saucers hazard's
	set("saucers/hit", "l06-saucer-hit", noise...)
	set("pieces/clunk", "l09-girder", noise...) // the pieces hazard's
	set("flames/start", "l10-flame", noise...)  // the flames hazard's
	set("runaways/scare", "l11-scare", 3, 2, 9) // the runaways hazard's: both squeals, the second on noise
	set("hunters/fork", "l12-branch", 2)        // the hunters hazard's: under tone 1's others, as JM's lowest priority (6)
	bounce := play(own("l13-bounce", noise...))
	s.Events["hail/bounce"] = func(c Context) { // the hail hazard's
		bounce(c)
		if c.Lasts != nil {
			c.Lasts(jmBounceFrames)
		}
	}
	set("dragons/sword", "l14-sword", noise...) // the dragons hazard's
	set("dragons/hit", "fall", noise...)        // JM's own start of a fall
	set("balls/turn", "l18-turn", 6, 7)         // the balls hazard's: under the fall and the thud, as there
	set("flakes/home", "l22-homing", 2)         // the flakes hazard's: under tone 1's others (4)
	set("flakes/leave", "l22-fly-off", 2)
	set("flakes/freeze", "l22-freeze", 6, 7) // under the fall and the thud (7)
	set("gunmen/fire", "bullet", noise...)   // the gunmen hazard's
	set("gunmen/hit", "l26-hit", 3)
	set(MenuOpen.Name, "menu", 2)
	set(MenuNext.Name, "variant", 2)
	set(WinLife.Name, "bonus-line", 3)
	bleeps := make([]Sounds, 8) // the seekers hazard's: one of 8 at random, under tone 1's others (2)
	for i := range bleeps {
		bleeps[i] = play(own(fmt.Sprintf("l27-bleep-%d", i+1), 2))
	}
	s.Events["seekers/bleep"] = func(c Context) {
		// Random steps a shift register by one bit, and the hazard bleeps
		// when its last 3 are 0, now bits 1-3: the choice is by those above.
		bleeps[c.Random()>>4&7](c)
	}
	jmCodeSounds(s, play(own("fall", noise...)))
	set(DemoHum.Name, "title-anim-1", 1, 2) // under his steps, which there have a channel of their own
	set(DemoWarble.Name, "title-anim-2", 3)
	set(DemoFall.Name, "fall", noise...)
	return s
}

// jmBounceFrames is how long JM's level's end waits for a hailstone's bounce.
const jmBounceFrames = 4

// jmEndFrames is how long JM's level's end stands for each tune
// (EndLevelWaitSound): the songs here leave out the rests at a tune's end.
var jmEndFrames = map[string]int{
	"level-end-1": 205, "level-end-2": 353, "level-end-3": 293,
	"level-end-4": 401, "level-end-5": 289, "level-end-6": 365,
}

// jmCodeSounds adds to JM's set s the sounds JM's code makes, writing
// POKEY's registers itself, given fallStart, the sound JM starts as the
// player falls (FallSound).
func jmCodeSounds(s *Set, fallStart Sounds) {
	add := func(song sound.Song) int {
		s.Songs = append(s.Songs, song)
		return len(s.Songs) - 1
	}

	// The fall (PlayerFalling, $4200): FallSound as it starts, and on
	// each step, bouncing or dropping, a quiet whistle at the player's
	// height (AUDC4 $A2, AUDF4 = Y, JM's Y being the port's + 33),
	// lower as they fall, until the fall is over.
	const jmY = 33
	fall := add(Held(jmPlayerToneArea, jmWhistleChannel, 0))
	whistle := func(c Context) {
		Hold(c.OwnSong(fall), PokeyTone(c.Height+jmY, 2))
		c.Own(fall)
	}
	s.Events[Fall.Name] = func(c Context) {
		fallStart(c)
		whistle(c)
	}
	s.Events[FallStep.Name] = whistle
	s.Events[FallEnd.Name] = func(c Context) { Release(c.OwnSong(fall)) }

	// The player appearing (StartLife's EntryFlash, $4A0D): AUDF4
	// counts up from 1 to 255 at volume 6 (AUDC4 $A6), one step for
	// each 256 turns of a delay loop: the tone drops for about 0.7 s.
	// The count's a linear sweep of the period, 6 steps of AUDF (21 of
	// the chip's period) a frame.
	const appearFrames, appearStep = 43, 6
	appear := add(sound.Song{Area: jmPlayerToneArea, Notes: []sound.Note{
		{Kind: sound.FreqSwept, Channel: jmWhistleChannel, Tone: PokeyTone(1, 6), Length: appearFrames,
			FreqSweep: 0x11, FreqStep: appearStep * 7 / 2},
		{Kind: sound.End},
	}})
	s.Events[Appear.Name] = func(c Context) { c.Own(appear) }

	// Level 3's falling bombs (DropBombs, level 3's $2900): each tick, a
	// whistle at the height of the last bomb moved (AUDC3 $A2, AUDF3 =
	// its Y, from 4 to 196), until none is falling or exploding. The
	// bombs hazard plays it with how far the bomb has fallen, 3-195.
	bomb := add(Held(jmBombWhistleArea, jmWhistleChannel, 0))
	s.Events["bombs/whistle"] = func(c Context) {
		Hold(c.OwnSong(bomb), PokeyTone(c.Height+1, 2))
		c.Own(bomb)
	}
	s.Events["bombs/quiet"] = func(c Context) { Release(c.OwnSong(bomb)) }

	// Level 6's falling saucers (SaucerHandler's L29F1): each tick, a
	// whistle at the height of the last saucer moved (AUDC4 $A4, AUDF4 =
	// its Y), quiet as one falls out of sight. The saucers hazard plays it
	// with that Y. Level 3's area: the two never share a level.
	saucer := add(Held(jmBombWhistleArea, jmWhistleChannel, 0))
	s.Events["saucers/whistle"] = func(c Context) {
		Hold(c.OwnSong(saucer), PokeyTone(c.Height, 4))
		c.Own(saucer)
	}
	s.Events["saucers/quiet"] = func(c Context) { Release(c.OwnSong(saucer)) }

	// Level 30's second screen being drawn (SecondScreenFx): each frame two
	// tones, each at a random height (AUDC3-4 $A5, AUDF3-4 RANDOM), until it's
	// there. In areas that are free then: a whistle's, and the title's.
	high, low := add(Held(jmBombWhistleArea, jmWhistleChannel, 0)), add(Held(jmScreenArea, jmScreenChannel, 0))
	s.Events[Screen.Name] = func(Context) {}
	s.Events[ScreenStep.Name] = func(c Context) {
		for _, i := range []int{high, low} {
			Hold(c.OwnSong(i), PokeyTone(c.Random(), 5))
			c.Own(i)
		}
	}
	s.Events[ScreenEnd.Name] = func(c Context) {
		Release(c.OwnSong(high))
		Release(c.OwnSong(low))
	}

	// The screen melting at the game over (MeltVBI): each frame two noises,
	// each at a random rate and volume (AUDC3 $80-$87, AUDC4 $60-$67, AUDF3-4
	// RANDOM), until all sound is stopped. The chip has one: the louder.
	meltNoise, meltRate := add(Held(8, 0, 0)), add(Held(9, 3, 0))
	s.Events[MeltStep.Name] = func(c Context) {
		random := func() (r byte) { // all its bits new
			for range 8 {
				r = c.Random()
			}
			return r
		}
		vol, audf := random()&7, random()
		if v, f := random()&7, random(); v > vol {
			vol, audf = v, f
		}
		Hold(c.OwnSong(meltNoise), uint16(PokeyAttenuation(vol))<<12|0x0700)
		Hold(c.OwnSong(meltRate), 0xF000|(7*(uint16(audf)+1)+2)/4)
		c.Own(meltNoise)
		c.Own(meltRate)
	}

	// Level 17's birds (BirdSound): every other tick, for as long as it
	// lasts, a faint noise as they rise (AUDC2 $81, AUDF2 $20), a louder and
	// higher one as one flies at the player ($84, $10). The roost hazard
	// plays them with the frames a tick lasts. Under any other noise.
	hiss := func(audf uint16, vol byte) Sounds {
		noise := add(sound.Song{Area: jmHissArea, Notes: []sound.Note{
			{Kind: sound.Plain, Channel: 0, Tone: uint16(PokeyAttenuation(vol))<<12 | 0x0700, Length: 1}, {Kind: sound.End}}})
		rate := add(sound.Song{Area: jmHissArea + 1, Notes: []sound.Note{ // silent: as cmd/jm-sounds converts noise
			{Kind: sound.Plain, Channel: 3, Tone: 0xF000 | (7*(audf+1)+2)/4, Length: 1}, {Kind: sound.End, Channel: 3}}})
		return func(c Context) {
			for _, i := range []int{noise, rate} {
				c.OwnSong(i).Notes[0].Length = c.Height
				c.Own(i)
			}
		}
	}
	s.Events["roost/rise"] = hiss(0x20, 1)
	s.Events["roost/chase"] = hiss(0x10, 4)
}

// JMSound is JM's sound name, converted (jm_data.go): a song for each
// channel it uses, in areas 0 on. For tools that play JM's sounds on
// their own.
func JMSound(name string) []sound.Song { return jmSounds[name] }
