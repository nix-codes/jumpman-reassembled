package modernsound

// The tunes heard on level 1: the original's two parts, which the game
// plays, and the harmony added under them here.

// mood is how a tune is played.
type mood int

const (
	bright mood = iota
	grave       // the funeral march
)

// chord starts At frames into its tune: a root, for the bass and the
// drum, and the pads' notes, as MIDI note numbers (69 is A4, 440 Hz).
// Drum is how hard the drum strikes with it.
type chord struct {
	At    int
	Root  int
	Notes []int
	Drum  float64
}

type tune struct {
	Mood   mood
	Chords []chord // the last has no notes: the pads let go
}

// Chords, voiced close to each other.
var (
	aMajor  = []int{57, 61, 64, 69}
	aMinor  = []int{57, 60, 64, 69}
	fSharpM = []int{57, 61, 66, 69}
	dMajor  = []int{57, 62, 66, 69}
	eSeven  = []int{56, 59, 62, 64}
	eMajor  = []int{56, 59, 64, 68}
	eMinor  = []int{55, 59, 64, 67}
	dMinor  = []int{57, 62, 65, 69}
	fMajor  = []int{57, 60, 65, 69}
	bFlat7  = []int{56, 58, 62, 65}
	fMinor  = []int{56, 60, 65, 68}
)

// tunes are the tunes, by the song of their first part; the second's is
// the one after.
var tunes = map[int]tune{
	11: {bright, []chord{ // the level starts
		{0, 33, aMajor, 1}, {32, 40, eSeven, 0}, {64, 33, aMajor, 0.6}, {96, 40, eSeven, 0},
		{128, 33, aMajor, 0.8}, {160, 40, eSeven, 0}, {192, 33, aMajor, 0.5}, {208, 40, eSeven, 0.7}, {224, 33, aMajor, 1}, {256, 0, nil, 0},
	}},
	1: {bright, []chord{ // the level ends, one of four
		{0, 33, aMajor, 1}, {80, 30, fSharpM, 0.6}, {160, 33, aMajor, 0.8}, {220, 38, dMajor, 0.7}, {280, 33, aMajor, 1}, {336, 0, nil, 0},
	}},
	3: {bright, []chord{
		{0, 33, aMajor, 1}, {52, 33, aMajor, 0.5}, {120, 38, dMajor, 0.8}, {206, 40, eMajor, 0.7}, {226, 33, aMajor, 1}, {280, 0, nil, 0},
	}},
	5: {bright, []chord{
		{0, 33, aMajor, 1}, {48, 33, aMajor, 0.5}, {112, 40, eMinor, 0.6}, {128, 40, eMajor, 0.6}, {144, 33, aMajor, 0.7},
		{176, 40, eSeven, 0.6}, {256, 33, aMajor, 0.9}, {304, 33, aMajor, 1}, {376, 0, nil, 0},
	}},
	7: {bright, []chord{
		{0, 38, dMinor, 1}, {80, 41, fMajor, 0.7}, {153, 34, bFlat7, 0.8}, {201, 41, fMinor, 0.6}, {233, 38, dMinor, 0.7}, {260, 38, dMinor, 1}, {320, 0, nil, 0},
	}},
	9: {grave, []chord{ // he's dead
		{0, 33, aMinor, 1}, {32, 33, aMinor, 0.5}, {64, 33, aMinor, 0.9}, {96, 33, aMinor, 0.6}, {112, 28, eMinor, 0.8},
		{144, 33, aMinor, 0.7}, {176, 28, eMajor, 0.8}, {192, 33, aMinor, 1}, {260, 0, nil, 0},
	}},
}

// tuneOf is the tune song n belongs to, and which part of it it is.
func tuneOf(n int) (tune, part int, ok bool) {
	if _, ok := tunes[n]; ok {
		return n, 0, true
	}
	if _, ok := tunes[n-1]; ok {
		return n - 1, 1, true
	}
	return 0, 0, false
}
