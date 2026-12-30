package modernsound

import "jumpman/internal/game"

// What's heard on Junior's own screens, those that aren't a level: tunes, and
// the short sound of a key in the menu or an initial. There's no drone. The
// title's tune is still the original's.

// pageTunes are the tunes there, by the song of their first part, as tunes has
// the levels'. All are on the analog synth, a patch for each part.
var pageTunes = map[int]tune{
	13: {Synth: bouncy}, // the total score
	15: {Synth: wave[:2], Chords: []chord{ // CONGRATULATIONS
		{0, 33, aMajor, 1}, {64, 33, aMajor, 0.5}, {128, 33, aMajor, 0.7}, {192, 33, aMajor, 0.5}, {256, 33, aMajor, 0.9}, {320, 33, aMajor, 0.5},
		{384, 33, aMajor, 0.9}, {416, 40, aMajor, 0.6}, {448, 33, aMajor, 0.7}, {480, 33, aMajor, 1}, {512, 0, nil, 0},
	}},
	17: {Synth: bouncy, Chords: []chord{ // the high scores
		{0, 33, aMajor, 1}, {48, 33, aMajor, 0.6}, {96, 33, aMajor, 0.7}, {160, 40, eSeven, 0.7}, {192, 33, aMajor, 1}, {256, 0, nil, 0},
	}},
	25: {Synth: pluck}, // a key, or an initial
}

// pageTuneOf is the tune song n belongs to, and which part of it it is.
func pageTuneOf(n int) (first, part int, ok bool) {
	for first, t := range pageTunes {
		if part := n - first; part >= 0 && part < len(t.Synth) {
			return first, part, true
		}
	}
	return 0, 0, false
}

// isPage reports whether one of those screens shows, with modern sound.
func isPage(g *game.Game) bool {
	return g.Page() != nil && g.Screen.On && g.Cartridge.ModernJunior()
}

// watchPage is watch there.
func (w *watcher) watchPage(g *game.Game, now, was []playing) cue {
	var c cue
	w.jumping, w.bombs, w.left = false, 0, 0
	tune, frames := 0, 0
	for i, p := range now {
		if p.song == 0 {
			continue
		}
		first, voice, ok := pageTuneOf(p.song)
		if !ok { // the original's, for as long as it lasts
			w.tune, w.chord = 0, nil
			return cue{}
		}
		tune, frames = first, max(frames, p.frames(g.Sounds[p.song-1].Notes))
		if freq := frequency(p.tone); freq > 0 {
			c.Parts[voice] = part{inTune(freq), p.song != was[i].song || p.next != was[i].next}
		}
	}
	c.Covered = true
	if tune != w.tune {
		w.tune, w.chord = tune, nil
	}
	if tune == 0 {
		return c
	}
	c.Synth, c.At = pageTunes[tune].Synth, frames
	if now := chordAt(pageTunes[tune].Chords, frames); now != w.chord {
		w.chord, c.Chord = now, now
	}
	return c
}

// chordAt is the chord at's in, or nil before the first.
func chordAt(chords []chord, at int) (now *chord) {
	for i := range chords {
		if chords[i].At <= at {
			now = &chords[i]
		}
	}
	return now
}
