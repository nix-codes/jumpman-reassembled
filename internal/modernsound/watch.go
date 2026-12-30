package modernsound

import (
	"math"

	"jumpman/internal/game"
	"jumpman/internal/screen"
	"jumpman/internal/sound"
)

// The sounds of the original's table (data.Sounds) that aren't tunes. The
// events that play them are in package soundset.
const (
	songBullet    = 22 // and 23, together
	songBonusTick = 24
	songStone     = 26 // a hellstone bounces (level 4)
	songLifeBonus = 27
	songExtraLife = 28
	songJump      = 29
	songBounce    = 30
	songBomb      = 31
	songFall      = 32 // for as long as he falls
	songAppear    = 33
	songTeleport  = 34 // level 10
	songWalk      = 35
	songClimb     = 36
	songChaser    = 37 // each of its steps (level 11)
	songWind      = 38 // and 39, together, for as long as it blows (level 12)
	songDeath     = 9  // its tune starts as he hits the bottom
)

// known reports whether there's a modern version of sound n.
func known(n int) bool {
	if _, _, ok := tuneOf(n); ok {
		return true
	}
	switch n {
	case songBullet, songBullet + 1, songBonusTick, songLifeBonus, songExtraLife, songJump,
		songBounce, songBomb, songFall, songAppear, songWalk, songClimb,
		songStone, songTeleport, songChaser, songWind, songWind + 1:
		return true
	}
	return false
}

// hit is a sound effect that starts.
type hit struct {
	Kind int     // its song, or landing
	Pan  float64 // -1 left, 1 right
	From float64 // a teleport: where he was
	Calm float64 // the share of the bombs taken
}

// landing is the hit of a jump's end, which the original has no sound for.
const landing = -1

// part is one of a tune's parts on a frame.
type part struct {
	Freq  float64 // Hz, 0 for a rest
	Start bool    // a note starts
}

// cue is what's to be heard from a frame on.
type cue struct {
	Covered bool // there's modern sound for what the game's doing
	On      bool // and it's to be heard
	Off     bool // it's switched off
	Reset   bool // it's another game

	Hits      []hit
	Parts     [analogVoices]part // the ensemble plays the first two
	Chord     *chord             // starts now
	Mood      mood               // the tune's
	Synth     []patch            // a patch for each of the tune's parts, if it's played on that
	At        int                // how many frames it's into it
	Fall      float64            // the falling whistle's pitch in Hz, 0 for none
	Wind      gust
	Bomb      float64 // a falling bomb's whistle's pitch in Hz, 0 for none (Jumpman's level 3)
	BombSpins bool    // it's a falling saucer's (level 6)

	Hum  bool // he's carried, in the title's demo
	Melt melt // the screen melts, after a game

	Draw [2]float64 // a screen being drawn's two tones in Hz, 0 for none (level 30)

	PlayerPan, BulletPan float64
	BombPan              float64
	Drone                bool
	Key                  float64 // the drone's, in semitones up from Junior's
	Calm                 float64
}

// gust is the wind on a frame. It's as strong as the original's, which
// swells and dies down over and over.
type gust struct {
	Level float64 // 0 for no wind, 1 at its strongest
	Freq  float64 // the original's noise's rate in Hz: higher the stronger
	Pan   float64 // each gust comes from the left and goes off to the right
}

// silence takes everything out of a cue.
func (c *cue) silence() { *c = cue{} }

// skip takes in was, the cue before, which won't be heard: what starts in
// it starts now.
func (c *cue) skip(was cue) {
	c.Hits = append(was.Hits, c.Hits...)
	if c.Chord == nil {
		c.Chord = was.Chord
	}
	for i := range c.Parts {
		c.Parts[i].Start = c.Parts[i].Start || was.Parts[i].Start
	}
	c.Reset = c.Reset || was.Reset
}

// playing is what a sound area plays: a song, and how far it is into it:
// next is where its next note is, in bytes, and left the frames left of
// this one.
type playing struct {
	song, next int
	tone       uint16
	left       int
}

