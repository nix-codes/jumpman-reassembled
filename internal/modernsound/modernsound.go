// Package modernsound plays the game with modern sound: its tunes on a
// synth ensemble with harmony and reverb, but for the level's start, on an
// analog synth; designed effects placed where they happen on the screen;
// and a drone under the level. It's a
// prototype, for Jumpman Junior's 12 levels and the first 15 of JM LEVELS
// FAITHFUL (jumpman.go, jumpman_hazards.go), with the original's graphics or modern ones;
// everything is synthesized here.
//
// It only reads the game, between frames, as package modern does. Which
// sounds the game plays, and which notes, it finds in the sound driver's
// state (Driver.RAM), so the tunes keep the original's notes and timing.
//
// There's more than one kind of it to choose from (kinds.go): that one, and
// others after the Commodore 64's SID, hard and clear.
//
// watch.go turns the game into a cue for each frame. band.go, analog.go
// and effects.go turn cues into voices, made of the parts in synth.go; so,
// for the other kinds, do chip.go and chipeffects.go. This file plays them,
// or lets the original's sound through where there's no modern sound.
package modernsound

import (
	"encoding/binary"
	"io"
	"math"
	"sync"

	"jumpman/internal/game"
)

// Rate is the sample rate, in Hz.
const Rate = 48000

const frameSamples = Rate / 60

// Frames of cues kept queued, as package psg keeps the sound chip's, so
// that the two sounds stay together.
const (
	startFrames = 4
	keepFrames  = 3
	maxFrames   = 12
)

// Sound is the sound to play: modern where there is one and it's on, the
// original's elsewhere. The game's side calls Update; an audio player
// reads it on another goroutine.
type Sound struct {
	original io.Reader
	watcher  watcher // the game's side

	mu     sync.Mutex
	frames []cue // not yet heard
	kind   Kind  // what's to play them

	reading   sync.Mutex // held by Read: what follows is its own
	frameLeft int
	buffering bool
	playing   Kind
	band      player
	last      player // what played before, as it fades out
	fading    smooth // its level
	classic   smooth // the original's level
	modern    smooth // the modern sound's
	off       bool   // it was switched off at the last cue
	idle      int    // frames there's been no modern sound for
}

// ringing is how many frames what's sounding gets to ring out.
const ringing = 8 * 60

// How fast the two sounds change places, a sample: at once where a level
// starts or ends, and as the graphics do (a third of a second) when the
// player switches.
const (
	cutRate    = 1.0 / 200
	switchRate = 1.0 / (20 * frameSamples)
)

// New is the sound of a game whose own sound is original: 16-bit
// little-endian stereo at Rate.
func New(original io.Reader) *Sound {
	return &Sound{original: original, buffering: true, band: newPlayer(Ensemble),
		classic: smooth{at: 1, to: 1, rate: cutRate}, modern: smooth{rate: cutRate}}
}

// Choose has the modern sound be of kind k, from the next frame on.
func (s *Sound) Choose(k Kind) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.kind = k
}

// Update takes in a frame of the game. on is whether to play the modern
// sound, where there is one.
func (s *Sound) Update(g *game.Game, on bool) {
	c := s.watcher.watch(g)
	c.On = on && c.Covered
	c.Off = !on
	s.mu.Lock()
	defer s.mu.Unlock()
	if c.Kind = s.kind; isJumpman(g) {
		c.Kind = Ensemble // the only one with its sounds
	}
	s.frames = append(s.frames, c)
	if n := len(s.frames); n > maxFrames { // nobody listens, or not fast enough
		s.frames[1].skip(s.frames[0])
		s.frames = append(s.frames[:0], s.frames[1:]...)
	}
}

// next is the next frame's cue and length in samples, if one's due.
func (s *Sound) next() (c cue, samples int, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.buffering && len(s.frames) >= startFrames {
		s.buffering = false
	}
	if len(s.frames) == 0 {
		s.buffering = true
	}
	if s.buffering {
		return cue{}, 0, false
	}
	c = s.frames[0]
	s.frames = append(s.frames[:0], s.frames[1:]...)
	samples = frameSamples
	if len(s.frames) > keepFrames {
		samples -= samples / 20
	}
	return c, samples, true
}

// Read fills buf with sound, without end.
func (s *Sound) Read(buf []byte) (int, error) {
	s.reading.Lock()
	defer s.reading.Unlock()
	n := len(buf) &^ 3
	if _, err := io.ReadFull(s.original, buf[:n]); err != nil {
		return 0, err
	}
	le := binary.LittleEndian
	for i := 0; i < n; i += 4 {
		if s.frameLeft == 0 {
			if c, samples, ok := s.next(); ok {
				s.frameLeft = samples
				s.cue(c)
			}
		}
		if s.frameLeft > 0 {
			s.frameLeft--
		}
		was, is := s.classic.next(), s.modern.next()
		var l, r float64
		if is > 0 {
			l, r = s.band.next()
		}
		if s.last != nil {
			f := s.fading.next()
			ll, lr := s.last.next()
			l, r = l+ll*f, r+lr*f
			if f == 0 {
				s.last = nil
			}
		}
		if is == 0 && was == 1 {
			continue // the original's, as it is
		}
		put := func(at int, v float64) {
			o := float64(int16(le.Uint16(buf[at:]))) / 32768
			le.PutUint16(buf[at:], uint16(int16(limit(o*was+v*is)*32767)))
		}
		put(i, l)
		put(i+2, r)
	}
	return n, nil
}

func (s *Sound) cue(c cue) {
	if c.Kind != s.playing {
		s.last, s.fading = s.band, smooth{at: 1, rate: dt / 0.05}
		s.playing, s.band = c.Kind, newPlayer(c.Kind)
	}
	if c.Off != s.off {
		s.off = c.Off
		s.classic.rate, s.modern.rate = switchRate, switchRate
	} else if s.classic.at == s.classic.to && s.modern.at == s.modern.to {
		s.classic.rate, s.modern.rate = cutRate, cutRate
	}
	if c.On {
		if s.modern.to == 0 && s.modern.at == 0 {
			s.band = newPlayer(s.playing) // nothing left over from before
		}
		s.classic.to, s.modern.to = 0, 1
		s.idle = 0
	} else {
		s.classic.to = 1
		s.idle++
		if c.Off || c.Reset || s.idle > ringing {
			s.modern.to = 0 // else what's sounding rings out
		}
		c.silence()
	}
	s.band.cue(c)
}

// limit keeps v within -1 to 1: as it is up to 0.7, bent over above that.
func limit(v float64) float64 {
	const knee = 0.7
	a := math.Abs(v)
	if a <= knee {
		return v
	}
	return math.Copysign(knee+(1-knee)*math.Tanh((a-knee)/(1-knee)), v)
}
