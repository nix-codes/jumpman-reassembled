package main

import (
	"fmt"
	"log"
	"slices"
	"strings"

	"jumpman/internal/cartridge"
	"jumpman/internal/data"
	"jumpman/internal/sound"
	"jumpman/internal/soundset"
)

// sounds are the cartridge's sounds for the ROM, as its sound set has
// them (soundset): the BIOS sound driver's table (the cartridge's,
// Cartridge.SoundTable), each sound's notes, and the events the game
// plays, numbered. The ROM plays event EV_x with RST $08, B = EV_x,
// C the height it follows (the fall's: the player's Y).
//
// An event is a list of what its sounds do, which the exporter learns by
// playing it (record):
//
//	1-61     start that sound of the table
//	$80+t    hold: HOLDS's t: its held song's tone set from its table of
//	         tones by height, and the song set to repeat
//	$C0+k    release: HELD_SONGS's k ends after its note
//	0        the list's end
//
// An event that picks at random (the level's end) starts with EV_RANDOM,
// then 16 lists, picked by the BIOS's RAND_GEN AND 15, as the Go game's
// Random.
//
// A held song (soundset.Held: a note played again each frame, its tone
// changed by code) is in RAM, HELD_RAM, copied from HELD_TEMPLATES. The
// ROM defines SOUND_AREAS, HELD_RAM, and FALL_NOTE, the RAM JMJ's falling
// whistle (sound 32 of JMJ's table) is built in from FALL_NOTE_TEMPLATE,
// whether the table plays it or not, as the Go game builds it.
func sounds(cart *cartridge.Cartridge) string {
	set := cart.SoundSet
	if set == nil {
		set = soundset.JMJ
	}
	table := cart.SoundTable()
	var events []soundset.Event
	for _, e := range cart.SoundEvents() {
		if !slices.ContainsFunc(events, func(f soundset.Event) bool { return f.Name == e.Name }) {
			events = append(events, e)
		}
	}
	r := &recorder{set: set, table: table, songs: cloneSongs(table.Songs), heldBy: map[int]int{}}

	// Each event's lists: played at each height (and, if it picks, with
	// each random number), in the same shape every time but for the
	// tones its holds set.
	type compiled struct {
		random bool
		lists  [][]byte
	}
	var out []compiled
	for _, e := range events {
		first := r.record(e, 0, 0)
		if first.randoms > 1 {
			log.Fatalf("sound event %s picks at random more than once", e.Name)
		}
		if first.randoms == 0 {
			out = append(out, compiled{lists: [][]byte{r.compile(e, 0)}})
			continue
		}
		c := compiled{random: true}
		for n := range 16 {
			c.lists = append(c.lists, r.compile(e, byte(n)))
		}
		for n := 16; n < 256; n++ {
			if !slices.Equal(r.compile(e, byte(n)), c.lists[n&15]) {
				log.Fatalf("sound event %s picks by more than the random number's low 4 bits", e.Name)
			}
		}
		out = append(out, c)
	}

	// Held songs' places in HELD_RAM.
	heldAt := map[int]int{}
	var templates []byte
	for _, num := range r.held {
		heldAt[num] = len(templates)
		templates = append(templates, notesBytes(table.Songs[num-1].Notes)...)
	}
	fallNum := table.JMJ(data.FallSound)

	var b strings.Builder
	fmt.Fprintf(&b, "\n; The sound set %q: %d sounds in the table, %d sound areas.\n", set.Name, len(table.Songs), set.AreaCount())
	fmt.Fprintf(&b, "SOUND_AREA_COUNT EQU %d\n", set.AreaCount())
	b.WriteString("\n; SOUND_TABLE: per sound (numbered from 1), its notes and its sound area.\nSOUND_TABLE:\n")
	for i, s := range table.Songs {
		num := i + 1
		notes := fmt.Sprintf("SOUND_%d", num)
		if at, ok := heldAt[num]; ok {
			notes = fmt.Sprintf("HELD_RAM+%d", at)
		} else if num == fallNum {
			notes = "FALL_NOTE"
		}
		fmt.Fprintf(&b, "\tDW %s,SOUND_AREAS+%d*10\n", notes, s.Area)
	}
	for i, s := range table.Songs {
		num := i + 1
		if _, ok := heldAt[num]; ok || num == fallNum {
			continue
		}
		fmt.Fprintf(&b, "SOUND_%d:\n", num)
		dbLines(&b, notesBytes(s.Notes), 16)
	}
	b.WriteString("; FALL_NOTE_TEMPLATE: what JMJ's falling whistle (sound 32 of JMJ's table) starts as.\nFALL_NOTE_TEMPLATE:\n")
	dbLines(&b, notesBytes(data.FallNoteTemplate), 16)
	fmt.Fprintf(&b, "FALL_NOTE_SIZE\tEQU %d\n", len(notesBytes(data.FallNoteTemplate)))

	b.WriteString("\n; HELD_TEMPLATES: the held songs, copied to HELD_RAM.\nHELD_TEMPLATES:\n")
	dbLines(&b, templates, 16)
	fmt.Fprintf(&b, "HELD_SIZE\tEQU %d\n", len(templates))
	b.WriteString("; HELD_SONGS: per held song, its notes in RAM, then its note's end byte as\n; a repeat and as an end. Its tone is at +1, the end byte at +4.\nHELD_SONGS:\n")
	for _, num := range r.held {
		s := table.Songs[num-1]
		rep, end := s.Notes[1], s.Notes[1]
		rep.Kind, end.Kind = sound.Repeat, sound.End
		fmt.Fprintf(&b, "\tDW HELD_RAM+%d\t; sound %d\n\tDB %s\n", heldAt[num], num, hexList([]byte{rep.Bytes()[0], end.Bytes()[0]}))
	}
	b.WriteString("; HOLDS: per hold, its held song (HELD_SONGS's), and its tones by height.\nHOLDS:\n")
	for t, h := range r.holds {
		fmt.Fprintf(&b, "\tDW HELD_SONGS+%d*4,TONES_%d\n", h.held, t)
	}
	for t, h := range r.holds {
		fmt.Fprintf(&b, "TONES_%d:\n", t)
		var bs []byte
		for _, tone := range h.tones {
			bs = append(bs, byte(tone), byte(tone>>8))
		}
		dbLines(&b, bs, 16)
	}

	b.WriteString("\n; The events, numbered from 1 (RST $08 with B), and their lists.\nEV_RANDOM\tEQU $FF\n")
	for i, e := range events {
		fmt.Fprintf(&b, "EV_%s\tEQU %d\n", label(e.Name), i+1)
	}
	b.WriteString("EVENTS:\n")
	for i := range events {
		fmt.Fprintf(&b, "\tDW EVENT_%d\n", i+1)
	}
	for i, e := range events {
		c := out[i]
		fmt.Fprintf(&b, "EVENT_%d:\t; %s", i+1, e.Name)
		if set.Changes(e) {
			fmt.Fprintf(&b, ", the set's own")
		}
		b.WriteString("\n")
		if !c.random {
			fmt.Fprintf(&b, "\tDB %s\n", hexList(c.lists[0]))
			continue
		}
		var distinct [][]byte
		var names []string
		for _, l := range c.lists {
			j := slices.IndexFunc(distinct, func(d []byte) bool { return slices.Equal(d, l) })
			if j < 0 {
				j = len(distinct)
				distinct = append(distinct, l)
			}
			names = append(names, fmt.Sprintf("EVENT_%d_%d", i+1, j))
		}
		fmt.Fprintf(&b, "\tDB EV_RANDOM\n\tDW %s\n", strings.Join(names, ","))
		for j, l := range distinct {
			fmt.Fprintf(&b, "EVENT_%d_%d:\n\tDB %s\n", i+1, j, hexList(l))
		}
	}
	return b.String()
}