// frames is how many frames of notes, a song's, p has played.
func (p playing) frames(notes []sound.Note) int {
	at, size := 0, 0
	for _, n := range notes {
		if size >= p.next {
			break
		}
		at += int(n.Length)
		size += len(n.Bytes())
	}
	return at - p.left
}

// watcher finds what's to be heard in the game.
type watcher struct {
	game    *game.Game
	was     []playing
	tune    int    // the tune playing, 0 for none
	chord   *chord // and its chord
	bombs   int    // the level's
	left    int    // and how many were left
	jumping bool
	bullet  int     // the last one fired
	player  float64 // where he was heard the frame before
	stones  []stone
	jumpman *jmWatcher // instead, if it's Jumpman
}

func (w *watcher) watch(g *game.Game) cue {
	var c cue
	if g != w.game {
		*w = watcher{game: g}
		if isJumpman(g) {
			w.jumpman = newJMWatcher(g)
		}
		c.Reset = true
	}
	if w.jumpman != nil {
		reset := c.Reset
		c = w.jumpman.watch(g)
		c.Reset = reset
		return c
	}
	now := areas(g)
	was := w.was
	w.was = now
	if len(was) != len(now) {
		was = make([]playing, len(now))
	}

	if isPage(g) {
		reset := c.Reset
		c = w.watchPage(g, now, was)
		c.Reset = reset
		return c
	}
	level := covers(g)
	c.Covered = level != nil
	for _, p := range now {
		if p.song != 0 && !known(p.song) {
			c.Covered = false
		}
	}
	if !c.Covered {
		w.tune, w.chord, w.jumping, w.bombs, w.left = 0, nil, false, 0, 0
		return c
	}

	w.countBombs(int(g.BombsLeft))
	if w.bombs > 0 {
		c.Calm = 1 - float64(g.BombsLeft)/float64(w.bombs)
	}
	c.Drone = true
	c.PlayerPan = pan(float64(g.Jumpman.X) + 5)
	from := w.player
	w.player = c.PlayerPan
	w.watchStones(g, level.Stones)

	tune, frames := 0, 0
	for i, p := range now {
		if p.song == 0 {
			continue
		}
		// The driver never starts a sound that's playing, so going back in
		// it is a new start.
		started := p.song != was[i].song || p.next < was[i].next ||
			p.song == songStone // one frame long: it's another each time
		if t, voice, ok := tuneOf(p.song); ok {
			tune, frames = t, max(frames, p.frames(g.Sounds[p.song-1].Notes))
			if freq := frequency(p.tone); freq > 0 {
				c.Parts[voice] = part{Freq: freq, Start: started || p.next != was[i].next}
			}
		}
		switch p.song {
		case songFall:
			c.Fall = frequency(p.tone)
		case songWind:
			// Its other part is silent: it's the noise's rate.
			c.Wind.Level = math.Pow(10, -2*float64(p.tone>>12)/20)
			c.Wind.Pan = -0.65 + 1.3*float64(p.frames(g.Sounds[p.song-1].Notes))/windFrames
			continue
		case songWind + 1:
			c.Wind.Freq = frequency(p.tone & 0x3FF)
			continue
		case songBullet + 1: // with songBullet
			continue
		}
		if !started {
			continue
		}
		if _, _, ok := tuneOf(p.song); ok && p.song != songDeath {
			continue
		}
		h := hit{Kind: p.song, Pan: c.PlayerPan, Calm: c.Calm}
		switch p.song {
		case songBullet:
			w.bullet = firing(g)
			h.Pan = bulletPan(g, w.bullet)
		case songStone:
			h.Pan = w.landed()
		case songTeleport:
			h.From = from
		case songChaser:
			if level.Chaser >= 0 {
				h.Pan = pan(float64(g.SpriteTable()[level.Chaser].X) + 5)
			}
		}
		c.Hits = append(c.Hits, h)
	}
	c.BulletPan = bulletPan(g, w.bullet)

	if tune != w.tune {
		w.tune, w.chord = tune, nil
	}
	if tune != 0 {
		c.Mood, c.Synth, c.At = tunes[tune].Mood, tunes[tune].Synth, frames
		c.Drone = c.Synth == nil
		if now := chordAt(tunes[tune].Chords, frames); now != w.chord {
			w.chord, c.Chord = now, now
		}
	}

	jumping := g.Jumpman.Jump.Dir != 0
	if w.jumping && !jumping && !g.Jumpman.Fall.Falling {
		c.Hits = append(c.Hits, hit{Kind: landing, Pan: c.PlayerPan})
	}
	w.jumping = jumping
	return c
}