// label is an event's name as an assembler label: robots/released,
// ROBOTS_RELEASED.
func label(name string) string {
	return strings.ToUpper(strings.NewReplacer("/", "_", "-", "_").Replace(name))
}

func notesBytes(notes []sound.Note) []byte {
	var bs []byte
	for _, n := range notes {
		bs = append(bs, n.Bytes()...)
	}
	return bs
}

func cloneSongs(songs []sound.Song) []sound.Song {
	out := make([]sound.Song, len(songs))
	for i, s := range songs {
		out[i] = sound.Song{Area: s.Area, Notes: slices.Clone(s.Notes)}
	}
	return out
}

// A recorder plays a set's events with a Context that writes down what
// they do.
type recorder struct {
	set   *soundset.Set
	table soundset.Table
	songs []sound.Song // the table's, which Song and OwnSong hand out
	held  []int        // the held songs' numbers in the table
	// heldBy is each held song's index in held, by its number.
	heldBy map[int]int
	holds  []hold
}

// A hold is a held song's tones, by height.
type hold struct {
	held  int // in recorder.held
	tones [256]uint16
}

type opKind int

const (
	opStart opKind = iota
	opHold
	opRelease
)

type op struct {
	kind opKind
	num  int    // the sound started, or the held song
	tone uint16 // a hold's
}