// covers is the level g shows, if there's modern sound for it, else nil: the
// play screen, on any of Junior's levels, the original's or a cartridge's.
func covers(g *game.Game) *game.JuniorLevel {
	if s := &g.Screen; !s.On || s.Mode != screen.Play || s.UseTextNames {
		return nil
	}
	return g.Junior()
}

// countBombs takes in how many bombs are left. More than there were are
// another level's. On level 9 the first one touched takes 8 off that were
// never there.
func (w *watcher) countBombs(left int) {
	if left > w.left {
		w.bombs = left
	} else if gone := w.left - left; gone > 1 {
		w.bombs -= gone - 1
	}
	w.left = left
}

// windFrames is how long the wind's sound is before it repeats.
const windFrames = 128

// stone is where a hellstone is, and for how many frames it has been.
type stone struct {
	x, y  byte
	still int
}

// watchStones takes in the hellstones, places being theirs among the sprites.
func (w *watcher) watchStones(g *game.Game, places []int) {
	if len(w.stones) != len(places) {
		w.stones = make([]stone, len(places))
	}
	now := g.SpriteTable() // SpriteAttrs has a cartridge's a frame later
	for i, at := range places {
		s, a := &w.stones[i], now[at]
		if a.X != s.x || a.Y != s.y {
			*s = stone{a.X, a.Y, 0}
		} else {
			s.still++
		}
	}
}

// landed is where the hellstone is that has just landed: on that tick it's
// the one that doesn't move.
func (w *watcher) landed() float64 {
	if len(w.stones) == 0 {
		return 0
	}
	s := w.stones[0]
	for _, o := range w.stones[1:] {
		if o.still > s.still {
			s = o
		}
	}
	return pan(float64(s.x) + 5)
}

// areas is what each of the driver's sound areas plays, as the BIOS would
// have them in RAM: the sound, whose number there is cut short (Driver.Song isn't);
// where its next note is; the note's tone; and its frames left.
func areas(g *game.Game) []playing {
	// With every song at address 0, a note's address is how far it is into
	// its song.
	ram, _ := g.Sound.RAM(sound.Layout{Songs: make([]uint16, len(g.Sounds))})
	ps := make([]playing, len(ram)/sound.AreaSize)
	for i := range ps {
		a := ram[i*sound.AreaSize:]
		if song := g.Sound.Song(i); song != 0 {
			ps[i] = playing{song, int(a[1]) | int(a[2])<<8, uint16(a[3]) | uint16(a[4])<<8, int(a[5])}
		}
	}
	return ps
}

// frequency is a tone's pitch in Hz, or 0 if it's silent.
func frequency(tone uint16) float64 {
	const clock = 3579545.0 / 32
	period := tone & 0x3FF
	if tone>>12 == 0xF || period == 0 {
		return 0
	}
	return clock / float64(period)
}

// pan is where x on the screen is heard: not quite as far out as it is.
func pan(x float64) float64 {
	return math.Max(-1, math.Min(1, x/screen.Width*2-1)) * 0.75
}

func bulletPan(g *game.Game, i int) float64 {
	if i >= g.Bullets.Count() {
		return 0
	}
	x, _, fromLeft := g.Bullets.Sprite(i)
	at := float64(x) + 5
	if fromLeft {
		at -= 32
	}
	return pan(at)
}

// firing is the bullet that has just been fired: they fire when they're
// level with the player, across or down.
func firing(g *game.Game) int {
	best, off := 0, 256
	for i := range g.Bullets.Count() {
		x, y, fromLeft := g.Bullets.Sprite(i)
		at := int(x)
		if fromLeft {
			at -= 32
		}
		dx, dy := at-int(g.Jumpman.X), int(y)-int(g.Jumpman.Y)
		if d := min(max(dx, -dx), max(dy, -dy)); d < off {
			best, off = i, d
		}
	}
	return best
}