type recording struct {
	ops     []op
	randoms int
}

// untouched marks a held song's end note as not set by the event yet:
// Hold makes it a repeat, Release an end.
const untouched = sound.Rest

// record plays event e at height with random number rnd.
func (r *recorder) record(e soundset.Event, height, rnd byte) recording {
	var rec recording
	var touched []int
	touch := func(num int) *sound.Song {
		s := &r.songs[num-1]
		if !slices.Contains(touched, num) {
			if len(s.Notes) != 2 || s.Notes[0].Kind != sound.Plain {
				log.Fatalf("sound event %s changes sound %d, which isn't a held song (soundset.Held)", e.Name, num)
			}
			touched = append(touched, num)
			s.Notes[1].Kind = untouched
		}
		return s
	}
	flush := func() {
		for _, num := range touched {
			s := &r.songs[num-1]
			switch s.Notes[1].Kind {
			case sound.Repeat:
				rec.ops = append(rec.ops, op{kind: opHold, num: num, tone: s.Notes[0].Tone})
			case sound.End:
				rec.ops = append(rec.ops, op{kind: opRelease, num: num})
			}
			s.Notes[1].Kind = untouched
		}
	}
	jmj := func(n int) int {
		m := r.table.JMJ(n)
		if m == 0 {
			log.Fatalf("sound event %s plays JMJ's sound %d, which the table hasn't", e.Name, n)
		}
		return m
	}
	start := func(num int) {
		flush()
		rec.ops = append(rec.ops, op{kind: opStart, num: num})
	}
	r.set.Play(e, soundset.Context{
		Play:    func(n int) { start(jmj(n)) },
		Own:     func(i int) { start(r.table.Own(i)) },
		Random:  func() byte { rec.randoms++; return rnd },
		Song:    func(n int) *sound.Song { return touch(jmj(n)) },
		OwnSong: func(i int) *sound.Song { return touch(r.table.Own(i)) },
		Height:  height,
	})
	flush()
	return rec
}

// compile is event e's list with random number rnd: played at every
// height, the same but for its holds' tones.
func (r *recorder) compile(e soundset.Event, rnd byte) []byte {
	var recs [256]recording
	for h := range 256 {
		recs[h] = r.record(e, byte(h), rnd)
		if len(recs[h].ops) != len(recs[0].ops) {
			log.Fatalf("sound event %s does different things at different heights", e.Name)
		}
	}
	var list []byte
	for i, o := range recs[0].ops {
		for h := range recs {
			if p := recs[h].ops[i]; p.kind != o.kind || p.num != o.num {
				log.Fatalf("sound event %s does different things at different heights", e.Name)
			}
		}
		switch o.kind {
		case opStart:
			if o.num < 1 || o.num > soundset.MaxSongs {
				log.Fatalf("sound event %s starts sound %d: the BIOS can number 1-%d", e.Name, o.num, soundset.MaxSongs)
			}
			list = append(list, byte(o.num))
		case opHold:
			h := hold{held: r.heldIndex(o.num)}
			for height := range recs {
				h.tones[height] = recs[height].ops[i].tone
			}
			t := slices.Index(r.holds, h)
			if t < 0 {
				t = len(r.holds)
				r.holds = append(r.holds, h)
			}
			list = append(list, 0x80|byte(t))
		case opRelease:
			list = append(list, 0xC0|byte(r.heldIndex(o.num)))
		}
	}
	if len(r.holds) > 64 || len(r.held) > 64 {
		log.Fatal("more than 64 held songs or holds")
	}
	return append(list, 0)
}

func (r *recorder) heldIndex(num int) int {
	k, ok := r.heldBy[num]
	if !ok {
		k = len(r.held)
		r.held = append(r.held, num)
		r.heldBy[num] = k
	}
	return k
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
